package crm

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// tell keeps a sentence of somebody's and lets everything follow from it.
func (b *bench) tell(sub string, company int64, text string) Moment {
	b.t.Helper()
	m := by[Moment](b, sub, "addMoment", map[string]any{"companyId": company, "kind": "note", "text": text})
	b.settle()
	return by[Moment](b, sub, "getMoment", map[string]any{"id": m.ID})
}

func whatOf(m Moment, what string) (out []Learnt) {
	for _, l := range m.Understood {
		if l.What == what {
			out = append(out, l)
		}
	}
	return out
}

// Told in a breath: the next meeting is entered, a colleague's promise is the colleague's, whoever left is
// written to no more, and what was understood stands beside it.
func TestToldInOneBreath(t *testing.T) {
	b := start(t, true)
	x := b.named("Tagungshaus Moorhof")
	on := time.Now().In(b.Config.Zone).AddDate(0, 0, 20)
	day := on.Format(time.DateOnly)
	read := func(l learned) {
		b.form = func(f map[string]bool, _, _ string) any {
			if f["keptIds"] {
				b.form = nil
				return l
			}
			return nil
		}
	}
	var l learned
	l.fact("Bedarf", "20 kg im Monat", 1, "20 Kilo im Monat")
	l.People = []person{{Name: "Tom Behrens", Role: "Einkauf"}}
	l.Promises = []pledged{{Ours: true, Text: "Muster schicken", Due: b.day(1), Who: "Ben", N: 1, Quote: "Ben schickt ihr morgen das Muster"}, {Ours: true, Text: "Angebot schicken", N: 1, Quote: "das Angebot mache ich"}}
	l.Meetings = []met{{Start: day + "T10:00", Title: "Verkostung", Person: "Tom Behrens", N: 1, Quote: "Nächster Termin um 10 Uhr"}, {Start: day + "T15:00", N: 1, Quote: "davon steht hier nichts"}, {Start: b.day(-3) + "T10:00", N: 1, Quote: "Nächster Termin um 10 Uhr"}}
	read(l)
	m := b.tell("mara", x.ID, "20 Kilo im Monat, das Angebot mache ich. Ben schickt ihr morgen das Muster. Neu im Einkauf ist Tom Behrens. Nächster Termin um 10 Uhr.")
	meets := whatOf(m, "meeting")
	if len(meets) != 1 || meets[0].Text != "Verkostung" {
		t.Fatalf("the one that was agreed, not the one without a sentence, nor one that was: %+v", m.Understood)
	}
	next := do[Moment](b, "getMoment", map[string]any{"id": meets[0].Ref})
	if at := store.Parse(next.At).In(b.Config.Zone); at.Format("2006-01-02 15:04") != day+" 10:00" || next.By != "mara" || next.Kind != Meeting || count(b, `moment_person mp JOIN person p ON p.id=mp.person_id WHERE mp.moment_id=? AND p.name='Tom Behrens'`, next.ID) != 1 {
		t.Errorf("%+v", next)
	}
	if n := count(b, `promise WHERE moment_id=? AND owner='ben' AND text='Muster schicken'`, m.ID); n != 1 || count(b, `promise WHERE moment_id=? AND owner='mara'`, m.ID) != 1 {
		t.Error("what Ben does is Ben's, what Mara does is hers")
	}
	if f, p, w := whatOf(m, "fact"), whatOf(m, "promise"), whatOf(m, "person"); len(f) != 1 || len(p) != 2 || len(w) != 1 || p[0].Who+p[1].Who != "Ben Arslan" {
		t.Errorf("%+v", m.Understood)
	}
	if u := by[Told](b, "mara", "getUnderstood", nil); u.MomentID != m.ID || len(u.Understood) != len(m.Understood) {
		t.Errorf("just told: %+v", u)
	}
	if u := by[Told](b, "ben", "getUnderstood", nil); u.MomentID != 0 {
		t.Errorf("Ben told nothing: %+v", u)
	}
	// The same once more adds nothing. A new day moves it, with the hour it had.
	l = learned{Meetings: []met{{Start: day + "T10:00", N: 1, Quote: "am selben Tag um 10"}}}
	read(l)
	b.tell("mara", x.ID, "Wie gesagt, am selben Tag um 10.")
	if n := count(b, `moment WHERE company_id=? AND kind='meeting' AND at=?`, x.ID, next.At); n != 1 {
		t.Error("twice in the calendar:", n)
	}
	l.Meetings[0] = met{ID: next.ID, Start: on.AddDate(0, 0, 2).Format(time.DateOnly), N: 1, Quote: "zwei Tage später"}
	read(l)
	b.tell("mara", x.ID, "Doch zwei Tage später.")
	if at := store.Parse(do[Moment](b, "getMoment", map[string]any{"id": next.ID}).At).In(b.Config.Zone); at.Format("2006-01-02 15:04") != on.AddDate(0, 0, 2).Format(time.DateOnly)+" 10:00" {
		t.Error("moved to", at)
	}
	if n := count(b, `proposal WHERE ref=? AND state='open'`, ref("moment", next.ID)); n != 0 {
		t.Error("they know already, nobody has to write")
	}
	b.undo("read")
	if do[Moment](b, "getMoment", map[string]any{"id": next.ID}).At != next.At {
		t.Error("undo leaves it moved")
	}
	// Whoever left is kept, and never written to again.
	read(learned{Left: []leftThem{{Person: "Tom Behrens", N: 1, Quote: "Behrens ist nicht mehr da"}}})
	if m = b.tell("mara", x.ID, "Behrens ist nicht mehr da."); len(whatOf(m, "left")) != 1 || !b.hasLeft(t.Context(), b.one(`SELECT id FROM person WHERE name='Tom Behrens'`)) {
		t.Errorf("%+v", m.Understood)
	}
}

