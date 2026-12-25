package crm

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Whoever comes from another program brings a whole business along. Before the yes there are at most
// two questions, each with an answer that is taken unless a person says otherwise: what the amounts are
// per, and who takes over from colleagues who are not here. After it they compare the sums with the old
// program, and see what needs somebody.

// Sum is so many deals over so much, added up the way other programs do: what comes every year beside what came once.
type Sum struct {
	N      int   `json:"n"`
	Amount int64 `json:"amount" jsonschema:"in cents"`
}

// Sums are all deals of a list, by how they stand.
type Sums struct {
	Won  Sum `json:"won"`
	Lost Sum `json:"lost"`
	Open Sum `json:"open"`
}

func (s *Sums) add(stage Stage, amount *int64) {
	to := &s.Open
	switch stage {
	case Won:
		to = &s.Won
	case Lost:
		to = &s.Lost
	}
	if to.N++; amount != nil {
		to.Amount += *amount
	}
}

func (s Sums) all() Sum {
	return Sum{s.Won.N + s.Lost.N + s.Open.N, s.Won.Amount + s.Lost.Amount + s.Open.Amount}
}

// count adds up what the files say, each deal once, before anything is put together or left out.
func (s *source) count(firms []*firm) {
	seen := map[string]bool{}
	add := func(bs []bid) {
		for _, b := range bs {
			if b.no == "" || !seen[b.no] {
				seen[b.no] = true
				s.sums.add(b.stage, b.amount)
			}
		}
	}
	for _, f := range firms {
		add(f.deals)
	}
	for _, l := range s.left {
		add(l.bids)
	}
}

// PerIn is what the amounts of deals are per, where a list does not say it.
type PerIn string

const perName PerIn = "name" // each as its name suggests

// PerOut is what they are taken to be per.
type PerOut struct {
	Per    PerIn    `json:"per" jsonschema:"what they are taken to be"`
	Yearly int      `json:"yearly" jsonschema:"how many of them sound like something one pays for every year"`
	Once   int      `json:"once" jsonschema:"how many do not"`
	Words  []string `json:"words" jsonschema:"the words in their names that say so"`
}

// price decides what amounts are per that stand there without it. A year of upkeep and a kitchen are both
// called a deal, and their names tell them apart.
func (s *source) price(said PerIn) {
	p, by, seen := PerOut{Words: []string{}}, map[string]int{}, map[string]bool{}
	for _, x := range s.all {
		if !has(x.cols, isAmount) {
			continue
		}
		for _, r := range x.list.Rows {
			if a, ok := r.Cents(string(isAmount)); !ok || a <= 0 || r.Text(string(isPer)) != "" {
				continue
			}
			if no := r.Text(string(isDealNo)); no != "" && seen[no] {
				continue // the same deal in two files
			} else {
				seen[no] = true
			}
			if w := recurs.FindString(r.Text(string(isDeal))); w != "" {
				by[proper(strings.ToLower(w))]++
				p.Yearly++
			} else {
				p.Once++
			}
		}
	}
	switch {
	case said != "":
		p.Per = said
	case p.Yearly > 0 && p.Once > 0:
		p.Per = perName
	case p.Yearly > 0:
		p.Per = PerIn(Yearly)
	default:
		p.Per = PerIn(Once)
	}
	p.Words = append(p.Words, topOf(by, 3)...)
	if s.o.per = p.Per; p.Yearly+p.Once > 0 {
		s.per = &p
	}
}

// topOf are the keys with the highest numbers.
func topOf(by map[string]int, n int) []string {
	out := slices.SortedFunc(keys(by), func(a, b string) int { return cmp.Or(by[b]-by[a], strings.Compare(a, b)) })
	return out[:min(n, len(out))]
}

// OwnerIn says who takes over the customers of somebody who is not here.
type OwnerIn struct {
	Name string `json:"name" jsonschema:"as the list says it"`
	To   string `json:"to" jsonschema:"a colleague, by their name. all: evenly over those who look after customers of the list. nobody: they stay without one"`
}

