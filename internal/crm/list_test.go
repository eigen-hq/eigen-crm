package crm

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/who"
)

func (b *bench) file(name, text string) int64 {
	b.t.Helper()
	f, err := b.Files.Put(ida(b.t.Context(), who.Page), name, strings.NewReader(text))
	if err != nil {
		b.t.Fatal(err)
	}
	return f.ID
}

const customers = `Kundenliste Stand 03/2026;;;;;;;;;;;;
KdNr;Firma;Anrede;Ansprechpartner;Straße;PLZ;Ort;Telefon;E-Mail;Betreuer;Bemerkung;Rabatt;Keine Werbung
1001;Seeblick Hotel GmbH & Co. KG;Frau;Sommer, Dr. Miriam;Uferstr. 12a;01067;Dresden;0351/12 34-0;m.sommer@seeblick.example;Ida;12.03.2025: will neue Preise;5 %;
1001;Seeblick Hotel GmbH;Herr;Tim Wolf;;;;+49 (0)351 1234-15;wolf@seeblick.example;Ida;;;
1002;Fa. Müller Bau e.K.;;;Am Markt 3;1067;Dresden;0172 5550123;mueller-bau@gmx.de;Brandt;Ruft nie zurück, bitte keine Werbung;;
1003;Kanzlei Nord;Frau;Ayla Demir;Hauptstraße 5;20095;Hamburg;040 555010;demir@kanzlei-nord.example;Frau Schulz;;;x
;;Herr;Jan Peters;Birkenweg 1;20099;Hamburg;0171/5550199;jan.peters@web.de;;;;
1003;Kanzlei Nord;Frau;Ayla Demir;Hauptstraße 5;20095;Hamburg;040 555010;demir@kanzlei-nord.example;Frau Schulz;;;x
;;;;;;;;;;;;
Summe;5;;;;;;;;;;;`

func TestAListBecomesCustomers(t *testing.T) {
	b := start(t, false)
	id := b.file("Kundenliste 2026.csv", customers)
	p := do[Preview](b, "readContacts", map[string]any{"fileId": id})
	if p.Companies != 4 || p.Alone != 1 || p.People != 4 || p.Known != 0 || p.Objections != 2 || !p.Customers || p.Said == "" {
		t.Errorf("shown: %+v", p)
	}
	if count(b, "company") != 0 {
		t.Fatal("looking has changed something")
	}
	why := map[string]int{}
	for _, o := range p.Out {
		why[o.Code] = o.N
	}
	if why["double"] != 1 || why["total"] != 1 {
		t.Errorf("left out: %+v", p.Out)
	}
	if x := p.Examples[0]; x.Name != "Seeblick Hotel GmbH & Co. KG" || len(x.People) != 2 || x.People[0].Name != "Dr. Miriam Sommer" || x.Owner != "Ida Brandt" || x.Stage != Won {
		t.Errorf("first example: %+v", x)
	}
	if !slices.ContainsFunc(p.Hints, func(s string) bool { return strings.Contains(s, "Frau Schulz") }) {
		t.Errorf("a colleague nobody knows is not said: %v", p.Hints)
	}

	r := do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id})
	if r.Companies != 4 || r.People != 4 || r.Notes != 2 || r.Deals != 0 || r.Objections != 2 || r.Mail {
		t.Errorf("taken in: %+v", r)
	}
	x := b.named("Seeblick Hotel GmbH & Co. KG")
	if x.Domain != "seeblick.example" || x.Zip != "01067" || x.Phone != "0351/12 34-0" || x.Street != "Uferstr. 12a" || x.Owner != "ida" {
		t.Errorf("%+v", x)
	}
	if n := count(b, "fact WHERE company_id=? AND key='Rabatt' AND value='5 %'", x.ID); n != 1 {
		t.Error("what we have no field for is lost")
	}
	if n := count(b, "fact WHERE company_id=? AND key='Kundennummer' AND value='1001'", x.ID); n != 1 {
		t.Error("the customer number is lost")
	}
	if n := count(b, "moment WHERE company_id=? AND kind='note' AND at LIKE '2025-03-12%' AND text='will neue Preise'", x.ID); n != 1 {
		t.Error("the note is not in its place")
	}
	// A mailbox at a big provider is nobody's domain, and a dropped zero is back.
	if m := b.named("Müller Bau e.K."); m.Domain != "" || m.Zip != "01067" {
		t.Errorf("%+v", m)
	}
	// Whoever does not want advertising gets none.
	if n := count(b, "person WHERE objected_at<>''"); n != 2 {
		t.Errorf("%d objections", n)
	}
	if j := b.named("Jan Peters"); !j.Sole || j.City != "Hamburg" {
		t.Errorf("%+v", j)
	}
	if n := count(b, "deal WHERE stage='won' AND stage_at=''"); n != 4 {
		t.Errorf("%d are customers", n)
	}

	// The same list once more adds nothing.
	p = do[Preview](b, "readContacts", map[string]any{"fileId": id})
	if p.Companies != 0 || p.People != 0 || p.Known != 4 || p.Filled != 0 || p.Notes != 0 {
		t.Errorf("a second time: %+v", p)
	}
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id})
	if count(b, "company") != 4 || count(b, "person") != 5 || count(b, "moment") != 2 || count(b, "deal") != 4 {
		t.Error("a second time has doubled them")
	}
	b.undo("takeInContacts") // the second one changed nothing, so there is one to take back
	for _, table := range []string{"company", "person", "address", "deal", "moment", "fact"} {
		if n := count(b, table); n != 0 {
			t.Errorf("undo left %d in %s", n, table)
		}
	}
}

