package crm

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/auth"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Each person here has a page where people from outside pick a time with them. It is there with
// defaults that suit most, from the first time anyone asks for its link.

// Hours is when somebody may be booked.
type Hours struct {
	Sub     string    `json:"sub"`
	Slug    string    `json:"slug"`
	Shut    bool      `json:"shut"`
	Week    []Stretch `json:"week" db:"week,json"`
	Away    []Off     `json:"away" db:"away,json"`
	Minutes int       `json:"minutes"`
	Gap     int       `json:"gap"`
	Notice  int       `json:"notice"`
	Ahead   int       `json:"ahead"`
	Place   string    `json:"place"`
}

// MeetingLink is somebody's page for picking a time, as people here see it.
type MeetingLink struct {
	Sub     string    `json:"sub"`
	Name    string    `json:"name" jsonschema:"with whom one meets"`
	URL     string    `json:"url" jsonschema:"the link to give to a customer"`
	On      bool      `json:"on" jsonschema:"false: nobody can pick a time there now"`
	Days    []Stretch `json:"days" jsonschema:"when times are offered"`
	Away    []Off     `json:"away" jsonschema:"days off"`
	Minutes int       `json:"minutes" jsonschema:"how long a talk is"`
	Gap     int       `json:"gap" jsonschema:"minutes kept free before and after"`
	Notice  int       `json:"noticeHours" jsonschema:"not sooner than in so many hours"`
	Ahead   int       `json:"daysAhead" jsonschema:"how many days ahead one can book"`
	Place   string    `json:"place" jsonschema:"where, in the person's words, or a link to a video call; empty: they call the customer"`
	Next    []string  `json:"next" jsonschema:"the next free times, in UTC"`
	Mail    bool      `json:"mail" jsonschema:"an invitation goes to the customer's calendar; false: this person has no mailbox connected"`
}

const hoursCols = `SELECT sub, slug, shut, week, away, minutes, gap, notice, ahead, place FROM hours WHERE `

func (c *CRM) hoursOf(ctx context.Context, where string, arg any) (Hours, error) {
	return store.One[Hours](ctx, c.DB, hoursCols+where, arg)
}

var workdays = []Stretch{{1, "09:00", "17:00"}, {2, "09:00", "17:00"}, {3, "09:00", "17:00"}, {4, "09:00", "17:00"}, {5, "09:00", "17:00"}}

var (
	plainer  = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss", "é", "e", "è", "e", "ê", "e", "ë", "e", "á", "a", "à", "a", "â", "a", "å", "a", "ã", "a", "ą", "a", "ó", "o", "ò", "o", "ô", "o", "ø", "o", "í", "i", "î", "i", "ï", "i", "ú", "u", "ù", "u", "û", "u", "ç", "c", "ć", "c", "č", "c", "ñ", "n", "ń", "n", "ł", "l", "ś", "s", "š", "s", "ş", "s", "ż", "z", "ž", "z", "ğ", "g", "ı", "i", "æ", "ae")
	notPlain = regexp.MustCompile(`[^a-z0-9]+`)
)

// hoursFor are a person's, made with the defaults the first time. The link has their first name.
func (c *CRM) hoursFor(ctx context.Context, p who.Person) (Hours, error) {
	h, err := c.hoursOf(ctx, `sub=?`, p.Sub)
	if !errors.Is(err, store.ErrNone) {
		return h, err
	}
	first, rest, _ := strings.Cut(plainer.Replace(strings.ToLower(strings.TrimSpace(p.Name))), " ")
	first, rest = strings.Trim(notPlain.ReplaceAllString(first, "-"), "-"), strings.Trim(notPlain.ReplaceAllString(rest, "-"), "-")
	if first == "" || first == "api" {
		first = "termin"
	}
	ctx = act(who.As(ctx, who.Rule), "getMeetingLink", "Terminlink angelegt", "Made a link for picking a time")
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		slug := first
		for n := 1; ; n++ {
			used, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM hours WHERE slug=?`, slug)
			if err != nil {
				return err
			}
			if used == 0 {
				break
			}
			if slug = first + "-" + rest; n > 1 || rest == "" {
				slug = first + "-" + itoa(n+1)
			}
		}
		store.Note(ctx, "", p.Name)
		_, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO hours (sub,slug,week,at) VALUES (?,?,?,?)`, p.Sub, slug, js(workdays), store.Now())
		return err
	})
	if err != nil {
		return h, err
	}
	return c.hoursOf(ctx, `sub=?`, p.Sub)
}

// times are the free ones of a person. but leaves a meeting out that is about to move.
func (c *CRM) times(ctx context.Context, h Hours, p who.Person, but int64, fresh time.Duration) ([]time.Time, error) {
	busy, err := c.busy(ctx, h.Sub, but)
	return h.free(time.Now(), c.Config.Zone, append(busy, c.elsewhere(ctx, p, h.Ahead, fresh)...)), err
}

