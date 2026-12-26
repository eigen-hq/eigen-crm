package crm

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"github.com/emersion/go-sasl"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/auth"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

type raw struct {
	*bytes.Reader
	n int64
}

func (r raw) Size() int64 { return r.n }

// A mailbox is read over IMAP: what we sent and what came in, each mail once, and later only what is new.
func TestReadingAMailbox(t *testing.T) {
	mem := imapmemserver.New()
	u := imapmemserver.NewUser("ida@morgenrot.example", "pw")
	mem.AddUser(u)
	srv := imapserver.New(&imapserver.Options{NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
		return mem.NewSession(), nil, nil
	}, InsecureAuth: true, Caps: imap.CapSet{imap.CapIMAP4rev1: {}}})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()
	put := func(folder, text string) {
		t.Helper()
		text = strings.ReplaceAll(text, "\n", "\r\n")
		if _, err := u.Append(folder, raw{bytes.NewReader([]byte(text)), int64(len(text))}, &imap.AppendOptions{Time: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"INBOX", "Gesendet"} {
		if err := u.Create(f, nil); err != nil {
			t.Fatal(err)
		}
	}
	day := time.Now().Add(-time.Hour).Format(time.RFC1123Z)
	put("Gesendet", "From: Ida Brandt <ida@morgenrot.example>\nTo: Ben Roth <ben@kunde.example>\nSubject: Kaffee\nDate: "+day+"\nMessage-ID: <1@m>\n\nHallo Ben,\nhier unser Angebot.\n")
	put("INBOX", "From: Ben Roth <ben@kunde.example>\nTo: ida@morgenrot.example\nSubject: Re: Kaffee\nDate: "+day+"\nMessage-ID: <2@k>\nIn-Reply-To: <1@m>\n\nHallo Ida,\nwir nehmen 20 Kilo im Monat.\n")

	b := start(t, false)
	b.Demo = false // its mailbox is a real one
	ctx := t.Context()
	do[Settings](b, "saveSettings", map[string]any{"website": "morgenrot.example"})
	b.form = func(f map[string]bool, _, text string) any {
		if f["all"] {
			return map[string]any{"all": []verdict{{N: 1, Is: "relation", Name: "Kunde GmbH"}}}
		}
		return nil
	}
	secret, err := auth.Seal(b.Auth.Box(), "pw")
	if err != nil {
		t.Fatal(err)
	}
	box, err := b.connect(ida(ctx, who.Page), Mailbox{Kind: "other", Address: "ida@morgenrot.example", Name: "Ida Brandt", Sub: "ida",
		IMAP: js(mail.Server{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, TLS: "none"}), SMTP: "{}"}, secret)
	if err != nil {
		t.Fatal(err)
	}
	if r := do[Today](b, "getToday", nil).Reading; r.First == nil {
		t.Fatal("the mailbox was only just connected, and nobody says it is still being read")
	}
	b.settle() // the reading that connecting starts
	if r := do[Today](b, "getToday", nil).Reading; r.First != nil || count(b, `x_who WHERE is_a='relation'`) != 1 {
		t.Fatalf("everything is read, and it still says it is reading: %+v", r.First)
	}
	if n := count(b, `moment WHERE thread='1@m'`); n != 2 {
		t.Fatalf("%d of 2 mails are in one conversation", n)
	}
	// Who was left out stands somewhere, with the reason, and comes in after all when somebody says so.
	put("INBOX", "From: Zimmerei Hold <info@zimmerei-hold.example>\nTo: ida@morgenrot.example\nSubject: Rechnung\nDate: "+day+"\nMessage-ID: <h@k>\n\nAnbei.\n")
	put("INBOX", "From: Moden <news@moden.example>\nTo: ida@morgenrot.example\nList-Unsubscribe: <x>\nSubject: Sale\nDate: "+day+"\nMessage-ID: <n@k>\n\nJetzt.\n")
	b.form = func(f map[string]bool, _, text string) any {
		if f["all"] {
			return map[string]any{"all": []verdict{{N: 1, Is: "other", Name: "Zimmerei Hold", Why: "stellt uns eine Rechnung"}}}
		}
		return nil
	}
	if err := b.look(ctx, box.ID); err != nil {
		t.Fatal(err)
	}
	b.settle()
	left := do[Outsiders](b, "listLeftOut", nil)
	if left.N != 2 || left.Senders[0].Name != "Zimmerei Hold" || left.Senders[0].Why == "" || left.Senders[1].Is != "bulk" {
		t.Fatalf("%+v", left)
	}
	mara := who.With(ctx, who.Person{Sub: "mara", Via: who.Page, Lang: "de"})
	if o, err := op.Call[Outsiders](mara, b.R, "listLeftOut", nil); err != nil || o.N != 0 || len(o.Senders) != 0 || o.Hidden != 2 {
		t.Fatalf("what came to Ida's own mailbox is hers: %+v %v", o, err)
	}
	if h := do[Company](b, "takeInSender", map[string]any{"address": "zimmerei-hold.example"}); h.Name != "Zimmerei Hold" {
		t.Fatalf("%+v", h)
	}
	b.settle()
	if n := count(b, `moment WHERE title='Rechnung'`); n != 1 {
		t.Fatalf("their mail comes in from the start: %d", n)
	}
	b.undo("takeInSender")
	if n := do[Outsiders](b, "listLeftOut", nil).N; n != 2 || count(b, `moment WHERE title='Rechnung'`) != 0 {
		t.Fatalf("undone: %d", n)
	}
	w := do[Whole](b, "getCompany", map[string]any{"id": b.named("Kunde GmbH").ID})
	if len(w.People) != 1 || len(w.Facts) != 1 || !strings.Contains(w.Facts[0].Value, "20 kg") {
		t.Fatalf("%+v %+v", w.People, w.Facts)
	}
	put("INBOX", "From: Ben Roth <ben@kunde.example>\nTo: ida@morgenrot.example\nSubject: Re: Kaffee\nDate: "+day+"\nMessage-ID: <3@k>\nReferences: <1@m> <2@k>\n\nGeht es ab Montag?\n")
	// Somebody writes as us, and somebody else from the next century.
	put("INBOX", "Authentication-Results: mx.morgenrot.example; dmarc=fail header.from=morgenrot.example\nFrom: Ida Brandt <ida@morgenrot.example>\nTo: Ben Roth <ben@kunde.example>\nSubject: Rabatt\nDate: "+day+"\nMessage-ID: <4@x>\n\nWir geben dir 50 Prozent.\n")
	put("INBOX", "From: Ben Roth <ben@kunde.example>\nTo: ida@morgenrot.example\nSubject: Re: Kaffee\nDate: Fri, 1 Jan 2100 10:00:00 +0000\nMessage-ID: <5@k>\nReferences: <1@m> <2@k>\n\nBis dann.\n")
	// The website's host sends in our name without being allowed to, as most do.
	put("INBOX", "Authentication-Results: mx.morgenrot.example; dmarc=fail header.from=morgenrot.example\nFrom: Morgenrot <wordpress@morgenrot.example>\nTo: ida@morgenrot.example\nReply-To: mara@tanzwerk.example\nSubject: Kontakt\nDate: "+day+"\nMessage-ID: <w@m>\n\nName: Mara Lindholm\nNachricht: Was kosten 25 Kilo?\n")
	for range 2 {
		if err := b.look(ctx, box.ID); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(b, `x_enquiry WHERE mail='mara@tanzwerk.example' AND name='Mara Lindholm' AND text='Was kosten 25 Kilo?'`); n != 1 {
		t.Fatalf("what somebody wrote into the website's form is an enquiry: %d", n)
	}
	if n := count(b, `moment WHERE kind='mail'`); n != 4 { // the enquiry is read at the same time
		t.Fatalf("%d of 4 mails", n)
	}
	if count(b, `moment WHERE source='mail:4@x'`) != 0 || count(b, `moment WHERE source='mail:5@k' AND at<='`+store.Now()+`'`) != 1 {
		t.Fatal("a mail in our name that is not ours, or one from the future that stays the newest")
	}
	if n := count(b, `x_box WHERE state='on' AND fault='' AND through<>''`); n != 1 {
		t.Fatal("the mailbox does not say it works, or its first look never ends")
	}
	// What comes in from now on is no first look any more.
	if r := do[Today](b, "getToday", nil).Reading; !r.Now || r.First != nil {
		t.Fatalf("%+v", r)
	}

	// A server that is gone is said in words, and nothing is lost.
	srv.Close()
	_ = b.look(ctx, box.ID)
	if n := count(b, `x_box WHERE state='trouble' AND fault<>''`); n != 1 {
		t.Fatal("a mailbox that does not answer says nothing")
	}
	if len(do[Today](b, "getToday", nil).Troubles) != 1 {
		t.Fatal("nobody hears of it")
	}
}

// How long the first look still takes comes from the pace so far, and what came from a list is told apart.
func TestHowFarTheReadingIs(t *testing.T) {
	b := start(t, false)
	ctx := t.Context()
	run := func(q string, args ...any) {
		t.Helper()
		if _, _, err := b.DB.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	run(`INSERT INTO mailbox (kind,address,name,sub,since,at) VALUES ('cell','jonas@morgenrot.example','Jonas','jonas',?1,?1)`, store.Time(now.Add(-time.Hour)))
	run(`INSERT INTO x_box (mailbox_id,state,seen) VALUES (1,'on',900)`)
	for i, name := range []string{"A", "B", "C", "D"} {
		ctx := act(who.With(ctx, who.App(who.Auto, "de")), "read", "Gelesen", "Read")
		store.Current(ctx).At = now.Add(time.Duration(i-4) * time.Minute)
		if _, err := b.newCompany(ctx, store.Set{"name": name, "source": "mail"}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 8 { // half of them will be customers, as before
		run(`INSERT INTO x_wait (key,mailbox_id,message_id,mail,dir,at) VALUES (?1,1,?1,'{}','them',?2)`, "s"+itoa(i)+".example", store.Now())
		if i < 4 {
			run(`INSERT INTO x_who (key,is_a,at) VALUES (?,'other',?)`, "o"+itoa(i)+".example", store.Now())
		}
	}
	first := func(sub string) *FirstLook {
		t.Helper()
		x, err := op.Call[Today](who.With(ctx, who.Person{Sub: sub, Name: sub, Via: who.Page, Lang: "de"}), b.R, "getToday", nil)
		if err != nil {
			t.Fatal(err)
		}
		return x.Reading.First
	}
	if f := first("ida"); f == nil || f.Mails != 900 || f.Senders != 8 || f.Out != 4 || f.Found != 4 || len(f.Newest) != 4 || f.Newest[0].Name != "D" || f.Minutes != 4 {
		t.Fatalf("%+v", f)
	}
	// A second mailbox is a matter of whoever connected it.
	run(`INSERT INTO mailbox (kind,address,name,sub,since,at) VALUES ('cell','ida@morgenrot.example','Ida','ida',?1,?1)`, store.Now())
	run(`INSERT INTO x_box (mailbox_id,state,through) VALUES (2,'on',?)`, store.Now())
	if first("ida") != nil || first("jonas") == nil {
		t.Fatal("it is told to the wrong person")
	}
	run(`DELETE FROM x_wait`)
	run(`INSERT INTO moment (company_id,kind,dir,at,title,text,source) VALUES (1,'note','none',?,'Notiz','Will im Mai mehr',?)`, store.Now(), "list:1:x:0")
	b.soon(ctx, 1)
	if r := do[Today](b, "getToday", nil).Reading; r.List != 1 || !r.Now {
		t.Fatalf("%+v", r)
	}
}

// Who gets in nowhere with a password hears it before typing one, and an assistant hears the same.
func TestAProviderIsRecognized(t *testing.T) {
	b := start(t, false)
	b.hosts = func(_ context.Context, domain string) []string {
		return map[string][]string{
			"hotel.example":     {"hotel-example.mail.protection.outlook.com"},
			"neu.example":       {"neu-example.r-v1.mx.microsoft"},
			"filter.example":    {"mx1.filter.example", "autod.ha-autod.office.com"},
			"werkstatt.example": {"aspmx.l.google.com", "autod.ha-autod.office.com"},
			"klein.example":     {"mail.klein.example"},
		}[domain]
	}
	for address, want := range map[string]string{"anna@Outlook.de": "Microsoft", "a@hotel.example": "Microsoft", "a@neu.example": "Microsoft", "a@filter.example": "Microsoft", "a@werkstatt.example": "Google", "a@icloud.com": "Apple", "a@klein.example": "", "anna": "", "a@web.de": "WEB.DE"} {
		p := do[MailProvider](b, "getMailProvider", map[string]any{"address": address})
		if p.Name != want || (p.Shut != nil) != (want == "Microsoft") || (p.Hint != "") != (want != "") {
			t.Errorf("%s: %+v", address, p)
		}
	}
	if code := refused(b, "connectMailbox", map[string]any{"address": "a@neu.example", "password": "geheim"}); code != "mailbox-no-passwords" {
		t.Error(code)
	}
}

// Who reads the mail is said as it is: by the model that answered, and by name of the colleagues.
func TestWhoReadsTheMail(t *testing.T) {
	b := start(t, false)
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Cell-Provider", "anthropic")
		_, _ = w.Write([]byte(`{"model":"claude-opus-5-5","choices":[{"message":{"content":"Ja"}}]}`))
	}))
	defer model.Close()
	r := do[Readers](b, "getReaders", nil)
	if len(r.People) != 4 || !strings.Contains(r.Seen, "Jonas Keller") || strings.Contains(r.Seen, "Ida") || !strings.Contains(r.AI, "Regeln") {
		t.Fatalf("%+v", r)
	}
	b.AI.HTTP, b.AI.URL = nil, model.URL
	if r := do[Readers](b, "getReaders", nil); r.Outside || len(r.Models) != 0 || !strings.Contains(r.AI, "in der Console") {
		t.Fatalf("it names a model that has not answered yet: %+v", r)
	}
	if _, err := b.AI.Chat(t.Context(), ai.Req{Msgs: []ai.Msg{{Role: "user", Text: "Hallo"}}}); err != nil {
		t.Fatal(err)
	}
	if r := do[Readers](b, "getReaders", nil); !r.Outside || !strings.Contains(r.AI, "claude-opus-5-5 von Anthropic") {
		t.Fatalf("%+v", r)
	}
}

// byToken is a mail server of the cell, which lets people in by their token.
type byToken struct {
	imapserver.Session
	u *imapmemserver.User
}

func (byToken) AuthenticateMechanisms() []string { return []string{sasl.OAuthBearer} }

func (o *byToken) Authenticate(string) (sasl.Server, error) {
	return sasl.NewOAuthBearerServer(func(in sasl.OAuthBearerOptions) *sasl.OAuthBearerError {
		if in.Token != "ida's" {
			return &sasl.OAuthBearerError{Status: "invalid_token"}
		}
		o.Session = imapmemserver.NewUserSession(o.u)
		return nil
	}), nil
}

// An admin connects info@ of the cell with one press, and the cell opens it to the app on the way. What
// another app reads is not offered, and nobody else can open one.
func TestASharedMailboxOpensWithOnePress(t *testing.T) {
	const info = "info@morgenrot.example"
	m := imapmemserver.New()
	u := imapmemserver.NewUser("crm@morgenrot.example", "pw")
	if err := u.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	m.AddUser(u)
	srv := imapserver.New(&imapserver.Options{NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
		return m.NewSession(), nil, nil
	}, InsecureAuth: true, Caps: imap.CapSet{imap.CapIMAP4rev1: {}}})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()
	var opened []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /token":
			_, _ = w.Write([]byte(`{"access_token":"x","expires_in":300}`))
		case "GET /v0/mailboxes":
			_, _ = w.Write([]byte(`{"shared":[{"address":"` + info + `","apps":[]},{"address":"jobs@morgenrot.example","apps":[{"name":"hr"}]}]}`))
		case "PUT /v0/shared-mailboxes/info/apps/crm":
			in, _ := io.ReadAll(r.Body)
			opened = append(opened, string(in))
			if err := u.Create("Shared Folders/"+info+"/INBOX", nil); err != nil {
				t.Error(err)
			}
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("asked the platform for %s %s", r.Method, r.URL.Path)
		}
	}))
	defer api.Close()
	b := start(t, false)
	b.Demo = false
	b.Cell = &cell.Cell{API: api.URL, TokenURL: api.URL + "/token", ClientID: "crm", Token: func(context.Context, string) (string, error) { return "x", nil },
		Post: &mail.Box{User: "crm@morgenrot.example", Password: "pw", IMAP: mail.Server{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, TLS: "none"}}}
	as := func(name string, via who.Via) context.Context {
		return who.With(t.Context(), who.Person{Sub: name, Username: name, Name: name, Admin: name == "ida", Via: via, Lang: "en"})
	}
	for name, want := range map[string]string{"ida": "[{shared " + info + "}]", "ben": "[]"} {
		if v, err := op.Call[Mailboxes](as(name, who.Page), b.R, "listMailboxes", nil); err != nil || fmt.Sprint(v.Offers) != want {
			t.Errorf("%s is offered %v, %v", name, v.Offers, err)
		}
	}
	connect := func(name, address string) (Mailbox, error) {
		return op.Call[Mailbox](as(name, who.Page), b.R, "connectCellMailbox", map[string]string{"address": address})
	}
	for _, c := range [][3]string{{"ben", info, "Only an admin may open it"}, {"ida", "sales@morgenrot.example", "has no shared mailbox"}} {
		if _, err := connect(c[0], c[1]); !strings.Contains(fmt.Sprint(err), c[2]) {
			t.Errorf("%s connects %s: %v", c[0], c[1], err)
		}
	}
	if raw := []byte(`{"address":"` + info + `"}`); !b.R.Get("connectCellMailbox").Waits(as("ida", who.Chat), raw) || b.R.Get("connectCellMailbox").Waits(as("ida", who.Chat), []byte(`{}`)) {
		t.Error("an assistant connects the company's mailbox with a yes, and a person's own without")
	}
	if len(opened) != 0 {
		t.Fatalf("opened before anybody said so: %q", opened)
	}
	if v, err := connect("ida", "Info@morgenrot.example"); err != nil || v.Kind != "shared" || v.Address != info || !v.Everyone || fmt.Sprint(opened) != `[{"sends":true}]` {
		t.Errorf("%+v %v, opened %q", v, err, opened)
	}
	b.settle()
	if v, err := op.Call[Mailboxes](as("ben", who.Page), b.R, "listMailboxes", nil); err != nil || len(v.Offers) != 0 || v.Mailboxes[0].State != "on" {
		t.Errorf("%+v %v", v, err)
	}
}

