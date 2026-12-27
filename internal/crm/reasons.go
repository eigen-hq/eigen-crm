package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// Why a step is due with a company. A rule finds the reasons, so no model is asked where there is nothing to do, and
// each is known by a key that names the thing itself: whoever said no to it is not asked again tomorrow.

// reason is one thing that asks for a step.
type reason struct {
	key  string // such as wrote:12: what it hangs on. Something new makes a new one
	text string // for the model
	rank int
}

func texts(rs []reason) (out []string) {
	for _, r := range rs {
		out = append(out, r.text)
	}
	return out
}

func highest(rs []reason) (rank int) {
	for _, r := range rs {
		rank = max(rank, r.rank)
	}
	return rank
}

// hangsOn says whether one of the reasons is of a kind, such as wrote.
func hangsOn(rs []reason, kind string) bool {
	return slices.ContainsFunc(rs, func(r reason) bool { return strings.HasPrefix(r.key, kind+":") })
}

// answeredFor is for how many days a no or a "done" answers a reason that nothing has changed.
const answeredFor = 60

// due are the reasons nobody has answered yet. no: a person said no to one that is left out.
func (c *CRM) due(ctx context.Context, x Company, rs []reason) (open []reason, no bool, err error) {
	if len(rs) == 0 {
		return nil, false, nil
	}
	type said struct {
		Key   string `json:"key"`
		State string `json:"state"`
	}
	ss, err := store.All[said](ctx, c.DB, `SELECT w.key, p.state FROM proposal p JOIN x_why w ON w.proposal_id=p.id WHERE p.ref=? AND p.state IN ('no','done') AND p.decided_at>=? ORDER BY p.id`, ref("company", x.ID), ago(answeredFor))
	if err != nil {
		return nil, false, err
	}
	answered := map[string]string{}
	for _, s := range ss {
		answered[s.Key] = s.State
	}
	for _, r := range rs {
		switch answered[r.key] {
		case "":
			open = append(open, r)
		case "no":
			no = true
		}
	}
	return open, no, nil
}

// stillDue are those of the reasons that hold after the model has thought about them. What came in their place has lined
// up a thought of its own.
func (c *CRM) stillDue(ctx context.Context, id int64, a Around, rs []reason) ([]reason, error) {
	x, err := c.company(ctx, id)
	if err != nil {
		return nil, nil //nolint:nilerr // gone meanwhile
	}
	w, err := c.whole(ctx, companyID{ID: id})
	if err != nil {
		return nil, err
	}
	now := c.reasons(ctx, x, w, a)
	return slices.DeleteFunc(slices.Clone(rs), func(r reason) bool {
		return !slices.ContainsFunc(now, func(n reason) bool { return n.key == r.key })
	}), nil
}

// saidNo stands on the company's page while their no stands.
var saidNo = words.T{De: "Dazu habt ihr Nein gesagt. Ich schlage es erst wieder vor, wenn sich etwas tut.", En: "You said no to this. I only bring it up again when something happens."}

// hangs keeps what a prepared step is there for.
func (c *CRM) hangs(ctx context.Context, card int64, rs []reason) error {
	for _, r := range rs {
		if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_why (proposal_id, key) VALUES (?,?)`, card, r.key); err != nil {
			return err
		}
	}
	return nil
}

// over takes prepared steps off the desk whose reasons are all gone: somebody wrote or called by themselves, or the
// deal rests. What a person asked for stays. It says how many went.
func (c *CRM) over(ctx context.Context, x Company, rs []reason) (int64, error) {
	keys := []string{}
	for _, r := range rs {
		keys = append(keys, r.key)
	}
	_, n, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=?1 WHERE ref=?2 AND by_sub='' AND state IN ('open','later') AND id NOT IN (SELECT proposal_id FROM x_asked)
		AND EXISTS (SELECT 1 FROM x_why WHERE proposal_id=proposal.id) AND NOT EXISTS (SELECT 1 FROM x_why WHERE proposal_id=proposal.id AND key IN (SELECT value FROM json_each(?3)))`, store.Now(), ref("company", x.ID), js(keys))
	return n, err
}

