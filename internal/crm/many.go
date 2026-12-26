package crm

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// One message to many customers. Somebody says in a sentence what they should know; out comes one card
// with the text, who gets it, who does not and why. Each gets a mail of their own, from the mailbox of
// whoever says yes. It is the most dangerous thing in here, so what decides is never the model: it words
// the text, and rules say who gets it (manylaw.go), how each is spoken to (manytone.go) and how it goes
// out (manysend.go). Nobody is counted as having opened or clicked anything.

//go:embed many.md
var manyPrompt string

//go:embed manyeach.md
var eachPrompt string

const manyMost = 500 // people one message goes to

// Letters is a text for one way of speaking.
type Letters struct {
	Subject string `json:"subject"`
	Text    string `json:"text" jsonschema:"without greeting, closing line and name: each mail gets its own"`
}

// Many is one message to many customers, and how far it is.
type Many struct {
	ID      int64              `json:"id"`
	Title   string             `json:"title"`
	Said    string             `json:"said" jsonschema:"what they asked for, in their words"`
	Whom    string             `json:"whom" jsonschema:"whom they meant"`
	About   Topic              `json:"about" jsonschema:"news: about what already runs between us. offer: advertising for our own things. other: any other advertising"`
	Why     string             `json:"why" jsonschema:"why it counts as that"`
	Varies  string             `json:"varies,omitempty" jsonschema:"what differs from customer to customer, if they asked for it"`
	Texts   map[string]Letters `json:"texts" db:"texts,json" jsonschema:"by way of speaking: du, sie, en"`
	Files   []Attached         `json:"files" db:"files,json" jsonschema:"what goes along with each of them"`
	State   string             `json:"state" jsonschema:"draft. going. held: the mail provider said stop, see stuck. stopped: a person did. done. off: dropped"`
	Stuck   *Halt              `json:"stuck,omitempty" db:"fault,json"`
	Version int                `json:"version" jsonschema:"goes up with each change; sendToMany wants the one the person saw"`
	By      string             `json:"by" db:"by_sub"`
	At      string             `json:"at"`
	Started string             `json:"startedAt,omitempty" db:"started_at"`
	Done    string             `json:"doneAt,omitempty" db:"done_at"`
	Count   Tally              `json:"count" db:"-"`
	Box     int64              `json:"-" db:"mailbox_id"`
	Waits   int                `json:"-" db:"waits"`
}

// Halt is why it waits or stands still.
type Halt struct {
	fault.Said
	Until string `json:"until,omitempty" jsonschema:"when it goes on by itself; empty: it takes a person"`
}

// Tally counts a message to many.
type Tally struct {
	To       int `json:"to" jsonschema:"how many get it or got it"`
	Sent     int `json:"sent"`
	Left     int `json:"left" jsonschema:"still to go out"`
	Answered int `json:"answered" jsonschema:"companies that wrote back"`
	Wants    int `json:"wants" jsonschema:"of those, how many want something: a step is prepared for them"`
	Dead     int `json:"dead" jsonschema:"addresses it did not reach"`
	Unsure   int `json:"unsure" jsonschema:"the line broke while it went out. Nobody knows whether it arrived, so it is not sent again"`
	Off      int `json:"off" jsonschema:"people who want no such mail any more since"`
	// Whoever says yes wants to know whether these are all of them.
	Customers int `json:"customers" jsonschema:"how many of those who get it are customers today"`
	Of        int `json:"of" jsonschema:"how many customers there are in all"`
	Known     int `json:"known" jsonschema:"how many companies there are in all"`
}

// gets says who gets it as it goes on after their number, and whether that is everybody.
func (t Tally) gets() words.T {
	switch n := t.To; {
	case n == 1 && t.Customers == 1 && t.Of == 1:
		return words.T{De: "Kunde bekommt sie, mehr habt ihr nicht", En: "customer will get it, the only one you have"}
	case n == 1 && t.Customers == 1:
		return words.T{De: "von " + itoa(t.Of) + " Kunden bekommt sie", En: "of " + itoa(t.Of) + " customers will get it"}
	case n == 1:
		return words.T{De: "Firma bekommt sie", En: "company will get it"}
	case t.Customers == n && n == t.Of:
		return words.T{De: "Kunden bekommen sie, das sind alle", En: "customers will get it, that is all of them"}
	case t.Customers == n:
		return words.T{De: "von " + itoa(t.Of) + " Kunden bekommen sie", En: "of " + itoa(t.Of) + " customers will get it"}
	case n == t.Known:
		return words.T{De: "Firmen bekommen sie, das sind alle", En: "companies will get it, that is all of them"}
	case t.Customers == 0:
		return words.T{De: "Firmen bekommen sie, Kunden sind keine dabei", En: "companies will get it, none of them a customer"}
	case t.Customers == t.Of:
		return words.T{De: "Firmen bekommen sie, darunter alle " + itoa(t.Of) + " Kunden", En: "companies will get it, all " + itoa(t.Of) + " customers among them"}
	}
	return words.T{De: "Firmen bekommen sie, darunter " + itoa(t.Customers) + " von " + itoa(t.Of) + " Kunden", En: "companies will get it, " + itoa(t.Customers) + " of " + itoa(t.Of) + " customers among them"}
}

// Getter is a company in a message to many, with the one person there who gets it.
type Getter struct {
	ID        int64      `json:"-" db:"id"`
	CompanyID int64      `json:"companyId" db:"company_id"`
	Company   string     `json:"company"`
	Web       string     `json:"web,omitempty" jsonschema:"their website, for the logo"`
	PersonID  int64      `json:"personId,omitempty" db:"person_id"`
	Name      string     `json:"name,omitempty"`
	Mail      string     `json:"mail,omitempty"`
	Way       string     `json:"way,omitempty" jsonschema:"du, sie or en"`
	Hello     string     `json:"hello,omitempty" jsonschema:"how their mail greets them"`
	Learned   string     `json:"learned,omitempty" jsonschema:"the day of the mail that shows how one writes to them; empty: nothing shows it, so it is the safe way"`
	Fixed     bool       `json:"fixed,omitempty" jsonschema:"a person said how to speak to them"`
	LastAt    string     `json:"lastAt,omitempty" db:"last_at" jsonschema:"the last contact with this person: they are the one there one last had to do with"`
	No        string     `json:"no,omitempty" jsonschema:"why they do not get it: out, asked, objected, consent, austria, asleep, nothing, address, dead, twice, most or stopped"`
	Why       string     `json:"why,omitempty" jsonschema:"the same in words"`
	Free      bool       `json:"free,omitempty" jsonschema:"they are left out for now, but may get it: a word of the person takes them in"`
	More      string     `json:"more,omitempty" jsonschema:"a sentence only for them"`
	Quote     string     `json:"quote,omitempty" jsonschema:"what that sentence rests on"`
	Subject   string     `json:"ownSubject,omitempty" db:"own_subject"`
	Text      string     `json:"ownText,omitempty" db:"own_text" jsonschema:"a mail only for them, with its greeting, instead of the common one"`
	State     string     `json:"state,omitempty" jsonschema:"empty: waits. sending, sent, unsure or refused"`
	SentAt    string     `json:"sentAt,omitempty" db:"at"`
	MomentID  int64      `json:"momentId,omitempty" db:"moment_id"`
	Dead      bool       `json:"dead,omitempty" jsonschema:"it did not reach them"`
	Off       bool       `json:"off,omitempty" jsonschema:"they want no such mail any more since"`
	Answer    *WroteBack `json:"answer,omitempty" db:"-"`
	Others    []Choice   `json:"others,omitempty" db:"-" jsonschema:"who else could get it there"`
	MailID    string     `json:"-" db:"mail_id"`
}

// WroteBack is what somebody wrote back.
type WroteBack struct {
	MomentID int64  `json:"momentId"`
	At       string `json:"at"`
	Gist     string `json:"gist"`
	Wants    bool   `json:"wants" jsonschema:"a step is prepared for them"`
	Card     int64  `json:"card,omitempty" jsonschema:"the prepared step, while it waits"`
}

