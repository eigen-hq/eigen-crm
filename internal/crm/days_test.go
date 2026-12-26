package crm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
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

// The summary of a talk leaves out what was agreed in it, and that is what one has to know on the way there.
func TestAMeetingSaysWhatWasAgreed(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Fahrradladen Kettler"})
	talk := do[Moment](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "call", "at": from(-8 * 24 * time.Hour), "title": "Telefonat mit Dieter Kettler",
		"text": "Er will seine Werkstatt vergrößern. Vereinbart: Ich bringe zum Termin eine Skizze mit, und er sucht den Lageplan heraus. Es war laut."})
	b.row("moment", store.Set{"company_id": x.ID, "kind": "mail", "dir": "them", "at": from(-24 * time.Hour), "title": "Bis morgen", "text": "Wie vereinbart bis morgen. Danke!"})
	m := do[Moment](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "meeting", "at": from(40 * time.Minute), "title": "Anbau besprechen"})
	ready := func() Ready { return do[Ready](b, "getMeeting", map[string]any{"id": m.ID}) }
	if r := ready(); r.Agreed == nil || r.Agreed.MomentID != talk.ID || r.Agreed.Text != "Ich bringe zum Termin eine Skizze mit, und er sucht den Lageplan heraus." || r.Last == nil || r.Last.ID == talk.ID {
		t.Errorf("%+v %+v", r.Agreed, r.Last)
	}
	// What a promise was read from counts too, wherever it stands.
	mail := b.row("moment", store.Set{"company_id": x.ID, "kind": "mail", "dir": "them", "at": from(-time.Hour), "title": "Der Plan", "text": "Guten Tag. Ich bringe den Plan auf Papier mit. Bis gleich."})
	b.row("promise", store.Set{"company_id": x.ID, "moment_id": mail, "ours": 0, "text": "Bringt den Plan mit", "quote": "Ich bringe den Plan auf Papier mit", "at": from(-time.Hour)})
	if r := ready(); r.Agreed == nil || r.Agreed.MomentID != mail || r.Agreed.Text != "Ich bringe den Plan auf Papier mit." {
		t.Errorf("%+v", r.Agreed)
	}
	// It begins soon: its card is there at once, not with the next look at the clock.
	b.settle()
	if len(b.waiting(stepBrief, "ref=?", ref("moment", m.ID))) != 1 {
		t.Error("in forty minutes, and nothing is prepared")
	}
}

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

