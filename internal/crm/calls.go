package crm

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// A call where nobody picked up is a moment too, with the direction none: it
// is no contact, so nobody counts as spoken to. The step comes back by itself
// at another time of day, and after the third time a short mail does more.

const enough = 3 // tries by phone

// callsOf are the prepared calls of a company: the next step, and the talks about a contract that ends.
const callsOf = `kind='call' AND ref IN (SELECT 'company/'||?1 UNION ALL SELECT 'deal/'||id FROM deal WHERE company_id=?1)`

// Called is what became of a call.
type Called struct {
	Moment Moment `json:"moment"`
	Missed int    `json:"missed,omitempty" jsonschema:"how often nobody picked up since the last contact"`
	Again  string `json:"again,omitempty" jsonschema:"when the call comes back by itself"`
	Mail   bool   `json:"mail,omitempty" jsonschema:"calling is over: something to write is being prepared instead"`
}

func (c *CRM) calling() {
	type in struct {
		CompanyID int64  `json:"companyId"`
		Who       string `json:"who,omitempty" jsonschema:"whom they called, by name"`
		Reached   bool   `json:"reached"`
		Said      string `json:"said,omitempty" jsonschema:"what was said, whole, as they told it: facts, promises and the next step are read from it"`
		// What was spoken where nobody could write it down.
		Recordings []int64 `json:"recordings,omitempty" jsonschema:"recordings of it, by file number: they are written down after this"`
	}
	op.Add(c.R, op.Op{Name: "logCall", Kind: op.Write, Later: true, Title: words.T{De: "Anruf festgehalten", En: "Noted a call"}, Does: words.T{De: "Anruf festhalten", En: "Note a call"},
		About: "Keeps a call the person made and settles the prepared one. Reached: with what was said. Not reached: the call comes back by itself at another time of day, and after the third time a short mail is prepared instead. For \"nobody picked up at Harms\"."},
		func(ctx context.Context, in in) (Called, error) {
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Called{}, err
			}
			store.Note(ctx, ref("company", x.ID), x.Name)
			var out Called
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if in.Reached {
					id, err := c.spoke(ctx, x, in.Who, in.Said, op.At(ctx))
					if err != nil {
						return err
					}
					if err := c.writeDown(ctx, id, in.Recordings); err != nil {
						return err
					}
					if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='done', until='', decided_by=?2, decided_at=?3 WHERE `+callsOf+` AND state IN ('open','later')`, x.ID, me(ctx), store.Now()); err != nil {
						return err
					}
					out.Moment, err = c.moment(ctx, id)
					return err
				}
				out, err = c.missed(ctx, x, in.Who, op.At(ctx))
				return err
			})
			return out, err
		})
}

// spoke keeps a call that got through, and what follows from it.
func (c *CRM) spoke(ctx context.Context, x Company, whom, said string, at time.Time) (int64, error) {
	title := words.T{De: "Telefonat mit " + or(whom, x.Name), En: "Call with " + or(whom, x.Name)}.In(who.From(ctx).Lang)
	id, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": x.ID, "kind": string(Call), "dir": "both", "at": store.Time(at), "title": title, "text": strings.TrimSpace(said), "by_sub": me(ctx)})
	if err != nil {
		return 0, err
	}
	if err := c.along(ctx, id, x.ID, whom); err != nil {
		return 0, err
	}
	if d, ok := c.openDeal(ctx, x.ID); ok && d.Stage == Found {
		if err := c.move(ctx, d, Contacted, ""); err != nil {
			return 0, err
		}
	}
	if strings.TrimSpace(said) != "" {
		c.now(ctx, x.ID)
	}
	return id, nil
}

// along notes who was on the phone.
func (c *CRM) along(ctx context.Context, moment, company int64, name string) error {
	people, err := c.peopleOf(ctx, company)
	if err != nil {
		return err
	}
	for _, p := range people {
		if strings.EqualFold(p.Name, name) {
			return c.with(ctx, moment, []int64{p.ID})
		}
	}
	return nil
}

// tries are the calls nobody answered since they last spoke or wrote to us, oldest first. A mail of ours is no contact.
func (c *CRM) tries(ctx context.Context, company int64) ([]string, error) {
	return store.All[string](ctx, c.DB, `SELECT at FROM moment WHERE company_id=?1 AND kind='call' AND dir='none' AND at>coalesce((SELECT max(at) FROM moment WHERE company_id=?1 AND dir IN ('them','both') AND state<>'off' AND at<=?2),'') ORDER BY at`, company, store.Now())
}

func (c *CRM) missed(ctx context.Context, x Company, whom string, at time.Time) (Called, error) {
	var out Called
	if last, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.kind='call' AND m.dir='none' AND m.at>? ORDER BY m.at DESC LIMIT 1`, x.ID, store.Time(at.Add(-2*time.Minute))); err != nil || len(last) > 0 {
		if len(last) > 0 { // pressed twice
			out.Moment = last[0]
		}
		return out, err
	}
	title := words.T{De: or(whom, x.Name) + " nicht erreicht", En: "Did not reach " + or(whom, x.Name)}.In(who.From(ctx).Lang)
	id, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": x.ID, "kind": string(Call), "dir": "none", "at": store.Time(at), "title": title, "by_sub": me(ctx)})
	if err != nil {
		return out, err
	}
	if err := c.along(ctx, id, x.ID, whom); err != nil {
		return out, err
	}
	if out.Moment, err = c.moment(ctx, id); err != nil {
		return out, err
	}
	tried, err := c.tries(ctx, x.ID)
	if err != nil {
		return out, err
	}
	at0 := ref("company", x.ID)
	if out.Missed = len(tried); out.Missed >= enough {
		if err := c.Desk.Drop(ctx, at0, stepCall); err != nil {
			return out, err
		}
		out.Mail = true
		return out, c.Jobs.Add(ctx, "next", at0, nextIn{ID: x.ID, By: me(ctx)}, time.Time{})
	}
	again := c.another(tried, at)
	out.Again = store.Time(again)
	p, err := store.All[desk.Proposal](ctx, c.DB, `SELECT id, input FROM proposal WHERE `+callsOf+` AND state IN ('open','later') ORDER BY id DESC LIMIT 1`, x.ID)
	if err != nil {
		return out, err
	}
	if len(p) == 0 { // they called by themselves
		d := Doable{CompanyID: x.ID, Who: whom, Phone: c.phoneOf(ctx, x, whom), Points: []string{}, Missed: tried}
		in, _ := json.Marshal(d)
		_, err := c.Desk.Propose(ctx, desk.Proposal{Kind: stepCall, Input: in, Ref: at0, For: or(me(ctx), c.keeper(ctx, x)), Rank: 3, State: "later", Until: out.Again,
			Title: words.T{De: or(whom, x.Name) + " noch einmal anrufen", En: "Call " + or(whom, x.Name) + " again"}.Both()})
		return out, err
	}
	var in map[string]any
	if err := json.Unmarshal(p[0].Input, &in); err != nil {
		return out, err
	}
	in["missed"] = tried
	return out, c.DB.Update(ctx, "proposal", p[0].ID, store.Set{"state": "later", "until": out.Again, "input": js(in)})
}

// phoneOf is where to call somebody: their own number, else the company's.
func (c *CRM) phoneOf(ctx context.Context, x Company, name string) string {
	people, _ := c.peopleOf(ctx, x.ID)
	for _, p := range people {
		if strings.EqualFold(p.Name, name) && p.Call != "" {
			return p.Call
		}
	}
	return x.Phone
}

// another is when to call again: on a working day, some hours later, and at a time of day nobody has tried yet.
func (c *CRM) another(tried []string, last time.Time) time.Time {
	minutes := func(t time.Time) int { return t.Hour()*60 + t.Minute() }
	last = last.In(c.Config.Zone)
	for add := 0; ; add++ {
		for _, slot := range []int{9*60 + 30, 11*60 + 30, 14 * 60, 16*60 + 30} {
			t := time.Date(last.Year(), last.Month(), last.Day()+add, slot/60, slot%60, 0, 0, c.Config.Zone)
			ok := !free(t) && t.Sub(last) >= 3*time.Hour
			for _, s := range tried {
				d := minutes(store.Parse(s).In(c.Config.Zone)) - slot
				ok = ok && (d >= 100 || d <= -100)
			}
			if ok {
				return t
			}
		}
		if add > 7 { // every time of day was tried: then simply later
			return last.AddDate(0, 0, 1)
		}
	}
}

// free says whether offices are closed that day: weekends, and the holidays of all of Germany, most of them Austria's too.
func free(t time.Time) bool {
	if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		return true
	}
	switch t.Format("01-02") {
	case "01-01", "05-01", "10-03", "12-25", "12-26":
		return true
	}
	// Good Friday, Easter Monday, Ascension and Whit Monday move with Easter (Gauss, as good until 2099).
	y := t.Year()
	d := (19*(y%19) + 24) % 30
	e := (2*(y%4) + 4*(y%7) + 6*d + 5) % 7
	if d == 29 && e == 6 || d == 28 && e == 6 && y%19 > 10 {
		e -= 7
	}
	easter := time.Date(y, 3, 22+d+e, 0, 0, 0, 0, t.Location())
	for _, n := range []int{-2, 1, 39, 50} {
		if h := easter.AddDate(0, 0, n); h.Month() == t.Month() && h.Day() == t.Day() {
			return true
		}
	}
	return false
}
