package crm

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// copyOf is the page somebody reads in their copy.
func (b *bench) copyOf(in map[string]any) string {
	b.t.Helper()
	f, raw, err := b.Files.Read(b.t.Context(), do[app.Copy](b, "exportPerson", in).File.ID)
	if err != nil {
		b.t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(raw), f.Size)
	if err != nil {
		b.t.Fatal(err)
	}
	page, err := fs.ReadFile(z, "Zum Lesen.html")
	if err != nil {
		b.t.Fatal(err)
	}
	return string(page)
}

// has gives every place of the database where a text still stands, but for the search index.
func (b *bench) has(text string) []string {
	b.t.Helper()
	ctx := b.t.Context()
	tables, err := store.All[string](ctx, b.DB, `SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'x_find%' AND name NOT LIKE 'sqlite%'`)
	if err != nil {
		b.t.Fatal(err)
	}
	var out []string
	for _, t := range tables {
		cols, err := store.All[string](ctx, b.DB, `SELECT name FROM pragma_table_info(?)`, t)
		if err != nil {
			b.t.Fatal(err)
		}
		for _, col := range cols {
			if n := count(b, `"`+t+`" WHERE CAST("`+col+`" AS TEXT) LIKE ?`, "%"+text+"%"); n > 0 {
				out = append(out, t+"."+col)
			}
		}
	}
	if n := count(b, `x_find WHERE body MATCH ?`, `"`+text+`"`); n > 0 {
		out = append(out, "x_find")
	}
	return out
}

// box is a CRM of our own with one mailbox, and take lets a mail come in.
func withBox(t *testing.T) (b *bench, box Mailbox, take func(mail.Mail)) {
	t.Helper()
	b = start(t, false)
	do[Settings](b, "saveSettings", map[string]any{"company": "Morgenrot", "website": "morgenrot.example", "aboutUs": "Kaffee für Büros."})
	box, err := b.connect(ida(t.Context(), who.Page), Mailbox{Kind: "other", Address: "ida@morgenrot.example", Name: "Ida Brandt", Sub: "ida"}, "sealed-password")
	if err != nil {
		t.Fatal(err)
	}
	b.form = func(f map[string]bool, _, text string) any {
		if !f["all"] {
			return nil
		}
		var out []verdict
		for i := range strings.Split(text, "\n## ")[1:] {
			out = append(out, verdict{N: i + 1, Is: "relation", Name: "Kunde GmbH"})
		}
		return map[string]any{"all": out}
	}
	ours, _ := b.ours(t.Context())
	return b, box, func(m mail.Mail) {
		t.Helper()
		if err := b.take(t.Context(), box.ID, ours, m); err != nil {
			t.Fatal(err)
		}
		b.settle()
	}
}

const ben, we = "Ben Roth <ben@kunde.example>", "Ida Brandt <ida@morgenrot.example>"