func TestWhatOneHasIsNotOverwritten(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Kanzlei Nord", "website": "kanzlei-nord.example", "phone": "040 111"})
	do[any](b, "createPerson", map[string]any{"companyId": x.ID, "name": "A. Demir", "mails": []string{"demir@kanzlei-nord.example"}, "role": "Partnerin"})
	id := b.file("Kunden.csv", customers)
	p := do[Preview](b, "readContacts", map[string]any{"fileId": id})
	if p.Known != 1 || p.Filled != 1 || len(p.Old) != 1 || p.Old[0].Known != "Kanzlei Nord" || len(p.Old[0].Fills) == 0 {
		t.Errorf("%+v", p.Old)
	}
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id})
	x = b.named("Kanzlei Nord")
	if x.Phone != "040 111" || x.Street != "Hauptstraße 5" || count(b, "person WHERE company_id=?", x.ID) != 1 {
		t.Errorf("%+v", x)
	}
	if n := count(b, "person WHERE name='A. Demir' AND role='Partnerin' AND phone='040 555010' AND objected_at<>''"); n != 1 {
		t.Error("the person did not get what was missing")
	}
}

func TestConsentNeedsItsProof(t *testing.T) {
	b := start(t, false)
	in := map[string]any{"text": "Firma;Ansprechpartner;E-Mail;Newsletter;Einwilligung am;Einwilligung über\n" +
		"Alpha Holz GmbH;Tim Kern;kern@alpha-holz.example;ja;;\n" +
		"Beta Glas GmbH;Lea Roth;roth@beta-glas.example;ja;14.02.2025;Messe Stuttgart, Formular\n" +
		"Gamma Stein GmbH;Uwe Hain;hain@gamma-stein.example;abgemeldet;;\n"}
	if p := do[Preview](b, "readContacts", in); p.Consents != 1 || p.Unproven != 1 || p.Objections != 1 {
		t.Errorf("%+v", p)
	}
	do[TakenIn](b, "takeInContacts", in)
	if n := count(b, "person WHERE consent_at<>''"); n != 1 {
		t.Errorf("%d consents", n)
	}
	if n := count(b, "person WHERE name='Lea Roth' AND consent_at LIKE '2025-02-14%' AND consent_how LIKE 'Messe Stuttgart%'"); n != 1 {
		t.Error("where it came from is lost")
	}
	if n := count(b, "person WHERE name='Uwe Hain' AND objected_at<>''"); n != 1 {
		t.Error("the objection is lost")
	}
	if n := count(b, "fact WHERE key='Newsletter' AND value='ja'"); n != 1 {
		t.Error("the yes without a proof is lost")
	}
}

