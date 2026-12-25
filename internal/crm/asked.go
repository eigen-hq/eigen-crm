package crm

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/words"
)

// A sentence in the search, such as "alle Kunden in Hamburg über 1.000 € im Monat, mit denen seit Oktober
// niemand gesprochen hat", is taken apart into conditions. Rules read what people usually say. What is
// left over stays a word to look for, and on request a model reads the whole sentence once more.

const (
	howMuch = `(\d[\d.,']*)\s*(k\b|tsd\.?|tausend|thousand)?\s*(€|euros?\b|eur\b)?\s*(?:umsatz\s*|revenue\s*)?((?:im|pro|in|a|per|each|every|je|jeden|/)\s*(?:monat|month|jahr|year)\b|monatlich|jährlich|monthly|yearly|mtl\.?|p\.\s?[ma]\.)?`
	howMany = `(\d{1,3}|ein(?:em|er|en|es)?|zwei|drei|vier|fünf|sechs|acht|zwölf|a|an|one|two|three|four|five|six|eight|twelve)`
	since   = `(?:seit|since|vor|before|ab)\s+(?:dem\s+|the\s+|anfang\s+|mitte\s+|ende\s+|the\s+start\s+of\s+)?`
)

var (
	twoSums  = regexp.MustCompile(`(?i)(?:zwischen|between|von|from)\s+(\d[\d.,']*)\s*(?:€|euros?|eur|k)?\s*(?:und|and|bis|to|-|–)\s*` + howMuch)
	more     = regexp.MustCompile(`(?i)(?:über|ueber|mehr als|ab|mindestens|wenigstens|above|over|more than|at least|from|>=|>)\s*` + howMuch)
	less     = regexp.MustCompile(`(?i)(?:unter|weniger als|höchstens|maximal|bis zu|bis|below|under|less than|at most|up to|<=|<)\s*` + howMuch)
	sinceDay = regexp.MustCompile(`(?i)` + since + `(\d{1,2}\.\s?\d{1,2}\.(?:\s?\d{4}|\d{2})?|\d{4}-\d{2}-\d{2})`)
	sinceMon = regexp.MustCompile(`(?i)` + since + `(januar|january|februar|february|märz|maerz|march|april|mai|may|juni|june|juli|july|august|september|oktober|october|november|dezember|december)(?:\s+(\d{4}))?\b`)
	sinceNew = regexp.MustCompile(`(?i)` + since + `(20\d\d)\b`)
	halfYear = regexp.MustCompile(`(?i)(?:(?:seit|for|over|über|länger als|mehr als|in|im)\s+)?(?:einem\s+|dem\s+letzten\s+|the\s+last\s+|the\s+past\s+)?(?:halben|halbes|half\s+a|half)\s+(?:jahr|year)\b`)
	lasting  = regexp.MustCompile(`(?i)(?:(?:seit|schon|for|in|im|innerhalb|within|die|den|der|the)\s+)*(?:(?:mehr als|länger als|über|mindestens|more than|over|at least)\s+)?(?:(?:den|the)\s+)?(?:(?:letzten|letzter|last|past)\s+)?` + howMany + `\s+(tag|woche|monat|jahr|day|week|month|year)(?:en|e|n|s)?\b`)
	thisTime = regexp.MustCompile(`(?i)(?:in\s+|im\s+)?\b(?:dieses|diesem|diese|dieser|diesen|this)\s+(woche|monat|jahr|week|month|year)\b`)

	negates   = regexp.MustCompile(`(?i)\b(?:nicht|nichts|niemand|niemanden|kein|keine|keinen|keinem|nie|ohne|still|ruhig|eingeschlafen|nobody|no one|noone|not|never|none|no|without|quiet|silent|haven't|hasn't|didn't)\b`)
	talks     = regexp.MustCompile(`(?i)gesprochen|kontakt|gehört|gemeldet|telefoniert|geschrieben|besucht|spoken|contact|talked|heard|called|written|in touch|visited|spoke`)
	never     = regexp.MustCompile(`(?i)\b(?:noch\s+)?(?:nie|niemals|never)\b`)
	quiet     = regexp.MustCompile(`(?i)\b(?:still(?:e|en|er)?(?:\s+geworden)?|ruhig|eingeschlafen(?:e|en)?|(?:gone\s+)?quiet|silent)\b`)
	buyers    = regexp.MustCompile(`(?i)\b(?:(?:bestands|stamm)?kund(?:en|innen|in|e)|customers?|clients?)\b`)
	unsold    = regexp.MustCompile(`(?i)\b(?:interessent(?:en|innen|in)?|prospects?|leads?|(?:mit\s+)?(?:offene[nmr]?|laufende[nmr]?)\s+(?:geschäfte?n?|deals?)|(?:with\s+)?(?:an\s+)?open\s+deals?)\b`)
	offered   = regexp.MustCompile(`(?i)\b(?:(?:mit|im|ein|with|an)\s+)+(?:offene[nmr]?\s+|open\s+)?(?:angebot|offer|quote)\b`)
	given     = regexp.MustCompile(`(?i)\b(?:verloren(?:e|en)?|lost)\b`)
	mine      = regexp.MustCompile(`(?i)\b(?:meine[nrms]?|my|mine|(?:bei|von)\s+mir|(?:um\s+die\s+)?ich\s+(?:mich\s+)?(?:kümmere|betreue)|i\s+look\s+after)\b`)
	ownerless = regexp.MustCompile(`(?i)\b(?:ohne\s+(?:betreuer|jemanden|zuständige[nr]?|ansprechpartner\s+bei\s+uns)|(?:von\s+)?niemandem(?:\s+betreut(?:e|en)?)?|unbetreute?n?|unassigned|nobody\s+looks\s+after|looked\s+after\s+by\s+nobody|without\s+(?:an\s+owner|anyone))\b`)
	ahead     = regexp.MustCompile(`(?i)(?:€|\beur(?:os?)?)\s?(\d[\d.,']*\d|\d)(\s?(?:k|tausend|thousand)\b)?`)
	area      = regexp.MustCompile(`(?i)\b(?:plz|postleitzahl(?:engebiet)?|postleitzahlen|postcodes?|zip)\s*(?:mit\s+|gebiet\s+)?(\d{1,5})\b`)

	// holds are words that hold such a sentence together.
	holds = func() map[string]bool {
		m := map[string]bool{}
		for _, w := range strings.Fields(`alle aller allen alles all everyone everybody jeder jede jeden wer who whom which that die der das den dem deren denen dessen mit with wir we us uns our unsere unseren ihr euch hat haben habe hatte hatten has have had
			ist sind war waren is are was were wurde wurden gesprochen kontakt kontakten gehoert gemeldet telefoniert geschrieben besucht spoken spoke contact talked heard called written touch visited in im aus aus um from near bei beim to zu zum zur an am auf of
			niemand niemanden keiner kein keine keinen keinem nicht nichts nie noch schon mehr laenger als no one nobody not never any anyone yet und oder and or aber but auch also seit since vor before zuletzt letzten letzter letzte last the a an ein eine einen einem
			es it sie they them er he she zeig zeige zeigt mir show me list liste finde find such suche search gib give bitte please welche welcher welches firmen firma unternehmen companies company betriebe umsatz revenue wert worth monat month jahr year betreut betreute looked after
			geschaeft geschaefte deal deals uns etwas something bezahlen zahlen pay paying zahlt kaufen buy buying gerade right now zeit time lange long sich melden wieder again bei`) {
			m[w] = true
		}
		return m
	}()
)

