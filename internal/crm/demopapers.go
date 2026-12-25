package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/files"
	"github.com/eigen-hq/eigen-kit/store"
)

// The example's own papers, a customer who sent what they need as a PDF, and one who asks for a paper that
// is not there. All of it is drawn here, so that every file opens.

func demoYear() int { return demoNow().AddDate(0, 1, 0).Year() }

func demoPrices(year int, by float64) []byte {
	p := func(x float64) string { return strings.Replace(fmt.Sprintf("%.2f Euro", x-by), ".", ",", 1) }
	return drawPDF("Morgenrot", "Preisliste "+itoa(year), "Gültig ab 1. Januar "+itoa(year)+", für Büros, Hotels und Cafés.", "",
		"# Menge im Monat|je Kilo", "bis 20 kg|"+p(24), "ab 20 kg|"+p(21.5), "ab 50 kg|"+p(19.8), "",
		"Alle Preise netto, für jede unserer drei Hausröstungen: Hafen, Alster und Deich.", "Lieferung frei Haus im Hamburger Stadtgebiet, jede Woche.", "Mühlen stellen wir auf Wunsch dazu. Ein Probepaket mit drei Sorten ist kostenlos.")
}

func demoNeed(year int) []string {
	return []string{"Bedarf Kaffee " + itoa(year), "Für alle, die uns ein Angebot machen möchten.", "",
		"# Ort|Menge im Monat|Wofür", "Kantine|45 kg|Vollautomaten, ganze Bohne", "Cafébar im Foyer|20 kg|Siebträger, ganze Bohne", "Seminaretage|15 kg|Filter, bio und entkoffeiniert", "",
		"Zusammen sind es 80 Kilo im Monat.", "",
		"# Was uns wichtig ist", "Lieferung dienstags oder donnerstags vor 8 Uhr, über die Rampe am Kanal.", "Höchstens 20,50 Euro je Kilo, netto und frei Haus.", "Für die Seminaretage brauchen wir einen Bio-Nachweis.", "Vertrag für ein Jahr, Beginn am 1. März.", "",
		"Jens Baumann, unser Küchenleiter, entscheidet am " + demoDate(20) + "."}
}

