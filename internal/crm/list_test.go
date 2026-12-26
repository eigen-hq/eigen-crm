package crm

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/store"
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
	if len(p.Owners) != 1 || p.Owners[0].Name != "Frau Schulz" || p.Owners[0].Companies != 1 || p.Owners[0].To != "Ida Brandt" {
		t.Errorf("who takes over from a colleague nobody knows is not said: %+v", p.Owners)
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
		for _, c := range p.Files[0].Columns {
			if c.Is == isKept {
				t.Errorf("%s: nobody knows what %s is", x.name, c.Name)
			}
		}
		do[TakenIn](b, "takeInContacts", map[string]any{"fileId": p.Files[0].FileID})
		if n := count(b, "company"); n != x.companies {
			t.Errorf("%s: %d companies came in", x.name, n)
		}
	}
}

// The history comes along from HubSpot in English and in German and from Pipedrive in German, whatever the
// order of the files, and without a model.
func TestHistoryInTwoLanguages(t *testing.T) {
	on := func(days int) string { return time.Now().AddDate(0, 0, days).Format(time.DateOnly) }
	for name, files := range map[string][]string{
		"HubSpot English": {
			`Record ID,Task Title,Task Status,Due Date,Assigned to,Associated Company` + "\n" + `501,Send the plan,Not started,` + on(4) + ` 09:00,Ida Brandt,Lindenhof KG`,
			`Record ID,Call Title,Call Notes,Activity Date,Activity assigned to,Associated Company` + "\n" + `401,Call with Mr Ruge,<p>Wants it in spring.</p>,` + on(-9) + ` 14:30,Ida Brandt,Lindenhof KG`,
			`Record ID,Deal Name,Deal Stage,Close Date,Create Date,Deal owner,Amount,Closed Lost Reason,Associated Company` + "\n" + `9901,Windows,Closed Won,` + on(-40) + ` 10:00,` + on(-90) + ` 10:00,Ida Brandt,12500,,Haus am Park GmbH` + "\n" + `9902,Doors,Closed Lost,` + on(-60) + ` 10:00,` + on(-95) + ` 10:00,Ida Brandt,900,Too expensive,Lindenhof KG`,
			`Record ID,Company name,Company owner,Create Date,Phone Number,Last Activity Date,City,Country/Region,Industry` + "\n" + `1,Haus am Park GmbH,Ida Brandt,2024-01-05 09:00,040 5550101,,Hamburg,Germany,Hotels` + "\n" + `2,Lindenhof KG,Ida Brandt,2024-01-05 09:00,040 5550102,,Kiel,Germany,`,
			`Record ID,First Name,Last Name,Email,Phone Number,Contact owner,Create Date,Associated Company` + "\n" + `11,Miriam,Sommer,m.sommer@haus-am-park.example,040 5550111,Ida Brandt,2024-01-05 09:00,Haus am Park GmbH` + "\n" + `12,Tammo,Ruge,ruge@lindenhof.example,040 5550112,Ida Brandt,2024-01-05 09:00,Lindenhof KG`,
			`Record ID,Note body,Activity date,Activity assigned to,Associated Company` + "\n" + `301,<div>Has three houses.</div>,` + on(-20) + ` 11:00,Ida Brandt,Haus am Park GmbH`,
		},
		"HubSpot Deutsch": {
			`Datensatz-ID,Aufgabentitel,Aufgabenstatus,Fälligkeitsdatum,Zugewiesen an,Associated Company` + "\n" + `501,Plan schicken,Nicht begonnen,` + on(4) + ` 09:00,Ida Brandt,Lindenhof KG`,
			`Datensatz-ID,Anruftitel,Anrufnotizen,Aktivitätsdatum,Aktivität zugewiesen an,Associated Company` + "\n" + `401,Anruf bei Herrn Ruge,<p>Will es im Frühjahr.</p>,` + on(-9) + ` 14:30,Ida Brandt,Lindenhof KG`,
			`Datensatz-ID,Deal-Name,Deal-Phase,Abschlussdatum,Erstellungsdatum,Für Deal zuständiger Mitarbeiter,Betrag,Grund für verlorenen Abschluss,Associated Company` + "\n" + `9901,Fenster,Abgeschlossen und gewonnen,` + on(-40) + ` 10:00,` + on(-90) + ` 10:00,Ida Brandt,12500,,Haus am Park GmbH` + "\n" + `9902,Türen,Abgeschlossen und verloren,` + on(-60) + ` 10:00,` + on(-95) + ` 10:00,Ida Brandt,900,Zu teuer,Lindenhof KG`,
			`Datensatz-ID,Unternehmensname,Für Unternehmen zuständiger Mitarbeiter,Erstellungsdatum,Telefonnummer,Datum der letzten Aktivität,Stadt,Land/Region,Branche` + "\n" + `1,Haus am Park GmbH,Ida Brandt,2024-01-05 09:00,040 5550101,,Hamburg,Germany,Hotels` + "\n" + `2,Lindenhof KG,Ida Brandt,2024-01-05 09:00,040 5550102,,Kiel,Germany,`,
			`Datensatz-ID,Vorname,Nachname,E-Mail,Telefonnummer,Für Kontakt zuständiger Mitarbeiter,Erstellungsdatum,Associated Company` + "\n" + `11,Miriam,Sommer,m.sommer@haus-am-park.example,040 5550111,Ida Brandt,2024-01-05 09:00,Haus am Park GmbH` + "\n" + `12,Tammo,Ruge,ruge@lindenhof.example,040 5550112,Ida Brandt,2024-01-05 09:00,Lindenhof KG`,
			`Datensatz-ID,Notiztext,Aktivitätsdatum,Aktivität zugewiesen an,Associated Company` + "\n" + `301,<div>Hat drei Häuser.</div>,` + on(-20) + ` 11:00,Ida Brandt,Haus am Park GmbH`,
		},
		"Pipedrive Deutsch": {
			`Aktivität - Betreff,Aktivität - Typ,Aktivität - Fälligkeitsdatum,Aktivität - Erledigt,Aktivität - Notiz,Aktivität - Organisation,Aktivität - Kontaktperson,Aktivität - Zugewiesen an Nutzer` + "\n" + `Plan schicken,Aufgabe,` + on(4) + `,Zu erledigen,,Lindenhof KG,Tammo Ruge,Ida Brandt` + "\n" + `Anruf,Anruf,` + on(-9) + `,Erledigt,Will es im Frühjahr.,Lindenhof KG,Tammo Ruge,Ida Brandt`,
			`Deal - ID,Deal - Titel,Deal - Besitzer,Deal - Wert,Deal - Währung,Deal - Organisation,Deal - Kontaktperson,Deal - Phase,Deal - Status,Deal - Deal erstellt,Deal - Gewonnen am,Deal - Verloren am,Deal - Verlustgrund` + "\n" + `1,Fenster,Ida Brandt,12500,EUR,Haus am Park GmbH,Miriam Sommer,Angebot,Gewonnen,` + on(-90) + `,` + on(-40) + `,,` + "\n" + `2,Türen,Ida Brandt,900,EUR,Lindenhof KG,Tammo Ruge,Angebot,Verloren,` + on(-95) + `,,` + on(-60) + `,Zu teuer`,
			`Notiz - Inhalt,Notiz - Organisation,Notiz - Kontaktperson,Notiz - Hinzugefügt am,Notiz - Nutzer` + "\n" + `<p>Hat drei Häuser.</p>,Haus am Park GmbH,Miriam Sommer,` + on(-20) + ` 11:00:00,Ida Brandt`,
			`Organisation - Name,Organisation - Besitzer,Organisation - Adresse,Organisation - Offene Deals` + "\n" + `Haus am Park GmbH,Ida Brandt,"Parkallee 1, 20144 Hamburg, Deutschland",0` + "\n" + `Lindenhof KG,Ida Brandt,"Lindenweg 2, 24103 Kiel, Deutschland",0`,
			`Person - Name,Person - Organisation,Person - E-Mail - Arbeit,Person - Telefon - Arbeit,Person - Besitzer` + "\n" + `Miriam Sommer,Haus am Park GmbH,m.sommer@haus-am-park.example,040 5550111,Ida Brandt` + "\n" + `Tammo Ruge,Lindenhof KG,ruge@lindenhof.example,040 5550112,Ida Brandt`,
		},
	} {
		b := start(t, false)
		var in []map[string]any
		for i, text := range files {
			in = append(in, map[string]any{"fileId": b.file(fmt.Sprintf("export-%d.csv", i), text+"\n")})
		}
		p := do[Preview](b, "readContacts", map[string]any{"files": in})
		for _, f := range p.Files {
			for _, c := range f.Columns {
				if c.Is == isKept {
					t.Errorf("%s, %s: nobody knows what %s is", name, f.About, c.Name)
				}
			}
		}
		if !strings.HasPrefix(name, p.From) || p.From == "" || p.Companies != 2 || p.Alone != 0 || p.People != 2 || p.Deals != 2 || p.Notes != 1 || p.Past != 1 || p.Todo != 1 || len(p.Out) != 0 {
			t.Errorf("%s, taken for %q: %d companies, %d alone, %d people, %d deals, %d notes, %d past, %d to do, out %+v", name, p.From, p.Companies, p.Alone, p.People, p.Deals, p.Notes, p.Past, p.Todo, p.Out)
		}
		r := do[TakenIn](b, "takeInContacts", map[string]any{"files": in})
		if r.Sums == nil || r.Sums.Won != (Sum{1, 1250000}) || r.Sums.Lost != (Sum{1, 90000}) {
			t.Errorf("%s: the sums are %+v", name, r.Sums)
		}
		for q, why := range map[string]string{
			"deal WHERE stage='won' AND stage_at LIKE '" + on(-40) + "%'":                                                                         "won on its day",
			"deal WHERE stage='lost' AND reason IN ('Zu teuer','Too expensive') AND stage_at LIKE '" + on(-60) + "%'":                             "lost on its day, and why",
			"moment WHERE kind='call' AND at LIKE '" + on(-9) + "%' AND text NOT LIKE '%<%'":                                                      "a call on its day",
			"moment WHERE kind='note' AND at LIKE '" + on(-20) + "%' AND text NOT LIKE '%<%'":                                                     "a note on its day",
			"promise p JOIN company c ON c.id=p.company_id WHERE c.name='Lindenhof KG' AND p.state='open' AND p.due='" + on(4) + "' AND p.ours=1": "what is still to be done",
		} {
			if n := count(b, q); n != 1 {
				t.Errorf("%s, %s: %d", name, why, n)
			}
		}
	}
}

