package crm

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/words"
)

// The example company has no model of its own. This one plays by simple rules,
// so that every step can be walked through without one: it reads kilos and
// promises, writes plain mails, and says so where its rules end.
func demoModel(*app.Kit) http.RoundTripper {
	return &scripted{form: demoForm, talk: demoTalk, pace: 14 * time.Millisecond}
}

// demoSpeech stands for a speech model where there is none: speaking can be tried, and what comes out
// is a prepared sentence (kit/web/src/voice.ts), by what one is at.
const demoSpeech = "example"

func demoSpoken(lang string) map[string]string {
	return map[string]string{
		"":        words.T{De: "Gerade mit Jan von Werft 9 telefoniert, sie nehmen 40 Kilo im Monat. Ich schicke morgen das Angebot.", En: "Just called Jan at Werft 9, they will take 40 kg a month. I will send the offer tomorrow."}.In(lang),
		"company": words.T{De: "Lief gut, sie nehmen 40 Kilo im Monat. Ich schicke morgen das Angebot.", En: "Went well, they will take 40 kg a month. I will send the offer tomorrow."}.In(lang),
	}
}

// scripted answers the model API: forms are filled in by one function, talks held by another.
type scripted struct {
	form func(fields map[string]bool, system, text string) any
	talk func(msgs []spoken, has map[string]bool) ai.Msg
	pace time.Duration
}

type spoken struct {
	Role    string          `json:"role"`
	Raw     json.RawMessage `json:"content"`
	Calls   []spokenCall    `json:"tool_calls"`
	Content string          `json:"-"`
}

type spokenCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (s *scripted) RoundTrip(r *http.Request) (*http.Response, error) {
	var in struct {
		Messages []spoken `json:"messages"`
		Tools    []struct {
			Function struct {
				Name       string `json:"name"`
				Parameters struct {
					Properties map[string]any `json:"properties"`
				} `json:"parameters"`
			} `json:"function"`
		} `json:"tools"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return nil, err
	}
	var system, last string
	for i := range in.Messages {
		m := &in.Messages[i]
		if json.Unmarshal(m.Raw, &m.Content) != nil {
			var parts []struct {
				Text string `json:"text"`
			}
			_ = json.Unmarshal(m.Raw, &parts)
			for _, p := range parts {
				m.Content += p.Text + "\n"
			}
		}
		if m.Role == "system" {
			system = m.Content
		}
		last = m.Content
	}
	has := map[string]bool{}
	var out ai.Msg
	if len(in.Tools) == 1 && in.Tools[0].Function.Name == ai.Answer {
		for k := range in.Tools[0].Function.Parameters.Properties {
			has[k] = true
		}
		out = call(in.Tools[0].Function.Name, s.form(has, system, last))
	} else {
		for _, t := range in.Tools {
			has[t.Function.Name] = true
		}
		out = s.talk(in.Messages, has)
	}
	body, w := io.Pipe()
	go func() {
		send := func(delta any) bool {
			b, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": delta}}})
			_, err := w.Write([]byte("data: " + string(b) + "\n\n"))
			return err == nil
		}
		for _, word := range strings.SplitAfter(out.Text, " ") {
			if word != "" && !send(map[string]any{"content": word}) {
				return
			}
			time.Sleep(s.pace)
		}
		for i, c := range out.Calls {
			send(map[string]any{"tool_calls": []any{map[string]any{"index": i, "id": "call_" + strconv.FormatInt(time.Now().UnixNano(), 36), "type": "function", "function": map[string]any{"name": c.Name, "arguments": string(c.Args)}}}})
		}
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
		_ = w.Close()
	}()
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: body, Request: r}, nil
}

func call(name string, args any) ai.Msg {
	b, _ := json.Marshal(args)
	return ai.Msg{Role: "assistant", Calls: []ai.Call{{Name: name, Args: b}}}
}

func say(s string) ai.Msg { return ai.Msg{Role: "assistant", Text: s} }

var (
	sections = regexp.MustCompile(`(?m)^--- (\d+)\. (.*)$`)
	kilos    = regexp.MustCompile(`(?i)[^.!?\n]*?(\d+)\s*(?:kg|kilo)\b[^.!?\n]*[.!?]?`)
	pledge   = regexp.MustCompile(`(?i)(?:^|[.!?\n]\s*)((?:ich|wir|i|we)\s+(?:schicke|schicken|sende|senden|bringe|bringen|rufe|rufen|melde|melden|will (?:send|bring|call))\b[^.!?\n]*[.!?]?)`)
	theirs   = regexp.MustCompile(`(?i)(?:^|[.!?\n]\s*)((?:er|sie|jan|herr \S+|frau \S+)\s+(?:meldet|schickt|ruft|gibt|sagt)\b[^.!?\n]*[.!?]?)`)
	noAds    = regexp.MustCompile(`(?i)[^.!?\n]*(?:keine werbung|aus dem verteiler|keine angebote mehr|no more advertising)[^.!?\n]*[.!?]?`)
	days     = map[string]time.Weekday{"montag": 1, "dienstag": 2, "mittwoch": 3, "donnerstag": 4, "freitag": 5, "samstag": 6, "sonntag": 0}
	machines = []string{"Dalla Corte", "La Marzocco", "Jura", "WMF", "Franke", "Schaerer", "Eversys", "Rancilio", "Siebträger"}
)

// dueIn finds the day a sentence speaks of.
func dueIn(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.Contains(s, "übermorgen"):
		return demoDay(2)
	case strings.Contains(s, "morgen"), strings.Contains(s, "tomorrow"):
		return demoDay(1)
	case strings.Contains(s, "heute"):
		return demoDay(0)
	case strings.Contains(s, "nächste woche"), strings.Contains(s, "nächster woche"):
		return demoDay(7)
	}
	for name, d := range days {
		if strings.Contains(s, name) {
			n := (int(d) - int(demoNow().Weekday()) + 7) % 7
			if n == 0 {
				n = 7
			}
			return demoDay(n)
		}
	}
	return ""
}

func after(s, mark string) string {
	_, rest, _ := strings.Cut(s, mark)
	line, _, _ := strings.Cut(rest, "\n")
	return strings.TrimSpace(line)
}

func demoForm(f map[string]bool, system, text string) any {
	if v := demoList(f, text); v != nil {
		return v
	}
	switch {
	case f["fields"]:
		return demoFields(system, text)
	case f["aboutQuote"]:
		return demoSeen(strings.TrimSuffix(after(text, "The pages of "), ":"), text)
	case f["number"] && len(f) == 1:
		return demoPick(text)
	case f["sie"]:
		return demoWording(text)
	case f["sentence"]:
		return demoOnly(text)
	case f["noneSince"]:
		return demoWish(system, text)
	case f["topic"]:
		return demoAsked(text)
	case f["keptIds"]:
		return demoRead(text)
	case f["occasion"]:
		return demoQuiet(text)
	case f["without"]:
		return demoAlong(text, demoStep(text))
	case f["called"]:
		return demoPaper(text)
	case f["points"]:
		return map[string]any{"points": []string{"Bring die Sorte mit, die beim letzten Mal am besten ankam.", "Frag, wer am Ende entscheidet und bis wann."}, "aim": "Mit einem festen Termin für die erste Lieferung nach Hause gehen."}
	case f["queries"]:
		wish := after(text, "Whom to look for, in their words: ")
		return map[string]any{"title": cut(wish, 40), "queries": []string{wish, wish + " Über uns", wish + " Team", wish + " Büro", wish + " Impressum"}}
	case f["numbers"]:
		return map[string]any{"numbers": []int{1, 2, 3, 4, 5, 6}}
	case f["fit"]:
		for _, s := range demoSites {
			if strings.Contains(text, s.domain) {
				return s.weighed
			}
		}
		return weighed{}
	case f["short"]:
		words := strings.Fields(strings.Trim(after(text, "A question asked of every customer: "), "?"))
		best := "Antwort"
		for _, w := range words[min(1, len(words)):] {
			if r := []rune(w); r[0] >= 'A' && r[0] <= 'Z' && len(r) > 3 {
				best = w
			}
		}
		return map[string]any{"short": best}
	case f["value"]:
		return demoAnswer(text)
	case f["about"]:
		return map[string]any{"company": "Morgenrot", "about": demoAbout}
	case f["all"]:
		return map[string]any{"all": []verdict{}}
	}
	return map[string]any{}
}

// demoFinds is what the example's model finds in a sentence for a form, beyond what the rules read.
var demoFinds = map[string]*regexp.Regexp{
	"about":    regexp.MustCompile(`(?i)(?:machen|mag|mögen|bitte|likes?|makes?)\s[^,;.]+`),
	"industry": regexp.MustCompile(`(?i)(?:hotellerie|gastronomie|architektur|agentur|kanzlei|handwerk)`),
	"size":     regexp.MustCompile(`(?i)\d+ (?:leute|mitarbeiter\p{L}*|people)`),
	"came":     regexp.MustCompile(`(?i)(?:empfehlung|messe|webseite|recommended|fair|website)`),
	"why":      regexp.MustCompile(`(?i)(?:weil|wegen|because)\s[^,;.]+`),
}

func demoFields(system, text string) any {
	out := []map[string]string{}
	for name, re := range demoFinds {
		if q := re.FindString(text); q != "" && strings.Contains(system, "\n- "+name+": ") {
			out = append(out, map[string]string{"field": name, "value": capital(q), "quote": q})
		}
	}
	return map[string]any{"fields": out}
}

func demoAnswer(text string) any {
	type answer struct {
		Value string `json:"value"`
		N     int    `json:"n"`
		Quote string `json:"quote"`
	}
	q := strings.ToLower(after(text, "The question: "))
	at := sections.FindAllStringSubmatchIndex(text, -1)
	for i, s := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		body := text[s[1]:end]
		if strings.Contains(q, "maschine") {
			for _, m := range machines {
				if j := strings.Index(body, m); j >= 0 {
					return answer{m, i + 1, sentence(body, j)}
				}
			}
		} else if strings.Contains(q, "wie viel") {
			if k := kilos.FindStringSubmatch(body); k != nil {
				return answer{k[1] + " kg im Monat", i + 1, strings.TrimSpace(k[0])}
			}
		}
	}
	return answer{}
}

// sentence is the one around a place in a text.
func sentence(s string, at int) string {
	from := strings.LastIndexAny(s[:at], ".!?\n") + 1
	to := strings.IndexAny(s[at:], ".!?\n")
	if to < 0 {
		to = len(s) - at
	}
	return strings.TrimSpace(s[from : at+to])
}

func demoRead(text string) learned {
	var l learned
	l.Standing = after(text, "\nStanding: ")
	at := sections.FindAllStringSubmatchIndex(text, -1)
	for i, s := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		body, n := strings.TrimSpace(text[s[1]:end]), i+1
		first := ""
		for _, line := range strings.FieldsFunc(body, func(r rune) bool { return r == '\n' || r == '.' || r == '?' }) {
			if line = strings.TrimSpace(line); len(line) > 24 {
				first = line
				break
			}
		}
		words := strings.Fields(or(first, body))
		l.Gists = append(l.Gists, struct {
			N    int    `json:"n" jsonschema:"the text's number"`
			Gist string `json:"gist" jsonschema:"what it comes down to, in one line of at most 14 words, starting with what they or we want or say, not with who writes"`
		}{n, strings.TrimRight(strings.Join(words[:min(14, len(words))], " "), ",;:")})
		if low := strings.ToLower(body); strings.Contains(low, "befund") || strings.Contains(low, "bewerbe ich mich") {
			l.Aside = append(l.Aside, n)
			continue
		}
		if q := noAds.FindString(body); q != "" {
			l.Objections = append(l.Objections, struct {
				N     int    `json:"n" jsonschema:"the text it stands in"`
				Quote string `json:"quote"`
			}{n, q})
		}
		if k := kilos.FindStringSubmatch(body); k != nil {
			f := l.fact("Bedarf", k[1]+" kg im Monat", n, strings.TrimSpace(k[0]))
			kg, _ := strconv.ParseFloat(k[1], 64)
			price := 24.0
			if kg >= 50 {
				price = 19.8
			} else if kg >= 20 {
				price = 21.5
			}
			l.Deal.Title, l.Deal.Stage, l.Deal.Amount, l.Deal.Per, l.Deal.Why = f+" Kaffee", "talking", kg*price, "month", "Sie haben einen Bedarf genannt."
			l.Standing = strings.TrimSpace(l.Standing + " Zuletzt ging es um " + f + ".")
		}
		for _, m := range machines {
			if j := strings.Index(body, m); j >= 0 {
				l.fact("Maschine", m, n, sentence(body, j))
			}
		}
		for ours, re := range map[bool]*regexp.Regexp{true: pledge, false: theirs} {
			for _, p := range re.FindAllStringSubmatch(body, 3) {
				if setFor.MatchString(p[1]) {
					continue // that is a meeting
				}
				l.Promises = append(l.Promises, pledged{Ours: ours, Text: strings.Trim(p[1], ".! "), Due: dueIn(p[1]), N: n, Quote: p[1]})
			}
		}
		demoMeets(&l, text[s[4]:s[5]], body, n)
		demoLost(&l, body, n)
		demoOld(&l, text[s[0]:s[1]], body, n)
		demoTerms(&l, body, n)
		if l.Standing == "" {
			l.Standing = or(first, body)
		}
	}
	return l
}

func (l *learned) fact(k, v string, n int, quote string) string {
	l.Facts = append(l.Facts, struct {
		Key    string `json:"key"`
		Value  string `json:"value"`
		Person string `json:"person" jsonschema:"the name, when it is about one person"`
		N      int    `json:"n" jsonschema:"the text it stands in"`
		Quote  string `json:"quote"`
		Asked  int64  `json:"asked" jsonschema:"the number of the standing question it answers, 0: none"`
	}{Key: k, Value: v, N: n, Quote: quote})
	return v
}

func demoStep(text string) step {
	if s, ok := demoEnquiry(text); ok {
		return s
	}
	person, role, _ := strings.Cut(after(text, "\nPerson: "), ",")
	to := ""
	for _, w := range strings.Fields(role) {
		if strings.Contains(w, "@") {
			to = strings.Trim(w, ",")
		}
	}
	name := strings.Fields(person)
	hello := "Guten Tag,"
	if len(name) > 0 {
		hello = "Guten Tag " + person + ","
	}
	if s, ok := demoSteps(text, person, to, hello); ok {
		return s
	}
	if s, ok := demoOffer(text, person); ok {
		return s
	}
	if s, ok := demoStill(text, person); ok {
		return s
	}
	if no, _, ok := strings.Cut(after(text, "said no to it, because: „"), "“. Is that another way"); ok {
		if low := strings.ToLower(no); strings.Contains(low, "anruf") || strings.Contains(low, "telefon") {
			return step{Do: "call", Title: person + " anrufen", Why: "Du wolltest lieber anrufen als schreiben.", Without: "Das Gespräch schläft ein.", Rank: 4, To: []string{person}, Points: []string{"Frag, wie es bei ihnen steht.", "Frag, was ihnen für eine Entscheidung noch fehlt."}}
		}
		return step{Do: "nothing", Why: "Das wolltet ihr nicht: „" + no + "“."}
	}
	want := after(text, "What they want: ")
	need := after(text, "\nFact: Bedarf: ")
	switch {
	case strings.Contains(text, "never heard from us") && strings.Contains(text, "\n- call: no"):
		return step{Do: "letter", Title: "Brief an " + person, Why: "Hier dürft ihr nicht einfach anrufen oder mailen. Ein Brief geht.", Without: "Sie erfahren nicht, dass es euch gibt.", Rank: 2, To: []string{person},
			Text: hello + "\n\nwir rösten in Ottensen und beliefern Büros und Häuser in Ihrer Nähe, jede Woche und frei Haus. Ich lade Sie herzlich ein, unsere drei Röstungen kostenlos zu probieren.\n\nEin Anruf oder eine kurze Mail genügt, dann bringe ich ein Probepaket vorbei."}
	case strings.Contains(text, "never heard from us"):
		return step{Do: "call", Title: person + " anrufen", Why: "Ihr habt sie gerade ausgewählt. " + after(text, "\nAbout: ") + " Ein Anruf ist hier der richtige erste Schritt.", Without: "Sie erfahren nicht, dass es euch gibt.", Rank: 3, To: []string{person},
			Points: []string{"Sag gleich, warum du gerade dort anrufst.", "Frag, wer sich um den Kaffee kümmert und was heute daran stört.", "Biete ein kostenloses Probepaket mit drei Sorten an.", "Frag, ob du danach eine Mail schicken darfst."}}
	case strings.Contains(text, " did not reach "):
		return step{Do: "call", Title: person + " anrufen und nach der Adresse fragen", Why: "Deine letzte Mail kam nicht an, dort weiß also niemand davon.", Without: "Sie denken, du meldest dich nicht.", Rank: 5, To: []string{person},
			Points: []string{"Sag, dass deine Mail zurückkam.", "Erzähl kurz, was darin stand.", "Frag nach der richtigen Adresse."}}
	case strings.Contains(text, "We promised: "):
		p, rest, _ := strings.Cut(after(text, "We promised: "), ", due ")
		_, n, _ := strings.Cut(rest, "(Open promise ")
		n, _, _ = strings.Cut(n, ")")
		id, _ := strconv.ParseInt(n, 10, 64)
		return step{Do: "task", Promise: id, Title: p, Why: "Ihr habt es zugesagt.", Without: "Sie warten auf etwas, das ihr versprochen habt.", Rank: 5, To: []string{person}, Points: []string{p}}
	case to == "":
		return step{Do: "nothing"}
	}
	out := step{Do: "mail", To: []string{to}, Rank: 4, Without: "Das Gespräch schläft ein."}
	body := "ich wollte kurz nachhören, wie es bei Ihnen steht. Fehlt Ihnen noch etwas von uns, um zu entscheiden?"
	out.Title, out.Why = "Nachfragen bei "+person, "Von dort kam seit einer Weile nichts mehr."
	switch {
	case want != "":
		body, out.Title, out.Why = want, "Mail an "+person, "Du hast darum gebeten."
	case strings.Contains(text, "They wrote last"):
		body = "danke für Ihre Nachricht. Ich kümmere mich darum und melde mich in Kürze mit den Einzelheiten."
		out.Title, out.Why, out.ReplyTo = "Antwort an "+person, "Sie haben zuletzt geschrieben und warten.", 1
	case strings.Contains(text, "There was a "):
		body = "danke für das gute Gespräch."
		if need != "" {
			body += " Ich habe mir notiert: " + need + "."
		}
		body += "\n\nSoll ich Ihnen dazu ein Angebot schicken?"
		out.Title, out.Why = "Danke und nächster Schritt für "+person, "Ihr habt gerade gesprochen. Jetzt ist es noch frisch."
	}
	out.Text, out.Subject = hello+"\n\n"+body, or(need, "Unser Gespräch")
	return out
}

var (
	lookingAt = regexp.MustCompile(`\[They are looking at (company/(\d+))`)
	aboutCard = regexp.MustCompile(`\[They are looking at proposal/(\d+)`)
	orders    = regexp.MustCompile(`(?i)^\s*(?:bitte\s+)?(?:schreib|schick|send|mach|zeig|such|finde?|sag|frag|bereite|erinner|änder|lös|leg|gib|fass|ruf|wer|was|wie|wo|wann|welche|warum|hat|haben|ist|sind|kann|kannst|soll|write|send|show|find|tell|make|who|what|when|where|how|is|are|can|did|has)\w*\b`)
	names     = regexp.MustCompile(`\p{Lu}[\p{L}\d&-]{2,}`)
	common    = map[string]bool{"Ich": true, "Wer": true, "Was": true, "Wie": true, "Hab": true, "Habe": true, "Schreib": true, "Frau": true, "Herr": true, "Herrn": true, "Mail": true, "Kaffee": true, "Such": true, "Suche": true, "Erinnere": true, "Heute": true, "Morgen": true, "Montag": true, "Dienstag": true, "Mittwoch": true, "Donnerstag": true, "Freitag": true, "Kilo": true, "Monat": true, "Bitte": true, "Danke": true, "Hotel": true, "Der": true, "Die": true, "Das": true, "Wann": true, "Angebot": true, "Sie": true, "Mit": true, "Gerade": true, "Woche": true, "Probepaket": true, "Just": true}
)

var yes = regexp.MustCompile(`(?i)^(?:ja|yes)\b[^?]{0,30}$`)

// demoYes carries out the card they had before them.
func demoYes(ask string, before []spoken, result func(string) (string, bool)) (ai.Msg, bool) {
	if !yes.MatchString(ask) {
		return ai.Msg{}, false
	}
	if _, ok := result("acceptProposal"); ok {
		return say("Ist erledigt."), true
	}
	for _, m := range slices.Backward(before) {
		var w struct {
			Waits    bool   `json:"waits"`
			Proposal int64  `json:"proposal"`
			Title    string `json:"title"`
		}
		if m.Role == "tool" && json.Unmarshal([]byte(m.Content), &w) == nil && w.Waits {
			return call("acceptProposal", map[string]any{"id": w.Proposal, "title": w.Title}), true
		}
		if m.Role == "user" {
			break
		}
	}
	return ai.Msg{}, false
}

// demoTalk holds a talk: it finds the company meant and does one thing.
func demoTalk(msgs []spoken, has map[string]bool) ai.Msg {
	i := len(msgs) - 1
	for i > 0 && msgs[i].Role != "user" {
		i--
	}
	ask, ran := msgs[i].Content, msgs[i+1:]
	card, page := aboutCard.FindStringSubmatch(ask), lookingAt.FindStringSubmatch(ask)
	ask, _, _ = strings.Cut(ask, "\n\n[") // what the program says beside their words
	low := strings.ToLower(ask)
	says := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(low, w) {
				return true
			}
		}
		return false
	}
	result := func(tool string) (string, bool) {
		for k, m := range ran {
			for _, c := range m.Calls {
				if c.Function.Name == tool && k+1 < len(ran) {
					return ran[k+1].Content, true
				}
			}
		}
		return "", false
	}
	if len(ran) > 0 && strings.Contains(ran[len(ran)-1].Content, `"error"`) {
		var f struct {
			Error string `json:"error"`
			Next  string `json:"next"`
		}
		_ = json.Unmarshal([]byte(ran[len(ran)-1].Content), &f)
		return say("Das ging nicht: " + f.Error + " " + f.Next)
	}
	if m, ok := demoYes(ask, msgs[:i], result); ok {
		return m
	}
	if m, ok := demoToMany(ask, result); ok {
		return m
	}
	if m, ok := demoRoutine(ask, has, result); ok {
		return m
	}
	if m, ok := demoHours(ask, has, result); ok {
		return m
	}
	if m, ok := demoGoal(ask, result); ok {
		return m
	}
	if m, ok := demoDays(ask, result); ok {
		return m
	}
	if m, ok := demoShelf(ask, msgs[i].Content, result); ok {
		return m
	}
	if m, ok := demoLists(ask, msgs[i].Content, result); ok {
		return m
	}
	if m, ok := demoWon(ask, result); ok {
		return m
	}
	switch {
	case says("wer schaut", "wer liest", "wer sieht", "who looks", "who reads"):
		r, ok := result("getReaders")
		if !ok {
			return call("getReaders", struct{}{})
		}
		var w Readers
		_ = json.Unmarshal([]byte(r), &w)
		return say(w.AI + "\n\n" + w.Kept + "\n\n" + w.Seen)
	case says("wer wartet", "wartet auf", "was steht an", "was ist heute", "was gibt es"):
		r, ok := result("getToday")
		if !ok {
			return call("getToday", struct{}{})
		}
		var t struct {
			Cards []Card `json:"cards"`
		}
		_ = json.Unmarshal([]byte(r), &t)
		var b strings.Builder
		b.WriteString("Das Wichtigste zuerst, alles liegt vorbereitet auf Heute:\n")
		for n, x := range t.Cards {
			if n == 4 {
				break
			}
			if x.Company != nil {
				b.WriteString("\n- [" + x.Company.Name + "](#" + ref("company", x.Company.ID) + "): " + x.Proposal.Title)
			}
		}
		return say(b.String())
	case says("such", "finde") && says("kunden", "büros", "firmen", "hotels", "praxen", "cafés", "kanzleien"):
		if _, ok := result("startSearch"); !ok {
			return call("startSearch", map[string]any{"text": ask})
		}
		return say("Ich suche. Das dauert ein paar Minuten, sie erscheinen nach und nach unter [Neue Kunden](#find). Sag zu jeder Ja oder Nein, daraus lerne ich.")
	}
	if page != nil {
		if m, ok := demoInvites(ask, page[2], result); ok {
			return m
		}
	}
	// On a company's page a sentence that neither asks nor orders is news about them.
	tells := says("telefoniert", "just called", "gesprochen", "angerufen", "getroffen", "notier", "erzählt") ||
		page != nil && len(strings.Fields(ask)) > 5 && !strings.Contains(ask, "?") && !orders.MatchString(ask)
	if card != nil && !tells {
		n, _ := strconv.ParseInt(card[1], 10, 64)
		r, ok := result("getProposal")
		if !ok {
			return call("getProposal", map[string]any{"id": n})
		}
		var p struct {
			Op    string         `json:"op"`
			Input map[string]any `json:"input"`
		}
		_ = json.Unmarshal([]byte(r), &p)
		if p.Op == "sendToMany" {
			return demoOther(p.Input, ask, result)
		}
		if p.Op != "sendMail" {
			if _, ok := result("prepareNext"); !ok {
				return call("prepareNext", map[string]any{"companyId": p.Input["companyId"], "what": ask})
			}
			return say("Ich arbeite es neu aus, es liegt gleich wieder auf Heute.")
		}
		if _, ok := result("sendMail"); !ok {
			text, _ := p.Input["text"].(string)
			p.Input["text"], p.Input["why"] = text+"\n\n"+ask, "Du wolltest es anders."
			return call("sendMail", p.Input)
		}
		return say("Ich habe es eingebaut, die neue Fassung liegt hier.")
	}
	var id int64
	name := ""
	if page != nil {
		id, _ = strconv.ParseInt(page[2], 10, 64)
	}
	if r, ok := result("findCompanies"); ok {
		var l struct {
			Companies []struct {
				ID   int64  `json:"id"`
				Name string `json:"name"`
			} `json:"companies"`
		}
		_ = json.Unmarshal([]byte(r), &l)
		if len(l.Companies) == 0 && id == 0 {
			return say("Dazu finde ich hier niemanden. Wie heißt die Firma genau, oder soll ich sie neu anlegen?")
		}
		if len(l.Companies) > 0 {
			id, name = l.Companies[0].ID, l.Companies[0].Name
		}
	} else {
		for _, w := range names.FindAllString(ask, -1) {
			if !common[w] {
				return call("findCompanies", map[string]any{"text": w})
			}
		}
	}
	if id == 0 {
		return say("In dieser Beispielfirma antworte ich nach einfachen Regeln, ein echtes Modell ist nicht verbunden. Probier zum Beispiel:\n\n- Wer wartet auf mich?\n- Gerade mit Jan von Werft 9 telefoniert, sie nehmen 40 Kilo im Monat\n- Schreib Frau Sommer vom Hotel Astra, dass die Schulung klappt")
	}
	if tells {
		if _, ok := result("addMoment"); !ok {
			kind := "call"
			if says("getroffen") {
				kind = "meeting"
			} else if says("notier") {
				kind = "note"
			}
			return call("addMoment", map[string]any{"companyId": id, "kind": kind, "text": ask})
		}
		return say("Ist festgehalten bei [" + or(name, "der Firma") + "](#company/" + strconv.FormatInt(id, 10) + "). Ich lese gleich heraus, was zugesagt wurde, und bereite den nächsten Schritt vor.")
	}
	r, ok := result("getCompany")
	if !ok {
		return call("getCompany", map[string]any{"id": id})
	}
	var w Whole
	_ = json.Unmarshal([]byte(strings.TrimSuffix(r, "… [cut here: ask for less or for the next part]")), &w)
	name = or(w.Company.Name, name)
	if says("schreib", "mail", "antwort") {
		if _, ok := result("sendMail"); !ok {
			var to Person
			for _, p := range w.People {
				last := p.Name[strings.LastIndexByte(p.Name, ' ')+1:]
				if len(p.Mails) > 0 && (to.ID == 0 || strings.Contains(ask, last)) {
					to = p
				}
			}
			if to.ID == 0 {
				return say("Von [" + name + "](#company/" + strconv.FormatInt(id, 10) + ") habe ich noch keine Mailadresse.")
			}
			what := ask
			if _, x, ok := strings.Cut(ask, "dass "); ok {
				what = "kurz vorab: " + strings.TrimRight(x, ". ") + "."
			}
			m := map[string]any{"companyId": id, "to": to.Mails[:1], "subject": "Kurze Nachricht", "text": "Guten Tag " + to.Name + ",\n\n" + what + "\n\nMelden Sie sich gern, wenn noch etwas offen ist.", "why": "Du hast darum gebeten."}
			for _, x := range w.Moments {
				if x.Kind == Mail && x.Dir == "them" {
					m["replyTo"], m["subject"] = x.ID, reply(x.Title)
					break
				}
			}
			return call("sendMail", m)
		}
		return say("Die Mail liegt bereit. Lies sie kurz, dann geht sie mit deinem Ja raus.")
	}
	return say(or(w.Company.Standing, "Dazu weiß ich noch nichts.") + "\n\nMehr steht bei [" + name + "](#company/" + strconv.FormatInt(id, 10) + ").")
}

// demoSites is the example's web: whom a search can find.
var demoSites = []struct {
	domain, title string
	weighed       weighed
}{
	{"spantwerk.example", "Spantwerk Architekten, Büro für Holzbau", weighed{Fit: 3, Name: "Spantwerk Architekten PartGmbB", About: "Architekturbüro für Holzbau mit 42 Leuten.", Why: "Sie ziehen im Frühjahr in ein größeres Haus und richten die Küche neu ein.", Quote: "Im März ziehen wir um, mit Platz für 60 Leute und einer großen Küche.", Person: "Marit Clausen", Street: "Bernstorffstraße 71", Zip: "22767", City: "Hamburg", Country: "DE", Phone: "+49 40 5550 6120"}},
	{"tidenblick.example", "Tidenblick, Praxis für Physiotherapie", weighed{Fit: 2, Name: "Praxis Tidenblick", About: "Physiotherapie an drei Standorten.", Why: "Drei Wartezimmer im Stadtgebiet, und sie bieten dort Getränke an.", Quote: "Bei uns wartet niemand ohne einen guten Kaffee.", Person: "Arne Wulf", Street: "Osterstraße 120", Zip: "20255", City: "Hamburg", Country: "DE", Phone: "+49 40 5550 7718", Sole: true}},
	{"kranich-games.example", "Kranich Games, Spiele aus Hamburg", weighed{Fit: 3, Name: "Kranich Games GmbH", About: "Spielestudio mit 55 Leuten in Hammerbrook.", Why: "Sie werben mit freiem Kaffee um neue Leute und nennen keinen Röster.", Quote: "Obst, Tee und so viel Kaffee, wie du brauchst.", Person: "Linh Tran", Street: "Spaldingstraße 64", Zip: "20097", City: "Hamburg", Country: "DE", Phone: "+49 40 5550 9034"}},
	{"radhaus-nord.example", "Radhaus Nord, Fahrräder und Werkstatt", weighed{}},
}

func demoWeb(_ context.Context, _ string, _ int) ([]cell.Hit, error) {
	var out []cell.Hit
	for _, s := range demoSites {
		out = append(out, cell.Hit{Title: s.title, URL: "https://" + s.domain + "/", Text: s.weighed.About})
	}
	return out, nil
}

func demoFetch(ctx context.Context, address string) (page, error) {
	d := host(address)
	if d == demoFerry {
		return demoHome[num(address == demoHome[1].URL)], nil
	}
	if d == "morgenrot.example" {
		return page{URL: "https://" + d + "/", Title: "Morgenrot", Text: demoAbout}, nil
	}
	if p, ok := demoPages[d]; ok {
		return p, nil
	}
	for _, s := range demoSites {
		if s.domain == d {
			w := s.weighed
			return page{URL: "https://" + d + "/", Title: s.title, Text: w.About + "\n" + w.Quote + "\nImpressum: " + w.Name + ", " + w.Person + ", " + w.Street + ", " + w.Zip + " " + w.City + ", " + w.Phone + ", " + w.Mail}, nil
		}
	}
	if strings.HasSuffix(d, ".example") {
		return page{}, errors.New("no such site in the example")
	}
	return site.Read(ctx, address)
}
