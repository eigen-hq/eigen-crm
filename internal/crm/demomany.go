package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// One message to many in the example: what plays the model for it, and one that went out two weeks ago.

var (
	tellAll   = regexp.MustCompile(`(?i)\b(schreib|sag|teil|informier|mail|write|tell)\w*\b.*\b(all(en?)?|unseren|meinen|our|my)\b.*\b(kunde|customer)|\brundmail\b`)
	shut      = regexp.MustCompile(`(?i)vom (\d+\.(?: ?\p{Lu}\p{L}+)?) bis (?:zum )?(\d+\. ?(?:\p{Lu}\p{L}+)?)`)
	orderBy   = regexp.MustCompile(`(?i)bestell[^.]*?bis (?:zum |spätestens )?(\d+\. ?(?:\p{Lu}\p{L}+)?)`)
	thatWe    = regexp.MustCompile(`(?is)\b(?:dass|dazu|that)\b,? *(?:dass )?(.+)$`)
	eachOwn   = regexp.MustCompile(`(?i)(jedem|jeweils|bei jedem|to each)[^.]*?(bestell|bedarf|menge|order)[^.]*`)
	monthName = regexp.MustCompile(`\p{Lu}\p{L}+$`)
	toSie     = []*regexp.Regexp{regexp.MustCompile(`\b(euch|dir|dich)\b`), regexp.MustCompile(`\b(ihr|du)\b`), regexp.MustCompile(`\b(eure|deine)(\p{L}*)\b`)}
)

func demoToMany(ask string, result func(string) (string, bool)) (ai.Msg, bool) {
	r, ok := result("prepareToMany")
	if !ok {
		if tellAll.MatchString(ask) {
			return call("prepareToMany", map[string]any{"say": ask}), true
		}
		return ai.Msg{}, false
	}
	var p Prepared
	_ = json.Unmarshal([]byte(r), &p)
	text := "Liegt bereit: „" + p.Texts[wayDu].Subject + "“ an " + itoa(p.To) + " Kunden. Jeder bekommt eine eigene Mail, so wie du ihm sonst auch schreibst."
	for i, n := range p.Not {
		if i == 0 {
			text += "\n\nNicht dabei:"
		}
		text += "\n- " + strings.Join(n.Names, ", ") + ": " + n.Why
	}
	return say(text + "\n\nHinaus geht erst etwas, wenn du Ja sagst."), true
}

// demoWording writes the few messages the example knows, and hands on everything else as it was said.
func demoWording(text string) any {
	ask := section(text, "What they said:")
	d := drafted{Title: "Kurze Nachricht", About: "news", Reason: "Es betrifft, was sie schon bei euch beziehen."}
	if typed := after(text, "They typed this version themselves: "); typed != "" {
		stands := map[string]Letters{}
		for _, w := range []string{wayDu, waySie, wayEn} {
			s := section(text, "--- "+w)
			subject, body, _ := strings.Cut(s, "\n")
			stands[w] = Letters{strings.TrimPrefix(subject, "Subject: "), body}
		}
		mine := stands[typed]
		d.Title, d.Du, d.Sie, d.En = cut(mine.Subject, 40), mine, mine, stands[wayEn]
		if typed == wayDu {
			d.Sie.Text = toSie[2].ReplaceAllString(toSie[1].ReplaceAllString(toSie[0].ReplaceAllString(mine.Text, "Ihnen"), "Sie"), "Ihre$2")
		}
		return d
	}
	if m := shut.FindStringSubmatch(ask); m != nil {
		from, to := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
		days := from + " bis " + to
		d.Title = "Betriebsferien ab " + withMonth(from, to)
		d.Du = Letters{"Wir haben vom " + days + " zu", "vom " + days + " haben wir zu."}
		d.Sie, d.En = d.Du, Letters{"We are closed from " + inEnglish(withMonth(from, to)) + " to " + inEnglish(to), "we are closed from " + inEnglish(withMonth(from, to)) + " to " + inEnglish(to) + "."}
		if o := orderBy.FindStringSubmatch(ask); o != nil {
			by := withMonth(strings.TrimSpace(o[1]), to)
			d.Du.Text += "\n\nWas ihr vorher noch braucht, bestellt bitte bis zum " + by + "."
			d.Sie.Text += "\n\nWas Sie vorher noch brauchen, bestellen Sie bitte bis zum " + by + "."
			d.En.Text += "\n\nPlease order whatever you need before that by " + inEnglish(by) + "."
		}
	} else if m := thatWe.FindStringSubmatch(ask); m != nil {
		what := strings.TrimRight(strings.TrimSpace(strings.Split(m[1], "\n")[0]), ".")
		d.Title = cut(what, 40)
		d.Du = Letters{"Kurze Nachricht von Morgenrot", "wir möchten euch Bescheid geben, dass " + what + "."}
		d.Sie = Letters{"Kurze Nachricht von Morgenrot", "wir möchten Ihnen Bescheid geben, dass " + what + "."}
		d.En = Letters{"A short note from Morgenrot", "we would like to let you know: " + what + "."}
	} else {
		d.Du = Letters{"Kurze Nachricht von Morgenrot", ask}
		d.Sie, d.En = d.Du, d.Du
	}
	if m := eachOwn.FindString(ask); m != "" {
		d.Varies = "was sie sonst bestellen"
	}
	if change := section(text, "What should be different, in their words:"); change != "" {
		more := change
		if m := thatWe.FindStringSubmatch(change); m != nil {
			more = "außerdem, dass " + m[1]
		}
		more = strings.TrimRight(strings.TrimSpace(more), ".")
		d.Du.Text += "\n\nWichtig ist noch " + more + "."
		d.Sie.Text += "\n\nWichtig ist noch " + more + "."
		d.En.Text += "\n\nOne more thing: " + more + "."
	}
	if s := sells(d.Du.Text); s != "" {
		d.About, d.Sells, d.Reason = "offer", s, "Ein Rabatt soll verkaufen."
	}
	return d
}