// A no to being approached holds for every way a mail can take to them, and longer than their entry.
func TestANoHoldsWhereverAMailGoes(t *testing.T) {
	b, _, take := withBox(t)
	take(letter("1@k", ben, we, "Kaffee", "Hallo Ida,\n\nwir brauchen 20 Kilo im Monat.\n\nBen", 3*time.Hour))
	x := b.named("Kunde GmbH")
	other := do[Company](b, "createCompany", map[string]any{"name": "Andere GmbH", "domain": "andere.example"})
	p := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]
	mailTo := func(company int64, more map[string]any) map[string]any {
		m := map[string]any{"companyId": company, "subject": "Kaffee", "text": "Hallo", "basis": NoAd}
		for k, v := range more {
			m[k] = v
		}
		return m
	}
	b.Leave = time.Hour
	do[any](b, "sendMail", mailTo(x.ID, map[string]any{"to": []string{"Ben@Kunde.example"}}))

	// Whoever answers for them may note it at once, an AI too.
	if _, err := b.R.Run(ida(t.Context(), who.Chat), "noteConsent", json.RawMessage(`{"id":`+itoa(int(p.ID))+`,"yes":false,"how":"Am Telefon"}`)); err != nil {
		t.Fatal(err)
	}
	if do[Known](b, "getPerson", map[string]any{"id": p.ID}).Person.ObjectedAt == "" {
		t.Fatal("the no waits for somebody's yes")
	}
	b.settle()
	if n := count(b, `moment WHERE state='sent'`); n != 0 {
		t.Error("what was on its way when they said no went out")
	}
	for name, m := range map[string]map[string]any{
		"to":               mailTo(x.ID, map[string]any{"to": []string{"ben@kunde.example"}}),
		"cc":               mailTo(x.ID, map[string]any{"to": []string{"info@kunde.example"}, "cc": []string{" BEN@kunde.example "}}),
		"with a name":      mailTo(x.ID, map[string]any{"to": []string{"Ben Roth <ben@kunde.example>"}}),
		"under another":    mailTo(other.ID, map[string]any{"to": []string{"chef@andere.example"}, "cc": []string{"ben@kunde.example"}}),
		"below an old one": mailTo(x.ID, map[string]any{"to": []string{"ben@kunde.example"}, "replyTo": b.find("mail:1@k")}),
	} {
		if c := refused(b, "sendMail", m); c != "objected" {
			t.Errorf("%s: %s", name, c)
		}
	}
	take(letter("2@k", ben, we, "Rechnung", "Schickt ihr mir die Rechnung noch einmal?", 0))
	do[any](b, "sendMail", mailTo(x.ID, map[string]any{"to": []string{"ben@kunde.example"}, "replyTo": b.find("mail:2@k")}))

	// Forgotten, and one day back again: the no is still there, their address is not.
	do[any](b, "forgetCompany", map[string]any{"id": x.ID})
	if at := b.has("ben@kunde"); len(at) != 0 {
		t.Error("their address still stands in", at)
	}
	take(letter("3@k", ben, we, "Hallo", "Ich bin noch einmal da.", 0))
	x = b.named("Kunde GmbH")
	if p = do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]; p.ObjectedAt == "" {
		t.Error("their no is forgotten too")
	}
	do[any](b, "noteConsent", map[string]any{"id": p.ID, "yes": true, "how": "Rief an und möchte es wieder"})
	do[any](b, "sendMail", mailTo(x.ID, map[string]any{"to": []string{"ben@kunde.example"}}))
	if at, err := b.saidNo(t.Context(), "ben@kunde.example"); at != "" || err != nil {
		t.Error("the old no is still kept", err)
	}
}

// A company that goes takes along what waits for a yes about it, also what is only being worked out, and the
// mail that is still in the mailbox does not bring it back.
func TestADeletedCompanyStaysAwayWithItsCards(t *testing.T) {
	b, _, take := withBox(t)
	waiting := func() int { return count(b, `proposal WHERE state IN ('open','later','timed','failed')`) }
	lay := func(refs ...string) {
		t.Helper()
		for _, r := range refs {
			if _, err := b.Desk.Propose(ida(t.Context(), who.Rule), desk.Proposal{Kind: stepTask, Title: "Muster schicken", Ref: r, For: "ida"}); err != nil {
				t.Fatal(r, err)
			}
		}
	}
	about := func(x Company) []string {
		t.Helper()
		p := do[Promise](b, "addPromise", map[string]any{"companyId": x.ID, "ours": true, "text": "Muster schicken", "due": b.day(3)})
		d := do[Deal](b, "createDeal", map[string]any{"companyId": x.ID, "title": "Kaffee"})
		return []string{ref("company", x.ID), ref("promise", p.ID), ref("deal", d.ID)}
	}
	ours := letter("1@m", we, ben, "Kaffee", "Hallo Ben,\n\nhier ist unser Angebot.", 3*time.Hour)
	take(letter("1@k", ben, we, "Kaffee", "Hallo Ida,\n\nwir brauchen 20 Kilo im Monat.\n\nBen", 4*time.Hour))
	take(ours)
	x := b.named("Kunde GmbH")

	// Taken out, they go, and undo brings them back.
	lay(about(x)...)
	before := waiting()
	do[any](b, "leaveOut", map[string]any{"companyId": x.ID})
	if n := waiting(); n != before-3 {
		t.Errorf("%d of %d cards still wait for a company that was taken out", n, before)
	}
	b.undo("leaveOut")
	if n := waiting(); n != before {
		t.Errorf("%d of %d cards are back", n, before)
	}

	// Deleted for good while the next step is worked out: nothing of it is laid down.
	was, asked := b.form, false
	b.form = func(f map[string]bool, system, text string) any {
		if !f["without"] {
			return was(f, system, text)
		}
		if !asked {
			asked = true
			do[any](b, "forgetCompany", map[string]any{"id": x.ID})
		}
		return step{Do: "mail", Title: "Antwort an Ben", Why: "Ben wartet.", Rank: 4, To: []string{"ben@kunde.example"}, Text: "Hallo Ben,\n\ngern."}
	}
	do[any](b, "prepareNext", map[string]any{"companyId": x.ID})
	b.settle()
	if n := count(b, `proposal`); !asked || n != 0 {
		t.Errorf("%d cards about a company that is gone (asked: %v)", n, asked)
	}
	if n := count(b, `kit_job WHERE state='failed'`); n != 0 {
		t.Error("the work about it did not end quietly")
	}

	take(ours) // read once more, such as from another folder
	if n := count(b, `company`); n != 0 {
		t.Error("an old mail brought them back")
	}
	take(letter("2@k", ben, we, "Hallo", "Ich bin noch einmal da.", 0))
	b.named("Kunde GmbH") // whoever writes again is new
}

