package crm

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// wrote is a customer whose last mail is so many days old, theirs or ours, with a deal that is under way.
func (b *bench) wrote(name, dir string, days int) (company, moment int64) {
	b.t.Helper()
	company = b.row("company", store.Set{"name": name, "country": "DE", "phone": "+49 40 5550 9", "at": ago(200)})
	b.row("deal", store.Set{"company_id": company, "title": "Kaffee", "stage": "talking", "stage_at": ago(days), "at": ago(days + 5)})
	p := b.row("person", store.Set{"company_id": company, "name": "Nora Fink", "at": ago(200)})
	b.row("address", store.Set{"person_id": p, "mail": "nora@" + strings.ToLower(name) + ".example"})
	at := mail.Who{Name: "Nora Fink", Address: "nora@" + strings.ToLower(name) + ".example"}
	b.row("moment", store.Set{"company_id": company, "kind": "mail", "dir": "them", "at": ago(days + 1), "title": "Kaffee", "text": "Wir überlegen noch.", "state": "here", "source": "mail:a" + name, "thread": name, "heads": js(Heads{From: at})})
	if dir == "them" {
		moment = b.row("moment", store.Set{"company_id": company, "kind": "mail", "dir": "them", "at": ago(days), "title": "Kaffee", "text": "Was kostet das im Monat?", "state": "here", "source": "mail:b" + name, "thread": name, "heads": js(Heads{From: at})})
	} else {
		moment = b.row("moment", store.Set{"company_id": company, "kind": "mail", "dir": "us", "at": ago(days), "title": "Kaffee", "text": "Hier ist unser Vorschlag.", "state": "sent", "source": "mail:b" + name, "thread": name, "heads": js(Heads{To: []mail.Who{at}})})
	}
	if err := b.with(b.t.Context(), moment, []int64{p}); err != nil {
		b.t.Fatal(err)
	}
	if _, _, err := b.DB.Exec(b.t.Context(), `INSERT OR IGNORE INTO x_read SELECT id FROM moment`); err != nil {
		b.t.Fatal(err)
	}
	return company, moment
}

// day2 is the next morning, with everything it starts.
func (b *bench) day2() {
	b.t.Helper()
	b.must(b.morning)
	b.settle()
}

// Whoever says no is not asked the same again tomorrow, only when something new happens.
func TestANoHolds(t *testing.T) {
	b := start(t, false)
	x, _ := b.wrote("Fink", "us", 20)
	b.day2()
	ps := b.cards(x)
	if len(ps) != 1 || ps[0].Kind != "sendMail" {
		t.Fatalf("nobody reminds them: %+v", ps)
	}
	do[any](b, "declineProposal", map[string]any{"id": ps[0].ID})
	b.day2()
	b.day2()
	if ps := b.cards(x); len(ps) != 0 {
		t.Fatalf("they said no, and it is back: %+v", ps)
	}
	if s := do[Whole](b, "getCompany", map[string]any{"id": x}).Still; s == nil || s.Making || s.Why != saidNo.Both() {
		t.Errorf("the page does not say why nothing lies there: %+v", s)
	}
	// A no that is taken back is none.
	b.undo("declineProposal")
	if ps := b.cards(x); len(ps) != 1 {
		t.Fatalf("%+v", ps)
	}
	do[any](b, "declineProposal", map[string]any{"id": b.cards(x)[0].ID})
	// They write: that is new.
	b.row("moment", store.Set{"company_id": x, "kind": "mail", "dir": "them", "at": store.Now(), "title": "Kaffee", "text": "Was kostet das?", "state": "here", "source": "mail:neu", "thread": "Fink", "heads": js(Heads{From: mail.Who{Name: "Nora Fink", Address: "nora@fink.example"}})})
	b.day2()
	if ps := b.cards(x); len(ps) != 1 || !strings.HasPrefix(ps[0].Title, "Antwort an") {
		t.Errorf("they wrote, and nothing is prepared: %+v", ps)
	}
}

