package crm

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// One way to move or call off a meeting, whoever made it. Whoever expects us at the old time hears of it:
// who picked the time through a link at once, everyone else by a mail that waits for a yes.

type movedIn struct {
	ID      int64   `json:"id" jsonschema:"the meeting's number (moment)"`
	Start   op.Time `json:"start,omitempty" jsonschema:"the new time, 2027-01-05 10:00, local"`
	Minutes int     `json:"minutes,omitempty" jsonschema:"how long; left out: as long as it was"`
	Off     bool    `json:"off,omitempty" jsonschema:"true: it does not take place"`
	Known   bool    `json:"known,omitempty" jsonschema:"true: they know already, it was agreed with them. Then only an invitation they have is put right"`
}

func (c *CRM) appointments() {
	op.Add(c.R, op.Op{Name: "changeAppointment", Kind: op.Write, Title: words.T{De: "Termin geändert", En: "Changed a meeting"}, Does: words.T{De: "Termin ändern", En: "Change a meeting"},
		About: "Moves or calls off a meeting, any of them. Who expects us at the old time gets a mail for it, with the changed invitation where they have one: it waits on Today for the person's yes. Only a time the customer picked through someone's link is answered by mail at once. note in the answer says what comes of it."},
		func(ctx context.Context, in movedIn) (Moment, error) {
			m, err := c.moment(ctx, in.ID)
			if err != nil {
				return m, err
			}
			if m.Kind != Meeting {
				return m, fault.New(409, "no-meeting", "Das ist kein Termin. | | Was gesagt wurde, änderst du im Eintrag selbst.", "This is no meeting. | | What was said is changed in the entry itself.").Then("updateMoment")
			}
			start := store.Parse(string(in.Start))
			if !in.Off && !start.After(time.Now()) {
				return m, fault.Bad("Wann soll es stattdessen sein? | Der Zeitpunkt fehlt oder ist schon vorbei. | Nenn einen Tag und eine Uhrzeit.", "When should it be instead? | The time is missing or already past. | Give me a day and a time.")
			}
			b, err := c.bookedOf(ctx, `moment_id=?`, m.ID)
			if err != nil && !errors.Is(err, store.ErrNone) {
				return m, err
			}
			note := ""
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if b.Moment != 0 {
					store.Current(ctx).Lasting = "the customer was told"
					sent, err := c.shift(ctx, b, m, start, in.Off)
					if sent {
						note = said(ctx, "Die Mail dazu ist unterwegs.", "The email about it is on its way.")
					}
					return err
				}
				note, err = c.rearrange(ctx, m, in)
				return err
			})
			if err != nil {
				return m, err
			}
			if m, err = c.moment(ctx, m.ID); err == nil {
				m.Note = strings.TrimSpace(note + " " + c.clash(ctx, m))
			}
			return m, err
		}, op.Asks("Changing a time the customer picked through a link", func(ctx context.Context, in movedIn) bool { return c.wasBooked(ctx, in.ID) }),
		op.Card(func(ctx context.Context, in movedIn) (string, string) {
			m, err := c.moment(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			if in.Off {
				return said(ctx, "Termin mit "+m.Company+" absagen", "Cancel the meeting with "+m.Company), ref("moment", m.ID)
			}
			return said(ctx, "Termin mit "+m.Company+" verschieben", "Move the meeting with "+m.Company), ref("moment", m.ID)
		}))
}

// onlyDay says whether a meeting was told with its day alone.
func (m Moment) onlyDay() bool { return m.EndAt == "" && strings.HasSuffix(m.At, "T00:00:00.000Z") }

// when is a meeting's time as one writes it to somebody.
func (c *CRM) when(m Moment, lang string) string {
	s := dated(store.Parse(m.At).In(c.Config.Zone), lang)
	i := strings.LastIndex(s, ", ")
	if m.onlyDay() {
		return dated(store.Parse(m.At), lang)[:strings.LastIndex(dated(store.Parse(m.At), lang), ", ")]
	}
	return s[:i] + words.T{De: " um ", En: " at "}.In(lang) + s[i+2:]
}

