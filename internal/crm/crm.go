// Package crm is the product: the companies and people one does business
// with. It takes in what was said (mail, meetings, notes), lets a model work
// out what it means, and lays the next step on the desk, ready to go.
package crm

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/files"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

//go:embed migrations/*.sql
var migrations embed.FS

//go:embed prompt.md
var prompt string

// CRM is the kit with this product's work on top.
type CRM struct {
	*app.Kit
	// Leave is how long a mail waits before it goes out, so that undo reaches it.
	Leave time.Duration
	// Pace is the pause between two mails of a message to many.
	Pace time.Duration
	// web asks a search engine, fetch reads a page.
	web   func(ctx context.Context, q string, n int) ([]cell.Hit, error)
	fetch func(ctx context.Context, address string) (page, error)
	// calendar brings a calendar from its address.
	calendar func(ctx context.Context, address string) ([]byte, error)
	// tools lists what the cell's other apps offer, use calls one of them; nil: there is no other app.
	tools  func(ctx context.Context) ([]cell.Tool, error)
	use    func(ctx context.Context, tool string, in, out any) error
	others calendars
	// apps lists the cell's other apps for the person in the context, seen is what they said a moment ago.
	apps func(ctx context.Context) []agent.OtherApp
	seen glances
	// hosts are the servers that take a domain's mail; nil: nobody is asked.
	hosts func(ctx context.Context, domain string) []string
	// post takes the mails of a message to many instead of a mail server; nil: they go out.
	post func(ctx context.Context, m mail.Out) error
	// seeks holds what companies and people are found by.
	seeks seeker
}

// App describes the product to the kit.
func App(ui fs.FS, version string) app.App {
	var c *CRM
	return app.App{
		Name: "crm", Title: "CRM", Version: version, WorksWith: []string{"erp", "service"}, Migrations: migrations, UI: ui,
		Setup: func(k *app.Kit) error {
			c = &CRM{Kit: k, Leave: 10 * time.Second, Pace: pace}
			if k.Demo {
				c.Pace = 900 * time.Millisecond // so that one sees it move
				if k.AI.HTTP != nil && k.AI.Speech == "" {
					k.AI.Speech = demoSpeech
				}
			}
			return c.setup()
		},
		Public: func(_ *app.Kit, mux *http.ServeMux) { c.doors(mux) }, House: func(ctx context.Context, _ *app.Kit) app.House { return c.house(ctx) },
		Prompt: func(ctx context.Context, k *app.Kit) string {
			c := &CRM{Kit: k}
			return prompt + "\nAbout us:\n" + c.aboutUs(ctx)
		},
		Guide: `- What happened with a customer ("they want 20 kilos a month"): addMoment, whole, in their words. Facts, promises, the stage and the next step are read from it by themselves: do not add those again.
- What there is to do: getToday. How a customer stands: getCompany. Which customers: findCompanies with its fields, never by reading through them. How business stands: getOutlook, whose numbers are counted; never add up your own.
- An offer: writeOffer, for one that is written sendOffer. Either lays the card that sends it, and one yes to it is all it takes. What contact says about a first advertising mail does not hold for an offer they want sent.
- A mail: sendMail, whole, without closing line and name. The same to many: prepareToMany, never one by one.
- Many contacts, or a list: readContacts, never one by one.`,
		Features: func(ctx context.Context, k *app.Kit) map[string]any {
			n, _ := store.One[int](ctx, k.DB, `SELECT count(*) FROM company`)
			b, _ := store.One[int](ctx, k.DB, `SELECT count(*) FROM mailbox`)
			out := map[string]any{"companies": n, "mailboxes": b, "aboutUs": k.DB.Setting(ctx, "about", "") != "",
				"later": map[string]string{"logCall": words.T{De: "Anrufe", En: "Calls"}.In(who.From(ctx).Lang), "logMeetings": words.T{De: "Berichte vom Termin", En: "Notes on meetings"}.In(who.From(ctx).Lang)}}
			if k.AI.Speech == demoSpeech {
				out["said"] = demoSpoken(who.From(ctx).Lang)
			}
			return out
		},
		Short: short, Waiting: waiting, Calendar: agenda,
		MayFile: func(ctx context.Context, f files.File) error { return c.mayFile(ctx, f) },
		Person: func(ctx context.Context, k *app.Kit, r string) (app.Somebody, error) {
			return (&CRM{Kit: k}).everything(ctx, r)
		}, PersonRef: "person/12, with the id from findPeople",
		Periods: periods,
		Demo:    demo, DemoPeople: demoPeople, DemoModel: demoModel,
		Shortcuts: []app.Shortcut{
			{Name: words.T{De: "Erzählen, was war", En: "Tell what happened"}, URL: "/?say"},
			{Name: words.T{De: "Kunden", En: "Customers"}, URL: "/companies"},
		},
	}
}