// A no that says what is right instead brings that, and one that says it is not needed brings nothing.
func TestANoWithItsReason(t *testing.T) {
	b := start(t, false)
	x, _ := b.wrote("Fink", "us", 20)
	y, _ := b.wrote("Kern", "us", 20)
	b.day2()
	do[any](b, "declineProposal", map[string]any{"id": b.cards(x)[0].ID, "reason": "Lieber anrufen"})
	do[any](b, "declineProposal", map[string]any{"id": b.cards(y)[0].ID, "reason": "Die sind im Urlaub"})
	b.settle()
	if ps := b.cards(x); len(ps) != 1 || ps[0].Kind != stepCall {
		t.Errorf("they would rather call: %+v", ps)
	}
	if ps := b.cards(y); len(ps) != 0 {
		t.Errorf("%+v", ps)
	}
	if s := do[Whole](b, "getCompany", map[string]any{"id": y}).Still; s == nil || !strings.Contains(s.Why, "Urlaub") {
		t.Errorf("%+v", s)
	}
	do[any](b, "acceptProposal", map[string]any{"id": b.cards(x)[0].ID})
	b.day2()
	if ps := b.cards(x); len(ps) != 1 || ps[0].Kind == stepCall { // they were called: a line after it is the next thing
		t.Errorf("%+v", ps)
	}
}

// Where answers leave by themselves only answers do: nobody is reminded without a yes.
func TestAloneOnlyAnswers(t *testing.T) {
	b, _, _ := withBox(t)
	if err := b.DB.SetSetting(t.Context(), "alone", "answers"); err != nil {
		t.Fatal(err)
	}
	x, _ := b.wrote("Fink", "us", 20)
	y, _ := b.wrote("Kern", "them", 1)
	b.day2()
	if n := count(b, `moment WHERE company_id=? AND dir='us' AND at>?`, x, ago(1)); n != 0 || len(b.cards(x)) != 1 {
		t.Errorf("a reminder left by itself: %d, %+v", n, b.cards(x))
	}
	if n := count(b, `moment WHERE company_id=? AND dir='us' AND state IN ('leaving','sent')`, y); n != 1 {
		t.Errorf("their question has no answer: %d %+v", n, b.cards(y))
	}
	// Without a mailbox it cannot leave. Then it lies there, and is not lost.
	b = start(t, false)
	if err := b.DB.SetSetting(t.Context(), "alone", "answers"); err != nil {
		t.Fatal(err)
	}
	z, _ := b.wrote("Kern", "them", 1)
	b.day2()
	if len(b.cards(z)) != 1 {
		t.Error("the answer is nowhere")
	}
}

// While the app thinks about the answer, somebody writes it by hand: they get one answer, not two.
func TestNoSecondAnswerFromBehind(t *testing.T) {
	for _, alone := range []string{"answers", "ask"} {
		b, _, _ := withBox(t)
		if err := b.DB.SetSetting(t.Context(), "alone", alone); err != nil {
			t.Fatal(err)
		}
		x, _ := b.wrote("Kern", "them", 1)
		b.AI.HTTP = &http.Client{Transport: &meanwhile{b.AI.HTTP.Transport, func() {
			b.row("moment", store.Set{"company_id": x, "kind": "mail", "dir": "us", "at": store.Now(), "title": "Kaffee", "text": "Gern, am Montag.", "state": "sent", "source": "mail:selbst", "thread": "Kern"})
		}}}
		if err := b.next(t.Context(), nextIn{ID: x}); err != nil {
			t.Fatal(err)
		}
		if b.AI.HTTP.Transport.(*meanwhile).do != nil {
			t.Fatal("the model was not asked")
		}
		if n := count(b, `moment WHERE company_id=? AND dir='us' AND state IN ('leaving','sent')`, x); n != 1 || len(b.cards(x)) != 0 {
			t.Errorf("%s: %d answers, prepared %+v", alone, n, b.cards(x))
		}
	}
}

// What nobody needs any more goes by itself: they wrote on their own, or the reason is another now.
func TestStepsThatAreOver(t *testing.T) {
	b := start(t, false)
	x, _ := b.wrote("Fink", "us", 20)
	b.day2()
	card := b.cards(x)[0]
	do[any](b, "postponeProposal", map[string]any{"id": card.ID, "until": b.day(3)})
	b.day2()
	if n := count(b, `proposal WHERE ref=? AND state IN ('open','later')`, ref("company", x)); n != 1 {
		t.Errorf("a second card lies beside the one put off: %d", n)
	}
	// They write from their own mail program.
	b.row("moment", store.Set{"company_id": x, "kind": "mail", "dir": "us", "at": store.Now(), "title": "Kaffee", "text": "Ich melde mich kurz.", "state": "sent", "source": "mail:selbst", "thread": "Fink"})
	b.day2()
	if n := count(b, `proposal WHERE ref=? AND state IN ('open','later')`, ref("company", x)); n != 0 {
		t.Error("they wrote themselves, and the reminder comes back all the same")
	}
	// A card that says today is written anew on another day, a card that names its day is left alone.
	y, _ := b.wrote("Kern", "them", 2)
	b.day2()
	was := b.cards(y)[0]
	if err := b.DB.Update(t.Context(), "proposal", was.ID, store.Set{"at": ago(2)}); err != nil {
		t.Fatal(err)
	}
	b.day2()
	if ps := b.cards(y); len(ps) != 1 || ps[0].ID != was.ID {
		t.Errorf("written anew without a reason: %+v", ps)
	}
	if err := b.DB.Update(t.Context(), "proposal", was.ID, store.Set{"why": "Sie haben gestern geschrieben."}); err != nil {
		t.Fatal(err)
	}
	b.day2()
	if ps := b.cards(y); len(ps) != 1 || ps[0].ID == was.ID || strings.Contains(ps[0].Why, "gestern") {
		t.Errorf("it still says yesterday: %+v", ps)
	}
}

