package crm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-smtp"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// A message to many goes out through somebody's own mailbox, one mail after another. Its provider sets the
// pace: ordinary ones take about a hundred an hour and some hundred a day before they lock an account
// (December 2026: Yahoo and many web hosts around 100 an hour, IONOS 50 an hour for a new contract, Gmail
// 100 a day over SMTP for private accounts, Microsoft 365 30 a minute). So it stays well below all of them.
//
// Each mail is marked before it is handed over. Whatever breaks when, nobody gets it twice: a mail that was
// being handed over when the program stopped counts as sent, and says that nobody knows.

const (
	pace   = 40 * time.Second // between two mails
	perDay = 150              // for each mailbox
)

type goIn struct {
	ID   int64  `json:"id" jsonschema:"the message's number"`
	Seen int    `json:"seen" jsonschema:"the version (getMany) the person said yes to"`
	From string `json:"from,omitempty" jsonschema:"which of our mailboxes sends it; left out: the person's own"`
}

// OnItsWay is a message to many that has begun.
type OnItsWay struct {
	ID      int64  `json:"id"`
	To      int    `json:"to" jsonschema:"how many get it"`
	Leaves  string `json:"leaves" jsonschema:"when the first one goes out; undo reaches it until then, stopMany the rest"`
	Minutes int    `json:"minutes" jsonschema:"about how long it takes until the last one is out"`
	Days    int    `json:"days"`
}

// takes says how long n mails need from this mailbox, and over how many days they are spread.
func (c *CRM) takes(ctx context.Context, box int64, n int) (minutes, days int) {
	if n <= 0 {
		return 0, 1
	}
	today := max(0, perDay-c.wentToday(ctx, box))
	if n > today {
		days = (n - today + perDay - 1) / perDay
	}
	return int((time.Duration(n)*pace + 59*time.Second) / time.Minute), days + 1
}