// Words that are true on one day only, and names of days, true for a few.
var (
	onlyToday = regexp.MustCompile(`(?:^|[^\pL])(?:[Hh]eute|[Gg]estern|[Vv]orgestern|morgen|[Üü]bermorgen|[Tt]oday|[Yy]esterday|[Tt]omorrow|[Tt]onight)(?:[^\pL]|$)`)
	thisWeek  = regexp.MustCompile(`(?:^|[^\pL])(?:Montag|Dienstag|Mittwoch|Donnerstag|Freitag|Samstag|Sonntag|Monday|Tuesday|Wednesday|Thursday|Friday|Saturday|Sunday)(?:[^\pL]|$)`)
)

// stale says whether a card reads as if it were still the day it was written.
func (c *CRM) stale(p desk.Proposal) bool {
	if p.By != "" || p.State != "open" {
		return false
	}
	at := store.Parse(p.At).In(c.Config.Zone)
	days := int(time.Since(at).Hours() / 24)
	if at.Format(time.DateOnly) == c.day(0) || days > 3 && days%7 != 0 { // once a week is enough for what nobody touches
		return false
	}
	var in struct {
		Text   string   `json:"text"`
		Points []string `json:"points"`
	}
	_ = json.Unmarshal(p.Input, &in)
	all := strings.Join(append(in.Points, p.Title, p.Why, in.Text), "\n")
	return onlyToday.MatchString(all) || days >= 3 && thisWeek.MatchString(all)
}