func TestExportsOfOthers(t *testing.T) {
	for _, x := range []struct {
		name, text                              string
		companies, alone, people, deals, stayed int
	}{
		{"hubspot-crm-exports-all-deals.csv", `"Record ID","Deal Name","Deal Stage","Close Date","Deal owner","Amount","Associated Company","Associated Contact"
"9901","Neue Fenster","Closed Won","2025-11-20 10:00","Ida Brandt","12500.50","Haus am Park GmbH (123456789)","Miriam Sommer (m.sommer@haus-am-park.example)"
"9902","Wintergarten","Contract Sent","2027-02-01 10:00","Ida Brandt","48000","Haus am Park GmbH (123456789)","Miriam Sommer (m.sommer@haus-am-park.example)"
"9903","Tür","Closed Lost","2025-10-01 10:00","","900","Lindenhof KG (123456790)",""
`, 2, 0, 1, 3, 0},
		{"people-1234.csv", `Person - Name,Person - Label,Person - Organization,Person - Email - Work,Person - Email - Home,Person - Phone - Work,Person - Phone - Mobile,Person - Owner
Tim Wolf,,Wolf & Söhne OHG,wolf@wolf-soehne.example,,0711 5550100,0171 5550101,Ida Brandt
Ayla Demir,,Wolf & Söhne OHG,demir@wolf-soehne.example,,0711 5550100,,Ida Brandt
`, 1, 0, 2, 0, 0},
		{"contacts.csv", `First Name,Middle Name,Last Name,Phonetic First Name,Organization Name,Organization Title,Birthday,Notes,Labels,E-mail 1 - Label,E-mail 1 - Value,Phone 1 - Label,Phone 1 - Value,Address 1 - Formatted
Jette,,Albers,,Hafenkontor GmbH,Office,,,* myContacts,Work,jette@hafenkontor.example,Mobile,+49 171 5550172,"Am Kai 18
20457 Hamburg"
Oma,,,,,,1940-01-01,,* myContacts,,,Home,040 5550199,
Lars,,Holm,,,,,,* myContacts,,lars.holm@gmail.com,Mobile,0171 5550133,
Pia,,Kern,,Studio Kern,Inhaberin,,,* myContacts,Work,pia@studio-kern.example,Work,040 5550144,
`, 2, 0, 2, 0, 2},
		{"kontakte.CSV", `"Anrede","Vorname","Weitere Vornamen","Nachname","Suffix","Firma","Abteilung","Position","Straße geschäftlich","Ort geschäftlich","Region geschäftlich","Postleitzahl geschäftlich","Land/Region geschäftlich","Telefon geschäftlich","Mobiltelefon","E-Mail-Adresse","E-Mail-Typ","E-Mail: Angezeigter Name","Geburtstag","Notizen"
"Herr","Tim","","Wolf","","Wolf Metall GmbH","Einkauf","Leiter","Werkstr. 4","Ulm","","89073","Deutschland","0731 5550-12","","tim.wolf@wolf-metall.example","SMTP","Tim Wolf (tim.wolf@wolf-metall.example)","0.0.00",""
"Frau","Lea","","Roth","","Wolf Metall GmbH","","","","","","","","","","lea.roth@wolf-metall.example","SMTP","Lea Roth","0.0.00",""
`, 1, 0, 2, 0, 0},
		{"Kontakte.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nN:Sommer;Miriam;;Dr.;\r\nFN:Dr. Miriam Sommer\r\nORG:Praxis Sommer;\r\nTITLE:Inhaberin\r\nTEL;TYPE=WORK:0711 5550123\r\nTEL;TYPE=CELL:0171 5550124\r\nEMAIL:praxis@sommer.example\r\nADR;TYPE=WORK:;;Marktplatz 1;Stuttgart;;70173;Deutschland\r\nEND:VCARD\r\n", 1, 0, 1, 0, 0},
		// Some phones write only the whole name.
		{"Handy.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nN:Pohl;Merle;;;\r\nFN:Merle Pohl\r\nORG:Theater am Kanal\r\nTEL:0171 5550666\r\nEND:VCARD\r\nBEGIN:VCARD\r\nVERSION:3.0\r\nFN:Oma\r\nTEL:040 5550111\r\nEND:VCARD\r\nBEGIN:VCARD\r\nVERSION:4.0\r\nFN:Tim Wolf\r\nORG:Wolf Holzbau GmbH\r\nEMAIL:tim@wolf-holzbau.example\r\nEND:VCARD\r\nBEGIN:VCARD\r\nVERSION:3.0\r\nFN:Zahnarzt\r\nTEL:040 5550222\r\nEND:VCARD\r\n", 2, 0, 2, 0, 2},
		{"Contacts.csv", `Organisation;Kundennummer;Lieferantennummer;Anrede;Titel;Nachname;Vorname;Straße;PLZ;Ort;Land;Telefon;E-Mail
Bäckerei Kern;10001;;Frau;;Kern;Pia;Kirchgasse 2;89073;Ulm;Deutschland;0731 5550144;info@baeckerei-kern.example
;10002;;Herr;Dr.;Holm;Lars;Bergweg 9;89073;Ulm;Deutschland;0171 5550133;lars.holm@web.de
`, 2, 1, 2, 0, 0},
	} {
		b := start(t, false)
		p := do[Preview](b, "readContacts", map[string]any{"fileId": b.file(x.name, x.text)})
		out := 0
		for _, o := range p.Out {
			out += o.N
		}
		if p.Companies != x.companies || p.Alone != x.alone || p.People != x.people || p.Deals != x.deals || out != x.stayed {
			t.Errorf("%s: %d companies, %d alone, %d people, %d deals, %d stayed out\n%+v\n%+v", x.name, p.Companies, p.Alone, p.People, p.Deals, out, p.Examples, p.Out)
		}
		for _, c := range p.Columns {
			if c.Is == isKept {
				t.Errorf("%s: nobody knows what %s is", x.name, c.Name)
			}
		}
		do[TakenIn](b, "takeInContacts", map[string]any{"fileId": p.FileID})
		if n := count(b, "company"); n != x.companies {
			t.Errorf("%s: %d companies came in", x.name, n)
		}
	}
}