func (c *CRM) wentToday(ctx context.Context, box int64) int {
	n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM many_to t JOIN many m ON m.id=t.many_id WHERE m.mailbox_id=? AND t.state<>'' AND t.at>=?`, box, store.Time(c.midnight(0)))
	return n
}

// midnight begins a day where the company is.
func (c *CRM) midnight(add int) time.Time {
	n := time.Now().In(c.Config.Zone)
	return time.Date(n.Year(), n.Month(), n.Day()+add, 0, 0, 0, 0, c.Config.Zone)
}

// going is a message to many that can go out now, or why it cannot.
func (c *CRM) going(ctx context.Context, in goIn) (Many, error) {
	m, err := c.theMany(ctx, in.ID)
	if err != nil {
		return m, err
	}
	switch {
	case m.State == "going":
		return m, fault.New(409, "is-out", "Diese Mail ist schon unterwegs. | Jeder bekommt sie nur einmal. | Schau dir an, wie weit sie ist.", "This email is already on its way. | Everybody gets it only once. | See how far it has got.").Then("getMany")
	case m.State == "done" || m.State == "off":
		return m, fault.New(409, "decided", "Diese Rundmail ist abgeschlossen. | | Schreib eine neue, wenn es noch etwas zu sagen gibt.", "This message is finished. | | Write a new one if there is more to say.").Then("prepareToMany")
	case in.Seen != m.Version:
		return m, seenOld()
	}
	w, err := c.wholeMany(ctx, m.ID)
	if err == nil && w.Writing > 0 {
		err = fault.New(409, "still-writing", "Einen Moment noch. | Ich schreibe gerade die Sätze, die nur für einzelne sind. | In einer Minute kann sie hinaus.", "One moment. | I am still writing the sentences that are only for some of them. | It can go out in a minute.")
	}
	return m, err
}

// manyText is what somebody reads before they say yes to it outside the app: the text in every way of speaking it has.
func (c *CRM) manyText(ctx context.Context, in goIn) string {
	m, err := c.theMany(ctx, in.ID)
	if err != nil {
		return ""
	}
	var all []string
	for _, way := range slices.Sorted(maps.Keys(m.Texts)) {
		all = append(all, strings.TrimSpace(m.Texts[way].Subject+"\n\n"+m.Texts[way].Text))
	}
	return strings.Join(all, "\n\n—\n\n")
}

func (c *CRM) sendToMany(ctx context.Context, in goIn) (OnItsWay, error) {
	m, err := c.going(ctx, in)
	if err != nil {
		return OnItsWay{}, err
	}
	b, err := c.sender(ctx, in.From, nil)
	if err != nil {
		return OnItsWay{}, err
	}
	leaves := time.Now().Add(c.Leave)
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.whoMay(ctx, m); err != nil {
			return err
		}
		if m.Count, err = c.tally(ctx, m.ID); err != nil {
			return err
		}
		if m.Count.Left == 0 {
			return fault.New(409, "nobody-left", "Da ist niemand mehr, der sie bekommt. | Alle sind herausgenommen, oder sie dürfen diese Mail nicht bekommen. | Nimm jemanden wieder dazu, oder ändere den Text.", "There is nobody left to get it. | All of them were taken out, or may not get this email. | Put somebody back in, or change the text.")
		}
		store.Note(ctx, ref("many", m.ID), m.Title)
		s := store.Set{"state": "going", "fault": "", "waits": 0, "mailbox_id": b.ID, "by_sub": me(ctx)}
		if m.Started == "" {
			s["started_at"] = store.Now()
		}
		if err := c.DB.Update(ctx, "many", m.ID, s); err != nil {
			return err
		}
		if err := c.Desk.Drop(ctx, ref("many", m.ID), ""); err != nil { // its question is answered
			return err
		}
		return c.Jobs.Add(ctx, "many", ref("many", m.ID), one{m.ID}, leaves)
	})
	if err != nil {
		return OnItsWay{}, err
	}
	time.AfterFunc(c.Leave+100*time.Millisecond, c.Jobs.Poke)
	out := OnItsWay{ID: m.ID, To: m.Count.Left, Leaves: store.Time(leaves)}
	out.Minutes, out.Days = c.takes(ctx, b.ID, out.To)
	return out, nil
}

func (c *CRM) stopMany(ctx context.Context, in manyID) (Many, error) {
	m, err := c.theMany(ctx, in.ID)
	if err != nil {
		return m, err
	}
	if m.State != "going" && m.State != "held" {
		return m, fault.New(409, "not-going", "Diese Rundmail läuft gerade nicht. | | ", "This message is not going out right now. | | ")
	}
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		store.Note(ctx, ref("many", m.ID), m.Title)
		if err := c.DB.Update(ctx, "many", m.ID, store.Set{"state": "stopped", "fault": "", "done_at": store.Now()}); err != nil {
			return err
		}
		if _, err := c.Jobs.Drop(ctx, "many", ref("many", m.ID)); err != nil {
			return err
		}
		if err := c.Desk.Drop(ctx, ref("many", m.ID), ""); err != nil {
			return err
		}
		return c.tellLater(ctx, m.ID)
	})
	if err != nil {
		return m, err
	}
	if m, err = c.theMany(ctx, m.ID); err == nil {
		m.Count, err = c.tally(ctx, m.ID)
	}
	return m, err
}

// goOn sends the next mail of a message, and comes back for the one after it.
func (c *CRM) goOn(ctx context.Context, in one) error {
	m, err := c.theMany(ctx, in.ID)
	if err != nil || m.State != "going" {
		return nil // taken back or stopped
	}
	// The program stopped while this one was handed over. Better one too few than somebody twice.
	if _, _, err := c.DB.Exec(ctx, `UPDATE many_to SET state='unsure' WHERE many_id=? AND state='sending'`, m.ID); err != nil {
		return err
	}
	if c.wentToday(ctx, m.Box) >= perDay {
		return jobs.Again{At: c.midnight(1).Add(8 * time.Hour)}
	}
	g, err := store.One[Getter](ctx, c.DB, getterCols+`WHERE t.many_id=? AND t.state='' AND t.no='' ORDER BY t.id LIMIT 1`, m.ID)
	if errors.Is(err, store.ErrNone) {
		return c.allOut(ctx, m)
	}
	if err != nil {
		return err
	}
	if no, err := c.stillMay(ctx, m, &g); err != nil {
		return err
	} else if no != "" {
		if err := c.DB.Update(ctx, "many_to", g.ID, store.Set{"no": no}); err != nil {
			return err
		}
		return jobs.Again{At: time.Now()}
	}
	b, err := c.mailbox(ctx, m)
	if err != nil {
		return c.stuck(ctx, m, g, err)
	}
	token := secret()
	subject, text := manyMail(m, g)
	g.MailID = mail.NewID(b.Address)
	if err := c.DB.Update(ctx, "many_to", g.ID, store.Set{"state": "sending", "mail": g.Mail, "mail_id": g.MailID, "stop": hashOf(token), "at": store.Now()}); err != nil {
		return err
	}
	hint := c.hintFor(m, g, token)
	out := mail.Out{ID: g.MailID, To: []mail.Who{{Name: g.Name, Address: g.Mail}}, Subject: subject, Text: signed(text, signatureFor(g.Way, c.signature(ctx, m.By, b.Name)), hint)}
	if hint != "" {
		out.Unsubscribe = []string{c.address("/stop/" + token), "mailto:" + b.Address + "?subject=Abmelden"}
	}
	if out.Files, err = c.carried(ctx, m.Files); err != nil {
		return c.stuck(ctx, m, g, err)
	}
	ctx = context.WithoutCancel(ctx) // from here on it is sent and noted, also while the program ends
	file, err := c.deliver(ctx, b, out)
	if err != nil {
		return c.stuck(ctx, m, g, err)
	}
	if err := c.went(ctx, m, g, b, subject, strings.TrimSpace(text+"\n\n"+hint)); err != nil {
		return err
	}
	if err := file(); err != nil {
		c.Log.Warn("the sent mail has no copy in the mailbox", "error", err)
	}
	return c.afterThis(ctx, m)
}

// afterThis comes back for the next one, or finishes when there is none.
func (c *CRM) afterThis(ctx context.Context, m Many) error {
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM many_to WHERE many_id=? AND state='' AND no=''`, m.ID); err != nil || n == 0 {
		if err == nil {
			err = c.allOut(ctx, m)
		}
		return err
	}
	if c.Pace < 5*time.Second { // sooner than the jobs look by themselves
		time.AfterFunc(c.Pace+20*time.Millisecond, c.Jobs.Poke)
	}
	return jobs.Again{At: time.Now().Add(c.Pace)}
}

