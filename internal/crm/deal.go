package crm

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Stage is how far a deal is.
type Stage string

const (
	Found     Stage = "found"     // we think they would fit
	Contacted Stage = "contacted" // they heard from us
	Talking   Stage = "talking"   // they answered
	Offer     Stage = "offer"     // they have an offer
	Won       Stage = "won"
	Lost      Stage = "lost"
)

// Stages in their order, with the word people read.
var Stages = []struct {
	Stage Stage
	Word  words.T
}{
	{Found, words.T{De: "Gefunden", En: "Found"}}, {Contacted, words.T{De: "Angesprochen", En: "Contacted"}}, {Talking, words.T{De: "Im Gespräch", En: "Talking"}},
	{Offer, words.T{De: "Angebot", En: "Offer"}}, {Won, words.T{De: "Kunde", En: "Customer"}}, {Lost, words.T{De: "Abgesagt", En: "Lost"}},
}

func (s Stage) rank() int {
	for i, x := range Stages {
		if x.Stage == s {
			return i
		}
	}
	return -1
}

// Per is what an amount is per.
type Per string

const (
	Once    Per = "once"
	Monthly Per = "month"
	Yearly  Per = "year"
)

// Deal is one chance to do business with a company.
type Deal struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"companyId" db:"company_id"`
	Company   string `json:"company"`
	Web       string `json:"web,omitempty" jsonschema:"their website, for the logo"`
	Title     string `json:"title" jsonschema:"what it is about"`
	Stage     Stage  `json:"stage"`
	Amount    *int64 `json:"amount,omitempty" jsonschema:"in cents; absent: not known yet"`
	Per       Per    `json:"per"`
	CloseOn   string `json:"closeOn,omitempty" db:"close_on" jsonschema:"the day a decision is expected"`
	Why       string `json:"why,omitempty" jsonschema:"why it stands where it stands"`
	RestUntil string `json:"restUntil,omitempty" db:"rest_until" jsonschema:"nothing to do before this day"`
	StageAt   string `json:"stageAt" db:"stage_at" jsonschema:"since when it is at this stage; empty: nobody knows, such as in a list that came in"`
	At        string `json:"at" jsonschema:"since when it is in here"`
	Owner     string `json:"owner,omitempty"`
	Came      string `json:"came,omitempty" jsonschema:"how the company came to us"`
	Reason    string `json:"reason,omitempty" jsonschema:"won or lost: what decided it, in a word or two other deals share"`
	Quote     string `json:"quote,omitempty" db:"reason_quote" jsonschema:"the sentence that says so"`
	MomentID  *int64 `json:"momentId,omitempty" db:"reason_moment" jsonschema:"where it stands"`
	Doc       string `json:"doc,omitempty" jsonschema:"the offer written for it in another app, such as erp/document/12; getAround says how it stands"`
	Warmth    string `json:"warmth,omitempty" db:"-"`
	LastAt    string `json:"lastAt,omitempty" db:"last_at"`
	LastDir   string `json:"lastDir,omitempty" db:"last_dir"`
	Ahead     string `json:"ahead,omitempty" jsonschema:"the next meeting with them"`
	Next      string `json:"next,omitempty" jsonschema:"the step that is prepared or planned"`
	NextID    int64  `json:"nextId,omitempty" db:"next_id" jsonschema:"its card: proposal/12"`

	// Open: how likely it is, by a rule that says why.
	Percent int    `json:"percent,omitempty" db:"-" jsonschema:"open: how likely it becomes a customer"`
	On      string `json:"on,omitempty" db:"-" jsonschema:"open: when it is likely decided, on the day they named or reckoned from how long deals usually take"`
	Less    []Less `json:"less,omitempty" db:"-" jsonschema:"why that is less than usual at its stage. quiet: silent for longer than a deal usually stays there. late: the day they wanted to decide has passed"`
	Stuck   int    `json:"stuck,omitempty" db:"-" jsonschema:"open, and at its stage for clearly longer than usual: for so many days"`
	Silent  bool   `json:"silent,omitempty" db:"-" jsonschema:"open, and nothing was heard for so long that hardly anything comes of it: closeDeals puts such ones aside"`

	// Won: how long it runs.
	Runs        bool   `json:"runs,omitempty" db:"-" jsonschema:"won: they have it now. false: it has ended, and it was won all the same"`
	RunsUntil   string `json:"runsUntil,omitempty" db:"runs_until" jsonschema:"its last day; empty: without an end"`
	Notice      string `json:"notice,omitempty" jsonschema:"how long before that day one has to give notice: 3 months, 6 weeks, 14 days"`
	NoticeBy    string `json:"noticeBy,omitempty" db:"-" jsonschema:"so this is the last day for it"`
	Renews      int    `json:"renews,omitempty" jsonschema:"by how many months it goes on by itself without a notice; 0: it ends"`
	TermsQuote  string `json:"termsQuote,omitempty" db:"terms_quote" jsonschema:"the sentence that says how long it runs"`
	TermsMoment *int64 `json:"termsMoment,omitempty" db:"terms_moment"`
	LeftWhy     string `json:"leftWhy,omitempty" db:"left_why" jsonschema:"they stop, or have stopped: what decided it"`
	// Only in the answer to updateDeal.
	Gone []string `json:"gone,omitempty" db:"-" jsonschema:"prepared steps that went with it, because they were to win this deal: tell the person"`
	// Only in the answer to createDeal.
	Besides []string `json:"besides,omitempty" db:"-" jsonschema:"what this customer has already: is the new one really another?"`
}

const dealCols = `SELECT d.id, d.company_id, c.name AS company, coalesce(nullif(c.domain,''),c.website) AS web, d.title, d.stage, d.amount, d.per, d.close_on, d.why, d.rest_until, d.stage_at, d.at, c.owner, c.came, d.reason, d.reason_quote, d.reason_moment, d.doc,
  d.runs_until, d.notice, d.renews, d.terms_quote, d.terms_moment, d.left_why,
  coalesce(l.at,'') AS last_at, coalesce(l.dir,'') AS last_dir,
  coalesce((SELECT min(at) FROM moment WHERE company_id=d.company_id AND kind='meeting' AND state<>'off' AND at>strftime('%Y-%m-%dT%H:%M:%fZ','now')),'') AS ahead,
  coalesce(n.title,'') AS next, coalesce(n.id,0) AS next_id
  FROM deal d JOIN company c ON c.id=d.company_id
  LEFT JOIN proposal n ON n.id = (SELECT id FROM proposal WHERE ref IN ('deal/'||d.id, 'company/'||d.company_id) AND state='open' ORDER BY rank DESC, id LIMIT 1)
  LEFT JOIN moment l ON l.id = (SELECT id FROM moment WHERE company_id=d.company_id AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at<=strftime('%Y-%m-%dT%H:%M:%fZ','now') ORDER BY at DESC LIMIT 1) `

// Worth is money in cents. What comes every year and what comes once are never one sum.
type Worth struct {
	Year int64 `json:"year" jsonschema:"what comes every year, in cents; a monthly amount counted for a year"`
	Once int64 `json:"once" jsonschema:"what comes one time, in cents: a number of its own, never add it to the other"`
}

func (w *Worth) add(v Worth) { w.Year, w.Once = w.Year+v.Year, w.Once+v.Once }

func worth(amount *int64, per Per) Worth {
	switch {
	case amount == nil:
		return Worth{}
	case per == Once:
		return Worth{Once: *amount}
	}
	return Worth{Year: yearly(amount, per)}
}

func (d Deal) worth() Worth { return worth(d.Amount, d.Per) }

// Pipeline is a list of deals with what it comes to.
type Pipeline struct {
	Deals  []Deal `json:"deals"`
	Open   Worth  `json:"open" jsonschema:"what the open ones among them would bring if all of them came"`
	Pays   Worth  `json:"pays" jsonschema:"what the ones that run bring"`
	Won90  Worth  `json:"won90" jsonschema:"what was won in the last 90 days"`
	Lost90 int    `json:"lost90" jsonschema:"how many deals were lost in the last 90 days"`
}

// whom picks the deals of one colleague.
type whom struct {
	Owner op.Whose `json:"owner,omitempty" jsonschema:"only the deals of companies this colleague looks after: a name or me; nobody: those without anyone; empty: all"`
}

func (w whom) of(ctx context.Context, ds []Deal) []Deal {
	if w.Owner == "" {
		return ds
	}
	return slices.DeleteFunc(slices.Clone(ds), func(d Deal) bool {
		return d.Owner != string(w.Owner) && (w.Owner != op.Nobody || d.Owner != "")
	})
}

type dealIn struct {
	Title     *string   `json:"title,omitempty" jsonschema:"what it is about, in a few words"`
	Stage     *Stage    `json:"stage,omitempty" jsonschema:"found, contacted (they heard from us), talking (they answered), offer (they have one), won or lost"`
	Amount    *op.Cents `json:"amount,omitempty" jsonschema:"in cents, 80000, or with the currency, 800 €; 0: not known. Always together with per"`
	Per       *Per      `json:"per,omitempty" jsonschema:"what the amount is for: once, month or year. Said for a quarter or for several years: work out the year and tell the person"`
	CloseOn   *op.Day   `json:"closeOn,omitempty" jsonschema:"the day a decision is expected, 2026-03-31; empty clears it"`
	Why       *string   `json:"why,omitempty" jsonschema:"why it stands where it stands, for lost: what decided it"`
	RestUntil *op.Day   `json:"restUntil,omitempty" jsonschema:"let it rest until this day; empty: go on now"`
	Reason    *string   `json:"reason,omitempty" jsonschema:"for won and lost: what decided it, in one to three words. Take one of those used before (getOutlook) when it fits"`

	RunsUntil *op.Day `json:"runsUntil,omitempty" jsonschema:"for won: the last day of the contract, such as 2027-03-31; a later day is a renewal; empty: it has no end"`
	Notice    *string `json:"notice,omitempty" jsonschema:"for won: how long before that day notice has to be given, such as 3 months, 6 weeks or 14 days; empty: none"`
	Renews    *int    `json:"renews,omitempty" jsonschema:"for won: by how many months it goes on by itself when nobody gives notice; 0: it ends"`
	Left      *op.Day `json:"left,omitempty" jsonschema:"a customer stops: the last day they have it. The deal stays won, and no longer counts after that day"`
	LeftWhy   *string `json:"leftWhy,omitempty" jsonschema:"with left: what decided it, in one to three words"`
}

func (in dealIn) set() store.Set {
	s := store.Set{}
	if t := text(in.Title); t != nil && *t != "" {
		s["title"] = *t
	}
	if in.Amount != nil {
		if s["amount"] = int64(*in.Amount); *in.Amount == 0 {
			s["amount"] = nil
		}
	}
	put(s, "close_on", text(in.CloseOn))
	put(s, "why", text(in.Why))
	put(s, "rest_until", text(in.RestUntil))
	if in.Reason != nil { // their word, so the sentence found before no longer proves it
		s["reason"], s["reason_quote"], s["reason_moment"] = strings.TrimSpace(*in.Reason), "", nil
	}
	if in.Stage != nil {
		s["stage"] = string(*in.Stage)
	}
	if in.Per != nil {
		s["per"] = string(*in.Per)
	}
	put(s, "runs_until", text(in.RunsUntil))
	put(s, "notice", text(in.Notice))
	put(s, "renews", in.Renews)
	if in.RunsUntil != nil && *in.RunsUntil != "" { // it goes on
		s["left_why"] = ""
	}
	if in.Left != nil && *in.Left != "" {
		s["runs_until"], s["renews"] = *text(in.Left), 0
	}
	put(s, "left_why", text(in.LeftWhy))
	return s
}

// wrong says what cannot be: a period somebody would rely on.
func (in dealIn) wrong() error {
	if in.Notice != nil && strings.TrimSpace(*in.Notice) != "" {
		if _, _, ok := period(*in.Notice); !ok {
			return fault.Bad("Diese Kündigungsfrist verstehe ich nicht. | | Schreib sie als 3 months, 6 weeks oder 14 days.", "I do not understand this notice period. | | Write it as 3 months, 6 weeks or 14 days.")
		}
	}
	return nil
}

// said is what a person set themselves, so that nothing read later changes it. An amount means nothing
// without what it is per: they go together.
func (in dealIn) said() (out []string) {
	for k, yes := range map[string]bool{"title": in.Title != nil && strings.TrimSpace(*in.Title) != "", "amount": in.Amount != nil, "per": in.Per != nil || in.Amount != nil, "close_on": in.CloseOn != nil,
		"runs_until": in.RunsUntil != nil || in.Left != nil, "notice": in.Notice != nil, "renews": in.Renews != nil || in.Left != nil, "left_why": in.LeftWhy != nil} {
		if yes {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

func (c *CRM) deal(ctx context.Context, id int64) (Deal, error) {
	d, err := store.One[Deal](ctx, c.DB, dealCols+`WHERE d.id=?`, id)
	if errors.Is(err, store.ErrNone) {
		return d, fault.Missing("Dieses Geschäft", "This deal")
	}
	return d.now(c.day(0)), err
}

func (c *CRM) dealsWhere(ctx context.Context, where string, args ...any) ([]Deal, error) {
	ds, err := store.All[Deal](ctx, c.DB, dealCols+where, args...)
	for i := range ds {
		ds[i] = ds[i].now(c.day(0))
	}
	return ds, err
}

// now fills in what a day makes of a deal.
func (d Deal) now(today string) Deal {
	d.Warmth = warmth(d.LastAt, d.Stage)
	d.Runs, d.NoticeBy = d.runs(today), noticeBy(d.RunsUntil, d.Notice)
	return d
}

// open is the deal that is under way with a company, if there is one.
func (c *CRM) openDeal(ctx context.Context, company int64) (Deal, bool) {
	d, err := store.One[Deal](ctx, c.DB, dealCols+`WHERE d.company_id=? AND d.stage NOT IN ('won','lost') ORDER BY d.id DESC LIMIT 1`, company)
	return d, err == nil
}

// move brings a deal to a stage. Only ever forward when a rule does it.
func (c *CRM) move(ctx context.Context, d Deal, to Stage, why string) error {
	if d.Stage == to {
		return nil
	}
	s := store.Set{"stage": string(to), "stage_at": store.Now(), "rest_until": ""}
	if why != "" {
		s["why"] = why
	}
	if d.Reason != "" { // it goes on after all
		s["reason"], s["reason_quote"], s["reason_moment"] = "", "", nil
	}
	return c.DB.Update(ctx, "deal", d.ID, s)
}

func (c *CRM) deals() {
	op.Add(c.R, op.Op{Name: "listDeals", Kind: op.Read, Brief: briefDeals, Title: words.T{De: "Geschäfte ansehen", En: "See the deals"},
		About: "All deals under way with stage, amount, chance, last contact and the next step, plus what was won or lost in this quarter and the last 90 days. With running instead: what customers have now, what they pay and until when it runs. With owner: only one colleague's. For questions about how business is going, what is likely to come in, what is stuck or how a goal stands use getOutlook: it has counted that."},
		func(ctx context.Context, in struct {
			whom
			Running bool `json:"running,omitempty" jsonschema:"instead: the won deals that run now, which is what customers pay"`
		}) (Pipeline, error) {
			var p Pipeline
			b, err := c.ledger(ctx)
			if err != nil {
				return p, err
			}
			// The quarter that runs is there whole, so that what was won for its goal can be seen one by one.
			from, _, _ := daysOf(quarter(b.now), b.now.Location())
			since := ago(90)
			for _, d := range in.of(ctx, b.deals) {
				open := d.Stage != Won && d.Stage != Lost
				if d.Runs {
					p.Pays.add(d.worth())
				}
				switch { // the sums say how it is, whichever deals were asked for
				case open:
					p.Open.add(d.worth())
				case d.StageAt < since:
				case d.Stage == Won:
					p.Won90.add(d.worth())
				default:
					p.Lost90++
				}
				if in.Running && d.Runs || !in.Running && (open || d.StageAt >= min(since, store.Time(from))) {
					p.Deals = append(p.Deals, d)
				}
			}
			slices.SortStableFunc(p.Deals, func(a, b Deal) int {
				return cmp.Or(cmp.Compare(yearly(b.Amount, b.Per), yearly(a.Amount, a.Per)), cmp.Compare(b.ID, a.ID))
			})
			return p, nil
		})
	type create struct {
		CompanyID int64 `json:"companyId"`
		dealIn
	}
	op.Add(c.R, op.Op{Name: "createDeal", Kind: op.Write, Said: []string{"amount"}, Retold: []string{"title", "why", "reason", "leftWhy"}, Brief: briefOneDeal, Title: words.T{De: "Geschäft angelegt", En: "Added a deal"}, Does: words.T{De: "Geschäft anlegen", En: "Add a deal"},
		About: "Starts a deal with a company: a chance to sell them something. One per thing they might buy; look at getCompany first, it may be there already. If they buy already and only the amount changes, use updateDeal: a second deal counts on top."},
		func(ctx context.Context, in create) (Deal, error) {
			x, err := c.company(ctx, in.CompanyID)
			if err := cmp.Or(err, in.wrong()); err != nil {
				return Deal{}, err
			}
			if in.Amount != nil && *in.Amount != 0 && in.Per == nil && !who.From(ctx).Via.Hand() {
				return Deal{}, fault.Bad("Ist der Betrag einmalig, im Monat oder im Jahr? | Davon hängt ab, was im Jahr zusammenkommt. | Gib per dazu an: once, month oder year.", "Is the amount one-off, monthly or yearly? | What comes in over a year depends on it. | Give per along with it: once, month or year. Ask the person if nobody said.")
			}
			there, err := store.All[Deal](ctx, c.DB, dealCols+`WHERE d.company_id=? ORDER BY d.stage='lost', d.id DESC LIMIT 5`, x.ID)
			if err != nil {
				return Deal{}, err
			}
			s := in.set()
			if t, _ := s["title"].(string); t == "" {
				s["title"] = x.Name
			}
			if s["stage"] == nil {
				s["stage"] = string(Talking)
			}
			if v := who.From(ctx).Via; v != who.Auto && v != who.Rule && v != who.Visitor {
				s["fixed"] = js(in.said()) // as if they had changed it afterwards
			}
			s["company_id"], s["at"], s["stage_at"] = x.ID, store.Now(), store.Now()
			store.Note(ctx, ref("company", x.ID), x.Name)
			id, err := c.DB.Insert(ctx, "deal", s)
			if err != nil {
				return Deal{}, err
			}
			d, err := c.deal(ctx, id)
			for _, o := range there {
				if o.Stage != Lost {
					d.Besides = append(d.Besides, ref("deal", o.ID)+": "+o.Title+strings.TrimSuffix(", "+string(o.Stage)+", "+euros1(o.Amount, o.Per), ", "))
				}
			}
			return d, err
		})
	type update struct {
		ID int64 `json:"id" jsonschema:"the deal's number"`
		dealIn
	}
	op.Add(c.R, op.Op{Name: "updateDeal", Kind: op.Write, Said: []string{"amount"}, Retold: []string{"title", "why", "reason", "leftWhy"}, Brief: briefOneDeal, Title: words.T{De: "Geschäft geändert", En: "Changed a deal"}, Does: words.T{De: "Geschäft ändern", En: "Change a deal"},
		About: "Changes a deal: its stage (also won and lost), amount, expected day, or lets it rest until a day. For a won one: until when it runs, the notice period, whether it goes on by itself, and that they stop (left, leftWhy). Never set a won deal to lost because a customer leaves: it was won. Only the fields given change."},
		func(ctx context.Context, in update) (Deal, error) {
			d, err := c.deal(ctx, in.ID)
			if err := cmp.Or(err, in.wrong()); err != nil {
				return d, err
			}
			s := in.set()
			if in.Stage != nil && *in.Stage != d.Stage {
				s["stage_at"] = store.Now()
				if in.RestUntil == nil {
					s["rest_until"] = ""
				}
				if in.Why == nil {
					s["why"] = "" // why it stood where it stood
				}
				if in.Reason == nil {
					s["reason"], s["reason_quote"], s["reason_moment"] = "", "", nil
				}
			}
			store.Note(ctx, ref("company", d.CompanyID), d.Company)
			keep := store.Set{}
			for _, k := range in.said() {
				if v, ok := s[k]; ok {
					keep[k] = v
					delete(s, k)
				} else {
					keep[k] = string(d.Per)
				}
			}
			if _, ok := keep["runs_until"]; ok { // their word, so the sentence found before no longer proves it
				s["terms_quote"], s["terms_moment"] = "", nil
			}
			var gone []string
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if len(s) > 0 { // the stage moves on with what happens, whoever set it last
					if err := c.DB.Update(ctx, "deal", d.ID, s); err != nil {
						return err
					}
				}
				if err := c.change(ctx, "deal", d.ID, keep); err != nil {
					return err
				}
				if in.RunsUntil != nil || in.Left != nil { // what the card about its end asked for is settled
					if err := c.Desk.Drop(ctx, ref("deal", d.ID), ""); err != nil {
						return err
					}
				}
				if in.Stage != nil && (*in.Stage == Lost || *in.Stage == Won) || in.RestUntil != nil && *in.RestUntil != "" {
					gone, err = c.settled(ctx, d.CompanyID)
					return err
				}
				return nil
			})
			if err != nil {
				return d, err
			}
			d, err = c.deal(ctx, d.ID)
			d.Gone = gone
			return d, err
		})
}

// yearly is what an amount weighs beside others. Never a sum for people: once is no year, see worth.
func yearly(amount *int64, per Per) int64 {
	switch {
	case amount == nil:
		return 0
	case per == Monthly:
		return *amount * 12
	}
	return *amount
}
