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
	Paced   bool  `json:"paced,omitempty" jsonschema:"days is counted from their own deals; absent: what is usual elsewhere"`
}

// Range is what may come, in cents: in eight of ten cases it lies between low and high.
type Range struct {
	Low    int64 `json:"low" jsonschema:"the careful number"`
	Likely int64 `json:"likely" jsonschema:"on average"`
	High   int64 `json:"high" jsonschema:"if it goes well"`
}

// Coming is one month of what comes in.
type Coming struct {
	Month string `json:"month" jsonschema:"2026-12"`
	// What customers pay already, as long as it runs.
	Sure     int64 `json:"sure" jsonschema:"what customers they have pay in this month, in cents"`
	SureOnce int64 `json:"sureOnce,omitempty" jsonschema:"what was won in this month and comes one time"`
	// Beyond that, from open deals.
	Low    int64   `json:"low" jsonschema:"on top from open deals, the careful number, in cents"`
	Likely int64   `json:"likely" jsonschema:"on top, on average"`
	High   int64   `json:"high" jsonschema:"on top, if it goes well"`
	Once   Range   `json:"once" jsonschema:"on top, what would come one time in this month"`
	Deals  []Share `json:"deals" jsonschema:"the open deals that would be decided in this month, the weightiest first, at most twelve"`
	More   int     `json:"more,omitempty" jsonschema:"further ones beyond those"`
}

// Share is an open deal with its chance.
type Share struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	Web       string `json:"web,omitempty" jsonschema:"their website, for the logo"`
	Owner     string `json:"owner,omitempty"`
	Amount    int64  `json:"amount" jsonschema:"in cents"`
	Per       Per    `json:"per"`
	Percent   int    `json:"percent"`
	Less      []Less `json:"less,omitempty" jsonschema:"why its chance is less than usual at its stage"`
	On        string `json:"on" jsonschema:"when it is likely decided"`
	Said      bool   `json:"said" jsonschema:"they named that day; false: reckoned from how long deals usually take"`
}

// Less is why a chance is less than usual.
type Less string

const (
	lessQuiet Less = "quiet"
	lessLate  Less = "late"
)

// Move is what happened to a deal.
type Move string

const (
	moveWon     Move = "won"
	moveLost    Move = "lost"
	moveOn      Move = "on"      // to another stage
	moveSlipped Move = "slipped" // the day of the decision is a later one now
	moveAmount  Move = "amount"
	moveNew     Move = "new"
)

// Moved is a deal that went on lately.
type Moved struct {
	Deal      Deal   `json:"deal"`
	What      Move   `json:"what"`
	From      Stage  `json:"from,omitempty" jsonschema:"where it stood a week ago; absent: new"`
	WasOn     string `json:"wasOn,omitempty" jsonschema:"slipped: the day it was to be decided before"`
	WasAmount *int64 `json:"wasAmount,omitempty" jsonschema:"amount: what it was before, in cents"`
	At        string `json:"at"`
}

// Stuck is a deal that stands longer than usual.
type Stuck struct {
	Deal  Deal `json:"deal"`
	Days  int  `json:"days" jsonschema:"at this stage"`
	Usual int  `json:"usual"`
}

// Past is a month that was.
type Past struct {
	Month  string    `json:"month"`
	Won    int64     `json:"won" jsonschema:"what comes every year since, in cents"`
	Once   int64     `json:"once,omitempty" jsonschema:"what came one time, in cents"`
	Wins   int       `json:"wins"`
	Lost   int       `json:"lost"`
	Deals  []Was     `json:"deals" jsonschema:"those it was, the biggest first, at most twelve"`
	Before *Expected `json:"before,omitempty" jsonschema:"what was expected to be won in it, kept when it began"`
}

// Years is what was won this year beside the last one. A year that still runs is held against the same days of the one
// before: beside the whole of it, every year would look bad until December.
type Years struct {
	This Taken `json:"this" jsonschema:"won this year until today"`
	Same Taken `json:"same" jsonschema:"won last year until the same day: compare with this one"`
	Last Taken `json:"last" jsonschema:"won in the whole of last year"`
}

// Taken is what was won in a year.
type Taken struct {
	In int `json:"in" jsonschema:"the year, such as 2026"`
	Worth
	Wins int `json:"wins" jsonschema:"how many deals"`
}

