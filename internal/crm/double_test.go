package crm

import (
	"slices"
	"strings"
	"testing"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
)

func (b *bench) doublesOpen() []desk.Proposal {
	b.t.Helper()
	if err := b.double(b.t.Context(), none{}); err != nil {
		b.t.Fatal(err)
	}
	ids, err := store.All[int64](b.t.Context(), b.DB, `SELECT id FROM proposal WHERE state='open' AND kind='double'`)
	if err != nil {
		b.t.Fatal(err)
	}
	var out []desk.Proposal
	for _, id := range ids {
		out = append(out, do[desk.Proposal](b, "getProposal", map[string]any{"id": id}))
	}
	return out
}

func TestDoublesOneAtATimeAndNeverAgain(t *testing.T) {
	b := start(t, false)
	add := func(in map[string]any) int64 { return do[Company](b, "createCompany", in).ID }
	a := add(map[string]any{"name": "Müller Bau GmbH", "city": "Dresden", "website": "mueller-bau.example"})
	z := add(map[string]any{"name": "Mueller Bau", "city": "Dresden", "phone": "0351 555010"})
	add(map[string]any{"name": "Kanzlei Nord", "city": "Hamburg", "phone": "040 5550101"})
	add(map[string]any{"name": "Kanzlei Nord mbB", "city": "Hamburg", "phone": "040/5550101"})
	// These only look alike: two towns, two websites.
	add(map[string]any{"name": "Hotel Post", "city": "Ulm"})
	add(map[string]any{"name": "Hotel Post", "city": "Kiel"})
	add(map[string]any{"name": "Alpha Holz", "website": "alpha-holz.example"})
	add(map[string]any{"name": "Alpha Glas", "website": "alpha-glas.example"})
	do[Person](b, "createPerson", map[string]any{"companyId": a, "name": "Tim Kern", "mails": []string{"kern@mueller-bau.example"}})
	do[Person](b, "createPerson", map[string]any{"companyId": z, "name": "Tim Kern", "mobile": "0171 5550144"})

	first := b.doublesOpen()
	if len(first) != 1 || !strings.Contains(first[0].Title, "Kanzlei Nord") && !strings.Contains(first[0].Title, "Müller Bau") || first[0].Why == "" {
		t.Fatalf("%+v", first)
	}
	if again := b.doublesOpen(); len(again) != 1 || again[0].ID != first[0].ID {
		t.Fatalf("a second card came: %+v", again)
	}
	yes, no := 0, 0
	for range 5 {
		cards := b.doublesOpen()
		if len(cards) == 0 {
			break
		}
		if strings.Contains(cards[0].Title, "Müller") {
			do[any](b, "acceptProposal", map[string]any{"id": cards[0].ID})
			yes++
		} else {
			do[any](b, "declineProposal", map[string]any{"id": cards[0].ID})
			no++
		}
		b.settle()
	}
	if yes != 1 || no != 1 {
		t.Fatalf("%d yes, %d no", yes, no)
	}
	x := b.named("Müller Bau GmbH")
	if x.Phone != "0351 555010" || count(b, "company WHERE city='Dresden'") != 1 {
		t.Errorf("%+v", x)
	}
	if n := count(b, "person WHERE name='Tim Kern' AND mobile='0171 5550144'"); n != 1 || count(b, "person") != 1 {
		t.Error("their people were not put together")
	}
	b.undo("mergeCompanies")
	if count(b, "company WHERE city='Dresden'") != 2 || count(b, "person") != 2 {
		t.Error("undo did not take them apart")
	}
	if cards := b.doublesOpen(); len(cards) != 0 && strings.Contains(cards[0].Title, "Kanzlei") {
		t.Errorf("asked again after a no: %+v", cards)
	}
}

func TestANoStaysWhenTwoBecomeOne(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Kanzlei Nord"}).ID
	p := do[Person](b, "createPerson", map[string]any{"companyId": x, "name": "Ayla Demir", "mails": []string{"a@nord.example"}})
	q := do[Person](b, "createPerson", map[string]any{"companyId": x, "name": "A. Demir", "phone": "040 1234567"})
	do[Person](b, "noteConsent", map[string]any{"id": q.ID, "yes": false, "how": "am Telefon"})
	if p = do[Person](b, "mergePeople", map[string]any{"id": p.ID, "other": q.ID}); p.ObjectedAt == "" || p.Phone != "040 1234567" || len(p.Mails) != 1 || count(b, "person") != 1 {
		t.Errorf("%+v", p)
	}
}

func TestWhatGoesOutComesBack(t *testing.T) {
	b := start(t, false)
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": b.file("Kundenliste.csv", customers)})
	for _, by := range []string{"company", "person"} {
		s := do[table.Sheet](b, "exportCustomers", map[string]any{"by": by})
		no := slices.Index(s.Head, "Keine Werbung")
		marked := 0
		var csv strings.Builder
		csv.WriteString(strings.Join(s.Head, ";") + "\n")
		for _, r := range s.Rows {
			if r[no] != nil {
				marked++
			}
			for _, v := range r {
				if v != nil {
					csv.WriteString(strings.Trim(js(v), `"`))
				}
				csv.WriteByte(';')
			}
			csv.WriteByte('\n')
		}
		if marked != 2 {
			t.Errorf("%s: %d are marked as wanting no advertising", by, marked)
		}
		c := start(t, false)
		if p := do[Preview](c, "readContacts", map[string]any{"text": csv.String()}); p.Companies != 4 || p.Objections != 2 {
			t.Errorf("%s: %d companies and %d objections come back\n%s\n%+v", by, p.Companies, p.Objections, csv.String(), p.Files[0].Columns)
		}
	}
	if s := do[table.Sheet](b, "exportCustomers", map[string]any{"q": "Seeblick", "by": "person"}); len(s.Rows) != 2 {
		t.Errorf("%d rows for a search", len(s.Rows))
	}
	v := do[VCard](b, "getVCard", map[string]any{"id": do[People](b, "findPeople", map[string]any{"q": "Miriam"}).People[0].ID})
	if v.File != "Dr. Miriam Sommer, Seeblick Hotel GmbH & Co. KG.vcf" || !strings.Contains(v.Text, "N:Sommer;Miriam;;Dr.;\r\n") || !strings.Contains(v.Text, "TEL;TYPE=WORK,VOICE:0351/12 34-0\r\n") || strings.Contains(v.Text, "Preise") || !strings.HasPrefix(v.Code, "MECARD:N:Sommer,Miriam;TEL:+49351") || len(v.Code) > 106 {
		t.Errorf("%s\n%s", v.File, v.Text)
	}
	c := start(t, false)
	if p := do[Preview](c, "readContacts", map[string]any{"text": v.Text}); p.Companies != 1 || p.People != 1 || p.Examples[0].People[0].Name != "Dr. Miriam Sommer" || p.Examples[0].Zip != "01067" {
		t.Errorf("%+v", p)
	}
}

func TestAListLeavesNoTrace(t *testing.T) {
	b := start(t, false)
	id := b.file("Kundenliste.csv", customers)
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id})
	p := do[People](b, "findPeople", map[string]any{"q": "Miriam"}).People[0]
	do[any](b, "forgetPerson", map[string]any{"ref": ref("person", p.ID)})
	if _, err := b.Files.Get(t.Context(), id); err == nil {
		t.Error("they still stand in the file")
	}
	if n := count(b, "kit_change WHERE after LIKE '%Miriam%' OR before LIKE '%Miriam%'"); n != 0 {
		t.Errorf("they still stand in the log, %d times", n)
	}
}
