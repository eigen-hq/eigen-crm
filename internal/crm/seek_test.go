package crm

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
)

// town fills the CRM with people as they really are called.
func town(b *bench) map[string]int64 {
	b.t.Helper()
	at := map[string]int64{}
	add := func(name string, more map[string]any, people ...map[string]any) {
		more["name"] = name
		x := do[Company](b, "createCompany", more)
		at[name] = x.ID
		for _, p := range people {
			p["companyId"] = x.ID
			do[Person](b, "createPerson", p)
		}
	}
	add("Hotel Astra GmbH", map[string]any{"website": "hotel-astra.de", "city": "Hamburg", "zip": "22767", "industry": "Hotel", "street": "Bergstraße 5"}, map[string]any{"name": "Miriam Sommer", "role": "Einkauf", "mails": []string{"m.sommer@hotel-astra.de"}, "phone": "040 1234567"})
	add("Werft 9 Coworking", map[string]any{"city": "Hamburg", "zip": "22041", "industry": "Coworking"}, map[string]any{"name": "Jan Petersen"})
	add("Lotsenkoje", map[string]any{"city": "Kiel", "zip": "24103", "industry": "Hotel", "owner": "Ben"}, map[string]any{"name": "Dr. Kenji Sato"})
	add("Yıldırım Feinkost", map[string]any{"city": "Bad Homburg", "industry": "Handel", "owner": "nobody"}, map[string]any{"name": "Ayşe Yıldırım"})
	add("Tischlerei Obermüller", map[string]any{"city": "Lübeck", "zip": "23552", "industry": "Handwerk", "street": "Bergstr. 12"}, map[string]any{"name": "Schönauer Bernhard"}, map[string]any{"name": "Gabi Huber"})
	add("Kößler Bäckerei", map[string]any{"city": "Hamburg", "zip": "20095", "industry": "Bäckerei"}, map[string]any{"name": "Hans Moser"})
	return at
}

