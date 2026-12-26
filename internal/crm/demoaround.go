package crm

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// The example has two neighbours that are not there: an app for invoices and offers, and a service desk.
// They answer like the real ones, for Ida and Jonas. Mara and Ben may not open them, as in many
// companies, and see their customers without them.

type elsewhere struct {
	url  string
	zone *time.Location
	mu   sync.Mutex
	last int64
	made map[string][]paper // written from here, by customer
	to   map[int64]string   // where a draft of these goes
}

func (c *CRM) demoElsewhere() *elsewhere {
	return &elsewhere{url: c.Config.URL + "/example/", zone: c.Config.Zone, last: 240, made: map[string][]paper{}, to: map[int64]string{}}
}

func (e *elsewhere) apps(ctx context.Context) []agent.OtherApp {
	if s := who.From(ctx).Sub; s != "ida" && s != "jonas" {
		return nil
	}
	return []agent.OtherApp{
		{Name: "erp", Title: "Eigen ERP", URL: e.url + "erp", Tools: []string{"erp_createDocument", "erp_getDocument", "erp_getPartner", "erp_sendDocument"}},
		{Name: "service", Title: "Eigen Kundenservice", URL: e.url + "service", Tools: []string{"service_findRequests"}},
	}
}

// books are the papers of the example's customers, by name.
func (e *elsewhere) books() map[string][]paper {
	day := func(n int) string { return time.Now().In(e.zone).AddDate(0, 0, n).Format(time.DateOnly) }
	year := day(0)[:4]
	offer := func(id int64, n, title string, net float64, days int) paper {
		return paper{ID: id, Kind: "quote", Number: "AN-" + year + "-" + n, State: "sent", Title: title, Day: day(days), Net: net, SentAt: day(days)}
	}
	bill := func(id int64, n, title string, gross float64, days, due int) paper {
		return paper{ID: id, Kind: "invoice", Number: "RE-" + year + "-" + n, State: "open", Title: title, Day: day(days), Due: day(due), Gross: gross, Late: max(0, -due)}
	}
	return map[string][]paper{
		"Hotel Astra":         {bill(198, "0198", "Kaffee für den Adventsbrunch, 18 kg", 414.09, -15, -8), offer(87, "0087", "Frühstück und Bar, 60 kg im Monat", 1188, -6)},
		"Stadtbäckerei Harms": {offer(81, "0081", "Alle sieben Filialen, 180 kg im Monat", 3564, -13)},
		"Alster Digital GmbH": {bill(203, "0203", "Lieferung Dezember, 24 kg", 552.12, -8, 6)},
		"Café Lindgrün":       {bill(201, "0201", "Lieferung Dezember, 48 kg", 1104.24, -10, 4)},
		"Café Pontonblick":    {bill(171, "0171", "Lieferung Oktober, 30 kg", 690.15, -48, -34), bill(195, "0195", "Lieferung November, 30 kg", 690.15, -17, -3)},
	}
}

func (e *elsewhere) requests() []request {
	at := func(days int, clock string) string {
		n := time.Now().In(e.zone).AddDate(0, 0, days)
		t, _ := time.Parse("15:04", clock)
		return store.Time(time.Date(n.Year(), n.Month(), n.Day(), t.Hour(), t.Minute(), 0, 0, e.zone))
	}
	return []request{
		{ID: 57, Email: "nadine@alster-digital.example", Subject: "Die Mühle steht", Gist: "Die Mühle mahlt seit Tagen nicht mehr richtig, und auf ihre Bitte hat sich niemand gemeldet", State: "working", Kinds: []string{"unhappy"}, WaitsSince: at(-2, "11:20"), At: at(-2, "11:20")},
		{ID: 61, Email: "timo@baeckerei-harms.example", Subject: "Becher", Gist: "Timo Harms fragt, ob ihr auch Becher mit eigenem Aufdruck liefert", State: "you", WaitsSince: at(-1, "15:05"), At: at(-1, "15:05")},
		{ID: 62, Email: "oltmanns@moorhof.example", Subject: "Unser Besuch", Gist: "Karin Oltmanns möchte ihre Küchenchefin zum Besuch mitbringen", State: "you", WaitsSince: at(-1, "16:40"), At: at(-1, "16:40")},
		{ID: 63, Email: "lindqvist@lotsenkoje.example", Subject: "Zweite Mühle", Gist: "Freja Lindqvist möchte eine zweite Mühle ausleihen", State: "waiting", WaitsSince: at(-3, "10:00"), At: at(-4, "09:10")},
	}
}