// Choice is a colleague of whoever gets it.
type Choice struct {
	PersonID int64  `json:"personId"`
	Name     string `json:"name"`
	Role     string `json:"role,omitempty"`
	LastAt   string `json:"lastAt,omitempty"`
	No       string `json:"no,omitempty" jsonschema:"why they cannot get it, in words"`
}

// ManyWhole is a message to many with everyone in it.
type ManyWhole struct {
	Many
	To        []Getter          `json:"to" jsonschema:"who gets it, one person at each company"`
	Not       []Getter          `json:"not" jsonschema:"who does not, and why"`
	Gets      string            `json:"gets" jsonschema:"whether those who get it are all customers, as it goes on after their number"`
	Law       string            `json:"law" jsonschema:"what the law makes of it"`
	Look      []string          `json:"look" jsonschema:"what is unusual in the text and worth a second look: bank details, links and addresses that are not ours, numbers nobody said. Tell the person"`
	Hints     map[string]string `json:"hints,omitempty" jsonschema:"the line on the right to object that stands below each mail, by way of speaking. It cannot be taken out"`
	From      string            `json:"from,omitempty" jsonschema:"the address it goes out from; empty: this person has no mailbox here yet"`
	Signature map[string]string `json:"signature" jsonschema:"below each way of speaking"`
	Minutes   int               `json:"minutes" jsonschema:"about how long it takes until the last one is out"`
	Days      int               `json:"days" jsonschema:"over how many days it is spread; 1: all in one go"`
	Writing   int               `json:"writing,omitempty" jsonschema:"how many still get their own sentence written"`
	Proposal  int64             `json:"proposal,omitempty" jsonschema:"the card that waits for a yes"`
}

const manyCols = `SELECT m.id, m.title, m.said, m.whom, m.about, m.why, m.varies, m.texts, m.files, m.state, m.fault, m.version, m.by_sub, m.at, m.started_at, m.done_at, coalesce(m.mailbox_id,0) AS mailbox_id, m.waits FROM many m `

const getterCols = `SELECT t.id, t.company_id, c.name AS company, coalesce(nullif(c.domain,''),c.website) AS web, coalesce(t.person_id,0) AS person_id, coalesce(p.name,'') AS name, t.mail, t.way, t.hello, t.learned, t.fixed, t.no, t.more, t.quote, t.own_subject, t.own_text, t.state, t.at, t.mail_id, coalesce(t.moment_id,0) AS moment_id,
  coalesce((SELECT max(m.at) FROM moment_person x JOIN moment m ON m.id=x.moment_id WHERE x.person_id=p.id AND m.dir<>'none' AND m.at<=strftime('%Y-%m-%dT%H:%M:%fZ','now') AND m.state<>'off' AND m.thread NOT LIKE 'many:%'),'') AS last_at,
  t.state='refused' OR coalesce((SELECT m.back FROM moment m WHERE m.id=t.moment_id),'null')<>'null' AS dead, t.at<>'' AND coalesce(p.objected_at,'')>t.at AS off
  FROM many_to t JOIN company c ON c.id=t.company_id LEFT JOIN person p ON p.id=t.person_id `

// answersTo finds what came back: by the thread, or where a mail program loses that, by the subject.
const answersTo = `FROM many_to t JOIN moment s ON s.id=t.moment_id JOIN moment r ON r.company_id=t.company_id AND r.dir='them' AND r.kind='mail' AND r.at>=t.at AND (r.thread=t.mail_id OR s.title<>'' AND instr(lower(r.title), lower(s.title))>0) `

// wantsOf is a step that was prepared for what somebody wrote back, and not for something they wrote since.
const wantsOf = `q.ref='company/'||r.company_id AND q.at>=r.at AND q.state NOT IN ('gone','no') AND q.kind<>'brief' AND NOT EXISTS (SELECT 1 FROM moment z WHERE z.company_id=r.company_id AND z.dir IN ('them','both') AND z.at>r.at AND z.at<q.at)`

func (c *CRM) theMany(ctx context.Context, id int64) (Many, error) {
	m, err := store.One[Many](ctx, c.DB, manyCols+`WHERE m.id=?`, id)
	if errors.Is(err, store.ErrNone) {
		return m, fault.Missing("Diese Rundmail", "This message")
	}
	return m, err
}

type manyIn struct {
	Say string `json:"say" jsonschema:"what it should say, in the person's own words, with every day and number they named. For something that differs from customer to customer, say what"`
	Which
	All        bool    `json:"all,omitempty" jsonschema:"everyone here, not only customers. The law still leaves out who may not get it"`
	CompanyIDs []int64 `json:"companyIds,omitempty" jsonschema:"exactly these companies, such as those an answer or a list named"`
	FileIDs    []int64 `json:"fileIds,omitempty" jsonschema:"files that go along with each of them, such as the new price list from listPapers"`
}

// enclosedMost is what may go along: a mail to many with more is one that many mailboxes turn away.
const enclosedMost = 8 << 20

// enclosed are the files that go with a message to many.
func (c *CRM) enclosed(ctx context.Context, ids []int64) ([]Attached, error) {
	fs, err := c.attached(ctx, slices.Compact(slices.Sorted(slices.Values(ids))))
	var size int64
	for _, x := range fs {
		f, err := c.File(ctx, x.ID)
		if err != nil {
			return nil, err
		}
		size += f.Size
	}
	if size > enclosedMost {
		return nil, fault.New(413, "too-big-for-many", "Das ist zu groß, um es an viele zu schicken. | Mehr als 8 MB nehmen manche Postfächer nicht an. | Nimm eine kleinere Datei, oder schreib einen Link dazu.", "That is too big to send to many. | Some mailboxes do not accept more than 8 MB. | Use a smaller file, or send a link.")
	}
	return fs, err
}

// Prepared is what an assistant learns of a message it had prepared.
type Prepared struct {
	ID       int64              `json:"id"`
	Title    string             `json:"title"`
	Version  int                `json:"version" jsonschema:"what sendToMany wants as seen"`
	To       int                `json:"to" jsonschema:"how many get it"`
	Gets     string             `json:"gets" jsonschema:"the same in words, and whether that is all customers. Tell the person"`
	Not      []LeftOut          `json:"not" jsonschema:"who does not, by reason. Tell the person"`
	About    Topic              `json:"about"`
	Law      string             `json:"law"`
	Why      string             `json:"why"`
	Texts    map[string]Letters `json:"texts"`
	Look     []string           `json:"look"`
	Proposal int64              `json:"proposal,omitempty" jsonschema:"the card that waits for the person's yes. Nothing has gone out"`
}

// LeftOut is a reason and whom it keeps out.
type LeftOut struct {
	Why   string   `json:"why"`
	N     int      `json:"n"`
	Names []string `json:"names" jsonschema:"the first of them"`
	// Free are those a word takes in. For the others there is no such way, so no numbers lead astray.
	Free []int64 `json:"free,omitempty" jsonschema:"the companies of these that may get it too: offer that to the person, and take them in with addCompanyIds of changeMany"`
}

type manyID struct {
	ID int64 `json:"id" jsonschema:"the message's number: 3 for many/3"`
}