// Of two open deals the one that was meant changes, else none. What a person set stays.
func TestWhichDealWasMeant(t *testing.T) {
	b := start(t, true)
	x := do[Company](b, "createCompany", map[string]any{"name": "Zwei Wege GmbH"})
	a := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Büro Altona", "amount": 40000, "per": "month"})
	z := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Maschine"})
	said := func(id int64) {
		b.form = func(f map[string]bool, _, text string) any {
			if !f["keptIds"] {
				return nil
			}
			if !strings.Contains(text, "Open deal "+itoa(int(z.ID))+": Maschine") {
				t.Error("the model cannot name it")
			}
			var l learned
			l.Deal.ID, l.Deal.Stage, l.Deal.Amount, l.Deal.Per, l.Deal.N = id, "offer", 990, "once", 1
			return l
		}
		b.tell("ida", x.ID, "Das kostet sie 990 Euro.")
	}
	see := func(id int64) Deal { d, _ := b.deal(t.Context(), id); return d }
	said(0)
	if see(a.ID).Stage != Talking || see(z.ID).Amount != nil {
		t.Error("nobody can tell which, and one was changed")
	}
	said(z.ID)
	if d := see(z.ID); d.Stage != Offer || d.Amount == nil || *d.Amount != 99000 || see(a.ID).Stage != Talking {
		t.Errorf("%+v", d)
	}
	said(a.ID)
	if d := see(a.ID); d.Stage != Offer || *d.Amount != 40000 || d.Per != Monthly {
		t.Errorf("what Ida entered was overwritten: %+v", d)
	}
}

// Won: what was to win the deal goes, and is named. An answer they wait for, a promise and what somebody asked for stay.
func TestWhatADecisionClears(t *testing.T) {
	b := start(t, true)
	x := do[Company](b, "createCompany", map[string]any{"name": "Klare Sache GmbH"})
	d := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee"})
	mail := b.row("moment", store.Set{"company_id": x.ID, "kind": "mail", "dir": "them", "at": from(-time.Hour), "title": "Frage", "text": "Liefert ihr auch samstags?"})
	card := func(kind, title string, in any) int64 {
		op := ""
		if kind == "sendMail" {
			op = kind
		}
		return b.row("proposal", store.Set{"kind": kind, "op": op, "title": title, "input": js(in), "ref": ref("company", x.ID), "state": "open", "at": store.Now()})
	}
	card(stepCall, "Nachfassen", Doable{CompanyID: x.ID})
	card("sendMail", "Antwort", mailIn{CompanyID: x.ID, ReplyTo: mail})
	card(stepTask, "Muster", Doable{CompanyID: x.ID, PromiseID: 7})
	asked := card(stepLetter, "Dank", Doable{CompanyID: x.ID})
	b.row("x_asked", store.Set{"proposal_id": asked})
	if d = do[Deal](b, "updateDeal", map[string]any{"id": d.ID, "stage": "won"}); strings.Join(d.Gone, ",") != "Nachfassen" || len(b.cards(x.ID)) != 3 {
		t.Errorf("gone %v, left %d", d.Gone, len(b.cards(x.ID)))
	}
	b.undo("updateDeal")
	if len(b.cards(x.ID)) != 4 {
		t.Error("undo brings it back")
	}
}

