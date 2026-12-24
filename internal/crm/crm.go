// Package crm is the product: the companies and people one does business
// with. It takes in what was said (mail, meetings, notes), lets a model work
// out what it means, and lays the next step on the desk, ready to go.
package crm

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/desk"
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
	// web asks a search engine, fetch reads a page.
	web   func(ctx context.Context, q string, n int) ([]cell.Hit, error)
	fetch func(ctx context.Context, address string) (page, error)
}

// App describes the product to the kit.
func App(ui fs.FS, version string) app.App {
	return app.App{
		Name: "crm", Title: "CRM", Version: version, Migrations: migrations, UI: ui,
		Setup: func(k *app.Kit) error { return (&CRM{Kit: k, Leave: 10 * time.Second}).setup() },
		Prompt: func(ctx context.Context, k *app.Kit) string {
			c := &CRM{Kit: k}
			return prompt + "\nAbout us:\n" + c.aboutUs(ctx)
		},
		Features: func(ctx context.Context, k *app.Kit) map[string]any {
			n, _ := store.One[int](ctx, k.DB, `SELECT count(*) FROM company`)
			b, _ := store.One[int](ctx, k.DB, `SELECT count(*) FROM mailbox`)
			return map[string]any{"companies": n, "mailboxes": b, "aboutUs": k.DB.Setting(ctx, "about", "") != ""}
		},
		Demo: demo, DemoPeople: demoPeople, DemoModel: demoModel,
	}
}

func (c *CRM) setup() error {
	op.Enum(c.R, Found, Contacted, Talking, Offer, Won, Lost)
	op.Enum(c.R, Once, Monthly, Yearly)
	op.Enum(c.R, Mail, Call, Meeting, Note, Message, Letter)
	op.Enum(c.R, Open, Kept, Dropped)
	op.Enum(c.R, Answer, Customer, Consent, NoAd)
	c.companies()
	c.people()
	c.deals()
	c.moments()
	c.promises()
	c.sending()
	c.mailboxes()
	c.readings()
	c.stepping()
	c.questions()
	c.finding()
	c.today()
	c.settings()
	c.forgetting()
	c.sharing()
	c.R.Alone = c.alone
	c.Desk.Decided = c.decided
	return nil
}

// alone says whether the AI sends a mail without a yes: only where the
// company switched it on, and the sending itself keeps it to people who wrote first.
func (c *CRM) alone(ctx context.Context, o *op.Op) bool {
	return o.Name == "sendMail" && who.From(ctx).Via == who.Auto && c.DB.Setting(ctx, "alone", "ask") == "answers"
}

// decided hears what people say to a prepared step. Some steps are theirs to
// do (a call), and what they decide teaches the next draft.
func (c *CRM) decided(ctx context.Context, p desk.Proposal) {
	if id := number(p.Ref, "company/"); id != 0 && p.State == "done" {
		c.DB.Tell("company")
	}
}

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
		if v := who.From(ctx).Via; v == who.Auto || v == who.Rule {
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

func text(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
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
