package crm

import (
	"encoding/json"
	"testing"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// Two mails to one company are two questions. The same mail in other words is one, and what cannot go is said
// before anybody is asked.
func TestTwoMailsWaitSideBySide(t *testing.T) {
	b := start(t, true)
	x := b.named("Hotel Astra")
	ask := func(in map[string]any) (desk.Waiting, string) {
		t.Helper()
		if in["companyId"] == nil {
			in["companyId"] = x.ID
		}
		raw, _ := json.Marshal(in)
		out, err := b.R.Run(ida(t.Context(), who.Assistant), "sendMail", raw)
		if err != nil {
			return desk.Waiting{}, fault.Of(err).Code
		}
		return out.(desk.Waiting), ""
	}
	state := func(id int64) string {
		return string(do[desk.Proposal](b, "getProposal", map[string]any{"id": id}).State)
	}
	sommer, krueger := []string{"m.sommer@hotel-astra.example"}, []string{"t.krueger@hotel-astra.example"}
	one, _ := ask(map[string]any{"to": sommer, "subject": "Schulung", "text": "Hallo Frau Sommer"})
	two, _ := ask(map[string]any{"to": krueger, "subject": "Rechnungsadresse", "text": "Hallo Herr Krüger"})
	if state(one.Proposal) != "open" || len(two.Instead) != 0 || len(two.Beside) == 0 {
		t.Fatalf("the second mail took the first away: %+v", two)
	}
	again, _ := ask(map[string]any{"to": sommer, "subject": "schulung", "text": "Hallo Frau Sommer, kürzer"})
	if state(one.Proposal) != "gone" || len(again.Instead) != 1 || again.Instead[0].ID != one.Proposal || state(two.Proposal) != "open" {
		t.Errorf("the same mail in other words: %+v", again)
	}
	named, _ := ask(map[string]any{"to": krueger, "subject": "Eure Adresse", "text": "Hallo Herr Krüger", "instead": two.Proposal})
	if state(two.Proposal) != "gone" || len(named.Instead) != 1 {
		t.Errorf("the one that was named: %+v", named)
	}
	if _, c := ask(map[string]any{"to": krueger, "subject": "Eure Adresse", "text": "Hallo", "instead": two.Proposal}); c != "decided" {
		t.Errorf("in the place of what is gone: %s", c)
	}
	// Sent by hand, it is off the desk as well.
	do[any](b, "sendMail", map[string]any{"companyId": x.ID, "to": krueger, "subject": "Eure Adresse", "text": "Hallo Herr Krüger"})
	if state(named.Proposal) != "gone" || state(again.Proposal) != "open" {
		t.Error("what was sent by hand still waits, or took another with it")
	}
	mail, err := store.One[int64](t.Context(), b.DB, `SELECT max(id) FROM moment WHERE kind='mail' AND dir='them' AND company_id=?`, x.ID)
	if err != nil {
		t.Fatal(err)
	}
	was := count(b, `proposal`)
	for want, in := range map[string]map[string]any{
		"gone":          {"companyId": 9999, "to": sommer, "subject": "x", "text": "x"},
		"input":         {"to": []string{"Miriam Sommer"}, "subject": "x", "text": "x"},
		"other-company": {"companyId": b.named("Werft 9 Coworking").ID, "to": sommer, "subject": "x", "text": "x", "replyTo": mail},
	} {
		if _, c := ask(in); c != want {
			t.Errorf("%v: %q, not %q", in, c, want)
		}
	}
	if n := count(b, `proposal`); n != was {
		t.Errorf("%d cards for what cannot go", n-was)
	}
}