// Any meeting moves the same way: it keeps its length, whoever comes hears of it once somebody says yes, and
// an invitation of ours changes with it.
func TestAnyMeetingMoves(t *testing.T) {
	b := start(t, true)
	b.settle()
	x := b.named("Hotel Astra")
	lena := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]
	begin := time.Now().Add(80 * time.Hour).UTC().Truncate(time.Hour).Add(15 * time.Minute) // never midnight in UTC: that says no hour was named
	if c := refused(b, "addMoment", map[string]any{"companyId": x.ID, "kind": "meeting", "at": store.Time(begin), "endAt": store.Time(begin.Add(-time.Hour))}); c != "input" {
		t.Error(c)
	}
	m := do[Moment](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "meeting", "at": store.Time(begin), "endAt": store.Time(begin.Add(90 * time.Minute)), "title": "Verkostung", "personIds": []int64{lena.ID}})
	other := do[Moment](b, "addMoment", map[string]any{"companyId": b.named("Tagungshaus Moorhof").ID, "kind": "meeting", "at": store.Time(begin.Add(24 * time.Hour)), "title": "Besuch"})
	if other.Note != "" {
		t.Error("nothing is in the way:", other.Note)
	}
	if c := refused(b, "updateMoment", map[string]any{"id": m.ID, "at": store.Time(begin.Add(24 * time.Hour))}); c != "to-come" {
		t.Error("moved behind their back:", c)
	}
	moved := do[Moment](b, "changeAppointment", map[string]any{"id": m.ID, "start": store.Time(begin.Add(24*time.Hour + 30*time.Minute))})
	if store.Parse(moved.EndAt).Sub(store.Parse(moved.At)) != 90*time.Minute || !strings.Contains(moved.Note, "Moorhof") || !strings.Contains(moved.Note, lena.Name) {
		t.Errorf("%+v", moved)
	}
	cards := b.waiting("sendMail", "ref=?", ref("moment", m.ID))
	if len(cards) != 1 {
		t.Fatal("no mail waits for a yes")
	}
	var in mailIn
	_ = json.Unmarshal(cards[0].Input, &in)
	if in.MeetingID != m.ID || len(in.To) != 1 || !strings.Contains(in.Text, b.when(m, "de")) || !strings.Contains(in.Text, b.when(moved, "de")) {
		t.Errorf("%+v", in)
	}
	// Called off: the mail for the new time goes, the one that says so comes. Nothing has left yet.
	do[Moment](b, "changeAppointment", map[string]any{"id": m.ID, "off": true})
	if cards = b.waiting("sendMail", "ref=?", ref("moment", m.ID)); len(cards) != 1 || !strings.Contains(string(cards[0].Input), "Abgesagt") {
		t.Errorf("%+v", cards)
	}
	b.undo("changeAppointment")
	if n := do[Moment](b, "getMoment", map[string]any{"id": m.ID}); n.State != "here" {
		t.Error("undo leaves it off")
	}
	// One we invited to: the same entry in their calendar changes, with a higher number each time.
	do[Sent](b, "sendMail", map[string]any{"companyId": x.ID, "to": lena.Mails[:1], "subject": "Treffen", "text": "hier die Einladung.", "basis": "no-ad", "meeting": Meet{Title: "Treffen", Start: op.Time(store.Time(begin.Add(200 * time.Hour))), Minutes: 45}})
	inv, err := store.One[Moment](t.Context(), b.DB, momentCols+`WHERE m.kind='meeting' AND m.title='Treffen'`)
	if err != nil {
		t.Fatal(err)
	}
	agent := ida(desk.InTalk(t.Context(), 1), who.Chat)
	if _, err := op.Call[Moment](agent, b.R, "changeAppointment", map[string]any{"id": inv.ID, "start": store.Time(begin.Add(220 * time.Hour)), "known": true}); err != nil {
		t.Fatal(err)
	}
	cards = b.waiting("sendMail", "ref=?", ref("moment", inv.ID))
	if len(cards) != 1 {
		t.Fatal("their calendar shows the old time, and nobody is asked")
	}
	_ = json.Unmarshal(cards[0].Input, &in)
	n, meet, err := b.changedInvitation(t.Context(), x, in)
	if err != nil || n == nil || n.Seq != 1 || "ics:"+n.UID != inv.Source || meet.Minutes != 45 || string(meet.Start) != store.Time(begin.Add(220*time.Hour)) || !strings.Contains(in.Text, "wie besprochen") {
		t.Errorf("%+v %+v %v %s", n, meet, err, in.Text)
	}
	if c := refused(b, "changeAppointment", map[string]any{"id": m.ID}); c == "" {
		t.Error("moved to nowhere")
	}
}