// asked reads a sentence by rules. ok is false where it is no sentence but words to look for.
func (c *CRM) asked(ctx context.Context, x *index, w Which) (Which, bool) {
	s := " " + strings.Join(strings.Fields(w.Q), " ") + " "
	s = ahead.ReplaceAllString(s, "$1$2 €") // €1,000 is 1,000 €
	ok, now := false, time.Now().In(c.Config.Zone)
	took := func(re *regexp.Regexp) []string { // what it says is out of the sentence then
		at := re.FindStringSubmatchIndex(s)
		if at == nil {
			return nil
		}
		out := make([]string, len(at)/2)
		for i := range out {
			if at[2*i] >= 0 {
				out[i] = s[at[2*i]:at[2*i+1]]
			}
		}
		s = s[:at[0]] + " | " + s[at[1]:]
		ok = true
		return out
	}

	// Amounts, only where money or a stretch of time stands with the number.
	amount := func(re *regexp.Regexp) (g []string, times int64) {
		was, had := s, ok
		if g = took(re); g == nil {
			return nil, 0
		}
		n := len(g)
		if g[n-1] == "" && g[n-2] == "" && g[n-3] == "" {
			s, ok = was, had
			return nil, 0
		}
		times = 100
		if g[n-3] != "" {
			times *= 1000
		}
		if p := strings.ToLower(g[n-1]); strings.Contains(p, "mon") || strings.HasPrefix(p, "mtl") || strings.HasSuffix(p, "m.") {
			times *= 12
		}
		return g, times
	}
	if g, n := amount(twoSums); g != nil {
		w.AmountFrom, w.AmountTo = op.Cents(typedNumber(g[1])*n), op.Cents(typedNumber(g[2])*n)
	}
	if g, n := amount(more); g != nil {
		w.AmountFrom = op.Cents(typedNumber(g[1]) * n)
	}
	if g, n := amount(less); g != nil {
		w.AmountTo = op.Cents(typedNumber(g[1]) * n)
	}

	if w.Owner == "" && took(ownerless) != nil { // before its "nobody" is taken for one nobody spoke to
		w.Owner = op.Nobody
	}

	// Days. Whether it means spoken to since then or not is up to the rest of the sentence.
	no, spoke := negates.MatchString(s), talks.MatchString(s)
	if no || spoke {
		var from time.Time
		day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, now.Location()) }
		last := func(t time.Time) time.Time { // the last one of these there was
			if t.After(now) {
				return t.AddDate(-1, 0, 0)
			}
			return t
		}
		if g := took(sinceDay); g != nil {
			d, good := table.Writing{}.Day(strings.ReplaceAll(g[1], " ", ""))
			if !good {
				d, _ = table.Writing{}.Day(strings.ReplaceAll(g[1], " ", "") + strconv.Itoa(now.Year()))
			}
			if t, err := time.ParseInLocation(time.DateOnly, d, now.Location()); err == nil {
				from = last(t)
			}
		} else if g := took(sinceMon); g != nil {
			m, _ := table.Writing{}.Day("1. " + g[1] + " " + or(g[2], strconv.Itoa(now.Year())))
			if t, err := time.ParseInLocation(time.DateOnly, m, now.Location()); err == nil {
				from = last(t)
			}
		} else if g := took(sinceNew); g != nil {
			from = day(int(typedNumber(g[1])), 1, 1)
		} else if took(halfYear) != nil {
			from = now.AddDate(0, -6, 0)
		} else if g := took(lasting); g != nil {
			n := counted(g[1])
			switch strings.ToLower(g[2])[0] {
			case 't', 'd':
				from = now.AddDate(0, 0, -n)
			case 'w':
				from = now.AddDate(0, 0, -7*n)
			case 'm':
				from = now.AddDate(0, -n, 0)
			default:
				from = now.AddDate(-n, 0, 0)
			}
		} else if g := took(thisTime); g != nil {
			switch strings.ToLower(g[1])[0] {
			case 'w':
				from = now.AddDate(0, 0, -(int(now.Weekday())+6)%7)
			case 'm':
				from = day(now.Year(), now.Month(), 1)
			default:
				from = day(now.Year(), 1, 1)
			}
		}
		switch d := op.Day(from.Format(time.DateOnly)); {
		case from.IsZero():
		case no:
			w.LastBefore = d
		default:
			w.LastAfter = d
		}
	}

	if w.Owner == "" && took(mine) != nil {
		w.Owner = op.Whose(me(ctx))
	}
	if g := took(area); g != nil {
		w.City = g[1]
	}
	if w.Stage == "" {
		if took(offered) != nil {
			w.Stage = Offer
		} else if took(given) != nil {
			w.Stage = Lost
		}
	}
	if w.Only == "" {
		buy := took(buyers) != nil
		switch {
		case buy:
			w.Only = onlyCustomers
		case took(unsold) != nil:
			w.Only = onlyOpen
		}
		if w.LastBefore == "" && took(quiet) != nil {
			if w.Only == "" {
				w.Only = onlyQuiet
			} else {
				w.LastBefore = op.Day(now.AddDate(0, 0, -quietAfter).Format(time.DateOnly))
			}
		} else if w.LastBefore == "" && w.Only == "" && spoke && took(never) != nil {
			w.Only = onlyNever
		}
	}
	s = quiet.ReplaceAllString(s, " ") // said beside the day it counts from

	left := c.names(ctx, x, &w, strings.FieldsFunc(s, func(r rune) bool { return unicode.IsSpace(r) || strings.ContainsRune(`|,;()"„“”?!`, r) }), &ok)
	if !ok {
		return w, false
	}
	w.Q = strings.Join(left, " ")
	return w, true
}

