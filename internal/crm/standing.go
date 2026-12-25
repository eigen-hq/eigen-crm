package crm

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// How do we stand? Everything here is counted: from amounts, stages, days
// and what became of the deals before. The page and the agent read the same
// numbers.

// Chance is how many deals at a stage become customers.
type Chance struct {
	Stage   Stage `json:"stage"`
	Percent int   `json:"percent"`
	Learned bool  `json:"learned" jsonschema:"counted from their own closed deals; false: a usual value, until enough are closed"`
	Of      int   `json:"of" jsonschema:"how many closed deals had got this far"`
	Days    int   `json:"days" jsonschema:"how long a deal usually stays at this stage"`
}

// Coming is one month of what comes in.
type Coming struct {
	Month string `json:"month" jsonschema:"2026-12"`
	// What customers pay already, and what was won once in this month.
	Sure int64 `json:"sure" jsonschema:"from customers they have, in cents"`
	// Beyond that, from open deals: in eight of ten cases it lies between low and high.
	Low    int64   `json:"low" jsonschema:"on top from open deals, the careful number, in cents"`
	Likely int64   `json:"likely" jsonschema:"on top, on average"`
	High   int64   `json:"high" jsonschema:"on top, if it goes well"`
	Deals  []Share `json:"deals" jsonschema:"the open deals that would be decided in this month, the weightiest first, at most twelve"`
	More   int     `json:"more,omitempty" jsonschema:"further ones beyond those"`
}

// Share is an open deal with its chance.
type Share struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	Web       string `json:"web,omitempty" jsonschema:"their website, for the logo"`
	Amount    int64  `json:"amount" jsonschema:"in cents"`
	Per       Per    `json:"per"`
	Percent   int    `json:"percent"`
	On        string `json:"on" jsonschema:"when it is likely decided"`
	Said      bool   `json:"said" jsonschema:"they named that day; false: reckoned from how long deals usually take"`
}

// Moved is a deal that went on lately.
type Moved struct {
	Deal Deal   `json:"deal"`
	From Stage  `json:"from,omitempty" jsonschema:"absent: new"`
	At   string `json:"at"`
}

// Stuck is a deal that stands longer than usual.
type Stuck struct {
	Deal  Deal `json:"deal"`
	Days  int  `json:"days" jsonschema:"at this stage"`
	Usual int  `json:"usual"`
}

// Past is a month that was.
type Past struct {
	Month string `json:"month"`
	Won   int64  `json:"won" jsonschema:"in cents, counted for a year"`
	Wins  int    `json:"wins"`
	Lost  int    `json:"lost"`
	Deals []Was  `json:"deals" jsonschema:"those it was, the biggest first, at most twelve"`
}

// Was is a deal that is decided.
type Was struct {
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	Web       string `json:"web,omitempty" jsonschema:"their website, for the logo"`
	Won       bool   `json:"won"`
	Amount    int64  `json:"amount" jsonschema:"in cents, counted for a year"`
}

// Because is a reason with the deals it decided.
type Because struct {
	Reason string `json:"reason"`
	Won    bool   `json:"won"`
	Count  int    `json:"count" jsonschema:"how many deals it decided"`
	Deals  []Deal `json:"deals" jsonschema:"the latest of them"`
}

