package crm

import (
	"cmp"
	"context"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
)

// Which says which companies are meant. The list, a message to many and the spreadsheet take the same
// one, so whoever sees a list writes to exactly those in it.
type Which struct {
	Q          string   `json:"text,omitempty" also:"q" jsonschema:"words in any order, all of them have to fit: name, people there, town, street, postcode or its beginning, industry, domain, phone number, what we know. Or a sentence, such as customers in Hamburg above 1.000 € a month; the fields below are surer"`
	Only       Only     `json:"only,omitempty" jsonschema:"customers: they buy from us. open: a deal is under way, not yet won or lost. quiet: no contact for 31 days, lost ones left out. never: no contact on record. Left out: all"`
	Stage      Stage    `json:"stage,omitempty" jsonschema:"their most important deal is at this stage"`
	Owner      op.Whose `json:"owner,omitempty" jsonschema:"a colleague's name or me: those they look after; nobody: those without anyone"`
	City       string   `json:"city,omitempty" jsonschema:"their town, or the beginning of their postcode; with commas: any of these. A part of a town, such as Altona, only by its postcodes"`
	Industry   string   `json:"industry,omitempty" jsonschema:"one of getFilters; with commas: any of these"`
	AmountFrom op.Cents `json:"amountFrom,omitempty" jsonschema:"at least this much a year, in cents or with the currency: 1.000 € a month is 1200000 or 12.000 €. It is what was agreed, not what was invoiced"`
	AmountTo   op.Cents `json:"amountTo,omitempty" jsonschema:"at most this much a year, in cents or with the currency"`
	LastBefore op.Day   `json:"lastBefore,omitempty" jsonschema:"no contact from this day on"`
	LastAfter  op.Day   `json:"lastAfter,omitempty" jsonschema:"some contact on or after this day"`
	Details    []Detail `json:"details,omitempty" jsonschema:"details of our own, from getFilters"`
}

// Detail is something many companies have, such as a segment or how many machines.
type Detail struct {
	Key   string `json:"key"`
	Value string `json:"value,omitempty" jsonschema:"left out: it is known at all"`
}

// Condition is one part of a Which in words, for a person who wants to see what counts, or take it off.
type Condition struct {
	Field string `json:"field" jsonschema:"the field it stands in; details/2 is the second detail"`
	Says  string `json:"says"`
}

// buys is who a customer is: something won with them runs, also while they talk about the next thing. Whoever
// stopped was one.
const buys = `stage='won'`

// where is the condition on the columns of companyCols.
func (o Only) where() string {
	switch o {
	case onlyCustomers:
		return buys
	case onlyOpen:
		return `(stage IN ('found','contacted','talking','offer') OR beside<>'')`
	case onlyQuiet:
		return `stage<>'lost' AND last_at<>'' AND last_at<'` + store.Time(time.Now().AddDate(0, 0, -quietAfter)) + `'`
	case onlyNever:
		return `last_at=''`
	}
	return `1`
}

// chosen are the companies somebody meant, in the order one shows them.
type chosen struct {
	Which           // as it was understood
	ids     []int64 // the best first, else the latest contact
	how     map[int64]string
	words   []string
	rest    map[int64][]string // where only some of the words stand
	read    bool               // q was a sentence
	near    bool               // nobody has this phone number, but it is an extension of these offices
	unknown int                // those that would fit too, if one knew when the last contact was
}