// clash names another meeting of the same colleague at the same time.
func (c *CRM) clash(ctx context.Context, m Moment) string {
	if m.Kind != Meeting || m.State == "off" || m.onlyDay() || store.Parse(m.At).Before(time.Now()) {
		return ""
	}
	o, err := store.One[Moment](ctx, c.DB, momentCols+`WHERE m.kind='meeting' AND m.state='here' AND m.id<>? AND m.by_sub=? AND m.at<? AND `+ended+`>? AND m.at NOT LIKE '%T00:00:00.000Z' ORDER BY m.at LIMIT 1`, m.ID, m.By, store.Time(over(m)), m.At)
	if err != nil {
		return ""
	}
	at := store.Parse(o.At).In(c.Config.Zone).Format("15:04")
	return said(ctx, "Um "+at+" Uhr steht dann schon "+or(o.Company, o.Title)+" im Kalender.", "There is already "+or(o.Company, o.Title)+" in the calendar at "+at+".")
}

// invitation is the mail of ours that invited to a meeting; ok is false where the meeting was told, or
// where they are the ones who invited.
func (c *CRM) invitation(ctx context.Context, m Moment) (Moment, bool) {
	uid, was := strings.CutPrefix(m.Source, "ics:")
	if !was {
		return Moment{}, false
	}
	q, err := store.One[Moment](ctx, c.DB, momentCols+`WHERE m.source=? AND m.dir='us'`, "mail:"+uid)
	return q, err == nil
}

// rearrange moves a meeting or calls it off, and lays down what tells them. It says who hears of it and how.
func (c *CRM) rearrange(ctx context.Context, m Moment, in movedIn) (string, error) {
	x, err := c.company(ctx, m.CompanyID)
	if err != nil {
		return "", err
	}
	store.Note(ctx, ref("company", x.ID), x.Name)
	inv, ours := c.invitation(ctx, m)
	s := store.Set{"state": "off"}
	if !in.Off {
		start := store.Parse(string(in.Start))
		s = m.movedTo(start)
		s["state"] = "here"
		if in.Minutes > 0 {
			s["end_at"] = store.Time(start.Add(time.Duration(in.Minutes) * time.Minute))
		}
		if s["at"] == m.At && s["end_at"] == m.EndAt && m.State == "here" {
			return "", nil
		}
	}
	if ours {
		n, err := store.One[int](ctx, c.DB, `SELECT seq FROM moment WHERE id=?`, m.ID)
		if err != nil {
			return "", err
		}
		s["seq"] = n + 1
	}
	if err := c.DB.Update(ctx, "moment", m.ID, s); err != nil {
		return "", err
	}
	// What was prepared was for another time, and so was a mail about it nobody has sent yet.
	if err := c.Desk.Drop(ctx, ref("moment", m.ID), ""); err != nil {
		return "", err
	}
	if at := store.Parse(or(string(in.Start), m.At)); !in.Off && at.After(time.Now()) && at.Before(time.Now().Add(soonest)) {
		if err := c.Jobs.Add(ctx, "brief", ref("moment", m.ID), one{m.ID}, time.Time{}); err != nil {
			return "", err
		}
	}
	if m.At < store.Now() || in.Known && !ours {
		return "", nil
	}
	now, err := c.moment(ctx, m.ID)
	if err != nil {
		return "", err
	}
	return c.tellThem(ctx, x, m, now, inv, in.Known)
}