// section is what stands below a heading of the prompt, up to the next empty line and heading.
func section(text, head string) string {
	_, rest, ok := strings.Cut(text, head+"\n")
	if !ok {
		return ""
	}
	for _, end := range []string{"\n--- ", "\nThe mail as it stands:", "\nWhat should be different", "\nThey typed this"} {
		rest, _, _ = strings.Cut(rest, end)
	}
	return strings.TrimSpace(rest)
}

// withMonth is a day in the month of another, where none was said.
func withMonth(day, other string) string {
	if monthName.MatchString(day) {
		return day
	}
	return strings.TrimSpace(day + " " + monthName.FindString(other))
}

var monthsAbroad = strings.NewReplacer("Januar", "January", "Februar", "February", "März", "March", "Mai", "May", "Juni", "June", "Juli", "July", "Oktober", "October", "Dezember", "December", ".", "")

func inEnglish(day string) string { return monthsAbroad.Replace(day) }

// demoOnly says what somebody usually orders, where they said so themselves.
func demoOnly(text string) any {
	_, know, _ := strings.Cut(text, "\nWhat the CRM knows about ")
	k := kilos.FindStringSubmatch(know)
	if k == nil {
		return only1{}
	}
	s := map[string]string{wayDu: "Eure " + k[1] + " kg planen wir dabei wie immer ein.", waySie: "Ihre " + k[1] + " kg planen wir dabei wie immer ein.", wayEn: "We plan your " + k[1] + " kg as always."}[after(text, "The way of speaking: ")]
	return only1{Sentence: s, Quote: strings.TrimSpace(k[0])}
}