func (o *Outlook) years(deals []Deal, now time.Time) {
	y := Years{This: Taken{In: now.Year()}, Same: Taken{In: now.Year() - 1}, Last: Taken{In: now.Year() - 1}}
	day := now.Format("01-02")
	for _, d := range deals {
		if d.Stage != Won {
			continue
		}
		add := func(t *Taken) { t.add(d.worth()); t.Wins++ }
		switch at := store.Parse(d.StageAt).In(now.Location()); at.Year() {
		case y.This.In:
			add(&y.This)
		case y.Last.In:
			if add(&y.Last); at.Format("01-02") <= day {
				add(&y.Same)
			}
		}
	}
	if y.This.Wins+y.Last.Wins > 0 {
		o.Years = &y
	}
}

// Expected is what was expected at the start of a month.
type Expected struct {
	Year Range `json:"year" jsonschema:"what would come every year"`
	Once Range `json:"once" jsonschema:"what would come one time"`
}

// Was is a deal that is decided.
type Was struct {
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	Web       string `json:"web,omitempty" jsonschema:"their website, for the logo"`
	Won       bool   `json:"won"`
	Amount    int64  `json:"amount" jsonschema:"in cents, as agreed"`
	Per       Per    `json:"per"`
}

// Because is a reason with the deals it decided.
type Because struct {
	Reason string `json:"reason"`
	Won    bool   `json:"won"`
	Count  int    `json:"count" jsonschema:"how many deals it decided"`
	Deals  []Deal `json:"deals" jsonschema:"the latest of them"`
}

// Source is a way customers came, with what became of them.
type Source struct {
	Came  string `json:"came" jsonschema:"recommended, website, fair; empty: nobody has said"`
	Won   int    `json:"won" jsonschema:"how many came this way and bought, ever"`
	Still int    `json:"still" jsonschema:"how many of them are customers now"`
	Pays  Worth  `json:"pays" jsonschema:"what those pay"`
}

// Outlook answers how business stands. What answers most stands first, and no
// list is long: the agent reads it whole.
type Outlook struct {
	Goal    *Goal     `json:"goal,omitempty" jsonschema:"what they want to win in this quarter, or the next, and how it stands; absent: no goal was set"`
	Low     int64     `json:"low" jsonschema:"what the open deals bring every year, the careful number, in cents"`
	Likely  int64     `json:"likely" jsonschema:"the same, on average"`
	High    int64     `json:"high" jsonschema:"the same, if it goes well"`
	Once    Range     `json:"once" jsonschema:"what the open deals bring one time: a number of its own, never add it to the yearly one"`
	Pays    Worth     `json:"pays" jsonschema:"what customers pay now, every year; once: what came one time in the last twelve months"`
	Without int       `json:"without" jsonschema:"open deals without an amount: they are missing in the numbers"`
	Before  Worth     `json:"before" jsonschema:"what was won in a month on average before this one"`
	Chances []Chance  `json:"chances"`
	Coming  []Coming  `json:"coming" jsonschema:"this month and the next five"`
	Stuck   []Stuck   `json:"stuck" jsonschema:"the twelve that stand longest, longest first"`
	Stands  int       `json:"stands,omitempty" jsonschema:"further ones that are stuck, beyond those"`
	Moved   []Moved   `json:"moved" jsonschema:"what moved in the last seven days: won, lost, went on, a later day, another amount, then new; at most forty"`
	Fresh   int       `json:"fresh,omitempty" jsonschema:"further new ones beyond those"`
	Years   *Years    `json:"years,omitempty" jsonschema:"this year beside the last one; absent: nothing was won in either"`
	Months  []Past    `json:"months" jsonschema:"this month and the six before, oldest first"`
	Usual   []string  `json:"usual" jsonschema:"reasons to pick from for a lost deal: those used here first"`
	Why     []Because `json:"why" jsonschema:"what decided the deals of the last twelve months, the most frequent first"`
	Unsaid  []Deal    `json:"unsaid" jsonschema:"lost lately and nobody has said why"`
	Sources []Source  `json:"sources" jsonschema:"how those who bought came to us, and how many are still there: what they pay first"`
	Gone    []Deal    `json:"gone" jsonschema:"customers of the last twelve months who stopped, the latest first"`
}

const atMost, mostMoved = 12, 40 // deals in one list