// GoneOut is somebody a list names who is not here, and who takes over from them.
type GoneOut struct {
	Name      string   `json:"name"`
	Companies int      `json:"companies"`
	Guess     bool     `json:"guess,omitempty" jsonschema:"the list has only letters for them, such as JK, and to is who here has these. Ask whether that is right"`
	To        string   `json:"to" jsonschema:"a colleague's name, all or nobody"`
	Over      []string `json:"over" jsonschema:"all: among whom"`
}

const (
	toAll    = "all"
	toNobody = "nobody"
)

// hand gives every company to somebody. Whoever is not here any more, their customers go evenly to the
// colleagues the list names: they know the work. Without one, whoever takes the list in takes them too.
func (s *source) hand(in []OwnerIn, me string) {
	here, gone, codes := map[string]int{}, map[string]int{}, map[string]string{}
	for _, f := range s.firms {
		f.taker = colleague(s.team, f.owner)
		if f.taker != "" && coded(s.team, f.owner) { // it may be somebody who has left: it is said, and can be changed
			codes[f.owner] = f.taker
			if f.taker = ""; f.is == nil || f.is.Owner == "" {
				gone[f.owner]++
			}
			continue
		}
		f.named = f.taker != ""
		switch {
		case f.taker != "":
			here[f.taker]++
		case f.owner != "" && (f.is == nil || f.is.Owner == ""):
			gone[f.owner]++
		}
	}
	var over []who.Person
	for _, p := range s.team {
		if here[p.Sub] > 0 {
			over = append(over, p)
		}
	}
	s.gone = nil
	to := map[string]string{}
	for _, name := range topOf(gone, len(gone)) {
		g := GoneOut{Name: name, Companies: gone[name], Over: teamNames(over)}
		switch {
		case codes[name] != "":
			to[name], g.Guess = codes[name], true
		case len(over) > 1:
			to[name], g.To = toAll, toAll
		case len(over) == 1:
			to[name] = over[0].Sub
		default:
			to[name] = me
		}
		for _, x := range in {
			if table.Fold(x.Name) != table.Fold(name) {
				continue
			}
			if sub := or(colleague(s.team, x.To), x.To); x.To == toAll && len(over) > 1 || x.To == toNobody || slices.ContainsFunc(s.team, func(p who.Person) bool { return p.Sub == sub }) {
				to[name], g.To = sub, sub
			}
		}
		for _, p := range s.team {
			if p.Sub == to[name] {
				g.To = p.Name
			}
		}
		s.gone = append(s.gone, g)
	}
	n := 0
	for _, f := range s.firms {
		if f.taker != "" || f.owner == "" {
			continue
		}
		switch t := to[f.owner]; {
		case t == toAll && (f.is == nil || f.is.Owner == ""):
			f.taker = over[n%len(over)].Sub
			n++
		case t != toAll && t != toNobody:
			f.taker = t
		}
	}
}

// Need is something of a list that needs somebody.
type Need struct {
	Title string    `json:"title"`
	Why   string    `json:"why"`
	N     int       `json:"n"`
	Of    []NeedOne `json:"of" jsonschema:"the first of them, the most urgent first"`
}

// NeedOne is a company it is about.
type NeedOne struct {
	CompanyID int64  `json:"companyId"`
	Name      string `json:"name"`
	Note      string `json:"note,omitempty"`

	at string
}

var noticeIn = map[string]string{"tag": "days", "day": "days", "woc": "weeks", "wee": "weeks"}

// noticeOf is how long before the end one has to say so, in one way of writing it: 3 months, 6 weeks, 14
// days. A bare number is months.
func noticeOf(said string) string {
	g := regexp.MustCompile(`(\d+)\s*(\pL{3})?`).FindStringSubmatch(strings.ToLower(said))
	if g == nil {
		return ""
	}
	if n, _ := strconv.Atoi(g[1]); g[2] == "jah" || g[2] == "yea" {
		return strconv.Itoa(12*n) + " months"
	}
	return g[1] + " " + or(noticeIn[g[2]], "months")
}

