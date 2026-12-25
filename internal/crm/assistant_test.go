package crm

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/who"
)

// asks calls an operation the way somebody's own assistant does, and gives what it reads.
func (b *bench) asks(name string, in map[string]any) (map[string]any, string) {
	b.t.Helper()
	raw, _ := json.Marshal(in)
	_, text, err := b.R.Tell(ida(b.t.Context(), who.Assistant), name, raw)
	if err != nil {
		return nil, fault.Of(err).Code
	}
	var out map[string]any
	if err := json.Unmarshal(text, &out); err != nil {
		b.t.Fatal(err)
	}
	return out, ""
}

func TestAnAssistantSaysAmounts(t *testing.T) {
	b := start(t, false)
	x, _ := b.asks("createCompany", map[string]any{"name": "Holzbau Voss GmbH", "city": "Kassel"})
	if _, no := b.asks("createDeal", map[string]any{"companyId": x["id"], "title": "Bohlen", "amount": "800 €"}); no == "" {
		t.Error("nobody said whether that is once or every month")
	}
	d, no := b.asks("createDeal", map[string]any{"companyId": x["id"], "title": "Bohlen", "amount": "800 €", "per": "month"})
	if no != "" || d["amount"] != 80000.0 || d["besides"] != nil {
		t.Errorf("%s %+v", no, d)
	}
	d, _ = b.asks("createDeal", map[string]any{"companyId": x["id"], "title": "Bohlen für den Winter", "amount": 90000, "per": "month"})
	if s, _ := json.Marshal(d["besides"]); !strings.Contains(string(s), "Bohlen, talking") {
		t.Errorf("the one that is there is not told: %+v", d)
	}
	// The sums say how it is, whichever deals are asked for.
	p, _ := b.asks("listDeals", map[string]any{"running": true})
	if len(p["deals"].([]any)) != 0 || p["open"].(map[string]any)["year"] != 2040000.0 {
		t.Errorf("%+v", p)
	}
}

func TestAnAssistantFindsWhoIsThere(t *testing.T) {
	b := start(t, false)
	b.asks("createCompany", map[string]any{"name": "Holzbau Voss GmbH", "city": "Kassel", "person": "Renate Sommer", "mail": "sommer@holzbau-voss.example"})
	if _, no := b.asks("createCompany", map[string]any{"name": "Holzbau Voss"}); no != "there-already" {
		t.Errorf("a second one of the same name: %q", no)
	}
	for _, in := range []map[string]any{{"name": "Holzbau Voss", "city": "Fulda"}, {"name": "Holzbau Voss", "another": true}} {
		if _, no := b.asks("createCompany", in); no != "" {
			t.Errorf("%v: %s", in, no)
		}
	}
	ps, _ := b.asks("findPeople", map[string]any{"text": "Holzbau Voss"})
	if l := ps["people"].([]any); len(l) != 1 || l[0].(map[string]any)["name"] != "Renate Sommer" {
		t.Errorf("%+v", ps)
	}
	// What a mail is to somebody who never wrote is said by what stands in it, and a name will do for an address.
	x := b.named("Holzbau Voss GmbH")
	mail := func(text string) (map[string]any, string) {
		return b.asks("sendMail", map[string]any{"companyId": x.ID, "to": []string{"Frau Sommer"}, "subject": "Holz", "text": "Guten Tag Frau Sommer,\n\n" + text, "basis": "no-ad"})
	}
	if _, no := mail("diesen Monat gibt es 10 % Rabatt auf alles."); no == "" {
		t.Error("advertising went through as none")
	}
	w, no := mail("hier ist das Datenblatt, nach dem Sie gefragt haben.")
	if no != "" || !strings.Contains(w["title"].(string), "Renate Sommer") {
		t.Fatalf("%s %+v", no, w)
	}
	// A card takes the place of its own kind only.
	y, _ := b.asks("createCompany", map[string]any{"name": "Kanzlei Nord", "person": "Ayla Demir", "mail": "demir@kanzlei-nord.example"})
	other := map[string]any{"companyId": y["id"], "to": []string{"demir@kanzlei-nord.example"}, "subject": "Akte", "text": "Guten Tag Frau Demir,\n\nhier ist die Akte.", "basis": "no-ad", "instead": w["proposal"]}
	if _, no := b.asks("sendMail", other); no != "another-card" {
		t.Errorf("another customer's card went: %q", no)
	}
	if n := count(b, "proposal WHERE state='open' AND op='sendMail'"); n != 1 {
		t.Errorf("%d cards", n)
	}
}

