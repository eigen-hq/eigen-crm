package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/store"
)

var askedColumn = regexp.MustCompile(`(?m)^(\d+)\. ([^:\n]*):`)

// demoList answers for a model where a list or a card is read. nil: it was about something else.
func demoList(f map[string]bool, text string) any {
	switch {
	case f["columns"] && len(f) == 1:
		type guess struct {
			N  int    `json:"n"`
			Is string `json:"is"`
		}
		out := []guess{}
		for _, g := range askedColumn.FindAllStringSubmatch(text, -1) {
			n, _ := strconv.Atoi(g[1])
			out = append(out, guess{n, string(isKept)})
		}
		return map[string]any{"columns": out}
	case f["people"] && len(f) == 1:
		if g, ok := signature(text); ok {
			return map[string]any{"people": []Given{g}}
		}
		if strings.Contains(text, "File "+demoCardName) {
			return map[string]any{"people": []Given{demoCard}}
		}
		return map[string]any{"people": []Given{}}
	}
	return nil
}

var undone = regexp.MustCompile(`(?i)[^.\n]*\b(?:klemmt|undicht|tropft|kaputt|locker|wackelt|hinfahren|nachschauen|zurückrufen|rückruf gewünscht|nachliefern|fehlt noch|jams|drive over|call back)\b[^.\n]*[.!]?`)

// demoOld reads a remark out of an old list: what sounds broken is still to be done.
func demoOld(l *learned, head, body string, n int) {
	if !strings.Contains(head, "Aus eurer Liste") && !strings.Contains(head, "From your list") {
		return
	}
	if q := strings.TrimSpace(undone.FindString(body)); q != "" {
		l.Promises = append(l.Promises, struct {
			Ours   bool   `json:"ours" jsonschema:"true: we said we would. false: they did"`
			Text   string `json:"text" jsonschema:"what, as a short phrase without a subject: send the sample"`
			Due    string `json:"due" jsonschema:"the day, 2026-01-31; empty when none was said"`
			Person string `json:"person" jsonschema:"who on their side"`
			N      int    `json:"n"`
			Quote  string `json:"quote"`
		}{Ours: true, Text: strings.Trim(q, ".! "), N: n, Quote: q})
	}
}

// demoStill proposes a day for it.
func demoStill(text, person string) (step, bool) {
	_, q, ok := strings.Cut(text, "In our own old list stands: „")
	if !ok {
		return step{}, false
	}
	q, _, _ = strings.Cut(q, "“")
	do := map[bool]string{true: "task", false: "call"}[strings.Contains(text, "\n- call: no") || person == ""]
	return step{Do: do, Title: strings.Trim(q, ".! ") + ": Termin vorschlagen", Why: "Das steht so in eurer Liste, und einen Tag dafür gibt es noch nicht.", Without: "Es bleibt liegen, bis sie von selbst anrufen.", Rank: 4, To: []string{person},
		Points: []string{"Frag, ob es noch so ist: „" + strings.Trim(q, " ") + "“", "Schlag zwei Tage vor, an denen du vorbeikommst.", "Frag, ob sonst noch etwas ansteht, dann lohnt sich die Fahrt."}}, true
}

var (
	askedNumber = regexp.MustCompile(`(?:\+|\b0)[\d\s()/.–-]{6,}\d`)
	countIn     = regexp.MustCompile(`"(\w+)":(\d+)`)
	givenList   = regexp.MustCompile(`(?i)File [^\n]+\.(?:csv|tsv|vcf|xlsx) \(number (\d+)\)`)
)

