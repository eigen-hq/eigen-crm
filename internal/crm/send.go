package crm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Meet is a meeting to invite to.
type Meet struct {
	Title   string  `json:"title"`
	Start   op.Time `json:"start" jsonschema:"when, 2027-01-05 10:00, local"`
	Minutes int     `json:"minutes,omitempty" jsonschema:"30 when left out"`
	Place   string  `json:"place,omitempty" jsonschema:"an address, a phone number or a link"`
}

type mailIn struct {
	CompanyID int64    `json:"companyId"`
	To        []string `json:"to" jsonschema:"their addresses"`
	Cc        []string `json:"cc,omitempty"`
	Subject   string   `json:"subject"`
	Text      string   `json:"text" jsonschema:"the whole mail with its greeting, but without a closing line and name: those are added"`
	Bye       string   `json:"bye,omitempty" jsonschema:"the closing line, such as Best regards, only where the one in their signature does not fit the mail's language or tone"`
	ReplyTo   int64    `json:"replyTo,omitempty" jsonschema:"the number of the mail (moment) this answers"`
	FileIDs   []int64  `json:"fileIds,omitempty" jsonschema:"files to attach"`
	Missing   []string `json:"missing,omitempty" jsonschema:"papers they asked for that are neither among ours (listPapers) nor attached, each in one to three words: the card asks the person for them, and the mail does not leave before"`
	Later     string   `json:"later,omitempty" jsonschema:"with missing: the whole mail once more as it reads when they cannot go along now, honest about it, such as: I send it as soon as I have it"`
	Meeting   *Meet    `json:"meeting,omitempty" jsonschema:"an invitation that goes along; it lands in their calendar"`
	MeetingID int64    `json:"meetingId,omitempty" jsonschema:"this mail tells them that a meeting (moment) has moved or is called off: the invitation they have changes along"`
	PromiseID int64    `json:"promiseId,omitempty" jsonschema:"the promise of ours this mail keeps"`
	From      string   `json:"from,omitempty" jsonschema:"which of our mailboxes sends it; left out: the one that fits"`
	Basis     Basis    `json:"basis,omitempty" jsonschema:"only for people who never wrote to us: why a mail is fine. consent: noted with noteConsent. no-ad: it offers and sells nothing, such as something they asked for. A discount, a sample or an invitation to try is advertising"`
}

// Sent is a mail on its way.
type Sent struct {
	Moment Moment `json:"moment"`
	Leaves string `json:"leaves" jsonschema:"when it goes out; undo reaches it until then"`
}

// sameMail says whether a mail asks the same as one that waits: it answers the same mail, tells of the same
// meeting, keeps the same promise, or goes to the same people about the same matter. Anything else is a
// second mail, and both wait.
func sameMail(_ context.Context, waits, now mailIn) bool {
	if waits.CompanyID != now.CompanyID || waits.ReplyTo != now.ReplyTo || waits.MeetingID != now.MeetingID {
		return false
	}
	if now.ReplyTo != 0 || now.MeetingID != 0 || now.PromiseID != 0 && now.PromiseID == waits.PromiseID {
		return true
	}
	to := func(m mailIn) []string {
		l, _ := addresses(m.To)
		slices.Sort(l)
		return l
	}
	return slices.Equal(to(waits), to(now)) && strings.EqualFold(strings.TrimSpace(waits.Subject), strings.TrimSpace(now.Subject))
}

func (c *CRM) sending() {
	op.Add(c.R, op.Op{Name: "sendMail", Kind: op.Reach, Title: words.T{De: "Mail gesendet", En: "Sent an email"}, Does: words.T{De: "Mail senden", En: "Send an email"},
		About: "Sends a mail to people at a company, from the mailbox of the colleague who says yes. As an answer with replyTo, with files (our own papers, such as the price list: fileId from listPapers), or with an invitation to a meeting. Write it the way this company's people write: short, concrete, in the recipient's language, one question or one next step. Never promise what nobody said."},
		c.sendMail, op.Card(func(ctx context.Context, in mailIn) (string, string) {
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return "", ""
			}
			to := c.toWhom(ctx, x, in)
			if in.Meeting != nil {
				return said(ctx, "Einladung an "+to, "Invitation to "+to), ref("company", x.ID)
			}
			if in.ReplyTo != 0 {
				return said(ctx, "Antwort an "+to, "Reply to "+to), ref("company", x.ID)
			}
			return said(ctx, "Mail an "+to, "Email to "+to), ref("company", x.ID)
		}), op.Right(c.putRight), op.Again(sameMail), op.Try(c.sendable), op.Reads(c.mailText))
	jobs.Handle(c.Jobs, "send", 2, 1, c.goOut)
}