// mailbox is what this message goes out from.
func (c *CRM) mailbox(ctx context.Context, m Many) (box, error) {
	b, err := store.One[Mailbox](ctx, c.DB, boxCols+`WHERE b.id=?`, m.Box)
	if err != nil {
		return box{}, fault.New(409, "mailbox-gone", "Das Postfach ist nicht mehr verbunden. | | Verbinde es in den Einstellungen wieder.", "This mailbox is no longer connected. | | Connect it again in the settings.").Then("connectMailbox")
	}
	return box{ID: b.ID, Name: or(b.Name, c.somebody(ctx, m.By)), Address: b.Address}, nil
}

// deliver gives a mail to its mail server, and answers with what lays the copy into the mailbox.
func (c *CRM) deliver(ctx context.Context, b box, out mail.Out) (func() error, error) {
	if c.post != nil {
		return func() error { return nil }, c.post(ctx, out)
	}
	if c.Demo {
		return func() error { return nil }, nil
	}
	x, err := c.open(ctx, b.ID)
	if err != nil {
		return nil, err
	}
	raw, err := x.Send(ctx, out)
	return func() error { return x.File(ctx, raw, out.ID) }, err
}

// carried reads the files that go along.
func (c *CRM) carried(ctx context.Context, fs []Attached) (out []mail.Attachment, err error) {
	for _, f := range fs {
		x, data, err := c.Files.Read(ctx, f.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, mail.Attachment{Name: x.Name, Mime: x.Mime, Data: data})
	}
	return out, nil
}