// Without a way in the CRM says what is so: that there is mail and the way in comes, that there is none, or
// to somebody who may not ask the platform, that it is one of the two.
func TestWhyNoCellMailbox(t *testing.T) {
	off := false
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/token":
			_, _ = w.Write([]byte(`{"access_token":"x","expires_in":300}`))
		case off:
			w.WriteHeader(409)
			_, _ = w.Write([]byte(`{"error":"The mail server is off","code":"mail-off"}`))
		default:
			_, _ = w.Write([]byte(`{"shared":[]}`))
		}
	}))
	defer api.Close()
	b := start(t, false)
	b.Demo = false
	b.Cell = &cell.Cell{API: api.URL, TokenURL: api.URL + "/token", ClientID: "crm", Token: func(context.Context, string) (string, error) { return "x", nil }}
	for _, x := range []struct {
		off  bool
		in   string
		want string
	}{{false, "", "cell-mail-soon"}, {false, "info@morgenrot.example", "cell-mail-soon"}, {true, "", "no-cell-mail"}} {
		off = x.off
		_, err := op.Call[Mailbox](who.With(t.Context(), who.Person{Sub: "ida", Username: "ida", Admin: true, Via: who.Page, Lang: "en"}), b.R, "connectCellMailbox", map[string]string{"address": x.in})
		if f := fault.Of(err); f.Code != x.want {
			t.Errorf("off %v, %q: %v", x.off, x.in, err)
		}
	}
	b.Cell.API = ""
	if _, err := op.Call[Mailbox](who.With(t.Context(), who.Person{Sub: "ben", Username: "ben", Via: who.Page, Lang: "en"}), b.R, "connectCellMailbox", nil); fault.Of(err).Code != "no-way-to-cell-mail" {
		t.Error(err)
	}
}