func TestSearchFindsWhoIsMeant(t *testing.T) {
	b := start(t, false)
	at := town(b)
	do[Done](b, "setFact", map[string]any{"companyId": at["Tischlerei Obermüller"], "key": "Organization - Sonderwunsch", "value": "Schublade mit Rahmen"})
	do[Moment](b, "addMoment", map[string]any{"companyId": at["Kößler Bäckerei"], "kind": "note", "text": "Will eine neue Vitrine für die Theke, wie bei Koessler in Kiel."})
	for q, want := range map[string]string{
		"Herr Petersen": "Werft 9 Coworking", "Frau Sommer": "Hotel Astra GmbH", "Petersen von der Werft": "Werft 9 Coworking", "Astra Hotel": "Hotel Astra GmbH",
		"Lotsenkoje Sato": "Lotsenkoje", "dr sato": "Lotsenkoje", "Lotsen Koje": "Lotsenkoje", "Yildirim": "Yıldırım Feinkost", "Handwerk": "Tischlerei Obermüller", "Handwerker": "Tischlerei Obermüller",
		"22767": "Hotel Astra GmbH", "22041": "Werft 9 Coworking", "23": "Tischlerei Obermüller", "Frau Huber": "Tischlerei Obermüller", "Bernhard Schönauer": "Tischlerei Obermüller", "obermueller": "Tischlerei Obermüller", "OBERMÜLLER": "Tischlerei Obermüller", "Obermuller": "Tischlerei Obermüller",
		"Kössler": "Kößler Bäckerei", "Koessler": "Kößler Bäckerei", "Schublade": "Tischlerei Obermüller", "Sonderwunsch Huber": "Tischlerei Obermüller", "hotel-astra.de": "Hotel Astra GmbH", "m.sommer@hotel-astra.de": "Hotel Astra GmbH", "Bergstr Hamburg": "Hotel Astra GmbH", "Bergstraße Lübeck": "Tischlerei Obermüller",
		"040 1234567": "Hotel Astra GmbH", "Astra GmbH & Co. KG": "Hotel Astra GmbH", "Fam. Moser": "Kößler Bäckerei", "Sommer (Einkauf)": "Hotel Astra GmbH", "M. Sommer": "Hotel Astra GmbH", "y": "Yıldırım Feinkost",
	} {
		if xs := do[Companies](b, "findCompanies", map[string]any{"q": q}); len(xs.Companies) != 1 || xs.Companies[0].Name != want || xs.Which != nil {
			t.Errorf("%q finds %v, not only %s", q, nameAll(xs.Companies), want)
		}
	}
	if xs := do[Companies](b, "findCompanies", map[string]any{"q": "Hotels"}); xs.Total != 2 {
		t.Errorf("Hotels are %v", nameAll(xs.Companies))
	}
	if xs := do[Companies](b, "findCompanies", map[string]any{"q": "Frau Sommer"}); xs.Companies[0].Hit != "Miriam Sommer" {
		t.Errorf("why it was found is not said: %q", xs.Companies[0].Hit)
	}
	// What was only said comes apart from what is known, also where one word is known and one was said.
	for _, q := range []string{"Vitrine Theke", "Kößler Vitrine"} {
		if xs := do[Companies](b, "findCompanies", map[string]any{"q": q}); xs.Total != 0 || len(xs.Said) != 1 || !strings.Contains(xs.Said[0].Text, "Vitrine") {
			t.Errorf("%s: %+v", q, xs)
		}
	}
	// Nobody is called that: who is it likely?
	for q, want := range map[string]string{"Kesler": "Kößler Bäckerei", "Hotel Astre Hamburk": "Hotel Astra GmbH", "Lotsenkoie": "Lotsenkoje", "Myriam Somer": "Hotel Astra GmbH", "Obermeiler": "Tischlerei Obermüller"} {
		if xs := do[Companies](b, "findCompanies", map[string]any{"q": q}); xs.Total != 0 || len(xs.Like) == 0 || xs.Like[0].Name != want {
			t.Errorf("%q comes close to %v, not %s", q, nameAll(xs.Like), want)
		}
	}
	do[Person](b, "createPerson", map[string]any{"companyId": at["Lotsenkoje"], "name": "Isa Reimers"})
	for _, q := range []string{"Zementwerk Quax", "Xyzzy", "Lade"} { // Lade is only inside of Schublade
		if xs := do[Companies](b, "findCompanies", map[string]any{"q": q}); xs.Total+len(xs.Like) > 0 {
			t.Errorf("anybody will do for %s: %v %v", q, nameAll(xs.Companies), nameAll(xs.Like))
		}
	}
	for q, want := range map[string]string{"Frau Sommer": "Miriam Sommer", "Sommer Astra": "Miriam Sommer", "Schönauer": "Schönauer Bernhard", "Huber Lübeck": "Gabi Huber", "Einkauf Hamburg": "Miriam Sommer", "m.sommer": "Miriam Sommer", "J. Petersen": "Jan Petersen"} {
		if ps := do[People](b, "findPeople", map[string]any{"q": q}); len(ps.People) != 1 || ps.People[0].Name != want {
			t.Errorf("%q is %+v, not %s", q, ps.People, want)
		}
	}
	if ps := do[People](b, "findPeople", map[string]any{"q": "Miriam Sommmer"}); len(ps.People) != 0 || len(ps.Like) != 1 {
		t.Errorf("a slip of the finger finds nobody: %+v", ps)
	}
	// What is deleted is not found any more.
	do[Done](b, "leaveOut", map[string]any{"companyId": "Lotsenkoje"})
	if xs := do[Companies](b, "findCompanies", map[string]any{"q": "Sato"}); xs.Total != 0 {
		t.Error("someone who was taken out is still found")
	}
	b.undo("leaveOut")
	if xs := do[Companies](b, "findCompanies", map[string]any{"q": "Sato"}); xs.Total != 1 {
		t.Error("someone who came back is not found")
	}
}

func nameAll(xs []Company) []string {
	var out []string
	for _, x := range xs {
		out = append(out, x.Name)
	}
	slices.Sort(out)
	return out
}