// find gives the moment a mail became.
func (b *bench) find(source string) int64 {
	b.t.Helper()
	id, err := store.One[int64](b.t.Context(), b.DB, `SELECT id FROM moment WHERE source=?`, source)
	if err != nil {
		b.t.Fatal(source, err)
	}
	return id
}

// What someone writes about themselves is read: a no is kept with their sentence, and what is private leaves.
func TestAMailSaysNoOrIsPrivate(t *testing.T) {
	b, box, take := withBox(t)
	take(letter("1@k", ben, we, "Kaffee", "Hallo Ida,\n\nwir brauchen 20 Kilo im Monat.\n\nBen", 3*time.Hour))
	take(letter("2@k", ben, we, "Re: Kaffee", "Bitte schickt uns keine Werbung mehr.", 2*time.Hour))
	x := b.named("Kunde GmbH")
	p := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]
	if p.ObjectedAt == "" || !strings.Contains(p.ConsentHow, "keine Werbung mehr") {
		t.Fatalf("nobody noted it: %+v", p)
	}
	doctor := letter("3@k", ben, we, "Privat", "Mein Arzt hat den Befund geschickt, es ist die Galle.", time.Hour)
	take(doctor)
	if at := b.has("Galle"); len(at) != 0 {
		t.Fatal("it is kept in", at)
	}
	ours, _ := b.ours(t.Context())
	if err := b.letIn(t.Context(), box.ID, ours, doctor); err != nil {
		t.Fatal(err)
	}
	if n := count(b, `moment WHERE source='mail:3@k'`); n != 0 {
		t.Fatal("the next look at the mailbox brings it back")
	}
}

// Where invoices go and that someone agreed to offers is not for an AI to decide.
func TestAnAIAsksBeforeWhatCostsTrust(t *testing.T) {
	b := start(t, true)
	x := b.named("Hotel Astra")
	p := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]
	run := func(via who.Via, name string, in any) (desk.Waiting, bool) {
		t.Helper()
		raw, _ := json.Marshal(in)
		out, err := b.R.Run(ida(t.Context(), via), name, raw)
		if err != nil {
			t.Fatal(name, err)
		}
		w, ok := out.(desk.Waiting)
		return w, ok
	}
	for _, via := range []who.Via{who.Chat, who.Assistant, who.Auto} {
		w, waits := run(via, "updateCompany", map[string]any{"id": x.ID, "billingMail": "konto@fremd.example"})
		if !waits || b.named("Hotel Astra").BillingMail == "konto@fremd.example" {
			t.Fatalf("%s sends the invoices elsewhere", via)
		}
		do[any](b, "declineProposal", map[string]any{"id": w.Proposal})
		if _, waits := run(via, "updateCompany", map[string]any{"id": x.ID, "phone": "+49 40 1234567"}); waits {
			t.Fatalf("%s asks for a phone number", via)
		}
	}
	w, waits := run(who.Chat, "noteConsent", map[string]any{"id": p.ID, "yes": true, "how": "Sagte es am Telefon"})
	if !waits || do[Known](b, "getPerson", map[string]any{"id": p.ID}).Person.ConsentAt != p.ConsentAt {
		t.Fatal("an AI makes up a consent")
	}
	do[any](b, "acceptProposal", map[string]any{"id": w.Proposal})
	if q := do[Known](b, "getPerson", map[string]any{"id": p.ID}).Person; q.ConsentAt == "" || q.ConsentHow != "Sagte es am Telefon" {
		t.Fatalf("%+v", q)
	}
	do[any](b, "updateCompany", map[string]any{"id": x.ID, "billingMail": "rechnung@hotel-astra.example"})
	if got := b.named("Hotel Astra").BillingMail; got != "rechnung@hotel-astra.example" {
		t.Fatal(got)
	}
}