// So many closed deals, and so many steps from one stage to the next, say more than a rule of thumb.
const learnFrom, paceFrom = 8, 5

// usualChances are what holds for most until their own deals say more: percent, and days at the stage.
var usualChances = map[Stage][2]int{Found: {5, 30}, Contacted: {10, 21}, Talking: {30, 30}, Offer: {60, 21}}

func (c *CRM) standing() {
	op.Add(c.R, op.Op{Name: "getOutlook", Kind: op.Read, Brief: briefOutlook, Title: words.T{De: "Ansehen, wie es steht", En: "See how business stands"},
		About: "How do we stand: the goal of the quarter and what is missing for it, what is likely to come in by month as an honest range, the chance per stage, what moved in the last week, what is stuck and since when, won and lost with the reasons, where customers come from, this month beside the ones before, and this year beside the last (years). With owner: only one colleague's, such as what comes in at Ben's. All counted from the deals: use these numbers as they are, always say the range, never add up your own. What comes every year and what comes once are two numbers, never one sum. On top, in the goal and in months: per year. In coming: in that month. missing is what is still missing even if all that is likely comes."},
		func(ctx context.Context, in whom) (Outlook, error) { return c.outlook(ctx, in) })
	c.goals()
}

type stepped struct {
	DealID int64  `json:"dealId" db:"deal_id"`
	At     string `json:"at"`
	Stage  Stage  `json:"stage"`
}

// ledger is every deal, with the way it went and its chance.
type ledger struct {
	deals   []Deal
	path    map[int64][]stepped
	chances []Chance
	now     time.Time
}

func (b ledger) chance(s Stage) Chance {
	for _, k := range b.chances {
		if k.Stage == s {
			return k
		}
	}
	return Chance{}
}

func (c *CRM) ledger(ctx context.Context) (b ledger, err error) {
	if b.deals, err = c.dealsWhere(ctx, `ORDER BY d.stage_at DESC, d.id DESC`); err != nil {
		return b, err
	}
	steps, err := store.All[stepped](ctx, c.DB, `SELECT deal_id, at, stage FROM x_step ORDER BY deal_id, at`)
	if err != nil {
		return b, err
	}
	b.path, b.now = map[int64][]stepped{}, time.Now().In(c.Config.Zone)
	for _, s := range steps {
		b.path[s.DealID] = append(b.path[s.DealID], s)
	}
	b.chances = chances(b.deals, b.path, b.now)
	for i := range b.deals {
		d := b.deals[i]
		if d.Stage != Won && d.Stage != Lost {
			d.Percent, d.Less = likely(d, b.chance(d.Stage), b.now)
			on, _ := decides(d, b.chances, b.now)
			d.On = on.Format(time.DateOnly)
			still, k := silence(d, b.now), b.chance(d.Stage)
			d.Silent = still >= max(givenUpDays, givenUp*falls(k))
			// A day over the usual is nothing: clearly longer, and nobody has been heard of for a week.
			if t := d.since(); !t.IsZero() && still > 7 {
				if days := int(b.now.Sub(t).Hours() / 24); days > max(k.Days*3/2, k.Days+7) && !store.Parse(d.RestUntil).After(b.now) {
					d.Stuck = days
				}
			}
		}
		b.deals[i] = d
	}
	return b, nil
}

// falls is after how many days of silence a chance falls: as long as a deal usually stays at its stage, and never less than two weeks.
func falls(k Chance) int { return max(14, k.Days) }

// likely is the chance of one deal: that of its stage, halved each time it has been silent for as long as deals usually
// stay there, and once more when the day of the decision has passed.
func likely(d Deal, k Chance, now time.Time) (percent int, less []Less) {
	halves := silence(d, now) / falls(k)
	if halves > 0 {
		less = append(less, lessQuiet)
	}
	if d.CloseOn != "" && d.CloseOn < now.Format(time.DateOnly) {
		halves, less = halves+1, append(less, lessLate)
	}
	return max(1, k.Percent>>min(halves, 7)), less
}