// needs are the two or three things of a list that somebody has to look at, the most urgent first.
func (s *source) needs(ctx context.Context) []Need {
	lang := who.From(ctx).Lang
	in := func(days int) string { return time.Now().AddDate(0, 0, days).Format(time.DateOnly) }
	short := func(day string) string { return dayIn(day, lang) }
	var ends, late, nobody, odd []NeedOne
	soon, owned, last := 0, 0, ""
	for _, f := range s.firms {
		one := NeedOne{CompanyID: f.id, Name: f.name}
		if f.is != nil {
			one.Name = f.is.Name
		}
		for _, d := range f.deals {
			switch x := one; {
			case d.stage == Won && d.ends >= today() && d.ends <= in(183):
				x.at = or(noticeBy(d.ends, d.notice), d.ends)
				x.Note = said(ctx, "läuft bis "+short(d.ends), "runs until "+short(d.ends))
				switch {
				case x.at < today(): // nothing to be in time for any more
					x.Note += said(ctx, ", die Frist war am "+short(x.at), ", the notice was due on "+short(x.at))
					x.at = "z" + d.ends
				case x.at < d.ends:
					x.Note += said(ctx, ", kündbar bis "+short(x.at), ", notice by "+short(x.at))
					fallthrough
				default:
					if x.at <= in(14) {
						soon++
					}
				}
				ends, last = append(ends, x), max(last, d.ends)
			case d.stage != Won && d.stage != Lost && d.closeOn != "" && d.closeOn < today() && (d.is == nil || d.is.CloseOn == d.closeOn):
				x.at, x.Note = d.closeOn, said(ctx, d.title+", geplant für "+short(d.closeOn), d.title+", planned for "+short(d.closeOn))
				late = append(late, x)
			}
		}
		if f.owner != "" && f.taker == "" && (f.is == nil || f.is.Owner == "") {
			one.Note = said(ctx, "früher bei "+f.owner, "was with "+f.owner)
			nobody = append(nobody, one)
		} else if f.taker != "" {
			owned++
		}
		for _, l := range f.lines {
			if v := s.unread[l]; v != "" && one.at == "" {
				one.at, one.Note = "x", v
				odd = append(odd, one)
			}
		}
	}
	out := []Need{}
	add := func(of []NeedOne, one, many words.T, why string) {
		if len(of) == 0 || len(out) == 3 {
			return
		}
		slices.SortStableFunc(of, func(a, b NeedOne) int { return strings.Compare(a.at, b.at) })
		title := one.In(lang)
		if len(of) > 1 {
			title = inWords(lang, len(of)) + " " + many.In(lang)
		}
		out = append(out, Need{title, why, len(of), of[:min(len(of), 12)]})
	}
	month := ""
	if t, err := time.Parse(time.DateOnly, last); err == nil {
		month = said(ctx, monthsDE[t.Month()-1], t.Month().String())
	}
	why := said(ctx, "Frag sie rechtzeitig, ob es weitergeht.", "Ask them in good time whether they will renew.")
	if soon == 1 {
		why = said(ctx, "Bei einem endet in den nächsten zwei Wochen die Frist. Ruf dort zuerst an.", "For one, the notice period ends within two weeks. Call there first.")
	} else if soon > 1 {
		why = said(ctx, "Bei "+strconv.Itoa(soon)+" endet in den nächsten zwei Wochen die Frist. Ruf dort zuerst an.", "For "+strconv.Itoa(soon)+", the notice period ends within two weeks. Call there first.")
	}
	add(ends, words.T{De: "Ein Vertrag läuft bis " + month + " aus.", En: "One contract ends by " + month + "."}, words.T{De: "Verträge laufen bis " + month + " aus.", En: "contracts end by " + month + "."}, why)
	add(nobody, words.T{De: "Um eine Firma kümmert sich niemand.", En: "Nobody looks after one company."}, words.T{De: "Firmen haben niemanden, der sich kümmert.", En: "companies have nobody who looks after them."}, said(ctx, "Öffne sie und wähle, wer sie übernimmt.", "Open them and choose who takes them over."))
	add(late, words.T{De: "Bei einem offenen Geschäft ist der geplante Tag vorbei.", En: "One open deal is past its planned day."}, words.T{De: "offene Geschäfte sind über ihren geplanten Tag.", En: "open deals are past their planned day."}, said(ctx, "Entweder geht da noch was, oder sie sind verloren. Beides ist gut zu wissen.", "Either there is still something in them, or they are lost. Both are good to know."))
	add(odd, words.T{De: "Eine Angabe konnte ich nicht lesen.", En: "One detail I could not read."}, words.T{De: "Angaben konnte ich nicht lesen.", En: "details I could not read."}, said(ctx, "Alles andere ist da. Trag sie nach, wenn du sie brauchst.", "Everything else is there. Add them when you need them."))
	return out
}