func (c *CRM) meetingLink(ctx context.Context, p who.Person) (MeetingLink, error) {
	h, err := c.hoursFor(ctx, p)
	if err != nil {
		return MeetingLink{}, err
	}
	l := MeetingLink{Sub: p.Sub, Name: p.Name, URL: c.address("/meet/" + h.Slug), On: !h.Shut, Days: h.Week, Away: h.Away, Minutes: h.Minutes, Gap: h.Gap, Notice: h.Notice, Ahead: h.Ahead, Place: h.Place}
	ts, err := c.times(ctx, h, p, 0, 5*time.Minute)
	for _, t := range ts[:min(len(ts), 6)] {
		l.Next = append(l.Next, store.Time(t))
	}
	_, none := c.sender(who.With(ctx, p), "", nil)
	l.Mail = none == nil || c.Cell.Post != nil
	return l, err
}

// picksWith is whose link goes into a mail to a company: whoever looks after them or spoke with them
// last, or the only one there is.
func (c *CRM) picksWith(ctx context.Context, x Company) (MeetingLink, bool) {
	last, _ := store.One[string](ctx, c.DB, `SELECT by_sub FROM moment WHERE company_id=? AND by_sub<>'' AND dir IN ('us','both') ORDER BY at DESC LIMIT 1`, x.ID)
	only := ""
	if ps, err := c.Auth.People(ctx); err == nil && len(ps) == 1 {
		only = ps[0].Sub
	}
	for _, sub := range []string{x.Owner, last, c.setting(ctx, "enquiries.for"), only} {
		if sub == "" {
			continue
		}
		if p, err := c.Auth.Active(ctx, sub); err == nil {
			l, err := c.meetingLink(ctx, p)
			return l, err == nil && l.On && len(l.Next) > 0
		}
	}
	return MeetingLink{}, false
}