// choose finds them.
func (c *CRM) choose(ctx context.Context, in Which) (chosen, error) {
	out := chosen{Which: in, how: map[int64]string{}}
	x, err := c.everyone(ctx)
	if err != nil {
		return out, err
	}
	var hits []hit
	if out.Q = strings.TrimSpace(in.Q); out.Q != "" {
		if hits, err = c.seekAll(ctx, x, &out); err != nil {
			return out, err
		}
		if !slices.ContainsFunc(hits, func(h hit) bool { return h.sure }) { // nobody is called that: it may be a sentence
			if w, ok := c.asked(ctx, x, out.Which); ok {
				out, hits = chosen{Which: w, how: map[int64]string{}, read: true}, nil
				if out.Q != "" {
					if hits, err = c.seekAll(ctx, x, &out); err != nil {
						return out, err
					}
				}
			}
		}
	}
	if out.City != "" || out.Industry != "" || len(out.Details) > 0 {
		hits = slices.DeleteFunc(hits, func(h hit) bool { return !out.Which.suits(&x.all[x.at[h.id]]) })
		if out.Q == "" {
			for i := range x.all {
				if out.Which.suits(&x.all[i]) {
					hits = append(hits, hit{id: x.all[i].id})
				}
			}
		}
	}
	where, args := out.Which.where(c.Config.Zone)
	rank := map[int64]int{}
	if out.Q != "" || out.City != "" || out.Industry != "" || len(out.Details) > 0 {
		ids := make([]int64, len(hits))
		for i, h := range hits {
			ids[i], rank[h.id], out.how[h.id] = h.id, h.score, h.how
		}
		where = append(where, `id IN (`+those(ids)+`)`)
	}
	from := `FROM (` + companyCols + `) WHERE ` + strings.Join(append(where, `1`), ` AND `)
	latest := ` ORDER BY CASE last_at WHEN '' THEN at ELSE last_at END DESC, id DESC`
	if out.LastBefore == "" {
		out.ids, err = store.All[int64](ctx, c.DB, `SELECT id `+from+latest, args...)
	} else {
		type row struct {
			ID   int64  `json:"id"`
			Last string `json:"last"`
		}
		var rows []row
		rows, err = store.All[row](ctx, c.DB, `SELECT id, last_at AS last `+from+latest, args...)
		for _, r := range rows {
			if r.Last == "" {
				out.unknown++
			} else {
				out.ids = append(out.ids, r.ID)
			}
		}
	}
	if len(rank) > 0 {
		slices.SortStableFunc(out.ids, func(a, b int64) int { return cmp.Compare(rank[b], rank[a]) })
	}
	return out, err
}

// onlyWords says that nothing but words is asked for.
func (w Which) onlyWords() bool {
	w.Q = ""
	return reflect.DeepEqual(w, Which{}) || reflect.DeepEqual(w, Which{Details: []Detail{}})
}

// where is the part of the conditions that the database answers.
func (w Which) where(zone *time.Location) (where []string, args []any) {
	add := func(s string, as ...any) { where, args = append(where, s), append(args, as...) }
	start := func(d op.Day) string {
		t, _ := time.ParseInLocation(time.DateOnly, string(d), zone)
		return store.Time(t)
	}
	if w.Only != "" {
		add(w.Only.where())
	}
	if w.Stage != "" {
		add(`(stage=? OR beside=?)`, string(w.Stage), string(w.Stage))
	}
	switch w.Owner {
	case "":
	case op.Nobody:
		add(`owner=''`)
	default:
		add(`owner=?`, string(w.Owner))
	}
	const yearly = `CASE per WHEN 'month' THEN 12*amount ELSE amount END`
	if w.AmountFrom > 0 {
		add(yearly+`>=?`, w.AmountFrom)
	}
	if w.AmountTo > 0 {
		add(yearly+`<=?`, w.AmountTo)
	}
	if w.LastBefore != "" { // '' is before every day: whoever is not known to have been spoken to is counted apart
		add(`last_at<?`, start(w.LastBefore))
	}
	if w.LastAfter != "" {
		add(`last_at>=?`, start(w.LastAfter))
	}
	return where, args
}

var anyOf = regexp.MustCompile(`\s*(?:[,;/]|\s(?:oder|or|und|and)\s)\s*`)

// suits is the part of the conditions that is told by the words of a company.
func (w Which) suits(k *findable) bool {
	in := func(said string, at spot) bool {
		return said == "" || slices.ContainsFunc(anyOf.Split(said, -1), func(one string) bool {
			ws := wants(one)
			return len(ws) > 0 && !slices.ContainsFunc(ws, func(w string) bool {
				if p, n := k.best(w, func(p *part) bool { return p.at == at }); p != nil && (n-weight[at] > 1 || at == inTrade) {
					return false
				}
				s := stem(w)
				p, _ := k.best(or(s, w), func(p *part) bool { return p.at == at })
				return at == inTown || s == "" || p == nil
			})
		})
	}
	if !in(w.City, inTown) || !in(w.Industry, inTrade) {
		return false
	}
	for _, d := range w.Details {
		key, value := table.Fold(cleanKey(d.Key)), table.Fold(d.Value)
		if !slices.ContainsFunc(k.detail, func(h detail) bool {
			return table.Fold(h.key) == key && (value == "" || table.Fold(h.value) == value || len(value) > 2 && strings.Contains(table.Fold(h.value), value))
		}) {
			return false
		}
	}
	return true
}

