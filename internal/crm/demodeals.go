package crm

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// The example's contracts, its goal for the quarter and how its customers came, and the rules by which it
// hears of them.

var (
	demoRuns    = regexp.MustCompile(`(?i)[^.!?\n]*\b(?:verläng|läuft (?:erst einmal |noch )?bis|bleib\w* (?:gern )?dabei)(?:[^.!?\n]|\d\.)*[.!?]?`)
	demoStops   = regexp.MustCompile(`(?i)[^.!?\n]*\b(?:kündig(?:en|t)\b|hör(?:en|t)\b[^.!?\n]*\bauf\b|bestell(?:en|t) nicht mehr)(?:[^.!?\n]|\d\.)*[.!?]?`)
	demoWritDay = regexp.MustCompile(`(?i)(\d{1,2})\. ?(januar|februar|märz|april|mai|juni|juli|august|september|oktober|november|dezember|\d{1,2}\.)(?: ?(\d{4}))?`)
	demoNotice  = regexp.MustCompile(`(?i)(\d+|ein|eine|einen|zwei|drei|vier|sechs) (monat|woche|tag)\w* (?:vorher|kündigungsfrist|zum)`)
	demoCameBy  = map[string]string{"empfohlen": "Empfehlung", "messe": "Messe", "webseite gefunden": "Webseite"}
	demoMoney   = regexp.MustCompile(`(\d[\d.]*)\s*(?:€|euro)`)
	demoQuarter = map[string]int{"ersten": 1, "zweiten": 2, "dritten": 3, "vierten": 4, "first": 1, "second": 2, "third": 3, "fourth": 4}
)

// demoUntil finds the last day a sentence speaks of: 31. März, 31.3.2027 or the end of a year.
func demoUntil(s string) string {
	now := demoNow()
	low := strings.ToLower(s)
	for mark, year := range map[string]int{"ende des jahres": now.Year(), "ende nächsten jahres": now.Year() + 1, "ende nächstes jahr": now.Year() + 1, "jahresende": now.Year()} {
		if strings.Contains(low, mark) {
			return strconv.Itoa(year) + "-12-31"
		}
	}
	if strings.Contains(low, "monatsende") {
		return time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}
	m := demoWritDay.FindStringSubmatch(low)
	if m == nil {
		return ""
	}
	day, _ := strconv.Atoi(m[1])
	month, _ := strconv.Atoi(strings.TrimSuffix(m[2], "."))
	for i, name := range monthsDe {
		if strings.EqualFold(name, m[2]) {
			month = i + 1
		}
	}
	year, _ := strconv.Atoi(m[3])
	if year == 0 {
		if year = now.Year(); time.Date(year, time.Month(month), day, 23, 0, 0, 0, now.Location()).Before(now) {
			year++
		}
	}
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
}

// demoTerms hears how long something runs, that somebody stops, and how they came.
func demoTerms(l *learned, body string, n int) {
	t := &l.Terms
	if s := demoStops.FindString(body); s != "" && !strings.Contains(strings.ToLower(s), "kündigungsfrist") {
		t.Leaves, t.Until, t.Quote, t.N = true, demoUntil(s), strings.TrimSpace(s), n
		for reason, marks := range map[string][]string{"Preis": {"teuer", "preis"}, "Anderer Anbieter": {"anderen anbieter", "anderer anbieter"}, "Kein Bedarf": {"schließen", "brauchen keinen"}} {
			for _, m := range marks {
				if strings.Contains(strings.ToLower(body), m) {
					t.Why = reason
				}
			}
		}
	} else if s := demoRuns.FindString(body); s != "" && demoUntil(s) != "" {
		t.Until, t.Quote, t.N = demoUntil(s), strings.TrimSpace(s), n
		if k := demoNotice.FindStringSubmatch(body); k != nil {
			num := map[string]string{"ein": "1", "eine": "1", "einen": "1", "zwei": "2", "drei": "3", "vier": "4", "sechs": "6"}[strings.ToLower(k[1])]
			t.Notice = or(num, k[1]) + " " + map[string]string{"monat": "months", "woche": "weeks", "tag": "days"}[strings.ToLower(k[2])]
		}
	}
	for mark, how := range demoCameBy {
		if i := strings.Index(strings.ToLower(body), mark); i >= 0 && l.Came.How == "" {
			l.Came.How, l.Came.Quote, l.Came.N = how, sentence(body, i), n
		}
	}
}

// demoGoal takes a goal out of a sentence such as "Im ersten Quartal wollen wir 60.000 € neu gewinnen, Ben 20.000 €".
func demoGoal(ask string, result func(tool string) (string, bool)) (ai.Msg, bool) {
	low := strings.ToLower(ask)
	if !strings.Contains(low, "quartal") && !strings.Contains(low, "quarter") && !strings.Contains(low, "ziel") || !demoMoney.MatchString(low) {
		return ai.Msg{}, false
	}
	if _, ok := result("setGoal"); ok {
		return say("Ist gesetzt. Wie es darum steht, siehst du ab jetzt ganz oben unter [Geschäfte](/deals)."), true
	}
	now := demoNow()
	year, q := now.Year(), (int(now.Month())+2)/3
	for word, n := range demoQuarter {
		if strings.Contains(low, word+" quart") {
			if n < q {
				year++
			}
			q = n
		}
	}
	if strings.Contains(low, "nächste") {
		if q++; q > 4 {
			year, q = year+1, 1
		}
	}
	goals := []map[string]any{}
	from := 0
	for _, m := range demoMoney.FindAllStringSubmatchIndex(low, -1) {
		n, _ := strconv.ParseInt(strings.ReplaceAll(low[m[2]:m[3]], ".", ""), 10, 64)
		g := map[string]any{"amount": n * 100}
		for _, p := range demoPeople {
			first, _, _ := strings.Cut(strings.ToLower(p.Name), " ")
			if strings.Contains(low[from:m[0]], first) {
				g["owner"] = p.Sub
			}
		}
		goals, from = append(goals, g), m[1]
	}
	return call("setGoal", map[string]any{"quarter": strconv.Itoa(year) + "-Q" + strconv.Itoa(q), "goals": goals}), true
}

