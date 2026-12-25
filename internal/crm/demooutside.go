package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/auth"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// The example's people from outside: a yoga studio has just asked something on the website, and a
// customer picked a time with Ida this morning.

var demoPages = map[string]page{
	"yogahaus-winterhude.example": {URL: "https://yogahaus-winterhude.example/", Title: "Yogahaus Winterhude", Text: "Yogastudio mit drei Räumen und einem kleinen Café in Hamburg-Winterhude.\nImpressum: Yogahaus Winterhude, Wiebke Thomsen, Mühlenkamp 31, 22303 Hamburg"},
	"tanzwerk-altona.example":     {URL: "https://tanzwerk-altona.example/", Title: "Tanzwerk Altona", Text: "Tanzschule mit vier Sälen und einer Bar im Hof in Hamburg-Altona.\nImpressum: Tanzwerk Altona GmbH, Mara Lindholm, Gaußstraße 60, 22765 Hamburg"},
}

func (c *CRM) demoOutside(ctx context.Context, box int64) error {
	for k, v := range map[string]string{"enquiries.for": "ida", "legal.of": "morgenrot.example", "privacy.found": "https://morgenrot.example/datenschutz", "imprint.found": "https://morgenrot.example/impressum"} {
		if err := c.DB.SetSetting(ctx, k, v); err != nil {
			return err
		}
	}
	h, err := c.hoursFor(ctx, demoPeople[0])
	if err != nil {
		return err
	}
	now := time.Now()
	for i, e := range []Enquiry{
		{State: "out", Why: "Will euch Werbung bei Suchmaschinen verkaufen.", Name: "Marvin Schell", Mail: "kontakt@platz-eins.example", Text: "Guten Tag, uns ist aufgefallen, dass Ihre Webseite bei Google nicht auf Platz 1 steht. Wir ändern das, garantiert, ab 99 Euro im Monat. Wann passt ein kurzes Gespräch?"},
		{State: "out", Why: "trap", Name: "JamesKef", Mail: "james@quick-gains.example", Text: "Verdienen Sie 4.000 Euro am Tag, ohne Risiko."},
	} {
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_enquiry (state,why,name,mail,text,lang,words,same,at) VALUES (?,?,?,?,?,'de',?,?,?)`, e.State, e.Why, e.Name, e.Mail, e.Text, hashOf(e.Text), hashOf(e.Text, e.Mail), store.Time(now.Add(-time.Duration(31+i*49)*time.Hour))); err != nil {
			return err
		}
	}
	if err := c.demoBooked(ctx, h, box, now.Add(-95*time.Minute)); err != nil {
		return err
	}
	return c.demoAsks(ctx, h, now.Add(-4*time.Minute))
}

func (c *CRM) demoAsks(ctx context.Context, h Hours, at time.Time) error {
	const words = "Guten Tag,\n\nwir eröffnen im Februar unser drittes Studio in Winterhude und möchten dort im Foyer guten Filterkaffee ausschenken, etwa 12 Kilo im Monat. Liefern Sie nach Winterhude, und können wir vorher probieren?\n\nHerzliche Grüße\nWiebke Thomsen"
	ctx = when(act(who.As(ctx, who.Visitor), "enquiry", "Anfrage über die Webseite", "Enquiry through the website"), at)
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		n, _, err := c.DB.Exec(ctx, `INSERT INTO x_enquiry (state,name,mail,text,lang,words,same,at) VALUES ('in','Wiebke Thomsen','wiebke@yogahaus-winterhude.example',?,'de',?,?,?)`, words, hashOf(words), hashOf(words, "wiebke"), store.Time(at))
		if err != nil {
			return err
		}
		company, person, err := c.comeIn(ctx, guest{name: "Wiebke Thomsen", mail: "wiebke@yogahaus-winterhude.example", company: "Yogahaus Winterhude", about: "Yogastudio mit drei Räumen und einem kleinen Café."})
		if err != nil {
			return err
		}
		if err := c.DB.Update(ctx, "company", company, store.Set{"city": "Hamburg", "country": "DE", "standing": "Eröffnet im Februar ein drittes Studio und möchte im Foyer Filterkaffee ausschenken, etwa 12 Kilo im Monat. Will vorher probieren.", "standing_at": store.Time(at), "at": store.Time(at)}); err != nil {
			return err
		}
		store.Note(ctx, ref("company", company), "Yogahaus Winterhude")
		moment, err := c.keepWords(ctx, company, person, Enquiry{At: store.Time(at), Name: "Wiebke Thomsen", Mail: "wiebke@yogahaus-winterhude.example", Text: words}, asked{Topic: "Filterkaffee für das Yogahaus", Want: "Filterkaffee fürs neue Studio in Winterhude, etwa 12 Kilo im Monat, vorher probieren."}, "ask:"+itoa(int(n)), "")
		if err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_read VALUES (?)`, moment); err != nil {
			return err
		}
		if _, err := c.DB.Insert(ctx, "deal", store.Set{"company_id": company, "title": "Filterkaffee fürs Foyer", "stage": string(Talking), "amount": euros(288), "per": string(Monthly), "stage_at": store.Time(at), "at": store.Time(at), "why": "Sie haben einen Bedarf genannt."}); err != nil {
			return err
		}
		if _, err := c.DB.Insert(ctx, "fact", store.Set{"company_id": company, "key": "Bedarf", "value": "12 kg im Monat", "quote": "etwa 12 Kilo im Monat", "at": store.Time(at), "moment_id": moment}); err != nil {
			return err
		}
		_, err = c.Desk.Propose(ctx, desk.Proposal{Op: "sendMail", Kind: "sendMail", Rank: 5, For: "ida", Ref: ref("company", company), Title: "Antwort an Wiebke Thomsen", Why: "Gerade über eure Webseite gekommen. Ihre zwei Fragen lassen sich gleich beantworten.", Without: "Sie fragt den nächsten Röster.",
			Input: input(mailIn{CompanyID: company, To: []string{"wiebke@yogahaus-winterhude.example"}, ReplyTo: moment, Subject: "Ihre Anfrage: Filterkaffee für das Yogahaus",
				Text: "Guten Tag Wiebke Thomsen,\n\ndanke für Ihre Nachricht. Nach Winterhude liefern wir jede Woche, frei Haus. Bei 12 Kilo im Monat kostet das Kilo 24 Euro.\n\nProbieren können Sie vorher gern: Ein Paket mit unseren drei Röstungen bringe ich Ihnen kostenlos vorbei. Wann wir kurz dazu telefonieren, suchen Sie sich hier aus:\n" + c.address("/meet/"+h.Slug)})})
		return err
	})
}