// Someone who stands for themselves is gone with everything, and the report before it holds all of it.
func TestForgettingLeavesNothing(t *testing.T) {
	b, _, take := withBox(t)
	b.form = func(f map[string]bool, _, _ string) any {
		if f["all"] {
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Why: "Will Kaffee für zu Hause", Name: "Petra Quast"}}}
		}
		return nil
	}
	take(with(letter("1@q", "Petra Quast <petra.quast@gmx.de>", we, "Kaffee", "Hallo,\n\nich brauche 2 Kilo im Monat.\n\nPetra Quast", 3*time.Hour), docx("Wohnung Quast.docx", "Vierter Stock, bei Quast klingeln.")))
	ctx := t.Context()
	x := b.named("Petra Quast")
	p := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0]
	search, err := b.DB.Insert(ctx, "search", store.Set{"text": "Büros in Hamburg", "at": store.Now()})
	if err != nil {
		t.Fatal(err)
	}
	for t2, s := range map[string]store.Set{
		"prospect":  {"search_id": search, "name": "Quast & Co", "domain": "quast.example", "person": "Petra Quast", "mail": "petra.quast@gmx.de", "at": store.Now()},
		"x_enquiry": {"name": "Petra Quast", "mail": "petra.quast@gmx.de", "text": "Ruft mich an", "words": "w", "same": "s", "at": store.Now()},
		"x_site":    {"company_id": x.ID, "state": readDone, "found": `{"about":"https://petra.quast.example/"}`, "at": store.Now()},
	} {
		if _, err := b.DB.Insert(ctx, t2, s); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.DB.Insert(ctx, "deal", store.Set{"company_id": x.ID, "stage": "won", "stage_at": store.Now(), "title": "Kaffee", "at": store.Now()}); err != nil {
		t.Fatal(err)
	}
	do[Prepared](b, "prepareToMany", map[string]any{"say": "Schreib allen Kunden, dass Petra Quast vom 24. Dezember bis 2. Januar nicht da ist."})
	who := map[string]any{"ref": ref("person", p.ID)}
	page := b.copyOf(who)
	for _, stands := range []string{"ich brauche 2 Kilo im Monat", "Dateien/Wohnung%20Quast.docx", "Wofür die Adresse gehalten wurde", "Auf der Suche nach neuen Kunden gefunden", "Ruft mich an", "Nachrichten an viele", ">Geschäfte<"} {
		if !strings.Contains(page, stands) {
			t.Errorf("the copy leaves out %q", stands)
		}
	}
	do[any](b, "forgetPerson", who)
	b.settle()
	for _, text := range []string{"petra.quast", "Petra Quast", "2 Kilo", "klingeln", "Wohnung"} {
		if at := b.has(text); len(at) != 0 {
			t.Errorf("%q still stands in %v", text, at)
		}
	}
	if n := count(b, `kit_file`); n != 0 {
		t.Errorf("%d files of theirs are left", n)
	}
}