// demoLeft bought for a year and stopped.
func demoLeft() demoCompany {
	return demoCompany{by: "ben", since: 402, steps: []demoStage{{430, Contacted}, {421, Talking}, {412, Offer}},
		company: store.Set{"name": "Buchcafé Zeilensprung", "domain": "zeilensprung.example", "about": "Buchhandlung mit Café in Altona.", "industry": "Handel", "city": "Hamburg", "country": "DE", "mood": "good", "standing": "Haben ein Jahr lang bestellt und das Café im Herbst geschlossen. Im Guten auseinandergegangen."},
		people:  []store.Set{{"name": "Marlene Voss", "role": "Inhaberin", "mail": "marlene@zeilensprung.example", "lang": "de"}},
		deal: store.Set{"title": "Café, 10 kg im Monat", "stage": "won", "amount": euros(240), "per": "month", "reason": "Regional", "runs_until": demoDay(-38), "left_why": "Café geschlossen",
			"terms_quote": "Zum Monatsende schließen wir das Café, ab dann brauchen wir keinen Kaffee mehr."},
		told: []told{{days: -52, clock: "18:05", kind: Mail, dir: "them", title: "Leider Schluss mit dem Café", gist: "Schließen das Café und brauchen keinen Kaffee mehr", body: "Hallo Ben,\n\nZum Monatsende schließen wir das Café, ab dann brauchen wir keinen Kaffee mehr. An euch lag es nicht, im Gegenteil.\n\nMarlene"}},
	}
}

// demoDeals adds what belongs to deals and not to one company: contracts, a goal, how customers came, what was expected.
func (c *CRM) demoDeals(ctx context.Context) error {
	company := func(name string) int64 {
		id, _ := store.One[int64](ctx, c.DB, `SELECT id FROM company WHERE name=?`, name)
		return id
	}
	person := who.With(ctx, who.Person{Sub: "ida", Name: "Ida Brandt", Via: who.Page, Lang: "de"})
	err := c.DB.Do(person, func(ctx context.Context, tx *store.Tx) error {
		for name, came := range map[string]string{"Hotel Astra": "Empfehlung", "Café Pontonblick": "Empfehlung", "Weinhandlung Rebenreich": "Empfehlung", "Praxis Dr. Vogt": "Empfehlung", "Abendschule Barkhof": "Messe", "Planwerk Nordheide": "Messe", "Alster Digital GmbH": "Messe",
			"Nordlicht Filmproduktion": "Webseite", "Yogahaus Gezeiten": "Webseite", "Buchcafé Zeilensprung": "Webseite"} {
			if _, err := tx.ExecContext(ctx, `UPDATE company SET came=? WHERE name=?`, came, name); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE deal SET runs_until=?, notice='4 weeks', terms_quote=? WHERE company_id=? AND stage='won'`, demoDay(66), demoStays(), company("Café Lindgrün")); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE deal SET terms_moment=(SELECT id FROM moment WHERE company_id=deal.company_id AND instr(text, terms_quote)>0) WHERE terms_quote<>''`); err != nil {
			return err
		}
		if _, err := c.DB.Insert(ctx, "deal", store.Set{"company_id": company("Abendschule Barkhof"), "title": "Zwei Mühlen für die Cafeteria", "stage": "offer", "amount": euros(2400), "per": "once", "stage_at": ago(4), "at": ago(9), "close_on": demoDay(9)}); err != nil {
			return err
		}
		for _, g := range []store.Set{{"owner": "", "amount": euros(24000)}, {"owner": "ben", "amount": euros(9000)}} {
			g["quarter"], g["per"] = quarter(demoNow()), "year"
			if _, err := c.DB.Insert(ctx, "goal", g); err != nil {
				return err
			}
		}
		// What stood there when the last months began.
		now := demoNow()
		for back := 0; back <= 4; back++ {
			first := time.Date(now.Year(), now.Month()-time.Month(back), 1, 6, 0, 0, 0, now.Location())
			if _, err := tx.ExecContext(ctx, `INSERT INTO x_forecast (month, deal_id, amount, per, percent)
				SELECT ?1, d.id, d.amount, d.per, CASE (SELECT stage FROM x_step WHERE deal_id=d.id AND at<?2 ORDER BY at DESC LIMIT 1) WHEN 'offer' THEN 65 WHEN 'talking' THEN 40 ELSE 15 END
				FROM deal d WHERE d.amount>0 AND (d.stage IN ('won','lost') OR d.stage='offer' AND d.close_on='') AND d.stage_at>=?2 AND d.stage_at<?3 AND EXISTS (SELECT 1 FROM x_step WHERE deal_id=d.id AND at<?2)`, first.Format("2006-01"), store.Time(first), store.Time(first.AddDate(0, 2, 0))); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.contracts(who.With(ctx, who.App(who.Rule, "de")))
}

func demoStays() string {
	return "Wir bleiben gern dabei, noch einmal ein Jahr, also bis zum " + demoDate(66) + "."
}