// What was promised for a colleague lies on their desk, says who told it, and is kept once it is done.
func TestAColleaguesPromiseIsTheirs(t *testing.T) {
	b := start(t, true)
	b.settle()
	x := b.named("Hotel Astra")
	m := by[Moment](b, "mara", "addMoment", map[string]any{"companyId": x.ID, "kind": "call", "text": "Ben schickt morgen das Muster."})
	b.settle()
	p := b.row("promise", store.Set{"company_id": x.ID, "moment_id": m.ID, "ours": true, "text": "Muster schicken", "due": b.day(1), "owner": "ben", "state": "open", "at": store.Now()})
	mine := len(b.cards(x.ID))
	b.form = func(f map[string]bool, _, text string) any {
		if f["without"] && strings.Contains(text, "Ben Arslan does it") {
			return step{Do: "task", Title: "Muster an Hotel Astra schicken", Why: "Sie warten darauf.", Rank: 3}
		}
		return nil
	}
	if err := b.Jobs.Add(t.Context(), "next", ref("company", x.ID), nextIn{ID: x.ID}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	b.settle()
	ps := b.waiting(stepTask, "ref=?", ref("promise", p))
	if len(ps) != 1 || ps[0].For != "ben" || !strings.HasPrefix(words.Read(ps[0].Why, "de"), "[Von Mara, nach dem Telefonat am ") || !strings.Contains(ps[0].Why, "](#"+ref("moment", m.ID)+").") {
		t.Fatalf("%+v", ps)
	}
	if len(b.cards(x.ID)) != mine {
		t.Errorf("it took the place of the step of whoever looks after them: %d, %+v", mine, b.cards(x.ID))
	}
	by[desk.Proposal](b, "ben", "handProposal", map[string]any{"id": ps[0].ID, "to": "jonas"})
	if ps = b.waiting(stepTask, "ref=?", ref("promise", p)); ps[0].For != "jonas" || !strings.Contains(ps[0].Why, "Ben gibt dir das weiter.") {
		t.Errorf("passed on: %+v", ps[0])
	}
	by[any](b, "jonas", "acceptProposal", map[string]any{"id": ps[0].ID})
	if n := count(b, `promise WHERE id=? AND state='kept'`, p); n != 1 {
		t.Error("done, and still open")
	}
}

// A complaint goes first: what was to sell waits, until somebody talked to them.
func TestAComplaintComesFirst(t *testing.T) {
	b := start(t, true)
	b.settle()
	x := b.named("Druckerei Wellenkamp")
	sale := b.cards(x.ID)
	if len(sale) != 1 || sale[0].Kind != stepCall {
		t.Fatalf("%+v", sale)
	}
	b.nextDoor(&door{says: map[string]func(map[string]any) (any, error){"findRequests": func(map[string]any) (any, error) {
		return map[string]any{"requests": []request{{ID: 5, Email: "uwe@wellenkamp.example", Gist: "Zwei Beutel fehlten", Kinds: []string{"unhappy"}, State: "working", WaitsSince: from(time.Minute)}}}, nil
	}}})
	b.must(b.morning)
	b.settle()
	if ps := b.cards(x.ID); len(ps) != 1 || ps[0].ID == sale[0].ID || ps[0].Rank != 5 || !strings.Contains(ps[0].Title, "Beschwerde") {
		t.Fatalf("%+v", ps)
	}
	if at := b.has("Zwei Beutel fehlten"); len(at) != 0 {
		t.Error("written down in", at)
	}
	// Somebody talked to them: what else is to be done is on again.
	by[Called](b, "ben", "logCall", map[string]any{"companyId": x.ID, "who": "Uwe Wellenkamp", "reached": true})
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	if why := texts(b.reasons(t.Context(), x, w, Around{Upset: from(-time.Hour)})); len(why) > 0 && strings.Contains(why[0], "It comes first") {
		t.Errorf("%q", why)
	}
}

// Nobody who is stuck or owed something reads that there is nothing to do.
func TestNothingToDoIsTrue(t *testing.T) {
	b := start(t, true)
	b.settle()
	x := do[Company](b, "createCompany", map[string]any{"name": "Kein Weg GmbH"})
	do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee"})
	if s := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).Still; s == nil || strings.Join(s.Lacks, ",") != "phone,address" {
		t.Errorf("%+v", s)
	}
	if c := refused(b, "prepareNext", map[string]any{"companyId": x.ID}); c != "no-way" {
		t.Error(c)
	}
	do[Company](b, "updateCompany", map[string]any{"id": x.ID, "phone": "+49 40 5550 1"})
	b.row("promise", store.Set{"company_id": x.ID, "ours": true, "text": "Preise durchgeben", "due": b.day(0), "owner": "ida", "state": "open", "at": store.Now()})
	b.form = func(f map[string]bool, _, text string) any {
		if f["without"] && strings.Contains(text, "Preise durchgeben") {
			return step{Do: "call", Title: "Preise durchgeben", Promise: b.one(`SELECT max(id) FROM promise`), Rank: 3}
		}
		return nil
	}
	if s := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).Still; s == nil || !s.Making {
		t.Fatalf("a promise is due, and nothing is on its way: %+v", s)
	}
	b.settle()
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	if len(w.Steps) != 1 || w.Still != nil {
		t.Fatalf("%+v %+v", w.Steps, w.Still)
	}
	do[any](b, "acceptProposal", map[string]any{"id": w.Steps[0].ID})
	if n := count(b, `promise WHERE company_id=? AND state='kept'`, x.ID); n != 1 {
		t.Error("they called, and the promise is still open")
	}
	// Whoever is easiest to reach is called on the phone in their pocket.
	p := do[Person](b, "createPerson", map[string]any{"companyId": x.ID, "name": "Uta Kern", "phone": "+49 40 5550 2", "mobile": "+49 171 5550 3"})
	if p.Call != "+49 171 5550 3" {
		t.Errorf("%+v", p)
	}
	// It rests until spring. What they write after that is answered all the same.
	d := b.one(`SELECT max(id) FROM deal`)
	do[Deal](b, "updateDeal", map[string]any{"id": d, "restUntil": b.day(90)})
	time.Sleep(2 * time.Millisecond)
	b.row("moment", store.Set{"company_id": x.ID, "kind": "mail", "dir": "them", "at": store.Now(), "title": "Doch früher", "text": "Geht es auch schon nächste Woche?"})
	if why := texts(b.reasons(t.Context(), x, do[Whole](b, "getCompany", map[string]any{"id": x.ID}), Around{})); len(why) != 1 || !strings.Contains(why[0], "They wrote last") {
		t.Errorf("%q", why)
	}
}