// seekAll looks for the words, or for whoever has a phone number.
func (c *CRM) seekAll(ctx context.Context, x *index, out *chosen) ([]hit, error) {
	callers, near, ok, err := c.callers(ctx, out.Q)
	if err != nil {
		return nil, err
	}
	out.words = wants(out.Q)
	hits, rest := x.search(out.words)
	out.rest = rest
	if !ok {
		return hits, nil
	}
	if len(hits) > 0 && near { // 22041 is a postcode before it is an extension somewhere
		return hits, nil
	}
	out.near, out.rest = near, nil
	for _, p := range callers {
		if !slices.ContainsFunc(hits, func(h hit) bool { return h.id == p.company }) {
			hits = append(hits, hit{id: p.company, score: 1})
		}
	}
	return hits, nil
}

// says puts the conditions into words, each for itself.
func (c *CRM) says(ctx context.Context, w Which) []Condition {
	out := []Condition{}
	add := func(field, de, en string) { out = append(out, Condition{field, said(ctx, de, en)}) }
	switch w.Only {
	case onlyCustomers:
		add("only", "Kunden", "Customers")
	case onlyOpen:
		add("only", "mit offenem Geschäft", "with an open deal")
	case onlyQuiet:
		add("only", "still seit über einem Monat", "quiet for more than a month")
	case onlyNever:
		add("only", "noch kein Kontakt", "no contact yet")
	}
	if w.Stage != "" {
		add("stage", stageWord(who.With(ctx, who.Person{Lang: "de"}), w.Stage), stageWord(who.With(ctx, who.Person{Lang: "en"}), w.Stage))
	}
	switch w.Owner {
	case "":
	case op.Nobody:
		add("owner", "von niemandem betreut", "looked after by nobody")
	case op.Whose(me(ctx)):
		add("owner", "von dir betreut", "looked after by you")
	default:
		n := c.somebody(ctx, string(w.Owner))
		add("owner", "betreut von "+n, "looked after by "+n)
	}
	if w.City != "" {
		add("city", map[bool]string{true: "PLZ ", false: "in "}[digit(w.City)]+w.City, map[bool]string{true: "postcode ", false: "in "}[digit(w.City)]+w.City)
	}
	if w.Industry != "" {
		add("industry", "Branche "+w.Industry, "Industry "+w.Industry)
	}
	switch from, to := inYear(ctx, int64(w.AmountFrom)), inYear(ctx, int64(w.AmountTo)); {
	case w.AmountFrom > 0 && w.AmountTo > 0:
		add("amount", from+" bis "+to, from+" to "+to)
	case w.AmountFrom > 0:
		add("amount", "ab "+from, "from "+from)
	case w.AmountTo > 0:
		add("amount", "bis "+to, "up to "+to)
	}
	if w.LastBefore != "" {
		add("lastBefore", "kein Kontakt seit "+dayWord(ctx, w.LastBefore), "no contact since "+dayWord(ctx, w.LastBefore))
	}
	if w.LastAfter != "" {
		add("lastAfter", "Kontakt seit "+dayWord(ctx, w.LastAfter), "contact since "+dayWord(ctx, w.LastAfter))
	}
	for i, d := range w.Details {
		s := cleanKey(d.Key)
		if d.Value != "" {
			s += ": " + d.Value
		}
		add(fmt.Sprintf("details/%d", i+1), s, s)
	}
	if w.Q != "" {
		add("text", "„"+w.Q+"“", "“"+w.Q+"”")
	}
	return out
}

// inYear is an amount for a year, and for a month where that is how one counts it.
func inYear(ctx context.Context, cents int64) string {
	if cents%1200 == 0 {
		return shortEuros(ctx, cents/12) + said(ctx, " im Monat", " a month")
	}
	return shortEuros(ctx, cents) + said(ctx, " im Jahr", " a year")
}

func shortEuros(ctx context.Context, cents int64) string {
	s := strings.NewReplacer(" Euro", " €", " euros", " €").Replace(inEuros(ctx, cents))
	return s
}

func dayWord(ctx context.Context, d op.Day) string {
	t, err := time.Parse(time.DateOnly, string(d))
	if err != nil {
		return string(d)
	}
	return said(ctx, itoa(t.Day())+". "+germanMonths[t.Month()-1]+" "+t.Format("2006"), t.Format("2 January 2006"))
}