func (c *CRM) toMany() {
	op.Enum(c.R, TopicNews, TopicOffer, TopicOther)
	op.Add(c.R, op.Op{Name: "prepareToMany", Kind: op.Write, Title: words.T{De: "Rundmail vorbereitet", En: "Prepared an email to many"}, Does: words.T{De: "Rundmail vorbereiten", En: "Prepare an email to many"},
		About: "Prepares one message to many customers, such as closed days, a new price or a new contact. The text is written from what the person said, each gets a mail of their own with their name, du or Sie as one always writes to them, and rules decide who may get it. It takes the conditions of findCompanies; without any it is all customers. It is laid out as one card for the person's yes; nothing goes out before. In a talk call sendToMany right after, with its id and version: that lays the card into the talk. Somebody they name is not in it: see not, and take in those who are free there. Never write to many with sendMail one by one instead."}, c.prepareToMany)
	op.Add(c.R, op.Op{Name: "getMany", Kind: op.Read, Rare: true, Title: words.T{De: "Rundmail ansehen", En: "See an email to many"},
		About: "One message to many: its texts, who gets it and who does not and why, how far it is, and who answered. A mail is: hello, the text of its way of speaking, more, signature, and the line of hints. ownText stands for hello and text together."},
		func(ctx context.Context, in manyID) (ManyWhole, error) { return c.wholeMany(ctx, in.ID) })
	type list struct {
		Many []Many `json:"many"`
	}
	op.Add(c.R, op.Op{Name: "listMany", Kind: op.Read, Rare: true, Title: words.T{De: "Rundmails ansehen", En: "See emails to many"},
		About: "The messages that went or are to go to many customers, newest first: how many got them, how many answered, which addresses were dead. Nobody counts who opened one."},
		func(ctx context.Context, _ none) (list, error) {
			ms, err := store.All[Many](ctx, c.DB, manyCols+`WHERE m.state<>'off' ORDER BY m.id DESC LIMIT 100`)
			for i := range ms {
				if ms[i].Count, err = c.tally(ctx, ms[i].ID); err != nil {
					return list{}, err
				}
			}
			return list{ms}, err
		})
	op.Add(c.R, op.Op{Name: "changeMany", Kind: op.Write, Rare: true, Title: words.T{De: "Rundmail geändert", En: "Changed an email to many"}, Does: words.T{De: "Rundmail ändern", En: "Change an email to many"},
		About: "Changes a message to many before it goes out: the text once for all, in words (say) or typed for one way of speaking, which is carried over to the others; or more companies. What it is about and who may get it is worked out anew. In a talk call sendToMany after it, with the new version."}, c.changeMany)
	op.Add(c.R, op.Op{Name: "changeOneOfMany", Kind: op.Write, Rare: true, Title: words.T{De: "Eine Mail der Rundmail geändert", En: "Changed one of the emails to many"}, Does: words.T{De: "Eine Mail der Rundmail ändern", En: "Change one of the emails to many"},
		About: "Changes the mail of one company in a message to many before it goes out: takes them out or back in, picks another person there, or gives them a text of their own."}, c.changeOne)
	op.Add(c.R, op.Op{Name: "tryMany", Kind: op.Write, Rare: true, Lasting: words.T{De: "Sie liegt schon in deinem eigenen Postfach.", En: "It is in your own mailbox already."}.Both(), Title: words.T{De: "Probe an sich selbst geschickt", En: "Sent a sample to their own mailbox"}, Does: words.T{De: "Probe an sich selbst schicken", En: "Send a sample to their own mailbox"},
		About: "Sends the person themself one mail of a message to many, exactly as this company would get it. Nobody else gets anything."}, c.tryMany)
	op.Add(c.R, op.Op{Name: "sendToMany", Kind: op.Reach, Title: words.T{De: "Rundmail losgeschickt", En: "Sent an email to many"}, Does: words.T{De: "Rundmail losschicken", En: "Send an email to many"},
		About: "Sends a prepared message to many, one mail after another, from the mailbox of whoever says yes. Also goes on with one that was stopped or stands still. Called by an AI it only shows the person the card with the mails, and nothing goes out before they say yes there."},
		c.sendToMany, op.Card(func(ctx context.Context, in goIn) (string, string) {
			m, err := c.theMany(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			m.Count, _ = c.tally(ctx, m.ID)
			return m.named(who.From(ctx).Lang), ref("many", m.ID)
		}), op.Try(func(ctx context.Context, in goIn) error { _, err := c.going(ctx, in); return err }), op.Reads(c.manyText))
	op.Add(c.R, op.Op{Name: "stopMany", Kind: op.Write, Rare: true, Counter: "sendToMany", Lasting: words.T{De: "Mit dem Rest geht es weiter, wenn du sie wieder losschickst.", En: "The rest goes on when you send it again (sendToMany)."}.Both(), Title: words.T{De: "Rundmail angehalten", En: "Stopped an email to many"}, Does: words.T{De: "Rundmail anhalten", En: "Stop an email to many"},
		About: "Stops a message to many that is going out. Whoever has not got it yet does not get it."}, c.stopMany)
	jobs.Handle(c.Jobs, "many", 1, 20, c.goOn)
	jobs.Handle(c.Jobs, "manyeach", 2, 3, c.each)
	jobs.Handle(c.Jobs, "manysum", 1, 5, c.sumUp)
}

// named is a message on a card: how many get it comes first.
func (m Many) named(lang string) string {
	n := m.Count.Left
	if m.State == "draft" {
		n = m.Count.To
	}
	if c := m.Count; m.State == "draft" && n > 1 && c.Customers == n && n == c.Of {
		return words.T{De: "Mail an alle " + itoa(n) + " Kunden: ", En: "Email to all " + itoa(n) + " customers: "}.In(lang) + m.Title
	}
	if n == 1 {
		return words.T{De: "Mail an eine Firma: ", En: "Email to one company: "}.In(lang) + m.Title
	}
	return words.T{De: "Mail an " + itoa(n) + " Firmen: ", En: "Email to " + itoa(n) + " companies: "}.In(lang) + m.Title
}

func (c *CRM) tally(ctx context.Context, id int64) (Tally, error) {
	return store.One[Tally](ctx, c.DB, `SELECT count(*) AS "to", coalesce(sum(state IN ('sent','refused')),0) AS sent, coalesce(sum(state IN ('','sending')),0) AS left, coalesce(sum(state='unsure'),0) AS unsure,
		coalesce(sum(state='refused' OR EXISTS (SELECT 1 FROM moment m WHERE m.id=many_to.moment_id AND m.back<>'null' AND m.back<>'')),0) AS dead,
		coalesce(sum(at<>'' AND EXISTS (SELECT 1 FROM person p WHERE p.id=many_to.person_id AND p.objected_at>many_to.at)),0) AS off,
		(SELECT count(DISTINCT r.company_id) `+answersTo+`WHERE t.many_id=?1 AND NOT EXISTS (SELECT 1 FROM person p WHERE p.id=t.person_id AND p.objected_at>t.at)) AS answered,
		(SELECT count(DISTINCT r.company_id) `+answersTo+`JOIN proposal q ON `+wantsOf+` WHERE t.many_id=?1) AS wants,
		coalesce(sum(company_id IN (SELECT company_id FROM customer)),0) AS customers, (SELECT count(*) FROM customer) AS "of", (SELECT count(*) FROM company) AS known
		FROM many_to WHERE many_id=?1 AND no=''`, id)
}

type drafted struct {
	Title  string  `json:"title"`
	Du     Letters `json:"du"`
	Sie    Letters `json:"sie"`
	En     Letters `json:"en"`
	About  string  `json:"about" jsonschema:"news, offer or other"`
	Reason string  `json:"reason"`
	Sells  string  `json:"sells"`
	Varies string  `json:"varies"`
}

// gap is a place somebody still has to fill in. None ever reaches a customer.
var gap = regexp.MustCompile(`\[[^\]\n]{1,60}\]|\{[^}\n]{1,60}\}|<[^>\n@/]{1,60}>|\bX{3,}\b|_{3,}`)

// closing is where a mail says goodbye, which the signature does.
var closing = regexp.MustCompile(`(?i)^(mit )?(viele|beste|herzliche|liebe|freundliche[nm]?|schöne|kind|best|warm|many)?\s*(gr(ü|ue)(ß|ss)e?n?|regards|wishes)\b.{0,30}$`)

// onlyBody is a text without the greeting and the goodbye that every mail gets of its own.
func onlyBody(text string) string {
	ls := strings.Split(strings.ReplaceAll(strings.TrimSpace(text), "\r", ""), "\n")
	if l := strings.TrimSpace(ls[0]); len(ls) > 1 && (greets.MatchString(l) || strings.HasSuffix(l, ",") && len(strings.Fields(l)) <= 4) {
		ls = ls[1:]
	}
	for i, l := range ls {
		if i > 0 && len(ls)-i <= 4 && closing.MatchString(strings.Trim(strings.TrimSpace(l), ",")) {
			ls = ls[:i]
			break
		}
	}
	return strings.TrimSpace(strings.Join(ls, "\n"))
}

// word has the model write or change the text, and says what the law will ask of it.
func (c *CRM) word(ctx context.Context, m *Many, change string, typed string) error {
	var t strings.Builder
	t.WriteString("What they said:\n" + m.Said + "\n")
	if len(m.Files) > 0 {
		t.WriteString("\nAttached to each of them:\n")
		for _, f := range m.Files {
			t.WriteString("- " + f.Name + "\n")
		}
	}
	if len(m.Texts) > 0 {
		t.WriteString("\nThe mail as it stands:\n")
		for _, w := range []string{wayDu, waySie, wayEn} {
			t.WriteString("--- " + w + "\nSubject: " + m.Texts[w].Subject + "\n" + m.Texts[w].Text + "\n")
		}
	}
	if change != "" {
		t.WriteString("\nWhat should be different, in their words:\n" + change + "\n")
	}
	if typed != "" {
		t.WriteString("\nThey typed this version themselves: " + typed + "\n")
	}
	d, err := ai.Ask[drafted](ctx, c.AI, ai.Req{What: "many", Effort: "medium", Msgs: []ai.Msg{{Role: "system", Text: c.fill(ctx, manyPrompt)}, {Role: "user", Text: t.String()}}})
	if err != nil {
		return err
	}
	texts := map[string]Letters{wayDu: d.Du, waySie: d.Sie, wayEn: d.En}
	for w, l := range texts {
		l.Subject, l.Text = strings.Join(strings.Fields(l.Subject), " "), onlyBody(l.Text)
		if w == typed {
			l = m.Texts[w]
		}
		if texts[w] = l; l.Subject == "" || l.Text == "" {
			return fault.New(502, "no-text", "Daraus ist noch kein Text geworden. | Es ist nichts hinausgegangen. | Sag in einem ganzen Satz, was eure Kunden wissen sollen.", "I could not make an email of that. | Nothing has gone out. | Tell me in one full sentence what your customers should know.")
		}
		if g := gap.FindString(l.Subject + "\n" + l.Text); g != "" && w != typed {
			return fault.New(409, "gap", "Da fehlt noch etwas: "+strings.Trim(g, "[]{}<>")+" | Das kam in dem, was du gesagt hast, nicht vor, und raten möchte ich es nicht. | Sag es dazu, dann schreibe ich die Mail.", "Something is still missing: "+strings.Trim(g, "[]{}<>")+" | It was not in what you said, and I would rather not guess. | Add it, and I will write the email.")
		}
	}
	m.Texts, m.Title, m.Varies = texts, or(cut(d.Title, 70), m.Title), cut(d.Varies, 300)
	m.About, m.Why = c.topic(d.About, d.Reason, m)
	return nil
}

// topic is what a mail is about: what the model says, unless a word in it sells. Doubt is advertising.
func (c *CRM) topic(about, reason string, m *Many) (Topic, string) {
	t := Topic(about)
	if t != TopicNews && t != TopicOffer && t != TopicOther {
		t = TopicOffer
	}
	for _, w := range []string{wayDu, waySie, wayEn} {
		if s := sells(m.Texts[w].Subject + "\n" + m.Texts[w].Text); s != "" && t == TopicNews {
			return TopicOffer, words.T{De: "„" + s + "“ macht es zu Werbung.", En: "\"" + s + "\" makes it advertising."}.In(c.Lang())
		}
	}
	return t, cut(reason, 200)
}

// whomOf finds the companies somebody meant, and says it the way they would.
func (c *CRM) whomOf(ctx context.Context, in manyIn) ([]Company, string, error) {
	if len(in.CompanyIDs) > 0 {
		var xs []Company
		for _, id := range in.CompanyIDs {
			x, err := c.company(ctx, id)
			if err != nil {
				return nil, "", err
			}
			if !slices.ContainsFunc(xs, func(y Company) bool { return y.ID == id }) {
				xs = append(xs, x)
			}
		}
		return xs, said(ctx, "Von dir ausgesucht", "Picked by you"), nil
	}
	if in.onlyWords() && strings.TrimSpace(in.Q) == "" && !in.All {
		in.Only = onlyCustomers
	}
	w, err := c.choose(ctx, in.Which)
	if err != nil {
		return nil, "", err
	}
	xs, err := c.those(ctx, w.ids)
	return xs, c.spelled(ctx, w.Which), err
}

func (c *CRM) prepareToMany(ctx context.Context, in manyIn) (Prepared, error) {
	in.Say = strings.TrimSpace(in.Say)
	if len(strings.Fields(in.Say)) < 3 {
		return Prepared{}, fault.Bad("Was sollen deine Kunden erfahren? | | Ein Satz genügt, zum Beispiel: Wir haben vom 24. Dezember bis 2. Januar zu.", "What should your customers know? | | One sentence is enough, for example: we are closed from 24 December to 2 January.")
	}
	xs, whom, err := c.whomOf(ctx, in)
	if err != nil {
		return Prepared{}, err
	}
	var beside []int64
	if whom == c.spelled(ctx, Which{Only: onlyCustomers}) {
		if beside, err = c.askers(ctx); err != nil {
			return Prepared{}, err
		}
	}
	if len(xs) == 0 {
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM company`); err != nil || n == 0 {
			return Prepared{}, errors.Join(err, fault.New(404, "no-customers", "Ihr habt hier noch keine Kunden. | | Gib mir eure Kundenliste, so wie sie ist. Oder verbinde ein Postfach, dann finde ich sie selbst.", "You have no customers here yet. | | Give me your customer list just as it is. Or connect a mailbox and I will find them myself.").Then("readContacts"))
		}
		return Prepared{}, fault.New(404, "nobody", "Da ist gerade niemand. | "+whom+": Dazu habe ich keine Firma gefunden. | Such dir bei den Kunden andere aus, oder sag mir, wen du meinst.", "There is nobody right now. | "+whom+": I found no company like that. | Pick others on the customers page, or tell me who you mean.")
	}
	m := Many{Said: in.Say, Whom: whom, State: "draft", By: me(ctx), At: store.Now()}
	if m.Files, err = c.enclosed(ctx, in.FileIDs); err != nil {
		return Prepared{}, err
	}
	if err := c.word(ctx, &m, "", ""); err != nil {
		return Prepared{}, err
	}
	rows, err := c.pick(ctx, m.About, xs)
	if err != nil {
		return Prepared{}, err
	}
	if !slices.ContainsFunc(rows, func(g Getter) bool { return g.No == "" }) {
		return Prepared{}, nobodyMay(rows)
	}
	for _, id := range beside {
		rows = append(rows, Getter{CompanyID: id, No: noAsked})
	}
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if m.ID, err = c.DB.Insert(ctx, "many", store.Set{"title": m.Title, "said": m.Said, "whom": m.Whom, "about": string(m.About), "why": m.Why, "varies": m.Varies, "texts": js(m.Texts), "files": js(m.Files), "by_sub": m.By, "at": m.At}); err != nil {
			return err
		}
		store.Note(ctx, ref("many", m.ID), m.Title)
		for _, g := range rows {
			if _, err := c.DB.Insert(ctx, "many_to", g.set(m.ID)); err != nil {
				return err
			}
		}
		if err := c.askEach(ctx, m); err != nil {
			return err
		}
		return c.layMany(ctx, m.ID)
	})
	if err != nil {
		return Prepared{}, err
	}
	return c.asPrepared(ctx, m.ID)
}

// askers are the companies that have bought nothing yet and are in touch with us: they wrote or talked to us lately, or a deal
// with them is under way. Whoever said no is not among them.
func (c *CRM) askers(ctx context.Context) ([]int64, error) {
	return store.All[int64](ctx, c.DB, `SELECT c.id FROM company c WHERE NOT EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage='won')
		AND (EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage IN ('talking','offer'))
			OR NOT EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage='lost') AND EXISTS (SELECT 1 FROM moment WHERE company_id=c.id AND dir IN ('them','both') AND state<>'off' AND at>=? AND at<=?))
		ORDER BY c.id DESC LIMIT ?`, ago(stillWaits), store.Now(), manyMost)
}

// nobodyMay says why, by what holds for most of them, and what would work instead.
func nobodyMay(rows []Getter) error {
	n := map[string]int{}
	for _, g := range rows {
		n[g.No]++
	}
	no := slices.MaxFunc(slices.Sorted(maps.Keys(n)), func(a, b string) int { return cmp.Compare(n[a], n[b]) })
	said := words.T{De: "Das darf gerade niemand von ihnen bekommen.", En: "None of them may get this right now."}
	then := words.T{De: "Sag es ohne Werbung, oder erzähl es ihnen beim nächsten Gespräch.", En: "Say it without advertising, or tell them when you next talk."}
	switch no {
	case "asleep", "nothing":
		then = words.T{De: "Nimm einen anderen Kreis, zum Beispiel alle Kunden.", En: "Choose another group, such as all customers."}
	case "address", "dead":
		said = words.T{De: "Davon erreiche ich gerade niemanden mit einer Mail.", En: "I cannot reach any of them by email right now."}
		then = words.T{De: "Trag bei der Firma eine andere Adresse ein, dann geht es.", En: "Add another address at the company, and it will work."}
	}
	why := whyNot[no]
	if len(n) > 1 {
		why = words.T{De: "Bei den meisten: " + why.De, En: "For most of them: " + why.En}
	}
	return fault.New(409, "nobody-may", said.De+" | "+why.De+". | "+then.De, said.En+" | "+why.En+". | "+then.En)
}

func (g Getter) set(many int64) store.Set {
	s := store.Set{"many_id": many, "company_id": g.CompanyID, "mail": g.Mail, "way": g.Way, "hello": g.Hello, "learned": g.Learned, "fixed": g.Fixed, "no": g.No}
	if g.PersonID != 0 {
		s["person_id"] = g.PersonID
	}
	return s
}

// layMany puts the card for a yes on the desk, in place of the one before.
func (c *CRM) layMany(ctx context.Context, id int64) error {
	m, err := c.theMany(ctx, id)
	if err != nil {
		return err
	}
	if m.Count, err = c.tally(ctx, id); err != nil {
		return err
	}
	lang := or(who.From(ctx).Lang, c.Lang())
	in, _ := json.Marshal(goIn{ID: id, Seen: m.Version})
	_, err = c.Desk.Propose(ctx, desk.Proposal{Op: "sendToMany", Kind: "sendToMany", Input: in, Ref: ref("many", id), For: m.By, Rank: 5, Title: m.named(lang)})
	return err
}

func (c *CRM) asPrepared(ctx context.Context, id int64) (Prepared, error) {
	w, err := c.wholeMany(ctx, id)
	if err != nil {
		return Prepared{}, err
	}
	out := Prepared{ID: id, Title: w.Title, Version: w.Version, To: w.Count.To, Gets: itoa(w.Count.To) + " " + w.Gets, Not: []LeftOut{}, About: w.About, Law: w.Law, Why: w.Why, Texts: w.Texts, Look: w.Look, Proposal: w.Proposal}
	for _, g := range w.Not {
		i := slices.IndexFunc(out.Not, func(l LeftOut) bool { return l.Why == g.Why })
		if i < 0 {
			i, out.Not = len(out.Not), append(out.Not, LeftOut{Why: g.Why})
		}
		if out.Not[i].N++; out.Not[i].N <= 8 {
			out.Not[i].Names = append(out.Not[i].Names, g.Company)
		}
		if g.No == noAsked && g.Free {
			out.Not[i].Free = append(out.Not[i].Free, g.CompanyID)
		}
	}
	return out, nil
}

// bonds is what there is between us and every company.
func (c *CRM) bonds(ctx context.Context) (map[int64]bond, error) {
	type row struct {
		ID    int64  `json:"id"`
		Won   bool   `json:"won"`
		Talks bool   `json:"talks"`
		Spoke string `json:"spoke"`
		Last  string `json:"last"`
	}
	rows, err := store.All[row](ctx, c.DB, `SELECT c.id, EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage='won') AS won, EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage IN ('talking','offer')) AS talks,
		coalesce((SELECT max(at) FROM moment WHERE company_id=c.id AND dir IN ('them','both') AND state<>'off' AND kind<>'enquiry' AND at<=? AND id NOT IN (SELECT moment_id FROM x_booked)),'') AS spoke,
		max(coalesce((SELECT max(at) FROM moment WHERE company_id=c.id AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at<=?),''), coalesce((SELECT max(stage_at) FROM deal WHERE company_id=c.id AND stage='won'),'')) AS last FROM company c`, store.Now(), store.Now())
	out := map[int64]bond{}
	for _, r := range rows {
		out[r.ID] = bond{won: r.Won, talks: r.Spoke != "" && (r.Talks || r.Spoke >= ago(stillWaits)), spoke: r.Spoke != "", last: store.Parse(r.Last)}
	}
	return out, err
}

// pick finds the one person at each company: whoever one last had to do with, and may write to.
func (c *CRM) pick(ctx context.Context, about Topic, xs []Company) ([]Getter, error) {
	bs, err := c.bonds(ctx)
	if err != nil {
		return nil, err
	}
	out, n := []Getter{}, 0
	for _, x := range xs {
		people, err := c.peopleOf(ctx, x.ID)
		if err != nil {
			return nil, err
		}
		g := c.oneAt(ctx, about, x, people, bs[x.ID])
		if n++; g.No != "" {
			n--
		} else if n > manyMost {
			g.No = "most"
		}
		if g.PersonID != 0 {
			if err := c.greetedAs(ctx, &g, x, people); err != nil {
				return nil, err
			}
		}
		out = append(out, g)
	}
	return out, nil
}

// greetedAs says how the one who gets it is written to.
func (c *CRM) greetedAs(ctx context.Context, g *Getter, x Company, people []Person) error {
	i := slices.IndexFunc(people, func(p Person) bool { return p.ID == g.PersonID })
	if i < 0 {
		return fault.Missing("Diesen Menschen", "This person")
	}
	k, err := c.mannerOf(ctx, people[i], x)
	g.Name, g.Way, g.Hello, g.Learned, g.Fixed = people[i].Name, k.Way, k.Hello, k.Learned, k.Fixed
	return err
}

// live is the first address of somebody that leads somewhere.
func (c *CRM) live(ctx context.Context, p Person) string {
	for _, a := range p.Mails {
		if !c.deadEnd(ctx, a) {
			return a
		}
	}
	return ""
}

// oneAt picks among the people of a company, the last contact first. A colleague does not stand in for
// somebody who wants no advertising: that would be a way around their no.
func (c *CRM) oneAt(ctx context.Context, about Topic, x Company, people []Person, b bond) Getter {
	g := Getter{CompanyID: x.ID, Company: x.Name, No: "address"}
	for _, p := range people {
		if len(p.Mails) == 0 {
			continue
		}
		a := c.live(ctx, p)
		no := mayGet(about, x, p, b, time.Now())
		if a == "" && no != "objected" && no != "left" {
			no = "dead"
		}
		if g.PersonID == 0 || no == "" {
			g.PersonID, g.Name, g.Mail, g.No = p.ID, p.Name, or(a, p.Mails[0]), no
		}
		if no == "" || no == "objected" && about != TopicNews {
			break
		}
	}
	return g
}

// whoMay works out anew who may get it: after a change of the text, and before it goes out.
func (c *CRM) whoMay(ctx context.Context, m Many) error {
	gs, err := store.All[Getter](ctx, c.DB, getterCols+`WHERE t.many_id=? AND t.state='' AND t.no NOT IN ('out',?) ORDER BY t.id`, m.ID, noAsked)
	if err != nil {
		return err
	}
	bs, err := c.bonds(ctx)
	if err != nil {
		return err
	}
	had, err := store.All[int64](ctx, c.DB, `SELECT company_id FROM many_to WHERE many_id=? AND state<>''`, m.ID)
	if err != nil {
		return err
	}
	n := len(had)
	for _, g := range gs {
		x, err := c.company(ctx, g.CompanyID)
		if err != nil {
			return err
		}
		people, err := c.peopleOf(ctx, x.ID)
		if err != nil {
			return err
		}
		b := bs[x.ID]
		about := m.About
		if g.Text != "" && sells(g.Subject+"\n"+g.Text) != "" {
			about = strictest(about, TopicOffer)
		}
		now := g
		if i := slices.IndexFunc(people, func(p Person) bool { return p.ID == g.PersonID }); i >= 0 {
			if now.No = mayGet(about, x, people[i], b, time.Now()); !slices.Contains(people[i].Mails, g.Mail) || c.deadEnd(ctx, g.Mail) {
				now.Mail = c.live(ctx, people[i])
			}
			if now.No == "" && now.Mail == "" {
				now.No = "dead"
			}
		} else {
			now.No = "address"
		}
		if now.No != "" && (now.No != "objected" || about == TopicNews) {
			if o := c.oneAt(ctx, about, x, people, b); o.No == "" {
				now.PersonID, now.Mail, now.No = o.PersonID, o.Mail, ""
				if err := c.greetedAs(ctx, &now, x, people); err != nil {
					return err
				}
			}
		}
		if now.No == "" && slices.Contains(had, x.ID) {
			now.No = "twice"
		}
		if now.No == "" {
			if n++; n > manyMost {
				now.No = "most"
			} else {
				had = append(had, x.ID)
			}
		}
		if now.No == g.No && now.PersonID == g.PersonID && now.Mail == g.Mail {
			continue
		}
		s := now.set(m.ID)
		delete(s, "many_id")
		if err := c.DB.Update(ctx, "many_to", g.ID, s); err != nil {
			return err
		}
	}
	return nil
}

// mayAskers says of those who only asked what the law would say to taking them in, by company.
func (c *CRM) mayAskers(ctx context.Context, m Many, gs []Getter, people map[int64][]Person) (map[int64]string, error) {
	var ids []int64
	for _, g := range gs {
		if g.No == noAsked {
			ids = append(ids, g.CompanyID)
		}
	}
	if len(ids) == 0 || m.State != "draft" {
		return nil, nil
	}
	bs, err := c.bonds(ctx)
	if err != nil {
		return nil, err
	}
	xs, err := c.those(ctx, ids)
	out := map[int64]string{}
	for _, x := range xs {
		out[x.ID] = c.oneAt(ctx, m.About, x, people[x.ID], bs[x.ID]).No
	}
	return out, err
}

func (c *CRM) wholeMany(ctx context.Context, id int64) (ManyWhole, error) {
	m, err := c.theMany(ctx, id)
	if err != nil {
		return ManyWhole{}, err
	}
	lang := or(who.From(ctx).Lang, c.Lang())
	w := ManyWhole{Many: m, To: []Getter{}, Not: []Getter{}, Law: m.About.verdict().In(lang), Look: []string{}}
	if w.Count, err = c.tally(ctx, id); err != nil {
		return w, err
	}
	w.Gets = w.Count.gets().In(lang)
	gs, err := store.All[Getter](ctx, c.DB, getterCols+`WHERE t.many_id=? ORDER BY t.no<>'', last_at DESC, t.id`, id)
	if err != nil {
		return w, err
	}
	people, err := store.All[Person](ctx, c.DB, personCols+`WHERE p.company_id IN (SELECT company_id FROM many_to WHERE many_id=?) ORDER BY last_at DESC, p.id`, id)
	if err != nil {
		return w, err
	}
	at := map[int64][]Person{}
	for _, p := range people {
		at[p.CompanyID] = append(at[p.CompanyID], p)
	}
	type back struct {
		To int64 `json:"to"`
		WroteBack
	}
	rs, err := store.All[back](ctx, c.DB, `SELECT t.id AS "to", r.id AS momentId, r.at, coalesce(nullif(r.gist,''),r.title) AS gist, EXISTS (SELECT 1 FROM proposal q WHERE `+wantsOf+`) AS wants,
		coalesce((SELECT max(q.id) FROM proposal q WHERE q.state='open' AND `+wantsOf+`),0) AS card `+answersTo+`WHERE t.many_id=? ORDER BY r.at`, id)
	if err != nil {
		return w, err
	}
	may, err := c.mayAskers(ctx, m, gs, at)
	if err != nil {
		return w, err
	}
	for _, g := range gs {
		for _, r := range rs { // the last one counts
			if r.To == g.ID {
				one := r.WroteBack
				g.Answer = &one
			}
		}
		if m.State == "draft" {
			for _, p := range at[g.CompanyID] {
				if p.ID == g.PersonID || len(p.Mails) == 0 || p.Left != "" {
					continue
				}
				o := Choice{PersonID: p.ID, Name: p.Name, Role: p.Role, LastAt: p.LastAt}
				if p.ObjectedAt != "" {
					o.No = said(ctx, "Möchte keine Mails von euch", "Wants no mail from you")
				}
				g.Others = append(g.Others, o)
			}
		}
		if g.No != "" {
			if g.Why, g.Free = whyNot[g.No].In(lang), g.No == "out"; g.No == noAsked && m.State == "draft" {
				g.Why, g.Free = besideWhy(may[g.CompanyID]).In(lang), may[g.CompanyID] == ""
			}
			w.Not = append(w.Not, g)
			continue
		}
		w.To = append(w.To, g)
	}
	ours, err := c.ours(ctx)
	if err != nil {
		return w, err
	}
	all := ""
	for _, k := range []string{wayDu, waySie, wayEn} { // one and the same in three voices: what one of them says is enough
		if slices.ContainsFunc(w.To, func(g Getter) bool { return g.Way == k && g.Text == "" }) {
			all = m.Texts[k].Subject + "\n" + m.Texts[k].Text
			break
		}
	}
	for _, g := range w.To {
		if g.Text != "" {
			all += "\n" + g.Subject + "\n" + g.Text
		}
	}
	known := m.Said // what a file is called may be said too
	for _, f := range m.Files {
		known += "\n" + f.Name
	}
	for _, u := range unusual(known, all, func(a string) bool { return ours[key(a)] }) {
		w.Look = append(w.Look, u.In(lang))
	}
	if g := gap.FindString(all); g != "" {
		w.Look = append(w.Look, said(ctx, "Hier fehlt noch etwas: ", "Something is still missing here: ")+g)
	}
	if m.State == "draft" {
		bs, err := c.bonds(ctx)
		if err != nil {
			return w, err
		}
		var unsure []string
		for _, g := range w.To {
			if b := bs[g.CompanyID]; b.won && b.last.IsZero() {
				unsure = append(unsure, g.Company)
			}
		}
		if n := len(unsure); n > 0 {
			some := strings.Join(unsure[:min(n, 3)], ", ")
			w.Look = append(w.Look, said(ctx, "Bei "+few(n, "einem", "von ihnen")+" weiß ich nicht, wann ihr zuletzt Kontakt hattet: "+some+map[bool]string{true: " und weitere"}[n > 3]+". Wer seit über zwei Jahren nichts von euch gehört hat, sollte heraus.",
				"With "+few(n, "one", "of them")+" I do not know when you were last in touch: "+some+map[bool]string{true: " and more"}[n > 3]+". Whoever has not heard from you for more than two years should come out."))
		}
	}
	if m.About != TopicNews || slices.ContainsFunc(w.To, func(g Getter) bool { return sells(g.Subject+"\n"+g.Text) != "" }) {
		w.Hints = map[string]string{}
		for _, k := range []string{wayDu, waySie, wayEn} {
			w.Hints[k] = objecting(k, c.address("/stop/probe"))
		}
	}
	sub, name, boxID := me(ctx), who.From(ctx).Name, m.Box
	if m.State != "draft" && m.By != "" {
		sub, name = m.By, c.somebody(ctx, m.By)
		w.From, _ = store.One[string](ctx, c.DB, `SELECT address FROM mailbox WHERE id=?`, m.Box)
	} else if b, err := c.sender(ctx, "", nil); err == nil {
		w.From, name, boxID = b.Address, b.Name, b.ID
	}
	w.Signature = map[string]string{}
	for _, way := range []string{wayDu, waySie, wayEn} {
		w.Signature[way] = signatureFor(way, c.signature(ctx, sub, name))
	}
	w.Minutes, w.Days = c.takes(ctx, boxID, w.Count.Left)
	if w.Writing, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM kit_job WHERE kind='manyeach' AND state IN ('waiting','running') AND key IN (SELECT 'many_to/'||id FROM many_to WHERE many_id=? AND no='')`, id); err != nil {
		return w, err
	}
	w.Proposal, err = store.One[int64](ctx, c.DB, `SELECT coalesce(max(id),0) FROM proposal WHERE ref=? AND op='sendToMany' AND state IN ('open','later','timed','failed')`, ref("many", id))
	return w, err
}

