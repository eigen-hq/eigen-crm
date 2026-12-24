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