// Outlook answers how business stands. What answers most stands first, and no
// list is long: the agent reads it whole.
type Outlook struct {
	Low     int64     `json:"low" jsonschema:"what the open deals bring in a year, the careful number, in cents"`
	Likely  int64     `json:"likely" jsonschema:"the same, on average"`
	High    int64     `json:"high" jsonschema:"the same, if it goes well"`
	Without int       `json:"without" jsonschema:"open deals without an amount: they are missing in the numbers"`
	Before  int64     `json:"before" jsonschema:"what was won in a month on average before this one, for a year"`
	Chances []Chance  `json:"chances"`
	Coming  []Coming  `json:"coming" jsonschema:"this month and the next five"`
	Stuck   []Stuck   `json:"stuck" jsonschema:"the twelve that stand longest, longest first"`
	Moved   []Moved   `json:"moved" jsonschema:"what moved in the last seven days, newest first, at most twelve"`
	Months  []Past    `json:"months" jsonschema:"this month and the six before, oldest first"`
	Usual   []string  `json:"usual" jsonschema:"reasons to pick from for a lost deal: those used here first"`
	Why     []Because `json:"why" jsonschema:"what decided the deals of the last twelve months, the most frequent first"`
	Unsaid  []Deal    `json:"unsaid" jsonschema:"lost lately and nobody has said why"`
}

const atMost = 12 // deals in one list

// So many closed deals, and so many steps from one stage to the next, say more than a rule of thumb.
const learnFrom, paceFrom = 8, 5

// usualChances are what holds for most until their own deals say more: percent, and days at the stage.
var usualChances = map[Stage][2]int{Found: {5, 30}, Contacted: {10, 21}, Talking: {30, 30}, Offer: {60, 21}}

func (c *CRM) standing() {
	op.Add(c.R, op.Op{Name: "getOutlook", Kind: op.Read, Title: words.T{De: "Ansehen, wie es steht", En: "See how business stands"},
		About: "How do we stand: what is likely to come in by month as an honest range, the chance per stage, what moved in the last week, what is stuck and since when, won and lost with the reasons, and this month beside the ones before. All counted from the deals: use these numbers as they are, always say the range, never add up your own."},
		func(ctx context.Context, _ none) (Outlook, error) { return c.outlook(ctx) })
}

type stepped struct {
	DealID int64  `json:"dealId" db:"deal_id"`
	At     string `json:"at"`
	Stage  Stage  `json:"stage"`
}

func (c *CRM) outlook(ctx context.Context) (Outlook, error) {
	var o Outlook
	deals, err := store.All[Deal](ctx, c.DB, dealCols+`ORDER BY d.stage_at DESC`)
	if err != nil {
		return o, err
	}
	steps, err := store.All[stepped](ctx, c.DB, `SELECT deal_id, at, stage FROM x_step ORDER BY deal_id, at`)
	if err != nil {
		return o, err
	}
	path := map[int64][]stepped{}
	for _, s := range steps {
		path[s.DealID] = append(path[s.DealID], s)
	}
	for i := range deals {
		deals[i].Warmth = warmth(deals[i].LastAt, deals[i].Stage)
	}
	now := time.Now().In(c.Config.Zone)
	o.Chances = chances(deals, path, now)
	o.coming(deals, now)
	o.lately(deals, path, now)
	o.past(deals, now)
	o.reasons(deals, c.Lang(), now)
	return o, nil
}

// chances counts, for each stage, how many of the closed deals that got this far were won. Deals of the last two years count.
func chances(deals []Deal, path map[int64][]stepped, now time.Time) []Chance {
	won, all, days := map[Stage]int{}, map[Stage]int{}, map[Stage][]int{}
	for _, d := range deals {
		p := path[d.ID]
		far := -1
		for i, s := range p {
			if s.Stage != Won && s.Stage != Lost {
				far = max(far, s.Stage.rank())
				if i+1 < len(p) && (p[i+1].Stage.rank() > s.Stage.rank()) && p[i+1].Stage != Lost {
					days[s.Stage] = append(days[s.Stage], int(store.Parse(p[i+1].At).Sub(store.Parse(s.At)).Hours()/24+.5))
				}
			}
		}
		if d.Stage != Won && d.Stage != Lost || store.Parse(d.StageAt).Before(now.AddDate(-2, 0, 0)) {
			continue
		}
		for _, s := range Stages[:4] {
			if s.Stage.rank() <= far {
				all[s.Stage]++
				if d.Stage == Won {
					won[s.Stage]++
				}
			}
		}
	}
	var out []Chance
	for _, s := range Stages[:4] {
		k := Chance{Stage: s.Stage, Percent: usualChances[s.Stage][0], Days: usualChances[s.Stage][1], Of: all[s.Stage]}
		if k.Of >= learnFrom { // never quite sure, never quite hopeless
			k.Percent, k.Learned = min(95, max(3, int(math.Round(100*float64(won[s.Stage])/float64(k.Of))))), true
		}
		if ds := days[s.Stage]; len(ds) >= paceFrom {
			slices.Sort(ds)
			k.Days = max(3, ds[len(ds)/2])
		}
		out = append(out, k)
	}
	return out
}

