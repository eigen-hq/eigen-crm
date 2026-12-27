package crm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/files"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// bench is the CRM with a model whose answers the test gives.
type bench struct {
	*CRM
	t    *testing.T
	form func(fields map[string]bool, system, text string) any
	from int // how many visitors came
}

func start(t *testing.T, example bool) *bench {
	t.Helper()
	b := &bench{t: t}
	a := App(fstest.MapFS{"index.html": {Data: []byte("page")}}, "test")
	a.Setup = func(k *app.Kit) error { b.CRM = &CRM{Kit: k}; return b.setup() }
	a.Public, a.House = func(_ *app.Kit, mux *http.ServeMux) { b.doors(mux) }, func(ctx context.Context, _ *app.Kit) app.House { return b.house(ctx) }
	a.MayFile = func(ctx context.Context, f files.File) error { return b.mayFile(ctx, f) }
	a.DemoModel = func(*app.Kit) http.RoundTripper {
		return &scripted{form: func(f map[string]bool, system, text string) any {
			if b.form != nil {
				if v := b.form(f, system, text); v != nil {
					return v
				}
			}
			return demoForm(f, system, text)
		}, talk: demoTalk}
	}
	k, err := app.New(t.Context(), a, slog.New(slog.DiscardHandler), true, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if example {
		if err := demo(who.With(t.Context(), who.App(who.Rule, "de")), k); err != nil {
			t.Fatal(err)
		}
	}
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { _ = k.Jobs.Run(ctx); close(ended) }()
	t.Cleanup(func() { stop(); <-ended; _ = k.DB.Close() })
	// The clock's first look is over before the test changes anything.
	if err := k.Jobs.Idle(t.Context()); err != nil {
		t.Fatal(err)
	}
	return b
}

func ida(ctx context.Context, via who.Via) context.Context {
	return who.With(ctx, who.Person{Sub: "ida", Name: "Ida Brandt", Email: "ida@morgenrot.example", Admin: true, Via: via, Lang: "de"})
}

// do calls an operation the way the page does.
func do[O any](b *bench, name string, in any) O {
	b.t.Helper()
	o, err := op.Call[O](ida(b.t.Context(), who.Page), b.R, name, in)
	if err != nil {
		b.t.Fatalf("%s: %v", name, err)
	}
	return o
}

// refused calls an operation that must not work and gives the code it fails with.
func refused(b *bench, name string, in any) string {
	b.t.Helper()
	_, err := op.Call[any](ida(b.t.Context(), who.Page), b.R, name, in)
	var f *fault.Fault
	if !errors.As(err, &f) {
		b.t.Fatalf("%s of %v went through or failed oddly: %v", name, in, err)
	}
	return f.Code
}

// settle runs what is waiting now, also what would have waited a little.
func (b *bench) settle() {
	b.t.Helper()
	for range 4 { // one job starts the next
		if _, _, err := b.DB.Exec(b.t.Context(), `UPDATE kit_job SET run_at=? WHERE state='waiting' AND kind IN ('read','judge','next','brief','send','ask','find','look','quiet','visit','shelve','paper')`, store.Now()); err != nil {
			b.t.Fatal(err)
		}
		if err := b.Jobs.Idle(b.t.Context()); err != nil {
			b.t.Fatal(err)
		}
	}
}

func count(b *bench, q string, args ...any) int {
	b.t.Helper()
	n, err := store.One[int](b.t.Context(), b.DB, `SELECT count(*) FROM `+q, args...)
	if err != nil {
		b.t.Fatal(err)
	}
	return n
}

func (b *bench) lastAct(name string) int64 {
	b.t.Helper()
	n, err := store.One[int64](b.t.Context(), b.DB, `SELECT max(id) FROM kit_act WHERE op=?`, name)
	if err != nil {
		b.t.Fatal(err)
	}
	return n
}

func (b *bench) undo(name string) {
	b.t.Helper()
	do[any](b, "undo", map[string]any{"act": b.lastAct(name)})
}

func (b *bench) named(name string) Company {
	b.t.Helper()
	x, err := store.One[Company](b.t.Context(), b.DB, companyCols+`WHERE c.name=?`, name)
	if err != nil {
		b.t.Fatal(name, err)
	}
	return x
}

func (b *bench) cards(company int64) []desk.Proposal {
	b.t.Helper()
	ps, err := store.All[int64](b.t.Context(), b.DB, `SELECT id FROM proposal WHERE state='open' AND ref=?`, ref("company", company))
	if err != nil {
		b.t.Fatal(err)
	}
	var out []desk.Proposal
	for _, id := range ps {
		p, err := b.Desk.Get(ida(b.t.Context(), who.Page), id)
		if err != nil {
			b.t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func letter(id, from, to, subject, text string, ago time.Duration) mail.Mail {
	w := func(s string) mail.Who {
		name, a, _ := strings.Cut(s, " <")
		return mail.Who{Name: name, Address: strings.TrimSuffix(a, ">")}
	}
	return mail.Mail{ID: id, From: w(from), To: []mail.Who{w(to)}, Subject: subject, Text: text, At: time.Now().Add(-ago)}
}

func TestAMailBecomesWork(t *testing.T) {
	b := start(t, false)
	ctx := t.Context()
	do[Settings](b, "saveSettings", map[string]any{"company": "Morgenrot", "website": "morgenrot.example", "aboutUs": "Kaffee für Büros."})
	box, err := b.connect(ida(ctx, who.Page), Mailbox{Kind: "other", Address: "ida@morgenrot.example", Name: "Ida Brandt", Sub: "ida"}, "")
	if err != nil {
		t.Fatal(err)
	}
	asked := ""
	b.form = func(f map[string]bool, _, text string) any {
		switch {
		case f["all"]:
			asked = text
			var out []verdict
			for i, s := range strings.Split(text, "\n## ")[1:] {
				v := verdict{N: i + 1, Is: "other"}
				switch {
				case strings.Contains(s, "kunde.example"):
					v.Is, v.Name = "relation", "Kunde GmbH"
				case strings.Contains(s, "gmx.de"):
					v.Is = "private"
				}
				out = append(out, v)
			}
			return map[string]any{"all": out}
		case f["keptIds"]:
			var l learned
			l.Standing = "Ben will 20 Kilo im Monat."
			l.Mood = "good"
			l.fact("Bedarf", "20 kg im Monat", 1, "wir brauchen 20 Kilo im Monat")
			l.fact("Budget", "Eine Million", 1, "wir haben eine Million übrig") // nobody said so
			l.Deal.Title, l.Deal.Stage, l.Deal.Amount, l.Deal.Per = "Kaffee fürs Büro", "talking", 430, "month"
			return l
		case f["without"]:
			return step{Do: "mail", Title: "Antwort an Ben", Why: "Ben wartet.", Without: "Ben fragt woanders.", Rank: 4, To: []string{"ben@kunde.example", "boss@elsewhere.example"}, ReplyTo: 1, Text: "Hallo Ben,\n\ngern."}
		}
		return nil
	}
	ours, _ := b.ours(ctx)
	for _, m := range []mail.Mail{
		letter("1@k", "Ben Roth <ben@kunde.example>", "Ida Brandt <ida@morgenrot.example>", "Kaffee", "Hallo Ida,\n\nwir brauchen 20 Kilo im Monat. Geht das?\n\nBen", 3*time.Hour),
		letter("2@s", "Verkauf <sales@supplier.example>", "Ida Brandt <ida@morgenrot.example>", "Unser Angebot", "Kaufen Sie Säcke.", 2*time.Hour),
		letter("3@g", "Mama <mama@gmx.de>", "Ida Brandt <ida@morgenrot.example>", "Sonntag", "Kommst du zum Essen?", time.Hour),
	} {
		if err := b.take(ctx, box.ID, ours, m); err != nil {
			t.Fatal(err)
		}
	}
	news := letter("4@n", "News <news@kunde.example>", "Ida Brandt <ida@morgenrot.example>", "Newsletter", "Neues.", time.Hour)
	news.Bulk = "list"
	if err := b.take(ctx, box.ID, ours, news); err != nil {
		t.Fatal(err)
	}
	b.settle()
	if !strings.Contains(asked, "mama@gmx.de") {
		t.Fatal("the unknown senders were not judged")
	}
	if n := count(b, `company`); n != 1 {
		t.Fatalf("%d companies", n)
	}
	x := b.named("Kunde GmbH")
	if n := count(b, `moment`); n != 1 {
		t.Fatalf("%d mails came in, private ones and newsletters among them?", n)
	}
	if n := count(b, `x_wait`); n != 0 {
		t.Fatal("mails of others are still kept")
	}
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	if len(w.Facts) != 1 || w.Facts[0].Value != "20 kg im Monat" {
		t.Fatalf("a fact without a true quote stayed, or a true one is missing: %+v", w.Facts)
	}
	if len(w.Deals) != 1 || w.Deals[0].Stage != Talking || *w.Deals[0].Amount != 43000 || w.People[0].Name != "Ben Roth" {
		t.Fatalf("%+v %+v", w.Deals, w.People)
	}

	// The answer lies ready, to people of this company only.
	cs := b.cards(x.ID)
	if len(cs) != 1 {
		t.Fatalf("%d cards", len(cs))
	}
	var in mailIn
	if err := json.Unmarshal(cs[0].Input, &in); err != nil || len(in.To) != 1 || in.To[0] != "ben@kunde.example" || in.Subject != "Re: Kaffee" || in.ReplyTo == 0 {
		t.Fatalf("%v %+v", err, in)
	}
	b.Leave = time.Minute
	do[any](b, "acceptProposal", map[string]any{"id": cs[0].ID})
	if n := count(b, `moment WHERE state='leaving'`); n != 1 {
		t.Fatal("the mail is not on its way")
	}
	b.undo("sendMail")
	b.settle()
	if n := count(b, `moment WHERE state IN ('leaving','sent')`); n != 0 {
		t.Fatal("a mail taken back went out")
	}
	if cs = b.cards(x.ID); len(cs) != 1 {
		t.Fatal("after undo the card is back on the desk")
	}
	do[any](b, "acceptProposal", map[string]any{"id": cs[0].ID})
	b.settle()
	if n := count(b, `moment WHERE state='sent' AND dir='us'`); n != 1 {
		t.Fatal("the mail did not go out")
	}
	// The same mail read in a second mailbox is there once.
	for range 2 {
		if err := b.take(ctx, box.ID, ours, letter("9@k", "Ben Roth <ben@kunde.example>", "Ida Brandt <ida@morgenrot.example>", "Re: Kaffee", "Danke!", 0)); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(b, `moment WHERE source='mail:9@k'`); n != 1 {
		t.Fatalf("%d copies of one mail", n)
	}
}

func TestWhoeverWasNeverAskedGetsNoMail(t *testing.T) {
	b := start(t, true)
	p, err := store.One[int64](t.Context(), b.DB, `SELECT id FROM prospect WHERE name LIKE 'Hafenlicht%'`)
	if err != nil {
		t.Fatal(err)
	}
	do[Prospect](b, "judgeProspect", map[string]any{"id": p, "yes": true})
	b.settle()
	x := b.named("Hafenlicht Software GmbH")
	cs := b.cards(x.ID)
	if len(cs) != 1 || cs[0].Kind != stepCall {
		t.Fatalf("the first step to a company in Germany is a call: %+v", cs)
	}
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	who := do[Person](b, "updatePerson", map[string]any{"id": w.People[0].ID, "mails": []string{"tomke@hafenlicht.example"}})
	m := map[string]any{"companyId": x.ID, "to": []string{"tomke@hafenlicht.example"}, "subject": "Kaffee", "text": "Guten Tag"}
	if c := refused(b, "sendMail", m); c != "needs-consent" {
		t.Fatal(c)
	}
	do[any](b, "noteConsent", map[string]any{"id": who.ID, "yes": true, "how": "Am Stand gefragt"})
	do[any](b, "sendMail", m)
	do[any](b, "noteConsent", map[string]any{"id": who.ID, "yes": false, "how": "Am Telefon"})
	if c := refused(b, "sendMail", m); c == "" {
		t.Fatal("they objected and still get mail")
	}
}

// Somebody no longer works there: nobody writes to them, and what was prepared for them is prepared anew.
func TestSomebodyLeftACompany(t *testing.T) {
	b := start(t, true)
	x := b.named("Hotel Lotsenkoje")
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	p := w.People[0]
	was := len(w.People)
	b.row("proposal", store.Set{"op": "sendMail", "kind": "sendMail", "title": "Schreiben", "input": js(map[string]any{"companyId": x.ID, "to": p.Mails}), "ref": ref("company", x.ID), "state": "open", "at": store.Now(), "by_sub": ""})
	b.row("person", store.Set{"company_id": x.ID, "name": "Alma Neu", "at": store.Now()})
	jobs := count(b, `kit_job WHERE kind='next' AND key=?`, ref("company", x.ID))
	do[any](b, "leaveOut", map[string]any{"personId": p.ID})
	if n := count(b, `proposal WHERE op='sendMail' AND state='open' AND input LIKE ?`, "%"+p.Mails[0]+"%"); n != 0 || count(b, `kit_job WHERE kind='next' AND key=?`, ref("company", x.ID)) == jobs {
		t.Errorf("%d prepared mails still go to them", n)
	}
	m := map[string]any{"companyId": x.ID, "to": p.Mails[:1], "subject": "Kaffee", "text": "Guten Tag"}
	if c := refused(b, "sendMail", m); c != "left" {
		t.Error(c)
	}
	w = do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	if last := w.People[len(w.People)-1]; len(w.People) != was+1 || last.ID != p.ID || last.Left != b.day(0) || last.LastAt == "" {
		t.Errorf("they come last, and what was said stays: %+v", w.People)
	}
	many := do[Prepared](b, "prepareToMany", map[string]any{"say": "Wir haben ab Montag geschlossen", "companyIds": []int64{x.ID}})
	if n := count(b, `many_to WHERE many_id=? AND person_id=? AND no=''`, many.ID, p.ID); n != 0 {
		t.Error("a message to many goes to them")
	}
	// They do work there after all.
	b.row("fact", store.Set{"company_id": x.ID, "person_id": p.ID, "key": worksThere.De, "value": "nicht mehr", "quote": "Sie ist weg.", "at": store.Now()})
	do[any](b, "updatePerson", map[string]any{"id": p.ID, "left": ""})
	if b.hasLeft(t.Context(), p.ID) {
		t.Error("what was read about it still holds")
	}
	do[any](b, "sendMail", m)
}

func TestApproach(t *testing.T) {
	for _, c := range []struct {
		country                           string
		sole, spoke, won, agreed, against bool
		first                             Kind
		mail, call                        string
	}{
		{country: "DE", first: Call, mail: "no", call: "care"},
		{country: "", first: Call, mail: "no", call: "care"},
		{country: "DE", sole: true, first: Letter, mail: "no", call: "no"},
		{country: "AT", first: Letter, mail: "no", call: "no"},
		{country: "GB", first: Mail, mail: "care", call: "care"},
		{country: "DE", spoke: true, first: Mail, mail: "yes", call: "yes"},
		{country: "AT", agreed: true, first: Mail, mail: "yes", call: "yes"},
		{country: "DE", won: true, first: Mail, mail: "yes", call: "care"},
		{country: "DE", sole: true, won: true, first: Mail, mail: "yes", call: "care"},
		{country: "DE", sole: true, spoke: true, won: true, first: Mail, mail: "yes", call: "care"},
		{country: "DE", won: true, agreed: true, first: Mail, mail: "yes", call: "yes"},
		{country: "GB", spoke: true, won: true, agreed: true, against: true, first: Mail, mail: "no", call: "no"},
	} {
		got := approach(c.country, c.sole, c.spoke, c.won, c.agreed, c.against).in("de")
		may := map[Kind]string{}
		for _, w := range got.Ways {
			may[w.Kind] = w.May
		}
		if got.Ways[0].Kind != c.first || may[Mail] != c.mail || may[Call] != c.call {
			t.Errorf("%+v: %+v", c, got.Ways)
		}
	}
}

func TestWhatPeopleSayStays(t *testing.T) {
	b := start(t, true)
	x := b.named("Hotel Astra")
	var need Fact
	for _, f := range do[Whole](b, "getCompany", map[string]any{"id": x.ID}).Facts {
		if f.Key == "Bedarf" {
			need = f
		}
	}
	do[any](b, "setFact", map[string]any{"id": need.ID, "companyId": x.ID, "key": "Bedarf", "value": "70 kg im Monat"})
	do[any](b, "updateCompany", map[string]any{"id": x.ID, "about": "Haus am Fischmarkt."})
	do[any](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "note", "text": "Sie brauchen 60 Kilo im Monat."})
	b.settle()
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	for _, f := range w.Facts {
		if f.Key == "Bedarf" && f.Value != "70 kg im Monat" {
			t.Fatalf("the model wrote over a person: %+v", f)
		}
	}
	if w.Company.About != "Haus am Fischmarkt." {
		t.Fatal(w.Company.About)
	}
}

func TestTellingItWhatHappened(t *testing.T) {
	b := start(t, true)
	x := b.named("Werft 9 Coworking")
	before := count(b, `promise WHERE company_id=? AND ours=1 AND state='open'`, x.ID)
	do[any](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "call", "text": "Jan rechnet mit 40 Kilo im Monat. Ich schicke ihm morgen das Angebot."})
	b.settle()
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	due := ""
	for _, p := range w.Promises {
		if strings.Contains(p.Text, "schicke ihm morgen das Angebot") {
			due = p.Due
		}
	}
	if due != b.day(1) || count(b, `promise WHERE company_id=? AND ours=1 AND state='open'`, x.ID) != before+1 {
		t.Fatalf("the promise is not kept in mind: %+v", w.Promises)
	}
	// A done task keeps its promise, and undo opens it again.
	cs := b.cards(x.ID)
	if len(cs) != 1 {
		t.Fatalf("%d cards", len(cs))
	}
	if cs[0].Kind == stepTask {
		do[any](b, "acceptProposal", map[string]any{"id": cs[0].ID})
		if n := count(b, `promise WHERE company_id=? AND ours=1 AND state='open'`, x.ID); n != before {
			t.Fatalf("%d promises are open after the task", n)
		}
		b.undo("acceptProposal")
		if n := count(b, `promise WHERE company_id=? AND ours=1 AND state='open'`, x.ID); n != before+1 {
			t.Fatalf("%d promises are open after undo", n)
		}
	} else {
		t.Fatalf("a promise due tomorrow is the next step: %+v", cs[0])
	}
}

func TestMergeLeaveOutAndForget(t *testing.T) {
	b := start(t, true)
	a, z := b.named("Hotel Astra"), b.named("Tagungshaus Moorhof")
	moments := count(b, `moment WHERE company_id IN (?,?)`, a.ID, z.ID)
	do[any](b, "mergeCompanies", map[string]any{"id": a.ID, "other": z.ID})
	if n := count(b, `moment WHERE company_id=?`, a.ID); n != moments {
		t.Fatalf("%d of %d moments came along", n, moments)
	}
	if b.known(t.Context(), z.Domain) != "relation" {
		t.Fatal("mail of the merged company no longer finds its way")
	}
	b.undo("mergeCompanies")
	if n := count(b, `moment WHERE company_id=?`, z.ID); n == 0 {
		t.Fatal("undo did not part them")
	}
	do[any](b, "leaveOut", map[string]any{"companyId": z.ID})
	if k := b.known(t.Context(), z.Domain); k == "relation" || k == "" {
		t.Fatalf("a company left out would come back: %q", k)
	}
	b.undo("leaveOut")
	b.named("Tagungshaus Moorhof")

	w := do[Whole](b, "getCompany", map[string]any{"id": a.ID})
	var p Person
	for _, x := range w.People {
		if x.Name == "Miriam Sommer" {
			p = x
		}
	}
	who := map[string]any{"ref": ref("person", p.ID)}
	page := b.copyOf(who)
	for _, stands := range []string{"m.sommer@", "Mails, Anrufe und Treffen", "Notierte Angaben"} {
		if !strings.Contains(page, stands) {
			t.Errorf("the copy leaves out %q", stands)
		}
	}
	for _, found := range []string{"Miriam Sommer wartet noch auf euch.", "[Das Hotel](#" + ref("company", a.ID) + ") ist still geworden."} {
		if _, err := b.DB.Insert(t.Context(), "proposal", store.Set{"kind": app.Report, "input": "{}", "title": "Wer wartet", "why": found, "ref": "routine/99", "for_sub": "ida", "at": store.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	do[any](b, "forgetPerson", who)
	for _, q := range []string{`person WHERE name LIKE '%Sommer%'`, `address WHERE mail LIKE 'm.sommer%'`, `moment WHERE heads LIKE '%m.sommer%'`, `moment WHERE heads LIKE '%Sommer%'`, `proposal WHERE title||input||why LIKE '%Sommer%'`, `company WHERE standing||mood_why LIKE '%Sommer%'`, `fact WHERE value||quote LIKE '%Sommer%'`, `promise WHERE text||quote LIKE '%Sommer%'`, `moment WHERE title||gist LIKE '%Sommer%'`, `moment WHERE source IS NULL AND text LIKE '%Sommer%'`, `kit_act WHERE note LIKE '%Sommer%'`, `kit_change WHERE coalesce(before,'')||coalesce(after,'') LIKE '%m.sommer%'`} {
		if n := count(b, q); n != 0 {
			t.Errorf("still there: %d %s", n, q)
		}
	}
	do[any](b, "forgetCompany", map[string]any{"id": a.ID})
	for _, q := range []string{`company WHERE name='Hotel Astra'`, `kit_change WHERE coalesce(before,'')||coalesce(after,'') LIKE '%Hotel Astra%'`, `kit_act WHERE note LIKE '%Astra%'`, `proposal WHERE ref='routine/99'`, `x_find WHERE body MATCH 'Krüger'`} {
		if n := count(b, q); n != 0 {
			t.Errorf("still there: %d %s", n, q)
		}
	}
}

func TestAnAssistantPreparesAndAPersonDecides(t *testing.T) {
	b := start(t, true)
	x := b.named("Hotel Astra")
	raw, _ := json.Marshal(map[string]any{"companyId": x.ID, "to": []string{"m.sommer@hotel-astra.example"}, "subject": "Kurz", "text": "Hallo", "why": "Sie wartet."})
	out, err := b.R.Run(ida(t.Context(), who.Assistant), "sendMail", raw)
	if err != nil {
		t.Fatal(err)
	}
	w, ok := out.(desk.Waiting)
	if !ok || count(b, `moment WHERE state='leaving'`) != 0 {
		t.Fatalf("an assistant sent it: %T", out)
	}
	// Their yes is to what the card shows, not to what the assistant makes of it afterwards.
	code := func(name string, in any) string {
		_, err := op.Call[any](ida(t.Context(), who.Assistant), b.R, name, in)
		return fault.Of(err).Code
	}
	if c := code("acceptProposal", map[string]any{"id": w.Proposal, "title": w.Title, "changes": map[string]any{"text": "Etwas ganz anderes"}}); c != "not-seen-yet" || count(b, `moment WHERE state='leaving'`) != 0 {
		t.Errorf("a changed mail: %s", c)
	}
	if c := code("saveSettings", map[string]any{"alone": "answers"}); c != "needs-yes" || b.DB.Setting(t.Context(), "alone", "ask") != "ask" {
		t.Errorf("an assistant lets the AI answer alone: %s", c)
	}
	if out, err := b.R.Run(ida(t.Context(), who.Assistant), "answerAlone", json.RawMessage(`{"why":"Ida will es so."}`)); err != nil {
		t.Error(err)
	} else if w, ok := out.(desk.Waiting); !ok || b.DB.Setting(t.Context(), "alone", "ask") != "ask" {
		t.Errorf("it took no yes: %+v", out)
	} else if do[any](b, "acceptProposal", map[string]any{"id": w.Proposal}); b.DB.Setting(t.Context(), "alone", "ask") != "answers" {
		t.Error("the yes changed nothing")
	}
	// Agreed for tomorrow, and then they write: it does not leave without another look.
	do[any](b, "acceptProposal", map[string]any{"id": w.Proposal, "at": store.Time(time.Now().Add(20 * time.Hour))})
	if err := b.outdated(ida(t.Context(), who.Auto), x.ID); err != nil {
		t.Fatal(err)
	}
	if ps := b.cards(x.ID); len(ps) != 1 || !strings.Contains(ps[0].Why, "Inzwischen haben sie geschrieben") || count(b, `moment WHERE state='leaving'`) != 0 {
		t.Errorf("%+v", ps)
	}
}

func TestSearching(t *testing.T) {
	b := start(t, true)
	s := do[Search](b, "startSearch", map[string]any{"text": "Büros in Hamburg"})
	b.settle()
	got, err := b.search(ida(t.Context(), who.Page), s.ID)
	if err != nil || len(got.Found) != 3 || got.Found[0].Fit != 3 {
		t.Fatalf("%v %+v", err, got)
	}
	for _, p := range got.Found {
		if p.Quote == "" {
			t.Errorf("%s has no proof", p.Name)
		}
	}
	q := do[Question](b, "askOfAll", map[string]any{"text": "Welche Maschine haben sie?"})
	b.settle()
	for _, x := range do[Questions](b, "listQuestions", nil).Questions {
		if x.ID == q.ID && (len(x.Answers) < 5 || x.Left != 0) {
			t.Fatalf("%+v", x)
		}
	}
}

// Whatever the page, an assistant or the agent reads works with the example, in both languages.
func TestEverythingCanBeRead(t *testing.T) {
	b := start(t, true)
	in := map[string]any{"getCompany": map[string]any{"id": 1}, "getAround": map[string]any{"id": 1}, "getPerson": map[string]any{"id": 1}, "lookAtForgetting": map[string]any{"ref": "person/1"}, "getVCard": map[string]any{"id": 1}, "readContacts": map[string]any{"text": customers}, "getMoment": map[string]any{"id": 1}, "getMeeting": map[string]any{"id": 1}, "whoHasPaper": map[string]any{"id": 1}, "getMany": map[string]any{"id": 1}, "getMailProvider": map[string]any{"address": "ida@gmail.com"}, "getProposal": map[string]any{"id": 1}, "understandSearch": map[string]any{"text": "Kunden im Norden"}, "getSplit": map[string]any{"from": "nobody"}, "readForm": map[string]any{"form": "goal", "words": "60.000"}, "getAct": map[string]any{"act": do[app.Acts](b, "listLog", nil).Acts[0].ID}, "getFile": map[string]any{"id": b.one(`SELECT min(id) FROM kit_file`)}}
	for _, o := range b.R.All() {
		if o.Kind != op.Read || slices.Contains([]string{"getTalk", "say", "stopTalk"}, o.Name) {
			continue
		}
		for _, lang := range []string{"de", "en"} {
			p := who.From(ida(t.Context(), who.Page))
			p.Lang = lang
			raw, _ := json.Marshal(in[o.Name])
			if in[o.Name] == nil {
				raw = []byte(`{}`)
			}
			if _, err := b.R.Run(who.With(t.Context(), p), o.Name, raw); err != nil {
				t.Errorf("%s (%s): %v", o.Name, lang, err)
			}
		}
	}
	if len(do[Today](b, "getToday", nil).Cards) < 5 {
		t.Error("the example's desk is empty")
	}
}

// What a model wrote from memory does not become a phone number or an address.
func TestOnlyWhatStandsThere(t *testing.T) {
	const text = "Tel. 040 / 55 50-123, Am Sandtorkai 12, 20457 Hamburg, USt-IdNr. DE 123 456 789"
	for v, stays := range map[string]bool{
		"+49 40 5550123": true, "+49 40 5550124": false, "Am Sandtorkai 12": true, "Am Sandtorkai 14": false,
		"DE123456789": true, "DE123456780": false, "20457": true, "": false,
	} {
		if (there(v, text) != "") != stays {
			t.Errorf("%q: %q", v, there(v, text))
		}
	}
}

// The address and the phone stand below a mail. They are read once, however
// often the same lines come, and go with the person.
func TestWhatStandsBelowAMail(t *testing.T) {
	b := start(t, false)
	ctx := t.Context()
	do[Settings](b, "saveSettings", map[string]any{"company": "Morgenrot", "aboutUs": "Kaffee für Büros."})
	box, err := b.connect(ida(ctx, who.Page), Mailbox{Kind: "other", Address: "ida@morgenrot.example", Name: "Ida Brandt", Sub: "ida"}, "")
	if err != nil {
		t.Fatal(err)
	}
	asked := ""
	b.form = func(f map[string]bool, _, text string) any {
		switch {
		case f["all"]:
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Kunde GmbH"}}}
		case f["keptIds"]:
			asked = text
			var l learned
			l.Company.Street, l.Company.Zip, l.Company.City, l.Company.Phone = "Hafenweg 3", "20457", "Hamburg", "+49 40 9999999"
			return l
		case f["without"]:
			return step{Do: "nothing"}
		}
		return nil
	}
	ours, _ := b.ours(ctx)
	for i, text := range []string{"wir brauchen Kaffee.", "am besten bald."} {
		m := letter(fmt.Sprint(i, "@k"), "Ben Roth <ben@kunde.example>", "Ida Brandt <ida@morgenrot.example>", "Kaffee", text, time.Duration(5-i)*time.Hour)
		m.Signature = "Ben Roth\nKunde GmbH, Hafenweg 3, 20457 Hamburg"
		if err := b.take(ctx, box.ID, ours, m); err != nil {
			t.Fatal(err)
		}
	}
	b.settle()
	if strings.Count(asked, "Hafenweg 3") != 1 {
		t.Fatalf("the signature was read %d times", strings.Count(asked, "Hafenweg 3"))
	}
	x := b.named("Kunde GmbH")
	if x.Street != "Hafenweg 3" || x.City != "Hamburg" || x.Phone != "" {
		t.Fatalf("the address is missing, or a number nobody wrote came in: %+v", x)
	}
}

// Who is named in what a person tells was there, without anyone picking them.
func TestNamedPeopleWereThere(t *testing.T) {
	b := start(t, true)
	x := b.named("Stadtbäckerei Harms")
	for said, want := range map[string][]string{
		"Mit Rolf telefoniert, er zögert noch.":      {"Rolf Harms"},
		"Timo Harms rief an.":                        {"Timo Harms"},
		"Bei Harms angerufen, niemand ging ran.":     {"Rolf Harms", "Timo Harms"},
		"Jemand aus der Filiale rief wegen Milch an": nil,
	} {
		m := do[Moment](b, "addMoment", map[string]any{"companyId": x.ID, "kind": "call", "text": said})
		got, err := store.All[string](t.Context(), b.DB, `SELECT p.name FROM moment_person mp JOIN person p ON p.id=mp.person_id WHERE mp.moment_id=? ORDER BY p.name`, m.ID)
		if err != nil || strings.Join(got, ",") != strings.Join(want, ",") {
			t.Errorf("%s: %v %v", said, got, err)
		}
	}
}

// A mail that came back was read by nobody: the CRM says so, prepares another
// way, and offers the address no more until something comes from it.
func TestAMailThatCameBack(t *testing.T) {
	b := start(t, false)
	ctx := t.Context()
	do[Settings](b, "saveSettings", map[string]any{"company": "Morgenrot", "aboutUs": "Kaffee für Büros."})
	box, err := b.connect(ida(ctx, who.Page), Mailbox{Kind: "other", Address: "ida@morgenrot.example", Name: "Ida Brandt", Sub: "ida"}, "")
	if err != nil {
		t.Fatal(err)
	}
	asked := ""
	b.form = func(f map[string]bool, _, text string) any {
		switch {
		case f["all"]:
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Kunde GmbH"}}}
		case f["keptIds"]:
			return learned{}
		case f["without"]:
			asked = text
			return step{Do: "mail", Title: "Noch einmal", To: []string{"ben@kunde.example"}, Subject: "Kaffee", Text: "Hallo"}
		}
		return nil
	}
	ours, _ := b.ours(ctx)
	take := func(m mail.Mail) {
		t.Helper()
		if err := b.take(ctx, box.ID, ours, m); err != nil {
			t.Fatal(err)
		}
		b.settle()
	}
	take(letter("0@k", "Ida Brandt <ida@morgenrot.example>", "Ben Roth <ben@kunde.example>", "Kaffee", "Hier ist unser Angebot.", time.Hour))
	report := mail.Mail{From: mail.Who{Address: "mailer-daemon@morgenrot.example"}, Bulk: "sent by a machine", Returned: &mail.Returned{IDs: []string{"0@k"}, To: []string{}}}
	take(report)
	x := b.named("Kunde GmbH")
	mine := func() Moment {
		return do[Moments](b, "listMoments", map[string]any{"companyId": x.ID}).Moments[0]
	}
	if m := mine(); m.Back != nil {
		t.Fatalf("a late mail is no lost one: %+v", m.Back)
	}
	report.Returned.To, report.Returned.Why = []string{"ben@kunde.example"}, "gone"
	take(report)
	if m := mine(); m.Back == nil || m.Back.Why != "gone" {
		t.Fatalf("nobody says that it came back: %+v", m)
	}
	if !strings.Contains(asked, "did not reach ben@kunde.example: there is no such address") || !strings.Contains(asked, "leads nowhere") {
		t.Fatal("the next step was not thought over", asked)
	}
	if !b.deadEnd(ctx, "Ben@kunde.example") {
		t.Fatal("the address still counts")
	}
	if n, _ := store.One[int](ctx, b.DB, `SELECT count(*) FROM proposal WHERE state='open'`); n != 0 {
		t.Fatal("a mail to the same address was prepared")
	}
	take(letter("1@k", "Ben Roth <ben@kunde.example>", "Ida Brandt <ida@morgenrot.example>", "Kaffee", "Jetzt geht die Adresse wieder.", 0))
	if b.deadEnd(ctx, "ben@kunde.example") {
		t.Fatal("he wrote from it since")
	}
}