// Whatever a call is about may be named instead of numbered, but never guessed.
func TestACompanyByItsName(t *testing.T) {
	b := start(t, false)
	at := town(b)
	for _, said := range []string{"Hotel Astra", "Astra", "hotel-astra.de", "m.sommer@hotel-astra.de", "Miriam Sommer", "company/" + itoa(int(at["Hotel Astra GmbH"])), itoa(int(at["Hotel Astra GmbH"]))} {
		if w := do[Whole](b, "getCompany", map[string]any{"id": said}); w.Company.Name != "Hotel Astra GmbH" {
			t.Errorf("%s is %s", said, w.Company.Name)
		}
	}
	p := do[Promise](b, "addPromise", map[string]any{"companyId": "Lotsenkoje", "ours": true, "text": "Muster schicken", "due": "29.12.2026", "owner": "me"})
	if p.CompanyID != at["Lotsenkoje"] || p.Due != "2026-12-29" || p.Owner != "ida" {
		t.Errorf("%+v", p)
	}
	fails := func(in map[string]any, name string, says ...string) {
		t.Helper()
		_, err := op.Call[any](ida(t.Context(), who.Page), b.R, name, in)
		var f *fault.Fault
		if !errors.As(err, &f) {
			t.Fatalf("%v went through: %v", in, err)
		}
		for _, s := range says {
			if !strings.Contains(f.Says.De, s) {
				t.Errorf("%v: %q does not say %q", in, f.Says.De, s)
			}
		}
	}
	do[Company](b, "createCompany", map[string]any{"name": "Astra Reisen", "city": "Köln"})
	fails(map[string]any{"id": "Astra"}, "getCompany", "Hotel Astra GmbH, Hamburg", "Astra Reisen, Köln", "("+itoa(int(at["Hotel Astra GmbH"]))+")")
	fails(map[string]any{"id": "Lotsenkoye"}, "getCompany", "Ähnlich", "Lotsenkoje")
	fails(map[string]any{"id": "Handwerk"}, "getCompany", "gibt es hier nicht") // what somebody does is no name
	fails(map[string]any{"id": 999}, "getCompany", "999")
	fails(map[string]any{"companyId": "Astra Reisen", "owner": "Gregor"}, "handOver")
	do[Company](b, "mergeCompanies", map[string]any{"id": "Hotel Astra", "other": "Astra Reisen"})
	fails(map[string]any{"id": at["Kößler Bäckerei"] + 1}, "getCompany", "nicht mehr", "zusammengeführt", "Ida Brandt")
}