func (o *Outlook) chance(s Stage) Chance {
	for _, k := range o.Chances {
		if k.Stage == s {
			return k
		}
	}
	return Chance{}
}

// decides reckons when an open deal is decided: on the day they named, else after as long as deals usually take from here.
func (o *Outlook) decides(d Deal, now time.Time) (time.Time, bool) {
	if t := store.Parse(d.CloseOn); !t.IsZero() {
		if t.Before(now) { // the day has passed and nobody has decided: soon, then
			return now.AddDate(0, 0, 14), false
		}
		return t, true
	}
	left, at := 0, now
	for _, k := range o.Chances {
		if k.Stage.rank() == d.Stage.rank() {
			left += max(k.Days/2, k.Days-int(now.Sub(store.Parse(d.StageAt)).Hours()/24))
		} else if k.Stage.rank() > d.Stage.rank() {
			left += k.Days
		}
	}
	if t := store.Parse(d.RestUntil); t.After(now) {
		at = t
	}
	return at.AddDate(0, 0, left), false
}

// monthly is what an amount brings in each month; once is what it brings one time.
func monthly(amount *int64, per Per) (each, once int64) {
	switch {
	case amount == nil:
		return 0, 0
	case per == Monthly:
		return *amount, 0
	case per == Yearly:
		return *amount / 12, 0
	}
	return 0, *amount
}

// bet is something that comes with a chance.
type bet struct {
	amount int64
	chance float64
}

// spread is what bets come to: the careful number (nine times of ten it is more), the average, and the hopeful one.
// It goes through all outcomes, on a scale of a thousand steps.
func spread(bets []bet) (low, likely, high int64) {
	var sum int64
	var mean float64
	for _, b := range bets {
		sum += b.amount
		mean += float64(b.amount) * b.chance
	}
	if sum == 0 {
		return 0, 0, 0
	}
	const n = 1000
	odds := make([]float64, n+1)
	odds[0] = 1
	for _, b := range bets {
		k := int(math.Round(float64(b.amount) / float64(sum) * n))
		for i := n; i >= 0; i-- {
			p := odds[i] * (1 - b.chance)
			if i >= k {
				p += odds[i-k] * b.chance
			}
			odds[i] = p
		}
	}
	at := func(q float64) int64 {
		var seen float64
		for i, p := range odds {
			if seen += p; seen >= q-1e-9 {
				return int64(math.Round(float64(i) / n * float64(sum)))
			}
		}
		return sum
	}
	return at(.1), int64(math.Round(mean)), at(.9)
}