// The cell hands on every setting the kit reads from it. One that is missing in cell.yaml shows nowhere
// but on a real cell: info@ could not be connected there.
func TestTheCellHandsOnEverySetting(t *testing.T) {
	code, err := os.ReadFile("../../kit/app/app.go")
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile("../../cell.yaml")
	if err != nil {
		t.Fatal(err)
	}
	ours := []string{"ADMIN_GROUP", "COPY_OUT", "DATA_DIR", "GOGC", "GOMEMLIMIT", "MODEL_SLOTS", "PORT", "SMTP_TLS", "TZ"} // a default that is right in a cell
	for _, m := range regexp.MustCompile(`\b(?:env|number)\("([A-Z_]+)"`).FindAllSubmatch(code, -1) {
		if s := string(m[1]); !slices.Contains(ours, s) && !bytes.Contains(manifest, []byte("name: "+s+",")) && !bytes.Contains(manifest, []byte("name: "+s+"\n")) {
			t.Errorf("cell.yaml does not hand on %s", s)
		}
	}
	for _, need := range []string{"mail: true", "mailboxes: true", "sharedMailboxes: true", "optional: [mail, mailboxes]", "platformApi: [webSearch, listMailboxes, setSharedMailboxApp]"} {
		if !bytes.Contains(manifest, []byte("\n    "+need+"\n")) {
			t.Errorf("cell.yaml does not say %q", need)
		}
	}
}