// manyMail is what one of them gets: greeted as always, the text in their way of speaking, and what is only
// for them.
func manyMail(m Many, g Getter) (subject, text string) {
	l := m.Texts[g.Way]
	if g.Text != "" {
		return or(g.Subject, l.Subject), g.Text
	}
	text = g.Hello + "\n\n" + l.Text
	if g.More != "" {
		text += "\n\n" + g.More
	}
	return or(g.Subject, l.Subject), text
}

// hintFor is the line on the right to object, where the law wants it.
func (c *CRM) hintFor(m Many, g Getter, token string) string {
	if m.About == TopicNews && sells(g.Subject+"\n"+g.Text) == "" {
		return ""
	}
	return objecting(g.Way, c.address("/stop/"+token))
}

// signed puts the signature below, and the right to object apart from all the rest.
func signed(text, signature, hint string) string {
	return strings.TrimSpace(text + "\n\n" + signature + "\n\n" + hint)
}

// stillMay looks once more, right before: somebody may have said no a minute ago.
func (c *CRM) stillMay(ctx context.Context, m Many, g *Getter) (string, error) {
	if g.PersonID == 0 {
		return "address", nil
	}
	p, err := c.person(ctx, g.PersonID)
	if err != nil {
		return "", err
	}
	if !slices.Contains(p.Mails, g.Mail) {
		if g.Mail = c.live(ctx, p); g.Mail == "" {
			return "address", nil
		}
	}
	if err := c.unwanted(ctx, []string{g.Mail}, nil); err != nil {
		if fault.Of(err).Code == "objected" {
			return "objected", nil
		}
		return "", err
	}
	if c.deadEnd(ctx, g.Mail) {
		return "dead", nil
	}
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM many_to WHERE many_id=? AND id<>? AND state<>'' AND (mail=? OR company_id=?)`, m.ID, g.ID, g.Mail, g.CompanyID); err != nil || n > 0 {
		return "twice", err
	}
	return "", nil
}

// went keeps a mail that is out where one looks for it: at its company, as one line of the one message.
func (c *CRM) went(ctx context.Context, m Many, g Getter, b box, subject, text string) error {
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		id, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": g.CompanyID, "kind": string(Mail), "dir": "us", "at": store.Now(), "title": subject, "text": text, "gist": m.Title, "files": js(m.Files),
			"source": "mail:" + g.MailID, "thread": ofMany(m.ID), "heads": js(Heads{From: mail.Who{Name: b.Name, Address: b.Address}, To: []mail.Who{{Name: g.Name, Address: g.Mail}}}), "mailbox_id": b.ID, "by_sub": m.By, "state": "sent"})
		if err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_read VALUES (?)`, id); err != nil { // we know what is in it
			return err
		}
		if err := c.with(ctx, id, []int64{g.PersonID}); err != nil {
			return err
		}
		if err := c.DB.Update(ctx, "many_to", g.ID, store.Set{"state": "sent", "moment_id": id}); err != nil {
			return err
		}
		return c.DB.Update(ctx, "many", m.ID, store.Set{"fault": "", "waits": 0})
	})
}

// ofMany marks a mail as one of many. It is no word to this one customer, so it does not count as contact,
// waits for no answer and says nothing about how one writes to them.
func ofMany(many int64) string { return fmt.Sprintf("many:%d", many) }

