package crm

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// What they want to win in a quarter, and what was expected when a month began. Both stand beside what came.

// Goal is a quarter's goal and how it stands.
type Goal struct {
	Quarter string  `json:"quarter" jsonschema:"2027-Q1"`
	Owner   string  `json:"owner,omitempty" jsonschema:"whose; absent: of all of them"`
	Amount  int64   `json:"amount" jsonschema:"in cents"`
	Per     Per     `json:"per" jsonschema:"year: new business that comes every year. once: what comes one time"`
	Won     int64   `json:"won" jsonschema:"won in the quarter so far"`
	Coming  Range   `json:"coming" jsonschema:"on top of that, what is likely to be won until its end"`
	Missing int64   `json:"missing" jsonschema:"what is missing beyond what was won and what is likely"`
	Close   []Share `json:"close" jsonschema:"the deals that would close the gap if they came, at most three"`
	Short   int64   `json:"short,omitempty" jsonschema:"what would be missing even then: it takes new customers"`
	People  []Part  `json:"people,omitempty" jsonschema:"the goals of single colleagues in the same quarter"`
}

// Part is one colleague's part of a goal.
type Part struct {
	Owner  string `json:"owner"`
	Amount int64  `json:"amount"`
	Won    int64  `json:"won"`
	Likely int64  `json:"likely" jsonschema:"on top, on average"`
}

// Aims are all goals of a quarter.
type Aims struct {
	Goals []Aim `json:"goals"`
}

// Aim is one goal as it was set.
type Aim struct {
	Quarter string `json:"quarter"`
	Owner   string `json:"owner"`
	Amount  int64  `json:"amount"`
	Per     Per    `json:"per"`
}

func quarter(t time.Time) string { return fmt.Sprintf("%d-Q%d", t.Year(), (int(t.Month())+2)/3) }

// daysOf is a quarter from its first day to the first day after it.
func daysOf(q string, zone *time.Location) (from, to time.Time, ok bool) {
	var year, n int
	if k, _ := fmt.Sscanf(q, "%d-Q%d", &year, &n); k != 2 || n < 1 || n > 4 || year < 2000 || year > 2200 {
		return from, to, false
	}
	from = time.Date(year, time.Month(3*n-2), 1, 0, 0, 0, 0, zone)
	return from, from.AddDate(0, 3, 0), true
}

func (c *CRM) goals() {
	type single struct {
		Owner  op.Mate  `json:"owner,omitempty" jsonschema:"whose goal: a colleague's name or me; empty: of all of them together"`
		Amount op.Cents `json:"amount" jsonschema:"in cents, 5000000, or with the currency, 50.000 €; 0 takes the goal away"`
	}
	type set struct {
		Quarter string   `json:"quarter,omitempty" jsonschema:"2027-Q1; the running one when left out"`
		Per     Per      `json:"per,omitempty" jsonschema:"year: new business counted for a year. once: what comes one time. Left out: what most of their deals are"`
		Goals   []single `json:"goals" jsonschema:"one for everybody together and, if they said so, one for single colleagues"`
	}
	op.Add(c.R, op.Op{Name: "setGoal", Kind: op.Write, Rare: true, Title: words.T{De: "Ziel gesetzt", En: "Set a goal"}, Does: words.T{De: "Ziel setzen", En: "Set a goal"},
		About: "Keeps how much new business they want to win in a quarter, all together or a single colleague: \"in the first quarter we want 60,000 of new business, Ben 20,000\" is one call. From then on getOutlook answers it: won, likely, missing, and which deals would close the gap."},
		func(ctx context.Context, in set) (Aims, error) {
			in.Quarter = cmp.Or(strings.ToUpper(strings.TrimSpace(in.Quarter)), quarter(time.Now().In(c.Config.Zone)))
			if _, _, ok := daysOf(in.Quarter, c.Config.Zone); !ok {
				return Aims{}, fault.Bad("Dieses Quartal kenne ich nicht. | | Schreib es als 2027-Q1.", "I do not know this quarter. | | Write it as 2027-Q1.")
			}
			if in.Per == "" {
				var err error
				if in.Per, err = store.One[Per](ctx, c.DB, `SELECT CASE WHEN sum(per='once')>sum(per<>'once') THEN 'once' ELSE 'year' END FROM deal WHERE amount>0`); err != nil {
					in.Per = Yearly
				}
			}
			if in.Per == Monthly {
				in.Per = Yearly
				for i := range in.Goals {
					in.Goals[i].Amount *= 12
				}
			}
			store.Note(ctx, "", in.Quarter)
			var out Aims
			err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				for _, g := range in.Goals {
					if g.Amount < 0 {
						return fault.Bad("Ein Ziel ist ein Betrag über null. | | ", "A goal is an amount above zero. | | ")
					}
					if g.Owner != "" {
						if _, err := c.Auth.Active(ctx, string(g.Owner)); err != nil {
							return fault.Missing("Diese Kollegin oder diesen Kollegen", "This colleague")
						}
					}
					if _, _, err := c.DB.Exec(ctx, `DELETE FROM goal WHERE quarter=? AND owner=?`, in.Quarter, g.Owner); err != nil {
						return err
					}
					if g.Amount == 0 {
						continue
					}
					if _, err := c.DB.Insert(ctx, "goal", store.Set{"quarter": in.Quarter, "owner": g.Owner, "amount": g.Amount, "per": string(in.Per)}); err != nil {
						return err
					}
				}
				var err error
				out.Goals, err = c.aims(ctx, in.Quarter)
				return err
			})
			return out, err
		})
}