// toWhom names who gets a mail, all of them: one says yes to every name on a card.
func (c *CRM) toWhom(ctx context.Context, x Company, in mailIn) string {
	names, theirs := []string{}, false
	for _, a := range append(slices.Clone(in.To), in.Cc...) {
		a = strings.ToLower(strings.TrimSpace(a))
		p, err := store.One[Person](ctx, c.DB, personCols+`JOIN address ad ON ad.person_id=p.id WHERE ad.mail=?`, a)
		switch {
		case err != nil:
			names = append(names, a)
		case p.CompanyID == x.ID:
			names, theirs = append(names, p.Name), true
		default:
			names = append(names, p.Name+" ("+p.Company+")")
		}
	}
	to := x.Name
	if len(names) > 0 {
		if to = names[0]; theirs && len(names) == 1 {
			to += ", " + x.Name
		}
	}
	switch n := len(names); {
	case n == 2:
		to += said(ctx, " und ", " and ") + names[1]
	case n > 2:
		to += said(ctx, " und "+itoa(n-1)+" weitere", " and "+itoa(n-1)+" more")
	}
	return to
}

// outgoing puts a mail in order and says what it is about, or why it may not go to them.
func (c *CRM) outgoing(ctx context.Context, in *mailIn) (x Company, answers *Moment, err error) {
	if x, err = c.company(ctx, in.CompanyID); err != nil {
		return x, nil, err
	}
	if in.To, err = addresses(in.To); err != nil {
		return x, nil, err
	}
	if in.Cc, err = addresses(in.Cc); err != nil {
		return x, nil, err
	}
	in.Cc = slices.DeleteFunc(in.Cc, func(a string) bool { return slices.Contains(in.To, a) })
	if len(in.To) == 0 {
		return x, nil, fault.Bad("An wen geht die Mail? | | Nenn eine Adresse.", "Who is this email for? | | Give me an address.")
	}
	if in.Text = strings.TrimSpace(in.Text); in.Text == "" {
		return x, nil, fault.Bad("Die Mail ist noch leer. | | Schreib etwas hinein, oder lass sie mich schreiben.", "This email is still empty. | | Write something, or let me write it.")
	}
	if in.ReplyTo != 0 {
		m, err := c.moment(ctx, in.ReplyTo)
		if err != nil {
			return x, nil, err
		}
		if m.CompanyID != x.ID { // what they wrote would stand below it
			return x, nil, fault.New(409, "other-company",
				"Diese Antwort gehört zu einer anderen Firma. | Darunter stünde, was "+m.Company+" euch geschrieben hat. | Schreib "+x.Name+" eine eigene Mail.",
				"This reply belongs to another company. | It would quote what "+m.Company+" wrote to you. | Write "+x.Name+" an email of their own.")
		}
		answers = &m
	}
	return x, answers, c.mayWrite(ctx, x, *in, answers)
}

// sendable is what a mail is held against before somebody is asked for a yes. A paper that is still missing
// or a mailbox that is not connected yet is no hindrance: the card asks for it.
func (c *CRM) sendable(ctx context.Context, in mailIn) error {
	_, answers, err := c.outgoing(ctx, &in)
	if err != nil {
		return err
	}
	if _, err = c.attached(ctx, in.FileIDs); err == nil && in.From != "" {
		_, err = c.sender(ctx, in.From, answers)
	}
	return err
}

// mailText is what somebody reads before they say yes to a mail outside the app.
func (c *CRM) mailText(ctx context.Context, in mailIn) string {
	var b strings.Builder
	if s := strings.TrimSpace(in.Subject); s != "" {
		b.WriteString(s + "\n\n")
	}
	b.WriteString(strings.TrimSpace(in.Text))
	if m := in.Meeting; m != nil {
		b.WriteString("\n\n" + said(ctx, "Einladung: ", "Invitation: ") + or(m.Title, in.Subject) + ", " + dated(store.Parse(string(m.Start)).In(c.Config.Zone), who.From(ctx).Lang))
		if m.Place != "" {
			b.WriteString(", " + m.Place)
		}
	}
	p := who.From(ctx)
	b.WriteString("\n\n" + mail.Signature(c.signature(ctx, p.Sub, p.Name), in.Bye))
	var names []string
	if files, err := c.attached(ctx, in.FileIDs); err == nil {
		for _, f := range files {
			names = append(names, f.Name)
		}
	}
	if len(names) > 0 {
		b.WriteString("\n\n" + said(ctx, "Dabei: ", "Attached: ") + strings.Join(names, ", "))
	}
	return b.String()
}