var monthsDE = []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}

// losing is why they lose most often, in the words of their own list. A handful says nothing yet.
func (s *source) losing(ctx context.Context) string {
	n, by, how := 0, map[string]int{}, map[string]string{}
	for _, f := range s.firms {
		for _, d := range f.deals {
			if k := table.Fold(d.reason); d.stage == Lost && k != "" {
				n++
				by[k]++
				how[k] = d.reason
			}
		}
	}
	top := topOf(by, 2)
	if n < 10 || len(top) == 0 || by[top[0]] < 3 || len(top) == 2 && by[top[0]] == by[top[1]] {
		return ""
	}
	a, b := strconv.Itoa(by[top[0]]), strconv.Itoa(n)
	return said(ctx, "Woran es am häufigsten scheitert: „"+how[top[0]]+"“, "+a+" von "+b+" verlorenen Geschäften.", "What most often goes wrong: \""+how[top[0]]+"\", "+a+" of "+b+" lost deals.")
}

// earful is how many companies of a list have their notes read at once, and how many notes of each: the
// newest say what is still open, and each reading costs.
const (
	earful = 100
	newest = 8
)

// listen picks the notes that are worth reading. A word such as "discount" says all it has to say, and
// what is older than a year is history.
func (s *source) listen() {
	type heard struct {
		f     *firm
		marks map[string]bool
		at    string
	}
	var all []heard
	year := time.Now().AddDate(-1, 0, 0).Format(time.DateOnly)
	for _, f := range s.firms {
		notes := slices.DeleteFunc(slices.Clone(f.notes), func(n jot) bool {
			return n.kind != "" || n.day != "" && n.day < year || len([]rune(n.text)) < 20 || objects.MatchString(n.text)
		})
		if len(notes) == 0 {
			continue
		}
		later := func(a, b jot) int { return strings.Compare(or(b.day, today()), or(a.day, today())) }
		slices.SortStableFunc(notes, later)
		h := heard{f, map[string]bool{}, or(notes[0].day, today())}
		for _, n := range notes[:min(len(notes), newest)] {
			h.marks[n.mark()] = true
		}
		if slices.ContainsFunc(f.deals, func(d bid) bool { return d.stage != Won && d.stage != Lost }) {
			h.at = "z" + h.at // there it matters most
		}
		all = append(all, h)
	}
	slices.SortStableFunc(all, func(a, b heard) int { return strings.Compare(b.at, a.at) })
	s.ear = map[*firm]map[string]bool{}
	for _, h := range all[:min(len(all), earful)] {
		s.ear[h.f] = h.marks
	}
}

func (m *Moment) listed() bool { return strings.HasPrefix(m.Source, "list:") }

