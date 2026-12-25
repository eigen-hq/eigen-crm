package crm

import (
	"bytes"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"github.com/eigen-hq/eigen-kit/auth"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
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
	b.settle() // the reading that connecting starts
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
	for range 2 {
		if err := b.look(ctx, box.ID); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(b, `moment`); n != 3 {
		t.Fatalf("%d of 3 mails", n)
	}
	if n := count(b, `x_box WHERE state='on' AND fault=''`); n != 1 {
		t.Fatal("the mailbox does not say it works")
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