func TestThousandsAtOnce(t *testing.T) {
	b := start(t, false)
	var s strings.Builder
	s.WriteString("Firma;Vorname;Nachname;E-Mail;Telefon;Straße;PLZ;Ort;Notiz;Bestellt gern\n")
	for i := range 5000 {
		n := i / 2 // two people at each
		fmt.Fprintf(&s, "Werk %s %d GmbH;Tim;Muster%d;t%d@werk-%d.example;0711 555%04d;Hauptstr. %d;%05d;Stuttgart;Notiz %d;Ware %d\n", string(rune('A'+n%26)), n, i, i, n, n, n%200+1, 70000+n%900, i, i%7)
	}
	id := b.file("Kunden.csv", s.String())
	from := time.Now()
	p := do[Preview](b, "readContacts", map[string]any{"fileId": id})
	shown := time.Since(from)
	if p.Companies != 2500 || p.People != 5000 {
		t.Errorf("%d companies, %d people", p.Companies, p.People)
	}
	from = time.Now()
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id})
	in := time.Since(from)
	from = time.Now()
	if p = do[Preview](b, "readContacts", map[string]any{"fileId": id}); p.Known != 2500 || p.Filled != 0 {
		t.Errorf("%d known, %d filled", p.Known, p.Filled)
	}
	again := time.Since(from)
	from = time.Now()
	b.undo("takeInContacts")
	back := time.Since(from)
	t.Log(shown, in, again, back)
	if shown > 5*time.Second || again > 5*time.Second || in > 30*time.Second || back > 30*time.Second {
		t.Errorf("shown after %s, in after %s, again after %s, back after %s", shown, in, again, back)
	}
	if count(b, "company") != 0 {
		t.Error("one undo did not take all of it back")
	}
}

func TestACardBecomesAPerson(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Seeblick Hotel", "website": "seeblick.example"})
	in := map[string]any{"text": "Beste Grüße\n\nDr. Miriam Sommer\nEinkauf\nSeeblick Hotel GmbH\nUferstr. 12\n01067 Dresden\nTel. 0351 1234-15\nMobil 0171 5550199\nm.sommer@seeblick.example"}
	p := do[Preview](b, "readContacts", in)
	if !p.Card || p.Known != 1 || p.People != 1 || len(p.Entries) != 1 || p.Entries[0].Mobile != "0171 5550199" {
		t.Errorf("%+v", p)
	}
	r := do[TakenIn](b, "takeInContacts", map[string]any{"entries": p.Entries})
	if r.CompanyID != x.ID || r.PersonID == 0 || r.Companies != 0 {
		t.Errorf("%+v", r)
	}
	if n := count(b, "person WHERE company_id=? AND name='Dr. Miriam Sommer' AND role='Einkauf' AND mobile='0171 5550199'", x.ID); n != 1 {
		t.Error("she is not there")
	}
	// Nothing in it that would be somebody.
	if code := refused(b, "readContacts", map[string]any{"text": "Können wir morgen sprechen? Ich bin bis vier im Büro."}); code != "no-list" {
		t.Error(code)
	}
}
