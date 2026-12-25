package crm

import (
	"cmp"
	"context"
	"encoding/json"
	"html"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
)

// From the rows of a list to companies with their people, and to what the
// CRM knows of them already. All of it by rules, in memory, at once: a list
// of thousands is there before one has read the first line.

// spotted is where something stands: which file, and which line of it.
type spotted struct {
	file int64
	line int
}

// firm is a company as a list says it, from one row or several.
type firm struct {
	lines    []spotted
	name     string
	guessed  bool // the name is only its domain
	domain   string
	set      map[string]string // the fields of a company the list fills, by their column
	sole     bool
	owner    string // as the list says it
	number   string
	customer string // customer, prospect, former, supplier; empty: the list does not say
	since    string
	last     string
	people   []*human
	deals    []bid
	notes    []jot
	todo     []task
	facts    []known
	loose    []no   // a no to advertising, and nobody in the row who said it
	won      bool   // they have bought before, and nothing here says so yet
	of       string // nobody is named, only the deal it was about
	pick     bool   // of an address book: the entry says that they want something from us
	asks     bool   // of an address book: a firm, and nothing says that it is a customer

	is     *entry // the company in the CRM
	how    string // by what one knows it
	fill   []string
	unsure *entry // perhaps this one
	not    *entry // a person said it is another one
	why    string
	taker  string  // the colleague who looks after them from now on
	named  bool    // the list says so by name
	book   bool    // from somebody's address book
	id     int64   // in the CRM, once they are in
	did    []int64 // what was still to be done here, and the list says it is

	byLast map[string][]*human
	byMail map[string]*human
}

// human is a person as a list says it.
type human struct {
	line                int
	name, role, lang    string
	mails               []string
	phone, mobile       string
	parts               []string
	agreedAt, agreedHow string
	no                  *no
	stands              bool // for the company itself, there is no name

	id   int64 // in the CRM
	in   int64 // the company they are with there
	fill store.Set
	more []string // addresses the CRM does not have yet
}

type no struct{ at, how string }

// bid is a deal as a list says it.
type bid struct {
	no, title, why, reason, closeOn string
	since                           string // decided on this day, or at its stage since then
	stage, far                      Stage  // far: how far it had got before it was decided
	amount                          *int64
	per                             Per
	ends, notice, terms             string // until when it runs, how long before one has to say so, and where that stands

	is      *dealThere // the one that is there already
	set     store.Set  // what the list says newer than what stands there
	claimed bool       // nobody spoke of a deal, only that they are a customer
	id      int64
}

// jot is a note, or something that was done with them.
type jot struct {
	day, text string
	due       string // the day it was to be done
	of        *human
	title, by string
	kind      Kind
	dir       string
}

// task is something still to be done.
type task struct {
	day, text, by string
	of            *human
}

// line is what was done in one go: the subject, and what was written to it.
func (j jot) line() string {
	if j.title == "" || j.text == "" {
		return j.title + j.text
	}
	return strings.TrimSuffix(j.title, ".") + ". " + j.text
}

type known struct {
	key, value, quote string
	of                *human
	old               bool
}

// entry is a company the CRM has, as far as a comparison needs it.
type entry struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Domain   string `json:"domain"`
	Website  string `json:"website"`
	Street   string `json:"street"`
	Zip      string `json:"zip"`
	City     string `json:"city"`
	Country  string `json:"country"`
	Phone    string `json:"phone"`
	Industry string `json:"industry"`
	Size     string `json:"size"`
	VAT      string `json:"vat"`
	About    string `json:"about"`
	Billing  string `json:"billing" db:"billing_mail"`
	Source   string `json:"source"`
	Fixed    string `json:"fixed"`
	Owner    string `json:"owner"`

	bare   string
	people []*someone
}

// dealThere is a deal the CRM has.
type dealThere struct {
	ID      int64  `json:"id"`
	Company int64  `json:"company" db:"company_id"`
	Title   string `json:"title"`
	Stage   string `json:"stage"`
	Amount  *int64 `json:"amount"`
	Per     string `json:"per"`
	CloseOn string `json:"closeOn" db:"close_on"`
	Reason  string `json:"reason"`
	Ends    string `json:"ends" db:"runs_until"`
	Notice  string `json:"notice"`
	Ext     string `json:"ext"`
	Was     string `json:"was" db:"ext_was"`

	taken bool // one of the list is it
}

