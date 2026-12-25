package crm

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// The example: Morgenrot, a small coffee roastery in Hamburg that supplies
// offices, hotels and cafés. Everyone in it is made up.

var demoPeople = []who.Person{
	{Sub: "ida", Name: "Ida Brandt", Username: "ida", Email: "ida@morgenrot.example", Admin: true},
	{Sub: "jonas", Name: "Jonas Keller", Username: "jonas", Email: "jonas@morgenrot.example"},
	{Sub: "mara", Name: "Mara Wendt", Username: "mara", Email: "mara@morgenrot.example"},
	{Sub: "ben", Name: "Ben Arslan", Username: "ben", Email: "ben@morgenrot.example"},
}

type told struct {
	days          int // from today
	clock         string
	kind          Kind
	dir           string
	who           int // which of the people below, from 0
	title, body   string
	gist          string
	minutes       int
	place, thread string
	in            int // minutes from now instead of days and clock, on the quarter hour
}

type demoFact struct {
	key, value, quote string
	n                 int // the told it stands in
	person            int // 1 is the first; 0: the company
}

type demoPromise struct {
	ours       bool
	text       string
	days       int
	quote      string
	n          int
	kept, open bool
}

type demoCompany struct {
	company store.Set
	people  []store.Set // with mail
	deal    store.Set
	since   int         // days the deal is at its stage
	by      string      // whose customers they are; empty: Ida's
	steps   []demoStage // how the deal got there
	told    []told
	facts   []demoFact
	promise []demoPromise
	hum     []int // days ago of small older mails, for the picture over time
	card    func(ids demoIDs) *desk.Proposal
}

type demoIDs struct {
	company  int64
	people   []int64
	told     []int64
	promises []int64
}

func demo(ctx context.Context, k *app.Kit) error {
	c := &CRM{Kit: k}
	now := time.Now().In(k.Config.Zone)
	at := demoAt(now)
	for key, v := range map[string]string{"company": "Morgenrot", "website": "morgenrot.example", "lang": "de", "about": demoAbout} {
		if err := c.DB.SetSetting(ctx, key, v); err != nil {
			return err
		}
	}
	var box int64
	err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		var err error
		if box, err = c.DB.Insert(ctx, "mailbox", store.Set{"kind": "cell", "address": "ida@morgenrot.example", "name": "Ida Brandt", "sub": "ida", "since": store.Time(now.AddDate(0, -3, 0)), "at": store.Now()}); err != nil {
			return err
		}
		if _, err = c.DB.Insert(ctx, "mailbox", store.Set{"kind": "shared", "address": "hallo@morgenrot.example", "name": "Morgenrot", "sub": "ida", "everyone": true, "since": store.Time(now.AddDate(0, -3, 0)), "at": store.Now()}); err != nil {
			return err
		}
		if _, _, err = c.DB.Exec(ctx, `INSERT INTO x_box (mailbox_id,state,seen,looked_at,through) VALUES (1,'on',1284,?1,?1),(2,'on',412,?1,?1)`, store.Now()); err != nil {
			return err
		}
		return c.demoLeftOut(ctx, at)
	})
	if err != nil {
		return err
	}
	all := append(demoCompanies(), demoAsksOffer())
	for i, d := range all {
		// What the AI did, spread over the last days as it would have been.
		if err := c.demoAdd(ctx, d, box, at, now.Add(-time.Duration((len(all)-i)*147)*time.Minute)); err != nil {
			return err
		}
	}
	if err := c.demoFilled(ctx); err != nil {
		return err
	}
	if err := c.demoPapers(ctx, box, at); err != nil {
		return err
	}
	if err := c.demoOutside(ctx, box); err != nil {
		return err
	}
	if err := c.demoTeam(ctx, at); err != nil {
		return err
	}
	if err := c.demoRest(ctx, at); err != nil {
		return err
	}
	if err := c.demoMany(ctx, at); err != nil {
		return err
	}
	if err := c.demoDeals(ctx); err != nil {
		return err
	}
	return c.tomorrow(ctx)
}