func (o *Outlook) coming(deals []Deal, now time.Time) {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	months := make([][]bet, 6)
	o.Coming = make([]Coming, 6)
	month := func(t time.Time) int { return (t.Year()-first.Year())*12 + int(t.Month()) - int(first.Month()) }
	for i := range o.Coming {
		o.Coming[i].Month = first.AddDate(0, i, 0).Format("2006-01")
	}
	var year []bet
	for _, d := range deals {
		each, once := monthly(d.Amount, d.Per)
		switch d.Stage {
		case Lost:
			continue
		case Won:
			at := month(store.Parse(d.StageAt).In(now.Location()))
			for i := range o.Coming {
				o.Coming[i].Sure += each
				if i == at {
					o.Coming[i].Sure += once
				}
			}
			continue
		}
		if d.Amount == nil || *d.Amount == 0 {
			o.Without++
			continue
		}
		k := o.chance(d.Stage)
		p := float64(k.Percent) / 100
		year = append(year, bet{yearly(d.Amount, d.Per), p})
		on, said := o.decides(d, now)
		at := month(on.In(now.Location()))
		for i := range months {
			if i == at {
				o.Coming[i].Deals = append(o.Coming[i].Deals, Share{d.ID, d.CompanyID, d.Company, d.Web, *d.Amount, d.Per, k.Percent, on.Format(time.DateOnly), said})
				if once > 0 {
					months[i] = append(months[i], bet{once, p})
				}
			}
			if i > at && each > 0 || i == at && each > 0 && on.Day() < 15 {
				months[i] = append(months[i], bet{each, p}) // it begins once they said yes, from the next month on when that is late in this one
			}
		}
	}
	for i, m := range months {
		c := &o.Coming[i]
		weight := func(s Share) int64 { return yearly(&s.Amount, s.Per) * int64(s.Percent) }
		slices.SortStableFunc(c.Deals, func(a, b Share) int { return cmp.Compare(weight(b), weight(a)) })
		c.More = max(0, len(c.Deals)-atMost)
		c.Deals = c.Deals[:len(c.Deals)-c.More]
		o.Coming[i].Low, o.Coming[i].Likely, o.Coming[i].High = spread(m)
	}
	o.Low, o.Likely, o.High = spread(year)
}

func (o *Outlook) lately(deals []Deal, path map[int64][]stepped, now time.Time) {
	since := store.Time(now.AddDate(0, 0, -7))
	for _, d := range deals {
		p := path[d.ID]
		if len(p) > 0 && p[len(p)-1].At >= since {
			m := Moved{Deal: d, At: p[len(p)-1].At}
			for _, s := range p { // from where it stood a week ago, however many steps it took
				if s.At < since {
					m.From = s.Stage
				}
			}
			if m.From != d.Stage {
				o.Moved = append(o.Moved, m)
			}
		}
		if d.Stage == Won || d.Stage == Lost || store.Parse(d.RestUntil).After(now) {
			continue
		}
		days, usual := int(now.Sub(store.Parse(d.StageAt)).Hours()/24), o.chance(d.Stage).Days
		quiet := d.LastAt == "" || now.Sub(store.Parse(d.LastAt)) > 7*24*time.Hour
		// A day over the usual is nothing: clearly longer, and nobody has been heard of for a week.
		if days > max(usual*3/2, usual+7) && quiet || d.CloseOn != "" && d.CloseOn < now.Format(time.DateOnly) {
			o.Stuck = append(o.Stuck, Stuck{d, days, usual})
		}
	}
	slices.SortStableFunc(o.Stuck, func(a, b Stuck) int { return b.Days - a.Days })
	o.Stuck, o.Moved = o.Stuck[:min(atMost, len(o.Stuck))], o.Moved[:min(atMost, len(o.Moved))]
}

func (o *Outlook) past(deals []Deal, now time.Time) {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	begun := 6 // the first month with anything in it
	for i := 6; i >= 0; i-- {
		m := Past{Month: first.AddDate(0, -i, 0).Format("2006-01")}
		for _, d := range deals {
			if store.Parse(d.StageAt).In(now.Location()).Format("2006-01") != m.Month {
				continue
			}
			switch d.Stage {
			case Won:
				m.Won, m.Wins = m.Won+yearly(d.Amount, d.Per), m.Wins+1
			case Lost:
				m.Lost++
			default:
				continue
			}
			m.Deals = append(m.Deals, Was{d.CompanyID, d.Company, d.Web, d.Stage == Won, yearly(d.Amount, d.Per)})
		}
		slices.SortStableFunc(m.Deals, func(a, b Was) int { return cmp.Compare(b.Amount, a.Amount) })
		m.Deals = m.Deals[:min(atMost, len(m.Deals))]
		if m.Wins+m.Lost > 0 {
			begun = min(begun, 6-i)
		}
		o.Months = append(o.Months, m)
	}
	n := int64(0)
	for _, m := range o.Months[min(begun, 5):6] {
		o.Before, n = o.Before+m.Won, n+1
	}
	o.Before /= max(1, n)
}

