package crm

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/form"
	"github.com/eigen-hq/eigen-kit/op"
)

// What the example's model of rules says to the days of the people who talk to customers.

// demoSteps answers next.md where a call, a letter or a meeting led nowhere.
func demoSteps(text, person, to, hello string) (step, bool) {
	switch {
	case strings.Contains(text, "A complaint of theirs is open"):
		do, points := "call", []string{"Frag, wie es damit steht, und hör erst zu.", "Sag, wer sich darum kümmert und bis wann.", "Verkauf heute nichts."}
		if !strings.Contains(text, "+49") {
			do = "task"
			points = append(points[:0], "Die Telefonnummer von "+person+" besorgen", "Anrufen und fragen, wie es damit steht")
		}
		return step{Do: do, Title: person + " wegen der Beschwerde anrufen", Why: "Dort ist etwas schiefgegangen, und seitdem hat niemand mit " + person + " gesprochen. Alles andere wartet so lange.", Without: "Aus einem Fehler wird ein verlorener Kunde.", Rank: 5, To: []string{person}, Points: points}, true
	case strings.Contains(text, "The deal stands at this stage for "):
		if to == "" {
			return step{Do: "call", Title: person + " anrufen", Why: "Hier geht es länger nicht weiter als sonst.", Without: "Das Geschäft schläft ein.", Rank: 2, To: []string{person}, Points: []string{"Knüpf an das letzte Gespräch an.", "Frag, was für die Entscheidung noch fehlt."}}, true
		}
		last := after(text, "\nEarlier, ")
		if _, gist, ok := strings.Cut(last, "): "); ok { // the day, what it was and who spoke stand before it
			last = gist
		}
		return step{Do: "mail", Title: "Bei " + person + " anknüpfen", Why: "Hier geht es länger nicht weiter als sonst. Zuletzt: " + strings.TrimSuffix(last, ".") + ".", Without: "Das Geschäft schläft ein, ohne dass jemand Nein gesagt hat.", Rank: 2, To: []string{to}, Subject: "Der Kaffee für euch",
			Text: hello + "\n\nwir hatten verabredet, dass ich mich noch einmal melde. Passt es jetzt besser?\n\nWenn ja, bringe ich diese oder nächste Woche ein Probepaket vorbei. Welcher Tag wäre gut?"}, true
	case strings.Contains(text, "times and nobody picked up"):
		if to == "" {
			return step{Do: "letter", Title: "Brief an " + person, Why: "Dreimal ging niemand ans Telefon. Ein paar Zeilen liest man, wann es passt.", Without: "Ihr verliert euch aus den Augen.", Rank: 3, To: []string{person},
				Text: hello + "\n\nich habe Sie ein paar Mal am Telefon verpasst, deshalb schreibe ich.\n\nWann erreiche ich Sie am besten? Ein kurzer Anruf bei uns genügt."}, true
		}
		return step{Do: "mail", Title: "Kurze Mail an " + person, Why: "Dreimal ging niemand ans Telefon. Eine kurze Mail lässt sich lesen, wann es passt.", Without: "Ihr verliert euch aus den Augen.", Rank: 4, To: []string{to}, Subject: "Kurz telefonieren?",
			Text: hello + "\n\nich habe Sie ein paar Mal am Telefon verpasst. Wann passt es Ihnen in dieser Woche für zehn Minuten?\n\nWenn Ihnen Schreiben lieber ist, antworten Sie einfach hier."}, true
	case strings.Contains(text, "did not take place"):
		if to == "" {
			return step{}, false
		}
		return step{Do: "mail", Title: "Neuer Termin mit " + person, Why: "Euer Termin fand nicht statt.", Without: "Das Treffen verläuft im Sande.", Rank: 4, To: []string{to}, Subject: "Neuer Termin",
			Text: hello + "\n\nschade, dass es heute nicht geklappt hat. Passt Ihnen nächste Woche Dienstag oder Mittwoch am Vormittag?"}, true
	case strings.Contains(text, "Our letter of "):
		return step{Do: "call", Title: person + " nach dem Brief anrufen", Why: "Euer Brief ist noch ohne Antwort. Einmal nachfragen ist in Ordnung, danach lassen wir es gut sein.", Without: "Der Brief bleibt liegen.", Rank: 2, To: []string{person},
			Points: []string{"Sag zuerst, dass du wegen des Briefs anrufst.", "Frag, ob er ankam und wer sich um den Kaffee kümmert.", "Wenn sie nicht möchten, bedank dich und frag nicht weiter."}}, true
	}
	return step{}, false
}