func (c *CRM) aims(ctx context.Context, quarter string) ([]Aim, error) {
	return store.All[Aim](ctx, c.DB, `SELECT quarter, owner, amount, per FROM goal WHERE quarter=? ORDER BY owner`, quarter)
}

func (w Worth) of(per Per) int64 {
	if per == Once {
		return w.Once
	}
	return w.Year
}

// goal is the goal of the running quarter, or the next one when only that has one, with how it stands.
func (c *CRM) goal(ctx context.Context, in whom, deals []Deal, o *Outlook, now time.Time) (*Goal, error) {
	owner := string(in.Owner)
	var gs []Aim
	for _, q := range []string{quarter(now), quarter(time.Date(now.Year(), now.Month()+3, 1, 0, 0, 0, 0, now.Location()))} {
		all, err := c.aims(ctx, q)
		if err != nil {
			return nil, err
		}
		if gs = all; slices.ContainsFunc(all, func(a Aim) bool { return owner == "" || a.Owner == owner }) {
			break
		}
		gs = nil
	}
	if len(gs) == 0 {
		return nil, nil
	}
	g := Goal{Quarter: gs[0].Quarter, Per: gs[0].Per, Owner: owner, Close: []Share{}}
	for _, a := range gs {
		if a.Owner == owner {
			g.Amount, g.Per = a.Amount, a.Per
		}
	}
	from, to, _ := daysOf(g.Quarter, now.Location())
	stand := func(ds []Deal, per Per) (won int64, bs []bet, out []Share) {
		for _, d := range ds {
			v := d.worth().of(per)
			if v == 0 {
				continue
			}
			switch at := store.Parse(d.StageAt); d.Stage {
			case Lost:
			case Won:
				if !at.Before(from) && at.Before(to) {
					won += v
				}
			default:
				s, on := o.share(d, now)
				if on.Before(to) {
					bs = append(bs, bet{v, float64(d.Percent) / 100})
				}
				out = append(out, s)
			}
		}
		return won, bs, out
	}
	for _, a := range gs {
		if owner == "" && a.Owner != "" {
			won, bs, _ := stand(whom{op.Whose(a.Owner)}.of(ctx, deals), a.Per)
			g.People = append(g.People, Part{a.Owner, a.Amount, won, ranged(bs).Likely})
		}
	}
	if g.Amount == 0 { // only single ones have a goal: together it is their sum
		for _, p := range g.People {
			g.Amount += p.Amount
		}
	}
	won, bs, open := stand(deals, g.Per)
	g.Won, g.Coming = won, ranged(bs)
	g.Missing = max(0, g.Amount-g.Won-g.Coming.Likely)
	// Which ones would close it: the likeliest first, those in time before those that come later.
	late := func(s Share) int { return b2i(s.On >= to.Format(time.DateOnly)) }
	slices.SortStableFunc(open, func(a, b Share) int { return cmp.Or(late(a)-late(b), heavier(a, b)) })
	gap := g.Missing
	for _, s := range open {
		if gap <= 0 || len(g.Close) == 3 {
			break
		}
		v := worth(&s.Amount, s.Per).of(g.Per)
		if late(s) == 0 { // so much of it is counted as likely already
			v -= v * int64(s.Percent) / 100
		}
		gap -= v
		g.Close = append(g.Close, s)
	}
	g.Short = max(0, gap)
	return &g, nil
}