func (c *CRM) bookings() {
	if c.Cell.Tools != "" {
		c.tools, c.use = c.Cell.OtherTools, c.Cell.Use
	}
	jobs.Handle(c.Jobs, "guest", 1, 3, c.meetGuest)
	jobs.Handle(c.Jobs, "notice", 1, 8, c.notify)
	type whose struct {
		Sub string `json:"sub,omitempty" jsonschema:"a colleague's (from listPeople); left out: this person's own"`
	}
	op.Add(c.R, op.Op{Name: "getMeetingLink", Kind: op.Read, Title: words.T{De: "Terminlink ansehen", En: "See the link for picking a time"},
		About: "The link of this person where a customer picks a free time themselves, for a call or a meeting, with the hours it offers and the next free times. Put it into a mail that proposes to talk without an agreed time, instead of asking when it suits. Also for: when am I free, my booking page."},
		func(ctx context.Context, in whose) (MeetingLink, error) {
			p, err := c.Auth.Active(ctx, or(in.Sub, me(ctx)))
			if err != nil {
				return MeetingLink{}, err
			}
			return c.meetingLink(ctx, p)
		})
	type in struct {
		On      *bool      `json:"on,omitempty" jsonschema:"false: nobody can pick a time there any more"`
		Days    *[]Stretch `json:"days,omitempty" jsonschema:"all stretches of the week in which times are offered, in place of the old ones: only Tuesday afternoons is one with day 2 from 13:00 to 17:00"`
		Away    *[]Off     `json:"away,omitempty" jsonschema:"all days off to come, in place of the old ones: holidays, a trade fair"`
		Minutes *int       `json:"minutes,omitempty"`
		Gap     *int       `json:"gap,omitempty" jsonschema:"minutes kept free before and after"`
		Notice  *int       `json:"noticeHours,omitempty"`
		Ahead   *int       `json:"daysAhead,omitempty"`
		Place   *string    `json:"place,omitempty" jsonschema:"where, as the customer reads it, or a link to a video call; empty: this person calls them"`
	}
	op.Add(c.R, op.Op{Name: "saveMeetingLink", Kind: op.Write, Title: words.T{De: "Terminlink geändert", En: "Changed the link for picking a time"},
		About: "Changes when customers may pick a time with this person, how long it takes and where. For sentences such as: only Tuesdays and Thursdays in the afternoon; I am away next week; by video, here is the link. Give only what changes."},
		func(ctx context.Context, in in) (MeetingLink, error) {
			p, err := c.Auth.Active(ctx, me(ctx))
			if err != nil {
				return MeetingLink{}, err
			}
			if _, err := c.hoursFor(ctx, p); err != nil {
				return MeetingLink{}, err
			}
			s := store.Set{}
			if in.On != nil {
				s["shut"] = !*in.On
			}
			if in.Days != nil {
				for _, d := range *in.Days {
					from, a := clock(d.From)
					to, b := clock(d.To)
					if !a || !b || from >= to || d.Day < 1 || d.Day > 7 {
						return MeetingLink{}, fault.Bad("Diese Zeiten verstehe ich nicht. | Jeder Abschnitt braucht einen Tag, einen Anfang und ein späteres Ende. | Zum Beispiel dienstags von 13:00 bis 17:00.", "I do not understand these hours. | Every stretch needs a day, a start and a later end. | Such as Tuesdays from 13:00 to 17:00.")
					}
				}
				s["week"] = js(*in.Days)
			}
			if in.Away != nil {
				for _, o := range *in.Away {
					if store.Parse(o.From).IsZero() || store.Parse(o.To).IsZero() || o.To < o.From {
						return MeetingLink{}, fault.Bad("Von wann bis wann bist du weg? | | Nenn den ersten und den letzten Tag.", "From when until when are you away? | | Name the first and the last day.")
					}
				}
				s["away"] = js(*in.Away)
			}
			for col, v := range map[string]struct {
				v        *int
				min, max int
			}{"minutes": {in.Minutes, 10, 240}, "gap": {in.Gap, 0, 240}, "notice": {in.Notice, 0, 336}, "ahead": {in.Ahead, 1, 90}} {
				if v.v == nil {
					continue
				}
				if *v.v < v.min || *v.v > v.max {
					return MeetingLink{}, fault.Bad("So kann ich das nicht einstellen. | Ein Gespräch dauert 10 Minuten bis 4 Stunden, und buchen kann man bis zu 90 Tage voraus. | Nenn einen Wert dazwischen.", "I cannot set it like that. | A talk takes from 10 minutes to 4 hours, and one can book up to 90 days ahead. | Name something in between.")
				}
				s[col] = *v.v
			}
			if in.Place != nil {
				s["place"] = cut(strings.Join(strings.Fields(*in.Place), " "), 300)
			}
			if len(s) > 0 {
				id, err := store.One[int64](ctx, c.DB, `SELECT id FROM hours WHERE sub=?`, p.Sub)
				if err != nil {
					return MeetingLink{}, err
				}
				store.Note(ctx, "", p.Name)
				if err := c.DB.Update(ctx, "hours", id, s); err != nil {
					return MeetingLink{}, err
				}
			}
			return c.meetingLink(ctx, p)
		})
	type moved struct {
		ID    int64  `json:"id" jsonschema:"the meeting's number (moment)"`
		Start string `json:"start,omitempty" jsonschema:"the new time in UTC (RFC 3339)"`
		Off   bool   `json:"off,omitempty" jsonschema:"true: it does not take place"`
	}
	op.Add(c.R, op.Op{Name: "changeAppointment", Kind: op.Reach, Lasting: "the customer was told", Title: words.T{De: "Gebuchten Termin geändert", En: "Changed a booked appointment"},
		About: "Moves or calls off a meeting a customer picked through someone's link, and tells them by mail, so that their calendar changes too. For any other meeting use updateMoment."},
		func(ctx context.Context, in moved) (Moment, error) {
			m, err := c.moment(ctx, in.ID)
			if err != nil {
				return m, err
			}
			b, err := c.bookedOf(ctx, `moment_id=?`, m.ID)
			if errors.Is(err, store.ErrNone) {
				return m, fault.New(409, "not-booked", "Diesen Termin hat niemand über einen Terminlink gebucht. | | Du kannst ihn direkt im Eintrag ändern.", "Nobody booked this meeting through a link. | | You can change it in the entry itself.").Then("updateMoment")
			}
			if err != nil {
				return m, err
			}
			start := store.Parse(in.Start)
			if !in.Off && !start.After(time.Now()) {
				return m, fault.Bad("Wann soll es stattdessen sein? | Der Zeitpunkt fehlt oder ist schon vorbei. | Nenn einen Tag und eine Uhrzeit.", "When should it be instead? | The time is missing or already past. | Name a day and a time.")
			}
			return m, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if _, err := c.shift(ctx, b, m, start, in.Off); err != nil {
					return err
				}
				m, err = c.moment(ctx, m.ID)
				return err
			})
		}, op.Card(func(ctx context.Context, in moved) (string, string) {
			m, err := c.moment(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			if in.Off {
				return said(ctx, "Termin mit "+m.Company+" absagen", "Call off the meeting with "+m.Company), ref("moment", m.ID)
			}
			return said(ctx, "Termin mit "+m.Company+" verschieben", "Move the meeting with "+m.Company), ref("moment", m.ID)
		}))
}

// booked is a time somebody picked.
type booked struct {
	Moment int64  `json:"moment" db:"moment_id"`
	Sub    string `json:"sub"`
	Secret string `json:"secret"`
	UID    string `json:"uid"`
	Seq    int    `json:"seq"`
	Mail   string `json:"mail"`
	Lang   string `json:"lang"`
	Zone   string `json:"zone"`
}

func (c *CRM) bookedOf(ctx context.Context, where string, arg any) (booked, error) {
	return store.One[booked](ctx, c.DB, `SELECT moment_id, sub, secret, uid, seq, mail, lang, zone FROM x_booked WHERE `+where, arg)
}

func (c *CRM) wasBooked(ctx context.Context, moment int64) bool {
	_, err := c.bookedOf(ctx, `moment_id=?`, moment)
	return err == nil
}

// change is what a calendar has to know of an entry it has already.
type change struct {
	UID string `json:"uid"`
	Seq int    `json:"seq"`
	Off bool   `json:"off,omitempty"`
}