// names finds towns, industries, details and colleagues among the words that are left, and gives back the rest.
func (c *CRM) names(ctx context.Context, x *index, w *Which, ws []string, ok *bool) (left []string) {
	folded := func(i int) string {
		if i < len(ws) {
			return table.Fold(ws[i])
		}
		return ""
	}
	towns, trades, keys := map[string]string{}, map[string]string{}, map[string]string{}
	values := map[string]map[string]string{}
	for _, k := range x.all {
		towns[table.Fold(k.town)] = k.town
		if t := strings.Fields(k.town); len(t) > 1 {
			towns[table.Fold(t[0])] = or(towns[table.Fold(t[0])], strings.Trim(t[0], ",-"))
		}
		trades[or(stem(table.Fold(k.trade)), table.Fold(k.trade))] = k.trade
	}
	for _, d := range x.filters().Details {
		keys[table.Fold(d.Key)] = d.Key
		values[d.Key] = map[string]string{}
		for _, v := range d.Values {
			values[d.Key][table.Fold(v.Name)] = v.Name
		}
	}
	delete(towns, "")
	delete(trades, "")
	team, _ := c.Auth.People(ctx)
next:
	for i := 0; i < len(ws); i++ {
		f := folded(i)
		if f == "" {
			continue
		}
		for n := min(3, len(ws)-i); n > 0; n-- { // the longest name first: Bad Homburg
			var whole string
			for j := range n {
				whole += folded(i + j)
			}
			if key := keys[whole]; key != "" {
				d := Detail{Key: key}
				if v := values[key][folded(i+n)]; v != "" {
					d.Value = v
					n++
				}
				w.Details, *ok = append(w.Details, d), true
				i += n - 1
				continue next
			}
			if t := towns[whole]; t != "" {
				w.City = strings.TrimPrefix(w.City+", "+t, ", ")
				i += n - 1
				continue next
			}
			if t := trades[or(stem(whole), whole)]; t != "" {
				w.Industry = strings.TrimPrefix(w.Industry+", "+t, ", ")
				i += n - 1
				continue next
			}
		}
		if w.Owner == "" { // von Ben, Bens Kunden, Ben's customers
			said := ws[i]
			if i == 0 || !slices.Contains([]string{"von", "bei", "by", "of", "with", "fuer", "for"}, folded(i-1)) {
				said, _ = strings.CutSuffix(strings.ReplaceAll(said, "’", ""), "s")
				said = strings.TrimSuffix(said, "'")
				if said == ws[i] {
					said = ""
				}
			}
			if ps := op.Whom(team, said); said != "" && len(ps) == 1 && len(f) > 2 {
				w.Owner, *ok = op.Whose(ps[0].Sub), true
				if n := len(left); n > 0 && slices.Contains([]string{"von", "bei", "by", "of", "with", "fuer", "for"}, table.Fold(left[n-1])) {
					left = left[:n-1]
				}
				continue
			}
		}
		if !holds[f] && !asides[f] {
			left = append(left, strings.Trim(ws[i], ".:"))
		}
	}
	return left
}