func (c *CRM) sendMail(ctx context.Context, in mailIn) (Sent, error) {
	x, answers, err := c.outgoing(ctx, &in)
	if err != nil {
		return Sent{}, err
	}
	if len(in.Missing) > 0 {
		return Sent{}, missing(in.Missing)
	}
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return Sent{}, err
	}
	box, err := c.sender(ctx, in.From, answers)
	if err != nil {
		return Sent{}, err
	}
	files, err := c.attached(ctx, in.FileIDs)
	if err != nil {
		return Sent{}, err
	}
	h, ids := Heads{From: mail.Who{Name: box.Name, Address: box.Address}, To: []mail.Who{}}, []int64{}
	name := func(list []string) (out []mail.Who) {
		for _, a := range list {
			w := mail.Who{Address: a}
			for _, p := range people {
				if contains(p.Mails, w.Address) {
					w.Name, ids = p.Name, append(ids, p.ID)
				}
			}
			out = append(out, w)
		}
		return out
	}
	h.To, h.Cc = name(in.To), name(in.Cc)
	id := mail.NewID(box.Address)
	thread := id
	if answers != nil {
		if answers.Kind == Mail {
			thread = answers.Thread
		}
		if in.Subject == "" {
			in.Subject = c.answering(*answers)
		}
	}
	wait := c.Leave
	if who.From(ctx).Via == who.Auto {
		wait = 30 * time.Minute // nobody has seen it: time to look
	}
	leaves := time.Now().Add(wait)
	var moment int64
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		var err error
		if moment, err = c.DB.Insert(ctx, "moment", store.Set{"company_id": x.ID, "kind": string(Mail), "dir": "us", "at": store.Now(), "title": strings.TrimSpace(in.Subject), "text": in.Text, "gist": cut(first(in.Text), 140),
			"source": "mail:" + id, "thread": thread, "heads": js(h), "files": js(files), "mailbox_id": box.ID, "by_sub": who.From(ctx).Sub, "state": "leaving"}); err != nil {
			return err
		}
		store.Note(ctx, ref("company", x.ID), x.Name)
		if err := c.with(ctx, moment, ids); err != nil {
			return err
		}
		if d, ok := c.openDeal(ctx, x.ID); ok && d.Stage == Found {
			if err := c.move(ctx, d, Contacted, ""); err != nil {
				return err
			}
		}
		if in.Meeting != nil {
			if _, err := c.invite(ctx, x, id, *in.Meeting, ids); err != nil {
				return err
			}
		}
		if in.PromiseID != 0 {
			if _, _, err := c.DB.Exec(ctx, `UPDATE promise SET state='kept', done_at=? WHERE id=? AND company_id=? AND state='open'`, store.Now(), in.PromiseID, x.ID); err != nil {
				return err
			}
		}
		l := leaving{Moment: moment, In: in}
		if l.Changed, l.In.Meeting, err = c.changedInvitation(ctx, x, in); err != nil {
			return err
		}
		return c.Jobs.Add(ctx, "send", ref("moment", moment), l, leaves)
	})
	if err != nil {
		return Sent{}, err
	}
	m, err := c.moment(ctx, moment)
	return Sent{m, store.Time(leaves)}, err
}

func reply(subject string) string {
	low := strings.ToLower(subject)
	for _, p := range []string{"re:", "aw:"} {
		if strings.HasPrefix(low, p) {
			return subject
		}
	}
	return "Re: " + subject
}

// answering is the subject of an answer. Who asked on our website never saw a subject.
func (c *CRM) answering(m Moment) string {
	if m.Kind != Asked {
		return reply(m.Title)
	}
	return words.T{De: "Ihre Anfrage: ", En: "Your enquiry: "}.In(c.Lang()) + m.Title
}

