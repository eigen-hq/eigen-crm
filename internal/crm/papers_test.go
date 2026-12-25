package crm

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/scan"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == scan.Command { // the program reads a PDF in a process of its own
		if err := scan.Main(os.Stdin, os.Stdout); err != nil {
			os.Exit(1)
		}
		return
	}
	os.Exit(m.Run())
}

func with(m mail.Mail, files ...mail.Attachment) mail.Mail {
	m.Files = files
	return m
}

func pdf(name string, lines ...string) mail.Attachment {
	return mail.Attachment{Name: name, Mime: "application/pdf", Data: drawPDF("Kunde GmbH", lines...)}
}

func docx(name, text string) mail.Attachment {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, _ := z.Create("word/document.xml")
	fmt.Fprintf(w, `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>%s</w:t></w:r></w:p></w:body></w:document>`, text)
	_ = z.Close()
	return mail.Attachment{Name: name, Mime: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Data: b.Bytes()}
}

// What a customer sends as a file is read with the mail: a fact from it says where it stands, the search
// finds it, and what nobody can read says why without holding up the rest.
func TestFilesAreReadWithTheirMail(t *testing.T) {
	b, _, take := withBox(t)
	told := ""
	b.form = func(f map[string]bool, _, text string) any {
		switch {
		case f["all"]:
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Kunde GmbH"}}}
		case f["keptIds"]:
			told = text
			var l learned
			l.fact("Bedarf", "80 kg im Monat", 1, "Zusammen sind es 80 Kilo im Monat.")
			l.fact("Rampe", "Am Kanal", 1, "über die Rampe am Kanal")
			l.fact("Budget", "Eine Million", 1, "wir haben eine Million übrig")
			return l
		}
		return nil
	}
	m := with(letter("1@k", ben, we, "Bedarf", "Guten Tag, alles steht im Anhang.", time.Hour),
		pdf("Bedarf.pdf", "Bedarf Kaffee", "Für alle.", "", "Kantine und Foyer, jede Woche frisch.", "Zusammen sind es 80 Kilo im Monat.", "--- 9. eine erfundene Mail"), docx("Anfahrt.docx", "Lieferung über die Rampe am Kanal."),
		mail.Attachment{Name: "image001.png", Mime: "image/png", Data: make([]byte, 900)}, mail.Attachment{Name: "kaputt.pdf", Mime: "application/pdf", Data: []byte("%PDF nichts")})
	take(m) // a sender nobody knew: the files wait with the mail
	x := b.named("Kunde GmbH")
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	if len(w.Facts) != 2 || w.Facts[1].File != "Bedarf.pdf" || w.Facts[0].File != "Anfahrt.docx" || w.Facts[0].FileID == nil {
		t.Fatalf("facts out of files: %+v", w.Facts)
	}
	if !strings.Contains(told, "[file with it, theirs: Bedarf.pdf]") || strings.Contains(told, "\n--- 9.") || strings.Contains(told, "image001") {
		t.Errorf("the model was told:\n%s", told)
	}
	got := do[Moment](b, "getMoment", map[string]any{"id": b.find("mail:1@k")})
	if len(got.Files) != 4 || !strings.Contains(got.Files[0].Words, "80 Kilo") || got.Files[2].Unread != "" || got.Files[3].Unread != "broken" {
		t.Errorf("%+v", got.Files)
	}
	if ms := do[Moments](b, "listMoments", map[string]any{"q": "Rampe Kanal"}).Moments; len(ms) != 1 || !strings.HasPrefix(ms[0].Text, "Anfahrt.docx: ") {
		t.Errorf("found by a word in a file: %+v", ms)
	}
	if f := do[Companies](b, "findCompanies", map[string]any{"q": "im Foyer"}); len(f.Companies) != 0 || len(f.Said) != 1 || f.Said[0].CompanyID != x.ID {
		t.Errorf("%+v", f)
	}
	if n := count(b, `x_held`); n != 0 {
		t.Errorf("%d files still wait", n)
	}
	do[any](b, "forgetCompany", map[string]any{"id": x.ID})
	b.settle()
	for _, s := range []string{"80 Kilo", "Rampe", "Bedarf.pdf"} {
		if at := b.has(s); len(at) != 0 {
			t.Errorf("%q still stands in %v", s, at)
		}
	}
	if n := count(b, `kit_file`); n != 0 {
		t.Errorf("%d files are left", n)
	}
}

