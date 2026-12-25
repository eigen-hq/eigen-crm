package crm

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/words"
)

// What is in here goes out again whenever one wants it: as a table for the fair, the Christmas cards
// or the tax adviser, and one person as a card for the phone. The columns have the names under which
// a list comes in, so what goes out can also come back.

type outIn struct {
	Q     string `json:"q,omitempty" jsonschema:"only those a search with findCompanies finds"`
	Only  Only   `json:"only,omitempty" jsonschema:"only these; empty: all"`
	Owner string `json:"owner,omitempty" jsonschema:"only those this colleague looks after (sub from listPeople, or me); nobody: those without anyone"`
	By    By     `json:"by,omitempty" jsonschema:"company: one row for each company. person: one row for each person, with the address of their company, for cards, name badges and invitations. company when left out"`
}

// By is what a row of the table stands for.
type By string

const (
	byCompany By = "company"
	byPerson  By = "person"
)

func (c *CRM) exports() {
	op.Enum(c.R, byCompany, byPerson)
	op.Add(c.R, op.Op{Name: "exportCustomers", Kind: op.Read, Title: words.T{De: "Kunden als Tabelle", En: "Customers as a table"},
		About: "Companies or people as a table with address, contacts, stage and last contact, for a mailing, a fair or the tax adviser. Whoever does not want advertising is marked in a column of its own: say so when the table is for a mailing. People get the same as an Excel file on the customers page."}, c.exportCustomers)
	op.Add(c.R, op.Op{Name: "exportDeals", Kind: op.Read, Title: words.T{De: "Geschäfte als Tabelle", En: "Deals as a table"},
		About: "All deals as a table: company, stage, amount, when a decision is expected, since when it stands there. People get the same as an Excel file on the pipeline page."}, c.exportDeals)
	op.Add(c.R, op.Op{Name: "getVCard", Kind: op.Read, Title: words.T{De: "Kontakt fürs Handy", En: "Contact for the phone"},
		About: "Someone's contact as a vCard, the file every phone and mail program takes: name, company, role, numbers, addresses. What we know about them otherwise is not in it."}, c.vcard)
}

func (c *CRM) colleagues(ctx context.Context) (map[string]string, error) {
	team, err := c.Auth.People(ctx)
	out := map[string]string{}
	for _, p := range team {
		out[p.Sub] = p.Name
	}
	return out, err
}

func stageWord(ctx context.Context, s Stage) string {
	for _, x := range Stages {
		if x.Stage == s {
			return said(ctx, x.Word.De, x.Word.En)
		}
	}
	return ""
}

