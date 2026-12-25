package crm

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// What follows from what was told or decided, and what no longer does.

// settled takes the steps off the desk that were to win a deal which is won, lost or rests now. What they
// wait for stays: an answer to their mail, what we promised, and what a person asked for. It says what went.
func (c *CRM) settled(ctx context.Context, company int64) (gone []string, err error) {
	ps, err := store.All[desk.Proposal](ctx, c.DB, `SELECT id, kind, title, input FROM proposal WHERE state IN ('open','later','timed','failed') AND ref=? AND by_sub='' AND kind IN (?,?,?,?,?) AND id NOT IN (SELECT proposal_id FROM x_asked) ORDER BY id`,
		ref("company", company), "sendMail", stepCall, stepLetter, stepTask, stepOffer)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		var in struct {
			ReplyTo   int64 `json:"replyTo"`
			PromiseID int64 `json:"promiseId"`
			MomentID  int64 `json:"momentId"`
		}
		if json.Unmarshal(p.Input, &in) != nil || in.PromiseID != 0 || c.waits(ctx, max(in.ReplyTo, in.MomentID)) {
			continue
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE id=?`, store.Now(), p.ID); err != nil {
			return nil, err
		}
		gone = append(gone, p.Title)
	}
	return gone, nil
}

// waits says whether a text of theirs has no answer yet.
func (c *CRM) waits(ctx context.Context, moment int64) bool {
	m, err := c.moment(ctx, moment)
	if err != nil || m.Dir != "them" {
		return false
	}
	n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM moment WHERE company_id=? AND dir IN ('us','both') AND state<>'off' AND thread NOT LIKE 'ics:%' AND thread NOT LIKE 'many:%' AND at>? AND at<=?`, m.CompanyID, m.At, store.Now())
	return err == nil && n == 0
}

// restsSince is when a deal was put to rest: what they wrote after that wants an answer all the same.
func (c *CRM) restsSince(ctx context.Context, d Deal) string {
	at, err := store.One[string](ctx, c.DB, `SELECT coalesce(max(a.at),'') FROM kit_change h JOIN kit_act a ON a.id=h.act WHERE h.tbl='deal' AND h.rid=? AND json_extract(h.after,'$.rest_until')<>''`, d.ID)
	if err != nil || at == "" {
		return store.Now()
	}
	return at
}

// owed lines up what a colleague promised who does not look after this customer: the step for it lies on theirs.
func (c *CRM) owed(ctx context.Context, x Company, w Whole) error {
	keeper := c.keeper(ctx, x)
	for _, p := range w.Promises {
		if p.State != Open || !p.Ours || p.Owner == "" || p.Owner == keeper || p.Due == "" || p.Due > c.day(1) {
			continue
		}
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE ref=?`, ref("promise", p.ID)); err != nil {
			return err
		} else if n > 0 {
			continue // it lies there, or they said no to it
		}
		if err := c.Jobs.Add(ctx, "next", ref("promise", p.ID), nextIn{ID: x.ID, Promise: p.ID}, time.Time{}); err != nil {
			return err
		}
	}
	return nil
}

// toldBy says on somebody's step that a colleague promised it for them, and where. Nothing for what is their own.
func (c *CRM) toldBy(ctx context.Context, p Promise, sub string) string {
	if p.MomentID == nil {
		return ""
	}
	m, err := c.moment(ctx, *p.MomentID)
	if err != nil || m.By == "" || m.By == sub || m.Kind == Mail {
		return ""
	}
	name, _, _ := strings.Cut(c.somebody(ctx, m.By), " ")
	if name == "" {
		return ""
	}
	at := store.Parse(m.At).In(c.Config.Zone).Weekday()
	after := map[Kind]words.T{Call: {De: "nach dem Telefonat", En: "after the call"}, Meeting: {De: "nach dem Termin", En: "after the meeting"}}[m.Kind]
	if after.Empty() {
		after = words.T{De: "aus der Notiz", En: "from the note"}
	}
	return "[" + words.T{De: "Von " + name + ", " + after.De + " am " + weekdays["de"][at], En: "From " + name + ", " + after.En + " on " + weekdays["en"][at]}.Both() + "](#" + ref("moment", m.ID) + ")."
}

// handed keeps on a step who passed it on, so that whoever finds it knows where it comes from.
func (c *CRM) handed(ctx context.Context, p desk.Proposal) error {
	name, _, _ := strings.Cut(c.somebody(ctx, me(ctx)), " ")
	if p.For == "" || p.For == me(ctx) || name == "" {
		return nil
	}
	return c.DB.Update(ctx, "proposal", p.ID, store.Set{"why": words.T{De: name + " gibt dir das weiter.", En: name + " passes this on to you."}.Both() + " " + p.Why})
}

// overtaken says whether what waits was to sell something, and a complaint came in since.
func (c *CRM) overtaken(ctx context.Context, company int64, ps []desk.Proposal) bool {
	x, err := c.company(ctx, company)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(ps, func(p desk.Proposal) bool {
		if p.By != "" || p.Kind != "sendMail" && p.Kind != stepOffer && p.Kind != stepCall {
			return false
		}
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM x_asked WHERE proposal_id=?`, p.ID); err != nil || n > 0 {
			return false
		}
		u := c.seenBy(ctx, x, or(p.For, c.keeper(ctx, x))).Upset
		return u != "" && p.At < u
	})
}