// Told in a car park: it comes later than it was said, settles what asked for it, and what was only spoken is written down here.
func TestToldLater(t *testing.T) {
	b := start(t, false)
	b.AI.Speech, b.AI.HTTP = "speech", &http.Client{Transport: heard{b.AI.HTTP.Transport}}
	x := do[Company](b, "createCompany", map[string]any{"name": "Hotel Astra"})
	y := do[Company](b, "createCompany", map[string]any{"name": "Werft 9"})
	meet := func(co int64, begins time.Duration) int64 {
		return b.row("moment", store.Set{"company_id": co, "kind": "meeting", "dir": "both", "title": "Verkostung", "by_sub": "mara", "at": from(begins), "end_at": from(begins + 30*time.Minute)})
	}
	b.settle() // the clock has looked, and does not look at the same time as this test
	one, two, ahead := meet(x.ID, -40*time.Minute), meet(y.ID, -2*time.Hour), meet(y.ID, time.Hour)
	b.must(b.meetings)
	if len(b.waiting(stepAfter, "")) != 2 {
		t.Fatal("nobody asked")
	}
	tell := func(m ...map[string]any) {
		t.Helper()
		ctx := who.With(op.Pressed(t.Context(), time.Now().Add(-time.Minute)), who.Person{Sub: "mara", Name: "Mara", Via: who.Page, Lang: "de"})
		if _, err := op.Call[Moments](ctx, b.R, "logMeetings", map[string]any{"meetings": m}); err != nil {
			t.Fatal(err)
		}
	}
	tell(map[string]any{"momentId": one, "said": "Sie wollen 25 Kilo im Monat."})
	if ps := b.waiting(stepAfter, ""); len(ps) != 1 || mustRef(ps[0]) != ref("company", y.ID) {
		t.Fatalf("still asked: %+v", ps)
	}
	b.undo("logMeetings")
	if len(b.waiting(stepAfter, "")) != 2 {
		t.Fatal("undone, the question is not back")
	}
	// In the evening one question is left for both, and it stays until both are told.
	b.must(b.evening)
	tape, err := b.Files.Put(who.With(t.Context(), who.Person{Sub: "mara", Name: "Mara", Via: who.Page}), "Aufnahme.webm", strings.NewReader("spoken"))
	if err != nil {
		t.Fatal(err)
	}
	tell(map[string]any{"momentId": one, "said": "Es war gut.", "recordings": []int64{tape.ID}})
	if ps := b.waiting(stepEvening, ""); len(ps) != 1 || strings.Contains(string(ps[0].Input), "Astra") || !strings.Contains(string(ps[0].Input), "Werft 9") {
		t.Fatalf("in the evening: %+v", ps)
	}
	b.settle()
	if n := count(b, `moment WHERE id=? AND text=?`, one, "Es war gut.\n\nSie nehmen 40 Kilo im Monat."); n != 1 {
		t.Error("the recording is not written down")
	}
	if n := count(b, `fact WHERE company_id=? AND value LIKE '40 kg%'`, x.ID); n != 1 {
		t.Error("nobody read what was spoken")
	}
	if n := count(b, `kit_file WHERE id=?`, tape.ID); n != 0 {
		t.Error("the recording stays")
	}
	tell(map[string]any{"momentId": two, "off": true})
	if len(b.waiting(stepEvening, "")) != 0 {
		t.Error("asked again for what was told")
	}
	if code := refused(b, "logMeetings", map[string]any{"meetings": []any{map[string]any{"momentId": ahead, "said": "gut"}}}); code != "input" {
		t.Errorf("told before it was: %s", code)
	}
}

// heard is a speech model beside the others.
type heard struct{ http.RoundTripper }

