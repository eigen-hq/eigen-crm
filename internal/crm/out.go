package crm

import (
	"context"
	"regexp"
	"slices"
	"strconv"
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
	Which
	By      By   `json:"by,omitempty" jsonschema:"company: one row for each company. person: one row for each person, with the address of their company, for cards, name badges and invitations. company when left out"`
	History bool `json:"history,omitempty" jsonschema:"the Excel file gets everything that was said and known as further sheets: to keep or to move elsewhere, not to hand to a printer"`
}

// By is what a row of the table stands for.
type By string

const (
	byCompany By = "company"
	byPerson  By = "person"
)

func (c *CRM) exports() {
	op.Enum(c.R, byCompany, byPerson)
	op.Add(c.R, op.Op{Name: "exportCustomers", Kind: op.Read, Rare: true, Title: words.T{De: "Kunden als Tabelle", En: "Customers as a table"},
		About: "Companies or people as a table with address, contacts, stage, last contact and our own details, for a mailing, a fair or the tax adviser. Whoever does not want advertising is marked in a column of its own: say so when the table is for a mailing. People get the same as an Excel file on the customers page."}, noted(c, "exportCustomers", c.exportCustomers))
	op.Add(c.R, op.Op{Name: "exportDeals", Kind: op.Read, Rare: true, Title: words.T{De: "Geschäfte als Tabelle", En: "Deals as a table"},
		About: "All deals as a table: company, stage, amount, when a decision is expected, since when it stands there. People get the same as an Excel file on the page with the deals."}, noted(c, "exportDeals", c.exportDeals))
	op.Add(c.R, op.Op{Name: "getVCard", Kind: op.Read, Rare: true, Title: words.T{De: "Kontakt fürs Handy", En: "Contact for the phone"},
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

// dealWord says it of the deal itself: it was won, and its company is a customer.
func dealWord(ctx context.Context, s Stage) string {
	if s == Won {
		return said(ctx, "Gewonnen", "Won")
	}
	return stageWord(ctx, s)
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
	w, err := c.choose(ctx, in.Which)
	if err != nil {
		return table.Sheet{}, err
	}
	xs, err := c.those(ctx, w.ids)
	if err != nil {
		return table.Sheet{}, err
	}
	slices.SortStableFunc(xs, func(a, b Company) int { return strings.Compare(table.Fold(a.Name), table.Fold(b.Name)) })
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
	t := func(de, en string) string { return said(ctx, de, en) }
	where := func(x Company) []any {
		return []any{val(x.Street), val(x.Zip), val(x.City), val(x.Country)}
	}
	know, err := c.columnsOf(ctx, in.By, w.ids)
	if err != nil {
		return table.Sheet{}, err
	}
	var more []table.Sheet
	if in.History {
		if more, err = c.toldOf(ctx, w.ids, team); err != nil {
			return table.Sheet{}, err
		}
	}
	if in.By == byPerson {
		s := table.Sheet{Name: t("Menschen", "People"), Head: []string{t("Firma", "Company"), t("Name", "Name"), t("Vorname", "First name"), t("Nachname", "Last name"), t("Keine Werbung", "No advertising"), t("Position", "Job title"), t("E-Mail", "Email"), t("Telefon", "Phone"), t("Mobil", "Mobile"),
			t("Straße", "Street"), t("PLZ", "Zip"), t("Ort", "City"), t("Land", "Country"), "Status", t("Betreuer", "Owner"), t("Letzter Kontakt", "Last contact"), t("Einwilligung am", "Consent date"), t("Einwilligung über", "Consent how")}, Rows: [][]any{}, More: more}
		s.Head = append(s.Head, know.names...)
		for _, x := range xs {
			ps := still(people[x.ID])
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
				row = append(row, val(stageWord(ctx, x.Stage)), val(team[x.Owner]), date(p.LastAt), date(p.ConsentAt), how)
				s.Rows = append(s.Rows, append(row, know.of(p.ID)...))
			}
		}
		return s, nil
	}
	s := table.Sheet{Name: t("Kunden", "Customers"), Head: []string{t("Firma", "Company"), t("Keine Werbung", "No advertising"), t("Kundennummer", "Customer number"), t("Straße", "Street"), t("PLZ", "Zip"), t("Ort", "City"), t("Land", "Country"), t("Telefon", "Phone"), t("Webseite", "Website"),
		t("Ansprechpartner", "Contact"), t("E-Mail", "Email"), t("Mobil", "Mobile"), t("Branche", "Industry"), t("Mitarbeiter", "Employees"), "Status", t("Wert", "Amount"), t("Abrechnung", "Billing period"), t("Betreuer", "Owner"), t("Letzter Kontakt", "Last contact"), t("Rechnungs-E-Mail", "Invoice email"), t("USt-IdNr.", "VAT ID"), t("Quelle", "Source")}, Rows: [][]any{}, More: more}
	s.Head = append(s.Head, know.names...)
	for _, x := range xs {
		ps := still(people[x.ID])
		var one Person
		if len(ps) > 0 {
			one = ps[0]
		}
		row := append([]any{val(x.Name), no(ps...), val(number[x.ID])}, where(x)...)
		row = append(row, val(or(x.Phone, one.Phone)), val(x.Website), val(one.Name), val(first1(one.Mails)), val(one.Mobile), val(x.Industry), val(x.Size), val(stageWord(ctx, x.Stage)), money(x.Amount), perWord(ctx, x.Amount, x.Per), val(team[x.Owner]), date(x.LastAt), val(x.BillingMail), val(x.VAT), val(cameBy(ctx, x.Source)))
		s.Rows = append(s.Rows, append(row, know.of(x.ID)...))
	}
	return s, nil
}

// cameBy says how somebody came here.
func cameBy(ctx context.Context, source string) string {
	switch source {
	case "mail":
		return said(ctx, "Aus euren Mails", "From your mail")
	case "search":
		return said(ctx, "Suche", "Search")
	case "website":
		return said(ctx, "Über eure Webseite", "Through your website")
	}
	return source
}

// ownCells are the details of our own as columns of a table.
type ownCells struct {
	names []string
	at    map[string]int
	cells map[int64][]string
}

// of are the cells of a company or a person. What is a number is one in Excel too.
func (k ownCells) of(id int64) []any {
	out := make([]any, len(k.names))
	for i, v := range k.cells[id] {
		if out[i] = val(v); wholeNumber.MatchString(v) {
			out[i], _ = strconv.ParseInt(v, 10, 64)
		} else if t, err := time.Parse("02.01.2006", v); err == nil {
			out[i] = table.Date(t.Format(time.DateOnly))
		} else if _, err := time.Parse(time.DateOnly, v); err == nil {
			out[i] = table.Date(v)
		}
	}
	return out
}

var wholeNumber = regexp.MustCompile(`^(0|-?[1-9]\d{0,8})$`)

// columnsOf finds what several of them have, and what one of our questions asked of all.
func (c *CRM) columnsOf(ctx context.Context, by By, ids []int64) (ownCells, error) {
	k := ownCells{at: map[string]int{}, cells: map[int64][]string{}}
	type row struct {
		ID    int64  `json:"id"`
		Key   string `json:"key"`
		Value string `json:"value"`
		Asked bool   `json:"asked"`
	}
	of := `company_id AS id, key, value, question_id IS NOT NULL AS asked FROM fact WHERE person_id IS NULL`
	if by == byPerson {
		of = `person_id AS id, key, value, question_id IS NOT NULL AS asked FROM fact WHERE person_id IS NOT NULL`
	}
	rows, err := store.All[row](ctx, c.DB, `SELECT `+of+` AND old=0 AND key NOT IN ('Kundennummer','Customer number') AND company_id IN (`+those(ids)+`) ORDER BY id, fact.id`)
	if err != nil {
		return k, err
	}
	var has counts
	seen, asked := map[string]bool{}, map[string]bool{}
	for i, r := range rows {
		rows[i].Key = cleanKey(r.Key)
		f := table.Fold(rows[i].Key)
		if asked[f] = asked[f] || r.Asked; !seen[f+itoa(int(r.ID))] {
			seen[f+itoa(int(r.ID))] = true
			has.add(rows[i].Key)
		}
	}
	for _, h := range has.top(200) {
		if f := table.Fold(h.Name); (h.N >= severalHave || asked[f]) && len(k.names) < 40 {
			k.at[f] = len(k.names)
			k.names = append(k.names, h.Name)
		}
	}
	for _, r := range rows {
		i, ok := k.at[table.Fold(r.Key)]
		if !ok {
			continue
		}
		if k.cells[r.ID] == nil {
			k.cells[r.ID] = make([]string, len(k.names))
		}
		if v := &k.cells[r.ID][i]; *v == "" {
			*v = r.Value
		} else {
			*v += "; " + r.Value
		}
	}
	return k, nil
}

// toldOf is everything that was said with these companies and is known of them, for whoever wants to keep it.
func (c *CRM) toldOf(ctx context.Context, ids []int64, team map[string]string) ([]table.Sheet, error) {
	t := func(de, en string) string { return said(ctx, de, en) }
	type mark struct {
		Company, Kind, Dir, At, Title, Text, By, Who string
	}
	ms, err := store.All[mark](ctx, c.DB, `SELECT c.name AS company, m.kind, m.dir, m.at, m.title, m.text, m.by_sub AS by, coalesce((SELECT group_concat(p.name, ', ') FROM moment_person x JOIN person p ON p.id=x.person_id WHERE x.moment_id=m.id),'') AS who
		FROM moment m JOIN company c ON c.id=m.company_id WHERE m.state<>'off' AND m.company_id IN (`+those(ids)+`) ORDER BY c.name COLLATE NOCASE, c.id, m.at`)
	if err != nil {
		return nil, err
	}
	kinds := map[Kind]string{Mail: "Mail", Call: t("Anruf", "Call"), Meeting: t("Termin", "Meeting"), Note: t("Notiz", "Note"), Message: t("Nachricht", "Message"), Letter: t("Brief", "Letter"), Asked: t("Anfrage", "Enquiry")}
	dirs := map[string]string{"us": t("von uns", "from us"), "them": t("von ihnen", "from them"), "none": t("nur bei uns", "only here")}
	was := table.Sheet{Name: t("Verlauf", "History"), Head: []string{t("Firma", "Company"), t("Wann", "When"), t("Was", "What"), t("Von wem", "From whom"), t("Mit wem", "With whom"), t("Bei uns", "Our side"), t("Betreff", "Subject"), "Text"}, Rows: [][]any{}}
	for _, m := range ms {
		was.Rows = append(was.Rows, []any{m.Company, store.Parse(m.At).In(c.Config.Zone), val(kinds[Kind(m.Kind)]), val(dirs[m.Dir]), val(m.Who), val(team[m.By]), val(m.Title), val(m.Text)})
	}
	type known struct {
		Company, Person, Key, Value, Quote, At string
	}
	ks, err := store.All[known](ctx, c.DB, `SELECT c.name AS company, coalesce(p.name,'') AS person, f.key, f.value, f.quote, f.at FROM fact f JOIN company c ON c.id=f.company_id LEFT JOIN person p ON p.id=f.person_id
		WHERE f.old=0 AND f.company_id IN (`+those(ids)+`) ORDER BY c.name COLLATE NOCASE, c.id, f.id`)
	know := table.Sheet{Name: t("Was wir wissen", "What we know"), Head: []string{t("Firma", "Company"), t("Mensch", "Person"), t("Was", "What"), t("Angabe", "Value"), t("Wörtlich", "In their words"), t("Seit", "Since")}, Rows: [][]any{}}
	for _, k := range ks {
		know.Rows = append(know.Rows, []any{k.Company, val(k.Person), cleanKey(k.Key), val(k.Value), val(k.Quote), date(k.At)})
	}
	return []table.Sheet{was, know}, err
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
		s.Rows = append(s.Rows, []any{val(d.Title), val(d.Company), val(dealWord(ctx, d.Stage)), money(d.Amount), perWord(ctx, d.Amount, d.Per), date(d.CloseOn), date(d.StageAt),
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