// on puts it on a mail. A cancellation goes along as a file: the part for invitations says REQUEST.
func (n change) on(out *mail.Out, m Meet, h Heads) {
	out.Auto = true
	raw := calendar(n.UID, m, h, n)
	if !n.Off {
		out.Calendar = raw
		return
	}
	out.Files = append(out.Files, mail.Attachment{Name: "cancel.ics", Mime: "text/calendar", Data: raw})
}

// meetPage is what a visitor sees of somebody's hours, or of the time they picked.
type meetPage struct {
	Name    string   `json:"name"`
	Minutes int      `json:"minutes"`
	Place   string   `json:"place,omitempty"` // empty: a call to the number they leave
	Zone    string   `json:"zone"`
	Times   []string `json:"times"`
	// Of a time that was picked:
	Token string `json:"token,omitempty"`
	Start string `json:"start,omitempty"`
	Off   bool   `json:"off,omitempty"`
	Past  bool   `json:"past,omitempty"`
	Mail  bool   `json:"mail,omitempty"` // an invitation is on its way
}

// booking is what they send.
type booking struct {
	Start string `json:"start"`
	Name  string `json:"name"`
	Mail  string `json:"mail"`
	Phone string `json:"phone"`
	Text  string `json:"text"`
	Zone  string `json:"zone"`
	Trap  string `json:"trap"`
	Took  int    `json:"took"`
}

var timeGone = fault.New(409, "taken", "Diese Zeit ist gerade vergeben worden. | | Bitte eine andere wählen, die freien stehen gleich da.", "This time has just been taken. | | Please pick another, the free ones are there in a moment.")