func (c *CRM) outlook(ctx context.Context, in whom) (Outlook, error) {
	var o Outlook
	b, err := c.ledger(ctx)
	if err != nil {
		return o, err
	}
	// What is learned comes from all deals, what is counted from those of whom one asks for.
	o.Chances = b.chances
	deals := in.of(ctx, b.deals)
	o.coming(deals, b.now)
	if err := c.lately(ctx, &o, deals, b); err != nil {
		return o, err
	}
	o.past(deals, b.now)
	o.years(deals, b.now)
	o.reasons(deals, c.Lang(), b.now)
	if err := c.expected(ctx, &o, deals); err != nil {
		return o, err
	}
	if err := c.sources(ctx, &o, deals); err != nil {
		return o, err
	}
	o.Goal, err = c.goal(ctx, in, deals, &o, b.now)
	return o, err
}

// listed says whether a win only says that somebody is a customer, as a plain list of customers does: nobody knows of
// a deal that was won, so nothing is learned from it.
func (d Deal) listed(path []stepped) bool {
	return d.Stage == Won && d.Amount == nil && !slices.ContainsFunc(path, func(s stepped) bool { return s.Stage != Won && s.Stage != Lost })
}

// chances counts, for each stage, how many of the closed deals that stood there or went past it were won. Deals of the last
// two years count. Somebody who wrote first was never merely found: they say nothing about those nobody has spoken to yet.
// Whoever has been silent for twice as long as usual counts as not won: most of what is lost is never said.
func chances(deals []Deal, path map[int64][]stepped, now time.Time) []Chance {
	won, all, days, began, far := map[Stage]int{}, map[Stage]int{}, map[Stage][]int{}, map[int64]int{}, map[int64]int{}
	for _, d := range deals {
		p := path[d.ID]
		far[d.ID] = -1
		if d.listed(p) {
			continue
		}
		for i, s := range p {
			if s.Stage != Won && s.Stage != Lost {
				far[d.ID] = max(far[d.ID], s.Stage.rank())
				if i+1 < len(p) && s.At != "" && (p[i+1].Stage.rank() > s.Stage.rank()) && p[i+1].Stage != Lost {
					days[s.Stage] = append(days[s.Stage], int(store.Parse(p[i+1].At).Sub(store.Parse(s.At)).Hours()/24+.5))
				}
			}
		}
		if far[d.ID] < 0 { // it came in decided, from a list: there was an offer, or there had been nothing to decide
			far[d.ID] = min(d.Stage.rank(), Offer.rank())
		}
		if began[d.ID] = far[d.ID]; len(p) > 0 {
			began[d.ID] = min(far[d.ID], p[0].Stage.rank())
		}
		if (d.Stage == Won || d.Stage == Lost) && (len(p) == 0 || p[0].At == "" || p[0].Stage == Won || p[0].Stage == Lost) {
			began[d.ID] = min(far[d.ID], Contacted.rank()) // nobody saw the way it went: it went through the stages before all the same
		}
	}
	usual := func(s Stage) Chance {
		k := Chance{Stage: s, Percent: usualChances[s][0], Days: usualChances[s][1]}
		if ds := days[s]; len(ds) >= paceFrom {
			slices.Sort(ds)
			k.Days, k.Paced = max(3, ds[len(ds)/2]), true
		}
		return k
	}
	for _, d := range deals {
		if d.listed(path[d.ID]) {
			continue
		}
		switch d.Stage {
		case Won, Lost:
			if d.since().Before(now.AddDate(-2, 0, 0)) {
				continue
			}
		default:
			if silence(d, now) <= 2*falls(usual(d.Stage)) {
				continue
			}
		}
		for _, s := range Stages[:4] {
			if r := s.Stage.rank(); r >= began[d.ID] && r <= far[d.ID] {
				all[s.Stage]++
				if d.Stage == Won {
					won[s.Stage]++
				}
			}
		}
	}
	var out []Chance
	for _, s := range Stages[:4] {
		k := usual(s.Stage)
		if k.Of = all[s.Stage]; k.Of >= learnFrom { // never quite sure, never quite hopeless
			k.Percent, k.Learned = min(95, max(3, int(math.Round(100*float64(won[s.Stage])/float64(k.Of))))), true
		}
		out = append(out, k)
	}
	return out
}

func (o *Outlook) chance(s Stage) Chance { return ledger{chances: o.Chances}.chance(s) }