// Reminders have a measure: not while they have time to answer, and what they promised is not waited for for ever.
func TestReminders(t *testing.T) {
	b := start(t, false)
	x, _ := b.wrote("Fink", "us", 1)
	b.row("promise", store.Set{"company_id": x, "ours": false, "text": "schicken die Zahlen", "due": b.day(-1), "state": "open", "at": ago(9)})
	old := b.row("promise", store.Set{"company_id": x, "ours": false, "text": "melden sich", "due": b.day(-40), "state": "open", "at": ago(60)})
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE deal SET close_on=? WHERE company_id=?`, b.day(1), x); err != nil {
		t.Fatal(err)
	}
	b.day2()
	if ps := b.cards(x); len(ps) != 0 {
		t.Errorf("they got a mail yesterday, and the next is ready: %+v", ps)
	}
	if n := count(b, `promise WHERE id=? AND state='dropped'`, old); n != 1 {
		t.Error("a promise of theirs is waited for for ever")
	}
	b.undo("givesUp")
	if n := count(b, `promise WHERE id=? AND state='open'`, old); n != 1 {
		t.Error("it does not come back")
	}
	// A mail of ours between the calls does not start the count of calls anew.
	for i := range 3 {
		b.row("moment", store.Set{"company_id": x, "kind": "call", "dir": "none", "at": from(-time.Duration(20-i) * time.Hour), "title": "Nicht erreicht"})
	}
	b.row("moment", store.Set{"company_id": x, "kind": "mail", "dir": "us", "at": from(-19*time.Hour - time.Minute), "title": "Kaffee", "text": "Hier noch einmal.", "state": "sent", "source": "mail:zw", "thread": "Fink"})
	if n, err := b.tries(t.Context(), x); err != nil || len(n) != 3 {
		t.Errorf("%v %v", n, err)
	}
	// A meeting nobody has told about yet: no thanks for the good talk.
	y, _ := b.wrote("Kern", "us", 3)
	m := b.row("moment", store.Set{"company_id": y, "kind": "meeting", "dir": "both", "at": ago(1), "title": "Besuch", "state": "here"})
	has := func(kind string) bool {
		k, _ := b.company(t.Context(), y)
		w, err := b.whole(t.Context(), companyID{ID: y})
		if err != nil {
			t.Fatal(err)
		}
		return hangsOn(b.reasons(t.Context(), k, w, Around{}), kind)
	}
	if has("met") {
		t.Error("nobody knows whether it took place")
	}
	do[any](b, "updateMoment", map[string]any{"id": m, "text": "Lief gut, sie wollen im Januar anfangen."})
	if !has("met") {
		t.Error("they told about it, and no mail follows")
	}
}

// A deal that is asked about on the card of the silent ones is left alone until then.
func TestSilentOnesOnOneCard(t *testing.T) {
	b := start(t, false)
	x, _ := b.wrote("Fink", "us", 200)
	b.day2()
	ps := b.waiting("closeDeals", "")
	if len(ps) != 1 || len(b.cards(x)) != 0 {
		t.Fatalf("%+v %+v", ps, b.cards(x))
	}
	b.wrote("Kern", "us", 200)
	b.day2()
	ps = b.waiting("closeDeals", "")
	var in struct{ IDs []int64 }
	if len(ps) != 1 || json.Unmarshal(ps[0].Input, &in) != nil || len(in.IDs) != 2 {
		t.Fatalf("the card does not grow: %+v", ps)
	}
	do[any](b, "declineProposal", map[string]any{"id": ps[0].ID})
	b.must(b.silent)
	if ps = b.waiting("closeDeals", ""); len(ps) != 0 {
		t.Errorf("they said no: %+v", ps)
	}
}

// What was done settles its card, whatever it hangs on, and stays done.
func TestDoneStaysDone(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Café Lind", "phone": "+49 40 1"})
	d := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee", "stage": "won", "amount": 10000, "per": "month", "runsUntil": b.day(40)})
	b.must(b.contracts)
	ps := b.waiting(stepCall, "ref=?", ref("deal", d.ID))
	if len(ps) != 1 || ps[0].Rank != 3 {
		t.Fatalf("%+v", ps)
	}
	if err := b.DB.Update(t.Context(), "deal", d.ID, store.Set{"runs_until": b.day(10)}); err != nil {
		t.Fatal(err)
	}
	b.must(b.contracts)
	if ps = b.waiting(stepCall, "ref=?", ref("deal", d.ID)); len(ps) != 1 || ps[0].Rank != 5 {
		t.Errorf("it ends in ten days, and the call lies at the bottom: %+v", ps)
	}
	do[Called](b, "logCall", map[string]any{"companyId": x.ID, "reached": true, "said": "Sie machen weiter."})
	if ps = b.waiting(stepCall, "ref=?", ref("deal", d.ID)); len(ps) != 0 {
		t.Errorf("they called, and the call is still to be made: %+v", ps)
	}
	// The report about a month is read, and that is all.
	id := b.row("proposal", store.Set{"kind": stepForecast, "input": js(Report{Month: "2026-11"}), "title": "Der Monat", "ref": "forecast/ida", "for_sub": "ida", "rank": 3, "at": store.Now()})
	do[any](b, "acceptProposal", map[string]any{"id": id})
	// The task was to send the offer that lay there as a draft: the deal goes on.
	y, _ := b.wrote("Fink", "us", 2)
	c := b.row("proposal", store.Set{"kind": stepTask, "input": js(Doable{CompanyID: y, Points: []string{}}), "title": "Angebot absenden", "ref": ref("company", y), "rank": 3, "at": store.Now()})
	b.row("x_why", store.Set{"proposal_id": c, "key": "draft:1:" + ago(1)})
	do[any](b, "acceptProposal", map[string]any{"id": c})
	if n := count(b, `deal WHERE company_id=? AND stage='offer'`, y); n != 1 {
		t.Error("the offer is out, and the deal still talks")
	}
}

// A day a person set comes, however full the desk is.
func TestASetDayComes(t *testing.T) {
	b := start(t, false)
	for i := range 13 {
		b.row("proposal", store.Set{"kind": stepTask, "input": "{}", "title": "Etwas", "ref": ref("company", int64(900+i)), "for_sub": b.keeper(t.Context(), Company{}), "rank": 2, "at": store.Now()})
	}
	x, _ := b.wrote("Fink", "us", 4)
	y, _ := b.wrote("Kern", "us", 20)
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE deal SET rest_until=? WHERE company_id=?`, b.day(0), x); err != nil {
		t.Fatal(err)
	}
	b.day2()
	if len(b.cards(x)) != 1 || len(b.cards(y)) != 0 {
		t.Errorf("%+v %+v", b.cards(x), b.cards(y))
	}
}

