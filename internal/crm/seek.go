package crm

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/net/publicsuffix"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/words"
)

// One search for companies and people. Whoever looks for somebody says it the way it comes to mind: Frau
// Sommer, Petersen von der Werft, Astra Hotel, 22041. So every word is looked for on its own, in any
// order, and has to stand somewhere at the company: in its name, with a person there, in the address, in
// what they do, in what we know. The words of all companies are held in memory, folded once. That is a
// few megabytes and quicker than any table one would have to keep: a few thousand companies are read in
// the time of one key press, and only after one of them changed.

// spot is where a word was found, the best first.
type spot int

const (
	inName spot = iota
	inPerson
	inTown
	inTrade
	inAddress
	inStreet
	inAbout
	inFact
)

// part is one thing that is known of a company, and its words.
type part struct {
	at     spot
	person int64  // whose it is
	text   string // as one shows it
	words  []string
	whole  string // without blanks: Lotsen Koje is Lotsenkoje
}

// findable is a company with everything one can find it by.
type findable struct {
	id     int64
	name   string
	zip    string
	town   string
	trade  string
	parts  []part
	detail []detail
}

// detail is something we know of a company under a name of its own.
type detail struct{ key, value string }

type index struct {
	all  []findable
	at   map[int64]int
	once sync.Once
	has  Filters
}

// seeker keeps the index until something in it changes.
type seeker struct {
	sync.Mutex
	index *index
	turn  int
}

// listens drops what is held as soon as one of its tables changes, so that nothing deleted stays in it.
func (s *seeker) listens(db *store.DB) {
	db.OnChange(func(c store.Changed) {
		if len(c.Tables) > 0 && !slices.ContainsFunc(c.Tables, func(t string) bool {
			return slices.Contains([]string{"company", "alias", "person", "address", "fact"}, t)
		}) {
			return
		}
		s.Lock()
		s.index = nil
		s.turn++
		s.Unlock()
	})
}

// everyone is the index as things are now. In the middle of a change it is read for this change alone.
func (c *CRM) everyone(ctx context.Context) (*index, error) {
	if _, busy := c.DB.Reader(ctx).(*store.Tx); busy {
		return c.readIndex(ctx)
	}
	c.seeks.Lock()
	x, turn := c.seeks.index, c.seeks.turn
	c.seeks.Unlock()
	if x != nil {
		return x, nil
	}
	x, err := c.readIndex(ctx)
	c.seeks.Lock()
	if err == nil && turn == c.seeks.turn {
		c.seeks.index = x
	}
	c.seeks.Unlock()
	return x, err
}

func (c *CRM) readIndex(ctx context.Context) (*index, error) {
	type row struct {
		ID, Person               int64
		At                       spot
		Text, Key, Zip, Industry string
	}
	x := &index{at: map[int64]int{}}
	rows, err := store.All[row](ctx, c.DB, `SELECT id, 0 AS person, 0 AS at, name AS text, city AS key, zip, industry FROM company ORDER BY id`)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		x.at[r.ID] = len(x.all)
		k := findable{id: r.ID, name: r.Text, zip: table.Fold(r.Zip), town: r.Key, trade: r.Industry}
		for _, p := range []part{{at: inName, text: r.Text}, {at: inTown, text: r.Key}, {at: inTrade, text: r.Industry}} {
			k.add(p)
		}
		x.all = append(x.all, k)
	}
	rows, err = store.All[row](ctx, c.DB, fmt.Sprintf(`SELECT id, 0 AS person, %[1]d AS at, domain AS text, '' AS key FROM company WHERE domain<>''
		UNION ALL SELECT company_id, 0, %[1]d, domain, '' FROM alias
		UNION ALL SELECT id, 0, %[2]d, street, '' FROM company WHERE street<>''
		UNION ALL SELECT id, 0, %[3]d, about, '' FROM company WHERE about<>''
		UNION ALL SELECT company_id, id, %[4]d, name, role FROM person WHERE company_id IS NOT NULL
		UNION ALL SELECT p.company_id, p.id, %[1]d, a.mail, '' FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id IS NOT NULL
		UNION ALL SELECT company_id, coalesce(person_id,0), %[5]d, value, key FROM fact WHERE old=0`, inAddress, inStreet, inAbout, inPerson, inFact))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		i, ok := x.at[r.ID]
		if !ok {
			continue
		}
		k, p := &x.all[i], part{at: r.At, person: r.Person, text: r.Text}
		if r.At == inFact {
			key := cleanKey(r.Key)
			p.text = key + ": " + r.Text
			if r.Person == 0 {
				k.detail = append(k.detail, detail{key, r.Text})
			}
		}
		k.add(p)
		if r.At == inPerson && r.Key != "" {
			k.add(part{at: inAbout, person: r.Person, text: r.Key})
		}
	}
	return x, nil
}