// demoMany is a message that went out two weeks ago, with what came back.
func (c *CRM) demoMany(ctx context.Context, at func(int, string) time.Time) error {
	from := time.Date(at(0, "12:00").Year(), at(0, "12:00").Month()+1, 1, 0, 0, 0, 0, c.Config.Zone)
	day := "1. " + strings.Split("Januar Februar März April Mai Juni Juli August September Oktober November Dezember", " ")[int(from.Month())-1]
	m := Many{Title: "Neue Preise ab " + day, Whom: "Alle Kunden", About: TopicNews, Why: "Es geht um den Preis für das, was sie schon bei euch kaufen.", By: "ida", State: "done",
		Said: "Schreib allen Kunden, dass das Kilo ab " + day + " 90 Cent mehr kostet, weil Rohkaffee so teuer geworden ist. An Lieferung und Rechnung ändert sich nichts.",
		Texts: map[string]Letters{
			wayDu:  {"Neue Preise ab " + day, "ab dem " + day + " kostet unser Kaffee 90 Cent mehr je Kilo. Rohkaffee ist im letzten Jahr viel teurer geworden, und das können wir nicht länger auffangen.\n\nAn Lieferung und Rechnung ändert sich für euch nichts."},
			waySie: {"Neue Preise ab " + day, "ab dem " + day + " kostet unser Kaffee 90 Cent mehr je Kilo. Rohkaffee ist im letzten Jahr viel teurer geworden, und das können wir nicht länger auffangen.\n\nAn Lieferung und Rechnung ändert sich für Sie nichts."},
			wayEn:  {"New prices from " + inEnglish(day), "from " + inEnglish(day) + " our coffee costs 90 cents more per kilo. Green coffee has become much more expensive over the last year, and we can no longer absorb that.\n\nNothing changes about delivery and invoices."},
		}}
	// Somebody who has left since: her address leads nowhere, and her company is written to through a colleague.
	x, err := store.One[Company](ctx, c.DB, companyCols+`WHERE c.name='Planwerk Nordheide'`)
	if err != nil {
		return err
	}
	insa := Person{Name: "Insa Behrens", Mails: []string{"behrens@planwerk-nordheide.example"}}
	xs, err := c.find(ctx, findIn{Only: onlyCustomers, Limit: most})
	if err != nil {
		return err
	}
	gs, err := c.pick(ctx, m.About, xs.Companies)
	if err != nil {
		return err
	}
	start := at(-13, "10:05")
	back := map[string]struct {
		days int
		text string
	}{
		"Alster Digital GmbH":      {-13, "Hi Ida,\n\nalles klar, danke für die Vorwarnung. Rohkaffee ist gerade überall ein Thema.\n\nLiebe Grüße\nNadine"},
		"Café Lindgrün":            {-12, "Hallo Ida,\n\nverstehe ich, wir müssen auch anpassen. Können wir vor dem Ersten noch einmal 40 Kilo zum alten Preis nehmen?\n\nLena"},
		"Abendschule Barkhof":      {-11, "Hallo Ida,\n\ndanke für die Info, das passt für uns.\n\nMerle"},
		"Nordlicht Filmproduktion": {-12, "Hallo Ida,\n\ndanke dir, ist notiert.\n\nAylin"},
	}
	err = c.DB.Do(when(act(who.With(ctx, who.Person{Sub: "ida", Name: "Ida Brandt", Via: who.Page, Lang: "de"}), "sendToMany", "Rundmail losgeschickt", "Sent a message to many"), start), func(ctx context.Context, _ *store.Tx) error {
		store.Current(ctx).Lasting = "some of it is out"
		if m.ID, err = c.DB.Insert(ctx, "many", store.Set{"title": m.Title, "said": m.Said, "whom": m.Whom, "about": string(m.About), "why": m.Why, "texts": js(m.Texts), "mailbox_id": 1, "state": m.State, "by_sub": m.By,
			"at": store.Time(start.Add(-5 * time.Minute)), "started_at": store.Time(start), "done_at": store.Time(start.Add(time.Duration(len(gs)) * pace))}); err != nil {
			return err
		}
		store.Note(ctx, ref("many", m.ID), m.Title)
		if insa.ID, err = c.DB.Insert(ctx, "person", store.Set{"company_id": x.ID, "name": insa.Name, "role": "Büroleitung", "at": store.Time(at(-80, "09:00"))}); err != nil {
			return err
		}
		if err := c.setMails(ctx, insa.ID, insa.Mails); err != nil {
			return err
		}
		for i, g := range gs {
			if g.CompanyID == x.ID {
				g.PersonID, g.Name, g.Mail, g.Hello = insa.ID, insa.Name, insa.Mails[0], greet(g.Way, insa.Name)
			}
			s := g.set(m.ID)
			sent := start.Add(time.Duration(i) * pace)
			g.MailID = "rundmail" + itoa(i) + "@demo.example"
			if g.No == "" {
				subject, text := manyMail(m, g)
				set := store.Set{"company_id": g.CompanyID, "kind": string(Mail), "dir": "us", "at": store.Time(sent), "title": subject, "text": text, "gist": m.Title, "source": "mail:" + g.MailID, "thread": ofMany(m.ID),
					"heads": js(Heads{From: mail.Who{Name: "Ida Brandt", Address: "ida@morgenrot.example"}, To: []mail.Who{{Name: g.Name, Address: g.Mail}}}), "mailbox_id": 1, "by_sub": m.By, "state": "sent"}
				if g.PersonID == insa.ID {
					set["back"] = js(Back{To: []string{g.Mail}, Why: "gone"})
				}
				id, err := c.demoSaid(ctx, set, g.PersonID)
				if err != nil {
					return err
				}
				s["state"], s["mail_id"], s["at"], s["moment_id"] = "sent", g.MailID, store.Time(sent), id
			}
			if _, err := c.DB.Insert(ctx, "many_to", s); err != nil {
				return err
			}
			b, ok := back[g.Company]
			if !ok || g.No != "" {
				continue
			}
			if _, err := c.demoSaid(ctx, store.Set{"company_id": g.CompanyID, "kind": string(Mail), "dir": "them", "at": store.Time(at(b.days, "14:20").Add(time.Duration(i) * 23 * time.Minute)), "title": "Re: " + m.Texts[wayDu].Subject, "text": b.text, "gist": first(strings.SplitN(b.text, "\n\n", 2)[1]),
				"source": "mail:zurueck" + itoa(i) + "@demo.example", "thread": g.MailID, "heads": js(Heads{From: mail.Who{Name: g.Name, Address: g.Mail}, To: []mail.Who{{Name: "Ida Brandt", Address: "ida@morgenrot.example"}}}), "mailbox_id": 1, "by_sub": "ida"}, g.PersonID); err != nil {
				return err
			}
			if g.Company == "Café Lindgrün" { // what she asked for is long answered
				if _, err := c.DB.Insert(ctx, "proposal", store.Set{"op": "sendMail", "kind": "sendMail", "input": "{}", "title": "Antwort an Lena Lindgrün, Café Lindgrün", "ref": ref("company", g.CompanyID), "for_sub": "ida", "state": "done", "at": store.Time(at(b.days, "15:40")), "decided_by": "ida", "decided_at": store.Time(at(b.days, "16:05"))}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return err
}

// demoSaid keeps a mail of the example as read.
func (c *CRM) demoSaid(ctx context.Context, s store.Set, person int64) (int64, error) {
	id, err := c.DB.Insert(ctx, "moment", s)
	if err != nil {
		return 0, err
	}
	if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_read VALUES (?)`, id); err != nil {
		return 0, err
	}
	return id, c.with(ctx, id, []int64{person})
}