// demoQuiet answers rhythm.md: it takes the first reason a rule found.
func demoQuiet(text string) quietStep {
	person, role, _ := strings.Cut(after(text, "\nPerson: "), ",")
	to := ""
	for _, w := range strings.Fields(role) {
		if strings.Contains(w, "@") {
			to = strings.Trim(w, ",")
		}
	}
	if to == "" || !strings.Contains(text, "Reasons that are true:\n1. ") {
		return quietStep{Do: "nothing"}
	}
	s := quietStep{Do: "mail", Reason: 1, To: []string{to}, Title: "Bei " + person + " melden", Without: "Es bleibt still, und irgendwann liefert jemand anderes.", Subject: "Kurz gefragt"}
	open := "es gibt noch etwas zwischen uns, das offen ist. Ich kümmere mich gern darum: Passt Ihnen ein kurzes Telefonat diese Woche?"
	s.Why = "Zwischen euch ist noch etwas offen."
	if strings.Contains(text, "years that they buy from us") {
		s.Why, s.Subject = "Bald jährt sich der Tag, seit dem sie bei euch kaufen.", "Ein Jahr zusammen"
		open = "bald jährt sich der Tag, an dem Sie zum ersten Mal bei uns bestellt haben. Dafür vielen Dank.\n\nPasst die Menge noch, oder sollen wir etwas ändern?"
	}
	s.Text = "Guten Tag " + person + ",\n\n" + open
	return s
}

var (
	setFor   = regexp.MustCompile(`(?i)(?:termin|treffen|besuch|sehen uns|komme wieder|wieder da|verkostung)[^.!?\n]*?\b(?:am|nächsten|kommenden)?\s*(?:(\d{1,2})\.\s*(januar|februar|märz|april|mai|juni|juli|august|september|oktober|november|dezember)|(morgen|übermorgen|montag|dienstag|mittwoch|donnerstag|freitag))[^.!?\n]*?(?:um\s+(\d{1,2})(?::(\d{2}))?(?:\s*uhr)?)?(?:[.!?\n]|$)`)
	newFace  = regexp.MustCompile(`(?:[Nn]eu(?:er)?(?: (?:dabei|zuständig|im Einkauf|in der Küche)[^.!?\n]*?)?(?: ist|:) |[Ee]ntscheiden (?:wird|soll|tut) )(?:jetzt )?(?:Herr |Frau )?(\p{Lu}\p{Ll}+ \p{Lu}\p{Ll}+)[^.!?\n]*[.!?]?`)
	goneFrom = regexp.MustCompile(`(?:Herr |Frau )?(\p{Lu}[\p{L}-]+(?: \p{Lu}[\p{L}-]+)?) (?:arbeitet nicht mehr|ist nicht mehr) (?:dort|da|bei ihnen|im Haus)[^.!?\n]*[.!?]?`)
	demoOurs = regexp.MustCompile(`(?:^|[.!?\n]\s*)((Ida|Jonas|Mara|Ben)\s+(?:schickt|sendet|bringt|ruft|macht|meldet)\b[^.!?\n]*[.!?]?)`)
	toldBy   = regexp.MustCompile(`told by (\S+)`)
)

// demoMeets hears what one tells after a visit beside kilos and promises: the next meeting, who is new, who
// left, and what a colleague will do.
func demoMeets(l *learned, head, body string, n int) {
	ours := strings.HasPrefix(head, "Our own note") || strings.HasPrefix(head, "Our notes")
	if m := setFor.FindStringSubmatch(body); m != nil && ours {
		day := ""
		if m[1] != "" {
			for i, w := range germanMonths {
				if strings.EqualFold(w, m[2]) {
					d, _ := strconv.Atoi(m[1])
					at := time.Date(demoNow().Year(), time.Month(i+1), d, 0, 0, 0, 0, time.UTC)
					if at.Before(demoNow().AddDate(0, 0, -1)) {
						at = at.AddDate(1, 0, 0)
					}
					day = at.Format(time.DateOnly)
				}
			}
		} else {
			day = dueIn(m[3])
		}
		if len(m[4]) == 1 {
			m[4] = "0" + m[4]
		}
		if m[4] != "" {
			day += "T" + m[4] + ":" + or(m[5], "00")
		}
		title := "Nächster Termin"
		if strings.Contains(strings.ToLower(m[0]), "verkostung") {
			title = "Verkostung"
		}
		l.Meetings = append(l.Meetings, met{Start: day, Title: title, N: n, Quote: strings.TrimSpace(m[0])})
	}
	if m := newFace.FindStringSubmatch(body); m != nil {
		l.People = append(l.People, person{Name: m[1], Role: map[bool]string{true: "Einkauf", false: "Neu dabei"}[strings.Contains(m[0], "Einkauf")]})
	}
	if m := goneFrom.FindStringSubmatch(body); m != nil {
		l.Left = append(l.Left, leftThem{Person: m[1], N: n, Quote: strings.TrimSpace(m[0])})
	}
	teller := ""
	if t := toldBy.FindStringSubmatch(head); t != nil {
		teller = t[1]
	}
	for _, m := range demoOurs.FindAllStringSubmatch(body, 2) {
		if m[2] != teller && ours {
			l.Promises = append(l.Promises, pledged{Ours: true, Text: strings.Trim(m[1], ".! "), Due: dueIn(m[1]), Who: m[2], N: n, Quote: m[1]})
		}
	}
}