// typedNumber is a whole number as people type it: 1.000, 1,000 and 1000.
func typedNumber(s string) int64 {
	n, _ := strconv.ParseInt(strings.NewReplacer(".", "", ",", "", "'", "").Replace(strings.TrimRight(s, ".,'")), 10, 64)
	return n
}

func counted(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	s = strings.ToLower(s)
	for n, ws := range [][]string{2: {"zwei", "two"}, 3: {"drei", "three"}, 4: {"vier", "four"}, 5: {"fünf", "five"}, 6: {"sechs", "six"}, 8: {"acht", "eight"}, 12: {"zwölf", "twelve"}} {
		if slices.Contains(ws, s) {
			return n
		}
	}
	return 1
}

// wish is what a model makes of a sentence.
type wish struct {
	Only        string   `json:"only" jsonschema:"customers, open (a deal under way), quiet, never (no contact on record), or empty"`
	Stage       string   `json:"stage" jsonschema:"found, contacted, talking, offer, won, lost, or empty"`
	Colleague   string   `json:"colleague" jsonschema:"the name of the colleague of ours who looks after them, me for the one who asks, nobody, or empty"`
	Cities      []string `json:"cities" jsonschema:"those of the known towns that are meant, also by a region: the north"`
	Industries  []string `json:"industries" jsonschema:"those of the known industries that are meant"`
	AmountFrom  int64    `json:"amountFrom" jsonschema:"in whole euros a year; 0: not said"`
	AmountTo    int64    `json:"amountTo" jsonschema:"in whole euros a year; 0: not said"`
	NoneSince   string   `json:"noneSince" jsonschema:"they mean those without any contact since this day, 2026-01-31, or empty"`
	SpokenSince string   `json:"spokenSince" jsonschema:"they mean those with some contact since this day, or empty"`
	Details     []Detail `json:"details" jsonschema:"known details that are meant, with one of their known values"`
	Words       []string `json:"words" jsonschema:"words of the sentence that are a name or a thing to look for and fit none of the above"`
}