// spelled is the whole set in one phrase: Kunden, in Hamburg, ab 1.000 € im Monat.
func (c *CRM) spelled(ctx context.Context, w Which) string {
	var out []string
	for _, s := range c.says(ctx, w) {
		out = append(out, s.Says)
	}
	s := strings.Join(out, ", ")
	if w.Only != onlyCustomers {
		s = strings.TrimSuffix(said(ctx, "Alle", "Everyone")+", "+s, ", ")
	} else {
		s = said(ctx, "Alle ", "All ") + strings.Replace(s, "Customers", "customers", 1)
	}
	return s
}

// cleanKey is a detail's name without what another program put around it: Organization - Segment is Segment.
func cleanKey(k string) string {
	k = strings.Join(strings.Fields(strings.ReplaceAll(k, "_", " ")), " ")
	if g := wrapped.FindStringSubmatch(k); g != nil {
		k = g[1]
	}
	return k
}

var wrapped = regexp.MustCompile(`(?i)^(?:organi[sz]ation|firma|company|account|deal|person|contact|kontakt|lead|unternehmen)\s*(?:-|–|:|/|\.)\s*(\S.*)$`)

// severalHave is how many companies have to have a detail before it is one of ours and no loose remark.
const severalHave = 3

// Filters are what the companies here can be told apart by.
type Filters struct {
	Cities     []Counted   `json:"cities"`
	Industries []Counted   `json:"industries"`
	Details    []OwnDetail `json:"details" jsonschema:"details that several companies have, those of most companies first"`
}

// Counted is a value and how many have it.
type Counted struct {
	Name string `json:"name"`
	N    int    `json:"n"`
}

// OwnDetail is a detail of our own with what stands in it.
type OwnDetail struct {
	Key    string    `json:"key"`
	N      int       `json:"n" jsonschema:"how many companies have it"`
	Values []Counted `json:"values" jsonschema:"the most frequent ones; empty: nearly everyone has something else there"`
}

// counts adds up under one name what is written in several ways: Hotel, HOTEL and hotel.
type counts struct {
	at  map[string]int
	all []Counted
}

func (t *counts) add(s string) {
	f := table.Fold(s)
	if f == "" {
		return
	}
	if t.at == nil {
		t.at = map[string]int{}
	}
	i, ok := t.at[f]
	if !ok {
		i = len(t.all)
		t.at[f], t.all = i, append(t.all, Counted{Name: strings.TrimSpace(s)})
	}
	t.all[i].N++
}

func (t *counts) top(n int) []Counted {
	slices.SortStableFunc(t.all, func(a, b Counted) int { return cmp.Compare(b.N, a.N) })
	t.at = nil
	return t.all[:min(len(t.all), n)]
}

// filters are worked out once for as long as nothing changes.
func (x *index) filters() Filters {
	x.once.Do(func() { x.has = x.countAll() })
	return x.has
}

// own is the clean name of a detail several companies have; empty: it is a loose remark.
func (x *index) own(key string) (string, int) {
	f := table.Fold(cleanKey(key))
	i := slices.IndexFunc(x.filters().Details, func(d OwnDetail) bool { return table.Fold(d.Key) == f })
	if i < 0 {
		return "", i
	}
	return x.has.Details[i].Key, i
}

func (x *index) countAll() Filters {
	var towns, trades counts
	keys, values := counts{}, map[string]*counts{}
	for _, k := range x.all {
		towns.add(k.town)
		trades.add(k.trade)
		seen := map[string]bool{}
		for _, d := range k.detail {
			f := table.Fold(d.key)
			if !seen[f] {
				seen[f] = true
				keys.add(d.key)
			}
			if values[f] == nil {
				values[f] = &counts{}
			}
			values[f].add(d.value)
		}
	}
	out := Filters{Cities: towns.top(40), Industries: trades.top(40), Details: []OwnDetail{}}
	for _, k := range keys.top(200) {
		if k.N < severalHave || len(out.Details) == 40 {
			break
		}
		d := OwnDetail{Key: k.Name, N: k.N, Values: values[table.Fold(k.Name)].top(12)}
		if d.Values[0].N < 2 || len([]rune(d.Values[0].Name)) > 40 { // everyone has another one: a number, a sentence
			d.Values = []Counted{}
		}
		out.Details = append(out.Details, d)
	}
	return out
}
