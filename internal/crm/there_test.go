package crm

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// asker is another app that asks first, in the words of says, and does it as whoever calls.
type asker struct {
	*bench
	says string
	did  []string
}

func another(b *bench, says string) *asker {
	e := &asker{bench: b, says: says}
	b.Agent.Reach = func(ctx context.Context, tool string, _ any, yes *cell.Asks, out any) error {
		if yes == nil || yes.State != e.says {
			return &cell.Asks{Says: e.says, State: e.says, Key: "yes"}
		}
		e.did = append(e.did, who.From(ctx).Sub)
		return json.Unmarshal([]byte(`{}`), out)
	}
	return e
}

func (e *asker) lay(ctx context.Context, about desk.Proposal) desk.Proposal {
	e.t.Helper()
	out, err := e.Agent.Elsewhere(ctx, agent.There{Tool: "hr_requestLeave", Input: map[string]any{"from": "2026-12-24"}, App: "HR"}, about)
	if err != nil {
		e.t.Fatal(err)
	}
	return out.(desk.Proposal)
}

func (e *asker) state(id int64) string {
	s, _ := store.One[string](e.t.Context(), e.DB, `SELECT state FROM proposal WHERE id=?`, id)
	return s
}

func mara(ctx context.Context, via who.Via) context.Context {
	return who.With(ctx, who.Person{Sub: "mara", Name: "Mara Wendt", Via: via, Lang: "de"})
}

// The other app asked one person, with their rights. A colleague neither reads it, nor says yes to it, nor
// does the same step of their own take it away.
func TestWhatAnotherAppAsksIsForOnePerson(t *testing.T) {
	e := another(start(t, true), "Krankmeldung einreichen\n\nBis Freitag, Bandscheibe")
	p := e.lay(ida(t.Context(), who.Chat), desk.Proposal{})
	l, err := op.Call[any](mara(t.Context(), who.Page), e.R, "listProposals", map[string]any{"team": true})
	if raw, _ := json.Marshal(l); err != nil || strings.Contains(string(raw), "Bandscheibe") {
		t.Errorf("Mara finds it in the list: %v", err)
	}
	if _, err := op.Call[desk.Proposal](mara(t.Context(), who.Page), e.R, "getProposal", map[string]any{"id": p.ID}); err == nil {
		t.Error("Mara opens it")
	}
	e.lay(mara(t.Context(), who.Chat), desk.Proposal{})
	if s := e.state(p.ID); s != "open" {
		t.Errorf("Mara asked for her own, and Ida's is %s", s)
	}
	if _, err := op.Call[any](mara(t.Context(), who.Page), e.R, "acceptProposal", map[string]any{"id": p.ID}); err == nil || len(e.did) != 0 {
		t.Errorf("Mara said yes to it: %v, done as %v", err, e.did)
	}
	do[any](e.bench, "acceptProposal", map[string]any{"id": p.ID})
	if fmt.Sprint(e.did) != "[ida]" {
		t.Errorf("done as %v", e.did)
	}
}

// One step, one card: what was put off or lay there about something else goes when it reads differently now.
func TestAChangedStepHasOneCard(t *testing.T) {
	e := another(start(t, true), "A")
	p := e.lay(ida(t.Context(), who.Chat), desk.Proposal{})
	do[any](e.bench, "postponeProposal", map[string]any{"id": p.ID, "until": time.Now().AddDate(0, 0, 2).Format(time.DateOnly)})
	e.says = "B"
	if c := refused(e.bench, "acceptProposal", map[string]any{"id": p.ID}); c != "asks-anew" || e.state(p.ID) != "gone" {
		t.Errorf("put off: %s, the old card is %s", c, e.state(p.ID))
	}
	q := e.lay(ida(t.Context(), who.Page), desk.Proposal{Ref: ref("company", e.named("Hotel Astra").ID)})
	again := e.lay(ida(t.Context(), who.Chat), desk.Proposal{})
	if n := count(e.bench, `proposal WHERE op='doElsewhere' AND state='open'`); n != 1 || again.Ref != q.Ref {
		t.Errorf("%d cards, the last about %q", n, again.Ref)
	}
}