type someone struct {
	ID       int64  `json:"id"`
	Company  int64  `json:"company" db:"company_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Phone    string `json:"phone"`
	Mobile   string `json:"mobile"`
	Lang     string `json:"lang"`
	Agreed   string `json:"agreed" db:"consent_at"`
	Objected string `json:"objected" db:"objected_at"`
	Fixed    string `json:"fixed"`
}

// left is a row that stays out, and why.
type left struct {
	why  string
	at   spotted
	said string
	bids []bid // that go with it
}

// how a list is to be read, where a person decided it.
type choices struct {
	customers bool  // whoever it does not say otherwise of has bought from us
	alone     *bool // people without a company too; nil: only not from an address book
	skip      map[spotted]bool
	take      map[spotted]bool  // of an address book: these come in too
	same      map[spotted]int64 // the company a row is about; 0: a new one
	per       PerIn             // what amounts are per where the list does not say: once, month, year or name
	ours      map[string]bool
	name      string
	lang      string
}

var (
	total    = regexp.MustCompile(`(?i)^(?:gesamt(?:summe|anzahl|ergebnis)?|summe|zwischensumme|total|grand total|sum|anzahl|ergebnis|durchschnitt|mittelwert|average|mean)\b`)
	when0    = regexp.MustCompile(`(?m)(?:^|[;|]\s*)(\d{1,2}\.\s?\d{1,2}\.\s?\d{2,4}|\d{4}-\d{2}-\d{2})\s*[:,–-]?\s+`)
	inside   = regexp.MustCompile(`\d{1,2}\.\s?\d{1,2}\.\s?\d{2,4}|\d{4}-\d{2}-\d{2}`)
	letters  = regexp.MustCompile(`\p{L}{3,}`)
	socials  = strings.Fields("facebook.com instagram.com linkedin.com xing.com google.com youtube.com ebay.de etsy.com amazon.de gelbeseiten.de jameda.de wikipedia.org linktr.ee x.com twitter.com tiktok.com")
	numbered = regexp.MustCompile(`\s*\(\d{6,}\)$`) // HubSpot: Hotel Astra (123456789)
	asked0   = regexp.MustCompile(`(?i)^(?:anfrage|angebot|interesse|inquiry|enquiry|quote|offer)\b|\b(?:nix|nichts|nicht)\s+(?:daraus\s+)?geworden|\bleider\s+(?:nein|abgesagt)|\bcame to nothing\b`)
	tagged   = regexp.MustCompile(`(?i)<(?:/?(?:p|br|div|ul|ol|li|b|i|u|strong|em|a|span|h\d)\b[^>]*)>`)
	andWord  = regexp.MustCompile(`\s(?:u\.|und|and)\s`)
	breaks   = regexp.MustCompile(`(?i)<(?:br|/p|/div|/li|/h\d)\b[^>]*>`)
)

// forWhom is whom a second line of a name speaks of: z. Hd. Frau Sommer.
var forWhom = regexp.MustCompile(`(?i)^(?:z\.?\s?h(?:d|\.\s?d)\b\.?|zu händen|attn\b\.?:?|att\b\.?:?|c/o)\s*(?:von\s+)?(\S.*)$`)

// seconds are what stands under Name 2 and Name 3, as bookkeeping has them. The company is under Name 1.
func seconds(cols []col, r table.Row) (out []string) {
	for _, is := range []Is{isFirmName, isName} {
		n := 0
		for _, c := range cols {
			if g := table.Fold(c.name); c.is == is && (strings.HasSuffix(g, "2") || strings.HasSuffix(g, "3")) {
				n++
			}
		}
		if all := r.All(string(is)); n > 0 && len(all) > 1 {
			for _, v := range all[1:] {
				out = append(out, strings.Join(strings.Fields(v), " "))
			}
			return out
		}
	}
	return nil
}

// today is the last day that is no future, as days are written.
func today() string { return time.Now().Format(time.DateOnly) }

// rows makes a company of every row. What names nobody stays out.
func rows(x *sheet, o choices) (out []*firm, leave []left) {
	kept := []col{}
	double := false
	for _, c := range x.cols {
		if c.is == isKept {
			kept = append(kept, c)
		}
		if c.is == isYesAd || c.is == isAdDay {
			f := table.Fold(c.name)
			double = double || strings.Contains(f, "doubleopt") || f == "doi"
		}
	}
	names := map[Is]string{}
	for _, c := range x.cols {
		if names[c.is] == "" {
			names[c.is] = or(c.name, colName(c.n))
		}
	}
	wideZip, past := false, history(x.cols)
	var called []string
	for _, r := range x.list.Rows[:min(len(x.list.Rows), 500)] {
		wideZip = wideZip || len(r.Text(string(isZip))) == 5
		called = append(called, r.Text(string(isFirmName)), r.Text(string(isContact)), r.Text(string(isName)))
	}
	reversed := turned(called)
	for _, r := range x.list.Rows {
		get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
		at := spotted{x.fileID, r.Line}
		out1 := func(why, said string) {
			gone := &firm{name: said, set: map[string]string{}}
			gone.bids(r, names, o, x)
			leave = append(leave, left{why: why, at: at, said: said, bids: gone.deals})
		}
		if o.skip[at] && !x.book {
			out1("asked", or(get(isFirmName), or(get(isName), get(isLast))))
			continue
		}
		f := &firm{lines: []spotted{at}, book: x.book, set: map[string]string{}}
		name, contact := numbered.ReplaceAllString(get(isFirmName), ""), r.Text(string(isContact))
		if a, b, ok := strings.Cut(name, ";"); ok && strings.TrimSpace(b) != "" { // several, HubSpot
			name = numbered.ReplaceAllString(strings.TrimSpace(a), "")
		}
		if greeted.MatchString(get(isGreeting)) && name == "" && contact == "" && get(isName) != "" {
			contact = get(isName)
		} else if n := get(isName); n != "" {
			switch {
			case get(isLast)+get(isFirst) != "": // the same once more
			case name != "" && contact == "", name == "" && x.book:
				contact = r.Text(string(isName))
			case name == "" && contact == "" && isHuman(n) && !slices.Contains([]string{"firma", "company"}, table.Fold(get(isGreeting))):
				contact = r.Text(string(isName))
			case name == "":
				name = n
			}
		}
		for _, v := range seconds(x.cols, r) {
			switch g := forWhom.FindStringSubmatch(v); {
			case contact == "" && g != nil:
				contact = g[1]
			case contact == "" && isHuman(v):
				contact = v
			case formed("x "+v) && bare("x "+v) == "x": // the rest of a long name
				name += " " + v
			default:
				f.facts = append(f.facts, known{key: said1(o.lang, "Zusatz", "Addition"), value: v, quote: v})
			}
		}
		if s := or(get(isNumber), or(name, or(contact, or(get(isLast), get(isCity))))); total.MatchString(s) && len(r.All(string(isMail))) == 0 {
			leave = append(leave, left{why: "total", at: at, said: strings.TrimSpace(s + " " + strings.TrimPrefix(name, s))})
			continue
		}
		if !strings.ContainsFunc(name, unicode.IsLetter) { // a number is nobody's name
			name = ""
		}
		if a, _, ok := strings.Cut(strings.ToLower(name), " "); ok && (a == "firma" || a == "fa." || a == "fa") {
			name = strings.TrimSpace(name[len(a):])
		}
		land := country(get(isCountry))
		f.address(r, land, wideZip)
		if f.set["country"] != "" {
			land = f.set["country"]
		}
		mails := lower(append(r.All(string(isMail)), r.All(string(isHomeMail))...))
		if len(mails) == 0 { // Renate Dietzel (r.dietzel@dietzel.example)
			mails = lower(addrIn.FindAllString(contact, -1))
		}
		mails = slices.DeleteFunc(mails, func(m string) bool { return strings.Count(m, "@") != 1 })
		// The website is theirs, unless it is a page at one of the big ones.
		site := first1(r.All(string(isWeb)))
		if h := host(site); h != "" {
			f.set["website"] = strings.TrimSuffix(site, "/")
			if !slices.Contains(socials, h) {
				f.domain = h
			}
		}
		for i, m := range mails {
			if o.ours[key(m)] {
				f.domain = "ours"
				break
			}
			if d := domain(m); d != "" && (i == 0 || f.domain == "") {
				f.domain = d // mail finds its company by this
			}
		}
		if f.domain == "ours" || o.ours[f.domain] {
			out1("us", or(name, or(contact, first1(mails))))
			continue
		}
		var people []*human
		name, contact, people = f.who(r, name, contact, reversed, len(mails) > 0 && f.domain == "")
		var tel, own []string
		for _, is := range []Is{isPhone, isFirmTel, isMobile, isHomeTel} {
			for _, p := range r.All(string(is)) {
				if p = tidy(p, land); mobile(p, land) || is == isMobile && len(own) == 0 && !landline(p, land) {
					own = append(own, p)
				} else if is == isFirmTel {
					f.set["phone"] = or(f.set["phone"], p)
				} else {
					tel = append(tel, p)
				}
			}
		}
		// Whom the row's addresses and numbers belong to.
		if len(people) == 0 && (name == "" || len(mails) > 0) {
			// Nobody is named: the address is the company's own, and somebody stands for it.
			switch {
			case name != "":
				people = []*human{{line: r.Line, name: name, stands: true}}
			case len(mails) > 0:
				people = []*human{{line: r.Line, name: byMail(mails[0]), stands: domain(mails[0]) != "" && role(mails[0])}}
			}
		}
		for i, p := range people {
			if i == 0 {
				p.mails, p.phone, p.mobile = mails, first1(tel), first1(own)
				if p.phone == "" && len(own) > 1 {
					p.phone = own[1]
				}
				if p.stands && !p.keeps() {
					p.phone, p.mobile = "", ""
				}
			}
			p.parts = nameParts(p.name)
		}
		if len(people) == 0 || people[0].stands {
			f.set["phone"] = or(f.set["phone"], or(first1(tel), first1(own)))
		} else if t := first1(tel); f.set["phone"] == "" && strings.HasSuffix(t, "-0") {
			f.set["phone"] = t
		}
		// A person alone is a customer of their own, unless their address says where they work.
		f.name = name
		if f.name == "" {
			switch {
			case len(people) == 0 && get(isOf) != "":
				f.of = get(isOf) // whose deal it was says who it was with
			case len(people) == 0 && get(isDeal) != "":
				out1("dealAlone", get(isDeal))
				continue
			case len(people) == 0:
				out1("empty", or(get(isNumber), or(get(isPhone), or(get(isCity), or(get(isSubject), cut(get(isNote), 60))))))
				continue
			case f.domain != "":
				f.name, f.guessed = f.domain, true
			default:
				f.name, f.sole = people[0].name, true
			}
		}
		if x.book && f.sole {
			people = f.fromBook(people)
		} else if o.skip[at] {
			out1("asked", f.name)
			continue
		}
		if f.sole {
			f.home(r)
		}
		f.people = people
		var one *human
		if len(people) > 0 && !people[0].stands {
			one = people[0]
		}
		f.set["industry"], f.set["size"], f.set["about"] = get(isIndustry), get(isSize), get(isAbout)
		f.set["vat"] = strings.ToUpper(strings.ReplaceAll(get(isVAT), " ", ""))
		f.set["billing_mail"], f.set["came"] = strings.ToLower(get(isBilling)), get(isSource)
		if f.number = get(isNumber); f.number != "" {
			f.facts = append(f.facts, known{key: said1(o.lang, "Kundennummer", "Customer number"), value: f.number, quote: names[isNumber] + ": " + f.number})
		}
		for _, c := range kept {
			if v := strings.TrimSpace(r.Text("keep:" + itoa(c.n))); v != "" {
				k := upper(or(c.name, colName(c.n)))
				f.facts = append(f.facts, known{key: cut(k, 60), value: cut(c.written(v, o.lang), 400), quote: cut(k+": "+v, 460), of: one})
			}
		}
		if v := get(isSole); v != "" && sideOf(v) == "" {
			f.facts = append(f.facts, known{key: names[isSole], value: v, quote: names[isSole] + ": " + v})
		}
		f.owner, f.customer = get(isOwner), kindOf(get(isStatus))
		if yes, ok := table.YesOrNo(get(isStatus)); ok {
			f.customer = map[bool]string{true: "customer", false: "prospect"}[yes]
		}
		f.since, _ = r.Day(string(isSince))
		if f.last, _ = r.Day(string(isLastDay)); f.last > today() {
			f.last = ""
		}
		if f.since != "" && f.customer == "" {
			f.customer = "customer"
		}
		if f.customer == "" && slices.ContainsFunc(f.facts, func(k known) bool { return asked0.MatchString(k.value) }) {
			f.customer = "prospect" // the list is of customers, and this one only asked
		}
		if f.customer == "supplier" {
			out1("supplier", f.name)
			continue
		}
		if past {
			f.done(r, one, names)
		} else {
			f.jots(r, one, x.about == aboutNotes)
			f.bids(r, names, o, x)
		}
		if past || x.about == aboutNotes {
			f.owner = "" // who did it, not who looks after them
		}
		f.ads(r, one, names, double, o)
		for k, v := range f.set {
			if v == "" {
				delete(f.set, k)
			}
		}
		out = append(out, f)
	}
	return out, leave
}

// who says whom a row names: the company, and the people there. A customer who buys for themselves is
// both, and is called the way one calls a person.
func (f *firm) who(r table.Row, name, contact string, reversed, big bool) (string, string, []*human) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	side := or(sideOf(get(isSole)), sideOf(get(isStatus)))
	if name == "" || contact != "" || get(isLast)+get(isFirst) != "" {
		if reversed && contact != "" {
			contact = turn(contact)
		}
		people := folk(r, contact)
		if name != "" && len(people) > 0 && side != "firm" && sameHuman(turn(name), people[0].name) && !isFirm(name) {
			f.sole, name = true, people[0].name
		} else if name != "" && len(people) == 0 && side != "firm" && (side == "private" || buysAlone(name, big)) {
			return f.who(r, name, "", reversed, big)
		}
		return name, contact, people
	}
	if g := addressed.FindStringSubmatch(name); g != nil && side != "private" && (side == "firm" || trades(g[1])) { // Gasthof zur Post, Hr. Obermeier
		return g[1], g[2], folk(r, g[2])
	}
	if side == "firm" || side == "" && !buysAlone(name, big) {
		return name, "", nil
	}
	f.sole = true
	if g := behind.FindStringSubmatch(name); g != nil {
		name = g[1]
		f.notes = append(f.notes, jot{text: g[2]})
	}
	if two := twoOf(name); two != nil {
		var people []*human
		for _, n := range two {
			people = append(people, &human{line: r.Line, name: n})
		}
		and := " & "
		if word := andWord.FindString(name); word != "" {
			and = map[bool]string{true: " and ", false: " und "}[strings.TrimSpace(word) == "and"]
		}
		if a := strings.Fields(two[0]); strings.HasSuffix(two[1], " "+a[1]) {
			return a[0] + and + two[1], "", people
		}
		return two[0] + and + two[1], "", people
	}
	if g := family.FindString(name); g != "" {
		name = "Familie " + strings.TrimSpace(name[len(g):])
		if strings.EqualFold(strings.TrimSpace(g), "family") {
			name = "Family" + name[len("Familie"):]
		}
		return name, "", []*human{{line: r.Line, name: name}}
	}
	if people := folk(r, turn(name)); len(people) > 0 {
		return people[0].name, "", people
	}
	return name, "", nil
}

// keeps says whether an address is one a company without a name in the row is reached by.
func (p *human) keeps() bool { return p.stands && len(p.mails) > 0 && domain(p.mails[0]) == "" }

// folk are the people a row names.
func folk(r table.Row, contact string) (out []*human) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	greeting, title := get(isGreeting), degrees(degree.FindString(get(isTitle)))
	if !greeted.MatchString(greeting) {
		greeting = map[string]string{"m": "Herr", "w": "Frau", "f": "Frau", "male": "Mr", "female": "Ms", "maennlich": "Herr", "weiblich": "Frau"}[table.Fold(greeting)]
	}
	add := func(said string) {
		if n, role := called(said, greeting); n != "" {
			out = append(out, &human{line: r.Line, name: n, role: or(get(isRole), role)})
		}
	}
	if last, fore := get(isLast), get(isFirst); last != "" || fore != "" {
		if strings.Contains(last, ",") || fore != "" && strings.Contains(" "+last+" ", " "+fore+" ") { // the whole name stands in one of them
			fore = ""
		}
		if degree.MatchString(fore + " " + last) {
			title = ""
		}
		add(strings.TrimSpace(title + " " + strings.Join(strings.Fields(fore+" "+get(isMiddle)+" "+last), " ")))
	} else if contact != "" {
		for i, s := range several(contact) {
			if i == 0 {
				s = title + " " + s
			}
			add(s)
		}
	}
	for _, p := range out {
		if d := get(isPart); d != "" && !strings.Contains(p.role, d) {
			p.role = strings.TrimPrefix(p.role+", "+d, ", ")
		}
		if l := strings.ToLower(get(isLang)); l != "" {
			p.lang = map[string]string{"deutsch": "de", "german": "de", "englisch": "en", "english": "en", "französisch": "fr", "french": "fr", "italienisch": "it", "italian": "it", "spanisch": "es", "spanish": "es", "niederländisch": "nl", "dutch": "nl", "polnisch": "pl", "polish": "pl"}[l]
			if p.lang == "" && len(l) >= 2 && len(l) <= 5 && (len(l) == 2 || l[2] == '-' || l[2] == '_') {
				p.lang = l[:2]
			}
		}
	}
	return out
}

func (f *firm) address(r table.Row, land string, wide bool) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	street, zip, city := get(isStreet), get(isZip), get(isCity)
	if h := get(isHouse); h != "" && street != "" && !strings.HasSuffix(street, h) {
		street += " " + h
	}
	if whole := strings.Join(r.All(string(isAddress)), ", "); whole != "" { // street and town may stand in two of them
		s, z, c, l := address(whole)
		if city == "" || zip == "" || street == "" {
			street, zip, city, land = or(street, s), or(zip, z), or(city, c), or(land, l)
		}
	}
	if zip == "" && street != "" { // all of it in the column of the street
		if s, z, c, l := address(street); z != "" {
			street, zip, city, land = s, z, or(city, c), or(land, l)
		}
	}
	if g := zipTown.FindStringSubmatch(city); g != nil { // 70173 Stuttgart in the column of the town
		zip, city, land = or(zip, g[2]), g[3], or(land, country(g[1]))
	} else if g := zipTown.FindStringSubmatch(zip); g != nil {
		zip, city, land = g[2], or(city, g[3]), or(land, country(g[1]))
	}
	if a, b, ok := strings.Cut(zip, "-"); ok && country(a) != "" { // D-70173
		zip, land = b, or(land, country(a))
	}
	if len(zip) == 4 && wide && (land == "" || land == "DE") { // a spreadsheet took it for a number
		zip = "0" + zip
	}
	f.set["street"], f.set["zip"], f.set["city"], f.set["country"] = street, zip, city, land
}

// work is what an entry of a phone says when it is about a job: Petra Lackner Treppe.
var work = regexp.MustCompile(`(?i)(?:treppe|regal|küche|kueche|fenster|t[üu]ren?\b|haust[üu]r|schrank|schränke|tisch|möbel|moebel|einbau|umbau|dach|bad\b|badezimmer|heizung|garten|zaun|carport|terrasse|parkett|boden\b|fliesen|maler|elektro|solar|reparatur|montage|baustelle|angebot|auftrag|kunde|kundin|projekt|website|webseite|logo|foto|hochzeit|umzug|versicherung|beratung|büro|buero|verwaltung|kitchen|stairs|shelf|shelves|window|door|roof|repair|customer|client|project|quote|job\b|office)`)

// fromBook reads an entry of an address book: what stands behind a name says what it is about, and
// whether it is about work. A name nobody is called by is a firm: the Hausverwaltung Reiter comes in, and
// for the Pizzeria Roma somebody has to say so.
func (f *firm) fromBook(people []*human) []*human {
	if len(people) == 0 {
		return people
	}
	p := people[0]
	ws := strings.Fields(p.name)
	i := slices.IndexFunc(ws, work.MatchString)
	if f.pick = i >= 0; i > 1 || i == 1 && isHuman(ws[0]) {
		f.notes = append(f.notes, jot{text: strings.Join(ws[i:], " "), of: p})
		f.name = strings.Join(ws[:i], " ")
		p.name, p.parts = f.name, nameParts(f.name)
	}
	if !isFirm(f.name) || isHuman(f.name) {
		return people
	}
	for i := range f.notes {
		f.notes[i].of = nil
	}
	f.sole, f.asks = false, !f.pick
	f.set["phone"] = or(f.set["phone"], or(p.phone, p.mobile))
	if len(p.mails) > 0 {
		f.facts = append(f.facts, known{key: "Mail", value: p.mails[0], quote: p.mails[0]})
	}
	return nil
}

// home fills in where somebody lives who buys for themselves.
func (f *firm) home(r table.Row) {
	for col, is := range map[string]Is{"street": isHomeSt, "zip": isHomeZip, "city": isHomeCity} {
		if f.set["street"] == "" || col != "street" {
			f.set[col] = or(f.set[col], strings.Join(strings.Fields(r.Text(string(is))), " "))
		}
	}
}

// jots are the notes of a row. One that keeps several days in a cell becomes as many.
func (f *firm) jots(r table.Row, one *human, notes bool) {
	on, _ := r.Day(string(isNoteDay))
	by := ""
	if notes {
		by = strings.Join(strings.Fields(r.Text(string(isOwner))), " ")
	}
	for _, n := range r.All(string(isNote)) {
		n = plain(n)
		if len([]rune(n)) < 2 {
			continue
		}
		at := when0.FindAllStringSubmatchIndex(n, -1)
		days := []string{}
		for _, g := range at {
			d, ok := table.WritingOf(nil, "de").Day(strings.ReplaceAll(n[g[2]:g[3]], " ", ""))
			if !ok || d > today() {
				at = nil
				break
			}
			days = append(days, d)
		}
		if len(at) == 0 {
			f.notes = append(f.notes, jot{day: on, text: n, of: one, by: by})
			continue
		}
		if s := strings.Trim(n[:at[0][0]], " \n;|"); s != "" {
			f.notes = append(f.notes, jot{day: on, text: s, of: one, by: by})
		}
		for i, g := range at {
			end := len(n)
			if i+1 < len(at) {
				end = at[i+1][0]
			}
			if s := strings.Trim(n[g[1]:end], " \n;|"); s != "" {
				f.notes = append(f.notes, jot{day: days[i], text: s, of: one, by: by})
			}
		}
	}
}

// plain is a text without the marks of a web page some programs keep their notes in.
func plain(s string) string {
	s = strings.ReplaceAll(s, "\r", "")
	if tagged.MatchString(s) {
		s = html.UnescapeString(tagged.ReplaceAllString(breaks.ReplaceAllString(s, "\n"), ""))
		s = strings.Join(slices.DeleteFunc(strings.Split(strings.ReplaceAll(s, "\u00a0", " "), "\n"), func(l string) bool { return strings.TrimSpace(l) == "" }), "\n")
	}
	return strings.TrimSpace(s)
}

// stale is for how many days something nobody ticked off still counts as to be done.
const stale = 30

// done is a row of what was done with them, or is to be done. That a call was made does not say that
// they spoke: it opens no door the law keeps shut (rule.go). A meeting is one with both.
func (f *firm) done(r table.Row, one *human, names map[Is]string) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	sort := or(get(isSort), names[isSubject]) // a file of calls says so above them: Call title
	j := jot{title: get(isSubject), of: one, by: get(isOwner), kind: cmp.Or(sortOf(sort), sortOf(get(isSubject))), dir: "us"}
	j.day, _ = r.Day(string(isNoteDay))
	j.due = j.day
	var texts []string
	for _, n := range r.All(string(isNote)) {
		if n = plain(n); n != "" && n != j.title {
			texts = append(texts, n)
		}
	}
	j.text = strings.Join(texts, "\n")
	if j.title = or(j.title, get(isSort)); j.title == "" && j.text == "" {
		return
	}
	ended, ok := doneOf(get(isDone))
	if !ok {
		ended = j.day == "" || j.day <= today()
	}
	switch {
	case !ended && j.day >= time.Now().AddDate(0, 0, -stale).Format(time.DateOnly):
		f.todo = append(f.todo, task{j.day, j.line(), j.by, one})
		return
	case !ended: // years later nobody waits for it any more
		j.kind, j.dir = Note, "none"
	case j.kind == Meeting:
		j.dir = "both"
	case j.kind == "" || j.kind == Note:
		if j.kind = Note; !strings.Contains(table.Fold(sort), "mail") {
			j.dir = "none"
		}
	}
	if j.day > today() {
		j.day = ""
	}
	f.notes = append(f.notes, j)
}

// bids is the deal a row speaks of.
func (f *firm) bids(r table.Row, names map[Is]string, o choices, x *sheet) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	cents, ok := r.Cents(string(isAmount))
	stage, outcome := get(isStage), get(isOutcome)
	if get(isDeal) == "" && !ok && stage == "" {
		return
	}
	b := bid{title: or(get(isDeal), f.name), per: perOf(get(isPer)), stage: stageOf(outcome), notice: noticeOf(get(isNotice))}
	if n := get(isDealNo); n != "" {
		b.no = or(strings.ToLower(x.from), "list") + ":" + n
	}
	if get(isPer) == "" {
		b.per = perBy(o.per, b.title)
	}
	if ok && cents > 0 {
		b.amount = &cents
	}
	day := func(is ...Is) string {
		for _, is := range is {
			if d, ok := r.Day(string(is)); ok && d <= today() {
				return d
			}
		}
		return ""
	}
	b.closeOn, _ = r.Day(string(isClose))
	b.ends, _ = r.Day(string(isEnds))
	// Open says only that it is under way; the stage says how far.
	if b.far = stageOf(stage); b.stage != Won && b.stage != Lost && b.far != "" {
		b.stage = b.far
	}
	if b.stage == "" {
		b.stage = Talking
	}
	if b.stage == Won || b.stage == Lost {
		if b.since = day(isWonDay, isClose); b.far == Won || b.far == Lost {
			b.far = ""
		}
		b.reason, b.closeOn = get(isWhyLost), ""
	} else {
		if b.far, b.since = "", day(isMoved, isLastDay, isMade); stage != "" {
			b.why = names[isStage] + ": " + stage
		}
	}
	if b.ends == "" {
		b.notice = "" // before no end there is nothing to be in time for
	} else {
		b.terms = names[isEnds] + ": " + r.Text(string(isEnds))
	}
	f.deals = append(f.deals, b)
}

// perBy is what an amount is per where the list does not say it.
func perBy(per PerIn, title string) Per {
	if per == perName {
		return map[bool]Per{true: Yearly, false: Once}[recurs.MatchString(title)]
	}
	return Per(or(string(per), string(Once)))
}

// ads reads what a row says about advertising. A no is kept as one, whoever wrote it down and
// however: not to respect it is what costs. A yes counts only with when and how it was given: whoever
// relies on a consent has to prove it (Art. 7 (1) GDPR, § 7 (2) UWG), so one without is kept as a
// remark and nothing more.
func (f *firm) ads(r table.Row, one *human, names map[Is]string, double bool, o choices) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	var says *no
	from := func(is Is, v string) string { return names[is] + ": " + v + ", " + o.name }
	if v := get(isNoAd); v != "" {
		if yes, ok := table.YesOrNo(v); yes || !ok {
			says = &no{how: from(isNoAd, v)}
			if d, ok := table.WritingOf(nil, o.lang).Day(v); ok {
				says.at = d
			}
		}
	}
	if v := get(isMayAd); v != "" && says == nil {
		if yes, ok := table.YesOrNo(v); ok && !yes || against(v) {
			says = &no{how: from(isMayAd, v)}
		}
	}
	yes := get(isYesAd)
	if says == nil && against(yes) {
		says = &no{how: from(isYesAd, yes)}
	}
	// Whoever wrote it down did not ask which column is the right one for it.
	for _, v := range r.Cells() {
		if s := strings.TrimSpace(objects.FindString(plain(v))); s != "" && says == nil {
			says = &no{how: "„" + cut(s, 200) + "“, " + o.name}
			for _, n := range f.notes {
				if strings.Contains(n.text, s) {
					says.at = n.day
				}
			}
		}
	}
	if says != nil {
		if one != nil {
			one.no = says
		} else {
			f.loose = append(f.loose, *says)
		}
		return
	}
	is := isYesAd
	if yes == "" {
		is, yes = isMayAd, get(isMayAd)
	}
	on, _ := r.Day(string(isAdDay))
	how := get(isAdHow)
	if on == "" { // ja, Messe Stuttgart, 12.3.2025
		if d := inside.FindString(yes); d != "" {
			on, _ = table.WritingOf(nil, "de").Day(strings.ReplaceAll(d, " ", ""))
			if rest := strings.Trim(regexp.MustCompile(`(?i)^(?:ja|yes)\b`).ReplaceAllString(strings.TrimSpace(strings.Replace(yes, d, "", 1)), ""), " ,;:()-"); letters.MatchString(rest) {
				how = or(how, rest)
			}
		}
	}
	if how == "" && double {
		how = "Double-Opt-in"
	}
	if yes == "" && on == "" {
		return
	}
	if one != nil && on != "" && on <= time.Now().Format(time.DateOnly) && how != "" && (yes == "" || agrees(yes) || inside.MatchString(yes)) {
		one.agreedAt, one.agreedHow = on, how+", "+o.name
		return
	}
	if v := strings.TrimSpace(yes + " " + on); v != "" && (yes == "" || agrees(yes)) { // that somebody did not agree is no news
		f.facts = append(f.facts, known{key: or(names[is], names[isAdDay]), value: v, quote: or(names[is], names[isAdDay]) + ": " + v, of: one})
	}
}

// gather puts the rows about one company together. Numbers decide first, then the domain, then the
// name. A row that names only a deal belongs to whom that deal was with.
func gather(in []*firm) (out []*firm, leave []left) {
	deal := map[string]*firm{}
	number, dom, name := map[string]*firm{}, map[string]*firm{}, map[string][]*firm{}
	self := map[string][]*firm{} // people who stand for themselves
	mails := map[string]*firm{}
	for _, r := range in {
		if r.of != "" {
			if g := deal[table.Fold(r.of)]; g != nil {
				g.take(r)
				g.lines = append(g.lines, r.lines...)
			} else {
				leave = append(leave, left{why: "nobody", at: r.lines[0], said: r.of})
			}
			continue
		}
		k := bare(r.name)
		var g *firm
		if r.number != "" {
			g = number[r.number]
		}
		if g == nil && !r.guessed && !r.sole {
			for _, x := range name[k] {
				if x.fits(r) {
					g = x
					break
				}
			}
		}
		if g == nil && r.domain != "" {
			if x := dom[r.domain]; x != nil && (r.guessed || x.guessed || related(x.name, r.name) && x.oneHouse(r)) {
				g = x
			} else if x != nil {
				r.domain = "" // two houses share it, as branches and towns do: the first one keeps it
			}
		}
		if g == nil && r.sole {
			for _, m := range r.mails() {
				g = or1(g, mails[m])
			}
			for _, x := range self[k] {
				if g == nil && near(x.set["zip"], x.set["city"], r.set["zip"], r.set["city"]) && !apart(x.where(), r.where()) {
					g = x
				}
			}
		}
		if g == nil {
			g = r
			g.byLast, g.byMail = map[string][]*human{}, map[string]*human{}
			people := g.people
			g.people = nil
			for _, p := range people {
				g.meet(p)
			}
			out = append(out, g)
		} else {
			if !g.take(r) {
				leave = append(leave, left{why: "double", at: r.lines[0], said: r.name})
			}
			g.lines = append(g.lines, r.lines...)
		}
		if g.number != "" {
			number[g.number] = g
		}
		if g.domain != "" && dom[g.domain] == nil {
			dom[g.domain] = g
		}
		for _, d := range r.deals {
			deal[table.Fold(d.title)] = or1(deal[table.Fold(d.title)], g)
		}
		if k = bare(g.name); g.sole {
			if !slices.Contains(self[k], g) {
				self[k] = append(self[k], g)
			}
		} else if !g.guessed && !slices.Contains(name[k], g) {
			name[k] = append(name[k], g)
		}
		for _, m := range r.mails() {
			mails[m] = or1(mails[m], g)
		}
	}
	// One address reaches one person: the first to have it.
	had := map[string]bool{}
	for _, f := range out {
		for _, p := range f.people {
			p.mails = slices.DeleteFunc(p.mails, func(m string) bool {
				if had[m] {
					return true
				}
				had[m] = true
				return false
			})
		}
		f.finish()
	}
	return out, leave
}

func (f *firm) mails() (out []string) {
	for _, p := range f.people {
		out = append(out, p.mails...)
	}
	return out
}

// fits says whether a row with the same name means the same company.
func (f *firm) fits(r *firm) bool {
	switch {
	case f.domain != "" && f.domain == r.domain:
		return true
	case f.number != "" && r.number != "":
		return false // the list itself keeps them apart
	case formed(f.name) && table.Fold(f.name) == table.Fold(r.name):
		return true
	}
	return near(f.set["zip"], f.set["city"], r.set["zip"], r.set["city"]) && !apart(f.where(), r.where())
}

// oneHouse says whether nothing speaks against two with one website being the same: neither their numbers nor where they are.
func (f *firm) oneHouse(r *firm) bool {
	return (f.number == "" || r.number == "" || f.number == r.number) && near(f.set["zip"], f.set["city"], r.set["zip"], r.set["city"]) && !apart(f.where(), r.where())
}

// where is what keeps two of the same name apart.
func (f *firm) where() [2]string {
	tel := f.set["phone"]
	for _, p := range f.people {
		tel = or(tel, or(p.phone, p.mobile))
	}
	return [2]string{f.set["street"], dial(tel, f.set["country"])}
}

// apart says whether street and phone speak against two of the same name being one: Müller in one
// street is not Müller in the next, unless they have the same phone.
func apart(a, b [2]string) bool {
	return a[0] != "" && b[0] != "" && house(a[0]) != house(b[0]) && (a[1] == "" || a[1] != b[1])
}

// near says whether two addresses may be one: nothing speaks against it.
func near(zip, city, zip2, city2 string) bool {
	if city != "" && city2 != "" {
		a, b := table.Fold(city), table.Fold(city2)
		return strings.HasPrefix(a, b) || strings.HasPrefix(b, a)
	}
	return zip == "" || zip2 == "" || zip == zip2
}

// related says whether two names may be one company's: Astra is in Hotel Astra Betriebs GmbH.
func related(a, b string) bool {
	x, y := bare(a), bare(b)
	if x == "" || y == "" {
		return false
	}
	if x == y || len(x) > 3 && strings.Contains(y, x) || len(y) > 3 && strings.Contains(x, y) {
		return true
	}
	n := 0
	ws, vs := tokens(a), tokens(b)
	for _, w := range ws {
		if len(w) > 3 && !slices.Contains(legal, w) && !slices.Contains(trade, w) && slices.Contains(vs, w) {
			n++
		}
	}
	return n > 0 && n*2 >= min(len(ws), len(vs))-1
}

// take adds what another row says. It answers whether that was anything new.
func (f *firm) take(r *firm) (news bool) {
	if f.guessed && !r.guessed {
		f.name, f.guessed, news = r.name, false, true
	}
	if f.domain == "" && r.domain != "" {
		f.domain, news = r.domain, true
	}
	f.book, f.pick, f.asks = f.book && r.book, f.pick || r.pick, f.asks && r.asks
	for k, v := range r.set {
		if f.set[k] == "" {
			f.set[k], news = v, true
		}
	}
	for _, x := range []struct{ to, from *string }{{&f.owner, &r.owner}, {&f.number, &r.number}, {&f.customer, &r.customer}, {&f.since, &r.since}} {
		if *x.to == "" && *x.from != "" {
			*x.to, news = *x.from, true
		}
	}
	if r.last > f.last {
		f.last, news = r.last, true
	}
	is := map[*human]*human{}
	for _, p := range r.people {
		q, fresh := f.meet(p)
		is[p], news = q, news || fresh
	}
	for _, n := range r.notes {
		if !slices.ContainsFunc(f.notes, func(o jot) bool { return o.text == n.text && o.day == n.day && o.title == n.title }) {
			n.of = is[n.of]
			f.notes, news = append(f.notes, n), true
		}
	}
	for _, d := range r.todo {
		d.of = is[d.of]
		f.todo, news = append(f.todo, d), true
	}
	for _, k := range r.facts {
		same := func(o known) bool { return strings.EqualFold(o.key, k.key) && strings.EqualFold(o.value, k.value) }
		if !slices.ContainsFunc(f.facts, same) {
			k.of = is[k.of]
			f.facts, news = append(f.facts, k), true
		}
	}
	for _, d := range r.deals {
		same := func(o bid) bool { // two of the same name are two, unless everything about them is the same
			if o.no != "" && d.no != "" {
				return o.no == d.no
			}
			return table.Fold(o.title) == table.Fold(d.title) && o.stage == d.stage && o.since == d.since && o.closeOn == d.closeOn && (o.amount == nil) == (d.amount == nil) && (o.amount == nil || *o.amount == *d.amount)
		}
		if !slices.ContainsFunc(f.deals, same) {
			f.deals, news = append(f.deals, d), true
		}
	}
	if len(r.loose) > 0 {
		f.loose, news = append(f.loose, r.loose...), true
	}
	return news
}

// meet adds a person, or what a row knows more about one who is there.
func (f *firm) meet(p *human) (is *human, news bool) {
	last := ""
	if len(p.parts) > 0 {
		last = p.parts[len(p.parts)-1]
	}
	var q *human
	for _, m := range p.mails {
		if x := f.byMail[m]; x != nil && (x.stands || p.stands || sameHuman(x.name, p.name)) {
			q = x
		}
	}
	if q == nil && !p.stands {
		for _, x := range f.byLast[last] {
			if sameParts(x.parts, p.parts) && (len(x.mails) == 0 || len(p.mails) == 0 || x.mails[0] == p.mails[0] || len(x.parts) > 1 && len(p.parts) > 1) {
				q = x
				break
			}
		}
	}
	if q == nil {
		f.people = append(f.people, p)
		f.byLast[last] = append(f.byLast[last], p)
		q, news = p, true
	} else {
		if q.stands && !p.stands || len(p.parts) > len(q.parts) {
			q.name, q.parts, q.stands, news = p.name, p.parts, false, true
		}
		for _, x := range []struct{ to, from *string }{{&q.role, &p.role}, {&q.lang, &p.lang}, {&q.phone, &p.phone}, {&q.mobile, &p.mobile}} {
			if *x.to == "" && *x.from != "" {
				*x.to, news = *x.from, true
			}
		}
		for _, m := range p.mails {
			if !slices.Contains(q.mails, m) {
				q.mails, news = append(q.mails, m), true
			}
		}
		if q.no == nil && p.no != nil {
			q.no, news = p.no, true
		}
		if q.agreedAt == "" && p.agreedAt != "" {
			q.agreedAt, q.agreedHow, news = p.agreedAt, p.agreedHow, true
		}
	}
	for _, m := range q.mails {
		if f.byMail[m] == nil {
			f.byMail[m] = q
		}
	}
	return q, news
}

func sameParts(x, y []string) bool {
	if len(x) == 0 || len(y) == 0 || x[len(x)-1] != y[len(y)-1] {
		return false
	}
	return len(x) == 1 || len(y) == 1 || x[0] == y[0] || (len(x[0]) == 1 || len(y[0]) == 1) && x[0][0] == y[0][0]
}

// finish settles what only all rows together say.
func (f *firm) finish() {
	// Whoever was called or met has heard from us, whatever stage the list gives them.
	heard := slices.ContainsFunc(f.notes, func(n jot) bool { return n.dir == "us" || n.dir == "both" })
	for i := range f.deals {
		if d := &f.deals[i]; d.stage == Found && heard {
			d.stage = Contacted
		}
	}
	// The number that several of them share is the one at the front desk.
	n := map[string]int{}
	for _, p := range f.people {
		if n[p.phone]++; p.phone != "" && n[p.phone] == 2 && f.set["phone"] == "" {
			f.set["phone"] = p.phone
		}
	}
	// A no without a name holds for everyone there. Where there is nobody, it needs someone to hold for.
	for _, x := range f.loose {
		if len(f.people) == 0 {
			f.people = append(f.people, &human{line: f.lines[0].line, name: f.name, stands: true})
		}
		for _, p := range f.people {
			if p.no == nil {
				p.no = &x
			}
		}
	}
	for _, p := range f.people {
		if p.no != nil {
			p.agreedAt, p.agreedHow = "", ""
		}
	}
}

// compare finds out which of them the CRM has, what of the list is new there, and where nobody can be sure.
func (c *CRM) compare(ctx context.Context, all []*firm, o choices) error {
	had, err := store.All[entry](ctx, c.DB, `SELECT id, name, domain, website, street, zip, city, country, phone, industry, size, vat, about, billing_mail, source, fixed, owner FROM company`)
	if err != nil {
		return err
	}
	who, err := store.All[someone](ctx, c.DB, `SELECT id, coalesce(company_id,0) AS company_id, name, role, phone, mobile, lang, consent_at, objected_at, fixed FROM person ORDER BY id`)
	if err != nil {
		return err
	}
	type pair struct {
		ID int64  `json:"id"`
		K  string `json:"k"`
		V  string `json:"v"`
	}
	id, person, mail := map[int64]*entry{}, map[int64]*someone{}, map[string]int64{}
	dom, vat, phone, name, start := map[string]*entry{}, map[string]*entry{}, map[string]*entry{}, map[string][]*entry{}, map[string][]*entry{}
	for i := range had {
		e := &had[i]
		e.bare = bare(e.Name)
		id[e.ID] = e
		name[e.bare] = append(name[e.bare], e)
		if e.Domain != "" {
			dom[e.Domain] = e
		}
		if e.VAT != "" {
			vat[e.VAT] = e
		}
		if d := dial(e.Phone, e.Country); d != "" {
			phone[d] = e
		}
		if w := opening(e.Name); w != "" && e.City != "" {
			start[w+table.Fold(e.City)] = append(start[w+table.Fold(e.City)], e)
		}
	}
	for i := range who {
		p := &who[i]
		person[p.ID] = p
		if e := id[p.Company]; e != nil {
			e.people = append(e.people, p)
		}
	}
	get := func(q string, f func(x pair)) {
		if err == nil {
			var xs []pair
			xs, err = store.All[pair](ctx, c.DB, q)
			for _, x := range xs {
				f(x)
			}
		}
	}
	number, facts, texts, todo := map[string]*entry{}, map[string]string{}, map[string]bool{}, map[string]pair{}
	won, deals, byNo := map[int64]bool{}, map[string][]*dealThere{}, map[string]*dealThere{}
	get(`SELECT company_id AS id, domain AS k, '' AS v FROM alias`, func(x pair) { dom[x.K] = or1(dom[x.K], id[x.ID]) })
	get(`SELECT person_id AS id, mail AS k, '' AS v FROM address`, func(x pair) { mail[x.K] = x.ID })
	get(`SELECT company_id AS id, key AS k, value AS v FROM fact WHERE old=0`, func(x pair) {
		facts[ref("company", x.ID)+strings.ToLower(x.K)] = x.V
		if x.K == "Kundennummer" || x.K == "Customer number" {
			number[x.V] = id[x.ID]
		}
	})
	get(`SELECT company_id AS id, source AS k, '' AS v FROM moment WHERE company_id IS NOT NULL AND (source LIKE 'list:%' OR source LIKE 'card:%')`, func(x pair) {
		if p := strings.Split(x.K, ":"); len(p) == 4 {
			texts[ref("company", x.ID)+p[2]] = true
		}
	})
	// What stands on a day as still to be done has its company and its words; which one it is, its number.
	get(`SELECT id, 'company/'||company_id||due||text AS k, state AS v FROM promise WHERE moment_id IS NULL`, func(x pair) { todo[x.K] = x })
	if err != nil {
		return err
	}
	there, err := store.All[dealThere](ctx, c.DB, `SELECT id, company_id, title, stage, amount, per, close_on, reason, runs_until, notice, ext, ext_was FROM deal ORDER BY id`)
	if err != nil {
		return err
	}
	for i := range there {
		d := &there[i]
		k := ref("company", d.Company) + table.Fold(d.Title)
		deals[k] = append(deals[k], d)
		won[d.Company] = won[d.Company] || d.Stage == string(Won)
		if d.Ext != "" {
			byNo[d.Ext] = d
		}
	}
	for _, f := range all {
		find := func(e *entry, how string) {
			if e != nil && f.is == nil {
				f.is, f.how = e, how
			}
		}
		chosen, decided := int64(0), false
		for _, l := range f.lines {
			if x, ok := o.same[l]; ok {
				chosen, decided = x, true
			}
		}
		if chosen != 0 {
			find(id[chosen], "said")
		} else {
			b := bare(f.name)
			if f.number != "" {
				find(number[f.number], "number")
			}
			for _, d := range f.deals {
				if x := byNo[d.no]; x != nil && !strings.HasPrefix(d.no, "list:") {
					find(id[x.Company], "deal") // whatever they are called here by now
				}
			}
			if f.set["vat"] != "" {
				find(vat[f.set["vat"]], "vat")
			}
			if e := dom[f.domain]; f.domain != "" && e != nil && (f.guessed || f.sole || near(f.set["zip"], f.set["city"], e.Zip, e.City) && !apart(f.where(), [2]string{e.Street, dial(e.Phone, e.Country)})) {
				find(e, "domain")
			}
			for _, p := range f.people {
				for _, m := range p.mails {
					if x := person[mail[m]]; x != nil && f.is == nil {
						if e := id[x.Company]; e != nil && (f.guessed || f.sole || related(e.Name, f.name)) {
							find(e, "mail")
						}
					}
				}
			}
			tel := dial(f.set["phone"], f.set["country"])
			if !f.guessed && f.is == nil {
				for _, e := range name[b] {
					if near(f.set["zip"], f.set["city"], e.Zip, e.City) && (e.Domain == "" || f.domain == "" || e.Domain == f.domain || formed(f.name) && formed(e.Name)) {
						find(e, "name")
					} else if f.unsure == nil {
						f.unsure, f.why = e, "name"
					}
				}
			}
			if e := phone[tel]; f.is == nil && tel != "" && e != nil {
				if related(e.Name, f.name) {
					find(e, "phone")
				} else {
					f.unsure, f.why = e, "phone"
				}
			}
			if f.is == nil && f.unsure == nil && f.set["city"] != "" {
				for _, e := range start[opening(f.name)+table.Fold(f.set["city"])] {
					if related(e.Name, f.name) && (e.Domain == "" || f.domain == "") {
						f.unsure, f.why = e, "city"
					}
				}
			}
		}
		if decided && chosen == 0 {
			f.not, f.is, f.unsure = or1(f.is, f.unsure), nil, nil
		}
		e := f.is
		for _, p := range f.people {
			p.more = p.mails
			for _, m := range p.mails {
				if x := person[mail[m]]; x != nil && p.id == 0 && (p.stands || e == nil || x.Company == e.ID || sameHuman(x.Name, p.name)) {
					p.knows(x)
				}
			}
			if e != nil && p.id == 0 && !p.stands {
				for _, x := range e.people {
					if sameHuman(x.Name, p.name) {
						p.knows(x)
						break
					}
				}
			}
			p.more = slices.DeleteFunc(slices.Clone(p.mails), func(m string) bool { return mail[m] != 0 })
		}
		f.won = o.customer(f) && (e == nil || !won[e.ID]) && !slices.ContainsFunc(f.deals, func(d bid) bool { return d.stage == Won })
		if e == nil {
			continue
		}
		f.unsure = nil
		// Only what is missing, and nothing a person has cleared on purpose.
		for k, has := range map[string]string{"website": e.Website, "street": e.Street, "zip": e.Zip, "city": e.City, "country": e.Country, "phone": e.Phone, "industry": e.Industry, "size": e.Size, "vat": e.VAT, "about": e.About, "billing_mail": e.Billing} {
			if has == "" && f.set[k] != "" && !strings.Contains(e.Fixed, `"`+k+`"`) && !(k == "zip" && e.City != "" || (k == "street" || k == "zip" || k == "country") && !near(f.set["zip"], f.set["city"], e.Zip, e.City)) {
				f.fill = append(f.fill, k)
			}
		}
		if e.Domain == "" && f.domain != "" && dom[f.domain] == nil && !strings.Contains(e.Fixed, `"domain"`) {
			f.fill = append(f.fill, "domain")
			dom[f.domain] = e
		}
		slices.Sort(f.fill)
		at := ref("company", e.ID)
		for i := range f.facts {
			_, had := facts[at+strings.ToLower(f.facts[i].key)]
			f.facts[i].old = had
		}
		f.dealsHere(at, byNo, deals)
		f.did = nil
		for _, n := range f.notes {
			if x := todo[at+n.due+n.line()]; n.kind != "" && x.V == string(Open) {
				f.did = append(f.did, x.ID)
			}
		}
		f.notes = slices.DeleteFunc(f.notes, func(n jot) bool { return texts[at+n.mark()] })
		f.todo = slices.DeleteFunc(f.todo, func(t task) bool { return todo[at+t.day+t.text].ID != 0 })
	}
	return nil
}

// mark is by what one knows a note again.
func (j jot) mark() string { return mark(j.day + j.title + j.text) }

// dealsHere finds the deals of a list among those of the company: by their number in the program they
// come from, or else by their name, as many as there are of it.
func (f *firm) dealsHere(at string, byNo map[string]*dealThere, all map[string][]*dealThere) {
	n := map[string]int{}
	for _, d := range f.deals {
		n[table.Fold(d.title)]++
	}
	for i := range f.deals {
		d := &f.deals[i]
		d.is, d.set = nil, nil
		sure := true
		x := byNo[d.no]
		if x != nil && strings.HasPrefix(d.no, "list:") && x.Company != f.is.ID {
			x = nil // a number of their own making is one only at one customer
		}
		if k := table.Fold(d.title); x == nil {
			same := all[at+k]
			sure = n[k] == 1 && len(same) == 1
			for _, y := range same {
				if x == nil && !y.taken && (y.Ext == "" || d.no == "") {
					x = y
				}
			}
		}
		if x != nil {
			x.taken = true
			d.is, d.id = x, x.ID
			if d.set = d.newer(x); !sure {
				d.set = nil
			}
		}
	}
}

// says is a deal in the columns a newer list may change.
func (b bid) says() map[string]string {
	amount := ""
	if b.amount != nil {
		amount = itoa(int(*b.amount))
	}
	return map[string]string{"title": b.title, "stage": string(b.stage), "amount": amount, "per": string(b.per), "close_on": b.closeOn, "reason": b.reason, "runs_until": b.ends, "notice": b.notice}
}

// newer is what a list says that it did not say the last time, where nobody has changed it here since.
func (b bid) newer(x *dealThere) store.Set {
	was, set, said := map[string]string{}, store.Set{}, b.says()
	if json.Unmarshal([]byte(x.Was), &was) != nil {
		set["ext"], set["ext_was"] = b.no, js(said) // from today on one knows
		return set
	}
	is := bid{title: x.Title, stage: Stage(x.Stage), amount: x.Amount, per: Per(x.Per), closeOn: x.CloseOn, reason: x.Reason, ends: x.Ends, notice: x.Notice}.says()
	for k, v := range said {
		if v != was[k] && is[k] == was[k] && v != is[k] {
			if set[k] = v; k == "amount" {
				set[k] = b.amount
			}
		}
	}
	if said["stage"] != is["stage"] && set["stage"] == nil { // it stands elsewhere here, and so do its days
		delete(set, "close_on")
		delete(set, "reason")
	}
	if set["stage"] != nil {
		if set["stage_at"], set["why"] = "", b.why; b.since != "" {
			set["stage_at"] = noon(b.since)
		}
	}
	if set["runs_until"] != nil {
		set["terms_quote"], set["terms_moment"] = b.terms, nil
	}
	if len(set) > 0 || js(said) != x.Was {
		set["ext_was"] = js(said)
	}
	return set
}

// moved says whether a deal that is here has gone on in the list.
func (b bid) moved() bool {
	for k := range b.set {
		if k != "ext" && k != "ext_was" {
			return true
		}
	}
	return false
}

// knows links a person of the list with the one in the CRM, and works out what is missing there.
func (p *human) knows(x *someone) {
	p.id, p.in, p.fill = x.ID, x.Company, store.Set{}
	for col, v := range map[string][2]string{"role": {x.Role, p.role}, "phone": {x.Phone, p.phone}, "mobile": {x.Mobile, p.mobile}, "lang": {x.Lang, p.lang}} {
		if v[0] == "" && v[1] != "" && !strings.Contains(x.Fixed, `"`+col+`"`) && !(col == "mobile" && dial(x.Phone, "") == dial(p.mobile, "")) {
			p.fill[col] = v[1]
		}
	}
	if len(nameParts(x.Name)) < 2 && len(p.parts) > 1 && !p.stands && !strings.Contains(x.Fixed, `"name"`) {
		p.fill["name"] = p.name // Frau Sommer has a first name now
	}
	switch {
	case p.no != nil && x.Objected == "":
		p.fill["objected_at"], p.fill["consent_how"], p.fill["consent_at"] = noon(p.no.at), p.no.how, ""
	case p.agreedAt != "" && x.Agreed == "" && x.Objected == "":
		p.fill["consent_at"], p.fill["consent_how"] = noon(p.agreedAt), p.agreedHow
	}
}

// noon is a day as a time; without one it is now.
func noon(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return store.Now()
	}
	return store.Time(t.Add(12 * time.Hour))
}

// opening is the first word of a name that says something.
func opening(name string) string {
	for _, w := range tokens(name) {
		if len(w) > 3 && !slices.Contains(trade, w) && !slices.Contains(legal, w) {
			return w
		}
	}
	return ""
}

func or1[T any](a, b *T) *T {
	if a != nil {
		return a
	}
	return b
}

func first1(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

func lower(s []string) []string {
	for i := range s {
		s[i] = strings.ToLower(s[i])
	}
	return s
}

// byMail is a name for somebody of whom one has only the address: miriam.sommer@ is Miriam Sommer.
func byMail(m string) string {
	l, _, _ := strings.Cut(m, "@")
	ws := strings.FieldsFunc(l, func(r rune) bool { return r == '.' || r == '_' || r == '-' })
	if len(ws) == 2 && len(ws[0]) > 1 && len(ws[1]) > 1 && !strings.ContainsAny(l, "0123456789") {
		return proper(ws[0]) + " " + proper(ws[1])
	}
	return m
}

func said1(lang, de, en string) string {
	if lang == "de" {
		return de
	}
	return en
}

// colName is what a spreadsheet calls a column without a name.
func colName(n int) string {
	s := ""
	for n++; n > 0; n = (n - 1) / 26 {
		s = string(rune('A'+(n-1)%26)) + s
	}
	return s
}

// coded says whether a list names a colleague by letters alone, such as JK. That may be somebody else.
func coded(team []who.Person, said string) bool {
	f := table.Fold(said)
	return len(f) == 2 && colleague(team, said) != "" && !slices.ContainsFunc(team, func(p who.Person) bool {
		return slices.ContainsFunc(append(strings.Fields(p.Name), p.Username), func(w string) bool { return table.Fold(w) == f })
	})
}

// colleague finds who of us a list means: by name, first or last name, initials or address.
func colleague(team []who.Person, said string) string {
	f := table.Fold(said)
	if f == "" {
		return ""
	}
	by := map[string][]string{}
	for _, p := range team {
		ws := strings.Fields(p.Name)
		ways := []string{table.Fold(p.Name), table.Fold(p.Email), table.Fold(p.Username)}
		if len(ws) > 1 && table.Fold(ws[0]) != "" && table.Fold(ws[len(ws)-1]) != "" {
			a, z := table.Fold(ws[0]), table.Fold(ws[len(ws)-1])
			ways = append(ways, a, z, z+a, a[:1]+z, a[:1]+z[:1], a+z[:1])
		}
		slices.Sort(ways)
		for _, w := range slices.Compact(ways) {
			by[w] = append(by[w], p.Sub)
		}
	}
	if g := by[table.Fold(greeted.ReplaceAllString(said, ""))]; len(g) == 1 {
		return g[0]
	}
	return ""
}