var (
	// tooMany is a provider that wants a pause, noSpam one that takes us for a nuisance.
	tooMany = regexp.MustCompile(`(?i)quota|limit|too many|exceed|\brate\b|throttl|5\.4\.5|5\.7\.232|5\.2\.252`)
	noSpam  = regexp.MustCompile(`(?i)spam|blocked|blacklist|block ?list|reputation|suspicious|5\.7\.350|abuse|unsolicited`)
)

// stuck sorts out why a mail did not go. What concerns one address stays with it. What concerns the mailbox
// is said once: it waits by itself where that helps, and otherwise stands still until somebody looks.
func (c *CRM) stuck(ctx context.Context, m Many, g Getter, err error) error {
	f := fault.Of(err)
	c.Log.Warn("a mail to many", "many", m.ID, "to", g.ID, "code", f.Code, "error", err)
	ctx = context.WithoutCancel(ctx)
	var smtpErr *smtp.SMTPError
	var line *net.OpError
	var name *net.DNSError
	answered := errors.As(err, &smtpErr)
	sure := answered || f.Code != "mailbox-away" || errors.As(err, &line) && line.Op == "dial" || errors.As(err, &name)
	put := func(state string) error {
		s := store.Set{"state": state}
		if state == "" {
			s["mail_id"], s["stop"], s["at"] = "", "", ""
		}
		return c.DB.Update(ctx, "many_to", g.ID, s)
	}
	said := ""
	if answered {
		e := smtpErr.EnhancedCode
		said = fmt.Sprintf("%s %d.%d.%d", smtpErr.Message, e[0], e[1], e[2])
	}
	switch {
	case !sure: // the line broke while it went out
		if err := put("unsure"); err != nil {
			return err
		}
		return c.wait(ctx, m, f)
	case answered && noSpam.MatchString(said):
		if err := put(""); err != nil {
			return err
		}
		return c.hold(ctx, m, fault.New(502, "taken-for-spam", "Dein Mailanbieter hält das für unerwünschte Post. | Er nimmt gerade nichts mehr davon an. Was schon hinaus ist, bleibt hinaus. | Warte am besten bis morgen. Sieht er es dann noch so, frag dort nach.", "Your mail provider thinks this is spam. | It accepts no more of it right now. What has gone out has gone out. | It is best to wait until tomorrow. If nothing changes, ask them.").With(err))
	case answered && tooMany.MatchString(said) && (smtpErr.Code/100 == 5 || m.Waits >= 4): // an hour's limit is over sooner
		if err := put(""); err != nil {
			return err
		}
		if m.Waits >= 7 {
			return c.hold(ctx, m, f)
		}
		at := c.midnight(1).Add(8 * time.Hour)
		return c.pause(ctx, m, at, fault.New(502, "limit", "Dein Mailanbieter nimmt heute keine weiteren an. | Das ist seine Grenze für einen Tag. Es geht nichts verloren. | Morgen um 8 geht es von selbst weiter.", "Your mail provider accepts no more today. | That is its limit for a day. Nothing is lost. | It carries on by itself tomorrow at 8.").With(err))
	case f.Code == "mailbox-away":
		if err := put(""); err != nil {
			return err
		}
		return c.wait(ctx, m, f)
	case f.Code == "mail-refused":
		if err := put("refused"); err != nil {
			return err
		}
		last, err := store.All[string](ctx, c.DB, `SELECT state FROM many_to WHERE many_id=? AND state<>'' ORDER BY at DESC, id DESC LIMIT 3`, m.ID)
		if err != nil {
			return err
		}
		if len(last) == 3 && !slices.ContainsFunc(last, func(s string) bool { return s != "refused" }) { // it is not the addresses
			return c.hold(ctx, m, f)
		}
		return c.afterThis(ctx, m)
	}
	if err := put(""); err != nil {
		return err
	}
	return c.hold(ctx, m, f)
}