// demoAt gives the time on a day from today on.
func demoAt(now time.Time) func(days int, clock string) time.Time {
	return func(days int, clock string) time.Time {
		t, _ := time.Parse("15:04", clock)
		d := time.Date(now.Year(), now.Month(), now.Day()+days, t.Hour(), t.Minute(), 0, 0, now.Location())
		if days == 0 && d.After(now) {
			d = now.Add(-25 * time.Minute) // early risers see it too
		}
		return d
	}
}

func (c *CRM) demoAdd(ctx context.Context, d demoCompany, box int64, at func(int, string) time.Time, lately time.Time) error {
	var ids demoIDs
	name, _ := d.company["name"].(string)
	me := demoPeople[0]
	for _, p := range demoPeople {
		if p.Sub == d.by {
			me = p
		}
	}
	err := c.DB.Do(when(act(auto(ctx), "readMail", "Aus deinen Mails aufgenommen", "Added from your mail"), lately.Add(-9*time.Minute)), func(ctx context.Context, _ *store.Tx) error {
		d.company["standing_at"], d.company["source"] = store.Now(), "mail"
		if d.company["at"] == nil {
			d.company["at"] = store.Time(at(-80, "09:00"))
		}
		if d.company["owner"] == nil {
			d.company["owner"] = me.Sub
		}
		var err error
		if ids.company, err = c.DB.Insert(ctx, "company", d.company); err != nil {
			return err
		}
		var mails []mail.Who
		for _, p := range d.people {
			m, _ := p["mail"].(string)
			delete(p, "mail")
			p["company_id"], p["at"] = ids.company, store.Now()
			id, err := c.DB.Insert(ctx, "person", p)
			if err != nil {
				return err
			}
			if m != "" {
				if _, err := c.DB.Insert(ctx, "address", store.Set{"person_id": id, "mail": m}); err != nil {
					return err
				}
			}
			n, _ := p["name"].(string)
			ids.people, mails = append(ids.people, id), append(mails, mail.Who{Name: n, Address: m})
		}
		ida := mail.Who{Name: me.Name, Address: me.Email}
		add := func(t told, n int) (int64, error) {
			when := at(t.days, or(t.clock, "12:00"))
			if t.in != 0 {
				when = time.Now().Add(time.Duration(t.in) * time.Minute).Round(15 * time.Minute)
				// The next meeting is always near. The others keep to the hours people meet at, also when
				// somebody looks at the example in the evening.
				if d := when.In(c.Config.Zone); t.in > 60 && (d.Hour() < 8 || d.Hour() >= 20) {
					if d.Hour() >= 20 {
						d = d.AddDate(0, 0, 1)
					}
					when = time.Date(d.Year(), d.Month(), d.Day(), 10, t.in-190, 0, 0, d.Location()).Round(15 * time.Minute)
				}
			}
			s := store.Set{"company_id": ids.company, "kind": string(t.kind), "dir": t.dir, "at": store.Time(when), "title": t.title, "text": t.body, "gist": t.gist, "place": t.place, "by_sub": me.Sub}
			if t.minutes > 0 {
				s["end_at"] = store.Time(when.Add(time.Duration(t.minutes) * time.Minute))
			}
			if t.kind == Mail {
				key := strings.ReplaceAll(strings.ToLower(name), " ", "") + itoa(n) + "@demo.example"
				s["source"], s["thread"], s["mailbox_id"] = "mail:"+key, or(t.thread, key), box
				h := Heads{From: ida, To: []mail.Who{mails[t.who]}}
				if t.dir == "them" {
					h = Heads{From: mails[t.who], To: []mail.Who{ida}}
				} else {
					s["state"] = "sent"
				}
				s["heads"] = js(h)
			}
			id, err := c.DB.Insert(ctx, "moment", s)
			if err != nil {
				return 0, err
			}
			if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_read VALUES (?)`, id); err != nil {
				return 0, err
			}
			if len(ids.people) > t.who {
				return id, c.with(ctx, id, []int64{ids.people[t.who]})
			}
			return id, nil
		}
		for i, day := range d.hum {
			dir, body, gist := "them", "Moin,\n\nbitte wieder wie gewohnt. Danke!", "Bestellt wie gewohnt nach"
			if i%2 == 1 {
				dir, body, gist = "us", "Moin,\n\nist notiert und geht am Montag raus.", "Bestellung bestätigt, geht am Montag raus"
			}
			if _, err := add(told{days: -day, clock: "10:20", kind: Mail, dir: dir, title: "Nachbestellung", body: body, gist: gist}, 100+i); err != nil {
				return err
			}
		}
		for i, t := range d.told {
			id, err := add(t, i)
			if err != nil {
				return err
			}
			ids.told = append(ids.told, id)
		}
		store.Note(ctx, ref("company", ids.company), name)
		return nil
	})
	if err != nil {
		return err
	}
	return c.DB.Do(when(act(auto(ctx), "read", "Gelesen und verstanden", "Read and understood"), lately), func(ctx context.Context, _ *store.Tx) error {
		store.Note(ctx, ref("company", ids.company), name)
		if d.deal != nil {
			d.deal["company_id"], d.deal["at"], d.deal["stage_at"] = ids.company, store.Time(at(-60, "09:00")), store.Time(at(-d.since, "11:00"))
			deal, err := c.DB.Insert(ctx, "deal", d.deal)
			if err != nil {
				return err
			}
			for _, s := range d.steps {
				if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_step VALUES (?,?,?)`, deal, store.Time(at(-s.days, "10:00")), string(s.stage)); err != nil {
					return err
				}
			}
		}
		for _, f := range d.facts {
			s := store.Set{"company_id": ids.company, "key": f.key, "value": f.value, "quote": f.quote, "at": store.Now(), "moment_id": ids.told[f.n]}
			if f.person > 0 {
				s["person_id"] = ids.people[f.person-1]
			}
			if _, err := c.DB.Insert(ctx, "fact", s); err != nil {
				return err
			}
		}
		for _, p := range d.promise {
			s := store.Set{"company_id": ids.company, "ours": p.ours, "text": p.text, "due": c.day(p.days), "quote": p.quote, "moment_id": ids.told[p.n], "at": store.Now()}
			if p.ours {
				s["owner"] = me.Sub
			}
			if p.kept {
				s["state"], s["done_at"] = string(Kept), store.Now()
			}
			id, err := c.DB.Insert(ctx, "promise", s)
			if err != nil {
				return err
			}
			ids.promises = append(ids.promises, id)
		}
		if d.card == nil {
			return nil
		}
		p := d.card(ids)
		if p == nil {
			return nil
		}
		if p.Ref == "" {
			p.Ref = ref("company", ids.company)
		}
		p.For, _ = d.company["owner"].(string)
		_, err := c.Desk.Propose(ctx, *p)
		return err
	})
}