func (e *elsewhere) use(ctx context.Context, tool string, in, out any) error {
	app, name, _ := strings.Cut(tool, "_")
	if !slices.ContainsFunc(e.apps(ctx), func(a agent.OtherApp) bool { return a.Name == app && slices.Contains(a.Tools, tool) }) {
		return cell.ErrOff
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	var q struct {
		ID       int64  `json:"id"`
		CRM      string `json:"crm"`
		Name     string `json:"name"`
		Text     string `json:"text"`
		Email    string `json:"email"`
		Title    string `json:"title"`
		Customer struct {
			Name    string `json:"name"`
			Contact string `json:"contact"`
			Email   string `json:"email"`
		} `json:"customer"`
		Lines []struct {
			Qty   float64 `json:"qty"`
			Price float64 `json:"price"`
		} `json:"lines"`
	}
	if err := json.Unmarshal(raw, &q); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	give := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(b, out)
	}
	switch name {
	case "getPartner":
		papers := append(slices.Clone(e.made[q.Name]), e.books()[q.Name]...)
		if len(papers) == 0 {
			return fault.New(404, "no-partner", "Diesen Kunden gibt es hier nicht. | |", "There is no such customer here. | |")
		}
		return give(map[string]any{"partner": map[string]any{"id": len(q.Name), "name": q.Name, "crm": q.CRM}, "papers": papers})
	case "createDocument":
		e.last++
		p := paper{ID: e.last, Kind: "quote", State: "draft", Title: q.Title, Day: time.Now().In(e.zone).Format(time.DateOnly)}
		for _, l := range q.Lines {
			p.Net += l.Qty * l.Price
		}
		e.made[q.Customer.Name] = append([]paper{p}, e.made[q.Customer.Name]...)
		e.to[p.ID] = or(q.Customer.Email, q.Customer.Name)
		return give(p)
	case "getDocument":
		for _, l := range []map[string][]paper{e.made, e.books()} {
			for _, ps := range l {
				for _, p := range ps {
					if p.ID == q.ID {
						return give(p)
					}
				}
			}
		}
		return fault.New(404, "no-document", "Diesen Beleg gibt es hier nicht. | |", "There is no such document here. | |")
	}
	l := []request{}
	for _, r := range e.requests() {
		if q.Email != "" && r.Email == q.Email || q.Text != "" && strings.Contains(r.Email, q.Text) {
			l = append(l, r)
		}
	}
	return give(map[string]any{"requests": l})
}