// A month's forecast is kept when it begins, and what became of the last one is said.

const stepForecast = "forecast"

type foreseen struct {
	Month   string `json:"month"`
	DealID  int64  `json:"dealId" db:"deal_id"`
	Amount  int64  `json:"amount"`
	Per     Per    `json:"per"`
	Percent int    `json:"percent"`
}

func expect(fs []foreseen) *Expected {
	var b bets
	for _, f := range fs {
		b.add(worth(&f.Amount, f.Per), f.Percent)
	}
	return &Expected{ranged(b.year), ranged(b.once)}
}

// expected puts what was expected beside each month that was.
func (c *CRM) expected(ctx context.Context, o *Outlook, deals []Deal) error {
	fs, err := store.All[foreseen](ctx, c.DB, `SELECT month, deal_id, amount, per, percent FROM x_forecast WHERE month>=?`, o.Months[0].Month)
	if err != nil || len(fs) == 0 {
		return err
	}
	here := map[int64]bool{}
	for _, d := range deals {
		here[d.ID] = true
	}
	for i := range o.Months {
		var its []foreseen
		for _, f := range fs {
			if f.Month == o.Months[i].Month && here[f.DealID] {
				its = append(its, f)
			}
		}
		if len(its) > 0 {
			o.Months[i].Before = expect(its)
		}
	}
	return nil
}

// Report is what became of a month, for its card.
type Report struct {
	Month string   `json:"month" jsonschema:"2026-12"`
	Said  Expected `json:"said" jsonschema:"what was expected when it began"`
	Came  Worth    `json:"came" jsonschema:"what was won in it"`
	Next  Expected `json:"next" jsonschema:"what is expected for the month that begins"`
}

// foresee keeps the forecast in the first days of a month, and lays the report about the last one on the desk.
// All of it is counted here: no model says a number.
func (c *CRM) foresee(ctx context.Context) error {
	now := time.Now().In(c.Config.Zone)
	month, before := now.Format("2006-01"), time.Date(now.Year(), now.Month(), 0, 0, 0, 0, 0, now.Location()).Format("2006-01")
	if now.Day() > 7 || c.DB.Setting(ctx, "foreseen", "") == month { // began in the middle: the next month is the first
		return nil
	}
	b, err := c.ledger(ctx)
	if err != nil {
		return err
	}
	var next []foreseen
	for _, d := range b.deals {
		if d.Stage == Won || d.Stage == Lost || d.Amount == nil || *d.Amount == 0 {
			continue
		}
		if strings.HasPrefix(d.On, month) {
			next = append(next, foreseen{month, d.ID, *d.Amount, d.Per, d.Percent})
		}
	}
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		for _, f := range next {
			if _, _, err := c.DB.Exec(ctx, `INSERT OR REPLACE INTO x_forecast (month, deal_id, amount, per, percent) VALUES (?,?,?,?,?)`, f.Month, f.DealID, f.Amount, f.Per, f.Percent); err != nil {
				return err
			}
		}
		return c.DB.SetSetting(ctx, "foreseen", month)
	})
	if err != nil {
		return err
	}
	last, err := store.All[foreseen](ctx, c.DB, `SELECT month, deal_id, amount, per, percent FROM x_forecast WHERE month=?`, before)
	if err != nil || len(last) == 0 {
		return err
	}
	return c.report(ctx, before, b.deals, last, *expect(next))
}