func first(text string) string {
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); len([]rune(l)) > 30 {
			return l
		}
	}
	return strings.Join(strings.Fields(text), " ")
}

// advertises finds what makes a mail advertising, whatever it is called: advertising is everything that is to help
// sell something, also an invitation to try it for free (Directive 2006/114/EC, Article 2 (a); BGH, 10 July 2018,
// VI ZR 225/17). An AI that says no-ad about such a mail is not believed; a person who sends it decides themselves.
var advertises = regexp.MustCompile(`(?i)\b(?:rabatt\w*|gutschein\w*|sonderpreis\w*|sonderangebot\w*|aktionspreis\w*|einführungspreis\w*|kennenlernangebot\w*|probelieferung\w*|gratis\w*|prozent (?:auf|günstiger)|(?:kostenlos|unverbindlich)\w* (?:\pL+ )?(?:probe\w*|muster\w*|test\w*|kennenlern\w*|beratung\w*)|discount\w*|vouchers?|special offer|free (?:trial|sample|demo)s?|% off)\b`)

// mayWrite refuses a mail to anyone who said no, and a first one that needs a consent nobody has noted.
func (c *CRM) mayWrite(ctx context.Context, x Company, in mailIn, answers *Moment) error {
	all := append(slices.Clone(in.To), in.Cc...)
	if err := c.unwanted(ctx, all, answers); err != nil {
		return err
	}
	if answers != nil && answers.Dir != "us" && answers.Dir != "none" || in.Basis == NoAd && (who.From(ctx).Via.Hand() || !advertises.MatchString(in.Subject+"\n"+in.Text)) {
		return nil
	}
	// Someone at another company is written to as that company, whoever the mail is filed under.
	at := []int64{x.ID}
	for _, a := range all {
		if id, err := c.resolve(ctx, companyID{Domain: a}); err == nil && !slices.Contains(at, id) {
			at = append(at, id)
		}
	}
	for _, id := range at {
		y, err := c.company(ctx, id)
		if err != nil {
			return err
		}
		if err := c.mayBegin(ctx, y); err != nil {
			return err
		}
	}
	return nil
}

func (c *CRM) mayBegin(ctx context.Context, x Company) error {
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return err
	}
	k, err := c.contact(ctx, x, people)
	if err != nil || k.Basis != "" {
		return err
	}
	for _, w := range k.Ways {
		if w.Kind == Mail && w.May != "no" {
			return nil
		}
	}
	best := map[Kind][2]string{Call: {"Ruf an, ich schreibe dir auf, was du sagst", "Give them a call, I write down what to say"}, Letter: {"Schick einen Brief, ich schreibe ihn dir", "Send a letter, I write it for you"}}[k.Ways[0].Kind]
	return fault.New(409, "needs-consent",
		"Eine erste Werbemail an "+x.Name+" ist nicht erlaubt. | Sie haben euch noch nie geschrieben und nicht zugestimmt. Das kann abgemahnt werden, auch zwischen Firmen. | "+best[0]+". Haben sie doch zugestimmt, sag mir wann und wie.",
		"A first advertising email to "+x.Name+" is not allowed. | They never wrote to you and did not agree to it. That can bring you a legal warning, even between companies. | "+best[1]+". If they did agree, tell me when and how.").Then("noteConsent")
}

type box struct {
	ID int64
	*mail.Box
	Name, Address string
}

// sender is the mailbox a mail goes out from: the one named, the one the
// other mail came to, the person's own, or else one that is everybody's.
func (c *CRM) sender(ctx context.Context, address string, answers *Moment) (box, error) {
	me := who.From(ctx)
	all, err := c.boxes(ctx)
	if err != nil {
		return box{}, err
	}
	var pick *Mailbox
	best := 0
	for i := range all {
		b := &all[i]
		if !b.Everyone && b.Sub != me.Sub && me.Sub != "" {
			continue // a colleague's own
		}
		fits := 0
		switch {
		case address != "":
			if b.Address == strings.ToLower(address) {
				fits = 4
			}
		case answers != nil && answers.MailboxID != nil && *answers.MailboxID == b.ID:
			fits = 3
		case !b.Everyone && me.Sub != "":
			fits = 2
		default:
			fits = 1
		}
		if fits > best {
			pick, best = b, fits
		}
	}
	if pick == nil {
		return box{}, fault.New(409, "no-mailbox",
			"Von welcher Adresse soll das losgehen? | Dein Postfach ist hier noch nicht verbunden. | Verbinde es in den Einstellungen, das dauert eine Minute.",
			"Which address should this go out from? | Your mailbox is not connected here yet. | Connect it in the settings, it takes a minute.").Then("connectMailbox")
	}
	name := pick.Name
	if name == "" {
		name = me.Name
	}
	return box{ID: pick.ID, Name: name, Address: pick.Address}, nil
}