// What was read out of a note goes with it, unless somebody has changed it since.
func TestANoteTakesItsAmountAlong(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Holzbau Voss GmbH"})
	do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Bohlen", "stage": "talking"})
	if n := count(b, "deal WHERE amount IS NULL"); n != 1 {
		t.Fatal(n)
	}
	b.form = func(f map[string]bool, _, _ string) any {
		if !f["keptIds"] {
			return nil
		}
		var l learned
		l.Deal.Title, l.Deal.Stage, l.Deal.Amount, l.Deal.Per, l.Deal.N, l.Deal.Quote = "Bohlen", "talking", 800, "month", 1, "Sie nehmen es für 800 Euro im Monat"
		return l
	}
	m, no := b.asks("addMoment", map[string]any{"companyId": x.ID, "kind": "mail", "text": "Sie nehmen es für 800 Euro im Monat, sagt Renate."})
	if no != "" || m["kind"] != "note" || m["says"] == nil {
		t.Fatalf("a mail somebody passed on: %s %+v", no, m)
	}
	b.settle()
	if n := count(b, "deal WHERE amount=80000 AND per='month'"); n != 1 {
		t.Fatal("the amount was not read")
	}
	b.undo("addMoment")
	if n := count(b, "deal WHERE amount IS NULL"); n != 1 {
		t.Error("the note is gone, and what it said still counts")
	}
}

// A field an assistant guessed wrong comes back with the ones there are.
func TestAWrongFieldNamesTheRightOnes(t *testing.T) {
	b := start(t, false)
	_, _, err := b.R.Tell(ida(t.Context(), who.Assistant), "createDeal", json.RawMessage(`{"company":1,"title":"Bohlen"}`))
	if said := fault.Of(err).Say("en"); said.Code != "input" || !strings.Contains(said.Raw, `["company"]`) || !strings.Contains(said.Raw, "companyId (required)") {
		t.Errorf("%+v", said)
	}
}

// Another app that finds a customer here knows where to write to them, and where they open.
func TestAFoundCustomerCanBeReached(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Adler Apotheke"})
	do[Person](b, "createPerson", map[string]any{"companyId": x.ID, "name": "Dana Adler", "mails": []string{"info@adler.example"}})
	for tool, list := range map[string]string{"findCompanies": "companies", "findPeople": "people"} {
		got, no := b.asks(tool, map[string]any{"text": "Adler"})
		if no != "" || len(got[list].([]any)) != 1 {
			t.Fatalf("%s: %s %v", tool, no, got)
		}
		hit := got[list].([]any)[0].(map[string]any)
		if url, _ := hit["url"].(string); !strings.HasPrefix(url, "http") || !strings.HasSuffix(url, "/to/"+map[string]string{"companies": "company", "people": "person"}[list]+"/1") {
			t.Errorf("%s opens at %v", tool, hit["url"])
		}
		if list == "companies" && hit["mail"] != "info@adler.example" {
			t.Errorf("no address to write to: %v", hit)
		}
	}
}

// Whoever asks their assistant for the day hears whom to call on which number.
func TestACallNamesItsNumber(t *testing.T) {
	b := start(t, true)
	day, no := b.asks("getToday", map[string]any{"team": true})
	if no != "" {
		t.Fatal(no)
	}
	calls := 0
	for _, x := range day["cards"].([]any) {
		if c := x.(map[string]any); strings.HasSuffix(c["title"].(string), "anrufen") {
			calls++
			if d, _ := c["dial"].(string); !strings.Contains(d, ", +49") {
				t.Errorf("%s: %q", c["title"], d)
			}
		}
	}
	if calls == 0 {
		t.Error("no call in the example")
	}
}