// wait tries again by itself, after longer and longer pauses. After some hours somebody should know.
func (c *CRM) wait(ctx context.Context, m Many, f *fault.Fault) error {
	if m.Waits >= 8 {
		return c.hold(ctx, m, f)
	}
	return c.pause(ctx, m, time.Now().Add(min(2*time.Minute<<m.Waits, time.Hour)), f)
}

func (c *CRM) pause(ctx context.Context, m Many, until time.Time, f *fault.Fault) error {
	if err := c.DB.Update(ctx, "many", m.ID, store.Set{"waits": m.Waits + 1, "fault": js(Halt{Said: f.Both(), Until: store.Time(until)})}); err != nil {
		return err
	}
	return jobs.Again{At: until}
}

// hold stops until somebody says that it goes on, and says why, once.
func (c *CRM) hold(ctx context.Context, m Many, f *fault.Fault) error {
	s := f.Both()
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.DB.Update(ctx, "many", m.ID, store.Set{"state": "held", "fault": js(Halt{Said: s})}); err != nil {
			return err
		}
		n, err := c.tally(ctx, m.ID)
		if err != nil {
			return err
		}
		in, _ := json.Marshal(goIn{ID: m.ID, Seen: m.Version})
		_, err = c.Desk.Propose(ctx, desk.Proposal{Op: "sendToMany", Kind: heldMany, Input: in, Ref: ref("many", m.ID), For: m.By, Rank: 100,
			Title: words.T{De: "Steht still: " + m.Title, En: "On hold: " + m.Title}.Both(), Why: strings.Join(strings.Fields(s.Error+" "+s.Detail+" "+s.Next), " "),
			Without: words.T{De: itoa(n.Left) + " bekommen die Mail dann nicht.", En: itoa(n.Left) + " will not get the mail then."}.Both()})
		return err
	})
}

// allOut ends it. What came of it is told once, when most who answer have done so.
func (c *CRM) allOut(ctx context.Context, m Many) error {
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.DB.Update(ctx, "many", m.ID, store.Set{"state": "done", "fault": "", "done_at": store.Now()}); err != nil {
			return err
		}
		return c.tellLater(ctx, m.ID)
	})
}

const (
	stepMany = "manyDone" // what came of a message to many
	heldMany = "manyHeld" // one that stands still, and whether it goes on
)

func (c *CRM) tellLater(ctx context.Context, id int64) error {
	return c.Jobs.Add(ctx, "manysum", ref("many", id), one{id}, c.midnight(3).Add(8*time.Hour))
}

// sumUp tells what came of it: one calm card, once.
func (c *CRM) sumUp(ctx context.Context, in one) error {
	m, err := c.theMany(ctx, in.ID)
	if err != nil || m.State != "done" && m.State != "stopped" {
		return nil
	}
	if m.Count, err = c.tally(ctx, m.ID); err != nil || m.Count.Sent == 0 {
		return err
	}
	ctx = act(ctx, "prepare", "Zusammengefasst, was aus der Rundmail wurde", "Summed up what came of the email")
	store.Note(ctx, ref("many", m.ID), m.Title)
	raw, _ := json.Marshal(manyID{m.ID})
	_, err = c.Desk.Propose(ctx, desk.Proposal{Kind: stepMany, Input: raw, Ref: ref("many", m.ID), For: m.By, Rank: 1, Title: m.Title, Why: m.Count.says().Both()})
	return err
}