// tellThem lays down the mail that tells the people of a meeting what changed, or a call where nobody has an address.
func (c *CRM) tellThem(ctx context.Context, x Company, was, now, inv Moment, known bool) (string, error) {
	coming, err := store.All[int64](ctx, c.DB, `SELECT person_id FROM moment_person WHERE moment_id=?`, was.ID)
	if err != nil {
		return "", err
	}
	all, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return "", err
	}
	to := []string{}
	for _, w := range append(slices.Clone(inv.Heads.To), inv.Heads.Cc...) {
		to = append(to, strings.ToLower(w.Address))
	}
	var people []Person
	for _, p := range all {
		mails := slices.DeleteFunc(slices.Clone(p.Mails), func(a string) bool { return c.deadEnd(ctx, a) })
		switch {
		case inv.ID != 0 && slices.ContainsFunc(mails, func(a string) bool { return contains(to, a) }):
			people = append(people, p)
		case inv.ID == 0 && contains(coming, p.ID):
			if people = append(people, p); len(mails) > 0 {
				to = append(to, mails[0])
			}
		}
	}
	who, off, sie := x.Name, now.State == "off", manner{Way: waySie, Hello: greet(waySie, "")}
	if c.Lang() != "de" {
		sie = manner{Way: wayEn, Hello: greet(wayEn, "")}
	}
	if len(people) > 0 {
		who = people[0].Name
		if len(people) > 1 {
			who = x.Name
		} else if sie, err = c.mannerOf(ctx, people[0], x); err != nil {
			return "", err
		}
	}
	p := desk.Proposal{Ref: ref("moment", was.ID), For: or(me(ctx), c.whoGoes(ctx, was)), Rank: 5,
		Title:   words.T{De: who + " die neue Zeit schicken", En: "Send " + who + " the new time"}.Both(),
		Why:     words.T{De: "Der Termin steht jetzt am " + c.when(now, "de") + ". " + who + " weiß noch nichts davon.", En: "The meeting is now on " + c.when(now, "en") + ". " + who + " does not know yet."}.Both(),
		Without: words.T{De: who + " rechnet weiter mit " + c.when(was, "de") + ".", En: who + " still expects you on " + c.when(was, "en") + "."}.Both()}
	switch {
	case off:
		p.Title = words.T{De: "Den Termin bei " + who + " absagen", En: "Cancel the meeting with " + who}.Both()
		p.Why = words.T{De: "Der Termin am " + c.when(was, "de") + " findet nicht statt. " + who + " weiß noch nichts davon.", En: "The meeting on " + c.when(was, "en") + " does not take place. " + who + " does not know yet."}.Both()
	case known:
		p.Why = words.T{De: "Ihr seid euch einig, nur steht im Kalender dort noch die alte Zeit.", En: "You agree on it, but the calendar there still shows the old time."}.Both()
	}
	if len(to) == 0 {
		phone := x.Phone
		if len(people) > 0 {
			phone = or(people[0].Call, phone)
		}
		if phone == "" {
			return said(ctx, "Von "+who+" kenne ich weder Mail noch Telefon. Sag du es ihnen.", "I know neither an email address nor a phone number of "+who+". Please tell them yourself."), nil
		}
		points := []string{words.T{De: "Der Termin am " + c.when(was, "de") + " geht nicht.", En: "The meeting on " + c.when(was, "en") + " does not work."}.Both()}
		if !off {
			points = append(points, words.T{De: "Stattdessen: " + c.when(now, "de") + ".", En: "Instead: " + c.when(now, "en") + "."}.Both())
		}
		p.Kind, p.Title = stepCall, words.T{De: who + " anrufen: Der Termin ändert sich", En: "Call " + who + ": the meeting changes"}.Both()
		p.Input, _ = json.Marshal(Doable{CompanyID: x.ID, Who: who, Phone: phone, Points: append(points, words.T{De: "Fragen, wann es sonst passt.", En: "Ask when else it suits."}.Both())})
		_, err := c.Desk.Propose(ctx, p)
		return said(ctx, "Von "+who+" habe ich keine Mailadresse. Der Anruf liegt auf Heute.", "I have no email address of "+who+". The call is on Today."), err
	}
	in := mailIn{CompanyID: x.ID, To: to, Text: c.changed(ctx, x, was, now, sie, len(to) > 1, inv.ID != 0, known), Basis: NoAd, MeetingID: was.ID}
	lang := "de"
	if sie.Way == wayEn {
		lang = "en"
	}
	in.Subject = words.T{De: "Neue Zeit: ", En: "New time: "}.In(lang) + c.when(now, lang)
	if off {
		in.Subject = words.T{De: "Abgesagt: ", En: "Called off: "}.In(lang) + c.when(was, lang)
	}
	p.Op, p.Kind = "sendMail", "sendMail"
	p.Input, _ = json.Marshal(in)
	_, err = c.Desk.Propose(ctx, p)
	return said(ctx, "Die Mail an "+who+" liegt auf Heute und wartet auf dein Ja.", "The email to "+who+" is on Today and waits for your yes."), err
}