func (c *CRM) bookingDoors(mux *http.ServeMux) {
	front := c.Front(app.Front{File: "meet.html", Title: words.T{De: "Termin aussuchen", En: "Pick a time"}, Inside: c.inside})
	mux.HandleFunc("GET /meet/{name}", front)
	mux.HandleFunc("GET /meet/{name}/{token}", front)
	host := func(ctx context.Context, v app.Visitor) (Hours, who.Person, error) {
		h, err := c.hoursOf(ctx, `slug=?`, strings.ToLower(v.PathValue("name")))
		if err != nil {
			return h, who.Person{}, err
		}
		p, err := c.Auth.Active(ctx, h.Sub)
		if err != nil {
			return h, p, store.ErrNone // whoever left has no page
		}
		p.Via, p.Lang = who.Rule, v.Lang
		return h, p, nil
	}
	look := func(ctx context.Context, h Hours, p who.Person, but int64) (meetPage, error) {
		m := meetPage{Name: p.Name, Minutes: h.Minutes, Place: h.Place, Zone: c.Config.Zone.String()}
		ts, err := c.times(ctx, h, p, but, 5*time.Minute)
		for _, t := range ts {
			m.Times = append(m.Times, store.Time(t))
		}
		return m, err
	}
	app.Visit(c.Kit, mux, app.Door{At: "GET /meet/api/{name}", PerMinute: 40}, func(ctx context.Context, v app.Visitor, _ none) (meetPage, error) {
		h, p, err := host(ctx, v)
		if err == nil && h.Shut {
			err = store.ErrNone
		}
		if err != nil {
			return meetPage{}, err
		}
		return look(ctx, h, p, 0)
	})
	app.Visit(c.Kit, mux, app.Door{At: "POST /meet/api/{name}/book", PerMinute: 6, Title: words.T{De: "Termin über den Link gebucht", En: "Booked a time through the link"}, Most: 32 << 10}, func(ctx context.Context, v app.Visitor, in booking) (meetPage, error) {
		h, p, err := host(ctx, v)
		if err == nil && h.Shut {
			err = store.ErrNone
		}
		if err != nil {
			return meetPage{}, err
		}
		return c.book(ctx, h, p, v.Lang, in)
	})
	// Whoever has the link of the mail may see, move and call off this one time.
	theirs := func(ctx context.Context, v app.Visitor) (Hours, who.Person, booked, Moment, error) {
		b, err := c.bookedOf(ctx, `hash=?`, hashOf(v.PathValue("token")))
		if err != nil {
			return Hours{}, who.Person{}, b, Moment{}, err
		}
		m, err := store.One[Moment](ctx, c.DB, momentCols+`WHERE m.id=?`, b.Moment)
		if err != nil {
			return Hours{}, who.Person{}, b, m, err
		}
		h, p, err := host(ctx, v)
		if err == nil && h.Sub != b.Sub {
			err = store.ErrNone
		}
		return h, p, b, m, err
	}
	shown := func(ctx context.Context, h Hours, p who.Person, b booked, m Moment) (meetPage, error) {
		out, err := look(ctx, h, p, m.ID)
		start := store.Parse(m.At)
		out.Start, out.Minutes, out.Off, out.Past = m.At, int(store.Parse(m.EndAt).Sub(start).Minutes()), m.State == "off", !start.After(time.Now())
		if h.Shut || out.Past {
			out.Times = nil
		}
		return out, err
	}
	app.Visit(c.Kit, mux, app.Door{At: "GET /meet/api/{name}/{token}", PerMinute: 40}, func(ctx context.Context, v app.Visitor, _ none) (meetPage, error) {
		h, p, b, m, err := theirs(ctx, v)
		if err != nil {
			return meetPage{}, err
		}
		return shown(ctx, h, p, b, m)
	})
	type to struct {
		Start string `json:"start"`
	}
	alter := func(ctx context.Context, v app.Visitor, start string, off bool) (meetPage, error) {
		h, p, b, m, err := theirs(ctx, v)
		if err != nil {
			return meetPage{}, err
		}
		if m.State == "off" || !store.Parse(m.At).After(time.Now()) {
			return meetPage{}, fault.New(409, "over", "Dieser Termin ist schon vorbei oder abgesagt. | | Ein neuer lässt sich jederzeit aussuchen.", "This appointment is over or was called off. | | A new one can be picked any time.")
		}
		if b.Seq >= 12 {
			return meetPage{}, fault.New(409, "enough", "Dieser Termin wurde schon sehr oft geändert. | | Am besten kurz direkt melden.", "This appointment has been changed very often. | | It is best to get in touch directly.")
		}
		elsewhere := []span(nil)
		if !off {
			elsewhere = c.elsewhere(ctx, p, h.Ahead, 30*time.Second)
		}
		store.Current(ctx).Counter = "changeAppointment"
		sent := false
		err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
			at := store.Parse(start)
			if !off {
				if err := c.stillFree(ctx, h, at, m.ID, elsewhere); err != nil {
					return err
				}
			}
			var err error
			if sent, err = c.shift(ctx, b, m, at, off); err != nil {
				return err
			}
			return c.tellHost(ctx, b.Sub, m.ID, map[bool]string{true: "off", false: "moved"}[off], m.At, sent)
		})
		if err != nil {
			return meetPage{}, err
		}
		if m, err = c.moment(ctx, m.ID); err != nil {
			return meetPage{}, err
		}
		out, err := shown(ctx, h, p, b, m)
		out.Mail = sent
		return out, err
	}
	app.Visit(c.Kit, mux, app.Door{At: "POST /meet/api/{name}/{token}/move", PerMinute: 6, Title: words.T{De: "Gebuchten Termin verschoben", En: "Moved a booked time"}}, func(ctx context.Context, v app.Visitor, in to) (meetPage, error) {
		return alter(ctx, v, in.Start, false)
	})
	app.Visit(c.Kit, mux, app.Door{At: "POST /meet/api/{name}/{token}/cancel", PerMinute: 6, Title: words.T{De: "Gebuchten Termin abgesagt", En: "Called off a booked time"}}, func(ctx context.Context, v app.Visitor, _ none) (meetPage, error) {
		return alter(ctx, v, "", true)
	})
	// For their own calendar, also where no mail could be sent.
	mux.HandleFunc("GET /meet/api/{name}/{token}/termin.ics", c.Limit(20, func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		_, p, b, m, err := theirs(ctx, app.Visitor{Request: r, Lang: "de"})
		if err != nil || m.State == "off" {
			http.NotFound(w, r)
			return
		}
		meet := c.meetOf(ctx, b, m, p)
		w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="termin.ics"`)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex")
		_, _ = w.Write(calendar(b.UID, meet, Heads{From: mail.Who{Name: p.Name, Address: p.Email}}, change{UID: b.UID, Seq: b.Seq}))
	}))
}

func (c *CRM) stillFree(ctx context.Context, h Hours, at time.Time, but int64, elsewhere []span) error {
	busy, err := c.busy(ctx, h.Sub, but)
	if err != nil {
		return err
	}
	for _, t := range h.free(time.Now(), c.Config.Zone, append(busy, elsewhere...)) {
		if t.Equal(at) {
			return nil
		}
	}
	return timeGone
}

// book takes a time. Asked and written in one transaction, so two people never get the same one.
func (c *CRM) book(ctx context.Context, h Hours, p who.Person, lang string, in booking) (meetPage, error) {
	start := store.Parse(in.Start)
	name, text := cut(strings.Join(strings.Fields(in.Name), " "), 120), cut(in.Text, 1500)
	address, _ := reachable(in.Mail)
	_, phone := reachable(in.Phone)
	switch {
	case in.Trap != "" || in.Took < 2000:
		return meetPage{}, fault.New(400, "again", "Das ging etwas schnell. | | Bitte noch einmal auf Buchen drücken.", "That was a little fast. | | Please press Book once more.")
	case start.IsZero():
		return meetPage{}, fault.New(400, "start", "Wann passt es? | | Bitte eine Zeit aussuchen.", "When does it suit? | | Please pick a time.")
	case name == "":
		return meetPage{}, fault.New(400, "name", "Mit wem ist der Termin? | | Der Name fehlt noch.", "Who is the appointment with? | | The name is missing.")
	case address == "":
		return meetPage{}, fault.New(400, "mail", "Wohin geht die Bestätigung? | Die Mailadresse fehlt oder ist nicht vollständig. | Sie sieht zum Beispiel so aus: name@example.com", "Where should the confirmation go? | The mail address is missing or not complete. | One looks like this: name@example.com")
	case h.Place == "" && phone == "":
		return meetPage{}, fault.New(400, "phone", "Unter welcher Nummer passt der Anruf? | | Die Telefonnummer fehlt noch.", "Which number should be called? | | The phone number is missing.")
	case markup.MatchString(text) || len(links.FindAllString(text+" "+name, 2)) > 1 || links.MatchString(name):
		return meetPage{}, fault.New(400, "text", "Bitte ohne Links. | | Ein Satz, worum es geht, genügt.", "Please leave out links. | | One sentence on what it is about is enough.")
	}
	zone := c.Config.Zone
	if z, err := time.LoadLocation(in.Zone); err == nil && in.Zone != "" && in.Zone != "Local" {
		zone = z
	}
	elsewhere := c.elsewhere(ctx, p, h.Ahead, 30*time.Second) // may take a moment, so before the transaction
	token := secret()
	sealed, err := auth.Seal(c.Auth.Box(), token)
	if err != nil {
		return meetPage{}, err
	}
	store.Current(ctx).Counter = "changeAppointment" // undo would not tell them
	sent := false
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		type had struct{ Open, Day, Here int }
		n, err := store.One[had](ctx, c.DB, `SELECT (SELECT count(*) FROM x_booked b JOIN moment m ON m.id=b.moment_id WHERE b.mail=?1 AND m.state<>'off' AND m.at>?2) AS open,
			(SELECT count(*) FROM x_booked WHERE mail=?1 AND at>?3) AS day, (SELECT count(*) FROM x_booked WHERE sub=?4 AND at>?3) AS here`, address, store.Now(), ago(1), h.Sub)
		if err != nil {
			return err
		}
		if n.Open >= 2 || n.Day >= 4 || n.Here >= 30 {
			return fault.New(409, "enough", "Mehr Termine gehen hier gerade nicht. | | Ein gebuchter lässt sich über den Link in der Mail verschieben.", "No more appointments can be made here right now. | | One that is booked can be moved with the link in the mail.")
		}
		if err := c.stillFree(ctx, h, start, 0, elsewhere); err != nil {
			return err
		}
		company, person, err := c.comeIn(ctx, guest{name: name, mail: address, phone: phone})
		if err != nil {
			return err
		}
		x, err := c.company(ctx, company)
		if err != nil {
			return err
		}
		store.Note(ctx, ref("company", x.ID), x.Name)
		uid := mail.NewID(or(p.Email, "a@"+or(host(c.Config.URL), "crm.invalid")))
		title := words.T{De: "Telefonat mit ", En: "Call with "}
		place := phone
		if h.Place != "" {
			title, place = words.T{De: "Termin mit ", En: "Meeting with "}, h.Place
		}
		id, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": x.ID, "kind": string(Meeting), "dir": "both", "at": store.Time(start), "end_at": store.Time(start.Add(time.Duration(h.Minutes) * time.Minute)),
			"title": title.In(c.Lang()) + tame(name, 80), "place": place, "source": "ics:" + uid, "by_sub": h.Sub})
		if err != nil {
			return err
		}
		if person != 0 {
			if err := c.with(ctx, id, []int64{person}); err != nil {
				return err
			}
		}
		b := booked{Moment: id, Sub: h.Sub, Secret: sealed, UID: uid, Mail: address, Lang: lang, Zone: zone.String()}
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_booked (moment_id,sub,hash,secret,uid,mail,lang,zone,at) VALUES (?,?,?,?,?,?,?,?,?)`, id, b.Sub, hashOf(token), b.Secret, b.UID, b.Mail, b.Lang, b.Zone, store.Now()); err != nil {
			return err
		}
		if err := c.outdated(ctx, x.ID); err != nil {
			return err
		}
		if text != "" {
			// It belongs to the appointment and waits for no answer.
			if _, err := c.keepWords(ctx, x.ID, person, Enquiry{Name: name, Mail: address, Phone: phone, Text: text}, asked{Topic: words.T{De: "Worum es beim Termin geht", En: "What the appointment is about"}.In(c.Lang())}, "booked:"+uid, "ics:"+uid); err != nil {
				return err
			}
		}
		m, err := c.moment(ctx, id)
		if err != nil {
			return err
		}
		if sent, err = c.write(ctx, b, m, "booked"); err != nil {
			return err
		}
		if err := c.tellHost(ctx, h.Sub, id, "booked", "", sent); err != nil {
			return err
		}
		return c.Jobs.Add(ctx, "guest", ref("company", x.ID), newcomer{x.ID, name, address, text}, time.Time{})
	})
	if err != nil {
		return meetPage{}, err
	}
	return meetPage{Name: p.Name, Minutes: h.Minutes, Place: h.Place, Zone: c.Config.Zone.String(), Token: token, Start: store.Time(start), Mail: sent}, nil
}