// decides reckons when an open deal is decided: on the day they named, else after as long as deals usually take from here.
func decides(d Deal, chances []Chance, now time.Time) (time.Time, bool) {
	if t := store.Parse(d.CloseOn); !t.IsZero() {
		if d.CloseOn < now.Format(time.DateOnly) { // the day has passed and nobody has decided: soon, then
			return now.AddDate(0, 0, 14), false
		}
		return t, true
	}
	left, at := 0, now
	for _, k := range chances {
		if k.Stage.rank() == d.Stage.rank() {
			left += max(k.Days/2, k.Days-int(now.Sub(d.since()).Hours()/24))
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

func ranged(bets []bet) (r Range) {
	r.Low, r.Likely, r.High = spread(bets)
	return r
}

// bets are two lists: what would come every year, and what would come once.
type bets struct{ year, once []bet }

func (b *bets) add(w Worth, percent int) {
	if p := float64(percent) / 100; w.Year > 0 {
		b.year = append(b.year, bet{w.Year, p})
	} else if w.Once > 0 {
		b.once = append(b.once, bet{w.Once, p})
	}
}

func (o *Outlook) share(d Deal, now time.Time) (Share, time.Time) {
	on, said := decides(d, o.Chances, now)
	return Share{d.ID, d.CompanyID, d.Company, d.Web, d.Owner, *d.Amount, d.Per, d.Percent, d.Less, on.Format(time.DateOnly), said}, on
}

func (o *Outlook) coming(deals []Deal, now time.Time) {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	each, once := make([][]bet, 6), make([][]bet, 6)
	o.Coming = make([]Coming, 6)
	month := func(t time.Time) int { return (t.Year()-first.Year())*12 + int(t.Month()) - int(first.Month()) }
	for i := range o.Coming {
		o.Coming[i].Month = first.AddDate(0, i, 0).Format("2006-01")
	}
	var all bets
	for _, d := range deals {
		monthly, single := monthly(d.Amount, d.Per)
		switch d.Stage {
		case Lost:
			continue
		case Won:
			at, last := month(store.Parse(d.StageAt).In(now.Location())), 1000
			if end := store.Parse(d.RunsUntil); !end.IsZero() && d.Renews == 0 {
				last = month(end)
			}
			if d.Runs {
				o.Pays.Year += d.worth().Year
			}
			if at > -12 {
				o.Pays.Once += single
			}
			for i := range o.Coming {
				if d.Runs && i <= last {
					o.Coming[i].Sure += monthly
				}
				if i == at {
					o.Coming[i].SureOnce += single
				}
			}
			continue
		}
		if d.Amount == nil || *d.Amount == 0 {
			o.Without++
			continue
		}
		p := float64(d.Percent) / 100
		all.add(d.worth(), d.Percent)
		s, on := o.share(d, now)
		at := month(on.In(now.Location()))
		for i := range o.Coming {
			if i == at {
				o.Coming[i].Deals = append(o.Coming[i].Deals, s)
				if single > 0 {
					once[i] = append(once[i], bet{single, p})
				}
			}
			if i > at && monthly > 0 || i == at && monthly > 0 && on.Day() < 15 {
				each[i] = append(each[i], bet{monthly, p}) // it begins once they said yes, from the next month on when that is late in this one
			}
		}
	}
	for i := range o.Coming {
		c := &o.Coming[i]
		slices.SortStableFunc(c.Deals, heavier)
		c.More = max(0, len(c.Deals)-atMost)
		c.Deals = c.Deals[:len(c.Deals)-c.More]
		c.Low, c.Likely, c.High = spread(each[i])
		c.Once = ranged(once[i])
	}
	o.Low, o.Likely, o.High = spread(all.year)
	o.Once = ranged(all.once)
}

// heavier puts first what is worth most by its chance.
func heavier(a, b Share) int {
	weight := func(s Share) int64 { return yearly(&s.Amount, s.Per) * int64(s.Percent) }
	return cmp.Compare(weight(b), weight(a))
}

// lately finds what moved in a week, the weightiest first: what is decided, what went on, what slips, and only then what is new.
func (c *CRM) lately(ctx context.Context, o *Outlook, deals []Deal, b ledger) error {
	since := store.Time(b.now.AddDate(0, 0, -7))
	was, err := c.were(ctx, since)
	if err != nil {
		return err
	}
	for _, d := range deals {
		p, m := b.path[d.ID], Moved{Deal: d}
		if len(p) > 0 && p[len(p)-1].At >= since {
			for _, s := range p { // from where it stood a week ago, however many steps it took
				if s.At < since {
					m.From = s.Stage
				}
			}
			if m.At = p[len(p)-1].At; m.From != d.Stage {
				switch {
				case d.Stage == Won:
					m.What = moveWon
				case d.Stage == Lost:
					m.What = moveLost
				case m.From != "":
					m.What = moveOn
				default:
					m.What = moveNew
				}
			}
		}
		open := d.Stage != Won && d.Stage != Lost
		if x, ok := was[d.ID]; ok && open && m.What == "" {
			switch m.At = x.At; {
			case x.CloseOn != nil && *x.CloseOn != "" && d.CloseOn > *x.CloseOn:
				m.What, m.WasOn = moveSlipped, *x.CloseOn
			case x.Amount != nil && d.Amount != nil && *x.Amount != *d.Amount:
				m.What, m.WasAmount = moveAmount, x.Amount
			}
		}
		if m.What != "" {
			o.Moved = append(o.Moved, m)
		}
		if !open || store.Parse(d.RestUntil).After(b.now) {
			continue
		}
		days, usual := 0, o.chance(d.Stage).Days
		if t := d.since(); !t.IsZero() {
			days = int(b.now.Sub(t).Hours() / 24)
		}
		if d.Stuck > 0 || slices.Contains(d.Less, lessLate) {
			o.Stuck = append(o.Stuck, Stuck{d, days, usual})
		}
	}
	slices.SortStableFunc(o.Stuck, func(a, b Stuck) int { return b.Days - a.Days })
	o.Stands = max(0, len(o.Stuck)-atMost)
	o.Stuck = o.Stuck[:len(o.Stuck)-o.Stands]
	order := []Move{moveWon, moveLost, moveOn, moveSlipped, moveAmount, moveNew}
	slices.SortStableFunc(o.Moved, func(a, b Moved) int {
		return cmp.Or(slices.Index(order, a.What)-slices.Index(order, b.What), cmp.Compare(yearly(b.Deal.Amount, b.Deal.Per), yearly(a.Deal.Amount, a.Deal.Per)))
	})
	o.Fresh = max(0, len(o.Moved)-mostMoved)
	o.Moved = o.Moved[:len(o.Moved)-o.Fresh]
	return nil
}

// earlier is what a deal said before it was changed.
type earlier struct {
	ID      int64   `json:"id" db:"rid"`
	At      string  `json:"at"`
	CloseOn *string `json:"closeOn" db:"close_on"`
	Amount  *int64  `json:"amount"`
}

// were reads out of the log what deals said at that time: the first value each change since then took away.
func (c *CRM) were(ctx context.Context, since string) (map[int64]earlier, error) {
	rows, err := store.All[earlier](ctx, c.DB, `SELECT h.rid, a.at, json_extract(h.before,'$.close_on') AS close_on, json_extract(h.before,'$.amount') AS amount
		FROM kit_change h JOIN kit_act a ON a.id=h.act WHERE h.tbl='deal' AND h.kind='u' AND a.at>=? AND (json_type(h.before,'$.close_on') IS NOT NULL OR json_type(h.before,'$.amount') IS NOT NULL) ORDER BY h.id`, since)
	out := map[int64]earlier{}
	for _, r := range rows {
		x := out[r.ID]
		if x.CloseOn == nil {
			x.CloseOn = r.CloseOn
		}
		if x.Amount == nil {
			x.Amount = r.Amount
		}
		x.At = r.At
		out[r.ID] = x
	}
	return out, err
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
			w := Was{d.CompanyID, d.Company, d.Web, d.Stage == Won, 0, d.Per}
			if d.Amount != nil {
				w.Amount = *d.Amount
			}
			switch d.Stage {
			case Won:
				m.Won, m.Once, m.Wins = m.Won+d.worth().Year, m.Once+d.worth().Once, m.Wins+1
			case Lost:
				m.Lost++
			default:
				continue
			}
			m.Deals = append(m.Deals, w)
		}
		slices.SortStableFunc(m.Deals, func(a, b Was) int { return cmp.Compare(yearly(&b.Amount, b.Per), yearly(&a.Amount, a.Per)) })
		m.Deals = m.Deals[:min(atMost, len(m.Deals))]
		if m.Wins+m.Lost > 0 {
			begun = min(begun, 6-i)
		}
		o.Months = append(o.Months, m)
	}
	n := int64(0)
	for _, m := range o.Months[min(begun, 5):6] {
		o.Before.add(Worth{m.Won, m.Once})
		n++
	}
	o.Before.Year, o.Before.Once = o.Before.Year/max(1, n), o.Before.Once/max(1, n)
	for _, d := range deals {
		if d.Stage == Won && !d.Runs && d.RunsUntil >= now.AddDate(-1, 0, 0).Format(time.DateOnly) {
			o.Gone = append(o.Gone, d)
		}
	}
	slices.SortStableFunc(o.Gone, func(a, b Deal) int { return cmp.Compare(b.RunsUntil, a.RunsUntil) })
	o.Gone = o.Gone[:min(atMost, len(o.Gone))]
}

// sources counts by how customers came: how many bought, how many are still there, and what those pay.
func (c *CRM) sources(ctx context.Context, o *Outlook, deals []Deal) error {
	type from struct {
		ID   int64  `json:"id"`
		Came string `json:"came"`
	}
	// Whom we found ourselves and who came through the website: that much the entry itself says.
	rows, err := store.All[from](ctx, c.DB, `SELECT id, CASE WHEN came<>'' THEN came WHEN source='website' THEN ? WHEN source='search' THEN ? ELSE '' END AS came FROM company WHERE id IN (SELECT company_id FROM deal WHERE stage='won')`,
		words.T{De: "Webseite", En: "Website"}.In(c.Lang()), words.T{De: "Selbst gefunden", En: "Found by us"}.In(c.Lang()))
	if err != nil {
		return err
	}
	at, came := map[string]int{}, map[int64]string{}
	for _, r := range rows {
		came[r.ID] = r.Came
	}
	bought, still := map[int64]bool{}, map[int64]bool{}
	for _, d := range deals {
		if d.Stage != Won {
			continue
		}
		k := strings.ToLower(came[d.CompanyID])
		if k == "" && d.listed(nil) && d.Amount == nil && d.StageAt == "" { // a customer of a list: neither when nor how they came is known
			continue
		}
		i, ok := at[k]
		if !ok {
			i = len(o.Sources)
			at[k] = i
			o.Sources = append(o.Sources, Source{Came: came[d.CompanyID]})
		}
		s := &o.Sources[i]
		if !bought[d.CompanyID] {
			bought[d.CompanyID] = true
			s.Won++
		}
		if d.Runs {
			if !still[d.CompanyID] {
				still[d.CompanyID] = true
				s.Still++
			}
			s.Pays.add(d.worth())
		}
	}
	slices.SortStableFunc(o.Sources, func(a, b Source) int {
		return cmp.Or(b2i(a.Came == "")-b2i(b.Came == ""), cmp.Compare(b.Pays.Year, a.Pays.Year), cmp.Compare(b.Pays.Once, a.Pays.Once), b.Won-a.Won)
	})
	o.Sources = o.Sources[:min(atMost, len(o.Sources))]
	return nil
}

// commonReasons are there to pick from until they have their own.
var (
	noAnswer      = words.T{De: "Keine Antwort", En: "No answer"}
	commonReasons = []words.T{{De: "Preis", En: "Price"}, {De: "Anderer Anbieter", En: "Another supplier"}, {De: "Kein Bedarf", En: "No need"}, {De: "Zeitpunkt", En: "Timing"}, noAnswer}
)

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
	out := ""
	for _, u := range [][2]string{
		{"Reasons used before for won and lost deals: ", `SELECT stage||': '||reason FROM deal WHERE reason<>'' GROUP BY stage, reason COLLATE NOCASE ORDER BY count(*) DESC LIMIT 14`},
		{"Reasons used before for customers who stopped: ", `SELECT left_why FROM deal WHERE left_why<>'' GROUP BY left_why COLLATE NOCASE ORDER BY count(*) DESC LIMIT 8`},
		{"Words used before for how customers came: ", `SELECT came FROM company WHERE came<>'' GROUP BY came COLLATE NOCASE ORDER BY count(*) DESC LIMIT 12`},
	} {
		if ws, err := store.All[string](ctx, c.DB, u[1]); err == nil && len(ws) > 0 {
			out += "\n" + u[0] + strings.Join(ws, ", ") + "\n"
		}
	}
	return out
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