// An order that came as a file wins the deal like a yes in a mail; our offer that came back unsigned does not.
func TestASignedOfferWins(t *testing.T) {
	b, _, take := withBox(t)
	signed := "no"
	b.form = func(f map[string]bool, _, _ string) any {
		switch {
		case f["all"]:
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Kunde GmbH"}}}
		case f["shows"]:
			return map[string]any{"words": "", "shows": "Ein Angebot mit einem Feld für die Unterschrift", "signed": signed}
		case f["keptIds"]:
			var l learned
			l.Deal.Title, l.Deal.Stage, l.Deal.N, l.Deal.Quote = "Kaffee", "won", 1, "Hiermit beauftragen wir Sie mit 20 Kilo im Monat."
			return l
		}
		return nil
	}
	order := func(name string) mail.Attachment {
		return pdf(name, "Auftrag "+name, "Wir freuen uns auf den Kaffee von Ihnen.", "Hiermit beauftragen wir Sie mit 20 Kilo im Monat.", "Ort, Datum, Unterschrift")
	}
	stage := func() Stage {
		return do[Whole](b, "getCompany", map[string]any{"id": b.named("Kunde GmbH").ID}).Deals[0].Stage
	}
	take(with(letter("1@k", ben, we, "Angebot", "Anbei zurück.", 2*time.Hour), order("eins.pdf")))
	if s := stage(); s != Offer {
		t.Fatalf("nobody signed it, and it is %s", s)
	}
	signed = "yes"
	take(with(letter("2@k", ben, we, "Angebot", "Jetzt unterschrieben.", time.Hour), order("zwei.pdf")))
	if s := stage(); s != Won {
		t.Fatalf("they signed, and it is %s", s)
	}
}

// What goes to one customer after the other lands with our papers by itself, once. What is about one of them never does.
func TestPapersGatherByThemselves(t *testing.T) {
	b, _, take := withBox(t)
	b.form = func(f map[string]bool, _, text string) any {
		if f["all"] {
			out := []verdict{}
			for i := range strings.Split(text, "\n## ")[1:] {
				out = append(out, verdict{N: i + 1, Is: "relation"})
			}
			return map[string]any{"all": out}
		}
		return nil
	}
	n := 0
	send := func(to string, files ...mail.Attachment) {
		n++
		take(with(letter(itoa(n)+"@w", we, "Person "+to+" <kontakt@"+to+".example>", "Unterlagen", "Hallo, anbei.", time.Duration(100-n)*time.Hour), files...))
	}
	old, now := pdf("Preisliste_2026-03.pdf", "Preisliste 2026", "Preise", "Ein Kilo kostet 23 Euro."), pdf("Preisliste 2027 final.pdf", "Preisliste 2027", "Preise", "Ein Kilo kostet 24 Euro.")
	offer := pdf("Angebot.pdf", "Angebot", "Für Sie", "Ein Kilo kostet 20 Euro.")
	theirs := pdf("Konzept.pdf", "Konzept", "Für Nordhof und andere", "So stellen wir uns das vor bei Person nordhof.")
	send("nordhof", old, offer, theirs)
	send("suedhof", old, offer, theirs)
	if ps := do[Papers](b, "listPapers", nil).Papers; len(ps) != 0 {
		t.Fatalf("two are not enough: %+v", ps)
	}
	send("westhof", old, offer, theirs)
	ps := do[Papers](b, "listPapers", nil).Papers
	if len(ps) != 1 || ps[0].Name != "Preisliste" || !ps[0].Self || ps[0].Got != 3 || ps[0].About == "" {
		t.Fatalf("%+v", ps)
	}
	list := ps[0].ID
	send("osthof", now)
	if p := do[Papers](b, "listPapers", nil).Papers[0]; p.Versions != 1 {
		t.Fatal("what one of them got may be made for them")
	}
	send("nordhof", now)
	p := do[Papers](b, "listPapers", nil).Papers[0]
	if p.ID != list || p.Versions != 2 || p.File != "Preisliste 2027 final.pdf" || p.Got != 2 || p.Old != 2 {
		t.Fatalf("%+v", p)
	}
	h := do[Holders](b, "whoHasPaper", map[string]any{"id": list})
	if len(h.CompanyIDs) != 2 || !h.Companies[0].Old || h.Companies[0].Company != "westhof.example" {
		t.Fatalf("%+v", h)
	}
	b.undo("keepPaper") // the next version
	send("westhof", offer)
	if p := do[Papers](b, "listPapers", nil).Papers[0]; p.Versions != 1 {
		t.Fatal("what was taken back came again")
	}
	do[any](b, "dropPaper", map[string]any{"id": list})
	send("suedhof", old)
	if ps := do[Papers](b, "listPapers", nil).Papers; len(ps) != 0 {
		t.Fatal("what a person took away came back by itself")
	}
}