// when dates the act back.
func when(ctx context.Context, t time.Time) context.Context {
	store.Current(ctx).At = t
	return ctx
}

func input(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

func euros(n int64) int64 { return n * 100 }

const demoAbout = `Morgenrot ist eine kleine Kaffeerösterei in Hamburg-Ottensen. Wir beliefern Büros, Hotels und Cafés in Hamburg und Umgebung mit frisch geröstetem Kaffee, jede Woche, mit eigenem Lastenrad oder Transporter.
Drei Hausröstungen: Hafen (kräftig), Alster (mild), Deich (entkoffeiniert). Preise je Kilo: bis 20 kg im Monat 24 Euro, ab 20 kg 21,50 Euro, ab 50 kg 19,80 Euro, frei Haus im Stadtgebiet.
Auf Wunsch stellen wir Mühlen und schulen das Team. Ein Probepaket mit drei Sorten ist kostenlos.
Wir duzen, wer uns duzt, sonst Sie. Wir schreiben kurz und freundlich, ohne Werbesprache.`

func (c *CRM) demoRest(ctx context.Context, at func(int, string) time.Time) error {
	ctx = who.With(ctx, who.Person{Sub: "ida", Name: "Ida Brandt", Via: who.Page, Lang: "de"})
	return c.DB.Do(ctx, func(ctx context.Context, tx *store.Tx) error {
		q, err := c.DB.Insert(ctx, "question", store.Set{"text": "Welche Kaffeemaschine haben sie?", "short": "Maschine", "by_sub": "ida", "at": store.Now()})
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE fact SET question_id=? WHERE key='Maschine'`, q); err != nil {
			return err
		}
		s, err := c.DB.Insert(ctx, "search", store.Set{"text": "Büros ab 30 Leuten in Hamburg und Umland, denen guter Kaffee wichtig ist", "title": "Büros mit Anspruch an Kaffee", "state": "waiting", "note": "46 Treffer angesehen, 14 Seiten gelesen, 5 passen.", "by_sub": "ida", "at": store.Time(at(-1, "16:10"))})
		if err != nil {
			return err
		}
		for _, p := range []store.Set{
			{"name": "Hafenlicht Software GmbH", "domain": "hafenlicht.example", "url": "https://hafenlicht.example", "about": "Entwickelt Software für Reedereien, rund 70 Leute in der Speicherstadt.", "why": "Sie werben um Leute mit ihrer Küche und haben im Herbst auf 70 Plätze erweitert. Bisher nennen sie keinen Röster.", "quote": "Unsere Küche ist das Herz des Büros, und der Kaffee dort ist Chefsache.", "city": "Hamburg", "country": "DE", "street": "Am Sandtorkai 14", "zip": "20457", "phone": "+49 40 5550 1470", "person": "Tomke Friedrichs", "fit": 3},
			{"name": "Lohbek & Partner Steuerberatung mbB", "domain": "lohbek.example", "url": "https://lohbek.example", "about": "Steuerkanzlei mit 45 Leuten an zwei Standorten.", "why": "Zwei Standorte im Stadtgebiet, viele Mandantentermine vor Ort. Sie schreiben, dass sie regionale Betriebe bevorzugen.", "quote": "Wir kaufen, wo es geht, bei Betrieben aus der Nachbarschaft.", "city": "Hamburg", "country": "DE", "street": "Eppendorfer Weg 201", "zip": "20253", "phone": "+49 40 5550 2210", "person": "Henrike Lohbek", "fit": 3},
			{"name": "Nordwind Energieplanung GmbH", "domain": "nordwind-planung.example", "url": "https://nordwind-planung.example", "about": "Plant Windparks, 38 Leute in Altona.", "why": "Zehn Minuten mit dem Lastenrad entfernt. Sie achten auf kurze Wege und Pfandverpackung.", "quote": "Kurze Wege gelten bei uns auch für das, was in der Teeküche steht.", "city": "Hamburg", "country": "DE", "street": "Große Bergstraße 88", "zip": "22767", "phone": "+49 40 5550 3380", "person": "Ole Janssen", "fit": 2},
			{"name": "Verlag Kleine Freiheit", "domain": "kleinefreiheit.example", "url": "https://kleinefreiheit.example", "about": "Kinderbuchverlag mit 32 Leuten.", "why": "Monatliche Lesungen im eigenen Haus mit Café-Ecke. Größe am unteren Rand deiner Vorgabe.", "quote": "Zu unseren Lesungen gibt es Kakao für die Kleinen und Kaffee für die Großen.", "city": "Hamburg", "country": "DE", "street": "Paul-Roosen-Straße 9", "zip": "22767", "phone": "+49 40 5550 4412", "person": "Samira Yildiz", "fit": 2},
			{"name": "Marschland Logistik KG", "domain": "marschland.example", "url": "https://marschland.example", "about": "Spedition in Stade, 140 Leute.", "why": "Groß genug, aber 45 Kilometer entfernt. Lohnt sich nur mit einer festen Tour ins Umland.", "quote": "140 Kolleginnen und Kollegen, drei Schichten, eine Kantine.", "city": "Stade", "country": "DE", "phone": "+49 4141 5550 60", "person": "Dirk Tamm", "fit": 1},
		} {
			p["search_id"], p["at"] = s, store.Now()
			if _, err := c.DB.Insert(ctx, "prospect", p); err != nil {
				return err
			}
		}
		if err := c.demoDouble(ctx, at); err != nil {
			return err
		}
		if err := c.demoDetails(ctx); err != nil {
			return err
		}
		return c.demoRoutines(ctx)
	})
}

// demoDay is a day from today on, for the example.
func demoDay(n int) string { return demoNow().AddDate(0, 0, n).Format(time.DateOnly) }

// demoNow is the time where the example's company is.
func demoNow() time.Time {
	if z, err := time.LoadLocation("Europe/Berlin"); err == nil {
		return time.Now().In(z)
	}
	return time.Now()
}
