package crm

import (
	"context"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/who"
)

// What an AI reads of the long answers. A page draws a list with the whole record beside every line, a logo
// and a chart; an AI needs the name, the number to go on with, and what is worth saying. The field that
// stands in the short type hides the one of the same name in the long one.

// wholeUntil is how many records come whole: whoever finds a handful goes on with one of them.
const wholeUntil = 8

type briefDeal struct {
	Deal
	CompanyID int64  `json:"companyId,omitempty"`
	Company   string `json:"company,omitempty"`
	Web       string `json:"web,omitempty"`
	At        string `json:"at,omitempty"`
	LastDir   string `json:"lastDir,omitempty"`
	MomentID  *int64 `json:"momentId,omitempty"`
	Terms     *int64 `json:"termsMoment,omitempty"`
}

func shortDeal(d Deal) briefDeal {
	return briefDeal{Deal: d, CompanyID: d.CompanyID, Company: d.Company, MomentID: d.MomentID, Terms: d.TermsMoment}
}

// lineDeal is a deal where only its name and its size are of interest.
type lineDeal struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	Title     string `json:"title"`
	Stage     Stage  `json:"stage"`
	Amount    *int64 `json:"amount,omitempty"`
	Per       Per    `json:"per"`
	Why       string `json:"why,omitempty"`
	LastAt    string `json:"lastAt,omitempty"`
	LeftWhy   string `json:"leftWhy,omitempty"`
}

func nameDeal(d Deal) lineDeal {
	return lineDeal{d.ID, d.CompanyID, d.Company, d.Title, d.Stage, d.Amount, d.Per, or(d.Reason, d.Why), d.LastAt, d.LeftWhy}
}

type briefFirm struct {
	Company
	Website    string `json:"website,omitempty"`
	StandingAt string `json:"standingAt,omitempty"`
	CameQuote  string `json:"cameQuote,omitempty"`
	At         string `json:"at,omitempty"`
}

// lineFirm is a company in a long list. findCompanies with its name, or getCompany, has the rest.
type lineFirm struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	City     string `json:"city,omitempty"`
	Industry string `json:"industry,omitempty"`
	Owner    string `json:"owner,omitempty"`
	Stage    Stage  `json:"stage,omitempty"`
	Amount   *int64 `json:"amount,omitempty"`
	Per      Per    `json:"per,omitempty"`
	Beside   Stage  `json:"beside,omitempty"`
	Left     string `json:"left,omitempty"`
	LastAt   string `json:"lastAt,omitempty"`
	Warmth   string `json:"warmth,omitempty"`
	Hit      string `json:"hit,omitempty"`
}

func lineOf(c Company) lineFirm {
	return lineFirm{c.ID, c.Name, c.City, c.Industry, c.Owner, c.Stage, c.Amount, c.Per, c.Beside, c.Left, c.LastAt, c.Warmth, c.Hit}
}

type briefMoment struct {
	Moment
	CompanyID int64      `json:"companyId,omitempty"`
	Company   string     `json:"company,omitempty"`
	Heads     *Heads     `json:"heads,omitempty"`
	With      []mail.Who `json:"with,omitempty"` // whoever is on the other side
	State     string     `json:"state,omitempty"`
	Read      bool       `json:"read,omitempty"`
	Says      string     `json:"says,omitempty"`
}

func shortMoment(m Moment) briefMoment {
	s := briefMoment{Moment: m, CompanyID: m.CompanyID, Company: m.Company}
	if m.State != "here" && m.State != "sent" {
		s.State = m.State
	}
	if m.Dir == "us" {
		s.With = m.Heads.To
	} else if m.Heads.From.Address != "" || m.Heads.From.Name != "" {
		s.With = []mail.Who{m.Heads.From}
	}
	return s
}

type briefPromise struct {
	Promise
	CompanyID int64  `json:"companyId,omitempty"`
	Company   string `json:"company,omitempty"`
	At        string `json:"at,omitempty"`
}

type briefFact struct {
	Fact
	CompanyID int64  `json:"companyId,omitempty"`
	At        string `json:"at,omitempty"`
}

// briefStep is a card without what it runs with: getProposal has the mail it would send.
type briefStep struct {
	ID      int64      `json:"id"`
	Op      string     `json:"op,omitempty"`
	Title   string     `json:"title"`
	Company string     `json:"company,omitempty"`
	Ref     string     `json:"ref,omitempty"`
	Why     string     `json:"why,omitempty"`
	Without string     `json:"without,omitempty"`
	For     string     `json:"for,omitempty"`
	State   desk.State `json:"state,omitempty"`
	Until   string     `json:"until,omitempty"`
	Meeting string     `json:"meeting,omitempty"`
	Dial    string     `json:"dial,omitempty"`
}

func stepOf(ctx context.Context) func(p desk.Proposal) briefStep {
	me := who.From(ctx).Sub
	return func(p desk.Proposal) briefStep {
		s := briefStep{ID: p.ID, Op: p.Op, Title: p.Title, Ref: p.Ref, Why: p.Why, Without: p.Without, Until: p.Until}
		if p.State != "open" {
			s.State = p.State
		}
		if p.For != me {
			s.For = p.For
		}
		return s
	}
}

func each[A, B any](in []A, f func(A) B) []B {
	out := make([]B, len(in))
	for i, x := range in {
		out[i] = f(x)
	}
	return out
}