func secret() string {
	b := make([]byte, 18)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// shift moves a booked time or calls it off, and writes to whoever booked it.
func (c *CRM) shift(ctx context.Context, b booked, m Moment, start time.Time, off bool) (sent bool, err error) {
	store.Note(ctx, ref("company", m.CompanyID), m.Company)
	s, what := store.Set{"state": "off"}, "off"
	if !off {
		what = "moved"
		s = store.Set{"at": store.Time(start), "end_at": store.Time(start.Add(store.Parse(m.EndAt).Sub(store.Parse(m.At))))}
	}
	if err := c.DB.Update(ctx, "moment", m.ID, s); err != nil {
		return false, err
	}
	b.Seq++
	if _, _, err := c.DB.Exec(ctx, `UPDATE x_booked SET seq=? WHERE moment_id=?`, b.Seq, m.ID); err != nil {
		return false, err
	}
	if err := c.Desk.Drop(ctx, ref("moment", m.ID), stepBrief); err != nil { // it was for another time
		return false, err
	}
	if m, err = c.moment(ctx, m.ID); err != nil {
		return false, err
	}
	return c.write(ctx, b, m, what)
}

// meetOf is a booked time as the customer's calendar shows it. Nothing they typed is in it.
func (c *CRM) meetOf(ctx context.Context, b booked, m Moment, host who.Person) Meet {
	h, _ := c.hoursOf(ctx, `sub=?`, b.Sub)
	lang := or(b.Lang, "de")
	with := strings.TrimSuffix(host.Name+", "+c.Company(ctx), ", ")
	out := Meet{Title: words.T{De: "Telefonat mit ", En: "Call with "}.In(lang) + with, Start: m.At, Minutes: int(store.Parse(m.EndAt).Sub(store.Parse(m.At)).Minutes()), Place: words.T{De: "Telefon", En: "Phone"}.In(lang)}
	if h.Place != "" {
		out.Title, out.Place = words.T{De: "Termin mit ", En: "Meeting with "}.In(lang)+with, h.Place
	}
	return out
}

// write sends the fixed mail of a booked time, with the entry for their calendar. It goes to the
// address that was typed in, which may be a stranger's: so it holds nothing the visitor wrote, not
// even the name.
func (c *CRM) write(ctx context.Context, b booked, m Moment, what string) (bool, error) {
	host, err := c.Auth.Active(ctx, b.Sub)
	if err != nil {
		return false, nil // left meanwhile
	}
	var token string
	if err := auth.Unseal(c.Auth.Box(), b.Secret, &token); err != nil {
		return false, err
	}
	h, err := c.hoursOf(ctx, `sub=?`, b.Sub)
	if err != nil {
		return false, err
	}
	zone, err := time.LoadLocation(b.Zone)
	if err != nil {
		zone = c.Config.Zone
	}
	lang, meet := or(b.Lang, "de"), c.meetOf(ctx, b, m, host)
	at := store.Parse(m.At)
	when := dated(at.In(zone), lang)
	if _, a := at.In(zone).Zone(); a != offset(at.In(c.Config.Zone)) {
		when += " (" + b.Zone + ")"
	}
	in := func(de, en string) string { return words.T{De: de, En: en}.In(lang) }
	where := in(host.Name+" ruft Sie an.", host.Name+" will call you.")
	if h.Place != "" {
		where = in("Wo: ", "Where: ") + h.Place
	}
	link := c.address("/meet/" + h.Slug + "/" + token)
	lines := map[string]string{
		"booked": in("Ihr Termin steht:", "Your appointment is set:") + "\n\n" + meet.Title + "\n" + when + "\n" + where + "\n\n" + in("Doch eine andere Zeit, oder absagen: ", "Another time after all, or call it off: ") + link,
		"moved":  in("Ihr Termin hat eine neue Zeit:", "Your appointment has a new time:") + "\n\n" + meet.Title + "\n" + when + "\n" + where + "\n\n" + in("Doch eine andere Zeit, oder absagen: ", "Another time after all, or call it off: ") + link,
		"off":    in("dieser Termin findet nicht statt:", "This appointment will not take place:") + "\n\n" + meet.Title + "\n" + when + "\n\n" + in("Eine neue Zeit aussuchen: ", "Pick a new time: ") + c.address("/meet/"+h.Slug),
	}
	subject := map[string]string{"booked": in("Termin am ", "Appointment on "), "moved": in("Neue Zeit: ", "New time: "), "off": in("Abgesagt: ", "Called off: ")}[what] + when
	text := in("Guten Tag,", "Hello,") + "\n\n" + lines[what]
	n := change{UID: b.UID, Seq: b.Seq, Off: what == "off"}
	host.Via, host.Lang = who.Rule, c.Lang()
	as := who.With(ctx, host)
	box, err := c.sender(as, "", nil)
	if err != nil { // without a mailbox of their own, from the app's address if it has one
		if c.Cell.Post == nil || c.Demo {
			return false, nil
		}
		return true, c.Jobs.Add(ctx, "notice", ref("moment", m.ID)+"/"+itoa(b.Seq), notice{b.Sub, b.Mail, subject, text, meet, n}, time.Time{})
	}
	heads := Heads{From: mail.Who{Name: box.Name, Address: box.Address}, To: []mail.Who{{Address: b.Mail}}}
	id := mail.NewID(box.Address)
	out, err := c.DB.Insert(as, "moment", store.Set{"company_id": m.CompanyID, "kind": string(Mail), "dir": "us", "at": store.Now(), "title": subject, "text": text, "gist": subject, "source": "mail:" + id, "thread": "ics:" + b.UID,
		"heads": js(heads), "files": "[]", "mailbox_id": box.ID, "by_sub": b.Sub, "state": "leaving"})
	if err != nil {
		return false, err
	}
	return true, c.Jobs.Add(ctx, "send", ref("moment", out), leaving{Moment: out, In: mailIn{CompanyID: m.CompanyID, To: []string{b.Mail}, Subject: subject, Text: text, Meeting: &meet}, Booked: &n}, time.Time{})
}

// notice is such a mail from the app's own address.
type notice struct {
	Sub     string `json:"sub"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	Meet    Meet   `json:"meet"`
	Change  change `json:"change"`
}

func (c *CRM) notify(ctx context.Context, n notice) error {
	host, err := c.Auth.Active(ctx, n.Sub)
	if err != nil {
		return nil
	}
	from := mail.Who{Name: host.Name, Address: or(host.Email, c.Cell.Post.Address)}
	out := mail.Out{To: []mail.Who{{Address: n.To}}, ReplyTo: []mail.Who{from}, Subject: n.Subject, Text: n.Text + "\n\n" + c.signature(ctx, n.Sub, host.Name)}
	n.Change.on(&out, n.Meet, Heads{From: from, To: out.To})
	return c.Cell.Mail(ctx, out)
}

func offset(t time.Time) int {
	_, o := t.Zone()
	return o
}

var (
	weekdays     = map[string][]string{"de": {"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}, "en": {"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}}
	germanMonths = []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
)

// dated writes a time out: Dienstag, 29. Dezember, 10:00 Uhr.
func dated(t time.Time, lang string) string {
	if lang == "de" {
		return fmt.Sprintf("%s, %d. %s, %s Uhr", weekdays["de"][t.Weekday()], t.Day(), germanMonths[t.Month()-1], t.Format("15:04"))
	}
	return fmt.Sprintf("%s, %d %s, %s", weekdays["en"][t.Weekday()], t.Day(), t.Month(), t.Format("15:04"))
}

// picked is the input of the card that tells somebody of a booked time.
type picked struct {
	CompanyID int64  `json:"companyId"`
	MomentID  int64  `json:"momentId"`
	What      string `json:"what"`             // booked, moved or off
	Was       string `json:"was,omitempty"`    // when it was before
	Told      bool   `json:"told"`             // a mail with the invitation went to them
	SaidID    int64  `json:"saidId,omitempty"` // what it is about, in their words
}

func (c *CRM) tellHost(ctx context.Context, sub string, moment int64, what, was string, told bool) error {
	m, err := c.moment(ctx, moment)
	if err != nil {
		return err
	}
	name, err := store.One[string](ctx, c.DB, `SELECT p.name FROM person p JOIN moment_person mp ON mp.person_id=p.id WHERE mp.moment_id=? LIMIT 1`, moment)
	if err != nil {
		name = m.Company
	}
	title := map[string]words.T{"booked": {De: " hat einen Termin gebucht", En: " booked a time"}, "moved": {De: " hat den Termin verschoben", En: " moved the appointment"}, "off": {De: " hat den Termin abgesagt", En: " called off the appointment"}}[what]
	said, _ := store.One[int64](ctx, c.DB, `SELECT id FROM moment WHERE source='booked:'||substr(?,5)`, m.Source)
	raw, _ := json.Marshal(picked{m.CompanyID, m.ID, what, was, told, said})
	_, err = c.Desk.Propose(ctx, desk.Proposal{Kind: stepBooked, Input: raw, Title: tame(name, 80) + title.In(c.Lang()), Ref: ref("moment", m.ID), For: sub, Rank: 4})
	return err
}

type newcomer struct {
	Company int64  `json:"company"`
	Name    string `json:"name"`
	Mail    string `json:"mail"`
	Text    string `json:"text"`
}

// meetGuest finds out who booked when nobody knew them: their website says it.
func (c *CRM) meetGuest(ctx context.Context, g newcomer) error {
	x, err := c.company(ctx, g.Company)
	if err != nil {
		return nil // gone meanwhile
	}
	if x.Source == "website" && x.About == "" {
		d := domain(g.Mail)
		var a asked
		if d != "" {
			if a, err = c.understand(ctx, g.Name, g.Mail, "", or(g.Text, "(They booked a time to talk and wrote nothing.)")); err != nil {
				return err
			}
		}
		s := store.Set{}
		if a.About != "" {
			s["about"] = a.About
		}
		if a.Company != "" && x.Name == d {
			s["name"], s["sole"] = a.Company, a.Sole
		}
		ctx := act(auto(ctx), "enquiry", "Nachgesehen, wer das ist", "Looked up who this is")
		store.Note(ctx, ref("company", x.ID), or(a.Company, x.Name))
		if err := c.change(ctx, "company", x.ID, s); err != nil {
			return err
		}
	}
	c.now(ctx, g.Company)
	return nil
}