// A yes for a time does not come back to life after it: whoever takes the deletion or the no back days later
// finds the card open, and nothing goes out.
func TestAnUndoneYesDoesNotGoOutLate(t *testing.T) {
	e := another(start(t, true), "Mail senden")
	cards := []desk.Proposal{}
	for i, name := range []string{"Hotel Astra", demoFerryName} {
		p := e.lay(who.With(t.Context(), who.Person{Sub: []string{"ida", "mara"}[i], Via: who.Page, Lang: "de"}), desk.Proposal{Ref: ref("company", e.named(name).ID)})
		if _, err := op.Call[any](who.With(t.Context(), who.Person{Sub: p.For, Via: who.Page, Lang: "de"}), e.R, "acceptProposal", map[string]any{"id": p.ID, "at": store.Time(time.Now().Add(time.Second))}); err != nil {
			t.Fatal(err)
		}
		cards = append(cards, p)
	}
	do[any](e.bench, "leaveOut", map[string]any{"companyId": e.named("Hotel Astra").ID})
	if _, err := op.Call[any](mara(t.Context(), who.Page), e.R, "declineProposal", map[string]any{"id": cards[1].ID}); err != nil {
		t.Fatal(err)
	}
	time.Sleep(1100 * time.Millisecond) // days go by
	e.undo("declineProposal")
	e.undo("leaveOut")
	if err := e.Desk.Wake(e.rule()); err != nil || len(e.did) != 0 || e.state(cards[0].ID) != "open" || e.state(cards[1].ID) != "open" {
		t.Errorf("%v, done %v, the cards are %s and %s", err, e.did, e.state(cards[0].ID), e.state(cards[1].ID))
	}
}

// Where another company has its place by now, an undo brings back neither the old one nor its card.
func TestACardDoesNotComeBackAlone(t *testing.T) {
	b := start(t, false)
	zwei := map[string]any{"name": "Zwei", "website": "zwei.example"}
	x := do[Company](b, "createCompany", zwei)
	b.settle()
	p, err := b.Desk.Propose(ida(t.Context(), who.Rule), desk.Proposal{Kind: stepTask, Title: "Muster", Ref: ref("company", x.ID), For: "ida"})
	if err != nil {
		t.Fatal(err)
	}
	do[any](b, "leaveOut", map[string]any{"companyId": x.ID})
	do[Company](b, "createCompany", zwei)
	_, err = op.Call[any](ida(t.Context(), who.Page), b.R, "undo", map[string]any{"act": b.lastAct("leaveOut")})
	if n := count(b, `proposal WHERE id=? AND state='open'`, p.ID); n != 0 || err == nil {
		t.Errorf("%d cards without a company, %v", n, err)
	}
}

// A card out of a talk is about nobody by its number. It names them all the same.
func TestForgottenAlsoOnACardFromATalk(t *testing.T) {
	b := start(t, true)
	x := b.named("Hotel Astra")
	mail, err := store.One[string](t.Context(), b.DB, `SELECT a.mail FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id=? LIMIT 1`, x.ID)
	if err != nil {
		t.Fatal(err)
	}
	another(b, "Rechnung RE-1 an "+mail+" senden\n\nGuten Tag").lay(ida(t.Context(), who.Chat), desk.Proposal{})
	do[any](b, "forgetCompany", map[string]any{"id": x.ID})
	if at := b.has(mail); slices.ContainsFunc(at, func(s string) bool { return strings.HasPrefix(s, "proposal.") }) {
		t.Errorf("%s still stands in %v", mail, at)
	}
}

// A forgotten person does not come back with a mail of theirs that is read again, from another folder say.
func TestAForgottenPersonStaysAway(t *testing.T) {
	b, _, take := withBox(t)
	old := letter("1@k", ben, we, "Kaffee", "Hallo Ida,\n\nwir brauchen 20 Kilo im Monat.\n\nBen", 4*time.Hour)
	take(old)
	take(letter("2@k", "Eva Kunde <eva@kunde.example>", we, "Tee", "Hallo Ida,\n\nund Tee bitte.\n\nEva", 3*time.Hour))
	p, err := store.One[int64](t.Context(), b.DB, `SELECT person_id FROM address WHERE mail='ben@kunde.example'`)
	if err != nil {
		t.Fatal(err)
	}
	do[any](b, "forgetPerson", map[string]any{"ref": ref("person", p)})
	b.settle()
	take(old)
	b.settle()
	if at := b.has("ben@kunde.example"); len(at) > 0 {
		t.Errorf("he is back in %v", at)
	}
}

// What it does over there may be for good, so a nod is not enough, as it is not for what is for good here.
func TestANodIsNoYesForAnotherApp(t *testing.T) {
	e := another(start(t, true), "Rechnung RE-1 endgültig löschen")
	p := e.lay(ida(t.Context(), who.Chat), desk.Proposal{})
	for _, x := range [][2]string{{"Alles klar, danke.", "no-yes-yet"}, {"Ja, mach das.", ""}} {
		e.Desk.Spoke = func(context.Context, int64) desk.Said {
			return desk.Said{Text: x[0], At: time.Now().Add(time.Second), Cards: []int64{p.ID}}
		}
		_, err := op.Call[any](ida(t.Context(), who.Chat), e.R, "acceptProposal", map[string]any{"id": p.ID})
		if c := ""; err != nil {
			if c = fault.Of(err).Code; c != x[1] {
				t.Errorf("%q: %v", x[0], err)
			}
		} else if x[1] != "" {
			t.Errorf("%q was enough", x[0])
		}
	}
	if len(e.did) != 1 {
		t.Errorf("done %v", e.did)
	}
}
