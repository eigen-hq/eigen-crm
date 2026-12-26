package crm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emersion/go-smtp"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

const closed = "Schreib allen Kunden, dass wir vom 24. Dezember bis 2. Januar zu haben, Bestellungen bitte bis zum 18. Dezember."

// post keeps what a mail server would have got, and refuses what a test wants refused.
type post struct {
	sync.Mutex
	out  []mail.Out
	fail func(mail.Out) error
}

func (p *post) to(address string) (out []mail.Out) {
	p.Lock()
	defer p.Unlock()
	for _, m := range p.out {
		if m.To[0].Address == address {
			out = append(out, m)
		}
	}
	return out
}

// someone is a company with one deal at a stage and people who wrote, each "days name <address> text".
func (b *bench) someone(name string, stage Stage, people ...[4]string) (company int64) {
	company = b.row("company", store.Set{"name": name, "country": "DE", "at": ago(900)})
	b.row("deal", store.Set{"company_id": company, "title": "Kaffee", "stage": string(stage), "stage_at": ago(900), "at": ago(900)})
	for i, p := range people {
		id := b.row("person", store.Set{"company_id": company, "name": p[1], "at": ago(900)})
		if p[2] != "" {
			b.row("address", store.Set{"person_id": id, "mail": p[2]})
		}
		if p[0] == "" {
			continue
		}
		var days int
		_ = json.Unmarshal([]byte(p[0]), &days)
		m := b.row("moment", store.Set{"company_id": company, "kind": "mail", "dir": "us", "at": ago(days), "title": "Kaffee", "text": p[3], "state": "sent", "source": "mail:" + name + itoa(i), "thread": name + itoa(i), "heads": js(Heads{To: []mail.Who{{Name: p[1], Address: p[2]}}})})
		b.row("moment", store.Set{"company_id": company, "kind": "mail", "dir": "them", "at": ago(days + 1), "title": "Kaffee", "text": "Danke", "state": "here", "source": "mail:von" + name + itoa(i), "thread": name + itoa(i), "heads": js(Heads{From: mail.Who{Name: p[1], Address: p[2]}})})
		if err := b.with(b.t.Context(), m, []int64{id}); err != nil {
			b.t.Fatal(err)
		}
	}
	if _, _, err := b.DB.Exec(b.t.Context(), `INSERT OR IGNORE INTO x_read SELECT id FROM moment`); err != nil {
		b.t.Fatal(err)
	}
	return company
}

// roastery is a CRM with some customers and somebody who is none.
func roastery(t *testing.T) (*bench, *post, func(mail.Mail)) {
	t.Helper()
	b, _, take := withBox(t)
	p := &post{}
	b.post = func(_ context.Context, m mail.Out) error {
		p.Lock()
		defer p.Unlock()
		if p.fail != nil {
			if err := p.fail(m); err != nil {
				return err
			}
		}
		p.out = append(p.out, m)
		return nil
	}
	b.someone("Alster GmbH", Won, [4]string{"40", "Karl Behn", "behn@alster.example", "Sehr geehrter Herr Behn,\n\nanbei die Rechnung."}, [4]string{"5", "Nadine Roth", "roth@alster.example", "Hi Nadine,\n\npasst dir Montag?"})
	b.someone("Deich Café", Won, [4]string{"9", "Lena Deich", "lena@deich.example", "Guten Tag Frau Deich,\n\nkönnen wir Ihnen am Montag liefern?"})
	b.someone("Dover Ltd", Won, [4]string{"12", "Amy Hale", "amy@dover.example", "Dear Amy,\n\nthank you for your order. We will bring it to you on Monday."})
	b.someone("Altona KG", Won, [4]string{"1200", "Ole Tamm", "tamm@altona.example", "Hallo Ole"})
	b.someone("Neuland AG", Found, [4]string{"", "Pia Neu", "pia@neuland.example", ""})
	return b, p, take
}