// drafting is a message that can still be changed.
func (c *CRM) drafting(ctx context.Context, id int64) (Many, error) {
	m, err := c.theMany(ctx, id)
	if err == nil && m.State != "draft" {
		err = fault.New(409, "is-out", "Diese Mail ist schon unterwegs. | Was hinaus ist, lässt sich nicht mehr ändern. | Halt sie an, oder schreib eine neue.", "This email is already on its way. | What is out can no longer be changed. | Stop it, or write a new one.").Then("stopMany")
	}
	return m, err
}

type changeManyIn struct {
	ID      int64   `json:"id" jsonschema:"the message's number"`
	Say     string  `json:"say,omitempty" jsonschema:"what should be different, in the person's words"`
	Way     string  `json:"way,omitempty" jsonschema:"with subject and text: which version they typed: du, sie or en"`
	Subject string  `json:"subject,omitempty"`
	Text    string  `json:"text,omitempty" jsonschema:"the whole text of this version, without greeting and closing line"`
	Add     []int64 `json:"addCompanyIds,omitempty" jsonschema:"companies that should get it too"`
	// Files is a pointer because none is a wish too.
	Files *[]int64 `json:"fileIds,omitempty" jsonschema:"all files that should go along, from now on: an empty list takes off what is there"`
}

func (c *CRM) changeMany(ctx context.Context, in changeManyIn) (Prepared, error) {
	m, err := c.drafting(ctx, in.ID)
	if err != nil {
		return Prepared{}, err
	}
	in.Say, in.Text, in.Subject = strings.TrimSpace(in.Say), onlyBody(in.Text), strings.Join(strings.Fields(in.Subject), " ")
	typed, varies := "", m.Varies
	if in.Files != nil {
		if m.Files, err = c.enclosed(ctx, *in.Files); err != nil {
			return Prepared{}, err
		}
	}
	if in.Text != "" || in.Subject != "" {
		old, ok := m.Texts[in.Way]
		if !ok {
			return Prepared{}, fault.Bad("Welche Fassung ist das? | | Nenn du, sie oder en.", "Which version is this? | | It is one of du, sie or en.")
		}
		m.Texts[in.Way], typed = Letters{or(in.Subject, old.Subject), or(in.Text, old.Text)}, in.Way
	}
	if in.Say != "" || typed != "" {
		if err := c.word(ctx, &m, in.Say, typed); err != nil {
			return Prepared{}, err
		}
		if in.Say != "" { // the numbers they named later count as said
			m.Said = m.Said + "\n" + in.Say
		} else {
			m.Said, m.Varies = m.Said+"\n"+m.Texts[typed].Subject+"\n"+m.Texts[typed].Text, varies
		}
	}
	var more []Company
	for _, id := range in.Add {
		x, err := c.company(ctx, id)
		if err != nil {
			return Prepared{}, err
		}
		more = append(more, x)
	}
	rows, err := c.pick(ctx, m.About, more)
	if err != nil {
		return Prepared{}, err
	}
	return c.settleMany(ctx, m, func(ctx context.Context) error {
		if err := c.DB.Update(ctx, "many", m.ID, store.Set{"title": m.Title, "said": m.Said, "about": string(m.About), "why": m.Why, "varies": m.Varies, "texts": js(m.Texts), "files": js(m.Files)}); err != nil {
			return err
		}
		for _, g := range rows {
			if _, _, err := c.DB.Exec(ctx, `DELETE FROM many_to WHERE many_id=? AND company_id=?`, m.ID, g.CompanyID); err != nil {
				return err
			}
			if _, err := c.DB.Insert(ctx, "many_to", g.set(m.ID)); err != nil {
				return err
			}
		}
		if m.Varies == varies && len(rows) == 0 {
			return nil
		}
		if m.Varies != varies {
			if _, _, err := c.DB.Exec(ctx, `UPDATE many_to SET more='', quote='' WHERE many_id=? AND more<>''`, m.ID); err != nil {
				return err
			}
		}
		return c.askEach(ctx, m)
	})
}