// reasons says why something should happen with a company now.
func (c *CRM) reasons(ctx context.Context, x Company, w Whole, a Around) (out []reason) {
	add := func(rank int, key, text string) { out = append(out, reason{key, text, rank}) }
	no := func(id int64) string { return strconv.FormatInt(id, 10) }
	today := c.day(0)
	quiet := c.quiet(ctx)
	var last, mine *Moment
	spoken := false
	for i := range w.Moments {
		m := &w.Moments[i]
		if strings.HasPrefix(m.Thread, "ics:") || m.Many != 0 {
			continue // goes with a time they picked or to many at once, and waits for nothing
		}
		if m.Kind == Call || m.Kind == Meeting {
			spoken = true
		}
		if m.Kind == Asked && spoken {
			continue // somebody has talked to them since
		}
		if m.Kind == Mail || m.Kind == Message || m.Kind == Asked {
			if last == nil {
				last = m
			}
			if m.Dir == "us" && mine == nil {
				mine = m
			}
		}
	}
	since := func(m *Moment) int { return int(time.Since(store.Parse(m.At)).Hours() / 24) }
	// Whether it is our turn to remind them: not while they still have time to answer, and not after three mails in a row.
	mayRemind := (mine == nil || since(mine) >= quiet) && unanswered(w) <= 3
	reminded := "" // the mail of ours they had time for: after the next one it is asked anew
	if mine != nil {
		reminded = ":" + no(mine.ID)
	}
	for i := range w.Moments {
		m := &w.Moments[i]
		if m.Dir == "none" || m.Many != 0 { // our own note, a call nobody answered, or one mail to many
			continue
		}
		if m.Back != nil && since(m) < 14 {
			add(5, "bounced:"+no(m.ID), "Our mail of "+day(m.At)+" ("+m.Title+") did not reach "+strings.Join(m.Back.To, ", ")+": "+m.Back.says()+". Nobody there has read it.")
			return out
		}
		break // they were spoken to since
	}
	keeper := c.keeper(ctx, x)
	for _, p := range w.Promises {
		if p.State == Open && p.Ours && p.Due != "" && p.Due <= c.day(1) && (p.Owner == "" || p.Owner == keeper) {
			add(5, "promise:"+no(p.ID)+":"+p.Due, "We promised: "+p.Text+", due "+p.Due+". (Open promise "+no(p.ID)+")")
		}
	}
	if a.Upset != "" && !talkedSince(w, a.Upset) {
		return append([]reason{{"complaint:" + a.Upset, "A complaint of theirs is open since " + day(a.Upset) + ", and nobody has talked to them since. It comes first: call them, ask how it stands and listen. Sell nothing today. Everything else waits until they are content.", 5}}, out...)
	}
	wrote := func() {
		add(5, "wrote:"+no(last.ID), "They wrote last and have no answer yet, "+itoa(since(last))+" days now.")
	}
	d, open := c.openDeal(ctx, x.ID)
	if open && d.RestUntil > today { // it rests, until they write themselves
		if last != nil && last.Dir == "them" && since(last) < 45 && last.At > c.restsSince(ctx, d) {
			wrote()
		}
		return out
	}
	// Whether to put it aside is asked on a card of its own: until that is answered nobody is reminded there.
	aside := count1(ctx, c, `proposal, json_each(proposal.input,'$.ids') i WHERE proposal.kind='closeDeals' AND proposal.state IN ('open','later') AND i.value=?`, d.ID) > 0
	sells := open && a.Upset == "" && !aside
	if at := c.drafted(ctx, d); at != "" && (last == nil || last.Dir == "us" || last.At < at) {
		add(4, "draft:"+no(d.ID)+":"+at, "An offer for them was written on "+day(at)+" and still waits as a draft in the app for offers. It has to be checked and sent there, a task.")
	} else if last != nil && last.Dir == "them" && since(last) < 45 {
		wrote()
	}
	for _, p := range w.Promises {
		if p.State == Open && !p.Ours && p.Due != "" && p.Due < today && mayRemind {
			add(3, "theirs:"+no(p.ID)+":"+p.Due+reminded, "They promised: "+p.Text+", it was due "+p.Due+" and nothing came.")
		}
	}
	if p := c.unfinished(ctx, x, w); p != nil {
		add(4, "unfinished:"+no(p.ID), "In our own old list stands: „"+p.Quote+"“. As far as we know nobody has done it yet: propose a day for it. (Open promise "+itoa(int(p.ID))+")")
	}
	if tried, _ := c.tries(ctx, x.ID); len(tried) >= enough {
		add(4, "tried:"+tried[len(tried)-1], "We called "+itoa(len(tried))+" times and nobody picked up, last on "+day(tried[len(tried)-1])+". Another call is not the way: write a few lines, or a letter where a mail is not allowed.")
	}
	if sent, posted := c.letter(w); sells {
		switch {
		case d.RestUntil != "":
			add(3, "rest:"+no(d.ID)+":"+d.RestUntil, "We let it rest until "+d.RestUntil+". That day has come.")
		case d.Stage == Found:
			add(2, "found:"+no(d.ID), "They are new: found and chosen, and never heard from us.")
		case len(w.Ahead) > 0:
		case posted:
			add(2, "letter:"+sent, "Our letter of "+sent+" has no answer. A letter is easily put aside: come back to it once, in a way that is allowed, and let go after that.")
		case last != nil && last.Dir == "us" && since(last) >= quiet:
			// Twice is enough: then one lets go in a friendly way.
			if n := unanswered(w); n <= 3 {
				add(3, "silent:"+no(last.ID), "We wrote last, "+itoa(since(last))+" days ago, and they have not answered. That was our mail number "+itoa(n)+" without an answer.")
			}
		case d.CloseOn != "" && d.CloseOn <= c.day(2) && mayRemind:
			add(4, "closeOn:"+no(d.ID)+":"+d.CloseOn+reminded, "They wanted to decide by "+d.CloseOn+".")
		}
	}
	for i := range w.Moments {
		m := &w.Moments[i]
		if (m.Kind == Meeting || m.Kind == Call) && m.Dir != "none" && since(m) <= 6 && (mine == nil || mine.At < m.At) && sells {
			if m.Kind == Meeting {
				if all, err := c.moment(ctx, m.ID); err != nil || !c.told(ctx, all) {
					break // whether it took place and how it went, nobody has said yet: they are asked
				}
			}
			add(4, "met:"+no(m.ID), "There was a "+string(m.Kind)+" on "+day(m.At)+" and nobody has written since.")
			break
		}
	}
	if len(out) == 0 && sells && len(w.Ahead) == 0 && unanswered(w) <= 3 {
		if o, err := c.outlook(ctx, whom{}); err == nil {
			for _, s := range o.Stuck {
				if s.Deal.ID == d.ID {
					add(2, "stuck:"+no(d.ID)+":"+string(d.Stage), "The deal stands at this stage for "+itoa(s.Days)+" days, usually it is "+itoa(s.Usual)+". Find in the texts what they were waiting for, and take that up. Do not say how long it has been.")
				}
			}
		}
	}
	return out
}