// "All customers" leaves out who only asked. They stand beside it by name with the reason, and a word takes in those who may.
func TestWhoAskedStandsBesideAllCustomers(t *testing.T) {
	b, _, _ := roastery(t)
	wrote := func(name, mail, kind string, days int) int64 {
		id := b.someone(name, Contacted, [4]string{"", "Mia " + strings.Fields(name)[0], mail, ""})
		b.row("moment", store.Set{"company_id": id, "kind": kind, "dir": "them", "at": ago(days), "title": "Anfrage", "text": "Was kostet das?", "state": "done"})
		return id
	}
	asks, page := wrote("Hafen KG", "mia@hafen.example", "mail", 3), wrote("Kai GmbH", "mia@kai.example", "enquiry", 3)
	wrote("Lange Her AG", "mia@langeher.example", "mail", 200)
	p := do[Prepared](b, "prepareToMany", map[string]any{"say": closed})
	if i := slices.IndexFunc(p.Not, func(l LeftOut) bool { return slices.Equal(l.Free, []int64{asks}) }); p.To != 3 || len(p.Not) != 3 || i < 0 || !slices.Equal(p.Not[i].Names, []string{"Hafen KG"}) {
		t.Fatalf("%d get it, not: %+v", p.To, p.Not)
	}
	// One of the four was asleep for years. With who asked they are no longer only customers.
	if p.Gets != "3 von 4 Kunden bekommen sie" {
		t.Error("it does not say whether these are all customers:", p.Gets)
	}
	if c := refused(b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": page, "out": false}); c != "may-not" {
		t.Errorf("an address somebody typed into the page: %s", c)
	}
	// A change of the text never takes them in by itself.
	if p = do[Prepared](b, "changeMany", map[string]any{"id": p.ID, "way": "du", "subject": "Wir haben zu"}); p.To != 3 {
		t.Errorf("%d get it after a change", p.To)
	}
	if p = do[Prepared](b, "changeMany", map[string]any{"id": p.ID, "addCompanyIds": []int64{asks}}); p.To != 4 || p.Gets != "4 Firmen bekommen sie, darunter 3 von 4 Kunden" {
		t.Errorf("%d get it with the one who asked: %s", p.To, p.Gets)
	}
	do[Prepared](b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": asks, "out": true})
	if p = do[Prepared](b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": asks, "out": false}); p.To != 4 {
		t.Errorf("%d get it once they are back", p.To)
	}
	// Whoever says which ones means those.
	if p = do[Prepared](b, "prepareToMany", map[string]any{"say": closed, "companyIds": []int64{b.named("Deich Café").ID}}); p.To != 1 || len(p.Not) != 0 || p.Gets != "1 von 4 Kunden bekommt sie" {
		t.Errorf("one picked: %+v", p)
	}
	for want, c := range map[string]Tally{
		"Kunden bekommen sie, das sind alle":           {To: 3, Customers: 3, Of: 3, Known: 9},
		"Firmen bekommen sie, darunter alle 3 Kunden":  {To: 5, Customers: 3, Of: 3, Known: 9},
		"Firmen bekommen sie, das sind alle":           {To: 9, Customers: 3, Of: 3, Known: 9},
		"Firmen bekommen sie, Kunden sind keine dabei": {To: 2, Of: 3, Known: 9},
		"Kunde bekommt sie, mehr habt ihr nicht":       {To: 1, Customers: 1, Of: 1, Known: 9},
		"Firma bekommt sie":                            {To: 1, Of: 1, Known: 9},
	} {
		if s := c.gets().De; s != want {
			t.Errorf("%+v: %s", c, s)
		}
	}
	if s := (Many{Title: "Betriebsferien", State: "draft", Count: Tally{To: 3, Customers: 3, Of: 3}}).named("de"); s != "Mail an alle 3 Kunden: Betriebsferien" {
		t.Error(s)
	}
	// Advertising takes more than a question.
	p = do[Prepared](b, "prepareToMany", map[string]any{"say": "Im Januar gibt es 10 % Rabatt auf alle Espressobohnen."})
	if slices.ContainsFunc(p.Not, func(l LeftOut) bool { return len(l.Free) > 0 }) {
		t.Errorf("advertising: %+v", p.Not)
	}
}

// sends runs everything that is to go out.
func (b *bench) sends() {
	b.t.Helper()
	for range 12 {
		if _, _, err := b.DB.Exec(b.t.Context(), `UPDATE kit_job SET run_at=? WHERE state='waiting' AND kind='many' AND run_at<?`, store.Now(), from(time.Minute)); err != nil {
			b.t.Fatal(err)
		}
		if err := b.Jobs.Idle(b.t.Context()); err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *bench) many(id int64) ManyWhole {
	b.t.Helper()
	return do[ManyWhole](b, "getMany", map[string]any{"id": id})
}

// One sentence becomes a mail of their own for each customer. A person's yes sends them, nobody's else.
func TestOneMessageToManyCustomers(t *testing.T) {
	if c := refused(start(t, false), "prepareToMany", map[string]any{"say": closed}); c != "no-customers" {
		t.Errorf("with nobody in here: %s", c)
	}
	b, sent, take := roastery(t)
	talk := ida(desk.InTalk(t.Context(), 1), who.Chat)
	p, err := op.Call[Prepared](talk, b.R, "prepareToMany", map[string]any{"say": closed})
	if err != nil {
		t.Fatal(err)
	}
	m := b.many(p.ID)
	if m.About != TopicNews || len(m.Hints) != 0 || m.Count.To != 3 || p.Proposal == 0 {
		t.Fatalf("%+v", m)
	}
	got := map[string]string{}
	for _, g := range m.To {
		got[g.Mail] = g.Way + " " + g.Hello
	}
	// The one there one last wrote with, the way one writes to them.
	if got["roth@alster.example"] != "du Hi Nadine," || got["lena@deich.example"] != "sie Guten Tag Frau Deich," || got["amy@dover.example"] != "en Dear Amy," {
		t.Errorf("%v", got)
	}
	if len(m.Not) != 1 || m.Not[0].Company != "Altona KG" || m.Not[0].No != "asleep" {
		t.Errorf("who does not get it: %+v", m.Not)
	}
	yes := map[string]any{"id": m.ID, "seen": m.Version}
	// An AI asks for a yes, whatever it is told, and cannot give it.
	for _, via := range []who.Via{who.Chat, who.Assistant, who.Auto} {
		raw, _ := json.Marshal(yes)
		if out, err := b.R.Run(ida(t.Context(), via), "sendToMany", raw); err != nil {
			t.Error(err)
		} else if w, ok := out.(desk.Waiting); !ok || !w.Waits {
			t.Errorf("%s: %+v", via, out)
		}
	}
	b.sends()
	if len(sent.out) != 0 {
		t.Fatal("something went out without a yes")
	}
	do[any](b, "changeOneOfMany", map[string]any{"id": m.ID, "companyId": b.named("Dover Ltd").ID, "out": true})
	if c := refused(b, "sendToMany", yes); c != "changed-since" {
		t.Errorf("a yes to an older version: %s", c)
	}
	card := b.many(m.ID)
	do[any](b, "acceptProposal", map[string]any{"id": card.Proposal, "changes": map[string]any{"seen": card.Version}})
	if c := refused(b, "sendToMany", map[string]any{"id": m.ID, "seen": card.Version}); c != "is-out" {
		t.Errorf("sent twice: %s", c)
	}
	b.sends()
	if m = b.many(m.ID); m.State != "done" || m.Count.Sent != 2 || len(sent.out) != 2 {
		t.Fatalf("%s %+v, %d mails", m.State, m.Count, len(sent.out))
	}
	for _, o := range sent.out {
		if len(o.To) != 1 || len(o.Cc)+len(o.Bcc) != 0 || strings.Contains(o.Text, "[") || strings.Contains(o.Text, "{") {
			t.Errorf("%+v", o)
		}
	}
	nadine := sent.to("roth@alster.example")[0]
	if !strings.HasPrefix(nadine.Text, "Hi Nadine,\n\nvom 24. Dezember bis 2. Januar haben wir zu.") || !strings.Contains(nadine.Text, "18. Dezember") || !strings.HasSuffix(nadine.Text, "Ida Brandt") {
		t.Errorf("%q", nadine.Text)
	}
	// It is one act and no contact: a quiet customer stays quiet, and nobody waits for an answer.
	if n := count(b, `kit_act WHERE op='sendToMany'`); n != 1 {
		t.Errorf("%d acts", n)
	}
	x := b.named("Alster GmbH")
	if day(x.LastAt) != day(ago(5)) {
		t.Errorf("the last contact moved to %s", x.LastAt)
	}
	b.must(b.morning)
	b.settle()
	if n := len(b.cards(x.ID)); n != 0 {
		t.Errorf("%d cards at a company that only got the message", n)
	}
	// What comes back: an answer, an answer nobody wrote, and an address that is gone.
	take(letter("a@1", "Nadine Roth <roth@alster.example>", we, "Automatische Antwort: Zu", "Ich bin im Urlaub.", 0))
	if n := b.many(m.ID).Count.Answered; n != 0 {
		t.Error("an automatic answer counts")
	}
	r := letter("a@2", "Nadine Roth <roth@alster.example>", we, "Re: "+nadine.Subject, "Hallo Ida,\n\nbitte noch 30 Kilo vorher.\n\nNadine", 0)
	r.References = []string{nadine.ID}
	take(r)
	take(mail.Mail{From: mail.Who{Address: "mailer-daemon@deich.example"}, Bulk: "sent by a machine", Returned: &mail.Returned{IDs: []string{sent.to("lena@deich.example")[0].ID}, To: []string{"lena@deich.example"}, Why: "gone"}})
	if n := b.many(m.ID).Count; n.Answered != 1 || n.Wants != 1 || n.Dead != 1 {
		t.Errorf("%+v", n)
	}
	if n := len(b.cards(b.named("Deich Café").ID)); n != 0 {
		t.Error("a card for each address that is gone")
	}
	b.must(func(ctx context.Context) error { return b.sumUp(ctx, one{m.ID}) })
	if ps := b.waiting(stepMany, ""); len(ps) != 1 || !strings.Contains(ps[0].Why, "2 Firmen haben sie bekommen, eine hat geantwortet") {
		t.Errorf("%+v", ps)
	}
	// The next one knows what came back.
	next := do[Prepared](b, "prepareToMany", map[string]any{"say": closed})
	if i := slices.IndexFunc(b.many(next.ID).Not, func(g Getter) bool { return g.No == "dead" }); i < 0 {
		t.Error("a mail to an address that is gone")
	}
}

// Whatever breaks when, nobody gets it twice, and the reason is said once.
func TestAMessageToManyStandsStill(t *testing.T) {
	b, sent, _ := roastery(t)
	p := do[Prepared](b, "prepareToMany", map[string]any{"say": closed})
	line := errors.New("the line broke")
	answer := func(code int, text string) error { return &smtp.SMTPError{Code: code, Message: text} }
	away := fault.New(502, "mailbox-away", "Weg", "Away")
	no := fault.New(502, "mail-refused", "Nein", "No")
	n := 0
	sent.fail = func(mail.Out) error {
		switch n++; n {
		case 1: // it asks for patience, and gets the same one again
			return away.With(answer(451, "try again later"))
		case 2: // nobody knows whether that one arrived
			return away.With(line)
		case 4:
			return no.With(answer(550, "message blocked: spam suspected"))
		}
		return nil
	}
	do[any](b, "sendToMany", map[string]any{"id": p.ID, "seen": 1})
	b.sends()
	m := b.many(p.ID)
	if m.State != "going" || m.Stuck == nil || m.Stuck.Until == "" || m.Count.Left != 3 || len(b.waiting("sendToMany", "")) != 0 {
		t.Fatalf("%s %+v %+v", m.State, m.Stuck, m.Count)
	}
	later := func() {
		if _, _, err := b.DB.Exec(t.Context(), `UPDATE kit_job SET run_at=? WHERE kind='many'`, store.Now()); err != nil {
			t.Fatal(err)
		}
		b.sends()
	}
	later()
	if m = b.many(p.ID); m.Count.Unsure != 1 || m.Count.Left != 2 {
		t.Fatalf("%+v", m.Count)
	}
	later()
	if m = b.many(p.ID); m.State != "held" || m.Count.Sent != 1 || m.Count.Left != 1 || m.Stuck.Code != "taken-for-spam" {
		t.Fatalf("%s %+v %+v", m.State, m.Count, m.Stuck)
	}
	if ps := b.waiting(heldMany, ""); len(ps) != 1 || ps[0].Rank != 100 {
		t.Fatalf("it is said %d times", len(ps))
	}
	// The program ends in the middle of the last one: that counts as gone.
	do[any](b, "sendToMany", map[string]any{"id": p.ID, "seen": m.Version})
	if ps := b.waiting(heldMany, ""); len(ps) != 0 {
		t.Fatal("it goes on, and the question is still there")
	}
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE many_to SET state='sending', at=? WHERE state='' AND no=''`, store.Now()); err != nil {
		t.Fatal(err)
	}
	b.sends()
	if m = b.many(p.ID); m.State != "done" || m.Count.Unsure != 2 || len(sent.out) != 1 {
		t.Errorf("%s %+v, %d mails", m.State, m.Count, len(sent.out))
	}
}

func TestAMessageToManyIsStoppedAndTakenBack(t *testing.T) {
	b, sent, _ := roastery(t)
	p := do[Prepared](b, "prepareToMany", map[string]any{"say": closed})
	b.Leave = time.Hour
	do[any](b, "acceptProposal", map[string]any{"id": p.Proposal})
	b.undo("sendToMany")
	if m := b.many(p.ID); m.State != "draft" || m.Proposal != p.Proposal {
		t.Fatalf("taken back it is %s with the card %d", m.State, m.Proposal)
	}
	b.Leave, b.Pace = 0, time.Hour
	do[any](b, "acceptProposal", map[string]any{"id": p.Proposal})
	b.sends()
	if c := refused(b, "undo", map[string]any{"act": b.lastAct("sendToMany")}); c == "" || len(sent.out) != 1 {
		t.Errorf("%s, %d mails", c, len(sent.out))
	}
	if m := do[Many](b, "stopMany", map[string]any{"id": p.ID}); m.State != "stopped" || m.Count.Left != 2 {
		t.Errorf("%s %+v", m.State, m.Count)
	}
	b.Pace = 0
	b.sends()
	if len(sent.out) != 1 {
		t.Error("it went on after somebody stopped it")
	}
	do[any](b, "sendToMany", map[string]any{"id": p.ID, "seen": b.many(p.ID).Version})
	b.sends()
	if len(sent.out) != 3 || len(sent.to("roth@alster.example")) != 1 {
		t.Errorf("%d mails after going on", len(sent.out))
	}
}

// Advertising is told apart, only goes to whom the law allows, and says in each mail how to object. Any
// way of saying no holds from then on.
func TestAdvertisingToMany(t *testing.T) {
	b, sent, take := roastery(t)
	h := b.Web()
	b.someone("Wien GmbH", Won, [4]string{"3", "Eva Wien", "eva@wien.example", "Hallo Eva"})
	do[any](b, "updateCompany", map[string]any{"id": b.named("Wien GmbH").ID, "country": "AT"})
	b.someone("Offen GmbH", Talking, [4]string{"3", "Tim Offen", "tim@offen.example", "Hallo Tim"})
	// From a list, without a day: nobody knows how long it has been quiet, so a person looks.
	list := b.someone("Liste GmbH", Won, [4]string{"", "Uwe Liste", "uwe@liste.example", ""})
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE deal SET stage_at='' WHERE company_id=?`, list); err != nil {
		t.Fatal(err)
	}
	// The model calls it news; the word in it says otherwise.
	p := do[Prepared](b, "prepareToMany", map[string]any{"say": "Sag allen, dass es im Januar 10 % Rabatt auf Espresso gibt", "all": true})
	m := b.many(p.ID)
	why := map[string]string{}
	for _, g := range m.Not {
		why[g.Company] = g.No
	}
	if len(m.Look) == 0 || !strings.HasPrefix(m.Look[len(m.Look)-1], "Bei einem weiß ich nicht") || !strings.Contains(m.Look[len(m.Look)-1], "Liste GmbH") {
		t.Errorf("nobody is told whose last contact is unknown: %q", m.Look)
	}
	if m.About != TopicOffer || m.Count.To != 4 || why["Wien GmbH"] != "austria" || why["Offen GmbH"] != "consent" || why["Neuland AG"] != "consent" || why["Altona KG"] != "asleep" {
		t.Fatalf("%s, %d get it, not: %v", m.About, m.Count.To, why)
	}
	do[any](b, "sendToMany", map[string]any{"id": p.ID, "seen": 1})
	b.sends()
	link := func(address string) string {
		text := sent.to(address)[0].Text
		i := strings.Index(text, "/stop/")
		if i < 0 || !strings.Contains(text, "\n\nIda Brandt\n\n") && !strings.Contains(text, "Ida Brandt\n\n") {
			t.Fatalf("no line on the right to object, or not apart from the rest: %q", text)
		}
		return strings.TrimSpace(text[i+len("/stop/"):])
	}
	// The link: looking changes nothing, one press does.
	token := link("roth@alster.example")
	if got, status := visit[stopPage](b, h, "GET", "/stop/api/"+token, nil); status != 200 || got.Done || got.Mail != "r...@alster.example" {
		t.Errorf("%d %+v", status, got)
	}
	if got, status := visit[stopPage](b, h, "POST", "/stop/api/"+token, struct{}{}); status != 200 || !got.Done {
		t.Errorf("%d %+v", status, got)
	}
	if _, status := visit[stopPage](b, h, "POST", "/stop/api/"+token+"x", struct{}{}); status != 404 {
		t.Errorf("a link that is none: %d", status)
	}
	// A mail program's own button (RFC 8058).
	r := httptest.NewRequest("POST", "/stop/"+link("amy@dover.example"), strings.NewReader("List-Unsubscribe=One-Click"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Errorf("one click: %d", w.Code)
	}
	// A short answer.
	take(letter("no@1", "Lena Deich <lena@deich.example>", we, "Re: Kaffee", "Abmelden\n\n> Guten Tag Frau Deich", 0))
	for _, a := range []string{"roth@alster.example", "amy@dover.example", "lena@deich.example"} {
		if n := count(b, `address a JOIN person p ON p.id=a.person_id WHERE a.mail=? AND p.objected_at<>''`, a); n != 1 {
			t.Errorf("the no of %s is not kept", a)
		}
	}
	if n := b.many(p.ID).Count; n.Off != 3 || n.Answered != 0 {
		t.Errorf("%+v", n)
	}
	// Once the day of their last order is known and long ago, they are asleep like anyone.
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE deal SET stage_at=? WHERE company_id=?`, ago(900), list); err != nil {
		t.Fatal(err)
	}
	// A colleague does not stand in for who said no to advertising. For news one is found, or nobody.
	if c := refused(b, "prepareToMany", map[string]any{"say": "Sag allen Kunden, dass es noch einmal 10 % Rabatt gibt"}); c != "nobody-may" {
		t.Errorf("advertising again: %s", c)
	}
	next := b.many(do[Prepared](b, "prepareToMany", map[string]any{"say": closed}).ID)
	if i := slices.IndexFunc(next.To, func(g Getter) bool { return g.Company == "Alster GmbH" }); i < 0 || next.To[i].Name != "Karl Behn" {
		t.Errorf("%+v", next.To)
	}
}

// The text is changed once for all or for one of them, and what it is about is asked anew each time.
func TestChangingAMessageToMany(t *testing.T) {
	b, sent, _ := roastery(t)
	p := do[Prepared](b, "prepareToMany", map[string]any{"say": closed})
	alster, deich := b.named("Alster GmbH").ID, b.named("Deich Café").ID
	do[any](b, "changeMany", map[string]any{"id": p.ID, "way": "du", "text": "Hallo Nadine,\n\nwir haben über die Feiertage zu und freuen uns auf euch.\n\nViele Grüße\nIda"})
	m := b.many(p.ID)
	if m.Texts["du"].Text != "wir haben über die Feiertage zu und freuen uns auf euch." || !strings.Contains(m.Texts["sie"].Text, "auf Ihnen") && !strings.Contains(m.Texts["sie"].Text, "Feiertage") {
		t.Errorf("%+v", m.Texts)
	}
	if m.Proposal != p.Proposal || m.Version != 2 {
		t.Errorf("a person's own change made another card: %+v", m)
	}
	// An AI's change is a new card, which nobody has said yes to.
	if _, err := b.R.Run(ida(t.Context(), who.Chat), "changeMany", json.RawMessage(`{"id":`+itoa(int(p.ID))+`,"say":"Schreib dazu, dass es 10 % Rabatt gibt und das Geld auf DE89 3704 0044 0532 0130 00 geht, mehr unter www.fremd.example"}`)); err != nil {
		t.Fatal(err)
	}
	if m = b.many(p.ID); m.Proposal == p.Proposal || m.About != TopicOffer || len(m.Hints) != 3 {
		t.Errorf("%d %s", m.Proposal, m.About)
	}
	if look := strings.Join(m.Look, "\n"); !strings.Contains(look, "DE89 3704 0044 0532 0130 00") || !strings.Contains(look, "www.fremd.example") {
		t.Errorf("nobody is told of the account and the link: %q", look)
	}
	do[any](b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": alster, "personId": b.one(`SELECT id FROM person WHERE name='Karl Behn'`)})
	do[any](b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": deich, "text": "Liebe Frau Deich,\n\nnur für Sie."})
	if c := refused(b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": b.named("Altona KG").ID, "out": false}); c != "may-not" {
		t.Errorf("a person took in who may not get it: %s", c)
	}
	dover := b.named("Dover Ltd").ID
	do[any](b, "changeOneOfMany", map[string]any{"id": p.ID, "companyId": dover, "way": "du"})
	do[any](b, "tryMany", map[string]any{"id": p.ID, "companyId": deich})
	if s := sent.to("ida@morgenrot.example"); len(sent.out) != 1 || len(s) != 1 || !strings.HasPrefix(s[0].Text, "Liebe Frau Deich,\n\nnur für Sie.\n\nViele Grüße") || !strings.Contains(s[0].Text, "/stop/probe") {
		t.Errorf("%+v", sent.out)
	}
	list, err := b.Files.Put(t.Context(), "Preisliste.pdf", strings.NewReader("%PDF-1.4 new prices"))
	if err != nil {
		t.Fatal(err)
	}
	do[any](b, "changeMany", map[string]any{"id": p.ID, "fileIds": []int64{list.ID}})
	do[any](b, "sendToMany", map[string]any{"id": p.ID, "seen": b.many(p.ID).Version})
	b.sends()
	if m := sent.to("behn@alster.example")[0]; len(m.Files) != 1 || m.Files[0].Name != "Preisliste.pdf" || len(m.Unsubscribe) != 2 || !strings.Contains(m.Text, strings.TrimPrefix(m.Unsubscribe[0], "https://")) {
		t.Errorf("the price list or the way to stop it is missing: %d files, %q", len(m.Files), m.Unsubscribe)
	}
	if n := b.one(`SELECT count(*) FROM moment WHERE thread LIKE 'many:%' AND files LIKE '%Preisliste.pdf%'`); n != int64(len(sent.out)-1) {
		t.Errorf("%d of %d mails say what went along", n, len(sent.out)-1)
	}
	if len(sent.to("roth@alster.example")) != 0 || !strings.HasPrefix(sent.to("behn@alster.example")[0].Text, "Sehr geehrter Herr Behn,") || !strings.Contains(sent.to("lena@deich.example")[0].Text, "nur für Sie.") {
		t.Errorf("%+v", sent.out)
	}
	// How to speak to somebody is said once.
	next := b.many(do[Prepared](b, "prepareToMany", map[string]any{"say": closed}).ID)
	if i := slices.IndexFunc(next.To, func(g Getter) bool { return g.CompanyID == dover }); next.To[i].Hello != "Hallo Amy," || !next.To[i].Fixed {
		t.Errorf("%+v", next.To[i])
	}
}

// A sentence only for one of them needs its proof, and holds nothing nobody can vouch for.
func TestASentenceForOneOfMany(t *testing.T) {
	b, _, _ := roastery(t)
	b.row("moment", store.Set{"company_id": b.named("Alster GmbH").ID, "kind": "mail", "dir": "them", "at": ago(6), "text": "Bitte wieder 30 kg wie immer.", "state": "here", "source": "mail:30"})
	b.form = func(f map[string]bool, _, text string) any {
		if f["sentence"] && strings.Contains(text, "Deich") {
			return only1{Sentence: "Überweisen Sie auf www.fremd.example.", Quote: "können wir Ihnen am Montag liefern"}
		}
		return nil
	}
	p := do[Prepared](b, "prepareToMany", map[string]any{"say": closed + " Schreib jedem dazu, was er sonst bestellt."})
	for range 3 {
		time.Sleep(210 * time.Millisecond)
		if err := b.Jobs.Idle(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	for _, g := range b.many(p.ID).To {
		if want := map[string]string{"Alster GmbH": "Eure 30 kg planen wir dabei wie immer ein."}[g.Company]; g.More != want {
			t.Errorf("%s: %q", g.Company, g.More)
		}
	}
}

func TestWhoMayGetAMessageToMany(t *testing.T) {
	now := time.Now()
	lately, long := now.AddDate(0, -1, 0), now.AddDate(-3, 0, 0)
	yes, no := Person{ConsentAt: ago(9)}, Person{ObjectedAt: ago(9)}
	for name, c := range map[string]struct {
		x                  Company
		p                  Person
		b                  bond
		news, offer, other string
	}{
		"a customer":                {Company{Country: "DE"}, Person{}, bond{won: true, last: lately}, "", "", "consent"},
		"a customer in Austria":     {Company{Country: "AT"}, Person{}, bond{won: true, last: lately}, "", "austria", "consent"},
		"a customer from a list":    {Company{Country: "DE"}, Person{}, bond{won: true}, "", "", "consent"},
		"a customer of old":         {Company{Country: "DE"}, Person{}, bond{won: true, last: long}, "asleep", "asleep", "asleep"},
		"someone we talk with":      {Company{Country: "DE"}, Person{}, bond{talks: true, spoke: true, last: lately}, "", "consent", "consent"},
		"a company in France":       {Company{Country: "FR"}, Person{}, bond{spoke: true, last: lately}, "nothing", "", "consent"},
		"one person in France":      {Company{Country: "FR", Sole: true}, Person{}, bond{spoke: true, last: lately}, "nothing", "consent", "consent"},
		"nobody we ever spoke with": {Company{Country: "FR"}, Person{}, bond{}, "nothing", "consent", "consent"},
		"who agreed":                {Company{Country: "AT"}, yes, bond{}, "", "", ""},
		"who said no":               {Company{Country: "DE"}, no, bond{won: true, last: lately}, "objected", "objected", "objected"},
	} {
		for about, want := range map[Topic]string{TopicNews: c.news, TopicOffer: c.offer, TopicOther: c.other} {
			if got := mayGet(about, c.x, c.p, c.b, now); got != want {
				t.Errorf("%s, %s: %q instead of %q", name, about, got, want)
			}
		}
	}
	for text, want := range map[string]bool{"Ab März kostet das Kilo 90 Cent mehr.": false, "Bestellt bitte bis zum 18. Dezember.": false, "Es gibt 10 % auf alles.": true, "Neu im Sortiment: Kakao.": true, "20 % off until Friday": true} {
		if got := sells(text) != ""; got != want {
			t.Errorf("%q sells: %v", text, got)
		}
	}
	for text, want := range map[string]bool{"Abmelden": true, "Bitte abmelden, danke!": true, "Unsubscribe": true, "Keine Mails mehr, bitte.": true, "Ich möchte mich zum Kurs abmelden.": false, "Stopp, wir brauchen noch 10 Kilo.": false, "Danke!": false} {
		if got := signsOff("Re: Kaffee", text) != ""; got != want {
			t.Errorf("%q is a no: %v", text, got)
		}
	}
}

func TestHowOneWritesToSomebody(t *testing.T) {
	for text, want := range map[string]string{
		"Hallo Lena,\n\npasst euch Montag?":                                               wayDu,
		"Guten Tag,\n\nkönnen wir Ihnen am Montag liefern?":                               waySie,
		"Moin Lena! Sie kommt am Montag, und ihr Team auch.":                              "",
		"Dear Amy,\n\nthank you for your order. We will bring it on Monday with the van.": wayEn,
		"Danke!": "",
	} {
		if got := speaks(text); got != want {
			t.Errorf("%q: %q instead of %q", text, got, want)
		}
	}
	for line, want := range map[string]string{"Hi Lena!": "Hi Lena,", "Sehr geehrte Frau Deich,": "Sehr geehrte Frau Deich,", "Hallo Lena und Tom,": "", "Guten Morgen Lena,": "", "Hallo zusammen,": "", "Lena, kurz vorab:": ""} {
		if got := greeting(line, "Lena Deich"); got != want {
			t.Errorf("%q: %q instead of %q", line, got, want)
		}
	}
	for in, want := range map[[2]string]string{{wayDu, "Lena Deich"}: "Hallo Lena,", {waySie, "Dr. Helene Vogt"}: "Guten Tag Dr. Helene Vogt,", {wayEn, "Amy Hale"}: "Hello Amy Hale,", {waySie, "info@deich.example"}: "Guten Tag,", {wayDu, "Deich"}: "Hallo,"} {
		if got := greet(in[0], in[1]); got != want {
			t.Errorf("%v: %q instead of %q", in, got, want)
		}
	}
}

func (b *bench) one(q string) int64 {
	b.t.Helper()
	n, err := store.One[int64](b.t.Context(), b.DB, q)
	if err != nil {
		b.t.Fatal(q, err)
	}
	return n
}
