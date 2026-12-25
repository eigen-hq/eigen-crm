package crm

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

func (b *bench) rule() context.Context {
	return who.With(b.t.Context(), who.App(who.Rule, "de"))
}

// must runs something the clock does.
func (b *bench) must(f func(ctx context.Context) error) {
	b.t.Helper()
	if err := f(b.rule()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) waiting(kind, where string, args ...any) []desk.Proposal {
	b.t.Helper()
	ps, err := store.All[desk.Proposal](b.t.Context(), b.DB, `SELECT id, op, input, kind, title, why, without, ref, for_sub, rank, state, until FROM proposal WHERE state IN ('open','later') AND kind=? AND `+or(where, "1=1")+` ORDER BY id`, append([]any{kind}, args...)...)
	if err != nil {
		b.t.Fatal(err)
	}
	return ps
}

func by[O any](b *bench, sub, name string, in any) O {
	b.t.Helper()
	o, err := op.Call[O](who.With(b.t.Context(), who.Person{Sub: sub, Name: sub, Via: who.Page, Lang: "de"}), b.R, name, in)
	if err != nil {
		b.t.Fatalf("%s: %v", name, err)
	}
	return o
}

func (b *bench) row(table string, s store.Set) int64 {
	b.t.Helper()
	id, err := b.DB.Insert(b.t.Context(), table, s)
	if err != nil {
		b.t.Fatal(err)
	}
	return id
}

func from(d time.Duration) string { return store.Time(time.Now().Add(d)) }

// Before a meeting there is a card, after it one question, in the evening one more for all of them, and then none.
func TestAroundAMeeting(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Hotel Astra"})
	y := do[Company](b, "createCompany", map[string]any{"name": "Werft 9"})
	meet := func(co int64, by string, begins, ends time.Duration, more store.Set) int64 {
		s := store.Set{"company_id": co, "kind": "meeting", "dir": "both", "title": "Verkostung", "by_sub": by, "at": from(begins), "end_at": from(ends)}
		for k, v := range more {
			s[k] = v
		}
		return b.row("moment", s)
	}
	ahead := meet(x.ID, "mara", 3*time.Hour, 4*time.Hour, nil)
	b.must(b.meetings)
	b.settle()
	if ps := b.waiting(stepBrief, "ref=?", ref("moment", ahead)); len(ps) != 1 || ps[0].For != "mara" {
		t.Fatalf("before it: %+v", ps)
	}
	// Over since a moment. The words of the invitation are not what somebody told.
	was := store.Set{"at": from(-20 * time.Minute), "end_at": from(-time.Minute)}
	if err := b.DB.Update(t.Context(), "moment", ahead, was); err != nil {
		t.Fatal(err)
	}
	invited, err := b.DB.Insert(when(act(b.rule(), "readMail", "", ""), time.Now().Add(-time.Hour)), "moment", store.Set{"company_id": y.ID, "kind": "meeting", "dir": "both", "title": "Rundgang", "by_sub": "mara", "at": from(5 * time.Minute), "text": "Treffpunkt am Tor"})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.DB.Update(t.Context(), "moment", invited, store.Set{"at": from(-20 * time.Minute), "end_at": from(-2 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	meet(y.ID, "mara", -30*time.Minute, -5*time.Minute, store.Set{"state": "off"})
	meet(y.ID, "ida", -28*time.Minute, -5*time.Minute, store.Set{"text": "Sie nehmen 20 Kilo im Monat."})
	b.must(b.meetings)
	b.must(b.meetings)
	ps := b.waiting(stepAfter, "")
	if len(ps) != 2 || ps[0].For != "mara" || len(b.waiting(stepBrief, "ref=?", ref("moment", ahead))) != 0 {
		t.Fatalf("after it: %+v", ps)
	}
	by[any](b, "mara", "acceptProposal", map[string]any{"id": ps[0].ID, "changes": map[string]any{"said": "Sie wollen 25 Kilo im Monat. Ich schicke ihnen morgen das Angebot."}})
	b.settle()
	told := do[Whole](b, "getCompany", map[string]any{"id": number(mustRef(ps[0]), "company/")})
	if len(told.Promises) != 1 || told.Promises[0].Owner != "mara" || len(told.Facts) == 0 {
		t.Fatalf("what was told became %+v %+v", told.Promises, told.Facts)
	}
	b.must(b.evening)
	if ps := b.waiting(stepEvening, "for_sub='mara'"); len(ps) != 1 || len(b.waiting(stepAfter, "")) != 0 || !strings.Contains(string(ps[0].Input), "Werft 9") {
		t.Fatalf("in the evening: %+v", ps)
	}
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE proposal SET at=? WHERE kind=?`, ago(1), stepEvening); err != nil {
		t.Fatal(err)
	}
	b.must(b.evening)
	b.must(b.meetings)
	if n := len(b.waiting(stepEvening, "")) + len(b.waiting(stepAfter, "")); n != 0 {
		t.Errorf("asked a third time: %d", n)
	}
}

func mustRef(p desk.Proposal) string {
	var m Meets
	_ = json.Unmarshal(p.Input, &m)
	return ref("company", m.CompanyID)
}

// Nobody picks up: no contact, but kept, and the call is back at another time of day. The third time a mail does more.
func TestACallNobodyAnswers(t *testing.T) {
	b := start(t, true)
	x := b.named("Stadtbäckerei Harms")
	last := x.LastAt
	miss := func() Called {
		return do[Called](b, "logCall", map[string]any{"companyId": x.ID, "who": "Rolf Harms", "reached": false})
	}
	one := miss()
	if ps := b.waiting(stepCall, "ref=?", ref("company", x.ID)); one.Missed != 1 || one.Again == "" || len(ps) != 1 || ps[0].State != "later" || ps[0].Until != one.Again || !strings.Contains(string(ps[0].Input), "missed") {
		t.Fatalf("%+v %+v", one, ps)
	}
	if b.named("Stadtbäckerei Harms").LastAt != last {
		t.Error("a call nobody answered counts as contact")
	}
	b.undo("logCall")
	if len(b.cards(x.ID)) != 1 {
		t.Error("undone, the step is not back")
	}
	for i := range 3 {
		if _, _, err := b.DB.Exec(t.Context(), `UPDATE moment SET at=? WHERE company_id=? AND kind='call' AND dir='none'`, from(-time.Hour), x.ID); err != nil {
			t.Fatal(err)
		}
		if got := miss(); got.Mail != (i == 2) {
			t.Fatalf("try %d: %+v", i+1, got)
		}
	}
	b.form = func(f map[string]bool, _, text string) any {
		if f["without"] && strings.Contains(text, "We called 3 times") {
			return step{Do: "mail", Title: "Kurz schreiben", To: []string{"Rolf Harms"}, Subject: "Unser Angebot", Text: "Hallo Herr Harms, wann passt es Ihnen?", Rank: 4}
		}
		return nil
	}
	b.settle()
	if ps := b.cards(x.ID); len(ps) != 1 || ps[0].Op != "sendMail" || ps[0].For != "ida" {
		t.Fatalf("after three times: %+v", ps)
	}
	// Whoever got through tells it, and the card is done with it.
	y := b.named("Druckerei Wellenkamp")
	by[Called](b, "ben", "logCall", map[string]any{"companyId": y.ID, "who": "Uwe Wellenkamp", "reached": true, "said": "Sie nehmen 21 Kilo im Monat."})
	b.settle()
	if len(b.waiting(stepCall, "ref=?", ref("company", y.ID))) != 0 || count(b, `fact WHERE company_id=? AND value LIKE '21 kg%'`, y.ID) != 1 {
		t.Error("the call that got through is not kept")
	}
}

func TestAnotherTimeOfDay(t *testing.T) {
	b := start(t, false)
	at := func(s string) time.Time {
		d, err := time.ParseInLocation("Mon 2006-01-02 15:04", s, b.Config.Zone)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	for _, c := range []struct {
		tried []string
		want  string
	}{
		{[]string{"Tue 2026-03-03 10:20"}, "Tue 2026-03-03 14:00"},
		{[]string{"Tue 2026-03-03 10:20", "Tue 2026-03-03 14:05"}, "Wed 2026-03-04 16:30"},
		{[]string{"Fri 2026-03-06 15:40"}, "Mon 2026-03-09 09:30"},
		{[]string{"Thu 2026-04-02 15:40"}, "Tue 2026-04-07 09:30"}, // Easter
	} {
		var tried []string
		for _, s := range c.tried {
			tried = append(tried, store.Time(at(s)))
		}
		if got := b.another(tried, at(c.tried[len(c.tried)-1])); !got.Equal(at(c.want)) {
			t.Errorf("%v: %s, not %s", c.tried, got.Format("Mon 2006-01-02 15:04"), c.want)
		}
	}
}

// A customer who is quiet for clearly longer than usual gets one step, with a reason that is true, in a way the law allows.
func TestACustomerWentQuiet(t *testing.T) {
	now := time.Now()
	every := func(gap, n, since int) (out []time.Time) {
		for i := n; i >= 0; i-- {
			out = append(out, now.AddDate(0, 0, -since-i*gap))
		}
		return out
	}
	for _, c := range []struct {
		name  string
		days  []time.Time
		quiet bool
	}{
		{"every week, two weeks quiet", every(7, 10, 14), false},
		{"every week, five weeks quiet", every(7, 10, 35), true},
		{"every two months, three months quiet", every(60, 8, 90), false},
		{"hardly known, four months quiet", every(20, 1, 120), false},
		{"hardly known, seven months quiet", every(20, 1, 210), true},
	} {
		if r := beat(c.days, now); r.Quiet != c.quiet {
			t.Errorf("%s: %+v", c.name, r)
		}
	}

	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Tischlerei", "country": "DE", "sole": true, "phone": "+49 40 555"})
	do[any](b, "createPerson", map[string]any{"companyId": x.ID, "name": "Gesa Eich", "mails": []string{"gesa@eich.example"}})
	b.row("deal", store.Set{"company_id": x.ID, "title": "Werkstatt", "stage": "won", "stage_at": ago(500), "at": ago(500)})
	for i := range 12 {
		b.row("moment", store.Set{"company_id": x.ID, "kind": "mail", "dir": []string{"us", "them"}[i%2], "at": ago(50 + 10*i), "title": "Bestellung", "text": "Im Frühjahr brauchen wir eine zweite Maschine."})
	}
	if _, _, err := b.DB.Exec(t.Context(), `INSERT INTO x_read SELECT id FROM moment`); err != nil {
		t.Fatal(err)
	}
	quote, do := "Wir hätten gern neue Tassen.", "mail"
	b.form = func(f map[string]bool, _, text string) any {
		if f["occasion"] {
			if !strings.Contains(text, "- call: no") {
				t.Error("someone who works alone may not be called for advertising")
			}
			return quietStep{Do: do, Quote: quote, N: 1, Title: "Gesa an die Maschine erinnern", Why: "Sie wollte eine.", To: []string{"gesa@eich.example"}, Subject: "Maschine", Text: "Hallo Gesa, du wolltest eine zweite Maschine."}
		}
		return nil
	}
	run := func() []desk.Proposal { b.must(b.quietOnes); b.settle(); return b.cards(x.ID) }
	if ps := run(); len(ps) != 0 {
		t.Fatalf("a made up reason became a step: %+v", ps)
	}
	quote, do = "eine zweite Maschine", "call"
	if ps := run(); len(ps) != 0 {
		t.Fatalf("a call that is not allowed: %+v", ps)
	}
	do = "mail"
	ps := run()
	if len(ps) != 1 || ps[0].Op != "sendMail" || !strings.Contains(string(ps[0].Input), "widersprechen") || !strings.Contains(ps[0].Why, "Eine Mail ist hier erlaubt") || !strings.Contains(ps[0].Why, "Sonst sprecht ihr") {
		t.Fatalf("%+v", ps)
	}
	if ps := run(); len(ps) != 1 {
		t.Errorf("one reason, once: %+v", ps)
	}
}

// Customers go to a colleague with all that is open, and come back by themselves.
func TestHandingOver(t *testing.T) {
	b := start(t, true)
	owner := func(name string) string { return b.named(name).Owner }
	of := func(sub string) [3]int {
		return [3]int{count(b, `company WHERE owner=?`, sub), count(b, `proposal WHERE for_sub=? AND state='open' AND kind<>'after'`, sub), count(b, `moment WHERE by_sub=? AND kind='meeting' AND at>?`, sub, store.Now())}
	}
	mara, ben := of("mara"), of("ben")
	h := do[Handover](b, "handOver", map[string]any{"from": "mara", "to": "ben", "until": b.day(9)})
	if h.Customers != mara[0] || owner("Hotel Lotsenkoje") != "ben" || of("mara") != [3]int{} || of("ben") != [3]int{mara[0] + ben[0], mara[1] + ben[1], mara[2] + ben[2]} {
		t.Fatalf("%+v: %v %v, before %v %v", h, of("mara"), of("ben"), mara, ben)
	}
	if n := len(b.waiting(stepAfter, "for_sub='mara'")); n != 1 {
		t.Errorf("how it was is asked of the one who was there: %d", n)
	}
	b.undo("handOver")
	if of("mara") != mara || of("ben") != ben || count(b, `handover`) != 0 {
		t.Fatalf("undone: %v %v", of("mara"), of("ben"))
	}
	if c := refused(b, "handOver", map[string]any{"from": "mara", "to": "ben", "start": b.day(5), "until": b.day(3)}); c != "input" {
		t.Error(c)
	}

	// From a later day on; then that day comes, and then the last one passes.
	h = do[Handover](b, "handOver", map[string]any{"from": "mara", "to": "ben", "start": b.day(2), "until": b.day(9)})
	if h.State != "planned" || of("mara") != mara {
		t.Fatalf("too early: %+v", h)
	}
	set := func(col, v string) {
		if _, _, err := b.DB.Exec(t.Context(), `UPDATE handover SET `+col+`=?`, v); err != nil {
			t.Fatal(err)
		}
	}
	set("start", b.day(0))
	b.must(b.teamwork)
	if owner("Hotel Lotsenkoje") != "ben" {
		t.Fatal("it did not begin by itself")
	}
	// Someone new writes to Mara meanwhile: Ben has them until she is back.
	id := b.row("company", store.Set{"name": "Neu", "at": store.Now()})
	b.row("moment", store.Set{"company_id": id, "kind": "mail", "dir": "them", "at": store.Now(), "by_sub": "mara", "text": "Hallo"})
	b.must(b.belongs)
	if o := owner("Neu"); o != "ben" {
		t.Fatalf("new ones go to %q", o)
	}
	// One that is given to somebody else in between stays there.
	do[any](b, "handOver", map[string]any{"companyId": b.named("Backstube Flutlicht").ID, "to": "jonas"})
	set("until", b.day(-1))
	b.must(b.teamwork)
	if owner("Hotel Lotsenkoje") != "mara" || owner("Neu") != "mara" || owner("Backstube Flutlicht") != "jonas" || owner("Druckerei Wellenkamp") != "ben" {
		t.Fatalf("back: %s %s %s %s", owner("Hotel Lotsenkoje"), owner("Neu"), owner("Backstube Flutlicht"), owner("Druckerei Wellenkamp"))
	}

	// Nobody knows for how long: it ends when somebody says so, also when the stand-in was away in between.
	h = do[Handover](b, "handOver", map[string]any{"from": "mara", "to": "jonas", "away": true})
	set("start", b.day(-400))
	b.must(b.teamwork)
	do[any](b, "handOver", map[string]any{"from": "jonas", "to": "ben", "away": true})
	if owner("Hotel Lotsenkoje") != "ben" {
		t.Fatalf("both are away, and %s has them", owner("Hotel Lotsenkoje"))
	}
	if c := refused(b, "handOver", map[string]any{"from": "ben", "to": "jonas", "away": true}); c != "away-too" {
		t.Error(c)
	}
	do[any](b, "endHandover", map[string]any{"id": h.ID})
	if o := owner("Hotel Lotsenkoje"); o != "mara" {
		t.Errorf("Mara is back, and %s has them", o)
	}
}

// For good, somebody's customers are shared: each to whoever knows them, the rest to whoever has the fewest.
func TestSharingForGood(t *testing.T) {
	b := start(t, false)
	var ids []int64
	for i, by := range []string{"mara", "mara", "", "", "", ""} {
		id := b.row("company", store.Set{"name": "Firma " + itoa(i), "owner": []string{"jonas", ""}[i/5], "at": store.Now()})
		if ids = append(ids, id); by != "" {
			b.row("moment", store.Set{"company_id": id, "kind": "mail", "dir": "us", "at": store.Now(), "by_sub": by, "text": "Hallo"})
		}
		b.row("promise", store.Set{"company_id": id, "text": "Anrufen", "ours": 1, "owner": []string{"jonas", ""}[i/5], "state": "open", "at": store.Now()})
	}
	b.row("company", store.Set{"name": "Von Ben", "owner": "ben", "at": store.Now()})
	b.row("company", store.Set{"name": "Von Mara", "owner": "mara", "at": store.Now()})
	s := do[Split](b, "getSplit", map[string]any{"from": "Jonas"})
	if len(s.Shares) != 2 || s.Customers != 5 || s.Shares[0].To != "ben" || s.Shares[0].Customers != 3 || s.Shares[1].Known != 2 || s.Shares[1].Customers != 2 {
		t.Fatalf("Ida looks after nobody, so she is not asked: %+v", s)
	}
	// On the day he leaves, not before.
	h := do[Handover](b, "handOver", map[string]any{"from": "jonas", "start": b.day(3)})
	if h.State != "planned" || h.ToName == "" || len(h.Among) != 2 || count(b, `company WHERE owner='jonas'`) != 5 {
		t.Fatalf("%+v", h)
	}
	h = do[Handover](b, "handOver", map[string]any{"from": "jonas", "among": []string{"mara", "ben"}})
	if h.Customers != 5 || len(h.Shares) != 2 || count(b, `company WHERE owner='ben'`) != 4 || count(b, `promise WHERE owner='mara'`) != 2 || count(b, `promise WHERE owner='jonas'`) != 0 || count(b, `handover WHERE state='planned'`) != 0 {
		t.Fatalf("%+v", h)
	}
	b.undo("handOver")
	if count(b, `company WHERE owner='jonas'`) != 5 || count(b, `promise WHERE owner='jonas'`) != 5 {
		t.Fatal("undone")
	}
	// What nobody looks after goes to somebody the same way.
	if h = do[Handover](b, "handOver", map[string]any{"from": "nobody", "to": "Ida"}); h.Customers != 1 || count(b, `company WHERE owner='ida'`) != 1 || count(b, `promise WHERE owner='ida'`) != 1 {
		t.Fatalf("%+v", h)
	}
	if c := refused(b, "handOver", map[string]any{"from": "nobody", "to": "Ida", "away": true}); c != "input" {
		t.Error(c)
	}
}

// When a colleague is gone, an admin gets one card, with whoever knows these customers best.
func TestAColleagueIsGone(t *testing.T) {
	b := start(t, false)
	b.row("kit_person", store.Set{"sub": "tom", "username": "tom", "name": "Tom Weiler", "active": 0})
	for _, n := range []string{"Eins", "Zwei"} {
		id := b.row("company", store.Set{"name": n, "owner": "tom", "at": store.Now()})
		b.row("moment", store.Set{"company_id": id, "kind": "mail", "dir": "us", "at": store.Now(), "by_sub": "ben", "text": "Hallo"})
	}
	b.must(b.orphans)
	b.must(b.orphans)
	ps := b.waiting("handOver", "")
	if len(ps) != 1 || ps[0].For != "ida" || !strings.Contains(ps[0].Title, "Tom Weiler") || !strings.Contains(string(ps[0].Input), `"to":"ben"`) {
		t.Fatalf("%+v", ps)
	}
	do[any](b, "acceptProposal", map[string]any{"id": ps[0].ID})
	if n := count(b, `company WHERE owner='ben'`); n != 2 {
		t.Errorf("Ben has %d", n)
	}
	// A tap on the card puts somebody else beside the one who was proposed.
	b.undo("handOver")
	do[any](b, "acceptProposal", map[string]any{"id": ps[0].ID, "changes": map[string]any{"to": "", "among": []string{"jonas"}}})
	if n := count(b, `company WHERE owner='jonas'`); n != 2 {
		t.Errorf("Jonas has %d", n)
	}
}

// Whoever writes with a company looks after it. What a person set stays.
func TestWhoLooksAfterThem(t *testing.T) {
	b := start(t, false)
	id := b.row("company", store.Set{"name": "Neu", "at": store.Now()})
	mail := func(by, dir string) {
		b.row("moment", store.Set{"company_id": id, "kind": "mail", "dir": dir, "at": store.Now(), "by_sub": by, "text": "Hallo"})
		x, _ := b.company(b.rule(), id)
		b.must(func(ctx context.Context) error { return b.whose(ctx, x) })
	}
	is := func(want string) {
		t.Helper()
		if o := b.named("Neu").Owner; o != want {
			t.Errorf("it is %q, not %q", o, want)
		}
	}
	mail("ida", "them")
	is("ida")
	mail("ben", "us")
	is("ben")
	mail("mara", "us")
	is("ben")
	do[any](b, "updateCompany", map[string]any{"id": id, "owner": "jonas"})
	mail("ben", "us")
	is("jonas")
}

// What is likely to come in is counted from their own deals, with the honest range.
func TestHowWeStand(t *testing.T) {
	if low, likely, high := spread([]bet{{100, .5}, {100, .5}}); low != 0 || likely != 100 || high != 200 {
		t.Errorf("two coins: %d %d %d", low, likely, high)
	}
	if low, _, high := spread([]bet{{100, .95}, {300, .02}}); low != 100 || high != 100 {
		t.Errorf("nearly sure and hardly: %d %d", low, high)
	}
	b := start(t, false)
	o := do[Outlook](b, "getOutlook", nil)
	if len(o.Usual) < 5 || o.Chances[3].Learned || o.High != 0 {
		t.Fatalf("empty: %+v", o)
	}
	x := do[Company](b, "createCompany", map[string]any{"name": "Astra"})
	deal := func(stage string, days int, more store.Set) int64 {
		s := store.Set{"company_id": x.ID, "title": "Kaffee", "stage": "offer", "amount": 10000, "per": "month", "stage_at": ago(days + 10), "at": ago(days + 10)}
		for k, v := range more {
			s[k] = v
		}
		id := b.row("deal", s)
		if stage != "offer" {
			if err := b.DB.Update(t.Context(), "deal", id, store.Set{"stage": stage, "stage_at": ago(days)}); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	for range 6 {
		deal("won", 40, nil)
	}
	for range 2 {
		deal("lost", 70, store.Set{"reason": "Preis"})
	}
	open := deal("offer", 1, store.Set{"close_on": b.day(3)})
	o = do[Outlook](b, "getOutlook", nil)
	if k := o.Chances[3]; !k.Learned || k.Percent != 75 || k.Of != 8 || k.Days != 10 {
		t.Errorf("six of eight were won: %+v", k)
	}
	if o.Coming[5].Sure != 60000 || o.Coming[5].High != 10000 || o.Coming[5].Low != 0 || o.Coming[5].Likely != 7500 || o.Likely != 90000 {
		t.Errorf("coming: %+v, %d", o.Coming[5], o.Likely)
	}
	if len(o.Why) != 1 || o.Why[0].Reason != "Preis" || len(o.Why[0].Deals) != 2 || o.Usual[0] != "Preis" || o.Before == 0 {
		t.Errorf("why: %+v %v", o.Why, o.Usual)
	}
	// Lost by hand: nobody has said why yet, and one word is enough. An undo leaves no trace in what moved.
	do[Deal](b, "updateDeal", map[string]any{"id": open, "stage": "lost"})
	if o = do[Outlook](b, "getOutlook", nil); len(o.Unsaid) != 1 || len(o.Moved) != 1 || o.Moved[0].From != "offer" {
		t.Errorf("lost: %+v %+v", o.Unsaid, o.Moved)
	}
	b.undo("updateDeal")
	if n := count(b, `x_step WHERE deal_id=?`, open); n != 1 {
		t.Errorf("the undone step is still history: %d", n)
	}
}

// Why a deal was lost is read from their words, with the sentence. A made up one does not count.
func TestWhyItWasLost(t *testing.T) {
	b := start(t, true)
	x := b.named("Kanzlei Brandis & Partner")
	quote := "Das war uns zu weit weg."
	b.form = func(f map[string]bool, _, text string) any {
		if f["keptIds"] {
			l := demoRead(text)
			l.Deal.Stage, l.Deal.Why, l.Deal.Reason, l.Deal.Quote, l.Deal.N = "lost", "Zu teuer", "Preis", quote, 1
			return l
		}
		return nil
	}
	tell := func() Deal {
		do[any](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "call", "text": "Frau Wolter sagt ab, es ist ihnen zu teuer."})
		b.settle()
		return do[Whole](b, "getCompany", map[string]any{"id": x.ID}).Deals[0]
	}
	if d := tell(); d.Stage != Lost || d.Reason != "" {
		t.Fatalf("%+v", d)
	}
	quote = "es ist ihnen zu teuer"
	d := tell()
	if d.Reason != "Preis" || d.Quote == "" || d.MomentID == nil {
		t.Fatalf("%+v", d)
	}
	// Another word from a person counts, and that sentence no longer proves it.
	if d = do[Deal](b, "updateDeal", map[string]any{"id": d.ID, "reason": "Zeitpunkt"}); d.Reason != "Zeitpunkt" || d.Quote != "" || d.MomentID != nil {
		t.Errorf("%+v", d)
	}
}