var sentenceOf = regexp.MustCompile(`(?i)[^.!?\n]*\b(sagen ab|sagt ab|abgesagt|haben sich dagegen entschieden|(?:war|ist)(?: am ende)? zu (?:hoch|teuer)|nehmen (?:den|einen) anderen?)\b[^.!?\n]*[.!?]?`)

// demoLost hears a no, and what decided it.
func demoLost(l *learned, body string, n int) {
	no := sentenceOf.FindString(body)
	if no == "" {
		return
	}
	l.Deal.Stage, l.Deal.Why, l.Deal.N = "lost", strings.TrimSpace(no), n
	for reason, marks := range map[string][]string{"Preis": {"teuer", "preis"}, "Anderer Anbieter": {"anderen", "anbieter"}, "Kein Bedarf": {"bedarf", "brauchen keinen"}} {
		for _, m := range marks {
			if i := strings.Index(strings.ToLower(body), m); i >= 0 {
				l.Deal.Reason, l.Deal.Quote = reason, sentence(body, i)
			}
		}
	}
}

// demoDays holds the talks about the team, calls and how business stands.
func demoDays(ask string, result func(tool string) (string, bool)) (ai.Msg, bool) {
	low := strings.ToLower(ask)
	says := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(low, w) {
				return true
			}
		}
		return false
	}
	people := func() (subs, first []string) {
		for _, p := range demoPeople {
			f, _, _ := strings.Cut(p.Name, " ")
			if i := strings.Index(low, strings.ToLower(f)); i >= 0 {
				subs, first = append(subs, p.Sub), append(first, f)
			}
		}
		if len(subs) > 1 && strings.Index(low, strings.ToLower(first[0])) > strings.Index(low, strings.ToLower(first[1])) {
			subs[0], subs[1], first[0], first[1] = subs[1], subs[0], first[1], first[0]
		}
		return subs, first
	}
	switch {
	case says("wie stehen wir", "wie steht es um", "was kommt rein", "was kommt bei", "das ziel", "unser ziel", "our goal", "woher kommen", "where do our", "wie läuft das geschäft", "dieses jahr gut", "gutes jahr", "good year", "how do we stand", "how are we doing", "verloren", "zuletzt welche abgesagt", "hängt", "steckt fest", "did we lose", "is stuck"):
		r, ok := result("getOutlook")
		if !ok {
			var ask whom
			if subs, _ := people(); len(subs) == 1 {
				ask.Owner = op.Whose(subs[0])
			}
			return call("getOutlook", ask), true
		}
		var o Outlook
		_ = json.Unmarshal([]byte(r), &o)
		euro := func(c int64) string { return thousands((c+5_000)/10_000*100) + " Euro" }
		firm := func(d Deal) string { return "[" + d.Company + "](#" + ref("company", d.CompanyID) + ")" }
		if says("verloren", "zuletzt welche abgesagt", "did we lose") {
			var b strings.Builder
			b.WriteString("Das kam am häufigsten vor:\n")
			for _, w := range o.Why {
				if w.Won || strings.Count(b.String(), "\n- ") == 3 {
					continue
				}
				b.WriteString("\n- **" + w.Reason + "**, " + itoa(w.Count) + "-mal, zuletzt bei " + firm(w.Deals[0]))
				if q := w.Deals[0].Quote; q != "" {
					b.WriteString(": „" + q + "“")
				}
			}
			return say(b.String()), true
		}
		if says("woher kommen", "where do our") {
			var b strings.Builder
			b.WriteString("So sind sie zu euch gekommen:\n")
			for _, x := range o.Sources {
				if x.Came != "" {
					b.WriteString("\n- **" + x.Came + "**: " + itoa(x.Won) + " gewonnen, " + itoa(x.Still) + " davon noch da, sie zahlen " + euro(x.Pays.Year) + " im Jahr")
				}
			}
			return say(b.String()), true
		}
		var stuck strings.Builder
		for i, k := range o.Stuck {
			if i == 3 {
				break
			}
			why := ", sonst sind es " + itoa(k.Usual)
			if d := k.Deal.CloseOn; d != "" && d < demoDay(0) {
				why = ", und der Tag der Entscheidung ist vorbei"
			}
			stuck.WriteString("\n- " + firm(k.Deal) + ", seit " + itoa(k.Days) + " Tagen" + why)
		}
		if says("hängt", "steckt fest", "is stuck") {
			if stuck.Len() == 0 {
				return say("Nichts hängt fest, alles ist so schnell unterwegs wie sonst."), true
			}
			return say("Diese stehen länger als üblich:\n" + stuck.String()), true
		}
		if y := o.Years; y != nil && says("dieses jahr gut", "gutes jahr", "good year") {
			sum := func(w Worth) string {
				if w.Year > 0 || w.Once == 0 {
					return euro(w.Year) + " im Jahr"
				}
				return euro(w.Once)
			}
			more := "mehr"
			if y.This.Year+y.This.Once < y.Same.Year+y.Same.Once {
				more = "weniger"
			}
			return say("Ihr habt " + itoa(y.This.In) + " bisher " + sum(y.This.Worth) + " gewonnen. Das ist " + more + " als im Jahr davor bis zum selben Tag, da waren es " + sum(y.Same.Worth) + ".\n\nDie Bilder dazu stehen im [Rückblick](/deals/past)."), true
		}
		s := "Aus den offenen Geschäften kommen wahrscheinlich zwischen " + euro(o.Low) + " und " + euro(o.High) + " im Jahr dazu."
		if g := o.Goal; g != nil {
			s = "Für das Ziel von " + euro(g.Amount) + " sind " + euro(g.Won) + " gewonnen, und " + euro(g.Coming.Likely) + " kommen wahrscheinlich noch dazu. Es fehlen " + euro(g.Missing) + ".\n\n" + s
		}
		if n := len(o.Months); n > 0 {
			s += " Diesen Monat habt ihr " + euro(o.Months[n-1].Won) + " im Jahr gewonnen, sonst sind es im Schnitt " + euro(o.Before.Year) + "."
		}
		if stuck.Len() > 0 {
			s += "\n\nFest hängt gerade:\n" + stuck.String()
		}
		return say(s + "\n\nDie Bilder dazu stehen unter [Geschäfte](/deals)."), true
	case says("nächsten termin", "next meeting"):
		r, ok := result("getToday")
		if !ok {
			return call("getToday", struct{}{}), true
		}
		var t Today
		_ = json.Unmarshal([]byte(r), &t)
		if len(t.Ahead) == 0 {
			return say("In den nächsten sieben Tagen steht kein Termin an."), true
		}
		if r, ok = result("getMeeting"); !ok {
			return call("getMeeting", one{t.Ahead[0].ID}), true
		}
		var m Ready
		_ = json.Unmarshal([]byte(r), &m)
		var b strings.Builder
		b.WriteString("Als Nächstes: **" + m.Meeting.Title + "** bei [" + m.Meeting.Company + "](#" + ref("company", m.Meeting.CompanyID) + ").\n")
		for _, g := range m.Guests {
			b.WriteString("\n- " + g.Name + " kommt" + map[bool]string{true: ", " + g.Know}[g.Know != ""])
		}
		if m.Last != nil {
			b.WriteString("\n- Zuletzt: " + or(m.Last.Gist, m.Last.Title))
		}
		if m.Agreed != nil {
			b.WriteString("\n- Vereinbart: " + m.Agreed.Text)
		}
		for _, p := range m.Ours {
			b.WriteString("\n- Von uns offen: " + p.Text)
		}
		for _, p := range m.Theirs {
			b.WriteString("\n- Von ihnen offen: " + p.Text)
		}
		return say(b.String()), true
	case says("niemand ran", "keiner ran", "niemanden erreicht", "nicht erreicht", "nobody picked up"):
		name := ""
		for _, w := range names.FindAllString(ask, -1) {
			if !common[w] && w != "Bei" {
				name = w
			}
		}
		r, ok := result("findCompanies")
		if !ok {
			return call("findCompanies", map[string]any{"text": name}), true
		}
		var f struct {
			Companies []Company `json:"companies"`
		}
		if _ = json.Unmarshal([]byte(r), &f); len(f.Companies) == 0 {
			return say("Wen hast du angerufen? Nenn mir die Firma."), true
		}
		if r, ok = result("logCall"); !ok {
			return call("logCall", map[string]any{"companyId": f.Companies[0].ID, "reached": false}), true
		}
		var k Called
		if _ = json.Unmarshal([]byte(r), &k); k.Mail {
			return say("Notiert. Das war das dritte Mal, ich bereite lieber eine kurze Mail vor."), true
		}
		return say("Notiert. Der Anruf liegt zu einer anderen Tageszeit wieder auf Heute."), true
	case says("übernimmt", "vertritt", "takes over") && says("urlaub", "krank", "kunden", "ab ", "bis", "weg", "holiday", "away"):
		subs, names := people()
		// "Ich bin weg, Ben übernimmt": from the one who says it.
		if len(subs) == 1 && says("ich ", "i am") {
			subs, names = append([]string{"me"}, subs...), append([]string{"dir"}, names...)
		}
		if len(subs) < 2 {
			return say("Wer übernimmt von wem? Nenn mir beide Namen und, wenn es nicht für immer ist, den letzten Tag."), true
		}
		if r, ok := result("handOver"); ok {
			var h Handover
			_ = json.Unmarshal([]byte(r), &h)
			return say(names[1] + " kümmert sich um die " + itoa(h.Customers) + " Kunden von " + names[0] + ", von " + demoWritten(h.Start) + " bis " + strings.TrimSuffix(demoWritten(h.Until), ".") + ". Danach geht alles von selbst zurück."), true
		}
		in := map[string]any{"from": subs[0], "to": subs[1], "until": demoDay(14)}
		if _, end, ok := strings.Cut(low, "bis "); ok {
			if d := dueIn(end); d != "" {
				in["until"] = d
			}
		}
		if _, from, ok := strings.Cut(low, "ab "); ok {
			in["start"] = dueIn(from)
		}
		return call("handOver", in), true
	}
	return ai.Msg{}, false
}