// aged takes out of what was read what an old note cannot say: how a deal stands, which the list says
// itself, and what was to be done long ago.
func aged(fresh []Moment, l *learned) {
	from := func(n int) *Moment {
		if n > 0 && n <= len(fresh) && fresh[n-1].listed() {
			return &fresh[n-1]
		}
		return nil
	}
	if from(l.Deal.N) != nil || !slices.ContainsFunc(fresh, func(m Moment) bool { return !m.listed() }) {
		l.Deal = learned{}.Deal
	}
	still := l.Promises[:0]
	for _, p := range l.Promises {
		if m := from(p.N); m == nil || m.At >= ago(90) {
			still = append(still, p)
		}
	}
	l.Promises = still
}

// unfinished is what a note out of their own old list asks to be done, while nobody has set a day for it.
// After a long list a handful at a time is enough: the others follow when those are done.
func (c *CRM) unfinished(ctx context.Context, x Company, w Whole) *Promise {
	for i := range w.Promises {
		p := &w.Promises[i]
		if p.State != Open || !p.Ours || p.Due != "" || p.MomentID == nil {
			continue
		}
		if n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM moment WHERE id=? AND source LIKE 'list:%'`, *p.MomentID); n == 0 {
			continue
		}
		if n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE state='open' AND by_sub='' AND for_sub=? AND ref LIKE 'company/%' AND ref<>?`, c.keeper(ctx, x), ref("company", x.ID)); n >= 5 {
			return nil
		}
		return p
	}
	return nil
}

// arrived adds up what stands here now of all deals of the list, read back from the database.
func (c *CRM) arrived(ctx context.Context, s *source) (Sums, error) {
	type row struct {
		ID     int64  `json:"id"`
		Stage  Stage  `json:"stage"`
		Amount *int64 `json:"amount"`
	}
	var out Sums
	all, err := store.All[row](ctx, c.DB, `SELECT id, stage, amount FROM deal`)
	if err != nil {
		return out, err
	}
	ours := map[int64]bool{}
	for _, f := range s.firms {
		for _, d := range f.deals {
			ours[d.id] = !d.claimed
		}
	}
	for _, r := range all {
		if ours[r.ID] {
			out.add(r.Stage, r.Amount)
		}
	}
	return out, nil
}

// compared says in a sentence whether what is here is what the old program says, and if not, why.
func (s *source) compared(ctx context.Context, here Sums) string {
	from := or(s.from, said(ctx, "deiner Liste", "your list"))
	if here == s.sums {
		return said(ctx, "Eure Summen stimmen mit "+from+" überein.", "Your sums are the same as in "+from+".")
	}
	var gone Sum
	for _, l := range s.left {
		for _, b := range l.bids {
			if gone.N++; b.amount != nil {
				gone.Amount += *b.amount
			}
		}
	}
	a, b := here.all(), s.sums.all()
	if gone.N > 0 && a.N+gone.N == b.N {
		return said(ctx, strconv.Itoa(gone.N)+" "+map[bool]string{true: "Geschäft", false: "Geschäfte"}[gone.N == 1]+" über "+inEuros(ctx, gone.Amount)+" "+map[bool]string{true: "blieb", false: "blieben"}[gone.N == 1]+" draußen, weil dort keine Firma steht.",
			strconv.Itoa(gone.N)+" "+map[bool]string{true: "deal", false: "deals"}[gone.N == 1]+" worth "+inEuros(ctx, gone.Amount)+" stayed out, because the list names no company there.")
	}
	if a.N == b.N {
		return said(ctx, "Es sind gleich viele. Bei einigen steht hier etwas anderes als in "+from+", weil ihr es hier geändert habt.", "The number is the same. Some differ from "+from+" because you changed them here.")
	}
	return said(ctx, "Hier sind "+strconv.Itoa(a.N)+", in "+from+" "+strconv.Itoa(b.N)+".", "There are "+strconv.Itoa(a.N)+" here and "+strconv.Itoa(b.N)+" in "+from+".")
}