func (k *findable) add(p part) {
	if p.text == "" {
		return
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(p.text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) }) {
		f := table.Fold(w)
		if f == "" {
			continue
		}
		p.words = append(p.words, f)
		if o := table.Fold(plainly.Replace(w)); o != f { // Muller for Müller
			p.words = append(p.words, o)
		}
		if p.at == inStreet && strings.HasSuffix(f, "str") {
			p.words = append(p.words, f+"asse")
		}
	}
	p.whole = table.Fold(p.text)
	k.parts = append(k.parts, p)
}

var plainly = strings.NewReplacer("ä", "a", "ö", "o", "ü", "u")

// asides are words that lead to a name and are none, and those that only hold a sentence together.
var asides = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range append(strings.Fields(`herr herrn hr frau fr familie fam mr mrs ms miss dr doktor prof professor dipl ing mag firma fa
		von vom van der die das den dem des de bei beim aus in im am an auf mit zu zum zur und u oder ein eine einer the of at from and or a an with`), legal...) {
		m[w] = true
	}
	return m
}()

// wants are the words somebody looks for.
func wants(q string) []string {
	var all, good []string
	for _, w := range strings.FieldsFunc(q, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`,;/()"„“”|&+`, r) }) {
		w = strings.Trim(w, ".:!?'’-–")
		if strings.Contains(w, "@") || isDomain(w) {
			good = append(good, table.Fold(w))
			continue
		}
		for _, p := range strings.FieldsFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) }) {
			f := table.Fold(p)
			if f == "" {
				continue
			}
			all = append(all, f)
			if !asides[f] {
				good = append(good, f)
			}
		}
	}
	if len(good) == 0 { // they are called that: The Five, Co-op
		good = all
	}
	slices.Sort(good)
	good = slices.Compact(good)
	return good[:min(len(good), 12)]
}

func isDomain(w string) bool {
	if !strings.Contains(w, ".") {
		return false
	}
	s, known := publicsuffix.PublicSuffix(strings.ToLower(w))
	return known && s != strings.ToLower(w)
}

// fits says how well a word fits a part: 3 it stands there, 2 one begins with it, 1 it is somewhere inside.
// In sentences short ones are inside of everything: ast is in Gastraum. A single letter begins only a
// name, as in M. Sommer.
func (p *part) fits(w string) int {
	best := 0
	for _, h := range p.words {
		if h == w {
			return 3
		}
		if (len(w) > 1 || p.at <= inPerson) && strings.HasPrefix(h, w) {
			best = 2
		}
	}
	if best == 0 && (len(w) > 4 || len(w) > 2 && p.at < inAbout) && !digit(w) && strings.Contains(p.whole, w) {
		best = 1
	}
	return best
}

func digit(w string) bool { return w[0] >= '0' && w[0] <= '9' }

// stem is a word without its ending: Hotels, Handwerker, Tischlereien.
func stem(w string) string {
	for _, end := range []string{"en", "er", "es", "e", "n", "s"} {
		if s, ok := strings.CutSuffix(w, end); ok && len(s) >= 4 {
			return s
		}
	}
	return ""
}

// weight is what a find counts by where it is.
var weight = map[spot]int{inName: 32, inPerson: 28, inTown: 22, inTrade: 18, inAddress: 18, inStreet: 14, inAbout: 10, inFact: 6}

// best is where a word stands at a company, the best of all places; nil: nowhere.
func (k *findable) best(w string, only func(*part) bool) (*part, int) {
	var at *part
	top := 0
	for i := range k.parts {
		p := &k.parts[i]
		if only != nil && !only(p) {
			continue
		}
		if f := p.fits(w); f > 0 && weight[p.at]+f > top {
			at, top = p, weight[p.at]+f
		}
	}
	if len(w) <= 5 && digit(w) && k.zip != "" && strings.HasPrefix(k.zip, w) && weight[inTown] > top && (only == nil || only(&part{at: inTown})) {
		return &part{at: inTown, text: k.zip + " " + k.town}, weight[inTown] + 2
	}
	return at, top
}

// hit is a company one was looking for.
type hit struct {
	id     int64
	person int64
	score  int
	how    string // where it was found, if not by its name or town
	sure   bool   // by what somebody is called or where they are, not by a word in a sentence about them
}