// settleMany changes a message, works out who may get it now, and has its card say what it says.
func (c *CRM) settleMany(ctx context.Context, m Many, change func(ctx context.Context) error) (Prepared, error) {
	err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if now, err := c.drafting(ctx, m.ID); err != nil { // the model took its time
			return err
		} else if now.Version != m.Version {
			return seenOld()
		}
		store.Note(ctx, ref("many", m.ID), m.Title)
		if err := change(ctx); err != nil {
			return err
		}
		if err := c.whoMay(ctx, m); err != nil {
			return err
		}
		if err := c.DB.Update(ctx, "many", m.ID, store.Set{"version": m.Version + 1}); err != nil {
			return err
		}
		return c.newCard(ctx, m.ID)
	})
	if err != nil {
		return Prepared{}, err
	}
	return c.asPrepared(ctx, m.ID)
}

// newCard has the card say what the message says now. What an AI changed is a new card, so that a yes said
// before does not count for it; what a person changes on the page they see.
func (c *CRM) newCard(ctx context.Context, id int64) error {
	card, err := store.One[int64](ctx, c.DB, `SELECT coalesce(max(id),0) FROM proposal WHERE ref=? AND op='sendToMany' AND state IN ('open','later','timed','failed')`, ref("many", id))
	if err != nil {
		return err
	}
	if card == 0 || who.From(ctx).Via != who.Page {
		return c.layMany(ctx, id)
	}
	m, err := c.theMany(ctx, id)
	if err != nil {
		return err
	}
	if m.Count, err = c.tally(ctx, id); err != nil {
		return err
	}
	lang := or(who.From(ctx).Lang, c.Lang())
	return c.DB.Update(ctx, "proposal", card, store.Set{"input": js(goIn{ID: id, Seen: m.Version}), "title": m.named(lang), "state": "open", "until": ""})
}

