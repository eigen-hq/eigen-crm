package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/store"
)

// The example's standing orders: Ida has given two, and one has just been carried out.

func (c *CRM) demoRoutines(ctx context.Context) error {
	now := demoNow()
	monday := time.Date(now.Year(), now.Month(), now.Day(), 8, 0, 20, 0, now.Location())
	back := 0
	for monday.Weekday() != time.Monday || monday.After(now) {
		monday = monday.AddDate(0, 0, -1)
		back++
	}
	company := func(name string) string {
		id, _ := store.One[int64](ctx, c.DB, `SELECT id FROM company WHERE name=?`, name)
		return "[" + name + "](#" + ref("company", id) + ")"
	}
	task := "Sag mir, wer sich seit zwei Wochen nicht gemeldet hat"
	found := "Zwei sind still geworden.\n\n- " + company("Fahrradmanufaktur Eilbek") + ": seit " + itoa(41-back) + " Tagen nichts. Sven Matthiesen wollte nach dem Umzug Ende November neu über Kaffee nachdenken, der müsste geschafft sein.\n- " +
		company("Kanzlei Brandis & Partner") + ": seit " + itoa(20-back) + " Tagen nichts. Das Probepaket kam gut an, wie die Partnerrunde ausging, wissen wir noch nicht.\n\n" + company("Medienhaus Kieler Straße") + " ruht wie gewünscht bis Februar."
	order, err := c.DB.Insert(ctx, "routine", store.Set{"sub": "ida", "title": "Wer sich lange nicht gemeldet hat", "task": task, "days": []int{1}, "time": "08:00", "at": store.Time(now.AddDate(0, 0, -25))})
	if err != nil {
		return err
	}
	if _, err := c.DB.Insert(ctx, "routine", store.Set{"sub": "ida", "title": "Was diese Woche reingekommen ist", "task": "Was ist diese Woche reingekommen und was ist offen?", "days": []int{5}, "time": "15:00", "at": store.Now()}); err != nil {
		return err
	}
	at := store.Time(monday)
	talk, err := c.DB.Insert(ctx, "kit_talk", store.Set{"sub": "ida", "title": "Wer sich lange nicht gemeldet hat", "ref": ref("routine", order), "at": at, "last_at": at})
	if err != nil {
		return err
	}
	for _, turn := range []map[string]any{
		{"role": "user", "text": task},
		{"role": "tool", "text": "{}", "steps": []any{map[string]any{"op": "listDeals", "title": "Geschäfte ansehen", "ok": true}, map[string]any{"op": "listMoments", "title": "Gesagtes durchsuchen", "ok": true}}},
		{"role": "assistant", "text": found},
	} {
		if _, err := c.DB.Insert(ctx, "kit_turn", store.Set{"talk": talk, "role": turn["role"], "body": js(turn), "at": at}); err != nil {
			return err
		}
	}
	if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_routine (id,last_at,talk) VALUES (?,?,?)`, order, at, talk); err != nil {
		return err
	}
	_, err = c.DB.Insert(ctx, "proposal", store.Set{"kind": app.Report, "input": js(map[string]any{"when": "jeden Montag um 8:00", "failed": false}), "title": "Wer sich lange nicht gemeldet hat", "why": found, "ref": ref("routine", order), "for_sub": "ida", "talk": talk, "rank": 3, "by_sub": "ida", "at": at})
	return err
}

var (
	again    = regexp.MustCompile(`\b(jede[nrs]?|täglich|every|each)\b`)
	monthDay = regexp.MustCompile(`\bam (\d{1,2})\. (?:jede[ns]|im) monat|\bon the (\d{1,2})(?:st|nd|rd|th)`)
	hour     = regexp.MustCompile(`\b(?:um|at) (\d{1,2})(?::(\d\d))?(?: ?uhr)?(?: ?(pm))?`)
	english  = map[string]int{"monday": 1, "tuesday": 2, "wednesday": 3, "thursday": 4, "friday": 5, "saturday": 6, "sunday": 7}
)

// demoOrder takes a standing order out of a sentence such as "Sag mir jeden Montag um 8, wer wartet".
func demoOrder(ask string) map[string]any {
	ask = strings.TrimSpace(ask)
	low := strings.ToLower(ask)
	if !again.MatchString(low) && !monthDay.MatchString(low) {
		return nil
	}
	in := map[string]any{"time": "08:00"}
	if m := hour.FindStringSubmatch(low); m != nil {
		h, _ := strconv.Atoi(m[1])
		if m[3] != "" && h < 12 {
			h += 12
		}
		in["time"] = itoa(h) + ":" + or(m[2], "00")
	}
	if m := monthDay.FindStringSubmatch(low); m != nil {
		in["monthDay"], _ = strconv.Atoi(or(m[1], m[2]))
	} else {
		var on []int
		for name, d := range days {
			if strings.Contains(low, name) {
				on = append(on, (int(d)+6)%7+1)
			}
		}
		for name, d := range english {
			if strings.Contains(low, name) {
				on = append(on, d)
			}
		}
		if len(on) == 0 && (strings.Contains(low, "woche") || strings.Contains(low, "week")) {
			on = []int{1}
		}
		in["days"] = on
	}
	// What follows the when is the order.
	task := ask
	if i := strings.IndexAny(ask, ",:"); i > 0 && i < len(ask)-3 {
		if task = strings.TrimSpace(ask[i+1:]); ask[i] == ',' {
			task = "Sag mir, " + task
		}
	}
	title := []rune(or(strings.TrimRight(strings.TrimPrefix(task, "Sag mir, "), "?."), task))
	title[0] = unicode.ToUpper(title[0])
	in["task"], in["title"] = task, cut(string(title), 44)
	for word, title := range map[string]string{"nicht gemeldet": "Wer sich lange nicht gemeldet hat", "reingekommen": "Was diese Woche reingekommen ist", "angebote": "Angebote, die lange liegen"} {
		if strings.Contains(low, word) {
			in["title"] = title
		}
	}
	return in
}

// demoRoutine takes standing orders in the example and carries them out. ran answers what a tool said.
func demoRoutine(ask string, has map[string]bool, ran func(tool string) (string, bool)) (ai.Msg, bool) {
	if !has["nothingNew"] {
		r, ok := ran("addRoutine")
		if !ok {
			if in := demoOrder(ask); in != nil {
				return call("addRoutine", in), true
			}
			return ai.Msg{}, false
		}
		var o struct{ When, Next string }
		_ = json.Unmarshal([]byte(r), &o)
		first := store.Parse(o.Next).In(demoNow().Location())
		return say("Mache ich, " + o.When + ". Zum ersten Mal liegt es am " + first.Format("2.1.") + " auf Heute."), true
	}
	low := strings.ToLower(ask)
	nothing := func(looked string) (ai.Msg, bool) { return call("nothingNew", map[string]any{"looked": looked}), true }
	if strings.Contains(low, "reingekommen") || strings.Contains(low, "offen") {
		r, ok := ran("getToday")
		if !ok {
			return call("getToday", struct{}{}), true
		}
		var t struct { // the short form, as an assistant reads it
			Cards []briefStep    `json:"cards"`
			Ours  []briefPromise `json:"ours"`
		}
		_ = json.Unmarshal([]byte(r), &t)
		var open []string
		for _, x := range t.Cards {
			if x.Company != "" && strings.HasPrefix(x.Ref, "company/") && len(open) < 4 {
				open = append(open, "- ["+x.Company+"](#"+x.Ref+"): "+x.Title)
			}
		}
		if len(open) == 0 {
			return nothing("Alles ist beantwortet, und niemand wartet auf euch.")
		}
		text := "Offen ist vor allem das hier, es liegt alles fertig vorbereitet:\n\n" + strings.Join(open, "\n")
		if n := len(t.Ours); n > 0 {
			text += "\n\nVersprochen habt ihr zuletzt noch: " + t.Ours[0].Text + "."
		}
		return say(text), true
	}
	r, ok := ran("listDeals")
	if !ok {
		return call("listDeals", struct{}{}), true
	}
	var p Pipeline
	_ = json.Unmarshal([]byte(r), &p)
	var rows []string
	line := func(d Deal, since, what string) {
		n := int(time.Since(store.Parse(since)).Hours() / 24)
		rows = append(rows, "- ["+d.Company+"](#"+ref("company", d.CompanyID)+"): seit "+itoa(n)+" Tagen "+what+". Es geht um "+d.Title+".")
	}
	switch {
	case strings.Contains(low, "gemeldet"):
		for _, d := range p.Deals {
			if d.Stage != Lost && d.Stage != Found && d.RestUntil <= demoDay(0) && d.LastAt != "" && d.LastAt < ago(14) {
				line(d, d.LastAt, "nichts gehört")
			}
		}
		if len(rows) == 0 {
			return nothing("Alle haben sich in den letzten zwei Wochen gemeldet.")
		}
		return say(map[bool]string{true: "Eine Firma ist still geworden.", false: "Diese Firmen sind still geworden."}[len(rows) == 1] + "\n\n" + strings.Join(rows, "\n")), true
	case strings.Contains(low, "angebote"):
		for _, d := range p.Deals {
			if d.Stage == Offer && d.StageAt < ago(28) {
				line(d, d.StageAt, "beim Kunden")
			}
		}
		if len(rows) == 0 {
			return nothing("Kein Angebot liegt länger als vier Wochen beim Kunden.")
		}
		return say("Diese Angebote liegen schon länger als vier Wochen.\n\n" + strings.Join(rows, "\n")), true
	}
	return say("In dieser Beispielfirma antworte ich nach einfachen Regeln, ein echtes Modell ist nicht verbunden. Mit einem Modell stünde hier die Antwort auf: " + ask), true
}
