package crm

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// What there is about somebody, for their copy and for forgetting them (app.Somebody). The words in here
// reach them too: they stand in their copy and in the answer that says what was deleted.

// everything answers for person/12, and for colleague/<sub> what is here beside what the kit has.
func (c *CRM) everything(ctx context.Context, r string) (app.Somebody, error) {
	if sub, ok := strings.CutPrefix(r, "colleague/"); ok {
		return c.oneOfUs(ctx, sub)
	}
	p, err := c.person(ctx, number(r, "person/"))
	if err != nil {
		return app.Somebody{}, err
	}
	x, alone, err := c.standsAlone(ctx, p)
	if err != nil {
		return app.Somebody{}, err
	}
	how, err := c.mannerOf(ctx, p, x)
	if err != nil {
		return app.Somebody{}, err
	}
	s := app.Somebody{Name: p.Name, Lang: p.Lang, Words: slices.Clone(p.Mails), Du: how.Way == wayDu,
		For:  words.T{De: "Damit wir mit Ihnen in Verbindung bleiben und erledigen, was wir vereinbart haben.", En: "To stay in touch with you and to do what we have agreed on."},
		From: words.T{De: "Aus Ihren Mails, Anrufen und Treffen mit uns, und von der Webseite der Firma.", En: "From your mails, calls and meetings with us, and from the company's website."},
		Seen: words.T{De: "Alle bei uns, die mit Kunden arbeiten. Eine KI liest mit und bereitet Antworten vor. Über Sie entscheidet sie nichts.", En: "Everybody here who works with customers. An AI reads along and prepares answers. It decides nothing about you."},
		Long: words.T{De: "Solange wir miteinander zu tun haben.", En: "For as long as we have to do with each other."}}
	if s.Du {
		s.For.De, s.From.De = "Damit wir mit dir in Verbindung bleiben und erledigen, was wir vereinbart haben.", "Aus deinen Mails, Anrufen und Treffen mit uns, und von der Webseite der Firma."
		s.Seen.De = "Alle bei uns, die mit Kunden arbeiten. Eine KI liest mit und bereitet Antworten vor. Über dich entscheidet sie nichts."
	}
	if len(p.Mails) > 0 {
		s.Mail = p.Mails[0]
	}
	if who.From(ctx).Sub != "" && p.CompanyID != 0 { // the app itself deletes on the day it said
		s.Stop = c.mayForgetCompany(ctx, one{p.CompanyID})
	}

	var rows map[string][]int64
	var files []int64
	if alone {
		s.Refs = append(s.Refs, ref("company", x.ID))
		rows, files, err = c.allOf(ctx, x)
	} else {
		var only []int64 // what others took part in too stays, without them
		if only, err = store.All[int64](ctx, c.DB, `SELECT moment_id FROM moment_person WHERE person_id=?1 AND moment_id NOT IN (SELECT moment_id FROM moment_person WHERE person_id<>?1)`, p.ID); err == nil {
			rows, files, err = c.gone(ctx, only)
		}
		for _, t := range []string{"fact", "many_to", "address"} {
			ids, e := store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE person_id=?`, p.ID)
			if err == nil {
				err = e
			}
			if err == nil {
				rows[t] = append(rows[t], slices.DeleteFunc(ids, func(id int64) bool { return contains(rows[t], id) })...)
			}
		}
	}
	if err != nil {
		return s, err
	}
	rows["person"] = []int64{p.ID}
	for kind, ids := range map[string][]int64{"moment": rows["moment"], "deal": rows["deal"], "promise": rows["promise"]} {
		for _, id := range ids {
			s.Refs = append(s.Refs, ref(kind, id))
		}
	}
	s.Strip = func(ctx context.Context) error {
		if err := c.stayOut(ctx, rows["moment"]); err != nil {
			return err
		}
		if err := c.alongside(ctx, rows["moment"]); err != nil {
			return err
		}
		if alone {
			return c.tracesOf(ctx, x)
		}
		if err := c.traces(ctx, p); err != nil {
			return err
		}
		if err := c.dropLists(ctx, store.Now()); err != nil { // they may stand in one
			return err
		}
		return c.unname(ctx, p, rows)
	}
	s.Parts, err = c.partsOf(ctx, p, x, alone, rows, files)
	return s, err
}

// standsAlone says whether a company is this one person: a freelancer, a private customer.
func (c *CRM) standsAlone(ctx context.Context, p Person) (Company, bool, error) {
	if p.CompanyID == 0 {
		return Company{}, false, nil
	}
	x, err := c.company(ctx, p.CompanyID)
	if err != nil || !x.Sole && !strings.EqualFold(x.Name, p.Name) {
		return x, false, err
	}
	n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM person WHERE company_id=?`, x.ID)
	return x, n == 1, err
}

// partsOf lists what there is about a person, in the order they read it.
func (c *CRM) partsOf(ctx context.Context, p Person, x Company, alone bool, rows map[string][]int64, files []int64) ([]app.Part, error) {
	w := func(de, en string) words.T { return words.T{De: de, En: en} }
	of := func(tables ...string) map[string][]int64 {
		out := map[string][]int64{}
		for _, t := range tables {
			if len(rows[t]) > 0 {
				out[t] = rows[t]
			}
		}
		return out
	}
	theirs := w("Das gehört zum Geschäft mit der Firma. Nach einem Löschen steht dort kein Name mehr.", "It belongs to the business with the company. After a deletion no name is left in it.")
	when, what := w("Wann", "When"), w("Was", "What")

	parts := []app.Part{{What: w("Name und Kontaktdaten", "Name and contact details"), Rows: of("person", "address", "company", "alias", "proposal"),
		Head: []words.T{w("Name", "Name"), w("Firma", "Company"), w("Aufgabe", "Role"), w("Mail", "Mail"), w("Telefon", "Phone"), w("Mobil", "Mobile"), w("Anschrift", "Address"), w("Umsatzsteuer-ID", "VAT id"), w("Rechnungen an", "Invoices to"),
			w("Notiz", "Note"), w("Stand der Dinge", "Where things stand"), w("Stimmung", "Mood"), w("Darf Angebote bekommen seit", "May receive offers since"), w("Möchte keine Werbung seit", "Wants no advertising since"), w("So gesagt", "Said this way"),
			w("Arbeitet dort nicht mehr seit", "No longer works there since"), w("Zu uns gekommen über", "Came to us through"), w("Im Wortlaut", "Word for word")},
		Lines: func(context.Context) ([][]any, error) {
			row := []any{p.Name, x.Name, p.Role, strings.Join(p.Mails, ", "), p.Phone, p.Mobile, nil, nil, nil, p.About, nil, nil, date(p.ConsentAt), date(p.ObjectedAt), p.ConsentHow, date(p.Left), nil, nil}
			if alone {
				row[6], row[7], row[8] = strings.Trim(x.Street+", "+strings.TrimSpace(x.Zip+" "+x.City), ", "), x.VAT, x.BillingMail
				row[9], row[10], row[11] = strings.TrimSpace(p.About+"\n"+x.About), x.Standing, x.MoodWhy
				row[16], row[17] = x.Came, x.CameQuote
			}
			return [][]any{row}, nil
		}}}
	if n := len(rows["fact"]); n > 0 {
		parts = append(parts, app.Part{What: w("Notierte Angaben", "Details noted down"), Count: n, Rows: of("fact"),
			Head: []words.T{what, w("Angabe", "Detail"), w("Im Wortlaut", "Word for word"), w("Woher", "Where from"), when},
			Lines: func(ctx context.Context) ([][]any, error) {
				l, err := store.All[Fact](ctx, c.DB, factCols+`WHERE f.id IN (`+those(rows["fact"])+`) ORDER BY f.at DESC, f.id`)
				return lines(l, func(f Fact) []any { return []any{f.Key, f.Value, f.Quote, or(f.File, f.URL), f.At} }), err
			}})
	}
	moments := func(what words.T, n int, q string, args ...any) app.Part {
		return app.Part{What: what, Count: n, Head: []words.T{when, w("Art", "Kind"), w("Von", "From"), w("An", "To"), w("Betreff", "Subject"), w("Text", "Text"), w("Dateien", "Files")},
			Lines: func(ctx context.Context) ([][]any, error) {
				l, err := store.All[Moment](ctx, c.DB, momentCols+q+` ORDER BY m.at DESC, m.id`, args...)
				return lines(l, func(m Moment) []any {
					var names []string
					for _, f := range m.Files {
						names = append(names, f.Name)
					}
					return []any{m.At, kindWord[m.Kind], people(m.Heads.From), people(append(slices.Clone(m.Heads.To), m.Heads.Cc...)...), m.Title, strings.TrimSpace(or(m.Text, m.Gist) + "\n\n" + m.Foot), strings.Join(names, ", ")}
				}), err
			}}
	}
	if n := len(rows["moment"]); n > 0 {
		q := moments(w("Mails, Anrufe und Treffen", "Mails, calls and meetings"), n, `WHERE m.id IN (`+those(rows["moment"])+`)`)
		q.Rows, q.Files = of("moment", "moment_person"), files
		parts = append(parts, q)
	}
	const with = ` FROM moment_person WHERE person_id=?1 AND moment_id IN (SELECT moment_id FROM moment_person WHERE person_id<>?1)`
	if alone {
		parts = append(parts, c.business(w, of, rows)...)
	} else {
		n, err := store.One[int](ctx, c.DB, `SELECT count(*)`+with, p.ID)
		if err != nil {
			return nil, err
		}
		if n > 0 {
			q := moments(w("Mails und Treffen, an denen andere beteiligt waren", "Mails and meetings others took part in"), n, `WHERE m.id IN (SELECT moment_id`+with+`)`, p.ID)
			q.Why = w("Sie gehören auch den anderen. Nach einem Löschen stehen dort weder Name noch Adresse, nur was andere selbst geschrieben haben, bleibt, wie es war.", "They are the others' too. After a deletion neither name nor address is left there; only what others wrote themselves stays as it was.")
			parts = append(parts, q)
		}
		said, err := store.All[int64](ctx, c.DB, `SELECT id FROM promise WHERE person_id=?`, p.ID)
		if err != nil {
			return nil, err
		}
		if said = slices.DeleteFunc(said, func(id int64) bool { return contains(rows["promise"], id) }); len(said) > 0 {
			q := c.promised(w, said)
			q.Why = theirs
			parts = append(parts, q)
		}
		if len(rows["promise"]) > 0 {
			q := c.promised(w, rows["promise"])
			q.Rows = of("promise")
			parts = append(parts, q)
		}
	}
	beside, err := c.besides(ctx, w, p, of)
	return append(parts, beside...), err
}

// business is what somebody who stands alone has going with us.
func (c *CRM) business(w func(de, en string) words.T, of func(...string) map[string][]int64, rows map[string][]int64) (out []app.Part) {
	if n := len(rows["deal"]); n > 0 {
		out = append(out, app.Part{What: w("Geschäfte", "Deals"), Count: n, Rows: of("deal"),
			Head: []words.T{w("Worum es geht", "What it is about"), w("Stand", "Stage"), w("Seit", "Since"), w("Betrag", "Amount"), w("Je", "Per"), w("Warum", "Why"), w("Läuft bis", "Runs until"), w("Beendet, weil", "Ended because")},
			Lines: func(ctx context.Context) ([][]any, error) {
				l, err := store.All[Deal](ctx, c.DB, dealCols+`WHERE d.id IN (`+those(rows["deal"])+`) ORDER BY d.stage_at DESC`)
				return lines(l, func(d Deal) []any {
					per := map[Per]words.T{Monthly: w("Monat", "month"), Yearly: w("Jahr", "year")}[d.Per]
					return []any{d.Title, Stages[max(d.Stage.rank(), 0)].Word, date(d.StageAt), money(d.Amount), per, strings.TrimSpace(d.Why + "\n" + d.Reason), date(d.RunsUntil), d.LeftWhy}
				}), err
			}})
	}
	if len(rows["promise"]) > 0 {
		p := c.promised(w, rows["promise"])
		p.Rows = of("promise")
		out = append(out, p)
	}
	return out
}

func (c *CRM) promised(w func(de, en string) words.T, ids []int64) app.Part {
	return app.Part{What: w("Zusagen", "Promises"), Count: len(ids),
		Head: []words.T{w("Was", "What"), w("Wer", "Who"), w("Bis", "Until"), w("Im Wortlaut", "Word for word"), w("Vom", "Of")},
		Lines: func(ctx context.Context) ([][]any, error) {
			l, err := store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.id IN (`+those(ids)+`) ORDER BY p.at DESC`)
			return lines(l, func(p Promise) []any {
				by := w("Von uns", "By us")
				if !p.Ours {
					by = w("An uns", "To us")
				}
				return []any{p.Text, by, date(p.Due), p.Quote, date(p.At)}
			}), err
		}}
}

// besides is what stands about them beside their entry. All of it goes with them (traces).
func (c *CRM) besides(ctx context.Context, w func(de, en string) words.T, p Person, of func(...string) map[string][]int64) (out []app.Part, err error) {
	when, name, address := w("Wann", "When"), w("Name", "Name"), w("Mail", "Mail")
	add := func(what words.T, tables map[string][]int64, head []words.T, rows [][]any, e error) {
		if err == nil {
			err = e
		}
		if len(rows) > 0 {
			out = append(out, app.Part{What: what, Count: len(rows), Rows: tables, Head: head, Lines: func(context.Context) ([][]any, error) { return rows, nil }})
		}
	}
	many, e := c.manyOf(ctx, p.ID)
	add(w("Nachrichten an viele", "Messages to many"), of("many_to"), []words.T{w("Bekommen", "Received"), w("Worum es ging", "What it was about"), address, w("Nur für diese Adresse geschrieben", "Written for this address only")},
		lines(many, func(m theirMany) []any {
			var got any = w("nein", "no")
			if m.At != "" {
				got = m.At
			}
			return []any{got, m.Title, m.Mail, strings.TrimSpace(m.More + "\n" + m.Text)}
		}), e)

	type sorted struct{ Address, Is, Why, At string }
	taken, e := rowsOf[sorted](ctx, c, p, `SELECT key AS address, is_a AS "is", why, at FROM x_who WHERE key=?1 UNION ALL SELECT key, is_a, '', at FROM judged WHERE key=?1`)
	is := map[string]words.T{"relation": w("Kunde oder Interessent", "Customer or somebody interested"), "private": w("privat", "private")}
	add(w("Wofür die Adresse gehalten wurde", "What the address was taken for"), nil, []words.T{address, w("Gehalten für", "Taken for"), w("Warum", "Why"), when},
		lines(taken, func(s sorted) []any {
			as, ok := is[s.Is]
			if !ok {
				as = w("kein Kunde", "no customer")
			}
			return []any{s.Address, as, s.Why, s.At}
		}), e)

	type unseen struct{ At, Mail string }
	wait, e := rowsOf[unseen](ctx, c, p, `SELECT at, mail FROM x_wait WHERE key=?1 OR lower(json_extract(mail,'$.from.address'))=?1 ORDER BY at`)
	add(w("Mails, die noch niemand einsortiert hat", "Mails nobody has sorted yet"), nil, []words.T{when, w("Von", "From"), w("Betreff", "Subject"), w("Text", "Text")},
		lines(wait, func(u unseen) []any {
			var m mail.Mail
			_ = json.Unmarshal([]byte(u.Mail), &m)
			return []any{u.At, people(m.From), m.Subject, m.Text}
		}), e)

	type left struct{ At, Name, Mail, Phone, Text string }
	asked, e := rowsOf[left](ctx, c, p, `SELECT at, name, mail, phone, text FROM x_enquiry WHERE lower(mail)=?1 ORDER BY at`)
	add(w("Auf unserer Webseite hinterlassen", "Left on our website"), nil, []words.T{when, name, address, w("Telefon", "Phone"), w("Text", "Text")},
		lines(asked, func(l left) []any { return []any{l.At, l.Name, l.Mail, l.Phone, l.Text} }), e)

	type found struct{ Name, Person, Phone, Mail, URL, At string }
	seen, e := rowsOf[found](ctx, c, p, `SELECT name, person, phone, mail, url, at FROM prospect WHERE lower(mail)=?1`)
	add(w("Auf der Suche nach neuen Kunden gefunden", "Found while looking for new customers"), nil, []words.T{when, w("Firma", "Company"), name, address, w("Telefon", "Phone"), w("Woher", "Where from")},
		lines(seen, func(f found) []any { return []any{f.At, f.Name, f.Person, f.Mail, f.Phone, f.URL} }), e)

	if p.ObjectedAt != "" && len(p.Mails) > 0 {
		out = append(out, app.Part{What: w("Das Nein zu Werbung", "The no to advertising"), Head: []words.T{w("Seit", "Since")},
			Lines: func(context.Context) ([][]any, error) { return [][]any{{date(p.ObjectedAt)}}, nil },
			Why:   w("Nach einem Löschen bleibt davon nur eine Prüfsumme der Adresse. So schreibt sie niemand aus Versehen wieder an.", "After a deletion only a checksum of the address is left of it, so that nobody writes there again by mistake.")})
	}
	return out, err
}

// oneOfUs is what the CRM has about a colleague.
func (c *CRM) oneOfUs(ctx context.Context, sub string) (app.Somebody, error) {
	w := func(de, en string) words.T { return words.T{De: de, En: en} }
	s := app.Somebody{Seen: w("Um welche Kunden du dich kümmerst und mit wem du gesprochen hast, sehen alle, die mit dem CRM arbeiten.", "Everybody who works with the CRM sees which customers you look after and with whom you spoke.")}
	add := func(what words.T, head []words.T, rows [][]any, err error) error {
		if err == nil && len(rows) > 0 {
			s.Parts = append(s.Parts, app.Part{What: what, Count: len(rows), Head: head, Lines: func(context.Context) ([][]any, error) { return rows, nil }})
		}
		return err
	}
	boxes, err := store.All[Mailbox](ctx, c.DB, boxCols+`WHERE b.sub=? ORDER BY b.id`, sub)
	if err := add(w("Postfächer, die du verbunden hast", "Mailboxes you connected"), []words.T{w("Adresse", "Address"), w("Absender", "Sender"), w("Gelesen ab", "Read from"), w("Zuletzt nachgesehen", "Last looked at")},
		lines(boxes, func(b Mailbox) []any { return []any{b.Address, b.Name, date(b.Since), val(b.LookedAt)} }), err); err != nil {
		return s, err
	}
	if t := c.setting(ctx, "signature."+sub); t != "" {
		_ = add(w("Was unter deinen Mails steht", "What stands below your mails"), []words.T{w("Text", "Text")}, [][]any{{t}}, nil)
	}
	hours, err := store.All[Hours](ctx, c.DB, hoursCols+`sub=?`, sub)
	if err := add(w("Wann du Termine annimmst", "When you take meetings"), []words.T{w("Adresse deiner Seite", "Address of your page"), w("Zeiten", "Times"), w("Frei", "Days off"), w("Minuten", "Minutes"), w("Ort", "Place")},
		lines(hours, func(h Hours) []any {
			var week, away []string
			for _, d := range h.Week {
				week = append(week, fmt.Sprintf("%d: %s–%s", d.Day, d.From, d.To))
			}
			for _, o := range h.Away {
				away = append(away, string(o.From+" – "+o.To))
			}
			return []any{h.Slug, strings.Join(week, ", "), strings.Join(away, ", "), int64(h.Minutes), h.Place}
		}), err); err != nil {
		return s, err
	}
	feeds, err := store.All[Feed](ctx, c.DB, feedCols+`WHERE sub=? ORDER BY id`, sub)
	if err := add(w("Kalender, die du verbunden hast", "Calendars you connected"), []words.T{w("Name", "Name"), w("Bei", "At"), w("Zuletzt gelesen", "Last read")},
		lines(feeds, func(f Feed) []any { return []any{f.Name, f.Host, val(f.Read)} }), err); err != nil {
		return s, err
	}
	type mine struct{ Name, City string }
	firms, err := store.All[mine](ctx, c.DB, `SELECT name, city FROM company WHERE owner=? ORDER BY name`, sub)
	if err := add(w("Kunden, um die du dich kümmerst", "Customers you look after"), []words.T{w("Firma", "Company"), w("Ort", "Town")},
		lines(firms, func(m mine) []any { return []any{m.Name, m.City} }), err); err != nil {
		return s, err
	}
	n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM moment WHERE by_sub=?`, sub)
	if n > 0 {
		s.Parts = append(s.Parts, app.Part{What: w("Mails, Anrufe und Treffen, die du geführt hast", "Mails, calls and meetings you had"), Count: n,
			Head: []words.T{w("Wann", "When"), w("Art", "Kind"), w("Firma", "Company"), w("Betreff", "Subject")},
			Lines: func(ctx context.Context) ([][]any, error) {
				type spoke struct{ At, Kind, Name, Title string }
				l, err := store.All[spoke](ctx, c.DB, `SELECT m.at, m.kind, coalesce(c.name,'') AS name, m.title FROM moment m LEFT JOIN company c ON c.id=m.company_id WHERE m.by_sub=? ORDER BY m.at DESC`, sub)
				return lines(l, func(s spoke) []any { return []any{s.At, kindWord[Kind(s.Kind)], s.Name, s.Title} }), err
			}})
	}
	if err != nil {
		return s, err
	}
	turns, err := store.All[Handover](ctx, c.DB, handoverCols+`WHERE h.from_sub=?1 OR h.to_sub=?1 ORDER BY h.start DESC`, sub)
	return s, add(w("Übergaben und Vertretungen", "Handovers and cover"), []words.T{w("Von", "From"), w("An", "To"), w("Firma", "Company"), w("Ab", "Start"), w("Bis", "Until")},
		lines(turns, func(h Handover) []any {
			h = c.named(ctx, h)
			return []any{h.FromName, h.ToName, h.Company, date(h.Start), date(h.Until)}
		}), err)
}

// periods is how long the CRM keeps what it knows about people.
func periods(context.Context, *app.Kit) []app.Period {
	w := func(de, en string) words.T { return words.T{De: de, En: en} }
	return []app.Period{
		{What: w("Kunden, ihre Mails und Gespräche", "Customers, their mails and talks"), Until: w("bis ihr sie löscht", "until you delete them"), Why: w("Wie lange ihr sie braucht, wisst nur ihr. Wer darum bittet oder lange kein Kunde mehr ist, geht mit einem Klick.", "Only you know how long you need them. Whoever asks for it, or has long stopped being a customer, goes with one click.")},
		{What: w("Anfragen von der Webseite, aus denen nichts wurde", "Enquiries from the website that came to nothing"), Until: w("30 Tage", "30 days"), Why: w("So lange lässt sich nachsehen, ob jemand zu Unrecht aussortiert wurde.", "For that long one can look up whether somebody was sorted out by mistake.")},
		{What: w("Hochgeladene Kundenlisten", "Uploaded customer lists"), Until: w("30 Tage", "30 days"), Why: w("Falls beim Übernehmen etwas gefehlt hat. Übernommen ist dann längst alles.", "In case something was missing when they were taken in.")},
		{What: w("Mails, die niemandem zuzuordnen sind", "Mails that belong to nobody here"), Until: w("ein paar Stunden", "a few hours"), Why: w("Bis klar ist, ob der Absender ein Kunde ist. Die Mail im Postfach bleibt, wo sie ist.", "Until it is clear whether the sender is a customer. The mail in the mailbox stays where it is.")},
		{What: w("Das Nein zu Werbung", "The no to advertising"), Until: w("für immer", "for good"), Why: w("Ist der Mensch gelöscht, nur noch als Prüfsumme der Adresse, damit ihn niemand wieder anschreibt.", "Once the person is deleted, only as a checksum of the address, so that nobody writes to them again.")},
	}
}

func lines[T any](l []T, f func(T) []any) [][]any {
	out := make([][]any, len(l))
	for i, x := range l {
		out[i] = f(x)
	}
	return out
}

// people are senders or receivers as one reads them.
func people(l ...mail.Who) string {
	var out []string
	for _, w := range l {
		switch {
		case w.Name != "" && w.Address != "":
			out = append(out, w.Name+" <"+w.Address+">")
		case w.Name+w.Address != "":
			out = append(out, w.Name+w.Address)
		}
	}
	return strings.Join(out, ", ")
}

var kindWord = map[Kind]words.T{
	Mail: {De: "Mail", En: "Mail"}, Call: {De: "Telefonat", En: "Call"}, Meeting: {De: "Treffen", En: "Meeting"}, Note: {De: "Notiz", En: "Note"},
	Message: {De: "Nachricht", En: "Message"}, Letter: {De: "Brief", En: "Letter"}, Asked: {De: "Anfrage auf der Webseite", En: "Enquiry on the website"},
}
