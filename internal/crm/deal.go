package crm

import (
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
	StageAt   string `json:"stageAt" db:"stage_at" jsonschema:"since when it is at this stage"`
	Owner     string `json:"owner,omitempty"`
	Reason    string `json:"reason,omitempty" jsonschema:"won or lost: what decided it, in a word or two other deals share"`
	Quote     string `json:"quote,omitempty" db:"reason_quote" jsonschema:"the sentence that says so"`
	MomentID  *int64 `json:"momentId,omitempty" db:"reason_moment" jsonschema:"where it stands"`
	Doc       string `json:"doc,omitempty" jsonschema:"the offer written for it in another app, such as erp/document/12; getAround says how it stands"`
	Warmth    string `json:"warmth,omitempty" db:"-"`
	LastAt    string `json:"lastAt,omitempty" db:"last_at"`
	LastDir   string `json:"lastDir,omitempty" db:"last_dir"`
	Next      string `json:"next,omitempty" jsonschema:"the step that is prepared or planned"`
	// Only in the answer to updateDeal.
	Gone []string `json:"gone,omitempty" db:"-" jsonschema:"prepared steps that went with it, because they were to win this deal: tell the person"`
}

const dealCols = `SELECT d.id, d.company_id, c.name AS company, coalesce(nullif(c.domain,''),c.website) AS web, d.title, d.stage, d.amount, d.per, d.close_on, d.why, d.rest_until, d.stage_at, c.owner, d.reason, d.reason_quote, d.reason_moment, d.doc,
  coalesce(l.at,'') AS last_at, coalesce(l.dir,'') AS last_dir,
  coalesce((SELECT title FROM proposal WHERE ref='company/'||d.company_id AND state='open' ORDER BY rank DESC LIMIT 1),'') AS next
  FROM deal d JOIN company c ON c.id=d.company_id
  LEFT JOIN moment l ON l.id = (SELECT id FROM moment WHERE company_id=d.company_id AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at<=strftime('%Y-%m-%dT%H:%M:%fZ','now') ORDER BY at DESC LIMIT 1) `

// Pipeline is all deals under way, and what was won lately.
type Pipeline struct {
	Deals []Deal `json:"deals"`
	// Moves say how many went on to each stage in the last 90 days, for the picture.
	Won90  int64 `json:"won90" jsonschema:"what was won in the last 90 days, in cents, a monthly or yearly amount counted for a year"`
	Lost90 int   `json:"lost90" jsonschema:"how many deals were lost in the last 90 days"`
}

type dealIn struct {
	Title     *string `json:"title,omitempty" jsonschema:"what it is about, in a few words"`
	Stage     *Stage  `json:"stage,omitempty" jsonschema:"found, contacted (they heard from us), talking (they answered), offer (they have one), won or lost"`
	Amount    *int64  `json:"amount,omitempty" jsonschema:"in cents"`
	Per       *Per    `json:"per,omitempty" jsonschema:"what the amount is per"`
	CloseOn   *string `json:"closeOn,omitempty" jsonschema:"the day a decision is expected, such as 2026-03-31; empty clears it"`
	Why       *string `json:"why,omitempty" jsonschema:"why it stands where it stands, for lost: what decided it"`
	RestUntil *string `json:"restUntil,omitempty" jsonschema:"let it rest until this day; empty: go on now"`
	Reason    *string `json:"reason,omitempty" jsonschema:"for won and lost: what decided it, in one to three words. Take one of those used before (getOutlook) when it fits"`
}

func (in dealIn) set() store.Set {
	s := store.Set{}
	if t := text(in.Title); t != nil && *t != "" {
		s["title"] = *t
	}
	put(s, "amount", in.Amount)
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
	return s
}

// said is what a person set themselves, so that nothing read later changes it. An amount means nothing
// without what it is per: they go together.
func (in dealIn) said() (out []string) {
	for k, yes := range map[string]bool{"title": in.Title != nil && strings.TrimSpace(*in.Title) != "", "amount": in.Amount != nil, "per": in.Per != nil || in.Amount != nil, "close_on": in.CloseOn != nil} {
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
	d.Warmth = warmth(d.LastAt, d.Stage)
	return d, err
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
	op.Add(c.R, op.Op{Name: "listDeals", Kind: op.Read, Title: words.T{De: "Pipeline ansehen", En: "See the pipeline"},
		About: "All deals under way, plus what was won or lost in the last 90 days: company, stage, amount, last contact and the next step. For questions about how business is going, what is likely to come in or what is stuck use getOutlook: it has counted that."},
		func(ctx context.Context, _ none) (Pipeline, error) {
			var p Pipeline
			since := ago(90)
			ds, err := store.All[Deal](ctx, c.DB, dealCols+`WHERE d.stage NOT IN ('won','lost') OR d.stage_at>=? ORDER BY coalesce(d.amount,0) DESC, d.id DESC`, since)
			if err != nil {
				return p, err
			}
			for i := range ds {
				ds[i].Warmth = warmth(ds[i].LastAt, ds[i].Stage)
				if ds[i].Stage == Won {
					p.Won90 += yearly(ds[i].Amount, ds[i].Per)
				}
				if ds[i].Stage == Lost {
					p.Lost90++
				}
			}
			p.Deals = ds
			return p, nil
		})
	type create struct {
		CompanyID int64 `json:"companyId"`
		dealIn
	}
	op.Add(c.R, op.Op{Name: "createDeal", Kind: op.Write, Title: words.T{De: "Geschäft angelegt", En: "Added a deal"},
		About: "Starts a deal with a company: a chance to sell them something. One per thing they might buy; look at getCompany first, it may be there already."},
		func(ctx context.Context, in create) (Deal, error) {
			x, err := c.company(ctx, in.CompanyID)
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
			return c.deal(ctx, id)
		})
	type update struct {
		ID int64 `json:"id" jsonschema:"the deal's number"`
		dealIn
	}
	op.Add(c.R, op.Op{Name: "updateDeal", Kind: op.Write, Title: words.T{De: "Geschäft geändert", En: "Changed a deal"},
		About: "Changes a deal: its stage (also won and lost), amount, expected day, or lets it rest until a day. Only the fields given change."},
		func(ctx context.Context, in update) (Deal, error) {
			d, err := c.deal(ctx, in.ID)
			if err != nil {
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

// yearly is what an amount comes to in a year.
func yearly(amount *int64, per Per) int64 {
	switch {
	case amount == nil:
		return 0
	case per == Monthly:
		return *amount * 12
	}
	return *amount
}