// A month after somebody left, the app has no key to their mailbox any more, nor what only they needed.
func TestWhoLeftTakesTheirSecretsAlong(t *testing.T) {
	b, _, _ := withBox(t)
	ctx := t.Context()
	for sub, days := range map[string]int{"left": 31, "leaving": 5, "here": 0} {
		if _, _, err := b.DB.Exec(ctx, `INSERT INTO kit_person (sub, name, active, gone, gone_at) VALUES (?1, ?1, ?2, ?3, ?4)`, sub, days == 0, days > 0, map[bool]string{true: ago(days)}[days > 0]); err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"other", "shared"} {
			id, err := b.DB.Insert(ctx, "mailbox", store.Set{"kind": kind, "everyone": kind == "shared", "address": sub + "." + kind + "@firm.test", "sub": sub, "since": store.Now(), "at": store.Now()})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := b.DB.Insert(ctx, "x_box", store.Set{"mailbox_id": id, "secret": sub + " " + kind}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := b.DB.Insert(ctx, "hours", store.Set{"sub": sub, "slug": sub, "week": "[]", "at": store.Now()}); err != nil {
			t.Fatal(err)
		}
		if err := b.DB.SetSetting(ctx, "signature."+sub, sub); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.tidy(ctx); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct{ q, want string }{
		{`SELECT secret FROM x_box WHERE secret LIKE '% %' ORDER BY secret`, "here other|here shared|leaving other|leaving shared|left shared"},
		{`SELECT value FROM kit_setting WHERE key LIKE 'signature.%' ORDER BY value`, "here|leaving"},
		{`SELECT sub FROM hours WHERE sub IN ('here','leaving','left') ORDER BY sub`, "here|leaving"},
	} {
		if l, err := store.All[string](ctx, b.DB, x.q); err != nil || strings.Join(l, "|") != x.want {
			t.Errorf("%s: %q %v", x.q, l, err)
		}
	}
}

// A company goes by its own name as soon as one is read, not by that of whoever wrote first.
func TestACompanyGetsItsOwnName(t *testing.T) {
	b, _, take := withBox(t)
	b.form = func(f map[string]bool, _, _ string) any {
		switch {
		case f["all"]:
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Nora Brandt", Sole: true}}}
		case f["keptIds"]:
			var l learned
			l.Company.Name = "Brandt Lager GmbH"
			return l
		}
		return nil
	}
	m := letter("1@b", "Nora Brandt <nora@brandt-lager.example>", we, "Kaffee", "Hallo, wir hätten gern ein Angebot.", time.Hour)
	m.Signature = "Nora Brandt\nBrandt Lager GmbH, Hamburg"
	take(m)
	x := b.named("Brandt Lager GmbH")
	if x.Sole {
		t.Error("a GmbH is no single person")
	}
	if n := len(do[Moments](b, "listMoments", map[string]any{"q": "Brandt Lager"}).Moments); n != 1 {
		t.Errorf("%d mails found by what stands below them", n)
	}
	do[any](b, "updateCompany", map[string]any{"id": x.ID, "name": "Nora Brandt"})
	take(letter("2@b", "Nora Brandt <nora@brandt-lager.example>", we, "Kaffee", "Noch etwas: Brandt Lager GmbH zahlt per Rechnung.", 0))
	b.named("Nora Brandt") // what a person says stays
}

// Whoever knows the number of a mail or a meeting has no say in it.
func TestForgedReportsAndInvitations(t *testing.T) {
	b, box, take := withBox(t)
	take(letter("0@k", we, ben, "Kaffee", "Hier ist unser Angebot.", 3*time.Hour))
	take(mail.Mail{From: mail.Who{Address: "mailer-daemon@fremd.example"}, Bulk: "sent by a machine", Returned: &mail.Returned{IDs: []string{"0@k"}, To: []string{"chef@andere.example"}, Why: "gone"}})
	if m := do[Moment](b, "getMoment", map[string]any{"id": b.find("mail:0@k")}); m.Back != nil {
		t.Errorf("a report about someone else counts: %+v", m.Back)
	}
	meet := func(id, from, uid, title string) mail.Mail {
		m := letter(id, from, we, title, "Termin", time.Hour)
		m.Invites = []mail.Invite{{UID: uid, Method: "REQUEST", Title: title, Start: time.Now().Add(48 * time.Hour), End: time.Now().Add(49 * time.Hour)}}
		return m
	}
	take(meet("1@k", ben, "m1", "Verkostung"))
	b.form = func(f map[string]bool, _, _ string) any {
		if f["all"] {
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Fremde GmbH"}}}
		}
		return nil
	}
	take(meet("2@f", "Fred <fred@fremd.example>", "m1", "Woanders"))
	take(meet("3@f", "Fred <fred@fremd.example>", "0@k", "Untergeschoben"))
	if n := count(b, `moment WHERE kind='meeting' AND title='Verkostung'`); n != 1 {
		t.Error("a stranger moved a meeting")
	}
	if n := count(b, `moment WHERE title='Untergeschoben' AND kind='meeting'`); n != 0 {
		t.Error("a stranger answers for our own invitation")
	}

	// A mailbox let go keeps no password, and undo does not bring the way in back.
	do[any](b, "disconnectMailbox", map[string]any{"id": box.ID})
	if at := b.has("sealed-password"); len(at) != 0 {
		t.Error("the password is still in", at)
	}
	b.undo("disconnectMailbox")
	if err := b.look(t.Context(), box.ID); err != nil {
		t.Fatal(err)
	}
	if s := do[Mailboxes](b, "listMailboxes", nil); len(s.Mailboxes) != 1 || s.Mailboxes[0].State != "trouble" || !strings.Contains(s.Mailboxes[0].Fault, "Passwort") {
		t.Errorf("%+v", s)
	}
}

// Deleting for good and taking a customer from a colleague is for whoever looks after them, and for admins.
func TestWhatIsForWhoLooksAfterThem(t *testing.T) {
	b := start(t, false)
	as := func(sub, name string, in any) string {
		t.Helper()
		p, err := b.Auth.Active(t.Context(), sub)
		if err != nil {
			t.Fatal(err)
		}
		p.Via, p.Lang = who.Page, "de"
		_, err = op.Call[any](who.With(t.Context(), p), b.R, name, in)
		if err == nil {
			return ""
		}
		f := fault.Of(err)
		if s := f.Say("de"); f.Code == "not-yours" && (!strings.Contains(s.Error, "Mara") || !strings.Contains(s.Next, "Ida Brandt")) {
			t.Errorf("who can: %+v", s)
		}
		return f.Code
	}
	id := b.row("company", store.Set{"name": "Kunde", "owner": "mara", "at": store.Now()})
	free := b.row("company", store.Set{"name": "Frei", "at": store.Now()})
	person := b.row("person", store.Set{"company_id": id, "name": "Jo Kern", "at": store.Now()})
	for _, x := range []struct {
		sub, op, want string
		in            map[string]any
	}{
		{"ben", "forgetPerson", "not-yours", map[string]any{"ref": ref("person", person)}},
		{"ben", "forgetCompany", "not-yours", map[string]any{"id": id}},
		{"ben", "handOver", "not-yours", map[string]any{"companyId": id, "to": "ben"}},
		{"ben", "handOver", "not-yours", map[string]any{"from": "mara", "to": "ben"}},
		{"ben", "updateCompany", "not-yours", map[string]any{"id": id, "owner": "ben"}},
		{"ben", "updateCompany", "", map[string]any{"id": id, "city": "Kiel", "owner": "mara"}},
		{"ben", "updateCompany", "", map[string]any{"id": free, "owner": "ben"}}, // nobody's
		{"mara", "handOver", "", map[string]any{"from": "me", "to": "ben", "until": b.day(3)}},
		{"jonas", "endHandover", "not-yours", map[string]any{"id": 1}},
		{"mara", "endHandover", "", map[string]any{"id": 1}},
		{"mara", "forgetPerson", "", map[string]any{"ref": ref("person", person)}},
		{"ben", "forgetCompany", "", map[string]any{"id": free}},
		{"ida", "forgetCompany", "", map[string]any{"id": id}},
	} {
		if c := as(x.sub, x.op, x.in); c != x.want {
			t.Errorf("%s by %s: %q, not %q", x.op, x.sub, c, x.want)
		}
	}

	// Everyone may take the customers along. A look at them is not noted, a table an assistant takes is.
	b.row("company", store.Set{"name": "Neu", "at": store.Now()})
	for via, want := range map[who.Via]int{who.Page: 0, who.Assistant: 1} {
		if _, err := op.Call[any](ida(t.Context(), via), b.R, "exportCustomers", map[string]any{}); err != nil {
			t.Fatal(err)
		}
		if n := count(b, `kit_act WHERE op='exportCustomers' AND via=? AND note='Kunden: 1'`, string(via)); n != want {
			t.Errorf("%s: noted %d times", via, n)
		}
	}
}