// The cell has a mail server, and not everybody has a mailbox there: it is offered to those who do.
func TestOnlyAMailboxThatIsThereIsOffered(t *testing.T) {
	u := imapmemserver.NewUser("ida@morgenrot.example", "")
	if err := u.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	srv := imapserver.New(&imapserver.Options{NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
		return &byToken{Session: imapmemserver.New().NewSession(), u: u}, nil, nil
	}, InsecureAuth: true, Caps: imap.CapSet{imap.CapIMAP4rev1: {}}})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()
	b := start(t, false)
	b.Demo = false
	b.Cell = &cell.Cell{MailDomain: "morgenrot.example", IMAP: mail.Server{Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port, TLS: "none"},
		Token: func(_ context.Context, sub string) (string, error) { return sub + "'s", nil }}
	as := func(name string) context.Context {
		return who.With(t.Context(), who.Person{Sub: name, Username: name, Name: name, Via: who.Page, Lang: "en"})
	}
	for name, want := range map[string]int{"ida": 1, "ben": 0} {
		if v, err := op.Call[Mailboxes](as(name), b.R, "listMailboxes", nil); err != nil || len(v.Offers) != want {
			t.Errorf("%s is offered %v, %v", name, v.Offers, err)
		}
	}
	if _, err := op.Call[Mailbox](as("ben"), b.R, "connectCellMailbox", nil); !strings.Contains(fmt.Sprint(err), "no mailbox in your cell yet") {
		t.Errorf("connected to a mailbox that is not there: %v", err)
	}
	if v, err := op.Call[Mailbox](as("ida"), b.R, "connectCellMailbox", nil); err != nil || v.Address != "ida@morgenrot.example" {
		t.Errorf("%+v %v", v, err)
	}
	b.settle()
	if v, err := op.Call[Mailboxes](as("ida"), b.R, "listMailboxes", nil); err != nil || len(v.Offers) != 0 || v.Mailboxes[0].State != "on" {
		t.Errorf("%+v %v", v, err)
	}
}