// search finds the companies where every word stands somewhere. Where some do and others do not, rest
// says which ones are missing there.
func (x *index) search(ws []string) (hits []hit, rest map[int64][]string) {
	rest = map[int64][]string{}
	// Hotels means what Hotel does, but only where nobody is called Hotels.
	ways := map[string]string{}
	for _, w := range ws {
		if s := stem(w); s != "" && !slices.ContainsFunc(x.all, func(k findable) bool {
			p, _ := k.best(w, nil)
			return p != nil && p.at <= inAddress
		}) {
			ways[w] = s
		}
	}
	for i := range x.all {
		k := &x.all[i]
		h := hit{id: k.id, sure: true}
		var missing []string
		for _, w := range ws {
			p, n := k.best(w, nil)
			if s := ways[w]; s != "" {
				if q, m := k.best(s, nil); m > n {
					p, n = q, m-1
				}
			}
			if p == nil {
				missing = append(missing, w)
				continue
			}
			h.score += n
			h.sure = h.sure && p.at != inTrade && p.at < inAbout
			if p.at != inName && p.at != inTown && !strings.Contains(h.how, p.text) {
				h.how = strings.TrimPrefix(h.how+", "+p.text, ", ")
			}
		}
		switch {
		case len(missing) == 0:
			if strings.HasPrefix(table.Fold(k.name), strings.Join(ws, "")) {
				h.score += 8
			}
			h.how = cut(h.how, 90)
			hits = append(hits, h)
		case len(missing) < len(ws):
			rest[k.id] = missing
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.score, a.score) })
	return hits, rest
}

// people finds who is meant, by person: at least one word is theirs, the others may be their company's.
func (x *index) people(ws []string) map[int64]int {
	out := map[int64]int{}
	for i := range x.all {
		k := &x.all[i]
		own := map[int64]bool{}
		for _, p := range k.parts {
			if p.person != 0 && slices.ContainsFunc(ws, func(w string) bool { return p.at != inFact && p.fits(w) > 0 }) {
				own[p.person] = true
			}
		}
		for id := range own {
			score := 0
			for _, w := range ws {
				_, n := k.best(w, func(p *part) bool { return p.person == id })
				if n == 0 {
					_, n = k.best(w, func(p *part) bool { return p.person == 0 && p.at != inFact })
				}
				if score += n; n == 0 {
					score = 0
					break
				}
			}
			if score > 0 {
				out[id] = score
			}
		}
	}
	return out
}

// near are the companies whose name, people or town sound most like what was looked for and not found.
func (x *index) near(ws []string, n int) []hit {
	var out []hit
	ws = slices.DeleteFunc(slices.Clone(ws), func(w string) bool { return len(w) < 3 || digit(w) })
	if len(ws) == 0 {
		return nil
	}
	heard := make([]string, len(ws))
	for i, w := range ws {
		heard[i] = sound(w)
	}
	for i := range x.all {
		k, h, near := &x.all[i], hit{id: x.all[i].id}, 0
		for j, w := range ws {
			most := 1 + min(len(heard[j])/6, 2)
			best, who := most+2, (*part)(nil)
			for l := range k.parts {
				p := &k.parts[l]
				if p.at > inTown {
					continue
				}
				for _, there := range p.words {
					d := misheard(heard[j], sound(there), most)
					if there == w || len(w) > 3 && strings.HasPrefix(there, w) {
						d = -1
					}
					if d <= most && 1+d < best {
						best, who = 1+d, p
					}
				}
			}
			if who != nil {
				if near++; who.at != inName {
					h.how, h.person = who.text, who.person
				}
			}
			h.score += best
		}
		if near*2 >= len(ws)+len(ws)%2 {
			out = append(out, h)
		}
	}
	slices.SortStableFunc(out, func(a, b hit) int { return cmp.Compare(a.score, b.score) })
	out = out[:min(len(out), n)]
	return slices.DeleteFunc(out, func(h hit) bool { return h.score > out[0].score+1 })
}

var sounds = strings.NewReplacer("dt", "t", "th", "t", "ph", "f", "ck", "k", "ay", "ei", "ai", "ei", "ey", "ei", "sch", "sh", "chr", "kr", "y", "i", "v", "f", "z", "s", "c", "k")

// sound is a word by how one hears it on the phone: Meyer is Maier, Schmidt is Schmitt.
func sound(w string) string {
	var out []rune
	for _, r := range sounds.Replace(w) {
		if len(out) == 0 || out[len(out)-1] != r {
			out = append(out, r)
		}
	}
	return string(out)
}

// misheard is how many letters two words are apart, two that changed places counting once. More than most is most+1.
func misheard(a, b string, most int) int {
	if len(a)-len(b) > most || len(b)-len(a) > most {
		return most + 1
	}
	var two, one []int
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		two, one, row = one, row, make([]int, len(b)+1)
		row[0] = i
		least := i
		for j := 1; j <= len(b); j++ {
			d := min(one[j]+1, row[j-1]+1, one[j-1]+b2i(a[i-1] != b[j-1]))
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				d = min(d, two[j-2]+1)
			}
			row[j] = d
			least = min(least, d)
		}
		if least > most {
			return most + 1
		}
	}
	return row[len(b)]
}