func val(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func date(at string) any {
	if at == "" {
		return nil
	}
	return table.Date(day(at))
}

func money(a *int64) any {
	if a == nil {
		return nil
	}
	return table.Amount(*a)
}

func perWord(ctx context.Context, a *int64, p Per) any {
	if a == nil {
		return nil
	}
	return map[Per]string{Once: said(ctx, "einmalig", "once"), Monthly: said(ctx, "monatlich", "monthly"), Yearly: said(ctx, "jährlich", "yearly")}[p]
}

func (c *CRM) exportCustomers(ctx context.Context, in outIn) (table.Sheet, error) {
	xs, err := c.find(ctx, findIn{Q: in.Q, Only: in.Only, Owner: in.Owner, Limit: most})
	if err != nil {
		return table.Sheet{}, err
	}
	slices.SortStableFunc(xs.Companies, func(a, b Company) int { return strings.Compare(table.Fold(a.Name), table.Fold(b.Name)) })
	team, err := c.colleagues(ctx)
	if err != nil {
		return table.Sheet{}, err
	}
	all, err := store.All[Person](ctx, c.DB, personCols+`ORDER BY last_at DESC, p.id`)
	if err != nil {
		return table.Sheet{}, err
	}
	people := map[int64][]Person{}
	for _, p := range all {
		people[p.CompanyID] = append(people[p.CompanyID], p)
	}
	type fact struct {
		ID int64  `json:"id"`
		V  string `json:"v"`
	}
	ns, err := store.All[fact](ctx, c.DB, `SELECT company_id AS id, value AS v FROM fact WHERE old=0 AND key IN ('Kundennummer','Customer number')`)
	if err != nil {
		return table.Sheet{}, err
	}
	number := map[int64]string{}
	for _, n := range ns {
		number[n.ID] = or(number[n.ID], n.V)
	}
	no := func(ps ...Person) any { // so that it is seen before a card is written
		var who []string
		for _, p := range ps {
			if p.ObjectedAt != "" {
				who = append(who, p.Name)
			}
		}
		switch {
		case len(who) == 0:
			return nil
		case len(who) == len(ps):
			return said(ctx, "ja", "yes")
		}
		return said(ctx, "ja, für ", "yes, for ") + strings.Join(who, ", ")
	}
	w := func(de, en string) string { return said(ctx, de, en) }
	where := func(x Company) []any {
		return []any{val(x.Street), val(x.Zip), val(x.City), val(x.Country)}
	}
	if in.By == byPerson {
		s := table.Sheet{Name: w("Menschen", "People"), Head: []string{w("Firma", "Company"), w("Name", "Name"), w("Vorname", "First name"), w("Nachname", "Last name"), w("Keine Werbung", "No advertising"), w("Position", "Job title"), w("E-Mail", "Email"), w("Telefon", "Phone"), w("Mobil", "Mobile"),
			w("Straße", "Street"), w("PLZ", "Zip"), w("Ort", "City"), w("Land", "Country"), "Status", w("Betreuer", "Owner"), w("Letzter Kontakt", "Last contact"), w("Einwilligung am", "Consent date"), w("Einwilligung über", "Consent how")}, Rows: [][]any{}}
		for _, x := range xs.Companies {
			ps := people[x.ID]
			if len(ps) == 0 { // a card can also go to the company
				ps = []Person{{Phone: x.Phone}}
			}
			for _, p := range ps {
				first, last := "", ""
				if p.ID != 0 && !same(p.Name, x.Name, x.Sole) {
					first, last = halves(p.Name)
				}
				how := any(nil)
				if p.ConsentAt != "" {
					how = val(p.ConsentHow)
				}
				row := append([]any{val(x.Name), val(p.Name), val(first), val(last), no(p), val(p.Role), val(strings.Join(p.Mails, "; ")), val(or(p.Phone, map[bool]string{true: x.Phone}[p.Mobile == ""])), val(p.Mobile)}, where(x)...)
				s.Rows = append(s.Rows, append(row, val(stageWord(ctx, x.Stage)), val(team[x.Owner]), date(p.LastAt), date(p.ConsentAt), how))
			}
		}
		return s, nil
	}
	s := table.Sheet{Name: w("Kunden", "Customers"), Head: []string{w("Firma", "Company"), w("Keine Werbung", "No advertising"), w("Kundennummer", "Customer number"), w("Straße", "Street"), w("PLZ", "Zip"), w("Ort", "City"), w("Land", "Country"), w("Telefon", "Phone"), w("Webseite", "Website"),
		w("Ansprechpartner", "Contact"), w("E-Mail", "Email"), w("Mobil", "Mobile"), w("Branche", "Industry"), w("Mitarbeiter", "Employees"), "Status", w("Wert", "Amount"), w("Abrechnung", "Billing period"), w("Betreuer", "Owner"), w("Letzter Kontakt", "Last contact"), w("Rechnungs-E-Mail", "Invoice email"), w("USt-IdNr.", "VAT ID")}, Rows: [][]any{}}
	for _, x := range xs.Companies {
		ps := people[x.ID]
		var one Person
		if len(ps) > 0 {
			one = ps[0]
		}
		row := append([]any{val(x.Name), no(ps...), val(number[x.ID])}, where(x)...)
		s.Rows = append(s.Rows, append(row, val(or(x.Phone, one.Phone)), val(x.Website), val(one.Name), val(first1(one.Mails)), val(one.Mobile), val(x.Industry), val(x.Size), val(stageWord(ctx, x.Stage)), money(x.Amount), perWord(ctx, x.Amount, x.Per), val(team[x.Owner]), date(x.LastAt), val(x.BillingMail), val(x.VAT)))
	}
	return s, nil
}

func same(person, company string, sole bool) bool { return !sole && person == company }

// halves is a name in two, as a letter needs it: the title stays out of both.
func halves(name string) (first, last string) {
	n, _ := called(name, "")
	ws := strings.Fields(degree.ReplaceAllString(greeted.ReplaceAllString(n, ""), " "))
	for i, w := range ws {
		if i == len(ws)-1 || i > 0 && w == strings.ToLower(w) { // Jan van der Berg
			return strings.Join(ws[:i], " "), strings.Join(ws[i:], " ")
		}
	}
	return "", name
}

func (c *CRM) exportDeals(ctx context.Context, _ none) (table.Sheet, error) {
	// That a list called somebody a customer is no deal.
	ds, err := c.dealsWhere(ctx, `WHERE d.stage_at<>'' OR d.amount IS NOT NULL ORDER BY CASE d.stage WHEN 'offer' THEN 0 WHEN 'talking' THEN 1 WHEN 'contacted' THEN 2 WHEN 'found' THEN 3 WHEN 'won' THEN 4 ELSE 5 END, coalesce(d.amount,0) DESC, d.id`)
	if err != nil {
		return table.Sheet{}, err
	}
	team, err := c.colleagues(ctx)
	if err != nil {
		return table.Sheet{}, err
	}
	w := func(de, en string) string { return said(ctx, de, en) }
	s := table.Sheet{Name: w("Geschäfte", "Deals"), Head: []string{w("Geschäft", "Deal"), w("Firma", "Company"), w("Phase", "Deal stage"), w("Wert", "Amount"), w("Abrechnung", "Billing period"), w("Entscheidung am", "Expected close date"), w("In dieser Phase seit", "At this stage since"),
		w("Gewonnen, weil", "Won because"), w("Absagegrund", "Lost reason"), w("Stand", "Where it stands"), w("Läuft bis", "Runs until"), w("Kündigungsfrist", "Notice period"), w("Kündbar bis", "Notice by"), w("Verlängert sich um Monate", "Renews by months"), w("Aufgehört, weil", "Left because"), w("Kam über", "Lead source"), w("Betreuer", "Owner"), w("Letzter Kontakt", "Last contact")}, Rows: [][]any{}}
	type how struct {
		ID   int64  `json:"id"`
		Came string `json:"came"`
	}
	hs, err := store.All[how](ctx, c.DB, `SELECT id, came FROM company WHERE came<>''`)
	came := map[int64]string{}
	for _, h := range hs {
		came[h.ID] = h.Came
	}
	for _, d := range ds {
		why := map[Stage]string{d.Stage: d.Reason}
		notice, renews := "", any(nil)
		if n, unit, ok := period(d.Notice); ok {
			notice = itoa(n) + " " + map[string]string{"day": w("Tage", "days"), "week": w("Wochen", "weeks"), "month": w("Monate", "months")}[unit]
		}
		if d.Renews > 0 {
			renews = int64(d.Renews)
		}
		s.Rows = append(s.Rows, []any{val(d.Title), val(d.Company), val(stageWord(ctx, d.Stage)), money(d.Amount), perWord(ctx, d.Amount, d.Per), date(d.CloseOn), date(d.StageAt),
			val(why[Won]), val(why[Lost]), val(d.Why), date(d.RunsUntil), val(notice), date(d.NoticeBy), renews, val(d.LeftWhy), val(came[d.CompanyID]), val(team[d.Owner]), date(d.LastAt)})
	}
	return s, err
}

// VCard is a person as a file for a phone.
type VCard struct {
	File string `json:"file" jsonschema:"a good name for the file"`
	Text string `json:"text" jsonschema:"what is in it"`
	Code string `json:"code" jsonschema:"the most important of it, short enough for a QR code (MECARD)"`
}

// vcard writes version 3.0, which every phone reads.
func (c *CRM) vcard(ctx context.Context, in one) (VCard, error) {
	p, err := c.person(ctx, in.ID)
	if err != nil {
		return VCard{}, err
	}
	x, err := c.company(ctx, p.CompanyID)
	if err != nil {
		return VCard{}, err
	}
	first, last := halves(p.Name)
	title := strings.TrimSpace(degree.FindString(p.Name))
	var b strings.Builder
	line := func(k string, vs ...string) {
		if strings.Join(vs, "") == "" {
			return
		}
		for i := range vs {
			vs[i] = strings.NewReplacer(`\`, `\\`, "\r", "", "\n", `\n`, ",", `\,`, ";", `\;`).Replace(vs[i])
		}
		s := k + ":" + strings.Join(vs, ";")
		for n := 0; len(s) > 0; n++ { // at most 75 bytes a line, and no letter is torn apart
			most := min(len(s), 75-min(n, 1))
			for most < len(s) && s[most]&0xC0 == 0x80 {
				most--
			}
			b.WriteString(map[bool]string{true: " "}[n > 0] + s[:most] + "\r\n")
			s = s[most:]
		}
	}
	line("BEGIN", "VCARD")
	line("VERSION", "3.0")
	line("N", last, first, "", title, "")
	line("FN", p.Name)
	if !x.Sole {
		line("ORG", x.Name)
	}
	line("TITLE", p.Role)
	for _, m := range p.Mails {
		line("EMAIL;TYPE=INTERNET,WORK", m)
	}
	line("TEL;TYPE=WORK,VOICE", p.Phone)
	line("TEL;TYPE=CELL,VOICE", p.Mobile)
	if x.Phone != p.Phone {
		line("TEL;TYPE=WORK,MAIN", x.Phone)
	}
	if x.Street+x.Zip+x.City != "" {
		line("ADR;TYPE=WORK", "", "", x.Street, x.City, "", x.Zip, x.Country)
	}
	line("URL", x.Website)
	line("REV", time.Now().UTC().Format("20060102T150405Z"))
	line("END", "VCARD")
	name := p.Name
	if !x.Sole {
		name += ", " + x.Name
	}
	// A camera reads it from a code, which holds little: who it is and what fits, the most useful first.
	short := strings.NewReplacer(`\`, `\\`, ";", `\;`, ":", `\:`, ",", `\,`, "\n", " ").Replace
	code := "MECARD:N:" + short(last) + "," + short(first) + ";"
	for _, f := range [][2]string{{"TEL", dial(or(p.Mobile, or(p.Phone, x.Phone)), x.Country)}, {"ORG", map[bool]string{false: x.Name}[x.Sole]}, {"EMAIL", first1(p.Mails)}, {"TEL", map[bool]string{true: dial(p.Phone, x.Country)}[p.Mobile != ""]}} {
		if s := f[0] + ":" + short(f[1]) + ";"; f[1] != "" && len(code)+len(s) < 106 {
			code += s
		}
	}
	return VCard{cut(strings.NewReplacer("/", "-", `\`, "-", ":", "-", "*", "", "?", "", `"`, "", "<", "", ">", "", "|", "").Replace(name), 80) + ".vcf", b.String(), code + ";"}, nil
}