// ended says how the goal of a quarter came out that is over with this month, and asks for the next one. Nothing in the middle of one.
func (c *CRM) ended(ctx context.Context, month string, deals []Deal) (words.T, error) {
	in, _ := time.ParseInLocation("2006-01", month, c.Config.Zone)
	q, now := quarter(in), quarter(in.AddDate(0, 1, 0))
	if q == now {
		return words.T{}, nil
	}
	gs, err := c.aims(ctx, q)
	if err != nil || len(gs) == 0 {
		return words.T{}, err
	}
	next, err := c.aims(ctx, now)
	if err != nil {
		return words.T{}, err
	}
	from, to, _ := daysOf(q, c.Config.Zone)
	say := func(lang string) string {
		t := func(de, en string) string { return words.T{De: de, En: en}.In(lang) }
		s := "\n\n**" + t("Euer Ziel für das Quartal", "Your goal for the quarter") + "**\n"
		for _, g := range gs {
			whose, ds := t("Alle zusammen", "All together"), deals
			if g.Owner != "" {
				whose, ds = c.somebody(ctx, g.Owner), whom{op.Whose(g.Owner)}.of(ctx, deals)
			}
			var won int64
			for _, d := range ds {
				if at := store.Parse(d.StageAt); d.Stage == Won && !at.Before(from) && at.Before(to) {
					won += d.worth().of(g.Per)
				}
			}
			per := map[bool]string{true: "", false: t(" im Jahr", " a year")}[g.Per == Once]
			line := t(" gewonnen von ", " won of ") + money0(g.Amount, lang) + per
			if won >= g.Amount {
				line += t(", geschafft", ", reached")
			}
			s += "\n- " + whose + ": " + money0(won, lang) + line
		}
		if len(next) == 0 {
			s += "\n\n" + t("Für das neue Quartal steht noch kein Ziel. Sag mir eins, zum Beispiel: „Bis Ende des Quartals wollen wir "+money0(gs[0].Amount, lang)+"“, und ich rechne mit.",
				"There is no goal for the new quarter yet. Tell me one, such as: “By the end of the quarter we want "+money0(gs[0].Amount, lang)+"”, and I keep count.")
		}
		return s
	}
	return words.T{De: say("de"), En: say("en")}, nil
}