func (c *CRM) demoBooked(ctx context.Context, h Hours, box int64, at time.Time) error {
	type known struct{ Company, Person int64 }
	k, err := store.One[known](ctx, c.DB, `SELECT p.company_id AS company, p.id AS person FROM person p WHERE p.name='Aylin Demir'`)
	if err != nil {
		return err
	}
	busy, err := c.busy(ctx, "ida", 0)
	if err != nil {
		return err
	}
	var start time.Time
	for _, t := range h.free(time.Now(), c.Config.Zone, busy) {
		if start = t; t.In(c.Config.Zone).Hour() == 14 {
			break
		}
	}
	const phone, words = "+49 40 5550 618", "Im Januar drehen wir zwei Tage mit 60 Leuten am Set. Geht dafür Kaffee samt Maschine?"
	uid, token := "demo-aylin@morgenrot.example", secret()
	sealed, err := auth.Seal(c.Auth.Box(), token)
	if err != nil {
		return err
	}
	ctx = when(act(who.As(ctx, who.Visitor), "POST /meet/api/{name}/book", "Termin über den Link gebucht", "Booked a time through the link"), at)
	store.Current(ctx).Counter = "changeAppointment"
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		store.Note(ctx, ref("company", k.Company), "Nordlicht Filmproduktion")
		meet, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": k.Company, "kind": string(Meeting), "dir": "both", "at": store.Time(start), "end_at": store.Time(start.Add(30 * time.Minute)), "title": "Telefonat mit Aylin Demir", "place": phone, "source": "ics:" + uid, "by_sub": "ida"})
		if err != nil {
			return err
		}
		if err := c.with(ctx, meet, []int64{k.Person}); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_booked (moment_id,sub,hash,secret,uid,mail,lang,zone,at) VALUES (?,'ida',?,?,?,'aylin@nordlicht-film.example','de','Europe/Berlin',?)`, meet, hashOf(token), sealed, uid, store.Time(at)); err != nil {
			return err
		}
		said, err := c.keepWords(ctx, k.Company, k.Person, Enquiry{At: store.Time(at), Name: "Aylin Demir", Mail: "aylin@nordlicht-film.example", Phone: phone, Text: words}, asked{Topic: "Worum es beim Termin geht", Want: "Kaffee samt Maschine für zwei Drehtage im Januar, 60 Leute."}, "booked:"+uid, "ics:"+uid)
		if err != nil {
			return err
		}
		subject := "Termin am " + dated(start.In(c.Config.Zone), "de")
		sent, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": k.Company, "kind": string(Mail), "dir": "us", "at": store.Time(at), "title": subject, "text": "Guten Tag,\n\nIhr Termin steht:\n\nTelefonat mit Ida Brandt, Morgenrot\n" + dated(start.In(c.Config.Zone), "de") + "\nIda Brandt ruft Sie an.\n\nDoch eine andere Zeit, oder absagen: " + c.address("/meet/"+h.Slug+"/"+token),
			"gist": subject, "source": "mail:" + uid, "thread": "ics:" + uid, "mailbox_id": box, "by_sub": "ida", "state": "sent", "heads": js(Heads{From: mail.Who{Name: "Ida Brandt", Address: "ida@morgenrot.example"}, To: []mail.Who{{Address: "aylin@nordlicht-film.example"}}})})
		if err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_read VALUES (?),(?)`, said, sent); err != nil {
			return err
		}
		return c.tellHost(ctx, "ida", meet, "booked", "", true)
	})
}

