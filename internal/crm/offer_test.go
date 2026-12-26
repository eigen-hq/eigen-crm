package crm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/who"
)

// books is an app for offers that asks before it sends, with one draft at most.
func books(b *bench) (*door, func(company int64) (send, other []desk.Proposal)) {
	d := &door{says: map[string]func(map[string]any) (any, error){
		"getPartner":     func(map[string]any) (any, error) { return nil, fault.New(404, "no-partner", "a | |", "a | |") },
		"createDocument": func(map[string]any) (any, error) { return paper{ID: 11, Kind: "quote", State: "draft"}, nil },
		"updateDocument": func(map[string]any) (any, error) { return paper{ID: 11, Kind: "quote", State: "draft"}, nil },
		"getDocument":    func(map[string]any) (any, error) { return paper{ID: 11, Kind: "quote", State: "draft"}, nil },
		"sendDocument":   func(map[string]any) (any, error) { return map[string]any{"waits": true, "proposal": 26}, nil },
	}, asks: map[string]func() string{"sendDocument": func() string { return "Angebot verschicken" }}}
	b.nextDoor(d)
	return d, func(company int64) (send, other []desk.Proposal) {
		for _, p := range b.cards(company) {
			if p.Op == agent.StepThere {
				send = append(send, p)
			} else {
				other = append(other, p)
			}
		}
		return
	}
}

// Somebody says "send them the offer: three hours", and a draft with six lies there. The draft becomes what they
// said and its mail lies on one card, also for a company nobody has mailed before: what the law says about a first
// advertising mail is not about an offer they want sent. The letter that was to win them goes.
func TestAnOfferSomebodyWantsSent(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Weber Probe Bau GmbH", "zip": "20095", "city": "Hamburg"})
	d, cards := books(b)
	talk := func(name string, in map[string]any) (Written, error) {
		return op.Call[Written](ida(t.Context(), who.Chat), b.R, name, in)
	}
	offer := func(qty int, more ...string) map[string]any {
		in := map[string]any{"companyId": x.ID, "title": "Montage", "lines": []Item{{Title: "Montage", Qty: float64(qty), Unit: "hour", Price: 8400}}}
		for _, k := range more {
			in[k] = true
		}
		return in
	}
	if _, err := talk("writeOffer", offer(6)); err != nil {
		t.Fatal(err)
	}
	if w := do[Whole](b, "getCompany", map[string]any{"id": x.ID}); w.Contact.Basis != "" {
		t.Fatalf("this one may be mailed anyway: %+v", w.Contact)
	}
	letter := func() {
		raw, _ := json.Marshal(Doable{CompanyID: x.ID, Text: "Guten Tag"})
		if _, err := b.Desk.Propose(who.With(t.Context(), who.Person{Via: who.Auto}), desk.Proposal{Kind: stepLetter, Title: "Brief an Weber", Input: raw, Ref: ref("company", x.ID), For: "ida", Rank: 3}); err != nil {
			t.Fatal(err)
		}
	}
	letter()
	_, err := talk("writeOffer", offer(3))
	if f := fault.Of(err); f.Code != "offer-there" || !strings.Contains(f.Tell("en", false).Next, "anew") {
		t.Errorf("the agent does not hear how to go on: %+v", f.Tell("en", false))
	}
	w, err := talk("writeOffer", offer(3, "anew"))
	if err != nil {
		t.Fatal(err)
	}
	send, other := cards(x.ID)
	if len(send) != 1 || w.Card() != send[0].ID || len(other) != 0 || !strings.Contains(send[0].Why, "dass sie danach gefragt haben") {
		t.Errorf("%+v\nsend %+v\nother %+v", w, send, other)
	}
	i := slices.IndexFunc(d.asked, func(s string) bool { return strings.HasPrefix(s, "updateDocument") })
	if i < 0 || !strings.Contains(d.asked[i], `"id":11`) || !strings.Contains(d.asked[i], `"qty":3`) || strings.Contains(d.asked[i], "customer") {
		t.Errorf("the draft was not changed: %v", d.asked)
	}
	if n := count(b, `moment WHERE source='doc:books/document/11'`); n != 1 {
		t.Errorf("%d entries for one offer", n)
	}
	// As it is, it goes by sendOffer.
	letter()
	if w, err := talk("sendOffer", map[string]any{"companyId": x.ID}); err != nil || w.Card() == 0 {
		t.Errorf("%+v %v", w, err)
	}
	if send, other = cards(x.ID); len(send) != 1 || len(other) != 0 {
		t.Errorf("send %+v\nother %+v", send, other)
	}
	// An app that asks by itself has the question: never a bare "done".
	delete(d.asks, "sendDocument")
	if w, err := talk("sendOffer", map[string]any{"companyId": x.ID}); err != nil || !w.There || w.Card() != 0 || w.URL == "" {
		t.Errorf("%+v %v", w, err)
	}
}

// meanwhile is a model during whose first thought about a next step somebody does something.
type meanwhile struct {
	http.RoundTripper
	do func()
}

func (m *meanwhile) RoundTrip(r *http.Request) (*http.Response, error) {
	raw, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(raw))
	if f := m.do; f != nil && strings.Contains(string(raw), "Why something should happen now") {
		m.do = nil
		f()
	}
	return m.RoundTripper.RoundTrip(r)
}

// While the app thinks about the next step, somebody has the offer written. What it thought of is late: beside the
// card that sends the offer there is no second one that would write it again.
func TestNoSecondOfferFromBehind(t *testing.T) {
	b := start(t, true)
	x := b.named(demoFerryName)
	_, cards := books(b)
	b.AI.HTTP = &http.Client{Transport: &meanwhile{b.AI.HTTP.Transport, func() {
		if _, err := op.Call[Written](ida(context.Background(), who.Chat), b.R, "writeOffer", map[string]any{"companyId": x.ID, "title": "Kaffee", "lines": []Item{{Title: "Hafen", Qty: 22, Unit: "kg", Price: 2150}}}); err != nil {
			t.Error(err)
		}
	}}}
	only := func(when string) {
		t.Helper()
		if send, other := cards(x.ID); len(send) != 1 || len(other) != 0 {
			t.Errorf("%s: send %+v\nother %+v", when, send, other)
		}
	}
	if err := b.next(t.Context(), nextIn{ID: x.ID, Agreed: true}); err != nil {
		t.Fatal(err)
	}
	if b.AI.HTTP.Transport.(*meanwhile).do != nil {
		t.Fatal("the model was not asked")
	}
	only("after the late thought")
	b.settle()
	only("after it looked again")
	// Also when they ask what comes next.
	if err := b.next(ida(t.Context(), who.Page), nextIn{ID: x.ID, Asked: true, By: "ida"}); err != nil {
		t.Fatal(err)
	}
	only("asked for")
}