func seenOld() error {
	return fault.New(409, "changed-since", "Die Mail hat sich gerade geändert. | Dein Ja galt der Fassung davor, deshalb ging nichts hinaus. | Schau sie dir noch einmal an.", "The email has just changed. | You said yes to the previous version, so nothing went out. | Have another look at it.").Then("getMany")
}

type changeOneIn struct {
	ID        int64   `json:"id" jsonschema:"the message's number"`
	CompanyID int64   `json:"companyId"`
	Out       *bool   `json:"out,omitempty" jsonschema:"true: they do not get it. false: they do after all"`
	PersonID  int64   `json:"personId,omitempty" jsonschema:"somebody else there"`
	Way       string  `json:"way,omitempty" jsonschema:"how to speak to them from now on: du, sie or en"`
	Subject   *string `json:"subject,omitempty" jsonschema:"a subject only for them"`
	Text      *string `json:"text,omitempty" jsonschema:"a text only for them, with its greeting, without closing line and name; empty: the common one again"`
}

func (c *CRM) changeOne(ctx context.Context, in changeOneIn) (Prepared, error) {
	m, err := c.drafting(ctx, in.ID)
	if err != nil {
		return Prepared{}, err
	}
	g, err := store.One[Getter](ctx, c.DB, getterCols+`WHERE t.many_id=? AND t.company_id=? AND t.state='' ORDER BY t.id LIMIT 1`, m.ID, in.CompanyID)
	if err != nil {
		return Prepared{}, fault.Missing("Diese Firma in der Rundmail", "This company in the message")
	}
	s := store.Set{}
	switch {
	case in.Out != nil && *in.Out:
		s["no"] = "out"
	case in.Out != nil && g.No == noAsked:
		x, err := c.company(ctx, g.CompanyID)
		if err != nil {
			return Prepared{}, err
		}
		got, err := c.pick(ctx, m.About, []Company{x})
		if err != nil {
			return Prepared{}, err
		}
		if got[0].No != "" {
			w := besideWhy(got[0].No)
			return Prepared{}, fault.New(409, "may-not", g.Company+" bekommt diese Mail nicht. | "+w.De+". | Ruf an, oder halt fest, wann und wie sie zugestimmt haben.", g.Company+" does not get this email. | "+w.En+". | Give them a call, or note when and how they agreed.").Then("noteConsent")
		}
		s = got[0].set(m.ID)
	case in.Out != nil && g.No != "" && g.No != "out":
		w := whyNot[g.No]
		return Prepared{}, fault.New(409, "may-not", g.Company+" darf diese Mail nicht bekommen. | "+w.De+". | Ruf an, oder halt fest, wann und wie sie zugestimmt haben.", g.Company+" may not get this email. | "+w.En+". | Give them a call, or note when and how they agreed.").Then("noteConsent")
	case in.Out != nil:
		s["no"] = ""
	}
	if in.PersonID != 0 && in.PersonID != g.PersonID {
		x, err := c.company(ctx, g.CompanyID)
		if err != nil {
			return Prepared{}, err
		}
		people, err := c.peopleOf(ctx, x.ID)
		if err != nil {
			return Prepared{}, err
		}
		people = slices.DeleteFunc(people, func(p Person) bool { return p.ID != in.PersonID })
		if len(people) == 0 {
			return Prepared{}, fault.Missing("Diesen Menschen", "This person")
		}
		if err := c.unwanted(ctx, people[0].Mails, nil); err != nil {
			return Prepared{}, err
		}
		if g.Mail = c.live(ctx, people[0]); g.Mail == "" {
			return Prepared{}, fault.New(409, "no-address", "Von "+people[0].Name+" gibt es hier keine Adresse, die ankommt. | | Trag eine ein, oder nimm jemand anderen dort.", "There is no address here that reaches "+people[0].Name+". | | Add one, or choose somebody else there.").Then("updatePerson")
		}
		g.PersonID = in.PersonID
		if err := c.greetedAs(ctx, &g, x, people); err != nil {
			return Prepared{}, err
		}
		s["person_id"], s["mail"], s["way"], s["hello"], s["learned"], s["fixed"], s["own_subject"], s["own_text"], s["more"], s["quote"] = g.PersonID, g.Mail, g.Way, g.Hello, g.Learned, g.Fixed, "", "", "", ""
	}
	if in.Way != "" && in.Way != g.Way {
		if _, ok := m.Texts[in.Way]; !ok {
			return Prepared{}, fault.Bad("Wie soll ich sie ansprechen? | | Nenn du, sie oder en.", "How should I speak to them? | | Choose du, sie or en.")
		}
		g.Way = in.Way
		s["way"], s["hello"], s["learned"], s["fixed"], s["more"], s["quote"] = in.Way, greet(in.Way, g.Name), "", true, "", ""
		if g.Name == g.Company && !isHuman(g.Name) {
			s["hello"] = greet(in.Way, "")
		}
	}
	put(s, "own_subject", text(in.Subject))
	put(s, "own_text", text(in.Text))
	if in.Text != nil && strings.TrimSpace(*in.Text) == "" {
		s["own_subject"] = ""
	}
	if len(s) == 0 {
		return c.asPrepared(ctx, m.ID)
	}
	return c.settleMany(ctx, m, func(ctx context.Context) error {
		if err := c.DB.Update(ctx, "many_to", g.ID, s); err != nil || m.Varies == "" || s["way"] == nil {
			return err
		}
		return c.askOne(ctx, g.ID)
	})
}