// looked keeps that a step was looked for and none came of it.
func (c *CRM) looked(ctx context.Context, x Company, why string) error {
	_, _, err := c.DB.Exec(ctx, `INSERT INTO x_looked (company_id, at, why) VALUES (?,?,?) ON CONFLICT DO UPDATE SET at=excluded.at, why=excluded.why`, x.ID, store.Now(), strings.TrimSpace(why))
	return err
}

// Still says why no step lies there.
type Still struct {
	Making bool     `json:"making,omitempty" jsonschema:"one is being prepared right now"`
	Lacks  []string `json:"lacks,omitempty" jsonschema:"nothing can be prepared because nobody there can be reached: what is missing of mail, phone and address"`
	Why    string   `json:"why,omitempty" jsonschema:"what was found when somebody last looked for a step"`
	Again  string   `json:"again,omitempty" jsonschema:"the day it is looked at again by itself"`
}

// lacking is what is missing to reach anybody there; nothing when one way is open.
func (c *CRM) lacking(ctx context.Context, x Company, people []Person, k Contact) (out []string) {
	mail, phone := false, x.Phone != ""
	for _, p := range people {
		if c.hasLeft(ctx, p.ID) {
			continue
		}
		phone = phone || p.Call != ""
		mail = mail || slices.ContainsFunc(p.Mails, func(a string) bool { return !c.deadEnd(ctx, a) })
	}
	for _, w := range k.Ways {
		has, what := x.Street != "" && x.City != "", "address"
		switch w.Kind {
		case Mail:
			has, what = mail, "mail"
		case Call:
			has, what = phone, "phone"
		}
		if w.May == "no" {
			continue
		}
		if has {
			return nil
		}
		out = append(out, what)
	}
	return out
}

// reachable refuses to prepare anything for somebody nobody can reach, and says what is missing.
func (c *CRM) reachable(ctx context.Context, x Company) error {
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return err
	}
	k, err := c.contact(ctx, x, people)
	if err != nil {
		return err
	}
	if len(c.lacking(ctx, x, people, k)) == 0 {
		return nil
	}
	return fault.New(409, "no-way", "Wie erreichst du "+x.Name+"? | Ich habe weder eine Mailadresse noch eine Telefonnummer von dort, die ihr nutzen dürft. | Trag eine ein, dann bereite ich den nächsten Schritt vor.",
		"How do you reach "+x.Name+"? | I have neither an email address nor a phone number there that you may use. | Add one, then I prepare the next step.").Then("updateCompany")
}