// says is what came of a message, in a sentence or two.
func (t Tally) says() words.T {
	n := func(n int, one, many string) string {
		if n == 1 {
			return one
		}
		return strings.ReplaceAll(many, "#", itoa(n))
	}
	out := words.T{De: n(t.Sent, "Eine Firma hat sie bekommen", "# Firmen haben sie bekommen"), En: n(t.Sent, "One company got it", "# companies got it")}
	switch {
	case t.Answered == 0:
		out.De, out.En = out.De+", geantwortet hat niemand.", out.En+", and nobody answered."
	default:
		out.De, out.En = out.De+", "+n(t.Answered, "eine hat geantwortet.", "# haben geantwortet."), out.En+", "+n(t.Answered, "one answered.", "# answered.")
		if t.Wants > 0 {
			out.De, out.En = out.De+n(t.Wants, " Eine davon möchte etwas.", " # davon möchten etwas."), out.En+n(t.Wants, " One of them wants something.", " # of them want something.")
		}
	}
	if t.Dead > 0 {
		out.De, out.En = out.De+n(t.Dead, " Eine Adresse gibt es nicht mehr.", " # Adressen gibt es nicht mehr."), out.En+n(t.Dead, " One address no longer exists.", " # addresses no longer exist.")
	}
	return out
}

// manyDecided does what follows from a no to a message: it is dropped.
func (c *CRM) manyDecided(ctx context.Context, p desk.Proposal) error {
	if p.State != "no" {
		return nil
	}
	m, err := c.theMany(ctx, number(p.Ref, "many/"))
	if err != nil {
		return nil // taken back
	}
	switch m.State {
	case "draft":
		return c.DB.Update(ctx, "many", m.ID, store.Set{"state": "off"})
	case "held": // the rest does not get it
		if err := c.DB.Update(ctx, "many", m.ID, store.Set{"state": "stopped", "fault": "", "done_at": store.Now()}); err != nil {
			return err
		}
		return c.tellLater(ctx, m.ID)
	}
	return nil
}

type tryIn struct {
	ID        int64 `json:"id" jsonschema:"the message's number"`
	CompanyID int64 `json:"companyId,omitempty" jsonschema:"whose mail; left out: the first one"`
}

// Tried is a sample that went to oneself.
type Tried struct {
	To string `json:"to"`
}

func (c *CRM) tryMany(ctx context.Context, in tryIn) (Tried, error) {
	w, err := c.wholeMany(ctx, in.ID)
	if err != nil {
		return Tried{}, err
	}
	i := slices.IndexFunc(w.To, func(g Getter) bool { return in.CompanyID == 0 || g.CompanyID == in.CompanyID })
	if i < 0 {
		return Tried{}, fault.Missing("Diese Firma in der Rundmail", "This company in the message")
	}
	b, err := c.sender(ctx, "", nil)
	if err != nil {
		return Tried{}, err
	}
	store.Note(ctx, ref("many", w.ID), w.Title)
	subject, text := manyMail(w.Many, w.To[i])
	out := mail.Out{ID: mail.NewID(b.Address), To: []mail.Who{{Name: b.Name, Address: b.Address}}, Subject: words.T{De: "Probe: ", En: "Sample: "}.In(or(who.From(ctx).Lang, c.Lang())) + subject, Text: signed(text, w.Signature[or(w.To[i].Way, waySie)], c.hintFor(w.Many, w.To[i], "probe"))}
	if out.Files, err = c.carried(ctx, w.Files); err != nil {
		return Tried{}, err
	}
	if _, err := c.deliver(ctx, b, out); err != nil {
		return Tried{}, err
	}
	return Tried{To: b.Address}, nil
}

// signsOut hears a short no that comes back to a message to many, without a model. A longer one is read
// like every mail.
func (c *CRM) signsOut(ctx context.Context, company, moment int64) error {
	m, err := c.moment(ctx, moment)
	if err != nil {
		return err
	}
	q := signsOff(m.Title, m.Text)
	if q == "" {
		return nil
	}
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM many_to WHERE state<>'' AND (mail=? OR company_id=?)`, strings.ToLower(m.Heads.From.Address), company); err != nil || n == 0 {
		return err
	}
	x, err := c.company(ctx, company)
	if err != nil {
		return err
	}
	return c.objects(ctx, x, m, q)
}