// changed is that mail. A rule writes it: there are only two times and one question in it.
func (c *CRM) changed(ctx context.Context, x Company, was, now Moment, how manner, several, invited, known bool) string {
	lang := "de"
	if how.Way == wayEn {
		lang = "en"
	}
	say := func(sie, du, all, en string) string {
		switch {
		case how.Way == wayEn:
			return en
		case how.Way == wayDu && several:
			return or(all, sie)
		case how.Way == wayDu:
			return or(du, sie)
		}
		return sie
	}
	old, new, off := c.when(was, lang), c.when(now, lang), now.State == "off"
	hello := how.Hello
	if several {
		hello = say("Guten Tag zusammen,", "", "Hallo zusammen,", "Hello,")
	}
	ls := []string{hello}
	calendar := say("Die geänderte Einladung für Ihren Kalender kommt mit dieser Mail.", "Die geänderte Einladung für deinen Kalender kommt mit dieser Mail.", "Die geänderte Einladung für euren Kalender kommt mit dieser Mail.", "The changed invitation for your calendar comes with this mail.")
	if known {
		if off {
			return strings.Join(append(ls, say("wie besprochen findet unser Termin am "+old+" nicht statt.", "", "", "As agreed, our meeting on "+old+" does not take place."), calendar), "\n\n")
		}
		return strings.Join(append(ls, say("wie besprochen ist unser Termin jetzt am "+new+".", "", "", "As agreed, our meeting is now on "+new+"."), calendar), "\n\n")
	}
	ask := say("Wann passt es Ihnen stattdessen?", "Wann passt es dir stattdessen?", "Wann passt es euch stattdessen?", "When would suit you instead?")
	if off {
		ls = append(ls, say("unser Termin am "+old+" kann leider nicht stattfinden. Das tut mir leid.", "", "", "I am afraid our meeting on "+old+" cannot take place. I am sorry about that."))
	} else {
		ls = append(ls, say("unseren Termin am "+old+" muss ich leider verschieben. Passt es Ihnen stattdessen am "+new+"?", "unseren Termin am "+old+" muss ich leider verschieben. Passt es dir stattdessen am "+new+"?", "unseren Termin am "+old+" muss ich leider verschieben. Passt es euch stattdessen am "+new+"?", "I am afraid I have to move our meeting on "+old+". Would "+new+" suit you instead?"))
		ask = say("Wenn nicht, sagen Sie mir kurz, wann es besser geht.", "Wenn nicht, sag mir kurz, wann es besser geht.", "Wenn nicht, sagt mir kurz, wann es besser geht.", "If not, just tell me what works better.")
	}
	if l, ok := c.picksWith(ctx, x); ok {
		ask = say("Eine andere Zeit können Sie sich hier selbst aussuchen:", "Eine andere Zeit kannst du dir hier selbst aussuchen:", "Eine andere Zeit könnt ihr euch hier selbst aussuchen:", "You can pick another time yourself here:") + "\n" + l.URL
	}
	if ls = append(ls, ask); invited {
		ls = append(ls, calendar)
	}
	return strings.Join(ls, "\n\n")
}

// changedInvitation is what goes along with such a mail for their calendar, as the meeting stands now.
func (c *CRM) changedInvitation(ctx context.Context, x Company, in mailIn) (*change, *Meet, error) {
	if in.MeetingID == 0 {
		return nil, in.Meeting, nil
	}
	m, err := c.moment(ctx, in.MeetingID)
	if err != nil || m.CompanyID != x.ID {
		return nil, in.Meeting, nil // taken out meanwhile: the mail alone says it
	}
	if _, ours := c.invitation(ctx, m); !ours {
		return nil, in.Meeting, nil
	}
	n, err := store.One[int](ctx, c.DB, `SELECT seq FROM moment WHERE id=?`, m.ID)
	if err != nil {
		return nil, nil, err
	}
	return &change{UID: strings.TrimPrefix(m.Source, "ics:"), Seq: n, Off: m.State == "off"}, &Meet{Title: m.Title, Start: op.Time(m.At), Minutes: int(over(m).Sub(store.Parse(m.At)).Minutes()), Place: m.Place}, nil
}