// still says why nothing lies there. Somebody who opens the page of a customer that went quiet, is stuck or was
// promised something has the step looked for at once, and not told there was nothing to do.
func (c *CRM) still(ctx context.Context, w Whole) (*Still, error) {
	x, s := w.Company, &Still{}
	d, open := c.openDeal(ctx, x.ID)
	owed := slices.ContainsFunc(w.Promises, func(p Promise) bool { return p.State == Open && p.Ours })
	if open && d.RestUntil <= c.day(0) || owed || w.Rhythm.Quiet && x.Stage == Won {
		s.Lacks = c.lacking(ctx, x, w.People, w.Contact)
	}
	type job struct {
		Kind  string `json:"kind"`
		State string `json:"state"`
		At    string `json:"at" db:"run_at"`
	}
	js, err := store.All[job](ctx, c.DB, `SELECT kind, state, run_at FROM kit_job WHERE key=? AND kind IN ('read','next','quiet') AND state IN ('waiting','running')`, ref("company", x.ID))
	if err != nil {
		return nil, err
	}
	for _, j := range js {
		if j.Kind == "next" && j.State == "waiting" && j.At > store.Time(time.Now().Add(time.Hour)) {
			s.Again = day(j.At)
		} else {
			s.Making = true
		}
	}
	type seen struct{ At, Why string }
	l, err := store.One[seen](ctx, c.DB, `SELECT at, why FROM x_looked WHERE company_id=?`, x.ID)
	if err == nil {
		s.Why = l.Why
	}
	if s.Making || s.Again != "" || len(s.Lacks) > 0 || day(l.At) == day(store.Now()) || who.From(ctx).Via != who.Page || !c.AI.Ready() {
		return s, nil
	}
	kind := ""
	if open || slices.ContainsFunc(w.Promises, func(p Promise) bool { return p.State == Open && p.Ours && p.Due != "" && p.Due <= c.day(1) }) {
		rs, no, err := c.due(ctx, x, c.reasons(ctx, x, w, Around{}))
		if err != nil {
			return nil, err
		}
		if len(rs) > 0 && d.RestUntil <= c.day(0) {
			kind = "next"
		} else if no && s.Why == "" {
			s.Why = saidNo.Both()
		}
	} else if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE ref=? AND at>?`, ref("company", x.ID), ago(max(30, w.Rhythm.Every))); err == nil && n == 0 && w.Rhythm.Quiet && x.Stage == Won {
		kind = "quiet"
	}
	if kind == "" {
		return s, nil
	}
	if err := c.looked(ctx, x, ""); err != nil {
		return nil, err
	}
	s.Making = true
	return s, c.Jobs.Add(ctx, kind, ref("company", x.ID), one{x.ID}, time.Time{})
}

// wholePage is a company with the steps that wait there, whatever they hang on, or why none does.
func (c *CRM) wholePage(ctx context.Context, in companyID) (Whole, error) {
	w, err := c.whole(ctx, in)
	if err != nil {
		return w, err
	}
	w.Steps = []desk.Proposal{}
	ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM proposal WHERE state IN ('open','failed') AND (for_sub IN ('',?2) OR ?3) AND (ref='company/'||?1 OR ref IN (SELECT 'moment/'||id FROM moment WHERE company_id=?1)
		OR ref IN (SELECT 'promise/'||id FROM promise WHERE company_id=?1) OR ref IN (SELECT 'person/'||id FROM person WHERE company_id=?1)) ORDER BY kind='brief' DESC, rank DESC, id`, w.Company.ID, me(ctx), c.Desk.Shared(ctx))
	if err != nil {
		return w, err
	}
	for _, id := range ids {
		if p, err := c.Desk.Get(ctx, id); err == nil {
			w.Steps = append(w.Steps, p)
		}
	}
	if len(w.Steps) == 0 {
		w.Still, err = c.still(ctx, w)
	}
	return w, err
}