// companyCalled is the number of the one company somebody means by a name, a domain or a mail address.
// It says no rather than guess: a change at the wrong customer is worse than a question.
func (c *CRM) companyCalled(ctx context.Context, said string) (int64, error) {
	if id := number(said, "company/"); id != 0 {
		return id, nil
	}
	if strings.Contains(said, "@") || isDomain(said) {
		if id, err := c.resolve(ctx, companyID{Domain: said}); err == nil {
			return id, nil
		}
	}
	x, err := c.everyone(ctx)
	if err != nil {
		return 0, err
	}
	ws := wants(said)
	var same, fit []int64
	for i := range x.all {
		k := &x.all[i]
		if bare(k.name) == bare(said) {
			same = append(same, k.id)
		}
		whole, own := true, false
		for _, w := range ws {
			p, n := k.best(w, func(p *part) bool { return p.at <= inTown || p.at == inAddress })
			if p == nil || n-weight[p.at] < 2 {
				whole = false
				break
			}
			own = own || p.at != inTown
		}
		if whole && own && len(ws) > 0 {
			fit = append(fit, k.id)
		}
	}
	if len(same) == 0 {
		same = fit
	}
	if len(same) == 1 {
		return same[0], nil
	}
	if len(same) == 0 {
		return 0, c.unknown(ctx, x, said, ws)
	}
	n := len(same)
	return 0, fault.New(409, "which-company",
		fmt.Sprintf("Welche Firma ist mit „%s“ gemeint? | %s. | Nimm die Nummer der richtigen.", said, x.list(same, n, "Es passen %d")),
		fmt.Sprintf("Which company is “%s”? | %s. | Take the number of the right one.", said, x.list(same, n, "%d fit"))).Then("findCompanies")
}

// list names companies with their numbers, the first five of them.
func (x *index) list(ids []int64, n int, lead string) string {
	var out []string
	for _, id := range ids[:min(len(ids), 5)] {
		k := x.all[x.at[id]]
		s := k.name
		if k.town != "" {
			s += ", " + k.town
		}
		out = append(out, fmt.Sprintf("%s (%d)", s, id))
	}
	if n > 5 {
		out = append(out, "…")
	}
	return fmt.Sprintf(lead, n) + ": " + strings.Join(out, "; ")
}

// unknown says that nobody is called so, and who comes closest.
func (c *CRM) unknown(_ context.Context, x *index, said string, ws []string) error {
	var near []int64
	for _, h := range x.near(ws, 3) {
		near = append(near, h.id)
	}
	if len(near) == 0 {
		return fault.New(404, "no-such-company",
			fmt.Sprintf("Eine Firma „%s“ gibt es hier nicht. | Auch keine, die ähnlich heißt. | Such sie mit einem anderen Wort, oder leg sie an.", said),
			fmt.Sprintf("There is no company “%s” here. | None with a similar name either. | Search with another word, or add it.", said)).Then("findCompanies")
	}
	return fault.New(404, "no-such-company",
		fmt.Sprintf("Eine Firma „%s“ gibt es hier nicht. | %s. | Nimm die Nummer, wenn eine davon gemeint ist.", said, x.list(near, 0, "Ähnlich heißen%.0d")),
		fmt.Sprintf("There is no company “%s” here. | %s. | Take the number if it is one of them.", said, x.list(near, 0, "Similar names%.0d"))).Then("findCompanies")
}

// notHere says that there is no such thing, and what became of it where the log knows.
func (c *CRM) notHere(ctx context.Context, table string, id int64, de, en, find string) error {
	e, ok := c.DB.Removed(ctx, table, id)
	if !ok || id == 0 {
		return fault.New(404, "gone",
			fmt.Sprintf("%s %d gibt es hier nicht. | Zu dieser Nummer gehört nichts. | Such nach dem Namen.", de, id),
			fmt.Sprintf("There is no %s %d here. | Nothing belongs to this number. | Search by name.", en, id)).Then(find)
	}
	what := words.T{De: e.TitleDe, En: e.TitleEn}
	day := store.Parse(e.At).In(c.Config.Zone)
	return fault.New(404, "gone",
		fmt.Sprintf("%s %d gibt es hier nicht mehr. | %s, %s: %s. | Such nach dem Namen.", de, id, day.Format("02.01.2006"), or(e.ByName, "von selbst"), join(what.De, e.Note)),
		fmt.Sprintf("The %s %d is no longer here. | %s, %s: %s. | Search by name.", en, id, day.Format("2006-01-02"), or(e.ByName, "by itself"), join(what.En, e.Note))).Then(find)
}

func join(a, b string) string {
	if b == "" {
		return a
	}
	return a + " (" + b + ")"
}