// invite keeps the meeting a mail invites to.
func (c *CRM) invite(ctx context.Context, x Company, mailID string, m Meet, people []int64) (int64, error) {
	start := store.Parse(string(m.Start))
	if start.IsZero() || start.Before(time.Now()) {
		return 0, fault.Bad("Wann ist der Termin? | Der Zeitpunkt fehlt oder ist schon vorbei. | Nenn einen Tag und eine Uhrzeit.", "When is the meeting? | The time is missing or already past. | Give me a day and a time.")
	}
	if m.Minutes <= 0 {
		m.Minutes = 30
	}
	id, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": x.ID, "kind": string(Meeting), "dir": "both", "at": store.Time(start), "end_at": store.Time(start.Add(time.Duration(m.Minutes) * time.Minute)), "title": m.Title, "place": m.Place,
		"source": "ics:" + mailID, "by_sub": who.From(ctx).Sub})
	if err != nil {
		return 0, err
	}
	return id, c.with(ctx, id, people)
}

type leaving struct {
	Moment int64  `json:"moment"`
	In     mailIn `json:"in"`
	Tries  int    `json:"tries"`
	// Booked is for a time somebody picked: their calendar knows it already, and sees it change.
	Booked *change `json:"booked,omitempty"`
	// Changed is the same for an invitation of ours that a person moved.
	Changed *change `json:"changed,omitempty"`
}

// goOut sends a mail whose time has come, unless it was taken back.
func (c *CRM) goOut(ctx context.Context, l leaving) error {
	m, err := c.moment(ctx, l.Moment)
	if err != nil || m.State != "leaving" {
		return nil // taken back
	}
	ctx = store.Begin(ctx, &store.Act{Op: "send", Title: words.T{De: "Mail hinausgegangen", En: "An email went out"}, Lasting: store.WhyOut})
	if l.Booked == nil { // the time they picked themselves
		var answers *Moment
		if q, err := c.moment(ctx, l.In.ReplyTo); err == nil {
			answers = &q
		}
		if err := c.unwanted(ctx, append(slices.Clone(l.In.To), l.In.Cc...), answers); err != nil {
			return c.cameBack(ctx, m, l, fault.Of(err)) // they said so since
		}
	}
	if c.Demo {
		if len(m.Files) > 0 {
			defer func() { _ = c.soonShelf(ctx) }()
		}
		return c.DB.Update(ctx, "moment", m.ID, store.Set{"state": "sent", "at": store.Now()})
	}
	ctx = context.WithoutCancel(ctx) // from here on it is sent and noted, also while the program ends
	raw, b, err := c.hand(ctx, m, l)
	if err != nil {
		var f *fault.Fault
		if errors.As(err, &f) && f.Code == "mailbox-away" && l.Tries < 20 {
			l.Tries++
			return c.Jobs.Add(ctx, "send", ref("moment", m.ID), l, time.Now().Add(3*time.Minute))
		}
		if l.Booked != nil || l.Changed != nil {
			l.In.Meeting = nil // the time is taken, whatever becomes of the mail
		}
		return c.cameBack(ctx, m, l, fault.Of(err))
	}
	if err := c.DB.Update(ctx, "moment", m.ID, store.Set{"state": "sent", "at": store.Now()}); err != nil {
		return err
	}
	if len(m.Files) > 0 {
		if err := c.soonShelf(ctx); err != nil {
			c.Log.Warn("our papers are looked at tomorrow", "error", err)
		}
	}
	if err := b.File(ctx, raw, strings.TrimPrefix(m.Source, "mail:")); err != nil {
		c.Log.Warn("the sent mail has no copy in the mailbox", "error", err)
	}
	return nil
}

