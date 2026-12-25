package crm

import (
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/who"
)

func parsed(t *testing.T, raw string) mail.Mail {
	t.Helper()
	m, err := mail.Parse([]byte(strings.ReplaceAll(strings.TrimSpace(raw), "\n", "\r\n")))
	if err != nil {
		t.Fatal(err)
	}
	m.At = time.Now().Add(-time.Hour)
	return m
}

// Mails as the usual forms write them, made up for this test.
var formMails = map[string]string{
	"with Contact Form 7": `
From: Morgenrot <wordpress@morgenrot.example>
To: hallo@morgenrot.example
Reply-To: mara@tanzwerk-altona.example
Subject: Morgenrot "Kaffee für unsere Bar"
Message-ID: <f1@morgenrot.example>
Content-Type: text/plain; charset=utf-8

Von: Mara Lindholm mara@tanzwerk-altona.example
Betreff: Kaffee für unsere Bar

Nachrichtentext:
Guten Tag,

wir brauchen ab März 25 Kilo Kaffee im Monat für unsere Bar.
Eins noch: bitte ohne Zucker. Was kostet das?

-- 
Diese E-Mail wurde von einem Kontaktformular von Morgenrot (https://morgenrot.example) gesendet`,
	"without an address to answer": `
From: "Website" <web@morgenrot.example>
To: hallo@morgenrot.example
Subject: Neue Nachricht
Message-ID: <f2@morgenrot.example>
Content-Type: text/html; charset=utf-8

<table><tr><td>Vorname</td><td>Mara</td></tr><tr><td>Nachname</td><td>Lindholm</td></tr><tr><td>E-Mail</td><td><a href="mailto:mara@tanzwerk-altona.example">mara@tanzwerk-altona.example</a></td></tr><tr><td>Nachricht</td><td>wir brauchen ab März 25 Kilo Kaffee im Monat für unsere Bar. Eins noch: bitte ohne Zucker. Was kostet das?</td></tr></table>`,
	"by a service": `
From: Forms <no-reply@forms.example>
To: ida@morgenrot.example
Reply-To: Mara Lindholm <mara@tanzwerk-altona.example>
Subject: Kontaktanfrage über Ihre Website
Message-ID: <f3@forms.example>
Auto-Submitted: auto-generated
Content-Type: text/plain; charset=utf-8

*Name:* Mara Lindholm
*E-Mail:* mara@tanzwerk-altona.example
*Nachricht:* wir brauchen ab März 25 Kilo Kaffee im Monat für unsere Bar. Eins noch: bitte ohne Zucker. Was kostet das?
IP-Adresse: 203.0.113.9`,
}

func TestAFormThatComesAsAMail(t *testing.T) {
	for name, raw := range formMails {
		t.Run(name, func(t *testing.T) {
			b := start(t, true)
			box, err := b.connect(ida(t.Context(), who.Page), Mailbox{Kind: "other", Address: "hallo@morgenrot.example", Name: "Morgenrot", Sub: "ida"}, "")
			if err != nil {
				t.Fatal(err)
			}
			ours, _ := b.ours(t.Context())
			m := parsed(t, raw)
			for range 2 { // two of us have it in their mailbox
				if err := b.take(t.Context(), box.ID, ours, m); err != nil {
					t.Fatal(err)
				}
			}
			b.arrive()
			x := b.named("Tanzwerk Altona")
			w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
			if len(w.People) != 1 || w.People[0].Name != "Mara Lindholm" {
				t.Errorf("people: %+v", w.People)
			}
			if n := count(b, `moment WHERE company_id=? AND kind='enquiry' AND dir='them' AND text LIKE '%25 Kilo%' AND text LIKE '%Eins noch: bitte ohne Zucker. Was kostet das?%' AND text NOT LIKE '%Kontaktformular%' AND text NOT LIKE '%203.0%' AND text NOT LIKE '%Lindholm%'`, x.ID); n != 1 {
				t.Errorf("kept %d times: %+v", n, w.Moments)
			}
			cs := b.cards(x.ID)
			if len(cs) != 1 || cs[0].Op != "sendMail" || !strings.Contains(string(cs[0].Input), "mara@tanzwerk-altona.example") || strings.Contains(string(cs[0].Input), "wordpress@") {
				t.Errorf("the answer goes to who asked: %+v", cs)
			}
		})
	}
}

func TestWhatIsNoForm(t *testing.T) {
	b := start(t, true)
	box, err := b.connect(ida(t.Context(), who.Page), Mailbox{Kind: "other", Address: "hallo@morgenrot.example", Name: "Morgenrot", Sub: "ida"}, "")
	if err != nil {
		t.Fatal(err)
	}
	ours, _ := b.ours(t.Context())
	head := func(from, to, reply, subject, more string) string {
		return "From: " + from + "\nTo: " + to + "\nReply-To: " + reply + "\nSubject: " + subject + "\nMessage-ID: <n" + subject + "@x.example>\n" + more + "Content-Type: text/plain; charset=utf-8\n\n"
	}
	old := parsed(t, formMails["with Contact Form 7"])
	old.At = time.Now().AddDate(0, 0, -30)
	were := count(b, `x_enquiry`)
	for name, m := range map[string]mail.Mail{
		"a colleague":    parsed(t, head("Ida Brandt <ida@morgenrot.example>", "hallo@morgenrot.example", "ida.privat@gmx.example", "Urlaub", "")+"Hallo zusammen,\n\nich bin ab Montag weg."),
		"a newsletter":   parsed(t, head("no-reply@shop.example", "ida@morgenrot.example", "service@shop.example", "Nachricht von uns", "List-Unsubscribe: <mailto:x@shop.example>\n")+"Name: Sommerangebot\nNachricht: Alles muss raus"),
		"a receipt":      parsed(t, head("no-reply@shop.example", "ida@morgenrot.example", "service@shop.example", "Ihre Rechnung 1201", "Auto-Submitted: auto-generated\n")+"Name: Ida Brandt\nBetrag: 12 Euro"),
		"to others also": parsed(t, head("web@morgenrot.example", "hallo@morgenrot.example, x@fremd.example", "mara@tanzwerk-altona.example", "Kontakt", "")+"Name: Mara\nNachricht: Hallo"),
		"of last month":  old,
	} {
		if err := b.take(t.Context(), box.ID, ours, m); err != nil {
			t.Fatal(name, err)
		}
		if n := count(b, `x_enquiry`); n != were {
			t.Errorf("%s is taken for an enquiry", name)
			were = n
		}
	}
}