// short is how a card looks in the platform, beside those of the other apps.
// A mail one reads before it goes, so that one opens here.
func short(_ context.Context, p desk.Proposal) app.Short {
	s := app.Short{Urgent: p.Rank >= 5}
	switch p.Kind {
	case stepTask:
		s.Yes, s.No = words.T{De: "Erledigt", En: "Done"}, words.T{De: "Nicht nötig", En: "Not needed"}
	case stepEnquiry:
		s.Yes = words.T{De: "Ist beantwortet", En: "It is answered"}
	case stepAfter, stepEvening: // told here, in a field
		s.No = words.T{De: "Nichts Besonderes", En: "Nothing special"}
	case stepBrief: // it stays until the meeting is over, there is nothing to say yes to
	case stepBooked, stepDoor, stepMany, stepTomorrow, stepForecast:
		s.Yes = words.T{De: "Alles klar", En: "Got it"}
	}
	return s
}

// waiting is what needs the person and is no card: a mailbox the CRM cannot get into any more.
func waiting(ctx context.Context, k *app.Kit) ([]app.Waiting, error) {
	bs, err := store.All[Mailbox](ctx, k.DB, boxCols+`WHERE b.sub=? AND x.state='trouble'`, me(ctx))
	var out []app.Waiting
	for _, b := range bs {
		out = append(out, app.Waiting{Ref: ref("mailbox", b.ID), Urgent: true, At: b.LookedAt,
			Title: words.T{De: "Neu verbinden: " + b.Address, En: "Connect again: " + b.Address}.In(who.From(ctx).Lang),
			Why:   or(b.Fault, words.T{De: "Neue Mails kommen gerade nicht im CRM an. Was schon da ist, bleibt.", En: "New mail does not reach the CRM right now. What is already there stays."}.In(who.From(ctx).Lang))})
	}
	fs, e := store.All[Feed](ctx, k.DB, feedCols+`WHERE sub=? AND `+feedShut, me(ctx))
	for _, f := range fs {
		out = append(out, app.Waiting{Ref: ref("calendar", f.ID), Urgent: true, At: f.Tried,
			Title: words.T{De: "Neu verbinden: Kalender " + f.Name, En: "Connect again: calendar " + f.Name}.In(who.From(ctx).Lang),
			Why:   words.T{De: "Ich komme seit gestern nicht mehr hinein. Über deinen Terminlink kann jetzt jemand eine Zeit buchen, die du schon vergeben hast.", En: "I have not been able to get in since yesterday. Somebody may now book a time through your link that you have already given away."}.In(who.From(ctx).Lang)})
	}
	return out, errors.Join(err, e)
}