func (c *CRM) hand(ctx context.Context, m Moment, l leaving) ([]byte, *mail.Box, error) {
	b, err := c.open(ctx, *m.MailboxID)
	if err != nil {
		return nil, nil, err
	}
	out := mail.Out{ID: strings.TrimPrefix(m.Source, "mail:"), To: m.Heads.To, Cc: m.Heads.Cc, Subject: m.Title, Text: m.Text + "\n\n" + mail.Signature(c.signature(ctx, m.By, b.Name), l.In.Bye)}
	if l.In.ReplyTo != 0 {
		q, err := c.moment(ctx, l.In.ReplyTo)
		if err == nil && q.Kind == Asked {
			out.Text += "\n\n" + quoted(q, c.Config.Zone)
		}
		if err == nil && strings.HasPrefix(q.Source, "mail:") {
			out.InReplyTo = strings.TrimPrefix(q.Source, "mail:")
			if q.Thread != "" && q.Thread != out.InReplyTo {
				out.References = []string{q.Thread}
			}
			out.Text += "\n\n" + quoted(q, c.Config.Zone)
		}
	}
	if out.Files, err = c.carried(ctx, m.Files); err != nil {
		return nil, nil, err
	}
	switch {
	case l.Booked != nil:
		l.Booked.on(&out, *l.In.Meeting, m.Heads)
	case l.Changed != nil:
		out.Calendar = calendar(l.Changed.UID, *l.In.Meeting, m.Heads, *l.Changed)
	case l.In.Meeting != nil:
		out.Calendar = calendar(out.ID, *l.In.Meeting, m.Heads, change{})
	}
	raw, err := b.Send(ctx, out)
	return raw, b, err
}

// quoted is the mail one answers, the way mail programs put it below.
func quoted(m Moment, zone *time.Location) string {
	from := m.Heads.From.Name
	if from == "" {
		from = m.Heads.From.Address
	}
	var s strings.Builder
	fmt.Fprintf(&s, "%s, %s:\n", from, store.Parse(m.At).In(zone).Format("02.01.2006 15:04"))
	for _, l := range strings.Split(strings.TrimSpace(m.Text), "\n") {
		s.WriteString("> " + l + "\n")
	}
	return s.String()
}

func calendar(id string, m Meet, h Heads, n change) []byte {
	start := store.Parse(string(m.Start))
	if m.Minutes <= 0 {
		m.Minutes = 30
	}
	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodRequest)
	if n.Off {
		cal.SetMethod(ics.MethodCancel)
	}
	cal.SetProductId("-//cell//crm//EN")
	e := cal.AddEvent(id)
	e.SetDtStampTime(time.Now())
	e.SetStartAt(start)
	e.SetEndAt(start.Add(time.Duration(m.Minutes) * time.Minute))
	e.SetSummary(m.Title)
	e.SetSequence(n.Seq)
	if n.Off {
		e.SetStatus(ics.ObjectStatusCancelled)
	}
	if m.Place != "" {
		e.SetLocation(m.Place)
	}
	e.SetOrganizer("mailto:"+h.From.Address, ics.WithCN(h.From.Name))
	for _, w := range append(append([]mail.Who{}, h.To...), h.Cc...) {
		n := w.Name
		if n == "" {
			n = w.Address
		}
		e.AddAttendee("mailto:"+w.Address, ics.CalendarUserTypeIndividual, ics.ParticipationStatusNeedsAction, ics.ParticipationRoleReqParticipant, ics.WithCN(n), ics.WithRSVP(true))
	}
	return []byte(cal.Serialize())
}

// cameBack lays a mail that could not go out on the desk again, with the reason.
func (c *CRM) cameBack(ctx context.Context, m Moment, l leaving, f *fault.Fault) error {
	c.Log.Error("a mail did not go out", "moment", m.ID, "error", f)
	why := f.Both()
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM moment WHERE source=?`, "ics:"+strings.TrimPrefix(m.Source, "mail:")); err != nil {
			return err
		}
		if err := c.DB.Delete(ctx, "moment", m.ID); err != nil {
			return err
		}
		in, _ := json.Marshal(l.In)
		_, err := c.Desk.Propose(ctx, desk.Proposal{Op: "sendMail", Kind: "sendMail", Input: in, Ref: ref("company", m.CompanyID), For: m.By, Rank: 100,
			Title: words.T{De: "Diese Mail an " + m.Company + " ging nicht hinaus", En: "This email to " + m.Company + " did not go out"}.Both(), Why: strings.TrimSpace(why.Error + " " + why.Detail + " " + why.Next)})
		return err
	})
}