// commonReasons are there to pick from until they have their own.
var commonReasons = []words.T{{De: "Preis", En: "Price"}, {De: "Anderer Anbieter", En: "Other supplier"}, {De: "Kein Bedarf", En: "No need"}, {De: "Zeitpunkt", En: "Timing"}, {De: "Keine Antwort", En: "No answer"}}

func (o *Outlook) reasons(deals []Deal, lang string, now time.Time) {
	at := map[string]int{}
	for _, d := range deals {
		if d.Stage != Won && d.Stage != Lost || store.Parse(d.StageAt).Before(now.AddDate(-1, 0, 0)) {
			continue
		}
		if d.Reason == "" {
			if d.Stage == Lost && store.Parse(d.StageAt).After(now.AddDate(0, 0, -90)) {
				o.Unsaid = append(o.Unsaid, d)
			}
			continue
		}
		k := string(d.Stage) + strings.ToLower(d.Reason)
		i, ok := at[k]
		if !ok {
			i = len(o.Why)
			at[k] = i
			o.Why = append(o.Why, Because{Reason: d.Reason, Won: d.Stage == Won})
		}
		if o.Why[i].Count++; o.Why[i].Count <= atMost {
			o.Why[i].Deals = append(o.Why[i].Deals, d)
		}
	}
	slices.SortStableFunc(o.Why, func(a, b Because) int { return b.Count - a.Count })
	add := func(s string) {
		if len(o.Usual) < 6 && !slices.ContainsFunc(o.Usual, func(u string) bool { return strings.EqualFold(u, s) }) {
			o.Usual = append(o.Usual, s)
		}
	}
	for _, w := range o.Why {
		if !w.Won {
			add(w.Reason)
		}
	}
	for _, r := range commonReasons {
		add(r.In(lang))
	}
}

// usedReasons tells the reading model which words are in use, so that the same thing is called the same.
func (c *CRM) usedReasons(ctx context.Context) string {
	rs, err := store.All[string](ctx, c.DB, `SELECT stage||': '||reason FROM deal WHERE reason<>'' GROUP BY stage, reason COLLATE NOCASE ORDER BY count(*) DESC LIMIT 14`)
	if err != nil || len(rs) == 0 {
		return ""
	}
	return "\nReasons used before for won and lost deals: " + strings.Join(rs, ", ") + "\n"
}

// because keeps why a deal was won or lost, when they said so. A reason a person gave stays.
func (c *CRM) because(ctx context.Context, x Company, m *Moment, l learned, deal int64) error {
	why := strings.TrimSpace(l.Deal.Reason)
	// Told afterwards, a text may give the reason and leave the stage out.
	if s := Stage(l.Deal.Stage); why == "" || m == nil || s != Won && s != Lost && s != "" || !proven(l.Deal.Quote, m.says()) {
		return nil
	}
	id, err := store.All[int64](ctx, c.DB, `SELECT id FROM deal WHERE company_id=?1 AND (stage=?2 OR ?2='' AND stage IN ('won','lost')) AND reason='' AND ?3 IN (0,id) ORDER BY stage_at DESC LIMIT 1`, x.ID, l.Deal.Stage, deal)
	if err != nil || len(id) == 0 {
		return err
	}
	return c.DB.Update(ctx, "deal", id[0], store.Set{"reason": cut(why, 40), "reason_quote": strings.TrimSpace(l.Deal.Quote), "reason_moment": m.ID})
}