// ask is use for what that app sends: it asks first, in its own words, and does it with their yes.
func (e *elsewhere) ask(ctx context.Context, tool string, in any, yes *cell.Asks, out any) error {
	if tool != "erp_sendDocument" {
		return e.use(ctx, tool, in, out)
	}
	var p paper
	if err := e.use(ctx, "erp_getDocument", in, &p); err != nil {
		return err
	}
	l := who.From(ctx).Lang
	e.mu.Lock()
	defer e.mu.Unlock()
	sum := inEuros(ctx, cents(p.Net))
	asks := cell.Asks{Key: "yes", Says: words.T{
		De: "Angebot über " + sum + " an " + e.to[p.ID] + " verschicken\n\nBetreff: Euer Angebot: " + p.Title + "\n\nGuten Tag,\n\nanbei unser Angebot über " + sum + " ohne Steuer. Unter dem Link in dieser Mail könnt ihr es ansehen und mit einem Klick annehmen.\n\nViele Grüße\nRösterei Morgenrot\n\nAnhang: Angebot.pdf",
		En: "Send the offer of " + sum + " to " + e.to[p.ID] + "\n\nSubject: Your offer: " + p.Title + "\n\nHello,\n\nattached is our offer of " + sum + " without tax. With the link in this mail you can look at it and accept it with one click.\n\nKind regards\nRösterei Morgenrot\n\nAttached: Offer.pdf"}.In(l)}
	asks.State = asks.Says
	if yes == nil || yes.State != asks.State {
		return &asks
	}
	for _, ps := range e.made {
		for i := range ps {
			if ps[i].ID == p.ID {
				ps[i].State, ps[i].SentAt, ps[i].Number = "sent", store.Now(), "AN-"+store.Now()[:4]+"-"+fmt.Sprintf("%04d", p.ID)
				p = ps[i]
			}
		}
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

const demoFerry = "faehrhaus-luettwerder.example"

var demoHome = []page{
	{URL: "https://" + demoFerry + "/", Title: "Fährhaus Lüttwerder", Links: []string{"https://" + demoFerry + "/impressum"}, Text: "Willkommen im Fährhaus Lüttwerder.\nWir sind ein Restaurant mit Festsaal direkt am Deich, mit Platz für 180 Gäste.\nSeit 1951 legt hier niemand mehr ab, aber alle kommen gern an. Bei uns arbeiten 38 Leute in Küche, Service und Garten."},
	{URL: "https://" + demoFerry + "/impressum", Title: "Impressum", Text: "Fährhaus Lüttwerder GmbH\nLüttwerder Hauptdeich 14\n21129 Hamburg\nTelefon +49 40 5550 940\nUmsatzsteuer-ID: DE000000094"},
}

// demoAsksOffer wrote this morning: what they need is known, so the next step is an offer.
func demoAsksOffer() demoCompany {
	return demoCompany{
		company: store.Set{"name": demoFerry, "domain": demoFerry, "mood": "good", "mood_why": "Will das Angebot noch diese Woche vorlegen", "standing": "Der erste Kontakt, von heute früh: Herr Tönnies braucht für Restaurant und Festsaal 22 Kilo Hafen im Monat und möchte ein Angebot, das er seiner Chefin vorlegen kann."},
		people:  []store.Set{{"name": "Arved Tönnies", "role": "Restaurantleitung", "mail": "toennies@" + demoFerry, "lang": "de"}},
		deal:    store.Set{"title": "Restaurant und Festsaal, 22 kg im Monat", "stage": "talking", "amount": euros(473), "per": "month", "why": "Er hat nach einem Angebot gefragt."},
		told: []told{
			{days: 0, clock: "07:52", kind: Mail, dir: "them", title: "Angebot für das Fährhaus", gist: "Möchte ein Angebot über 22 Kilo Hafen im Monat", body: "Guten Tag,\n\nbei einem Gast habe ich Ihre Röstung Hafen getrunken, seitdem will ich sie auch bei uns. Schicken Sie mir bitte ein Angebot über 22 Kilo Hafen im Monat, als ganze Bohne? Donnerstags liefern wäre gut.\n\nIch lege es dann gleich unserer Chefin vor.\n\nArved Tönnies"},
		},
		facts: []demoFact{{"Bedarf", "22 kg Hafen im Monat, ganze Bohne", "ein Angebot über 22 Kilo Hafen im Monat, als ganze Bohne", 0, 0}, {"Lieferung", "Donnerstags", "Donnerstags liefern wäre gut", 0, 0}},
		card: func(i demoIDs) *desk.Proposal {
			return &desk.Proposal{Op: stepOffer, Kind: stepOffer, Rank: 4, Title: "Angebot für das Fährhaus schreiben",
				Why:     "Herr Tönnies hat [heute früh](#moment/" + itoa(int(i.told[0])) + ") danach gefragt und will es gleich seiner Chefin vorlegen. Menge und Sorte stehen in seiner Mail, der Preis in eurer Liste.",
				Without: "Er legt ihr das Angebot eines anderen Rösters vor.",
				Input: input(offerIn{CompanyID: i.company, Title: "Kaffee für Restaurant und Festsaal", Per: Monthly, Who: "Arved Tönnies", Text: "Lieferung jeden Donnerstag, frei Haus, monatlich kündbar.",
					Lines: []Item{{Title: "Hafen, ganze Bohne", Qty: 22, Unit: "kg", Price: 2150, Quote: "ein Angebot über 22 Kilo Hafen im Monat, als ganze Bohne"}}})}
		},
	}
}

// demoFilled has them read from their website, as it happens to everybody who writes for the first time.
func (c *CRM) demoFilled(ctx context.Context) error {
	x, err := store.One[Company](ctx, c.DB, companyCols+`WHERE c.domain=?`, demoFerry)
	if err != nil {
		return err
	}
	s := demoSeen(demoFerry, together(demoHome, 9000))
	return c.visited(ctx, x, readDone, func(_ context.Context, x Company) (store.Set, map[string]string) { return s.set(x, demoHome) })
}

var (
	demoTrades = regexp.MustCompile(`(?i)(architekt|physiotherapie|spielestudio|yogastudio|tanzschule|restaurant|hotel|café|bäckerei|agentur|kanzlei)`)
	demoTrade  = map[string]string{"architekt": "Architektur", "physiotherapie": "Praxis", "spielestudio": "Spiele", "yogastudio": "Sport", "tanzschule": "Tanzschule", "restaurant": "Restaurant", "hotel": "Hotel", "café": "Café", "bäckerei": "Bäckerei", "agentur": "Agentur", "kanzlei": "Kanzlei"}
	demoHeads  = regexp.MustCompile(`(\d+) Leute`)
	demoPlace  = regexp.MustCompile(`([^\n,]+)[,\n]\s*(\d{5}) (\p{Lu}[\p{L}-]+)`)
	demoPhone  = regexp.MustCompile(`\+49[\d ]{6,}\d`)
	demoVAT    = regexp.MustCompile(`DE\d{9}`)
	demoFirm   = regexp.MustCompile(`(?m)^(?:Impressum: )?([^\n,]*(?:GmbH|PartGmbB|UG|KG|AG))\b`)
	demoSaid   = regexp.MustCompile(`(?m)^(?:Wir sind )?(ein\w* )?([^\n.]{12,160})\.`)
)

// demoSeen answers site.md by rules.
func demoSeen(domain, text string) siteSays {
	s := siteSays{Own: true, Country: "DE"}
	for _, d := range demoSites {
		if d.domain == domain {
			if s.Own = d.weighed.Fit > 0; !s.Own {
				return siteSays{}
			}
			s.Name, s.Sole = d.weighed.Name, d.weighed.Sole
		}
	}
	if m := demoFirm.FindStringSubmatch(text); m != nil && s.Name == "" {
		s.Name = m[1]
	} else if m := regexp.MustCompile(`Impressum: ([^,\n]+),`).FindStringSubmatch(text); m != nil && s.Name == "" {
		s.Name = m[1]
	}
	for _, line := range strings.Split(text, "\n") {
		if m := demoTrades.FindString(line); m != "" && !strings.HasPrefix(line, "--- ") && !strings.HasPrefix(line, "Willkommen") {
			s.AboutQuote, _, _ = strings.Cut(line, ".")
			s.About = upper(strings.TrimPrefix(strings.TrimPrefix(s.AboutQuote, "Wir sind ein "), "Wir sind eine ")) + "."
			s.Industry = demoTrade[strings.ToLower(m)]
			break
		}
	}
	if m := demoHeads.FindStringSubmatch(text); m != nil {
		s.Size, s.SizeQuote = m[1], m[0]
	}
	if m := demoPlace.FindStringSubmatch(text); m != nil {
		s.Street, s.Zip, s.City = strings.TrimSpace(m[1]), m[2], m[3]
	}
	s.Phone, s.VAT = demoPhone.FindString(text), demoVAT.FindString(text)
	return s
}

// demoPick finds the company meant among what the example's web gives.
func demoPick(text string) map[string]any {
	name := core(strings.SplitN(after(text, "The company: "), ",", 2)[0])
	for _, l := range strings.Split(text, "\n") {
		if n, rest, ok := strings.Cut(l, ". "); ok && name != "" && strings.Contains(strings.ToLower(rest), strings.ToLower(name)) {
			if i, err := strconv.Atoi(n); err == nil {
				return map[string]any{"number": i}
			}
		}
	}
	return map[string]any{"number": 0}
}

var demoWants = regexp.MustCompile(`(?i)[^\n.?!]*\b(\d+) (?:Kilo|kg)\b[^\n.?!]*`)

// demoOffer answers next.md where they asked for an offer and said how much.
func demoOffer(text, person string) (step, bool) {
	if strings.Contains(text, "An offer for them was written on ") {
		return step{Do: "task", Title: "Angebot für " + person + " absenden", Why: "Es liegt fertig als Entwurf da und ist noch nicht unterwegs.", Without: "Dort wartet man auf ein Angebot, das längst geschrieben ist.", Rank: 4, To: []string{person}, Points: []string{"Den Entwurf kurz prüfen", "Von dort absenden"}}, true
	}
	if !strings.Contains(text, "An offer can be written in ") || !strings.Contains(text, "They wrote last") {
		return step{}, false
	}
	last := text[strings.LastIndex(text, "\n--- 1. ")+1:]
	if i := strings.Index(last, "\n--- 2. "); i > 0 {
		last = last[:i]
	}
	m := demoWants.FindStringSubmatch(last)
	if m == nil || !strings.Contains(strings.ToLower(last), "angebot") {
		return step{}, false
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	l := ware{Title: "Hausröstung Hafen", Qty: n, Unit: "kg", Quote: strings.TrimSpace(m[0]), Price: 24, PriceQuote: "bis 20 kg im Monat 24 Euro"}
	if n >= 50 {
		l.Price, l.PriceQuote = 19.8, "ab 50 kg 19,80 Euro"
	} else if n >= 20 {
		l.Price, l.PriceQuote = 21.5, "ab 20 kg 21,50 Euro"
	}
	return step{Do: "offer", Title: "Angebot für " + person + " schreiben", Why: "Danach wurde gefragt, und wie viel sie brauchen, steht in der Mail.", Without: "Dort nimmt man das Angebot, das zuerst kommt.", Rank: 5, To: []string{person}, Text: "Lieferung jede Woche, frei Haus.", Lines: []ware{l}}, true
}