// demoLists answers in a talk where it is about a list, a card, a table or a number that called.
func demoLists(ask, all string, ran func(tool string) (string, bool)) (ai.Msg, bool) {
	low := strings.ToLower(ask)
	says := func(w string) bool { return strings.Contains(low, w) }
	if gs := givenList.FindAllStringSubmatch(all, -1); gs != nil {
		var files []fileIn
		var ids []string
		for _, g := range gs {
			n, _ := strconv.ParseInt(g[1], 10, 64)
			files, ids = append(files, fileIn{FileID: n}), append(ids, g[1])
		}
		r, ok := ran("readContacts")
		if !ok {
			return call("readContacts", map[string]any{"files": files}), true
		}
		n := map[string]int{} // of a long answer only the beginning gets here, and that is where the numbers are
		for _, g := range countIn.FindAllStringSubmatch(r, -1) {
			if _, ok := n[g[1]]; !ok {
				n[g[1]], _ = strconv.Atoi(g[2])
			}
		}
		some := func(n int, one, many string) string {
			return map[bool]string{true: "ein" + one, false: strconv.Itoa(n) + " " + many}[n == 1]
		}
		text, more := "Neu: "+some(n["companies"], " Kunde", "Kunden"), []string{}
		if there := n["people"] - n["alone"]; there > 0 {
			more = append(more, some(there, "em Ansprechpartner", "Ansprechpartnern"))
		}
		if n["deals"] > 0 {
			more = append(more, some(n["deals"], "em Geschäft", "Geschäften"))
		}
		if len(more) > 0 {
			text += " mit " + strings.Join(more, " und ")
		}
		if text += "."; n["known"] > 0 {
			text += " " + strconv.Itoa(n["known"]) + " kennt ihr schon, dort fülle ich nur Lücken."
		}
		return say(text + "\n\nHier siehst du, was daraus wird: [die Liste](#list/" + strings.Join(ids, ",") + "). Mit einem Klick auf Übernehmen sind alle da, und mit einem auch wieder weg."), true
	}
	if g, ok := signature(ask); ok && strings.Count(ask, "\n") > 1 {
		r, done := ran("takeInContacts")
		if !done {
			return call("takeInContacts", map[string]any{"entries": []Given{g}}), true
		}
		var t TakenIn
		_ = json.Unmarshal([]byte(r), &t)
		return say(or(g.Person, g.Company) + " steht jetzt bei [" + t.Name + "](#" + ref("company", t.CompanyID) + ")."), true
	}
	if (says("excel") || says("tabelle") || says("csv")) && !says("angebot") {
		link := "[Kunden als Excel](#table/exportCustomers?only=customers)"
		if says("karte") || says("einlad") || says("messe") || says("mensch") || says("ansprechpartner") {
			link = "[Ansprechpartner als Excel](#table/exportCustomers?only=customers&by=person)"
		} else if says("pipeline") || says("geschäft") || says("angebote") {
			link = "[Geschäfte als Excel](#table/exportDeals)"
		}
		return say("Bitte sehr: " + link + ". Wer keine Werbung möchte, ist darin markiert."), true
	}
	number := askedNumber.FindString(ask)
	if number == "" || !says("wer ") && !says("angerufen") && !says("rief") && len(strings.Fields(ask)) > 6 {
		return ai.Msg{}, false
	}
	r, ok := ran("findPeople")
	if !ok {
		return call("findPeople", map[string]any{"q": number}), true
	}
	var ps People
	_ = json.Unmarshal([]byte(r), &ps)
	if len(ps.People) == 0 {
		return say("Die Nummer kenne ich nicht. Sag mir, wer es war, dann trage ich sie ein."), true
	}
	p := ps.People[0]
	if ps.Near {
		return say("Genau diese Nummer kenne ich nicht, aber es ist ein Anschluss bei [" + p.Company + "](#" + ref("company", p.CompanyID) + ")."), true
	}
	return say("Das war [" + p.Name + "](#" + ref("person", p.ID) + ") von [" + p.Company + "](#" + ref("company", p.CompanyID) + ")" + map[bool]string{true: ", " + p.Role}[p.Role != ""] + "."), true
}

// demoCard is what stands on the business card one can try in the example, web/src/sample/.
const demoCardName = "visitenkarte"

var demoCard = Given{Company: "Hafenkontor Nord GmbH", Person: "Jette Albers", Role: "Office Management", Mails: []string{"jette.albers@hafenkontor-nord.example"}, Phone: "040 5550 172-21", Mobile: "0171 555 0172", Website: "hafenkontor-nord.example", Street: "Am Sandtorkai 18", Zip: "20457", City: "Hamburg", Country: "DE"}

// demoDouble is the bakery once more: it called about cups, and Jonas did not see that it was there.
func (c *CRM) demoDouble(ctx context.Context, at func(int, string) time.Time) error {
	when := store.Time(at(-19, "11:20"))
	id, err := c.DB.Insert(ctx, "company", store.Set{"name": "Stadtbäckerei Harms GmbH", "city": "Hamburg", "country": "DE", "phone": "040 5550 77-0", "owner": "jonas", "source": "jonas", "at": when})
	if err != nil {
		return err
	}
	timo, err := c.DB.Insert(ctx, "person", store.Set{"company_id": id, "name": "Timo Harms", "mobile": "0172 5550772", "lang": "de", "at": when})
	if err != nil {
		return err
	}
	talk, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": id, "kind": string(Call), "dir": "both", "at": when, "title": "Fragte nach Bechern", "text": "Timo Harms rief an: ob wir auch Pappbecher mit ihrem Logo haben. Wir liefern welche, ab 1.000 Stück.", "gist": "Sucht Pappbecher mit Logo, ab 1.000 Stück geht das", "by_sub": "jonas"})
	if err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_read VALUES (?)`, talk); err != nil {
		return err
	}
	if err := c.with(ctx, talk, []int64{timo}); err != nil {
		return err
	}
	return c.double(ctx, none{})
}