var (
	demoSells = regexp.MustCompile(`(?i)google|seo\b|platz (1|eins)|ranking|backlink|bitcoin|krypto|kredit|webdesign`)
	demoWorks = regexp.MustCompile(`(?i)bewerb|praktikum|lebenslauf|ausbildung`)
	between10 = regexp.MustCompile(`(?s)=={8}\n(.*?)\n=={8}`)
)

// demoAsked sorts an enquiry by simple rules.
func demoAsked(text string) asked {
	parts := between10.FindAllStringSubmatch(text, 2)
	if len(parts) == 0 {
		return asked{Is: "asks"}
	}
	said := strings.TrimSpace(parts[0][1])
	a := asked{Is: "asks", Topic: "Ihre Frage"}
	for _, s := range regexp.MustCompile(`[.?!\n]+`).Split(said, -1) {
		if s = strings.TrimSpace(s); len(s) > 24 {
			a.Want = s + "."
			break
		}
	}
	a.Want = or(a.Want, said)
	if k := kilos.FindStringSubmatch(said); k != nil {
		a.Topic = k[1] + " Kilo Kaffee im Monat"
	}
	switch {
	case demoSells.MatchString(said):
		a.Is, a.Why = "sells", "Will euch etwas verkaufen."
	case demoWorks.MatchString(said):
		a.Is, a.Why, a.Want = "other", "Eine Bewerbung.", "Jemand möchte bei euch arbeiten."
	}
	if len(parts) > 1 {
		title, rest, _ := strings.Cut(parts[1][1], "\n")
		a.Company, a.About = title, strings.TrimSpace(strings.SplitN(rest, "\n", 2)[0])
	}
	return a
}

// demoEnquiry answers what came through the website: by mail with the link, or with what to say on the phone.
func demoEnquiry(text string) (step, bool) {
	head := after(text, "\n--- 1. ")
	if !strings.HasPrefix(head, "Left on our website") || !strings.Contains(text, "They wrote last") {
		return step{}, false
	}
	_, name, _ := strings.Cut(head, "who says to be ")
	name, address, _ := strings.Cut(name, " <")
	address, _, _ = strings.Cut(address, ">")
	if address == "" {
		return step{Do: "call", Title: name + " zurückrufen", Why: "Kam gerade über eure Webseite, mit der Bitte um einen Anruf.", Without: "Dort wartet jemand auf euch und fragt sonst woanders.", Rank: 5, To: []string{name},
			Points: []string{"Danke für die Nachricht, und sag gleich, dass du von der Rösterei anrufst.", "Frag, wie viele Leute dort Kaffee trinken und welche Maschine da steht.", "Biete ein kostenloses Probepaket mit drei Sorten an.", "Frag nach einer Mailadresse für das Angebot."}}, true
	}
	s := step{Do: "mail", Title: "Antwort an " + name, Why: "Kam gerade über eure Webseite. Wer schnell antwortet, wird es meistens.", Without: "Dort fragt man den nächsten Röster.", Rank: 5, To: []string{address}, ReplyTo: 1,
		Text: "Guten Tag " + name + ",\n\ndanke für Ihre Nachricht. Wir liefern in Hamburg jede Woche, frei Haus. Bis 20 Kilo im Monat kostet das Kilo 24 Euro, darüber 21,50 Euro.\n\nEin Probepaket mit unseren drei Röstungen bringe ich Ihnen kostenlos vorbei."}
	if link := after(text, " themselves: "); strings.HasPrefix(link, "http") {
		s.Text += " Wann wir kurz dazu telefonieren, suchen Sie sich hier aus:\n" + link
	}
	return s, true
}