func (c *CRM) demoPapers(ctx context.Context, box int64, at func(int, string) time.Time) error {
	year := demoYear()
	put := func(ctx context.Context, name string, data []byte) (files.File, error) {
		return c.Files.Put(ctx, name, bytes.NewReader(data))
	}
	type version struct {
		name string
		data []byte
		at   time.Time
	}
	ids := map[string]files.File{} // the version that counts, by the paper's name; the earlier one with a minus before it
	keep := func(ctx context.Context, name, about string, self bool, vs ...version) error {
		p, err := c.DB.Insert(ctx, "paper", store.Set{"name": name, "about": about, "self": self, "at": store.Time(vs[0].at)})
		if err != nil {
			return err
		}
		es := []Edition{}
		for i, v := range vs {
			f, err := put(ctx, v.name, v.data)
			if err != nil {
				return err
			}
			if _, err := c.DB.Insert(ctx, "edition", store.Set{"paper_id": p, "file_id": f.ID, "sha256": f.SHA256, "name": f.Name, "at": store.Time(v.at)}); err != nil {
				return err
			}
			ids[strings.Repeat("-", len(vs)-1-i)+name], es = f, append(es, Edition{SHA: f.SHA256})
		}
		store.Note(ctx, ref("paper", p), name)
		return c.once(ctx, Paper{File: vs[0].name}, es)
	}
	certificate := drawPDF("Öko-Kontrolle Nord", "Bio-Zertifikat", "Für die Rösterei Morgenrot, Ottenser Hauptstraße 21, 22765 Hamburg.", "",
		"Die Hausröstung Alster stammt aus kontrolliert ökologischem Anbau.", "", "# Geprüft am|Gültig bis", "12. November "+itoa(year-1)+"|31. Dezember "+itoa(year), "", "Ein Muster aus dem Beispiel, kein echtes Zertifikat.")
	for _, s := range []struct {
		days   int
		de, en string
		do     func(ctx context.Context) error
	}{
		{-60, "Zu den Unterlagen gelegt", "Kept with our documents", func(ctx context.Context) error {
			if err := keep(ctx, "Sortenblatt", "Unsere drei Hausröstungen auf einer Seite: Geschmack, Röstgrad und wofür sie taugen.", false, version{"Sortenblatt Morgenrot.pdf", drawPDF("Morgenrot", "Unsere drei Hausröstungen", "Jede Woche frisch geröstet in Ottensen.", "",
				"# Hafen", "Kräftig, wenig Säure, Schokolade und Nuss. Für Siebträger und Vollautomat.", "", "# Alster", "Mild und rund, aus ökologischem Anbau. Für Filter und lange Sitzungen.", "", "# Deich", "Entkoffeiniert mit Wasser, voll im Geschmack. Für den Nachmittag."), at(-60, "10:00")}); err != nil {
				return err
			}
			return keep(ctx, "Liefer- und Zahlungsbedingungen", "Liefertage, Zahlungsziel, Kündigung und Pfand, für neue Kunden.", false, version{"Liefer- und Zahlungsbedingungen.pdf", drawPDF("Morgenrot", "Liefer- und Zahlungsbedingungen", "Kurz und so, dass man sie liest.", "",
				"# Lieferung", "Einmal in der Woche, frei Haus im Stadtgebiet, am vereinbarten Tag.", "", "# Zahlung", "Vierzehn Tage nach der Rechnung, ohne Abzug.", "", "# Kündigung", "Jederzeit zum Ende des nächsten Monats, eine Mail genügt.", "", "# Pfand", "Die Dosen gehören uns und kommen mit der nächsten Lieferung zurück."), at(-60, "10:02")})
		}},
		{-10, "Zu den Unterlagen gelegt, es ging an mehrere Kunden", "Kept with our documents, because it went to several customers", func(ctx context.Context) error {
			return keep(ctx, "Bio-Zertifikat", "Bescheinigt, dass die Hausröstung Alster aus ökologischem Anbau ist, gültig bis Ende "+itoa(year)+".", true, version{"Bio-Zertifikat Alster.pdf", certificate, at(-150, "10:00")})
		}},
		{-7, "Neue Fassung zu den Unterlagen gelegt", "Added a new version of a document", func(ctx context.Context) error {
			return keep(ctx, "Preisliste", "Unsere Preise je Kilo nach Menge für "+itoa(year)+", frei Haus im Stadtgebiet.", true, version{"Preisliste Morgenrot " + itoa(year-1) + ".pdf", demoPrices(year-1, 0.8), at(-170, "10:00")}, version{"Preisliste Morgenrot " + itoa(year) + ".pdf", demoPrices(year, 0), at(-8, "10:30")})
		}},
	} {
		if err := c.DB.Do(when(act(auto(ctx), "keepPaper", s.de, s.en), at(s.days, "08:00")), func(ctx context.Context, _ *store.Tx) error { return s.do(ctx) }); err != nil {
			return err
		}
	}
	list := func(names ...string) []Attached {
		out := []Attached{}
		for _, n := range names {
			f := ids[n]
			out = append(out, Attached{ID: f.ID, Name: f.Name, Mime: f.Mime})
		}
		return out
	}
	what, err := put(ctx, "Bedarf Kaffee "+itoa(year)+".pdf", drawPDF("Campus Zuckerfabrik", demoNeed(year)...))
	if err != nil {
		return err
	}
	now := time.Now()
	for i, d := range demoAsking(year, ids["Preisliste"].ID, ids["Bio-Zertifikat"].ID) {
		if err := c.demoAdd(ctx, d, box, at, now.Add(-time.Duration(2-i)*43*time.Minute)); err != nil {
			return err
		}
	}
	// Who got what of it.
	return c.DB.Do(when(act(auto(ctx), "readMail", "Anhänge gelesen", "Read what was attached"), now.Add(-80*time.Minute)), func(ctx context.Context, _ *store.Tx) error {
		for _, g := range []struct {
			firm, where string
			files       []Attached
		}{
			{"Café Lindgrün", "dir='us' ORDER BY at", list("-Preisliste", "Bio-Zertifikat")}, {"Praxis Dr. Vogt", "dir='us' ORDER BY at", list("-Preisliste")}, {"Alster Digital GmbH", "dir='us' ORDER BY at", list("-Preisliste")},
			{"Stadtbäckerei Harms", "dir='us' ORDER BY at", list("-Preisliste", "Liefer- und Zahlungsbedingungen")}, {"Kanzlei Brandis & Partner", "dir='us' ORDER BY at", list("-Preisliste")}, {"Werft 9 Coworking", "dir='us' ORDER BY at", list("-Preisliste", "Sortenblatt")},
			{"Korn & Kern", "dir='us' ORDER BY at", list("-Preisliste", "Bio-Zertifikat")}, {"Nordlicht Filmproduktion", "dir='us' ORDER BY at", list("Preisliste")}, {"Hotel Astra", "dir='us' ORDER BY at DESC", list("Preisliste", "Liefer- und Zahlungsbedingungen")},
			{"Tagungshaus Moorhof", "dir='us' ORDER BY at", list("Bio-Zertifikat")}, {"Campus Zuckerfabrik", "dir='them' ORDER BY at", []Attached{{ID: what.ID, Name: what.Name, Mime: what.Mime}}},
		} {
			m, err := store.One[int64](ctx, c.DB, `SELECT id FROM moment WHERE kind='mail' AND company_id=(SELECT id FROM company WHERE name=?) AND `+g.where+` LIMIT 1`, g.firm)
			if err != nil {
				return fmt.Errorf("the example has no mail with %s: %w", g.firm, err)
			}
			if err := c.DB.Update(ctx, "moment", m, store.Set{"files": js(g.files)}); err != nil {
				return err
			}
			if g.files[0].ID != what.ID {
				continue
			}
			if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_words (moment_id,file_id,name,state,text) VALUES (?,?,?,'read',?)`, m, what.ID, what.Name, strings.NewReplacer("# ", "", "|", " ").Replace("Campus Zuckerfabrik\n"+strings.Join(demoNeed(year), "\n"))); err != nil {
				return err
			}
			if _, _, err := c.DB.Exec(ctx, `UPDATE fact SET file_id=? WHERE moment_id=? AND key<>'Gebeten um'`, what.ID, m); err != nil {
				return err
			}
			store.Note(ctx, ref("company", 0), g.firm)
		}
		return nil
	})
}

// demoAsking are two who ask for our papers.
func demoAsking(year int, prices, organic int64) []demoCompany {
	return []demoCompany{
		{
			company: store.Set{"name": "Campus Zuckerfabrik", "domain": "campus-zuckerfabrik.example", "website": "https://campus-zuckerfabrik.example", "about": "Bürocampus in einer alten Zuckerfabrik, mit Kantine, Foyer und Seminaretage für 400 Leute.", "industry": "Campus", "size": "35", "street": "Am Veringkanal 9", "zip": "21107", "city": "Hamburg", "country": "DE", "mood": "good", "mood_why": "Hat alles genau aufgeschrieben",
				"standing": "Frau Reuter sucht einen Röster für Kantine, Foyer und Seminaretage, zusammen 80 kg im Monat. Über 20,50 Euro je Kilo darf es nicht kosten. Herr Baumann entscheidet am " + demoDate(20) + "."},
			people: []store.Set{{"name": "Hanna Reuter", "role": "Einkauf", "mail": "reuter@campus-zuckerfabrik.example", "phone": "+49 40 5550 640", "lang": "de"}, {"name": "Jens Baumann", "role": "Küchenleitung", "mail": "baumann@campus-zuckerfabrik.example", "lang": "de"}},
			deal:   store.Set{"title": "Kantine, Foyer und Seminare, 80 kg im Monat", "stage": "talking", "amount": euros(1584), "per": "month", "close_on": demoDay(20), "why": "Hat den ganzen Bedarf geschickt und um die Preise gebeten."}, since: 1,
			told:  []told{{days: -1, clock: "16:32", kind: Mail, dir: "them", title: "Kaffee für unseren Campus", gist: "Braucht 80 kg im Monat für drei Orte, höchstens 20,50 Euro je Kilo", body: "Guten Tag,\n\nwir suchen für das neue Jahr einen Röster. Was wir brauchen, steht im Anhang.\n\nKönnten Sie uns Ihre Preisliste und Ihr Bio-Zertifikat schicken?\n\nHanna Reuter"}},
			facts: []demoFact{{"Bedarf", "80 kg im Monat an drei Orten", "Zusammen sind es 80 Kilo im Monat.", 0, 0}, {"Preis", "Höchstens 20,50 Euro je Kilo, frei Haus", "Höchstens 20,50 Euro je Kilo, netto und frei Haus.", 0, 0}, {"Entscheidung", "Jens Baumann, am " + demoDate(20), "Jens Baumann, unser Küchenleiter, entscheidet am " + demoDate(20) + ".", 0, 0}, {"Lieferung", "Dienstags oder donnerstags vor 8 Uhr", "Lieferung dienstags oder donnerstags vor 8 Uhr, über die Rampe am Kanal.", 0, 0}, {"Wichtig", "Bio-Nachweis für die Seminaretage", "Für die Seminaretage brauchen wir einen Bio-Nachweis.", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Op: "sendMail", Kind: "sendMail", Rank: 4, Title: "Antwort an Hanna Reuter", Why: "Sie hat [ihren ganzen Bedarf](#moment/" + itoa(int(i.told[0])) + ") als PDF geschickt und um Preise und Bio-Nachweis gebeten. Beides hängt an. Mit 19,80 Euro liegt ihr unter ihrer Grenze.", Without: "Sie vergleicht ohne euch.",
					Input: input(mailIn{CompanyID: i.company, To: []string{"reuter@campus-zuckerfabrik.example"}, Subject: "Re: Kaffee für unseren Campus", ReplyTo: i.told[0], FileIDs: []int64{prices, organic}, Text: "Guten Tag Frau Reuter,\n\nvielen Dank für die genaue Aufstellung. 80 Kilo im Monat rösten wir gern für Sie, und dienstags vor 8 Uhr an der Rampe passt gut in unsere Tour.\n\nIm Anhang finden Sie unsere Preisliste für " + itoa(year) + " und das Bio-Zertifikat. Bei Ihrer Menge sind es 19,80 Euro je Kilo, frei Haus.\n\nEine Frage zur Seminaretage: Bio ist bei uns die Alster, entkoffeiniert der Deich. Was von beidem ist Ihnen dort wichtiger?"})}
			},
		},
		{
			company: store.Set{"name": "Korn & Kern", "domain": "kornundkern.example", "website": "https://kornundkern.example", "about": "Unverpackt-Laden in Eimsbüttel, füllt Kaffee in mitgebrachte Gläser.", "industry": "Laden", "size": "6", "street": "Osterstraße 118", "zip": "20255", "city": "Hamburg", "country": "DE", "mood": "good", "mood_why": "Schreibt herzlich",
				"standing": "Lotte Behrens nimmt seit dem Frühjahr 10 kg im Monat. Eine Kundin von ihr will wissen, ob die Pfanddosen lebensmittelecht sind."},
			people: []store.Set{{"name": "Lotte Behrens", "role": "Inhaberin", "mail": "lotte@kornundkern.example", "lang": "de"}},
			deal:   store.Set{"title": "Laden, 10 kg im Monat", "stage": "won", "amount": euros(240), "per": "month"}, since: 160, steps: []demoStage{{172, Talking}},
			told: []told{
				{days: -165, clock: "11:20", kind: Mail, dir: "us", title: "Kaffee zum Abfüllen", gist: "Preisliste und Bio-Zertifikat geschickt", body: "Hallo Lotte,\n\nanbei unsere Preisliste und das Bio-Zertifikat für die Alster. Die Pfanddosen fassen fünf Kilo."},
				{days: -1, clock: "12:05", kind: Mail, dir: "them", title: "Pfanddosen", gist: "Braucht das Datenblatt zur Pfanddose und die neue Preisliste", body: "Hallo Ida,\n\neine Kundin fragt, ob eure Pfanddosen lebensmittelecht sind. Schickst du mir das Datenblatt dazu? Und die Preisliste fürs neue Jahr gleich mit, bitte.\n\nLotte"},
			},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Op: "sendMail", Kind: "sendMail", Rank: 3, Title: "Antwort an Lotte Behrens", Why: "Sie braucht für eine Kundin das Datenblatt zur Pfanddose. Das habe ich nicht, die neue Preisliste liegt schon bei.", Without: "Ihre Kundin wartet weiter auf eine Antwort.",
					Input: input(mailIn{CompanyID: i.company, To: []string{"lotte@kornundkern.example"}, Subject: "Re: Pfanddosen", ReplyTo: i.told[1], FileIDs: []int64{prices}, Missing: []string{"Datenblatt zur Pfanddose"}, Text: "Hallo Lotte,\n\ndas Datenblatt zur Pfanddose hängt an, das kannst du deiner Kundin gern so weitergeben.\n\nUnsere Preisliste für " + itoa(year) + " liegt auch dabei. Bleibt es im Januar bei 10 Kilo?",
						Later: "Hallo Lotte,\n\ndas Datenblatt zur Pfanddose habe ich gerade nicht zur Hand. Du bekommst es, sobald ich es habe.\n\nUnsere Preisliste für " + itoa(year) + " hängt schon an. Bleibt es im Januar bei 10 Kilo?"})}
			},
		},
	}
}

var (
	shelfLine = regexp.MustCompile(`(?m)^- (\d+): ([^.\n]+)\.`)
	givenFile = regexp.MustCompile(`File ([^\n]+?) \(number (\d+)\)`)
	ourPaper  = regexp.MustCompile(`(?i)\b(?:das ist|hier ist|das sind|this is|here is)\s+(?:unsere?|die|das|der|our|the)\s+(?:(?:neue|neuen|neues|neuer|aktuelle|aktuellen|new|current)\s+)?([\p{L}-]+(?: list| sheet)?)`)
	sheets    = regexp.MustCompile(`(?i)\b(Datenblatt|Preisliste|Sortenblatt|Zertifikat|Bedingungen|AGB|Broschüre)\b`)
)

// demoAlong attaches to a step what they asked for, by the words of the papers.
func demoAlong(text string, s step) step {
	if s.Do != "mail" {
		return s
	}
	at := sections.FindAllStringSubmatchIndex(text, 2)
	if len(at) == 0 {
		return s
	}
	end := len(text)
	if len(at) > 1 {
		end = at[1][0]
	}
	asked, _, _ := strings.Cut(text[at[0][1]:end], "[file with it")
	asked = strings.ToLower(asked + " " + after(text, "What they want: "))
	var names []string
	if _, what, ok := strings.Cut(after(text, "What they want: "), "die neue Fassung: "); ok {
		what, _, _ = strings.Cut(what, ".")
		s.Title, s.Why, s.Subject = "Neue "+what+" für "+after(text, "\nPerson: "), "Dort liegt noch eine ältere Fassung.", "Unsere neue "+what
		s.Title, _, _ = strings.Cut(s.Title, ",")
		hello, _, _ := strings.Cut(s.Text, "\n")
		s.Text, s.Without = hello+"\n\nim Anhang ist unsere neue "+what+". Sie ersetzt die Fassung, die Sie haben.\n\nGibt es dazu Fragen, antworten Sie einfach hier.", "Sie rechnen mit alten Angaben."
	}
	for _, p := range shelfLine.FindAllStringSubmatch(text, -1) {
		if strings.Contains(asked, strings.ToLower(p[2])) {
			n, _ := strconv.ParseInt(p[1], 10, 64)
			s.Papers, names = append(s.Papers, n), append(names, p[2])
		}
	}
	for _, w := range sheets.FindAllString(asked, -1) {
		if !slices.ContainsFunc(names, func(n string) bool { return strings.Contains(strings.ToLower(n), strings.ToLower(w)) }) {
			s.Missing, names = append(s.Missing, strings.ToUpper(w[:1])+w[1:]), append(names, strings.ToUpper(w[:1])+w[1:])
		}
	}
	if len(s.Missing) > 0 {
		s.Later = s.Text + "\n\nDas bekommen Sie, sobald ich es habe: " + strings.Join(s.Missing, ", ") + "."
	}
	if len(names) > 0 && !strings.Contains(s.Text, "im Anhang") {
		s.Text += "\n\nIm Anhang: " + strings.Join(names, ", ") + "."
	}
	return s
}

// demoPaper says what one of our papers is.
func demoPaper(text string) any {
	file := after(text, "The file is called: ")
	name := callIt(file, []string{"morgenrot"})
	says := name + ", für alle, die danach fragen."
	_, body, _ := strings.Cut(text, "\n\n")
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimSpace(l); len(l) > 24 && strings.HasSuffix(l, ".") {
			says = l
			break
		}
	}
	return map[string]any{"called": name, "says": says}
}

// demoShelf holds the talks about our own papers.
func demoShelf(ask, all string, ran func(tool string) (string, bool)) (ai.Msg, bool) {
	low := strings.ToLower(ask)
	if f := givenFile.FindStringSubmatch(all); f != nil {
		p := ourPaper.FindStringSubmatch(ask)
		if p == nil {
			return ai.Msg{}, false
		}
		r, ok := ran("keepPaper")
		if !ok {
			n, _ := strconv.Atoi(f[2])
			return call("keepPaper", map[string]any{"fileId": n, "name": p[1]}), true
		}
		var s Shelved
		_ = json.Unmarshal([]byte(r), &s)
		if s.Paper.ID == 0 { // it waits for a yes
			return say("Die Datei kam von einem Kunden. Schau kurz, ob sie wirklich zu euren Unterlagen soll."), true
		}
		text := "[" + s.Paper.Name + "](#" + ref("paper", s.Paper.ID) + ") liegt jetzt bei euren Unterlagen. Wer danach fragt, bekommt sie."
		if s.Replaced && s.Paper.Old > 0 {
			text = "Gut, ab jetzt geht die neue [" + s.Paper.Name + "](#" + ref("paper", s.Paper.ID) + ") mit. [" + itoa(s.Paper.Old) + " Kunden](#" + ref("paper", s.Paper.ID) + ") haben noch eine ältere."
		}
		return say(text), true
	}
	if !strings.Contains(low, "alte preisliste") && !strings.Contains(low, "old price list") {
		return ai.Msg{}, false
	}
	r, ok := ran("listPapers")
	if !ok {
		return call("listPapers", struct{}{}), true
	}
	var ps Papers
	_ = json.Unmarshal([]byte(r), &ps)
	i := slices.IndexFunc(ps.Papers, func(p Paper) bool { return strings.Contains(strings.ToLower(p.Name), "preis") })
	if i < 0 {
		return say("Eine Preisliste liegt noch nicht bei euren Unterlagen. Gib sie mir einfach hier."), true
	}
	if r, ok = ran("whoHasPaper"); !ok {
		return call("whoHasPaper", map[string]any{"id": ps.Papers[i].ID}), true
	}
	var h Holders
	_ = json.Unmarshal([]byte(r), &h)
	if len(h.Companies) == 0 {
		return say("Niemand mehr, alle haben die neue."), true
	}
	var b strings.Builder
	b.WriteString("Diese " + itoa(len(h.Companies)) + " haben noch die alte [" + h.Paper.Name + "](#" + ref("paper", h.Paper.ID) + "):\n")
	for _, x := range h.Companies {
		b.WriteString("\n- [" + x.Company + "](#" + ref("company", x.CompanyID) + ")")
	}
	return say(b.String()), true
}

// drawPDF draws one page: whose it is, a title, a line below it, then text. "# " begins a heading, "a|b" is a
// row of a table.
func drawPDF(from string, lines ...string) []byte {
	var s strings.Builder
	latin := func(t string) string {
		var b strings.Builder
		for _, r := range t {
			switch {
			case r == '(' || r == ')' || r == '\\':
				b.WriteByte('\\')
				b.WriteByte(byte(r))
			case r < 256:
				b.WriteByte(byte(r))
			}
		}
		return b.String()
	}
	write := func(font string, size, x, y, gray float64, t string) {
		fmt.Fprintf(&s, "BT %.2f g /%s %.1f Tf %.1f %.1f Td (%s) Tj ET\n", gray, font, size, x, y, latin(t))
	}
	const left, right = 64.0, 531.0
	y := 770.0
	write("B", 11, left, y, 0.45, from)
	y -= 62
	for i, l := range lines {
		head := strings.HasPrefix(l, "# ")
		l = strings.TrimPrefix(l, "# ")
		switch cells := strings.Split(l, "|"); {
		case i == 0:
			write("B", 24, left, y, 0.1, l)
			y -= 26
		case i == 1:
			write("R", 11, left, y, 0.45, l)
			y -= 22
		case l == "":
			y -= 14
		case len(cells) > 1:
			for n, t := range cells {
				write(map[bool]string{true: "B", false: "R"}[head], 11, left+float64(n)*(right-left)/float64(len(cells)), y, 0.15, t)
			}
			fmt.Fprintf(&s, "0.85 G 0.6 w %.1f %.1f m %.1f %.1f l S\n", left, y-9, right, y-9)
			y -= 26
		case head:
			write("B", 12, left, y, 0.1, l)
			y -= 20
		default:
			write("R", 11, left, y, 0.15, l)
			y -= 18
		}
	}
	var out bytes.Buffer
	var at []int
	out.WriteString("%PDF-1.4\n")
	for i, o := range []string{"<</Type/Catalog/Pages 2 0 R>>", "<</Type/Pages/Kids[3 0 R]/Count 1>>", "<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Contents 4 0 R/Resources<</Font<</R 5 0 R/B 6 0 R>>>>>>",
		"<</Length " + itoa(s.Len()) + ">>stream\n" + s.String() + "endstream", "<</Type/Font/Subtype/Type1/BaseFont/Helvetica/Encoding/WinAnsiEncoding>>", "<</Type/Font/Subtype/Type1/BaseFont/Helvetica-Bold/Encoding/WinAnsiEncoding>>"} {
		at = append(at, out.Len())
		fmt.Fprintf(&out, "%d 0 obj%s\nendobj\n", i+1, o)
	}
	x := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(at)+1)
	for _, n := range at {
		fmt.Fprintf(&out, "%010d 00000 n \n", n)
	}
	fmt.Fprintf(&out, "trailer<</Size %d/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(at)+1, x)
	return out.Bytes()
}