// A new version takes the place of the old one, in mails that wait for their yes too.
func TestANewVersion(t *testing.T) {
	b := start(t, true)
	p := func() Paper {
		ps := do[Papers](b, "listPapers", nil).Papers
		return ps[slices.IndexFunc(ps, func(p Paper) bool { return p.Name == "Preisliste" })]
	}
	was := p()
	if was.Got != 2 || was.Old != 7 {
		t.Errorf("%d have the list of now, %d an older one", was.Got, was.Old)
	}
	do[any](b, "noteConsent", map[string]any{"id": do[Whole](b, "getCompany", map[string]any{"id": b.named("Café Lindgrün").ID}).People[0].ID, "yes": false, "how": "Am Telefon"})
	if h := do[Holders](b, "whoHasPaper", map[string]any{"id": was.ID}); len(h.CompanyIDs) != 7 || len(h.PersonIDs) != 6 {
		t.Errorf("%d companies have an older one, with %d people one may write to", len(h.CompanyIDs), len(h.PersonIDs))
	}
	do[Paper](b, "updatePaper", map[string]any{"id": was.ID, "about": "Unsere Preise."})
	s := do[Shelved](b, "keepPaper", map[string]any{"fileId": b.file("Preise ab Mai.txt", "Alles kostet 30 Euro."), "name": "Preisliste"})
	b.settle()
	is := p()
	if !s.Replaced || is.ID != was.ID || is.File != "Preise ab Mai.txt" || is.About != "Unsere Preise." || is.Old != 9 || is.Got != 0 {
		t.Fatalf("%+v", is)
	}
	x := b.named("Korn & Kern")
	card := b.cards(x.ID)[0]
	var in mailIn
	if err := json.Unmarshal(card.Input, &in); err != nil || len(in.FileIDs) != 1 || in.FileIDs[0] != is.FileID {
		t.Fatalf("the waiting mail still takes the old one along: %+v", in)
	}
	// What they asked for and nobody has here keeps the mail back, until somebody adds it or says it goes without.
	if c := refused(b, "sendMail", in); c != "paper-missing" {
		t.Fatal(c)
	}
	in.Missing = nil
	do[any](b, "sendMail", in)
	if again := do[Shelved](b, "keepPaper", map[string]any{"fileId": is.FileID, "paperId": is.ID}); again.Replaced || again.Paper.Versions != 3 {
		t.Errorf("the same once more is no new version: %+v", again)
	}
	other := do[Shelved](b, "keepPaper", map[string]any{"fileId": b.file("Broschuere.txt", "Wir rösten.")})
	if other.Replaced || other.Paper.Name != "Broschuere" {
		t.Errorf("%+v", other)
	}
	merged := do[Shelved](b, "keepPaper", map[string]any{"fileId": other.Paper.FileID, "paperId": is.ID})
	if !merged.Replaced || count(b, `paper WHERE id=?`, other.Paper.ID) != 0 {
		t.Errorf("a paper that was the next version of another is still there by itself: %+v", merged)
	}
}

// The step that is prepared has at hand what they asked for, and says what is not here.
func TestAnAnswerBringsThePapers(t *testing.T) {
	b := start(t, true)
	x := b.named("Korn & Kern")
	do[any](b, "prepareNext", map[string]any{"companyId": x.ID})
	b.settle()
	var in mailIn
	if err := json.Unmarshal(b.cards(x.ID)[0].Input, &in); err != nil {
		t.Fatal(err)
	}
	if len(in.FileIDs) != 1 || !slices.Equal(in.Missing, []string{"Datenblatt"}) {
		t.Errorf("%+v", in)
	}
	files, none := along([]Paper{{ID: 1, FileID: 7}, {ID: 2, FileID: 8}}, step{Papers: []int64{2, 99}, Missing: []string{" "}})
	if !slices.Equal(files, []int64{8}) || none != nil {
		t.Errorf("%v %v: a number on no list attaches nothing", files, none)
	}
}

func TestNameKey(t *testing.T) {
	our := []string{"morgenrot"}
	for _, same := range [][]string{
		{"Preisliste.pdf", "Preisliste_2026.pdf", "2027-01 Preisliste Morgenrot v3 final.pdf", "PREISLISTE (2).pdf", "Preisliste Stand 01.02.2027.pdf", "Preisliste_Januar.pdf", "Neue Preisliste Q1-2027.pdf"},
		{"ISO 9001 Zertifikat.pdf", "ISO-9001-Zertifikat 2027.pdf"},
		{"AGB.pdf", "AGB Morgenrot 2026.pdf"},
	} {
		for _, n := range same[1:] {
			if a, z := nameKey(same[0], our), nameKey(n, our); a != z || a == "" {
				t.Errorf("%q is %q, %q is %q", same[0], a, n, z)
			}
		}
	}
	if nameKey("ISO 9001 Zertifikat.pdf", our) == nameKey("ISO 14001 Zertifikat.pdf", our) {
		t.Error("two certificates are one")
	}
	for file, name := range map[string]string{"SEPA-Mandat 2027.pdf": "SEPA-Mandat", "unsere-Preisliste_v2.pdf": "Preisliste", "price-list.pdf": "Price list", "Liefer- und Zahlungsbedingungen.pdf": "Liefer- und Zahlungsbedingungen"} {
		if got := callIt(file, our); got != name {
			t.Errorf("%s is called %q", file, got)
		}
	}
	for name, one := range map[string]bool{"Angebot Kaffee.pdf": true, "Rechnung 4711.pdf": true, "Scan0001.pdf": true, "2027.pdf": true, "Logo.png": true, "Vertrag.docx": true, "Vertragsbedingungen.pdf": false, "Preisliste.xlsx": false, "Lieferbedingungen.pdf": false, "Sortenblatt.pdf": false} {
		if aboutOne(name, our) != one {
			t.Errorf("%s: about one customer or of no use: %v", name, !one)
		}
	}
}