// report says what was expected of a month, what came and why it differs, to everyone who runs this.
func (c *CRM) report(ctx context.Context, month string, deals []Deal, last []foreseen, next Expected) error {
	r := Report{Month: month, Said: *expect(last), Next: next}
	in := func(d Deal) bool { return store.Parse(d.StageAt).In(c.Config.Zone).Format("2006-01") == month }
	was := map[int64]foreseen{}
	for _, f := range last {
		was[f.DealID] = f
	}
	tell := func(de, en string) string { return words.T{De: de, En: en}.Both() }
	var asSaid, more, open, lost []string
	for _, d := range deals {
		f, said := was[d.ID]
		name := "[" + d.Company + "](#" + ref("company", d.CompanyID) + "), " + euros1(d.Amount, d.Per)
		switch {
		case d.Stage == Won && in(d):
			r.Came.add(d.worth())
			if said {
				if d.Amount != nil && *d.Amount != f.Amount {
					name += tell(" statt "+money0(f.Amount, "de"), " instead of "+money0(f.Amount, "en"))
				}
				asSaid = append(asSaid, name)
			} else {
				more = append(more, name)
			}
		case !said:
		case d.Stage == Lost:
			if d.Reason != "" {
				name += ": " + d.Reason
			}
			lost = append(lost, name)
		case d.Stage != Won:
			if d.CloseOn >= c.day(0) {
				name += tell(", will sich bis "+written(d.CloseOn, "de")+" entscheiden", ", means to decide by "+written(d.CloseOn, "en"))
			} else if slices.Contains(d.Less, lessQuiet) {
				name += tell(", seitdem still", ", silent since")
			}
			open = append(open, name)
		}
	}
	goal, err := c.ended(ctx, month, deals)
	if err != nil {
		return err
	}
	first, _ := time.Parse("2006-01", month)
	name := words.T{De: monthsDe[first.Month()-1], En: first.Month().String()}
	say := func(lang string) string {
		t := func(de, en string) string { return words.T{De: de, En: en}.In(lang) }
		var b strings.Builder
		group := func(head string, list []string) {
			if len(list) == 0 {
				return
			}
			b.WriteString("\n\n**" + head + "**\n")
			for i, x := range list {
				if i == 6 {
					b.WriteString("\n- " + t("und "+itoa(len(list)-i)+" weitere", "and "+itoa(len(list)-i)+" more"))
					break
				}
				b.WriteString("\n- " + words.Read(x, lang))
			}
		}
		b.WriteString(t("Erwartet waren ", "Expected were ") + r.Said.says(lang) + t(". Gekommen sind ", ". What came is ") + r.Came.says(lang) + ".")
		group(t("Gekommen wie erwartet", "Came as expected"), asSaid)
		group(t("Gekommen, ohne dass wir damit gerechnet hatten", "Came although we had not counted on it"), more)
		group(t("Noch nicht entschieden", "Not decided yet"), open)
		group(t("Abgesagt", "Lost"), lost)
		b.WriteString(goal.In(lang))
		if r.Next.Year.High+r.Next.Once.High == 0 {
			b.WriteString("\n\n" + t("Für diesen Monat steht noch keine Entscheidung an.", "No decision is due in this month yet."))
		} else {
			b.WriteString("\n\n" + t("Für diesen Monat rechne ich mit ", "For this month I expect ") + r.Next.says(lang) + ".")
		}
		return b.String()
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	to, err := store.All[string](ctx, c.DB, `SELECT sub FROM kit_person WHERE admin=1 AND active=1 AND gone=0`)
	if err != nil {
		return err
	}
	if len(to) == 0 {
		to = []string{""}
	}
	ctx = act(ctx, "prepare", "Monat zusammengefasst", "Summed up the month")
	for _, sub := range to {
		if _, err := c.Desk.Propose(ctx, desk.Proposal{Kind: stepForecast, Input: raw, Ref: "forecast/" + or(sub, "all"), For: sub, Rank: 3,
			Title: words.T{De: "Was aus der Vorhersage für " + name.De + " wurde", En: "What became of the forecast for " + name.En}.Both(), Why: words.T{De: say("de"), En: say("en")}.Both()}); err != nil {
			return err
		}
	}
	return nil
}

// says is a range in words: 6.000 € bis 14.000 € im Jahr, dazu einmalig 0 € bis 1.500 €.
func (k Expected) says(lang string) string {
	t := func(de, en string) string { return words.T{De: de, En: en}.In(lang) }
	from := func(r Range) string {
		if r.Low == r.High { // agreed, not expected
			return money0(r.High, lang)
		}
		r.Low, r.High = rough(r.Low), rough(r.High)
		if r.Low == 0 {
			return t("bis zu ", "up to ") + money0(r.High, lang)
		}
		return money0(r.Low, lang) + t(" bis ", " to ") + money0(r.High, lang)
	}
	switch {
	case k.Once.High == 0:
		return from(k.Year) + t(" im Jahr", " a year")
	case k.Year.High == 0:
		return once(from(k.Once), lang)
	}
	return from(k.Year) + t(" im Jahr und ", " a year and ") + once(from(k.Once), lang)
}

func (w Worth) says(lang string) string {
	return Expected{Range{w.Year, w.Year, w.Year}, Range{w.Once, w.Once, w.Once}}.says(lang)
}

func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// rough is what is expected, by its first two digits, as the page shows it.
func rough(cents int64) int64 {
	step := int64(100)
	for step*100 <= cents {
		step *= 10
	}
	return (cents + step/2) / step * step
}

// money0 is an amount without cents.
func money0(cents int64, lang string) string {
	n := (cents + 50) / 100
	s := thousands(n)
	if lang == "de" {
		return s + " €"
	}
	return "€" + strings.ReplaceAll(s, ".", ",")
}

// euros1 is a deal's amount as agreed, in both languages.
func euros1(amount *int64, per Per) string {
	if amount == nil {
		return words.T{De: "ohne Betrag", En: "without an amount"}.Both()
	}
	unit := map[Per]words.T{Monthly: {De: " im Monat", En: " a month"}, Yearly: {De: " im Jahr", En: " a year"}, Once: {De: " einmalig", En: " one time"}}[per]
	return words.T{De: money0(*amount, "de") + unit.De, En: money0(*amount, "en") + unit.En}.Both()
}

// once is an amount that comes one time. An empty half of words.T stands for the other language, so it is no T.
func once(amount, lang string) string {
	if lang == "de" {
		return "einmalig " + amount
	}
	return amount + " one time"
}