// When a quarter is over its goal is not simply gone.
func TestAGoalEnds(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Astra", "owner": "ben"})
	won := func(at string, amount int) {
		b.row("deal", store.Set{"company_id": x.ID, "title": "Kaffee", "stage": "won", "amount": amount, "per": "year", "stage_at": at, "at": at})
	}
	won("2026-08-03T10:00:00.000Z", 1500000)
	won("2026-06-03T10:00:00.000Z", 9900000)
	b.row("goal", store.Set{"quarter": "2026-Q3", "owner": "", "amount": 2000000, "per": "year"})
	all, err := b.dealsWhere(t.Context(), `WHERE d.id>0`)
	if err != nil {
		t.Fatal(err)
	}
	said := func(month string) string {
		var s words.T
		b.must(func(ctx context.Context) (err error) { s, err = b.ended(ctx, month, all); return err })
		return s.De
	}
	if s := said("2026-08"); s != "" {
		t.Errorf("the quarter goes on: %s", s)
	}
	if s := said("2026-09"); !strings.Contains(s, "15.000 € gewonnen von 20.000 € im Jahr") || !strings.Contains(s, "noch kein Ziel") {
		t.Error(s)
	}
	if s := (Expected{Once: Range{Low: 0, High: 240000}}).says("de"); s != "einmalig bis zu 2.400 €" {
		t.Error(s)
	}
}