// Of the contacts on a phone those come in whose entry speaks of work, and whoever somebody ticks.
func TestAPhonesContacts(t *testing.T) {
	card := func(name, more string) string {
		return "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:" + name + "\r\nTEL;TYPE=CELL:0171 55501" + itoa(10+len(name)) + "\r\n" + more + "END:VCARD\r\n"
	}
	b := start(t, false)
	id := b.file("Kontakte.vcf", card("Petra Lackner Treppe", "")+card("Mama", "")+card("Hausverwaltung Reiter", "")+card("Pizzeria Roma", "")+card("Gabi Obermüller", ""))
	p := do[Preview](b, "readContacts", map[string]any{"fileId": id})
	in := map[string]int{}
	for _, x := range p.Private {
		in[x.Name] = x.Line
		if x.In != (x.Name == "Petra Lackner") {
			t.Errorf("%+v", x)
		}
	}
	if p.Companies != 2 || p.Alone != 1 || len(p.Private) != 4 {
		t.Fatalf("%+v", p)
	}
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id, "take": []int{in["Gabi Obermüller"]}, "skip": []int{in["Petra Lackner"]}})
	if n := count(b, "company WHERE name IN ('Gabi Obermüller','Hausverwaltung Reiter')"); n != 2 || count(b, "company") != 2 {
		t.Errorf("%d came in, %d of those ticked", count(b, "company"), n)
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

// joiner is a craftsman's list the way it has grown: a title, sections, a second half of the address
// without a name above it, a running number, and whatever fits into a cell.
const joiner = `Kunden Schreinerei Hartl;;;;;;;;
;;;;;;;;
Nr;Kunde;Anschrift;;Tel.;E-Mail;KZ;was gemacht;Bem.
PRIVAT;;;;;;;;
1;Huber Hans u. Gabi;Am Anger 4;83022 Rosenheim;08031 14452 / 0171 4456712;hansgabi.huber@t-online.de;P;Küche Eiche 2023;Schublade klemmt, hinfahren!
2;Fam. Größl;Bergstr. 38;83059 Kolbermoor;0160-5551234 (abends);;P;Treppe Esche;zahlt immer pünktlich
3;Dr. Weiß, Annemarie;Kaiserstr. 3 a;83064 Raubling;0171/2233445;a.weiss@gmx.de;P;Bücherregal;
4;Müller Josef;Innstr. 9;83022 Rosenheim;siehe Zettel;;P;Angebot Küche - nix geworden;
5;Fam. Größl;Äuß. Münchner Str. 40;83043 Bad Aibling;08061 9921;;P;Balkon; keine Werbung mehr schicken!
FIRMEN;;;;;;;;
6;Gasthof zur Post, Hr. Obermeier;Marktplatz 1;83064 Raubling;08035 2210;info@post-raubling.example;G;Theke 2024;Rechn. an Steuerberater
7;Zahnarztpraxis Dr. Kößler;Salinstr. 2;83022 Rosenheim;08031 5544-0;;G;Empfang;
;Summe: 7 Kunden;;;;;;;`

// A list that knows only the year since when somebody is a customer is read, and the page says how.
func TestCustomerSinceAYear(t *testing.T) {
	b := start(t, false)
	in := map[string]any{"fileId": b.file("Kunden.csv", "Firma;Mail;Kunde seit\nHotel Seeblick;info@seeblick.example;2021\nMetzgerei Voss;voss@voss.example;12.3.2024\n")}
	if p := do[Preview](b, "readContacts", in); p.UnreadN != 0 || !strings.Contains(strings.Join(p.Hints, "|"), "2021") {
		t.Errorf("shown: %+v", p)
	}
	do[TakenIn](b, "takeInContacts", in)
	if n := count(b, "deal d JOIN company c ON c.id=d.company_id WHERE c.name='Hotel Seeblick' AND d.stage='won' AND d.stage_at LIKE '2021-01-01%'"); n != 1 {
		t.Error("the year did not arrive")
	}
}

func TestACraftsmansList(t *testing.T) {
	b := start(t, false)
	in := map[string]any{"fileId": b.file("Kunden 2026.csv", joiner)}
	p := do[Preview](b, "readContacts", in)
	if p.Companies != 7 || p.Alone != 5 || p.Known != 0 || p.Objections != 1 || p.UnreadN != 1 || p.Unread[0].Said != "siehe Zettel" || p.Unread[0].Name != "Josef Müller" {
		t.Errorf("shown: %+v", p)
	}
	if len(p.Hints) != 1 || !strings.Contains(p.Hints[0], "Größl") {
		t.Errorf("two of the same name, and nobody is told: %v", p.Hints)
	}
	r := do[TakenIn](b, "takeInContacts", in)
	if r.Companies != 7 || r.Alone != 5 || r.Reading != 3 || len(r.Needs) != 1 || r.Needs[0].Of[0].Name != "Josef Müller" {
		t.Errorf("taken in: %+v", r)
	}
	for q, why := range map[string]string{
		"company WHERE name='Hans und Gabi Huber' AND sole=1 AND street='Am Anger 4' AND zip='83022' AND city='Rosenheim'": "a couple",
		"person WHERE name='Hans Huber' AND phone='08031 14452' AND mobile='0171 4456712'":                                 "two numbers in one cell",
		"person WHERE name='Dr. Annemarie Weiß' AND phone='' AND mobile='0171/2233445'":                                    "a mobile in the column of the phone",
		"company WHERE name='Familie Größl' AND city='Bad Aibling'":                                                        "the second family of that name",
		"company WHERE name='Gasthof zur Post' AND sole=0":                                                                 "an inn and who runs it",
		"company WHERE name='Zahnarztpraxis Dr. Kößler' AND sole=0 AND phone='08031 5544-0'":                               "a practice is no person",
		"person p JOIN company c ON c.id=p.company_id WHERE c.city='Bad Aibling' AND objected_at<>''":                      "a no to advertising, in whatever column",
	} {
		if n := count(b, q); n != 1 {
			t.Errorf("%s: %d", why, n)
		}
	}
	if n := count(b, "deal WHERE stage='won'"); n != 6 {
		t.Errorf("%d are customers: an offer that came to nothing makes none", n)
	}
	// What still has to be done lies there as a step, and is gone when it is done.
	b.settle()
	x := b.named("Hans und Gabi Huber")
	cards := b.cards(x.ID)
	if len(cards) != 1 || !strings.Contains(cards[0].Title, "Schublade klemmt") {
		t.Fatalf("%+v", cards)
	}
	do[any](b, "acceptProposal", map[string]any{"id": cards[0].ID})
	b.settle()
	if n := count(b, "promise WHERE company_id=? AND state='open'", x.ID); n != 0 || len(b.cards(x.ID)) != 0 {
		t.Error("it is done, and is asked for again")
	}
	// Taken back, the list goes with what was read out of it. Who somebody has worked on since stays, by name.
	u := do[store.Undone](b, "undo", map[string]any{"act": b.lastAct("takeInContacts")})
	if n := count(b, "company"); n != 1 || len(u.Stays) != 1 || u.Stays[0] != x.Name || count(b, "person WHERE company_id=?", x.ID) != 2 {
		t.Errorf("%d are left, told: %+v", n, u)
	}
	if n := count(b, "proposal WHERE state='open' AND ref LIKE 'company/%' AND ref<>?", ref("company", x.ID)); n != 0 {
		t.Errorf("%d steps wait about customers who are gone", n)
	}
	do[any](b, "undo", map[string]any{"act": u.Act})
	if n := count(b, "company"); n != 7 {
		t.Errorf("here again are only %d", n)
	}
}

// abroad is what somebody drops who comes from Pipedrive: all files at once, in the order the folder has them.
func (b *bench) abroad(change func(name, text string) string) (files []map[string]any) {
	b.t.Helper()
	on := func(days int) string { return time.Now().AddDate(0, 0, days).Format(time.DateOnly) }
	for _, f := range []struct{ name, text string }{
		{"activities.csv", `Activity - ID,Activity - Subject,Activity - Type,Activity - Due date,Activity - Deal,Activity - Organization,Activity - Contact person,Activity - Done,Activity - Note,Activity - Assigned to user
1,Anruf Renate Gosch,call,` + on(-40) + `,Ehlers Wartung,Ehlers Metall KG,Renate Gosch,Done,Will es intern klären.,Ida Brandt
2,Termin vor Ort,meeting,` + on(-20) + `,Quast Einführung,,,Done,,Sabine Rothe
3,Angebot nachfassen,task,` + on(5) + `,Ehlers Einführung,Ehlers Metall KG,Renate Gosch,To do,,Ida Brandt
4,Weihnachtskarte,task,` + on(-400) + `,,Ehlers Metall KG,,To do,,Ida Brandt
`}, {"deals.csv", `Deal - ID,Deal - Title,Deal - Owner,Deal - Value,Deal - Currency of Value,Deal - Organization,Deal - Contact person,Deal - Stage,Deal - Status,Deal - Deal created,Deal - Last stage change,Deal - Last activity date,Deal - Won time,Deal - Lost time,Deal - Lost reason,Deal - Expected close date,Deal - Vertragsende,Deal - Kündigungsfrist
11,Ehlers Wartung,Ida Brandt,2400,EUR,Ehlers Metall KG,Renate Gosch,Angebot gesendet,Won,` + on(-500) + ` 10:15:00,,,` + on(-300) + ` 10:15:00,,,,` + on(100) + `,3 Monate
12,Ehlers Einführung,Ida Brandt,18000,EUR,Ehlers Metall KG,Renate Gosch,Angebot gesendet,Open,` + on(-90) + ` 10:15:00,` + on(-12) + ` 09:00:00,` + on(-2) + `,,,,` + on(20) + `,,
13,Quast Einführung,Sabine Rothe,900,EUR,Quast Pflege AG,Carla Otto,Qualifiziert,Lost,` + on(-200) + ` 10:15:00,,,,` + on(-150) + ` 10:15:00,Wettbewerber,,,
14,Quast Einführung,Sabine Rothe,900,EUR,Quast Pflege AG,Carla Otto,Qualifiziert,Open,` + on(-60) + ` 10:15:00,,` + on(-33) + `,,,,,,
15,Vergessenes,Ida Brandt,500,EUR,,,Qualifiziert,Open,` + on(-60) + ` 10:15:00,,,,,,,,
`}, {"notes.csv", `Note - ID,Note - Content,Note - Organization,Note - Contact person,Note - Add time,Note - User
0,<p>Hat drei Standorte.</p><p>Bitte nicht vor 9 Uhr anrufen.</p>,Quast Pflege AG,Carla Otto,` + on(-30) + ` 10:15:00,Sabine Rothe
`}, {"organizations.csv", `Organization - ID,Organization - Name,Organization - Owner,Organization - Address,Organization - Open deals,Organization - Organization created,Organization - Website,Organization - Segment
1001,Ehlers Metall KG,Ida Brandt,"Detlefsstraße 47, 26122 Oldenburg, Deutschland",0,2024-03-01 09:00:00,https://www.ehlers-metall.example,A
1002,Quast Pflege AG,Sabine Rothe,"Ringstr. 9, 10115 Berlin, Deutschland",0,2024-03-01 09:00:00,https://www.quast-pflege.example,B
1003,Lührs Druck GmbH,Ben Arslan,"Weg 1, 20095 Hamburg, Deutschland",0,2024-03-01 09:00:00,,B
`}, {"people.csv", `Person - ID,Person - Name,Person - First name,Person - Last name,Person - Organization,Person - Email - Work,Person - Phone - Work,Person - Owner,Person - Marketing status
5000,Renate Gosch,Renate,Gosch,Ehlers Metall KG,gosch@ehlers-metall.example,0441 5550101,Ida Brandt,No consent
5001,Carla Otto,Carla,Otto,Quast Pflege AG,otto@quast-pflege.example,030 5550102,Sabine Rothe,No consent
`}, {"brief.csv", "x"}} {
		if change != nil {
			f.text = change(f.name, f.text)
		}
		files = append(files, map[string]any{"fileId": b.file(f.name, f.text)})
	}
	return files
}

func TestAWholeExportIsOneList(t *testing.T) {
	b := start(t, false)
	on := func(days int) string { return time.Now().AddDate(0, 0, days).Format(time.DateOnly) }
	in := map[string]any{"files": b.abroad(nil)}
	p := do[Preview](b, "readContacts", in)
	var about []string
	for _, f := range p.Files {
		about = append(about, string(f.About))
		if f.Fault == "" != (f.About != "") {
			t.Errorf("%+v", f)
		}
		for _, c := range f.Columns {
			if c.Is == isKept && c.Name != "Segment" {
				t.Errorf("%s: nobody knows what %s is", f.Name, c.Name)
			}
		}
	}
	if p.From != "Pipedrive" || strings.Join(about, " ") != "companies people deals activities notes " {
		t.Errorf("%s: %v", p.From, about)
	}
	if p.Companies != 3 || p.People != 2 || p.Deals != 4 || p.Notes != 1 || p.Past != 3 || p.Todo != 1 || p.Objections != 0 {
		t.Errorf("shown: %+v", p)
	}
	if p.Per == nil || p.Per.Per != perName || p.Per.Yearly != 1 || p.Per.Once != 4 {
		t.Errorf("what the amounts are per is not asked: %+v", p.Per)
	}
	if len(p.Owners) != 1 || p.Owners[0].Name != "Sabine Rothe" || p.Owners[0].To != toAll || len(p.Owners[0].Over) != 2 {
		t.Errorf("who takes over is not asked: %+v", p.Owners)
	}
	r := do[TakenIn](b, "takeInContacts", in)
	if r.Sums == nil || r.Sums.Won != (Sum{1, 240000}) || r.Sums.Lost != (Sum{1, 90000}) || r.Sums.Open != (Sum{2, 1890000}) || !strings.HasPrefix(r.Compared, "1 Geschäft über 500 Euro blieb draußen") {
		t.Errorf("the sums: %+v %s", r.Sums, r.Compared)
	}
	if len(r.Needs) != 1 || r.Needs[0].N != 1 || r.Needs[0].Of[0].Name != "Ehlers Metall KG" {
		t.Errorf("a contract that ends is not told: %+v", r.Needs)
	}
	for q, why := range map[string]string{
		"deal WHERE title='Ehlers Wartung' AND stage='won' AND per='year' AND amount=240000 AND ext='pipedrive:11'":                                  "the won one",
		"deal d JOIN x_step s ON s.deal_id=d.id WHERE d.title='Ehlers Wartung' AND s.at='' AND s.stage='offer'":                                      "how far it had got",
		"deal WHERE title='Quast Einführung' AND stage='lost' AND reason='Wettbewerber' AND stage_at LIKE '" + on(-150) + "%'":                       "why and when it was lost",
		"deal WHERE title='Ehlers Einführung' AND stage='offer' AND per='once' AND stage_at LIKE '" + on(-12) + "%' AND close_on='" + on(20) + "'":   "since when it is at its stage",
		"deal WHERE title='Quast Einführung' AND stage='contacted' AND stage_at LIKE '" + on(-33) + "%'":                                             "without a change of stage the last activity",
		"moment m JOIN company c ON c.id=m.company_id WHERE m.kind='call' AND m.dir='us' AND m.at LIKE '" + on(-40) + "%' AND c.name LIKE 'Ehlers%'": "a call on its day",
		"moment m JOIN company c ON c.id=m.company_id WHERE m.kind='meeting' AND m.title='Termin vor Ort (Sabine Rothe)' AND c.name LIKE 'Quast%'":   "a meeting that names only its deal",
		"moment WHERE kind='note' AND text='Hat drei Standorte.' || char(10) || 'Bitte nicht vor 9 Uhr anrufen.'":                                    "a note without the marks of a page",
		"promise WHERE ours AND text='Angebot nachfassen' AND due='" + on(5) + "' AND owner='ida' AND state='open'":                                  "what is still to be done",
		"company WHERE name='Quast Pflege AG' AND owner IN ('ida','ben')":                                                                            "somebody takes over",
		"fact WHERE key='Früher betreut von' AND value='Sabine Rothe'":                                                                               "who it was before",
	} {
		if n := count(b, q); n != 1 {
			t.Errorf("%s: %d", why, n)
		}
	}
	if n := count(b, "fact WHERE key NOT IN ('Segment','Früher betreut von','Vertrag Ehlers Wartung')"); n != 0 {
		t.Errorf("%d facts out of a program's own bookkeeping", n)
	}

	// A month later the same files once more: only what has gone on, and nothing somebody changed here.
	moved := func(name, text string) string {
		text = strings.Replace(text, "Angebot gesendet,Open,", "Angebot gesendet,Won,", 1)
		text = strings.Replace(text, on(-2)+",,,,"+on(20), on(-2)+","+on(-1)+" 08:00:00,,,"+on(20), 1)
		text = strings.Replace(text, "15,Vergessenes", "16,Quast Einführung,Ida Brandt,900,EUR,Quast Pflege AG,Carla Otto,Qualifiziert,Open,,,,,,,,,\n15,Vergessenes", 1)
		text = strings.Replace(text, "14,Quast Einführung,Sabine Rothe,900,", "14,Quast Einführung,Sabine Rothe,1200,", 1)
		return strings.Replace(text, "Renate Gosch,To do", "Renate Gosch,Done", 1)
	}
	do[any](b, "updateDeal", map[string]any{"id": b.one(`SELECT id FROM deal WHERE ext='pipedrive:14'`), "amount": 77700})
	first := b.lastAct("takeInContacts")
	in = map[string]any{"files": b.abroad(moved)}
	if p = do[Preview](b, "readContacts", in); p.Companies != 0 || p.People != 0 || p.Deals != 1 || p.Moved != 1 || p.Notes != 0 || p.Past != 1 || p.Todo != 0 {
		t.Errorf("a newer export: %+v", p)
	}
	do[TakenIn](b, "takeInContacts", in)
	if n := count(b, "deal WHERE ext='pipedrive:12' AND stage='won' AND stage_at LIKE '"+on(-1)+"%'"); n != 1 {
		t.Error("a deal has gone on, and stands where it was")
	}
	if n := count(b, "deal WHERE ext='pipedrive:14' AND amount=77700"); n != 1 {
		t.Error("what somebody changed here was written over")
	}
	if n := count(b, "promise WHERE text='Angebot nachfassen' AND state='kept'"); n != 1 {
		t.Error("what is done there is still to be done here")
	}
	b.undo("takeInContacts")
	b.undo("updateDeal") // what somebody did there would hold it
	do[any](b, "undo", map[string]any{"act": first})
	for _, table := range []string{"company", "person", "address", "deal", "moment", "fact", "promise"} {
		if n := count(b, table); n != 0 {
			t.Errorf("undo left %d in %s", n, table)
		}
	}
}