func (h heard) RoundTrip(r *http.Request) (*http.Response, error) {
	if strings.HasSuffix(r.URL.Path, "/audio/transcriptions") {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"text":"Sie nehmen 40 Kilo im Monat."}`)), Request: r}, nil
	}
	return h.RoundTripper.RoundTrip(r)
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
		return [3]int{count(b, `company WHERE owner=?`, sub), count(b, `proposal WHERE for_sub=? AND state='open' AND kind NOT IN ('after','tomorrow')`, sub), count(b, `moment WHERE by_sub=? AND kind='meeting' AND at>?`, sub, store.Now())}
	}
	mara, ben := of("mara"), of("ben")
	b.row("proposal", store.Set{"kind": stepTomorrow, "title": "Dein Tag morgen", "for_sub": "mara", "ref": "tomorrow/mara", "input": `{"day":"` + b.day(1) + `"}`, "at": store.Now()})
	h := do[Handover](b, "handOver", map[string]any{"from": "mara", "to": "ben", "until": b.day(9)})
	if h.Customers != mara[0] || owner("Hotel Lotsenkoje") != "ben" || of("mara") != [3]int{} || of("ben") != [3]int{mara[0] + ben[0], mara[1] + ben[1], mara[2] + ben[2]} {
		t.Fatalf("%+v: %v %v, before %v %v", h, of("mara"), of("ben"), mara, ben)
	}
	if n := len(b.waiting(stepTomorrow, "for_sub='mara'")); n != 0 {
		t.Errorf("whoever is away is shown a day of theirs tomorrow: %d", n)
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
	// This year is held against the same days of the last one, whatever day it is.
	was := *o.Years
	now := time.Now().In(b.Config.Zone)
	same := now.AddDate(-1, 0, 0)
	if same.Month() != now.Month() { // 29 February
		same = same.AddDate(0, 0, -1)
	}
	old := deal("won", 0, store.Set{"amount": 700000, "per": "once"})
	if err := b.DB.Update(t.Context(), "deal", old, store.Set{"stage_at": store.Time(same)}); err != nil {
		t.Fatal(err)
	}
	later := deal("won", 0, store.Set{"amount": 5, "per": "once"})
	if err := b.DB.Update(t.Context(), "deal", later, store.Set{"stage_at": store.Time(same.AddDate(0, 0, 1))}); err != nil {
		t.Fatal(err)
	}
	both := do[Outlook](b, "getOutlook", nil).Years
	if both.This.In != now.Year() || both.This.Wins+both.Last.Wins < was.This.Wins+was.Last.Wins+1 || both.Same.Once != 700000 || both.Same.Wins != was.Same.Wins+1 {
		t.Errorf("this year beside the last: %+v, before %+v", both, was)
	}
	for _, id := range []int64{old, later} {
		if _, _, err := b.DB.Exec(t.Context(), `DELETE FROM deal WHERE id=?`, id); err != nil {
			t.Fatal(err)
		}
	}
	if k := o.Chances[3]; !k.Learned || k.Percent != 75 || k.Of != 8 || k.Days != 10 {
		t.Errorf("six of eight were won: %+v", k)
	}
	if o.Coming[5].Sure != 60000 || o.Coming[5].High != 10000 || o.Coming[5].Low != 0 || o.Coming[5].Likely != 7500 || o.Likely != 90000 {
		t.Errorf("coming: %+v, %d", o.Coming[5], o.Likely)
	}
	if len(o.Why) != 1 || o.Why[0].Reason != "Preis" || len(o.Why[0].Deals) != 2 || o.Usual[0] != "Preis" || o.Before.Year == 0 || o.Before.Once != 0 {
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
	// What comes once is a number of its own.
	once := deal("offer", 1, store.Set{"title": "Schulung", "amount": 650000, "per": "once", "close_on": b.day(3)})
	if o = do[Outlook](b, "getOutlook", nil); o.High != 120000 || o.Once.High != 650000 || o.Coming[5].High != 10000 {
		t.Errorf("once and yearly are mixed: %d %+v %+v", o.High, o.Once, o.Coming[5])
	}
	// A later day shows, with the one before. A chance falls with silence, and with a day that has passed; while they rest as agreed it does not.
	do[Deal](b, "updateDeal", map[string]any{"id": once, "closeOn": b.day(60)})
	if o = do[Outlook](b, "getOutlook", nil); len(o.Moved) != 1 || o.Moved[0].What != moveSlipped || o.Moved[0].WasOn != b.day(3) {
		t.Errorf("slipped: %+v", o.Moved)
	}
	for _, x := range []struct {
		days    int
		more    store.Set
		percent int
		less    []Less
	}{{0, store.Set{"close_on": b.day(-1)}, 37, []Less{lessLate}}, {10, nil, 37, []Less{lessQuiet}}, {10, store.Set{"rest_until": b.day(9)}, 75, nil}, {10, store.Set{"close_on": b.day(-1)}, 18, []Less{lessQuiet, lessLate}}} {
		id := deal("offer", x.days, x.more)
		ds := do[Pipeline](b, "listDeals", nil).Deals
		d := ds[slices.IndexFunc(ds, func(d Deal) bool { return d.ID == id })]
		if d.Percent != x.percent || !slices.Equal(d.Less, x.less) {
			t.Errorf("%+v: %d %% %v", x, d.Percent, d.Less)
		}
		if err := b.DB.Delete(t.Context(), "deal", id); err != nil {
			t.Fatal(err)
		}
	}
	// A list says neither since when nor how far: what was decided counts as having had an offer, what is open is no 700,000 days old.
	y := do[Company](b, "createCompany", map[string]any{"name": "Aus der Liste"})
	b.row("deal", store.Set{"company_id": y.ID, "title": "Alt", "stage": "lost", "stage_at": ago(100), "at": store.Now()})
	b.row("deal", store.Set{"company_id": y.ID, "title": "Offen", "stage": "talking", "stage_at": "", "at": store.Now()})
	if o = do[Outlook](b, "getOutlook", nil); o.Chances[3].Of != 9 || o.Chances[3].Percent != 67 || len(o.Stuck) != 0 {
		t.Errorf("from a list: %+v %+v", o.Chances[3], o.Stuck)
	}
	// Whoever has been silent for twice as long as usual counts as not won, though nobody said so.
	b.row("deal", store.Set{"company_id": y.ID, "title": "Still", "stage": "offer", "stage_at": ago(60), "at": ago(60)})
	if o = do[Outlook](b, "getOutlook", nil); o.Chances[3].Of != 10 || o.Chances[3].Percent != 60 || o.Stuck[0].Days != 60 {
		t.Errorf("silent: %+v %+v", o.Chances[3], o.Stuck)
	}
}

// What was won runs until its end. Before it somebody talks with them, after it it no longer counts, and it was won all the same.
func TestWhatRuns(t *testing.T) {
	if noticeBy("2027-05-31", "3 months") != "2027-02-28" || noticeBy("2027-03-31", "1 month") != "2027-02-28" || noticeBy("2027-03-31", "6 weeks") != "2027-02-17" || noticeBy("2027-03-31", "soon") != "" {
		t.Error("the last day for a notice is wrong")
	}
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Café Lind", "phone": "+49 40 1"})
	a := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee", "stage": "won", "amount": 10000, "per": "month", "runsUntil": b.day(60), "notice": "4 weeks"})
	do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Maschine", "stage": "won", "amount": 90000, "per": "year"})
	do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Zweiter Laden", "stage": "offer", "amount": 500000, "per": "month"})
	named := func() Company {
		return do[Companies](b, "findCompanies", map[string]any{"only": "customers"}).Companies[0]
	}
	if k := named(); k.Stage != Won || *k.Amount != 210000 || k.Per != Yearly || k.Beside != Offer {
		t.Errorf("a customer with more under way: %+v", k)
	}
	if o := do[Outlook](b, "getOutlook", nil); o.Pays.Year != 210000 || o.Coming[0].Sure != 17500 || o.Coming[5].Sure != 7500 {
		t.Errorf("it goes on beyond its end: %+v %+v", o.Pays, o.Coming)
	}
	// The call lies there in time, once.
	b.must(b.contracts)
	b.must(b.contracts)
	if ps := b.waiting(stepCall, "ref=?", ref("deal", a.ID)); len(ps) != 1 || !strings.Contains(ps[0].Why, "nicht von selbst") {
		t.Fatalf("no call before the end: %+v", ps)
	}
	do[Deal](b, "updateDeal", map[string]any{"id": a.ID, "runsUntil": b.day(400)})
	b.must(b.contracts)
	if ps := b.waiting(stepCall, "ref=?", ref("deal", a.ID)); len(ps) != 0 {
		t.Errorf("it goes on, and the call is still there: %+v", ps)
	}
	// One that goes on by itself does, by as much as was agreed.
	if err := b.DB.Update(t.Context(), "deal", a.ID, store.Set{"runs_until": "2026-01-31", "renews": 12}); err != nil {
		t.Fatal(err)
	}
	b.must(b.contracts)
	if d := do[Whole](b, "getCompany", map[string]any{"id": x.ID}); !strings.HasSuffix(d.Deals[len(d.Deals)-1].RunsUntil, "-01-31") || d.Deals[len(d.Deals)-1].RunsUntil < b.day(0) {
		t.Errorf("it did not go on: %+v", d.Deals)
	}
	// They stop: read from their mail, with the sentence. The win stays in the past.
	m := b.row("moment", store.Set{"company_id": x.ID, "kind": "mail", "dir": "them", "at": store.Now(), "title": "Kündigung", "text": "Wir kündigen zum Monatsende, es ist uns zu teuer.", "state": "here"})
	var l learned
	l.Terms.Leaves, l.Terms.Until, l.Terms.Why, l.Terms.Quote = true, b.day(-2), "Preis", "Wir kündigen zum Monatsende"
	at, _ := b.moment(t.Context(), m)
	k, _ := b.company(t.Context(), x.ID)
	if err := b.termsFrom(b.rule(), k, &at, l); err != nil || count(b, `deal WHERE left_why<>''`) != 0 {
		t.Errorf("two things run, and nobody said which: %v", err)
	}
	if err := b.DB.Delete(t.Context(), "deal", a.ID+1); err != nil {
		t.Fatal(err)
	}
	if err := b.termsFrom(b.rule(), k, &at, l); err != nil {
		t.Fatal(err)
	}
	o := do[Outlook](b, "getOutlook", nil)
	if o.Pays.Year != 0 || len(o.Gone) != 1 || o.Gone[0].LeftWhy != "Preis" || o.Gone[0].Quote != "" || o.Months[6].Won != 210000-90000 || o.Sources[0].Won != 1 || o.Sources[0].Still != 0 {
		t.Errorf("they left: %+v %+v %+v", o.Pays, o.Gone, o.Months[6])
	}
	if k, _ = b.company(t.Context(), x.ID); k.Stage != Offer || k.Left != b.day(-2) {
		t.Errorf("no customer any more, with an offer: %+v", k)
	}
}

// A goal is said once, and from then on the outlook answers it. What was expected of a month is kept when it begins.
func TestLongSilent(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Café Stille"})
	for i := range 4 {
		d := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Geschäft " + itoa(i), "stage": "talking", "amount": 10000, "per": "month"})
		if i < 3 {
			if err := b.DB.Update(t.Context(), "deal", d.ID, store.Set{"at": ago(200), "stage_at": ago(200)}); err != nil {
				t.Fatal(err)
			}
		}
	}
	p := do[Pipeline](b, "listDeals", nil)
	for _, d := range p.Deals {
		if old := d.StageAt < ago(100); d.Silent != old || old && (d.Percent != 1 || d.Stuck != 200) || d.On < b.day(0) {
			t.Errorf("%s: %+v", d.Title, d)
		}
	}
	// One card for all of them, once; what is done on the page answers it.
	b.must(b.silent)
	b.must(b.silent)
	ps := b.waiting("closeDeals", "")
	if len(ps) != 1 {
		t.Fatalf("%d cards", len(ps))
	}
	var in struct{ IDs []int64 }
	if err := json.Unmarshal(ps[0].Input, &in); err != nil || len(in.IDs) != 3 {
		t.Fatalf("%v %s", err, ps[0].Input)
	}
	if out := do[Ended](b, "closeDeals", map[string]any{"ids": in.IDs}); out.Ended != 3 || len(b.waiting("closeDeals", "")) != 0 {
		t.Errorf("%+v, and the card still asks", out)
	}
	if p = do[Pipeline](b, "listDeals", nil); p.Open.Year != 120000 || p.Lost90 != 3 || count(b, `deal WHERE stage='lost' AND reason='Keine Antwort'`) != 3 {
		t.Errorf("%+v %d", p.Open, p.Lost90)
	}
}

func TestGoalAndForecast(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Astra", "owner": "ben"})
	y := do[Company](b, "createCompany", map[string]any{"name": "Barke"})
	deal := func(c Company, title, stage string, amount int, per string) Deal {
		return do[Deal](b, "createDeal", map[string]any{"companyId": c.ID, "title": title, "stage": stage, "amount": amount, "per": per, "closeOn": b.day(0)})
	}
	deal(x, "Haus", "won", 100000, "month")
	deal(x, "Bar", "offer", 50000, "month")
	deal(y, "Laden", "offer", 100000, "month")
	deal(y, "Schulung", "offer", 900000, "once")
	if o := do[Outlook](b, "getOutlook", nil); o.Goal != nil {
		t.Errorf("nobody set a goal: %+v", o.Goal)
	}
	do[Aims](b, "setGoal", map[string]any{"goals": []map[string]any{{"amount": 6000000}, {"owner": "ben", "amount": 2000000}}})
	o := do[Outlook](b, "getOutlook", nil)
	if g := o.Goal; g == nil || g.Won != 1200000 || g.Coming.Likely != 1080000 || g.Missing != 3720000 || len(g.Close) != 2 || g.Close[0].Company != "Barke" || g.Short != 3000000 || len(g.People) != 1 || g.People[0].Likely != 360000 {
		t.Errorf("the goal of all: %+v", o.Goal)
	}
	if o = do[Outlook](b, "getOutlook", map[string]any{"owner": "ben"}); o.Goal == nil || o.Goal.Amount != 2000000 || o.Goal.Won != 1200000 || o.High != 600000 || o.Once.High != 0 {
		t.Errorf("Ben's: %+v %d", o.Goal, o.High)
	}
	b.undo("setGoal")
	if count(b, "goal") != 0 {
		t.Error("the goal is still there")
	}
	// Last month: one was expected and is open, one came and nobody had expected it.
	now := time.Now().In(b.Config.Zone)
	last := time.Date(now.Year(), now.Month(), 0, 12, 0, 0, 0, now.Location())
	was := b.row("deal", store.Set{"company_id": y.ID, "title": "Büro", "stage": "won", "amount": 20000, "per": "month", "stage_at": store.Time(last), "at": store.Time(last)})
	ds := do[Pipeline](b, "listDeals", nil).Deals
	if _, _, err := b.DB.Exec(t.Context(), `INSERT INTO x_forecast VALUES (?,?,100000,'month',60)`, last.Format("2006-01"), ds[slices.IndexFunc(ds, func(d Deal) bool { return d.Title == "Laden" })].ID); err != nil {
		t.Fatal(err)
	}
	all, err := b.dealsWhere(t.Context(), `WHERE d.id>0`)
	if err != nil {
		t.Fatal(err)
	}
	fs, _ := store.All[foreseen](t.Context(), b.DB, `SELECT * FROM x_forecast`)
	b.must(func(ctx context.Context) error { return b.report(ctx, last.Format("2006-01"), all, fs, Expected{}) })
	ps := b.waiting(stepForecast, "")
	if len(ps) == 0 {
		t.Fatal("no report")
	}
	if why := words.Read(ps[0].Why, "de"); !strings.Contains(why, "Erwartet waren bis zu 12.000 € im Jahr. Gekommen sind 2.400 € im Jahr.") || !strings.Contains(why, "nicht damit gerechnet") && !strings.Contains(why, "ohne dass wir damit gerechnet hatten") || !strings.Contains(why, "Noch nicht entschieden") {
		t.Errorf("deal %d: %s", was, why)
	}
	if o = do[Outlook](b, "getOutlook", nil); o.Months[5].Before == nil || o.Months[5].Before.Year.High != 1200000 {
		t.Errorf("the month does not say what was expected: %+v", o.Months[5])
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

// A day moves in one go, with what is overdue, and comes back in one go. What others count on stays.
func TestADayIsPutOff(t *testing.T) {
	b := start(t, false)
	x := b.row("company", store.Set{"name": "Hafenkante", "owner": "ida", "at": store.Now()})
	card := func(title string, s store.Set) int64 {
		v := store.Set{"op": "", "kind": stepCall, "title": title, "input": "{}", "ref": ref("company", x), "for_sub": "ida", "state": "open", "at": store.Now(), "by_sub": ""}
		for k, x := range s {
			v[k] = x
		}
		return b.row("proposal", v)
	}
	meet := b.row("moment", store.Set{"company_id": x, "kind": "meeting", "dir": "none", "title": "Verkostung", "at": from(30 * time.Minute), "by_sub": "ida", "state": "here"})
	open, keep := card("Anrufen", nil), card("Bleibt hier", nil)
	brief, bens, anyones := card("Dein Termin", store.Set{"kind": stepBrief, "ref": ref("moment", meet)}), card("Bens", store.Set{"for_sub": "ben"}), card("Wer zuerst kommt", store.Set{"for_sub": ""})
	due := func(day string, owner string) int64 {
		return b.row("promise", store.Set{"company_id": x, "ours": 1, "text": "Muster schicken", "due": day, "owner": owner, "at": store.Now()})
	}
	late, next, his := due(b.day(-3), "ida"), due(b.day(2), "ida"), due(b.day(0), "ben")
	to := b.day(7)
	out := do[PutOff](b, "postponeDay", map[string]any{"to": to, "except": []int64{keep}})
	if len(out.Steps) != 1 || out.Steps[0] != "Anrufen" || len(out.Promises) != 1 || len(out.Meetings) > 1 || !strings.Contains(out.Note, "Ein Schritt und eine Zusage kommen am ") {
		t.Errorf("%+v", out)
	}
	at := func(id int64) string {
		s, _ := store.One[string](t.Context(), b.DB, `SELECT state||' '||until FROM proposal WHERE id=?`, id)
		return s
	}
	for id, want := range map[int64]string{open: "later ", keep: "open ", brief: "open ", bens: "open ", anyones: "open "} {
		if s := at(id); !strings.HasPrefix(s, want) {
			t.Errorf("card %d is %q, not %q", id, s, want)
		}
	}
	if count(b, `promise WHERE due=? AND id=?`, to, late) != 1 || count(b, `promise WHERE due=? AND id IN (?,?)`, to, next, his) != 0 {
		t.Error("the wrong promises moved")
	}
	b.undo("postponeDay")
	if at(open) != "open " || count(b, `promise WHERE due=? AND id=?`, b.day(-3), late) != 1 {
		t.Error("not taken back whole")
	}
	// Then the day it came back to moves on.
	do[PutOff](b, "postponeDay", map[string]any{"to": to})
	if out = do[PutOff](b, "postponeDay", map[string]any{"day": to, "to": b.day(9)}); len(out.Steps) != 2 || len(out.Promises) != 1 || len(out.Meetings) != 0 {
		t.Errorf("%+v", out)
	}
	for _, in := range []map[string]any{{"to": b.day(0)}, {"day": b.day(-1), "to": b.day(1)}, {"day": to, "to": b.day(3)}} {
		if c := refused(b, "postponeDay", in); c != "input" {
			t.Error(in, c)
		}
	}
}

// TestOldContactsGo: who has not been in touch for years is laid out once a year to delete, those who bought much later.
func TestOldContactsGo(t *testing.T) {
	b := start(t, false)
	add := func(name, owner string, years int, stage, per string) int64 {
		x := do[Company](b, "createCompany", map[string]any{"name": name, "owner": owner, "person": "Kim " + name, "mail": "kim@" + strings.ToLower(name) + ".example"})
		at := store.Time(time.Now().AddDate(-years, 0, 0))
		if stage != "" {
			do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee", "stage": stage, "amount": 5000, "per": per})
		}
		for _, q := range []string{`UPDATE company SET at=?1 WHERE id=?2`, `UPDATE moment SET at=?1 WHERE company_id=?2`} {
			if _, _, err := b.DB.Exec(t.Context(), q, at, x.ID); err != nil {
				t.Fatal(err)
			}
		}
		return x.ID
	}
	gone, kept := add("Alt", "", 5, "", ""), add("Uralt", "", 5, "lost", "month")
	add("Jung", "", 1, "", "")
	add("Kaufte", "", 5, "won", "once")
	add("Zahlt", "", 12, "won", "month")
	add("Offen", "", 5, "offer", "month")
	long := add("Damals", "", 12, "won", "once")
	bens := add("Bens", "ben", 5, "", "")
	do[any](b, "noteConsent", map[string]any{"id": do[Whole](b, "getCompany", map[string]any{"id": gone}).People[0].ID, "yes": false, "how": "am Telefon"})
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE moment SET at=? WHERE company_id=?`, store.Time(time.Now().AddDate(-5, 0, 0)), gone); err != nil {
		t.Fatal(err)
	}
	b.must(b.lookAtLongAgo)
	b.must(b.lookAtLongAgo)
	ps := b.waiting("forgetCompanies", "for_sub=''")
	if len(ps) != 1 || string(ps[0].Input) != js(map[string]any{"ids": []int64{gone, kept, long}}) {
		t.Fatalf("%+v", ps)
	}
	if theirs := b.waiting("forgetCompanies", "for_sub='ben'"); len(theirs) != 1 || string(theirs[0].Input) != js(map[string]any{"ids": []int64{bens}}) {
		t.Errorf("%+v", theirs)
	}
	do[any](b, "acceptProposal", map[string]any{"id": ps[0].ID, "changes": map[string]any{"ids": []int64{gone, long}}})
	if n := count(b, `company WHERE id IN (?,?)`, gone, long); n != 0 || count(b, `company WHERE id=?`, kept) != 1 || count(b, `person WHERE name='Kim Alt'`) != 0 {
		t.Error("what was agreed to is not what went")
	}
	if at, err := b.saidNo(t.Context(), "kim@alt.example"); err != nil || at == "" {
		t.Errorf("their no went with them: %q %v", at, err)
	}
}
