package crm

import (
	"context"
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

// firm is a company as a list says it, from one row or several.
type firm struct {
	lines    []int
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
	facts    []known
	loose    []no // a no to advertising, and nobody in the row who said it
	won      bool // they have bought before, and nothing here says so yet

	is     *entry // the company in the CRM
	how    string // by what one knows it
	fill   []string
	unsure *entry // perhaps this one
	not    *entry // a person said it is another one
	why    string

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
type bid struct {
	title, why, closeOn, since string
	stage                      Stage
	amount                     *int64
	per                        Per
	old                        bool // it is there already
}
type jot struct {
	day, text string
	of        *human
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
	line int
	said string
}

// how a list is to be read, where a person decided it.
type choices struct {
	customers bool // whoever it does not say otherwise of has bought from us
	alone     bool // people without a company too
	book      bool // an address book: a name alone is a person's
	skip      map[int]bool
	same      map[int]int64 // the company a row is about; 0: a new one
	ours      map[string]bool
	name      string
	lang      string
}

var (
	total    = regexp.MustCompile(`(?i)^(?:gesamt(?:summe|anzahl|ergebnis)?|summe|zwischensumme|total|grand total|sum|anzahl|ergebnis)\b`)
	when0    = regexp.MustCompile(`(?m)(?:^|[;|]\s*)(\d{1,2}\.\s?\d{1,2}\.\s?\d{2,4}|\d{4}-\d{2}-\d{2})\s*[:,–-]?\s+`)
	inside   = regexp.MustCompile(`\d{1,2}\.\s?\d{1,2}\.\s?\d{2,4}|\d{4}-\d{2}-\d{2}`)
	letters  = regexp.MustCompile(`\p{L}{3,}`)
	socials  = strings.Fields("facebook.com instagram.com linkedin.com xing.com google.com youtube.com ebay.de etsy.com amazon.de gelbeseiten.de jameda.de wikipedia.org linktr.ee x.com twitter.com tiktok.com")
	numbered = regexp.MustCompile(`\s*\(\d{6,}\)$`) // HubSpot: Hotel Astra (123456789)
)

// rows makes a company of every row. What names nobody stays out.
func rows(l table.List, cols []col, o choices) (out []*firm, leave []left) {
	kept := []col{}
	double := false
	for _, c := range cols {
		if c.is == isKept {
			kept = append(kept, c)
		}
		if c.is == isYesAd || c.is == isAdDay {
			f := table.Fold(c.name)
			double = double || strings.Contains(f, "doubleopt") || f == "doi"
		}
	}
	names := map[Is]string{}
	for _, c := range cols {
		if names[c.is] == "" {
			names[c.is] = or(c.name, colName(c.n))
		}
	}
	wideZip := false
	for _, r := range l.Rows[:min(len(l.Rows), 500)] {
		wideZip = wideZip || len(r.Text(string(isZip))) == 5
	}
	for _, r := range l.Rows {
		get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
		if o.skip[r.Line] {
			leave = append(leave, left{"asked", r.Line, or(get(isFirmName), or(get(isName), get(isLast)))})
			continue
		}
		f := &firm{lines: []int{r.Line}, set: map[string]string{}}
		name, contact := numbered.ReplaceAllString(get(isFirmName), ""), r.Text(string(isContact))
		if a, b, ok := strings.Cut(name, ";"); ok && strings.TrimSpace(b) != "" { // several, HubSpot
			name = numbered.ReplaceAllString(strings.TrimSpace(a), "")
		}
		if greeted.MatchString(get(isGreeting)) && name == "" && contact == "" && get(isName) != "" {
			contact = get(isName)
		} else if n := get(isName); n != "" {
			switch {
			case get(isLast)+get(isFirst) != "": // the same once more
			case name != "" && contact == "", name == "" && o.book:
				contact = r.Text(string(isName))
			case name == "" && contact == "" && isHuman(n) && !slices.Contains([]string{"firma", "company"}, table.Fold(get(isGreeting))):
				contact = r.Text(string(isName))
			case name == "":
				name = n
			}
		}
		if s := or(get(isNumber), or(name, or(contact, or(get(isLast), get(isCity))))); total.MatchString(s) && len(r.All(string(isMail))) == 0 {
			leave = append(leave, left{"total", r.Line, strings.TrimSpace(s + " " + name)})
			continue
		}
		if !strings.ContainsFunc(name, unicode.IsLetter) { // a number is nobody's name
			name = ""
		}
		if a, _, ok := strings.Cut(strings.ToLower(name), " "); ok && (a == "firma" || a == "fa." || a == "fa") {
			name = strings.TrimSpace(name[len(a):])
		}
		land := country(get(isCountry))
		people := folk(r, contact, land)
		f.address(r, land, wideZip)
		if f.set["country"] != "" {
			land = f.set["country"]
		}
		mails := lower(append(r.All(string(isMail)), r.All(string(isHomeMail))...))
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
			leave = append(leave, left{"us", r.Line, or(name, or(contact, first1(mails)))})
			continue
		}
		var tel, own []string
		for _, is := range []Is{isPhone, isFirmTel, isMobile, isHomeTel} {
			for _, p := range r.All(string(is)) {
				if p = tidy(p, land); mobile(p, land) || is == isMobile && len(own) == 0 {
					own = append(own, p)
				} else if is == isFirmTel {
					f.set["phone"] = or(f.set["phone"], p)
				} else {
					tel = append(tel, p)
				}
			}
		}
		// Whom the row's addresses and numbers belong to.
		if len(people) == 0 && (name == "" || len(mails) > 0 && domain(mails[0]) == "") {
			// Nobody is named. At a big provider the address itself is all one knows them by.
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
			if len(people) == 0 && len(mails) > 0 {
				f.facts = append(f.facts, known{key: "Mail", value: mails[0], quote: names[isMail] + ": " + mails[0]})
			}
		} else if t := first1(tel); f.set["phone"] == "" && strings.HasSuffix(t, "-0") {
			f.set["phone"] = t
		}
		// A person alone is a customer of their own, unless their address says where they work.
		f.name = name
		if f.name == "" {
			if len(people) == 0 {
				if some := r.Text(string(isDeal)); some != "" {
					leave = append(leave, left{"dealAlone", r.Line, some})
				} else {
					leave = append(leave, left{"empty", r.Line, or(get(isNumber), or(get(isPhone), get(isCity)))})
				}
				continue
			}
			if f.domain != "" {
				f.name, f.guessed = f.domain, true
			} else {
				f.name, f.sole = people[0].name, true
				f.home(r)
			}
		} else if len(people) > 0 && !people[0].stands && sameHuman(f.name, people[0].name) && !isFirm(f.name) {
			f.sole, f.name = true, people[0].name
		} else if len(people) == 0 && isHuman(f.name) && !formed(f.name) {
			f.sole = true
		}
		f.people = people
		var one *human
		if len(people) > 0 && !people[0].stands {
			one = people[0]
		}
		f.set["industry"], f.set["size"], f.set["about"] = get(isIndustry), get(isSize), get(isAbout)
		f.set["vat"] = strings.ToUpper(strings.ReplaceAll(get(isVAT), " ", ""))
		f.set["billing_mail"], f.set["source"] = strings.ToLower(get(isBilling)), get(isSource)
		if f.number = get(isNumber); f.number != "" {
			f.facts = append(f.facts, known{key: said1(o.lang, "Kundennummer", "Customer number"), value: f.number, quote: names[isNumber] + ": " + f.number})
		}
		for _, c := range kept {
			if v := strings.TrimSpace(r.Text("keep:" + itoa(c.n))); v != "" {
				k := or(c.name, colName(c.n))
				f.facts = append(f.facts, known{key: cut(k, 60), value: cut(v, 400), quote: cut(k+": "+v, 460), of: one})
			}
		}
		f.owner, f.customer = get(isOwner), kindOf(get(isStatus))
		if yes, ok := table.YesOrNo(get(isStatus)); ok {
			f.customer = map[bool]string{true: "customer", false: "prospect"}[yes]
		}
		f.since, _ = r.Day(string(isSince))
		if f.last, _ = r.Day(string(isLastDay)); f.last > time.Now().Format(time.DateOnly) {
			f.last = ""
		}
		if f.since != "" && f.customer == "" {
			f.customer = "customer"
		}
		if f.customer == "supplier" {
			leave = append(leave, left{"supplier", r.Line, f.name})
			continue
		}
		f.jots(r, one)
		f.bids(r, names)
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

// keeps says whether an address is one a company without a name in the row is reached by.
func (p *human) keeps() bool { return p.stands && len(p.mails) > 0 && domain(p.mails[0]) == "" }

// folk are the people a row names.
func folk(r table.Row, contact, land string) (out []*human) {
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
	if whole := r.Text(string(isAddress)); whole != "" {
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

// home fills in where somebody lives who buys for themselves.
func (f *firm) home(r table.Row) {
	for col, is := range map[string]Is{"street": isHomeSt, "zip": isHomeZip, "city": isHomeCity} {
		if f.set["street"] == "" || col != "street" {
			f.set[col] = or(f.set[col], strings.Join(strings.Fields(r.Text(string(is))), " "))
		}
	}
}

// jots are the notes of a row. One that keeps several days in a cell becomes as many.
func (f *firm) jots(r table.Row, one *human) {
	on, _ := r.Day(string(isNoteDay))
	for _, n := range r.All(string(isNote)) {
		n = strings.TrimSpace(strings.ReplaceAll(n, "\r", ""))
		if len([]rune(n)) < 2 {
			continue
		}
		at := when0.FindAllStringSubmatchIndex(n, -1)
		days := []string{}
		for _, g := range at {
			d, ok := table.WritingOf(nil, "de").Day(strings.ReplaceAll(n[g[2]:g[3]], " ", ""))
			if !ok || d > time.Now().Format(time.DateOnly) {
				at = nil
				break
			}
			days = append(days, d)
		}
		if len(at) == 0 {
			f.notes = append(f.notes, jot{on, n, one})
			continue
		}
		if s := strings.Trim(n[:at[0][0]], " \n;|"); s != "" {
			f.notes = append(f.notes, jot{on, s, one})
		}
		for i, g := range at {
			end := len(n)
			if i+1 < len(at) {
				end = at[i+1][0]
			}
			if s := strings.Trim(n[g[1]:end], " \n;|"); s != "" {
				f.notes = append(f.notes, jot{days[i], s, one})
			}
		}
	}
}

// bids is the deal a row speaks of.
func (f *firm) bids(r table.Row, names map[Is]string) {
	get := func(is Is) string { return strings.Join(strings.Fields(r.Text(string(is))), " ") }
	cents, ok := r.Cents(string(isAmount))
	stage, outcome := get(isStage), get(isOutcome)
	if get(isDeal) == "" && !ok && stage == "" {
		return
	}
	b := bid{title: or(get(isDeal), f.name), per: perOf(get(isPer)), stage: stageOf(outcome)}
	if ok && cents > 0 {
		b.amount = &cents
	}
	b.closeOn, _ = r.Day(string(isClose))
	b.since, _ = r.Day(string(isWonDay))
	// Open says only that it is under way; the stage says how far.
	if s := stageOf(stage); b.stage != Won && b.stage != Lost && s != "" {
		b.stage = s
	}
	if b.stage == "" {
		b.stage = Talking
	}
	if b.stage == Won || b.stage == Lost {
		b.since = or(b.since, b.closeOn)
		b.why, b.closeOn = get(isWhyLost), ""
	} else if stage != "" {
		b.why = names[isStage] + ": " + stage
	}
	if b.since > time.Now().Format(time.DateOnly) {
		b.since = ""
	}
	f.deals = append(f.deals, b)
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
	for _, n := range f.notes {
		if s := strings.TrimSpace(objects.FindString(n.text)); s != "" && says == nil {
			says = &no{at: n.day, how: "„" + cut(s, 200) + "“, " + o.name}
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
	if v := strings.TrimSpace(yes + " " + on); v != "" {
		f.facts = append(f.facts, known{key: or(names[is], names[isAdDay]), value: v, quote: or(names[is], names[isAdDay]) + ": " + v, of: one})
	}
}

// gather puts the rows about one company together. Numbers decide first, then the domain, then the name.
func gather(in []*firm) (out []*firm, leave []left) {
	number, dom, name := map[string]*firm{}, map[string]*firm{}, map[string][]*firm{}
	self := map[string]*firm{} // people who stand for themselves
	mails := map[string]*firm{}
	for _, r := range in {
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
			if x := dom[r.domain]; x != nil && (r.guessed || x.guessed || related(x.name, r.name)) {
				g = x
			} else if x != nil {
				r.domain = "" // two houses share it: the first one keeps it
			}
		}
		if g == nil && r.sole {
			for _, m := range r.mails() {
				g = or1(g, mails[m])
			}
			if x := self[k]; g == nil && x != nil && (x.set["city"] == r.set["city"] || x.set["city"] == "" || r.set["city"] == "") {
				g = x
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
				leave = append(leave, left{"double", r.lines[0], r.name})
			}
			g.lines = append(g.lines, r.lines...)
		}
		if g.number != "" {
			number[g.number] = g
		}
		if g.domain != "" && dom[g.domain] == nil {
			dom[g.domain] = g
		}
		if k = bare(g.name); g.sole {
			self[k] = g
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
	return near(f.set["zip"], f.set["city"], r.set["zip"], r.set["city"])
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
		if !slices.ContainsFunc(f.notes, func(o jot) bool { return o.text == n.text && o.day == n.day }) {
			n.of = is[n.of]
			f.notes, news = append(f.notes, n), true
		}
	}
	for _, k := range r.facts {
		same := func(o known) bool { return strings.EqualFold(o.key, k.key) && strings.EqualFold(o.value, k.value) }
		if !slices.ContainsFunc(f.facts, same) {
			k.of = is[k.of]
			f.facts, news = append(f.facts, k), true
		}
	}
	for _, d := range r.deals {
		same := func(o bid) bool {
			return table.Fold(o.title) == table.Fold(d.title) && o.stage == d.stage && (o.amount == nil) == (d.amount == nil) && (o.amount == nil || *o.amount == *d.amount)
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
			f.people = append(f.people, &human{line: f.lines[0], name: f.name, stands: true})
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
	number, facts, deals, texts := map[string]*entry{}, map[string]string{}, map[string]bool{}, map[string]bool{}
	won := map[int64]bool{}
	get(`SELECT company_id AS id, domain AS k, '' AS v FROM alias`, func(x pair) { dom[x.K] = or1(dom[x.K], id[x.ID]) })
	get(`SELECT person_id AS id, mail AS k, '' AS v FROM address`, func(x pair) { mail[x.K] = x.ID })
	get(`SELECT company_id AS id, key AS k, value AS v FROM fact WHERE old=0`, func(x pair) {
		facts[ref("company", x.ID)+strings.ToLower(x.K)] = x.V
		if x.K == "Kundennummer" || x.K == "Customer number" {
			number[x.V] = id[x.ID]
		}
	})
	get(`SELECT company_id AS id, title AS k, stage AS v FROM deal`, func(x pair) {
		deals[ref("company", x.ID)+table.Fold(x.K)] = true
		won[x.ID] = won[x.ID] || x.V == string(Won)
	})
	get(`SELECT company_id AS id, text AS k, substr(at,1,10) AS v FROM moment WHERE kind='note' AND source LIKE 'list:%'`, func(x pair) { texts[ref("company", x.ID)+x.K] = true })
	if err != nil {
		return err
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
			if f.set["vat"] != "" {
				find(vat[f.set["vat"]], "vat")
			}
			if f.domain != "" {
				find(dom[f.domain], "domain")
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
		for i := range f.deals {
			f.deals[i].old = deals[at+table.Fold(f.deals[i].title)]
		}
		f.notes = slices.DeleteFunc(f.notes, func(n jot) bool { return texts[at+n.text] })
	}
	return nil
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