// askEach has the sentence that is only for one of them written for each, where somebody asked for that.
func (c *CRM) askEach(ctx context.Context, m Many) error {
	if m.Varies == "" {
		return nil
	}
	ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM many_to WHERE many_id=? AND no='' AND more=''`, m.ID)
	for _, id := range ids {
		if err := c.askOne(ctx, id); err != nil {
			return err
		}
	}
	return err
}

func (c *CRM) askOne(ctx context.Context, id int64) error {
	return c.Jobs.Add(ctx, "manyeach", ref("many_to", id), one{id}, time.Now().Add(200*time.Millisecond))
}

type only1 struct {
	Sentence string `json:"sentence" jsonschema:"the sentence for this one customer; empty: nothing fits"`
	Quote    string `json:"quote" jsonschema:"what it rests on, copied word for word from what the CRM knows"`
}

// each writes the sentence that is only for one customer. The model sees this one alone, so nothing of
// another gets into it, and a sentence without proof is none.
func (c *CRM) each(ctx context.Context, in one) error {
	g, err := store.One[Getter](ctx, c.DB, getterCols+`WHERE t.id=? AND t.state='' AND t.no='' AND t.own_text=''`, in.ID)
	if err != nil {
		return nil // out by now
	}
	m, err := store.One[Many](ctx, c.DB, manyCols+`WHERE m.id=(SELECT many_id FROM many_to WHERE id=?) AND m.state='draft'`, in.ID)
	if err != nil || m.Varies == "" {
		return nil
	}
	know, err := c.sayable(ctx, g.CompanyID)
	if err != nil {
		return err
	}
	l := m.Texts[g.Way]
	s, err := ai.Ask[only1](ctx, c.AI, ai.Req{What: "many-each", Effort: "low", Msgs: []ai.Msg{{Role: "system", Text: strings.ReplaceAll(c.fill(ctx, eachPrompt), "{{varies}}", m.Varies)},
		{Role: "user", Text: "The way of speaking: " + g.Way + "\n\nThe mail:\n" + g.Hello + "\n\n" + l.Text + "\n\nWhat the CRM knows about " + g.Company + ":\n" + know}}})
	if err != nil {
		return err
	}
	s.Sentence = strings.Join(strings.Fields(s.Sentence), " ")
	if !proven(s.Quote, know) || !onlyFrom(s.Sentence, s.Quote, know) {
		return nil
	}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error { // it belongs to the draft, so to no act of its own
		if err := c.DB.Update(ctx, "many_to", g.ID, store.Set{"more": s.Sentence, "quote": cut(s.Quote, 300)}); err != nil {
			return err
		}
		return nil
	})
}

// onlyFrom says whether a sentence holds nothing that nobody can vouch for: a link, an address, or a number
// that does not stand in its proof.
func onlyFrom(s, quote, know string) bool {
	if s == "" || len([]rune(s)) > 240 || gap.MatchString(s) || anyLink.MatchString(s) || aMail.MatchString(s) || iban.MatchString(s) {
		return false
	}
	for _, f := range figures.FindAllString(s, -1) {
		if !contains(figures.FindAllString(quote, -1), f) && !contains(figures.FindAllString(know, -1), f) {
			return false
		}
	}
	return true
}

// sayable is what may stand in a mail to a customer: what they told us and what was promised, not what we
// think of them.
func (c *CRM) sayable(ctx context.Context, company int64) (string, error) {
	w, err := c.whole(ctx, companyID{ID: company})
	if err != nil {
		return "", err
	}
	var s strings.Builder
	for _, d := range w.Deals {
		if d.Runs {
			s.WriteString("They buy from us: " + d.Title + "\n")
		}
	}
	for _, f := range w.Facts {
		s.WriteString("Fact: " + f.Key + ": " + f.Value + ". They said: " + f.Quote + "\n")
	}
	for _, p := range w.Promises {
		if p.State == Open {
			s.WriteString(map[bool]string{true: "We promised: ", false: "They promised: "}[p.Ours] + p.Text + ". Said as: " + p.Quote + "\n")
		}
	}
	ms, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.kind='mail' AND m.text<>'' AND m.state IN ('here','sent') AND m.thread NOT LIKE 'many:%' ORDER BY m.at DESC LIMIT 4`, company)
	for _, m := range ms {
		s.WriteString("\n--- " + day(m.At) + map[bool]string{true: ", we wrote:\n", false: ", they wrote:\n"}[m.Dir == "us"] + cut(m.Text, 1200) + "\n")
	}
	return s.String(), err
}