// Late in the evening the first meeting of tomorrow is about to begin: it keeps its card and comes first, whatever the card of that day says.
func TestAMeetingAfterMidnightStaysInSight(t *testing.T) {
	b := start(t, false)
	for in, want := range map[time.Duration]string{45 * time.Minute: "meeting, after, day", 5 * time.Hour: "after, day"} {
		at := time.Now().Add(in)
		cards := b.within([]Card{
			{Proposal: desk.Proposal{Kind: stepTomorrow, Rank: 4, Title: "day", For: "mara", Input: input(map[string]string{"day": at.In(b.Config.Zone).Format(time.DateOnly)})}},
			{Proposal: desk.Proposal{Kind: stepAfter, Rank: 5, Title: "after", For: "mara"}},
			{Proposal: desk.Proposal{Kind: stepBrief, Rank: 4, Title: "meeting", For: "mara"}, Meeting: &Moment{At: store.Time(at), EndAt: store.Time(at.Add(time.Hour))}},
		})
		inOrder(cards)
		var got []string
		for _, k := range cards {
			got = append(got, k.Proposal.Title)
		}
		if s := strings.Join(got, ", "); s != want {
			t.Errorf("in %s: %s, want %s", in, s, want)
		}
	}
}

// The evening before there is one card for the day: its visits in order, what overlaps, and in a long gap somebody close by.
func TestTomorrowOnOneCard(t *testing.T) {
	b := start(t, false)
	visit := func(name, zip, at string, minutes int) int64 {
		x := do[Company](b, "createCompany", map[string]any{"name": name, "street": "Hauptstraße 1", "zip": zip, "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 7"})
		if at == "" {
			do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee"})
			b.row("moment", store.Set{"company_id": x.ID, "kind": "call", "dir": "both", "at": from(-30 * 24 * time.Hour), "gist": "Im Winter noch einmal", "by_sub": "ida"})
			return x.ID
		}
		begin, err := time.ParseInLocation("2006-01-02 15:04", b.day(1)+" "+at, b.Config.Zone)
		if err != nil {
			t.Fatal(err)
		}
		return do[Moment](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "meeting", "at": store.Time(begin), "endAt": store.Time(begin.Add(time.Duration(minutes) * time.Minute))}).ID
	}
	visit("Weit weg", "80331", "", 0)
	visit("Drei Straßen weiter", "22763", "", 0)
	near := visit("Um die Ecke", "22089", "", 0)
	first := visit("Morgens", "22087", "09:00", 60)
	b.must(b.tomorrow)
	if len(b.waiting(stepTomorrow, "")) != 0 {
		t.Error("one visit has its own card")
	}
	second := visit("Mittags", "22301", "13:00", 60)
	visit("Dazwischengerutscht", "22301", "13:30", 30)
	b.must(b.evening)
	ps := b.waiting(stepTomorrow, "for_sub='ida'")
	if len(ps) != 1 || !strings.Contains(ps[0].Why, "Drei Termine, der erste um 09:00. Zwei überschneiden sich.") || strings.Contains(js(ps[0]), "Mittags") {
		t.Fatalf("%+v", ps)
	}
	d := do[Day](b, "getDay", nil)
	if len(d.Stops) != 3 || d.Stops[1].Over != "" || d.Stops[2].Over != "Mittags" || d.Nearby == nil || d.Nearby.ID != near || d.Nearby.Near != "Morgens" || d.Nearby.Last != "Im Winter noch einmal" {
		t.Fatalf("%+v %+v", d, d.Nearby)
	}
	// The visits of that day open from it and take no place of their own beside it.
	for _, m := range []int64{first, second} {
		if err := b.brief(b.rule(), one{m}); err != nil {
			t.Fatal(err)
		}
	}
	if today := do[Today](b, "getToday", nil); len(today.Cards) != 1 || today.Cards[0].Proposal.Kind != stepTomorrow {
		t.Errorf("%+v", today.Cards)
	}
	if r := do[Ready](b, "getMeeting", map[string]any{"id": first}); len(r.Points) == 0 {
		t.Error("prepared, and nowhere to read")
	}
	// It moved: what was prepared for the old hour is prepared again for the new one.
	do[Moment](b, "changeAppointment", map[string]any{"id": first, "start": from(5 * time.Hour)})
	b.must(b.meetings)
	b.settle()
	if len(b.waiting(stepBrief, "ref=?", ref("moment", first))) != 1 {
		t.Error("moved, and nobody prepares it")
	}
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE proposal SET input=json_set(input,'$.day',?) WHERE kind=?`, b.day(0), stepTomorrow); err != nil {
		t.Fatal(err)
	}
	b.must(b.meetings)
	if len(b.waiting(stepTomorrow, "")) != 0 {
		t.Error("the day is here, and its card still says tomorrow")
	}
	// Told with its day alone it stands there all day, and what was prepared for yesterday goes by itself.
	x := do[Company](b, "createCompany", map[string]any{"name": "Nur der Tag"})
	day := func(n int) int64 {
		m := b.row("moment", store.Set{"company_id": x.ID, "kind": "meeting", "dir": "both", "at": b.day(1) + "T00:00:00.000Z", "title": "Ohne Uhrzeit", "by_sub": "ida"})
		if err := b.brief(b.rule(), one{m}); err != nil {
			t.Fatal(err)
		}
		if _, _, err := b.DB.Exec(t.Context(), `UPDATE moment SET at=? WHERE id=?`, b.day(n)+"T00:00:00.000Z", m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	past, now := day(-2), day(0)
	b.must(b.meetings)
	if len(b.waiting(stepBrief, "ref=?", ref("moment", past))) != 0 || len(b.waiting(stepBrief, "ref=?", ref("moment", now))) != 1 {
		t.Error("yesterday's card stays, or today's went")
	}
	if ahead := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).Ahead; len(ahead) != 1 || ahead[0].ID != now {
		t.Errorf("%+v", ahead)
	}
}