// Understood is a sentence as conditions.
type Understood struct {
	Which      Which       `json:"which"`
	Conditions []Condition `json:"conditions" jsonschema:"the same in words"`
}

// inText tells whether every word of what the model gave is in the sentence.
func inText(text, given string) bool {
	in := wants(text)
	return !slices.ContainsFunc(wants(given), func(w string) bool { return !slices.Contains(in, w) })
}

// understands reads the sentence with a model, where the rules leave words over. What it answers counts
// only as far as it is something that is here.
func (c *CRM) understands(ctx context.Context, text string) (Understood, error) {
	x, err := c.everyone(ctx)
	if err != nil {
		return Understood{}, err
	}
	w, ok := c.asked(ctx, x, Which{Q: text})
	if (ok && w.Q == "") || !c.AI.Ready() {
		return Understood{w, c.says(ctx, w)}, nil
	}
	f, now := x.filters(), time.Now().In(c.Config.Zone)
	names := func(cs []Counted) string {
		var out []string
		for _, v := range cs {
			out = append(out, v.Name)
		}
		return strings.Join(out, "; ")
	}
	var known strings.Builder
	known.WriteString("Today: " + now.Format("Monday, 2006-01-02") + "\nTowns: " + names(f.Cities) + "\nIndustries: " + names(f.Industries) + "\nDetails:\n")
	for _, d := range f.Details {
		known.WriteString("- " + d.Key + ": " + names(d.Values) + "\n")
	}
	team, err := c.Auth.People(ctx)
	if err != nil {
		return Understood{}, err
	}
	known.WriteString("Colleagues: ")
	for _, p := range team {
		known.WriteString(p.Name + "; ")
	}
	a, err := ai.Ask[wish](ctx, c.AI, ai.Req{What: "search", Model: c.AI.Fast, Effort: "low", Msgs: []ai.Msg{
		{Role: "system", Text: "Somebody wants to see a part of their customers and says which in one sentence. Turn it into conditions. Take only what the sentence says, and leave everything else empty. Towns, industries and details only from the lists.\n\n" + known.String()},
		{Role: "user", Text: text}}})
	if err != nil {
		return Understood{}, err
	}
	w = Which{Only: Only(a.Only), Stage: Stage(a.Stage), AmountFrom: op.Cents(a.AmountFrom * 100), AmountTo: op.Cents(a.AmountTo * 100)}
	if !slices.Contains(onlys, w.Only) {
		w.Only = ""
	}
	if w.Stage.rank() < 0 {
		w.Stage = ""
	}
	here := func(vs []string, known []Counted) string {
		var out []string
		for _, k := range known {
			if slices.ContainsFunc(vs, func(v string) bool { return table.Fold(v) == table.Fold(k.Name) }) {
				out = append(out, k.Name)
			}
		}
		return strings.Join(out, ", ")
	}
	w.City, w.Industry = here(a.Cities, f.Cities), here(a.Industries, f.Industries)
	switch who := op.Whom(team, a.Colleague); {
	case a.Colleague == "nobody":
		w.Owner = op.Nobody
	case a.Colleague == "me":
		w.Owner = op.Whose(me(ctx))
	case len(who) == 1:
		w.Owner = op.Whose(who[0].Sub)
	}
	for to, d := range map[*op.Day]string{&w.LastBefore: a.NoneSince, &w.LastAfter: a.SpokenSince} {
		if t := store.Parse(d); !t.IsZero() && t.Before(now) {
			*to = op.Day(t.Format(time.DateOnly))
		}
	}
	for _, d := range a.Details {
		if i := slices.IndexFunc(f.Details, func(k OwnDetail) bool { return table.Fold(k.Key) == table.Fold(d.Key) }); i >= 0 {
			v := here([]string{d.Value}, f.Details[i].Values)
			if v == "" && d.Value != "" {
				if v = d.Value; !inText(text, v) {
					continue
				}
			}
			w.Details = append(w.Details, Detail{Key: f.Details[i].Key, Value: v})
		}
	}
	for _, s := range a.Words {
		if inText(text, s) {
			w.Q = strings.TrimSpace(w.Q + " " + s)
		}
	}
	return Understood{w, c.says(ctx, w)}, nil
}

func (c *CRM) searching() {
	op.Add(c.R, op.Op{Name: "getFilters", Kind: op.Read, Rare: true, Title: words.T{De: "Woran man Kunden unterscheidet", En: "What tells customers apart"},
		About: "What the companies here can be narrowed down by: towns, industries and details of our own (a segment, a number of machines), each with how many have it. For the fields of findCompanies, prepareToMany and exportCustomers."},
		func(ctx context.Context, _ none) (Filters, error) {
			x, err := c.everyone(ctx)
			if err != nil {
				return Filters{}, err
			}
			return x.filters(), nil
		})
	type sentence struct {
		Text string `json:"text"`
	}
	op.Add(c.R, op.Op{Name: "understandSearch", Kind: op.Read, Rare: true, Title: words.T{De: "Suche verstanden", En: "Understood a search"},
		About:  "Turns a sentence into the fields of findCompanies.",
		Closed: "An AI fills in the fields of findCompanies by itself."},
		func(ctx context.Context, in sentence) (Understood, error) { return c.understands(ctx, in.Text) })
}