var demoOften = regexp.MustCompile(`(?i)\bnur\b|\btermine?\b|gebucht|buchen`)

// demoHours changes when Ida can be booked, from sentences such as "nur dienstags und donnerstags nachmittags".
func demoHours(ask string, has map[string]bool, result func(string) (string, bool)) (ai.Msg, bool) {
	low := strings.ToLower(ask)
	if !has["saveMeetingLink"] || !demoOften.MatchString(low) {
		return ai.Msg{}, false
	}
	var week []Stretch
	from, to := "09:00", "17:00"
	switch {
	case strings.Contains(low, "nachmittag"):
		from = "13:00"
	case strings.Contains(low, "vormittag"), strings.Contains(low, "morgens"):
		to = "12:00"
	}
	for _, d := range []string{"montag", "dienstag", "mittwoch", "donnerstag", "freitag", "samstag"} {
		if strings.Contains(low, d+"s") || strings.Contains(low, d+"n") || strings.Contains(low, "am "+d) || strings.Contains(low, "und "+d) {
			week = append(week, Stretch{int(days[d]), from, to})
		}
	}
	if len(week) == 0 {
		return ai.Msg{}, false
	}
	r, done := result("saveMeetingLink")
	if !done {
		return call("saveMeetingLink", map[string]any{"days": week}), true
	}
	var l MeetingLink
	_ = json.Unmarshal([]byte(r), &l)
	next := ""
	if len(l.Next) > 0 {
		next = " Der nächste freie Termin ist " + dated(store.Parse(l.Next[0]).In(demoNow().Location()), "de") + "."
	}
	return say("Erledigt. Über deinen Link kann man dich jetzt nur noch dann buchen." + next + " Was schon ausgemacht ist, bleibt."), true
}

// demoCalendar is what stands at any address of a calendar in the example: a week with a dentist, a day off and
// a customer, as Google writes it.
func demoCalendar(_ context.Context, address string) ([]byte, error) {
	if !strings.HasSuffix(address, ".ics") {
		return nil, site.ErrPage
	}
	zone, _ := time.LoadLocation("Europe/Berlin")
	now := time.Now().In(zone)
	day := func(n int) time.Time { // the next working days
		d := now
		for n > 0 {
			if d = d.AddDate(0, 0, 1); d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
				n--
			}
		}
		return d
	}
	at := func(d time.Time, h, m int) string {
		return time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, zone).UTC().Format("20060102T150405Z")
	}
	return []byte("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Google Inc//Google Calendar 70.9054//EN\r\nX-WR-CALNAME:Ida privat\r\n" +
		"BEGIN:VEVENT\r\nUID:zahnarzt@google.example\r\nDTSTART:" + at(day(1), 10, 0) + "\r\nDTEND:" + at(day(1), 11, 30) + "\r\nSUMMARY:Zahnarzt\r\nTRANSP:OPAQUE\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:frei@google.example\r\nDTSTART;VALUE=DATE:" + day(6).Format("20060102") + "\r\nSUMMARY:Urlaub\r\nEND:VEVENT\r\n" +
		"BEGIN:VEVENT\r\nUID:astra@google.example\r\nDTSTART:" + at(day(2), 15, 0) + "\r\nDTEND:" + at(day(2), 16, 0) + "\r\nSUMMARY:Verkostung im Frühstücksraum\r\nLOCATION:Hotel Astra\\, Hamburg\r\nORGANIZER:mailto:ida@morgenrot.example\r\nATTENDEE;PARTSTAT=ACCEPTED:mailto:m.sommer@hotel-astra.example\r\nTRANSP:OPAQUE\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"), nil
}