func demoWritten(day string) string {
	p := strings.Split(day, "-")
	if len(p) != 3 {
		return day
	}
	return strings.TrimLeft(p[2], "0") + "." + strings.TrimLeft(p[1], "0") + "."
}

var invites = regexp.MustCompile(`(?i)^\s*(?:lade?|invite)\s+([^:]+?)(?:\s+ein)?:\s*(.+)$`)

// demoInvites writes the invitation somebody asked for on a company's page: "Lade Frau Sommer ein: Verkostung,
// am Freitag um 10:00 Uhr, bei euch".
func demoInvites(ask, page string, result func(string) (string, bool)) (ai.Msg, bool) {
	g := invites.FindStringSubmatch(ask)
	if g == nil {
		return ai.Msg{}, false
	}
	id, _ := strconv.ParseInt(page, 10, 64)
	r, ok := result("getCompany")
	if !ok {
		return call("getCompany", map[string]any{"id": id}), true
	}
	if _, ok := result("sendMail"); ok {
		return say("Die Einladung liegt bereit. Mit deinem Ja geht sie raus, und der Termin steht dann hier."), true
	}
	var w Whole
	_ = json.Unmarshal([]byte(strings.TrimSuffix(r, "… [cut here: ask for less or for the next part]")), &w)
	i := slices.IndexFunc(w.People, func(p Person) bool { return len(p.Mails) > 0 && strings.Contains(g[1], p.Name) })
	if i < 0 {
		i = slices.IndexFunc(w.People, func(p Person) bool { return len(p.Mails) > 0 && p.Left == "" })
	}
	day, at := form.Days(g[2], demoNow()), form.Times(g[2])
	if i < 0 || len(day) == 0 || len(at) == 0 {
		return ai.Msg{}, false
	}
	title, rest, _ := strings.Cut(g[2], ",")
	_, place, _ := strings.Cut(rest, at[0].Quote)
	if at[0].To == "" {
		at[0].To = at[0].From
	}
	from, _ := time.Parse("15:04", at[0].From)
	to, _ := time.Parse("15:04", at[0].To)
	meet := map[string]any{"title": title, "start": day[0].First + " " + at[0].From, "minutes": int(to.Sub(from).Minutes()), "place": strings.Trim(place, " ,.")}
	return call("sendMail", map[string]any{"companyId": id, "to": w.People[i].Mails[:1], "subject": title, "meeting": meet, "why": "Du willst sie einladen.",
		"text": "Guten Tag " + w.People[i].Name + ",\n\nzu diesem Termin lade ich Sie gern ein. Die Einladung liegt bei.\n\nPasst Ihnen die Zeit? Wenn nicht, nennen Sie mir gern eine andere."}), true
}