// The list, a message to many and the spreadsheet have to mean the same companies.
func TestOneSetForAll(t *testing.T) {
	b := start(t, false)
	at := town(b)
	now := time.Now().In(b.Config.Zone)
	won := func(name string, amount int, per string, days int) {
		do[Deal](b, "createDeal", map[string]any{"companyId": at[name], "stage": "won", "amount": amount, "per": per})
		if days > 0 {
			do[Moment](b, "addMoment", map[string]any{"companyId": at[name], "kind": "call", "at": now.AddDate(0, 0, -days).Format(time.DateOnly), "title": "Telefonat"})
		}
	}
	won("Hotel Astra GmbH", 110000, "month", 100)
	won("Werft 9 Coworking", 150000, "month", 3)
	won("Kößler Bäckerei", 20000, "month", 200)
	won("Lotsenkoje", 1300000, "year", 0)
	for _, n := range []string{"Hotel Astra GmbH", "Werft 9 Coworking", "Kößler Bäckerei"} {
		do[Done](b, "setFact", map[string]any{"companyId": at[n], "key": "Organization - Segment", "value": map[bool]string{true: "A", false: "B"}[n != "Kößler Bäckerei"]})
	}
	since := now.AddDate(0, -2, 0).Format(time.DateOnly)
	for _, x := range []struct {
		in   map[string]any
		want string
	}{
		{map[string]any{"only": "customers", "city": "Hamburg", "amountFrom": 1200000, "lastBefore": since}, "Hotel Astra GmbH"},
		{map[string]any{"amountFrom": 1200000}, "Hotel Astra GmbH, Lotsenkoje, Werft 9 Coworking"},
		{map[string]any{"amountTo": 1200000}, "Kößler Bäckerei"},
		{map[string]any{"lastAfter": since}, "Werft 9 Coworking"},
		{map[string]any{"only": "quiet"}, "Hotel Astra GmbH, Kößler Bäckerei"},
		{map[string]any{"industry": "Hotels"}, "Hotel Astra GmbH, Lotsenkoje"},
		{map[string]any{"city": "Kiel, Lübeck"}, "Lotsenkoje, Tischlerei Obermüller"},
		{map[string]any{"city": "22"}, "Hotel Astra GmbH, Werft 9 Coworking"},
		{map[string]any{"owner": "Ben"}, "Lotsenkoje"},
		{map[string]any{"owner": "nobody"}, "Yıldırım Feinkost"},
		{map[string]any{"details": []Detail{{"Segment", "A"}}}, "Hotel Astra GmbH, Werft 9 Coworking"},
		{map[string]any{"details": []Detail{{"Segment", ""}}, "q": "Bäckerei"}, "Kößler Bäckerei"},
		// The same as a sentence.
		{map[string]any{"q": "Alle Kunden in Hamburg über 1.000 € im Monat, mit denen seit 2 Monaten niemand gesprochen hat"}, "Hotel Astra GmbH"},
		{map[string]any{"q": "All customers in Hamburg above 1,000 € a month nobody has spoken to for two months"}, "Hotel Astra GmbH"},
		{map[string]any{"q": "customers in Hamburg above €1,000 a month"}, "Hotel Astra GmbH, Werft 9 Coworking"},
		{map[string]any{"q": "customers in Hamburg who pay at least 12k a year"}, "Hotel Astra GmbH, Werft 9 Coworking"},
		{map[string]any{"q": "Bens Kunden"}, "Lotsenkoje"},
		{map[string]any{"q": "Hotels, die Kunden sind"}, "Hotel Astra GmbH, Lotsenkoje"},
		{map[string]any{"q": "Kunden Segment A"}, "Hotel Astra GmbH, Werft 9 Coworking"},
		{map[string]any{"q": "Firmen in Bad Homburg ohne Betreuer"}, "Yıldırım Feinkost"},
		{map[string]any{"q": "Kunden, die seit 3 Monaten still sind"}, "Hotel Astra GmbH, Kößler Bäckerei"},
		{map[string]any{"q": "Kunden, mit denen wir in den letzten 2 Wochen gesprochen haben"}, "Werft 9 Coworking"},
		{map[string]any{"q": "meine Kunden unter 500 € im Monat"}, "Kößler Bäckerei"},
	} {
		xs := do[Companies](b, "findCompanies", x.in)
		if got := strings.Join(nameAll(xs.Companies), ", "); got != x.want {
			t.Errorf("%v is %s, not %s (%+v)", x.in, got, x.want, xs.Conditions)
		}
		sheet := do[table.Sheet](b, "exportCustomers", x.in)
		var rows []string
		for _, r := range sheet.Rows {
			rows = append(rows, r[0].(string))
		}
		slices.Sort(rows)
		if got := strings.Join(rows, ", "); got != x.want {
			t.Errorf("the table of %v is %s, not %s", x.in, got, x.want)
		}
		var in manyIn
		raw, _ := json.Marshal(x.in)
		_ = json.Unmarshal([]byte(strings.Replace(string(raw), `"q":`, `"text":`, 1)), &in)
		if in.Owner == "Ben" {
			in.Owner = "ben"
		}
		to, whom, err := b.whomOf(ida(t.Context(), who.Page), in)
		if got := strings.Join(nameAll(to), ", "); err != nil || got != x.want || whom == "" {
			t.Errorf("a message to %v goes to %s, not %s: %v", x.in, got, x.want, err)
		}
	}
	xs := do[Companies](b, "findCompanies", map[string]any{"q": "Kunden in Hamburg über 1.000 € im Monat, mit denen seit Oktober niemand gesprochen hat"})
	var says []string
	for _, s := range xs.Conditions {
		says = append(says, s.Says)
	}
	if got := strings.Join(says[:3], ", "); got != "Kunden, in Hamburg, ab 1.000 € im Monat" || !strings.HasPrefix(says[3], "kein Kontakt seit 1. Oktober ") {
		t.Errorf("it understood %v", says)
	}
	if xs := do[Companies](b, "findCompanies", map[string]any{"only": "customers", "lastBefore": since}); xs.Unknown != 1 {
		t.Errorf("that nobody knows of one is not said: %+v", xs)
	}
	// What nobody can mean is refused and not left out, which would be everyone.
	for _, in := range []map[string]any{{"only": "dormant"}, {"owner": "Gregor"}, {"lastBefore": "a while ago"}} {
		for _, name := range []string{"findCompanies", "exportCustomers", "prepareToMany"} {
			if name == "prepareToMany" {
				in["say"] = "Wir haben ab Montag neue Preise."
			}
			refused(b, name, in)
			delete(in, "say")
		}
	}
	// What no rule reads a model does, and only what is here counts of it.
	b.form = func(f map[string]bool, system, text string) any {
		if !f["noneSince"] {
			return nil
		}
		if !strings.Contains(system, "Lübeck") || !strings.Contains(system, "Segment: A; B") || !strings.Contains(system, "Ben Arslan") {
			t.Errorf("it does not know what there is: %s", system)
		}
		return map[string]any{"only": "best", "stage": "", "colleague": "Ben Arslan", "cities": []string{"Kiel", "Flensburg"}, "industries": []string{}, "amountFrom": 1000, "amountTo": 0, "noneSince": "", "spokenSince": "2999-01-01", "details": []Detail{{"segment", "b"}, {"segment", "Z"}}, "words": []string{"Küste", "Meerblick"}}
	}
	u := do[Understood](b, "understandSearch", map[string]any{"text": "Bens Leute an der Küste, die gut zahlen"})
	if w := u.Which; w.Only != "" || w.Owner != "ben" || w.City != "Kiel" || w.AmountFrom != 100000 || w.LastAfter != "" || w.Q != "Küste" || len(w.Details) != 1 || w.Details[0] != (Detail{"Segment", "B"}) || len(u.Conditions) != 5 {
		t.Errorf("%+v", u)
	}
	if f := do[Filters](b, "getFilters", nil); len(f.Details) != 1 || f.Details[0].Key != "Segment" || f.Details[0].N != 3 || f.Details[0].Values[0] != (Counted{"A", 2}) || f.Cities[0] != (Counted{"Hamburg", 3}) {
		t.Errorf("%+v", f)
	}
}