func (c *CRM) setup() error {
	// What a word may be is said before the first operation that takes it.
	op.Enum(c.R, Found, Contacted, Talking, Offer, Won, Lost)
	op.Enum(c.R, Once, Monthly, Yearly)
	op.Enum(c.R, Mail, Call, Meeting, Note, Message, Letter, Asked)
	op.Enum(c.R, Open, Kept, Dropped)
	op.Enum(c.R, Answer, Customer, Consent, NoAd)
	op.Enum(c.R, onlys...)
	op.Enum(c.R, lessQuiet, lessLate)
	op.Enum(c.R, moveWon, moveLost, moveOn, moveSlipped, moveAmount, moveNew)
	c.seeks.listens(c.DB)
	c.R.ByName = true
	c.R.Named("companyId", "name, domain or a mail address there", c.companyCalled)
	c.companies()
	c.searching()
	c.people()
	c.deals()
	c.resting()
	c.moments()
	c.telling()
	c.promises()
	c.sending()
	c.toMany()
	c.mailboxes()
	c.feeds()
	c.leavingOut()
	c.mailProviders()
	c.readers()
	c.readings()
	c.stepping()
	c.questions()
	c.finding()
	c.today()
	c.puttingOff()
	c.settings()
	c.forgetting()
	c.forgettingLongAgo()
	c.sharing()
	c.outside()
	c.teaming()
	c.meetingsDay()
	c.calling()
	c.keepingInTouch()
	c.standing()
	c.lists()
	c.exports()
	c.circles()
	c.doubles()
	c.arounds()
	c.offering()
	c.filling()
	c.papers()
	c.forms()
	c.DB.Loose("many_to")
	c.DB.Rests = c.rests
	c.DB.Derives("read", "enquiry", "prepare", "fillCompany", "describePaper", "followOffer", "handOver")
	c.R.Alone = c.alone
	c.Desk.Decided, c.Desk.Handed = c.decided, c.handed
	c.Desk.Share(nil) // everyone here sees every customer, so also what is prepared for them
	return nil
}

// alone says whether the AI sends a mail without a yes: only where the
// company switched it on, and the sending itself keeps it to people who wrote first.
func (c *CRM) alone(ctx context.Context, o *op.Op) bool {
	return o.Name == "sendMail" && who.From(ctx).Via == who.Auto && c.DB.Setting(ctx, "alone", "ask") == "answers"
}

// decided hears what people say to a prepared step. Some steps are theirs to
// do (a call), and what they decide teaches the next draft.

type none = app.None

// Done is the answer of an operation that has nothing else to say.
type Done struct {
	OK bool `json:"ok"`
}

var done = Done{true}

// ref is how a thing is named across the page, the agent and the log.
func ref(kind string, id int64) string { return fmt.Sprintf("%s/%d", kind, id) }

func number(ref, prefix string) int64 {
	var n int64
	if s, ok := strings.CutPrefix(ref, prefix); ok {
		_, _ = fmt.Sscan(s, &n)
	}
	return n
}

// today is this day where the company is.
func (c *CRM) day(add int) string {
	return time.Now().In(c.Config.Zone).AddDate(0, 0, add).Format(time.DateOnly)
}

// change writes fields of a row. What a person set stays theirs: later the AI
// leaves those fields alone.
func (c *CRM) change(ctx context.Context, table string, id int64, set store.Set) error {
	if len(set) == 0 {
		return nil
	}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		raw, err := store.One[string](ctx, c.DB, `SELECT fixed FROM `+table+` WHERE id=?`, id)
		if err != nil {
			return err
		}
		var fixed []string
		_ = json.Unmarshal([]byte(raw), &fixed)
		if v := who.From(ctx).Via; v == who.Auto || v == who.Rule || v == who.Visitor {
			for _, f := range fixed {
				delete(set, f)
			}
			if len(set) == 0 {
				return nil
			}
		} else {
			for f := range set {
				if !slices.Contains(fixed, f) {
					fixed = append(fixed, f)
				}
			}
			slices.Sort(fixed)
			b, _ := json.Marshal(fixed)
			set["fixed"] = string(b)
		}
		return c.DB.Update(ctx, table, id, set)
	})
}

// put adds a field to a set when the caller gave it.
func put[T any](set store.Set, col string, v *T) {
	if v != nil {
		set[col] = *v
	}
}

func text[T ~string](s *T) *T {
	if s == nil {
		return nil
	}
	t := T(strings.TrimSpace(string(*s)))
	return &t
}

func cut(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

func said(ctx context.Context, de, en string) string {
	return words.T{De: de, En: en}.In(who.From(ctx).Lang)
}

func me(ctx context.Context) string { return who.From(ctx).Sub }

// act names what the app does by itself, for the log and its undo.
func act(ctx context.Context, name, de, en string) context.Context {
	return store.Begin(ctx, &store.Act{Op: name, Title: words.T{De: de, En: en}})
}

// auto is ctx with the AI at work instead of a rule.
func auto(ctx context.Context) context.Context { return who.As(ctx, who.Auto) }
