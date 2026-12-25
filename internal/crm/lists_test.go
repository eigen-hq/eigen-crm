package crm

import (
	"strings"
	"testing"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// Bookkeeping has a second line for a name, and one address for the company rather than for somebody there.
func TestABookkeepersList(t *testing.T) {
	b := start(t, false)
	id := b.file("Debitoren.csv", `Kundennummer;Name 1;Name 2;Strasse;PLZ;Ort;Telefon;E-Mail
90001;Nordhessen Bau GmbH;Einkauf;Hafenstr. 1;34125;Kassel;0561 700011;einkauf@nordhessen-bau.example
90002;Kanzlei Vogt & Partner;z. Hd. Frau Sommer;Ring 4;34117;Kassel;0561 700012;sommer@vogt-partner.example
90003;Sportverein Sandershausen;Abt. Handball;Am Platz 9;34266;Niestetal;0561 700013;handball@sv-sandershausen.example
90004;Erste Nordhessische Beteiligungs;GmbH & Co. KG;Am Platz 11;34266;Niestetal;0561 700014;
90005;Holzbau Voss;Renate Voss;Am Platz 12;34266;Niestetal;0561 700015;voss@holzbau-voss.example`)
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": id})
	for q, why := range map[string]string{
		"company WHERE name IN ('Nordhessen Bau GmbH','Kanzlei Vogt & Partner','Sportverein Sandershausen','Erste Nordhessische Beteiligungs GmbH & Co. KG','Holzbau Voss')": "5 names",
		"person WHERE name IN ('Frau Sommer','Renate Voss')":                                                  "2 who is meant",
		"fact WHERE key='Zusatz' AND value IN ('Einkauf','Abt. Handball')":                                    "2 what else stood there",
		"address a JOIN person p ON p.id=a.person_id WHERE a.mail LIKE 'handball@%' AND p.name LIKE 'Sport%'": "1 an address without a name",
		"fact WHERE key='Mail'": "0 an address one cannot write to",
	} {
		if n := count(b, q); n != int(why[0]-'0') {
			t.Errorf("%s: %d", why, n)
		}
	}
	// Nobody is greeted by the name of their company, and their first mail says who they are.
	x := b.named("Sportverein Sandershausen")
	p := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]
	if k, err := b.mannerOf(ida(t.Context(), who.Page), p, x); err != nil || k.Hello != "Guten Tag," {
		t.Errorf("%+v %v", k, err)
	}
	if _, _, err := b.whoIs(ida(t.Context(), who.Page), mail.Who{Name: "Jörg Beck", Address: "handball@sv-sandershausen.example"}); err != nil {
		t.Fatal(err)
	}
	if n := count(b, "person WHERE name='Jörg Beck'"); n != 1 {
		t.Error("their mail says who they are, and they are still nobody")
	}
}

// Two with one website are one customer only where nothing speaks against it.
func TestOneWebsiteTwoCustomers(t *testing.T) {
	b := start(t, false)
	list := `Kundennummer;Firma;Ansprechpartner;Straße;PLZ;Ort;E-Mail
1;Autohaus Bremer Kassel;Eva Rot;Ring 1;34117;Kassel;rot@autohaus-bremer.example
2;Autohaus Bremer Fulda;Tim Blau;Weg 2;36037;Fulda;blau@autohaus-bremer.example
;Autohaus Bremer Kassel GmbH;Udo Grau;Ring 1;34117;Kassel;grau@autohaus-bremer.example`
	r := do[TakenIn](b, "takeInContacts", map[string]any{"fileId": b.file("Kunden.csv", list)})
	if r.Companies != 2 || r.People != 3 || count(b, "person p JOIN company c ON c.id=p.company_id WHERE c.name LIKE '%Kassel%'") != 2 {
		t.Errorf("%+v", r)
	}
	// The same list again finds each of them.
	if p := do[Preview](b, "readContacts", map[string]any{"fileId": b.file("Kunden.csv", list)}); p.Companies != 0 || p.Known != 2 {
		t.Errorf("again: %d new, %d known", p.Companies, p.Known)
	}
}

// Letters for a colleague are a guess, which is said; a name is what their list says, and stays.
func TestWhoLooksAfterThemInAList(t *testing.T) {
	b := start(t, false)
	id := b.file("Kunden.csv", "Firma;Ort;Betreuer\nHolz GmbH;Kassel;BA\nVoss GmbH;Kassel;Ben\n")
	in := map[string]any{"fileId": id}
	p := do[Preview](b, "readContacts", in)
	ben := p.Owners
	if len(ben) != 1 || !ben[0].Guess || ben[0].Name != "BA" || !strings.HasPrefix(ben[0].To, "Ben") {
		t.Fatalf("%+v", ben)
	}
	in["owners"] = []OwnerIn{{Name: "BA", To: "Ida Brandt"}}
	do[TakenIn](b, "takeInContacts", in)
	if x := b.named("Holz GmbH"); x.Owner != "ida" {
		t.Errorf("what somebody chose does not count: %s", x.Owner)
	}
	if n := count(b, `company WHERE name='Voss GmbH' AND owner='ben' AND fixed LIKE '%"owner"%'`); n != 1 {
		t.Error("a call by somebody else would take them over")
	}
}

// A plain list of customers says nothing about how deals go, and a history without its dates only that they were decided.
func TestAListTeachesNoChances(t *testing.T) {
	b := start(t, false)
	rows := "Firma;Ort\n"
	for i := range 30 {
		rows += "Kunde " + string(rune('A'+i%26)) + itoa(i) + " GmbH;Kassel\n"
	}
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": b.file("Kunden.csv", rows)})
	for _, k := range do[Outlook](b, "getOutlook", nil).Chances {
		if k.Learned || k.Of != 0 || k.Paced {
			t.Errorf("%+v", k)
		}
	}
	if o := do[Outlook](b, "getOutlook", nil); len(o.Sources) != 0 {
		t.Errorf("where they came from: %+v", o.Sources)
	}
}

// What had to stay because of something newer goes once that is gone.
func TestTheRestOfAnUndo(t *testing.T) {
	b := start(t, false)
	do[TakenIn](b, "takeInContacts", map[string]any{"fileId": b.file("Kunden.csv", "Firma;Ort\nHolz GmbH;Kassel\nVoss GmbH;Kassel\nRot GmbH;Kassel\n")})
	act := b.lastAct("takeInContacts")
	do[any](b, "addMoment", map[string]any{"companyId": b.named("Holz GmbH").ID, "kind": "note", "text": "Will neue Preise."})
	note := b.lastAct("addMoment")
	if u := do[store.Undone](b, "undo", map[string]any{"act": act}); len(u.Stays) != 1 || count(b, "company") != 1 {
		t.Fatalf("%+v", u)
	}
	left := func() bool {
		for _, e := range do[app.Acts](b, "listLog", map[string]any{"limit": 100}).Acts {
			if e.ID == act {
				return e.Left
			}
		}
		return false
	}
	if !left() {
		t.Error("the log does not say that some of it is still there")
	}
	if refused(b, "undo", map[string]any{"act": act}) == "" {
		t.Error("what holds it is still there")
	}
	do[any](b, "undo", map[string]any{"act": note})
	do[any](b, "undo", map[string]any{"act": act})
	if n := count(b, "company"); n != 0 || left() {
		t.Errorf("%d are left", n)
	}
	if refused(b, "undo", map[string]any{"act": act}) != "undone-already" {
		t.Error("nothing is left to take back")
	}
}