// Somebody new takes one step: the name says whether it is a company, and who one talks to is there with it.
func TestSomebodyNew(t *testing.T) {
	b := start(t, false)
	for _, c := range []struct {
		in           map[string]any
		name, person string
		sole         bool
		has          [4]string // street, zip, city, domain
	}{
		{map[string]any{"name": "Gesa Eichner", "phone": "0171 5550123", "mail": "gesa@gmx.de", "city": "Am Deich 4, 22767 Hamburg"}, "Gesa Eichner", "Gesa Eichner", true, [4]string{"Am Deich 4", "22767", "Hamburg", ""}},
		{map[string]any{"name": "Frau Dr. Stadler", "city": "Kiel"}, "Dr. Stadler", "Dr. Stadler", true, [4]string{"", "", "Kiel", ""}},
		{map[string]any{"name": "Tischlerei Holm", "mail": "Jan.Holm@tischlerei-holm.example", "city": "24103 Kiel"}, "Tischlerei Holm", "Jan Holm", false, [4]string{"", "24103", "Kiel", "tischlerei-holm.example"}},
		{map[string]any{"name": "Praxis am Markt", "mail": "info@praxis-markt.example"}, "Praxis am Markt", "Praxis am Markt", false, [4]string{"", "", "", "praxis-markt.example"}},
		{map[string]any{"name": "Werkhof Süd", "person": "Frau Ute Lang", "phone": "040 555"}, "Werkhof Süd", "Ute Lang", false, [4]string{}},
		{map[string]any{"name": "Lena Bruns", "mail": "hallo@bruns-foto.example"}, "Lena Bruns", "Lena Bruns", true, [4]string{"", "", "", "bruns-foto.example"}},
		// Whoever works at a company that is here belongs there.
		{map[string]any{"name": "Ole Matt", "mail": "o.matt@tischlerei-holm.example"}, "Tischlerei Holm", "Ole Matt", false, [4]string{"", "24103", "Kiel", "tischlerei-holm.example"}},
		{map[string]any{"name": "nordlicht.example"}, "nordlicht.example", "", false, [4]string{"", "", "", "nordlicht.example"}},
	} {
		x := do[Company](b, "createCompany", c.in)
		w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
		if x.Name != c.name || x.Sole != c.sole || [4]string{x.Street, x.Zip, x.City, x.Domain} != c.has || c.person == "" && len(w.People) != 0 || c.person != "" && !slices.ContainsFunc(w.People, func(p Person) bool { return p.Name == c.person }) {
			t.Errorf("%v became %+v with %+v", c.in, x, w.People)
		}
	}
	if x := b.named("Gesa Eichner"); x.Owner != "ida" {
		t.Errorf("whoever enters them looks after them: %q", x.Owner)
	}
	// A wrong guess is put right with one word, and then it is them one writes to.
	x := do[Company](b, "createCompany", map[string]any{"name": "Wohlers", "phone": "0171 5550124"})
	do[Company](b, "updateCompany", map[string]any{"id": x.ID, "sole": true})
	if w := do[Whole](b, "getCompany", map[string]any{"id": x.ID}); !w.Company.Sole || len(w.People) != 1 || w.People[0].Mobile == "" {
		t.Errorf("%+v", w.People)
	}
	if f := refused(b, "createCompany", map[string]any{"name": "Holm", "website": "tischlerei-holm.example"}); f != "company-exists" {
		t.Error(f)
	}
}