var (
	briefToday = op.Short(func(ctx context.Context, t Today) any {
		return struct {
			Cards  []briefStep    `json:"cards"`
			Ahead  []briefMoment  `json:"ahead"`
			Ours   []briefPromise `json:"ours"`
			Theirs []briefPromise `json:"theirs"`
			Lately any            `json:"lately"`
			Today
		}{each(t.Cards, func(c Card) briefStep {
			s := stepOf(ctx)(c.Proposal)
			if c.Company != nil {
				s.Company = c.Company.Name
			}
			if c.Meeting != nil {
				s.Meeting = c.Meeting.At
			}
			s.Dial = c.Dial
			return s
		}), each(t.Ahead, shortMoment), each(t.Ours, func(p Promise) briefPromise { return briefPromise{p, p.CompanyID, p.Company, ""} }), each(t.Theirs, func(p Promise) briefPromise { return briefPromise{p, p.CompanyID, p.Company, ""} }), struct {
			Lately
			Moved []lineDeal `json:"moved"`
		}{t.Lately, each(t.Lately.Moved, nameDeal)}, t}
	})
	briefOutlook = op.Short(func(_ context.Context, o Outlook) any {
		type stuck struct {
			Stuck
			Deal lineDeal `json:"deal"`
		}
		type moved struct {
			Moved
			Deal lineDeal `json:"deal"`
		}
		type because struct {
			Because
			Deals []string `json:"deals"`
		}
		for i := range o.Coming {
			for j := range o.Coming[i].Deals {
				o.Coming[i].Deals[j].Web = ""
			}
		}
		for i := range o.Months {
			for j := range o.Months[i].Deals {
				o.Months[i].Deals[j].Web = ""
			}
		}
		return struct {
			Outlook
			Stuck  []stuck    `json:"stuck"`
			Moved  []moved    `json:"moved"`
			Why    []because  `json:"why"`
			Unsaid []lineDeal `json:"unsaid"`
			Gone   []lineDeal `json:"gone"`
		}{o, each(o.Stuck, func(s Stuck) stuck { return stuck{s, nameDeal(s.Deal)} }), each(o.Moved, func(m Moved) moved { return moved{m, nameDeal(m.Deal)} }),
			each(o.Why, func(b Because) because { return because{b, each(b.Deals, func(d Deal) string { return d.Company })} }), each(o.Unsaid, nameDeal), each(o.Gone, nameDeal)}
	})
	briefCompany = op.Short(func(ctx context.Context, w Whole) any {
		inside := func(d Deal) briefDeal { s := shortDeal(d); s.CompanyID, s.Company = 0, ""; return s }
		return struct {
			Company briefFirm `json:"company"`
			Whole
			Deals    []briefDeal    `json:"deals"`
			Ahead    []briefMoment  `json:"ahead"`
			Moments  []briefMoment  `json:"moments"`
			Facts    []briefFact    `json:"facts"`
			Promises []briefPromise `json:"promises"`
			Weeks    *struct{}      `json:"weeks,omitempty"` // a chart's; rhythm says it in a sentence
			Steps    []briefStep    `json:"steps"`
		}{Whole: w, Company: briefFirm{Company: w.Company}, Deals: each(w.Deals, inside), Ahead: each(w.Ahead, here), Moments: each(w.Moments, here),
			Facts: each(w.Facts, func(f Fact) briefFact { return briefFact{f, 0, ""} }), Promises: each(w.Promises, func(p Promise) briefPromise { return briefPromise{p, 0, "", ""} }), Steps: each(w.Steps, stepOf(ctx))}
	})
	briefPerson = op.Short(func(_ context.Context, k Known) any {
		return struct {
			Known
			Company  briefFirm      `json:"company"`
			Deals    []briefDeal    `json:"deals"`
			Moments  []briefMoment  `json:"moments"`
			Promises []briefPromise `json:"promises"`
			Facts    []briefFact    `json:"facts"`
		}{k, briefFirm{Company: k.Company}, each(k.Deals, shortDeal), each(k.Moments, here), each(k.Promises, func(p Promise) briefPromise { return briefPromise{p, 0, "", ""} }), each(k.Facts, func(f Fact) briefFact { return briefFact{f, 0, ""} })}
	})
	briefCompanies = op.Short(func(_ context.Context, cs Companies) any {
		if len(cs.Companies) <= wholeUntil {
			return struct {
				List []briefFirm `json:"companies"`
				Companies
			}{each(cs.Companies, func(c Company) briefFirm { return briefFirm{Company: c} }), cs}
		}
		return struct {
			List []lineFirm `json:"companies"`
			Companies
		}{each(cs.Companies, lineOf), cs}
	})
	briefCircle = op.Short(func(_ context.Context, c Circle) any {
		type ring struct {
			Ring
			Companies []lineFirm `json:"companies"`
		}
		return struct {
			Circle
			Rings []ring `json:"rings"`
		}{c, each(c.Rings, func(r Ring) ring { return ring{r, each(r.Companies, lineOf)} })}
	})
	briefDeals = op.Short(func(_ context.Context, d Pipeline) any {
		return struct {
			Pipeline
			List []briefDeal `json:"deals"`
		}{d, each(d.Deals, shortDeal)}
	})
	briefOneDeal   = op.Short(func(_ context.Context, d Deal) any { return shortDeal(d) })
	briefOneMoment = op.Short(func(_ context.Context, m Moment) any {
		s := shortMoment(m)
		if m.Text != "" && len(m.Text) > 12 && m.State != "off" {
			s.Says = "Kept. What follows from it (facts, promises, the stage, the next step) is being read now: getUnderstood shows it in a few seconds."
		}
		return s
	})
	briefOneCompany = op.Short(func(_ context.Context, c Company) any { return briefFirm{Company: c} })
	briefMoments    = op.Short(func(_ context.Context, m Moments) any {
		return struct {
			Moments []briefMoment `json:"moments"`
		}{each(m.Moments, shortMoment)}
	})
)

// here is a moment on the page of its company.
func here(m Moment) briefMoment {
	s := shortMoment(m)
	s.CompanyID, s.Company = 0, ""
	return s
}