// What is special about us stands first at a company, and what was put in comes out again.
func TestOwnDetailsGoOutAgain(t *testing.T) {
	b := start(t, false)
	for i, n := range []string{"Astra", "Bork", "Cordes", "Dahl"} {
		id := b.row("company", store.Set{"name": n, "source": "mail", "at": store.Now()})
		p := b.row("person", store.Set{"company_id": id, "name": "Kim " + n, "at": store.Now()})
		if i < 3 {
			b.row("fact", store.Set{"company_id": id, "key": "Organization - Machines", "value": itoa(i + 2), "at": store.Now()})
		}
		b.row("fact", store.Set{"company_id": id, "key": "Bedarf " + n, "value": "20 kg", "quote": "Wir brauchen 20 Kilo.", "at": store.Now()})
		b.row("moment", store.Set{"company_id": id, "kind": "note", "dir": "none", "at": store.Now(), "title": "Notiz", "text": "Mag keinen Tee."})
		if n == "Astra" {
			b.row("person", store.Set{"company_id": id, "name": "Alt Weg", "left_on": b.day(-3), "at": store.Now()})
			b.row("fact", store.Set{"company_id": id, "person_id": p, "key": "Geburtstag", "value": "3. Mai", "at": store.Now()})
		}
	}
	w := do[Whole](b, "getCompany", map[string]any{"id": "Astra"})
	if f := w.Facts[0]; f.Key != "Machines" || !f.Own || w.Facts[1].Own {
		t.Errorf("%+v", w.Facts)
	}
	s := do[table.Sheet](b, "exportCustomers", map[string]any{"history": true})
	at := slices.Index(s.Head, "Machines")
	if at < 0 || at != len(s.Head)-1 || len(s.Rows) != 4 || s.Rows[0][slices.Index(s.Head, "Quelle")] != "Aus euren Mails" {
		t.Fatalf("%v %v", s.Head, s.Rows)
	}
	out, err := b.exportCustomers(ida(t.Context(), who.Page), outIn{History: true})
	if err != nil || out.Rows[0][at] != int64(2) || out.Rows[3][at] != nil || len(out.More) != 2 || len(out.More[0].Rows) != 4 || len(out.More[1].Rows) != 8 {
		t.Fatalf("%v %+v", err, out)
	}
	if out, err = b.exportCustomers(ida(t.Context(), who.Page), outIn{By: byPerson}); err != nil || len(out.Rows) != 4 || len(out.More) != 0 {
		t.Fatalf("whoever left gets no card: %v %+v", err, out)
	}
}
