package crm

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/form"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// Around a meeting: before it, what to know on one card. After it, one
// question, asked once more in the evening together with the others of the
// day, and then never again.

const (
	stepAfter   = "after"   // how was it: a meeting that is over by the clock
	stepEvening = "evening" // the meetings of the day nobody told about yet
)

// Meets is what someone tells about a meeting.
type Meets struct {
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company,omitempty"`
	MomentID  int64  `json:"momentId"`
	At        string `json:"at,omitempty"`
	Said      string `json:"said,omitempty"` // in the person's words
	Off       bool   `json:"off,omitempty"`  // it did not take place
	// Recordings are words nobody could write down yet, by file number (visit.go).
	Recordings []int64 `json:"recordings,omitempty"`
}

// Guest is someone who comes, and what to know of them.
type Guest struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role,omitempty"`
	Phone string `json:"phone,omitempty"`
	Know  string `json:"know,omitempty" jsonschema:"what we know of this person"`
	New   bool   `json:"new,omitempty" jsonschema:"nobody here has met or written with them yet"`
}

// Ready is what one has to know before a meeting, counted and looked up, not written.
type Ready struct {
	Meeting Moment    `json:"meeting"`
	Guests  []Guest   `json:"guests"`
	Sure    bool      `json:"sure" jsonschema:"the invitation names them; false: these are the people we know there"`
	Last    *Moment   `json:"last,omitempty" jsonschema:"what was said last, in one line"`
	Agreed  *Agreed   `json:"agreed,omitempty" jsonschema:"what was agreed last, in the words that were written down. Say it when asked what a meeting is about"`
	Ours    []Promise `json:"ours" jsonschema:"what we owe them"`
	Theirs  []Promise `json:"theirs" jsonschema:"what they owe us"`
	Way     string    `json:"way,omitempty" jsonschema:"the address to go to, or the link to join"`
	Phone   string    `json:"phone,omitempty" jsonschema:"whom to call when one is late"`
	Points  []string  `json:"points,omitempty" jsonschema:"what to know and what to ask, as it was prepared"`
	Aim     string    `json:"aim,omitempty" jsonschema:"what the meeting should end with"`
}

// Agreed is what was settled in a talk or a mail, word for word.
type Agreed struct {
	MomentID int64  `json:"momentId"`
	Kind     Kind   `json:"kind"`
	At       string `json:"at"`
	Text     string `json:"text"`
}

func (c *CRM) meetingsDay() {
	c.Jobs.Every("meetings", 5*time.Minute, c.meetings)
	c.Jobs.Daily("evening", 18, -1, c.evening)
	c.tomorrows()
	c.afterwards()
	op.Add(c.R, op.Op{Name: "getMeeting", Kind: op.Read, Title: words.T{De: "Termin ansehen", En: "See a meeting"},
		About: "What to know before a meeting: who comes, what was said last, what we owe them and they owe us, where to go. For \"what do I need to know for my next meeting\"; its number is in getToday under ahead."},
		c.ready)
}

const soonest = 26 * time.Hour // how far ahead a meeting is prepared

// ended is when a meeting is over by the clock. Nobody said how long: an hour is the usual.
const ended = `coalesce(nullif(m.end_at,''), strftime('%Y-%m-%dT%H:%M:%fZ', m.at, '+1 hour'))`

func over(m Moment) time.Time {
	if m.EndAt != "" {
		return store.Parse(m.EndAt)
	}
	return store.Parse(m.At).Add(time.Hour)
}

// whoGoes is whose meeting it is: the one who made it, else who looks after them.
func (c *CRM) whoGoes(ctx context.Context, m Moment) string {
	if m.By != "" {
		if _, err := c.Auth.Active(ctx, m.By); err == nil {
			return m.By
		}
	}
	x, err := c.company(ctx, m.CompanyID)
	if err != nil {
		return ""
	}
	return c.keeper(ctx, x)
}

func (c *CRM) ready(ctx context.Context, in one) (Ready, error) {
	m, err := c.moment(ctx, in.ID)
	if err != nil {
		return Ready{}, err
	}
	r := Ready{Meeting: m}
	x, err := c.company(ctx, m.CompanyID)
	if err != nil {
		return r, err
	}
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return r, err
	}
	named, err := store.All[int64](ctx, c.DB, `SELECT person_id FROM moment_person WHERE moment_id=?`, m.ID)
	if err != nil {
		return r, err
	}
	r.Sure = len(named) > 0
	for _, p := range people {
		if r.Sure && !contains(named, p.ID) || len(r.Guests) == 4 {
			continue
		}
		g := Guest{ID: p.ID, Name: p.Name, Role: p.Role, Phone: p.Call, New: p.LastAt == ""}
		g.Know, _ = store.One[string](ctx, c.DB, `SELECT key||': '||value FROM fact WHERE person_id=? AND old=0 ORDER BY id DESC LIMIT 1`, p.ID)
		if r.Phone == "" {
			r.Phone = p.Call
		}
		r.Guests = append(r.Guests, g)
	}
	r.Phone = or(r.Phone, x.Phone)
	if l, err := store.One[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.id<>? AND m.dir<>'none' AND m.state<>'off' AND m.at<=? ORDER BY m.at DESC LIMIT 1`, x.ID, m.ID, store.Now()); err == nil {
		l.Text, l.Foot = "", ""
		r.Last = &l
	}
	if r.Agreed, err = c.agreedLast(ctx, x.ID, m.ID); err != nil {
		return r, err
	}
	if r.Ours, err = store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.company_id=? AND p.state='open' AND p.ours ORDER BY p.due='', p.due LIMIT 6`, x.ID); err != nil {
		return r, err
	}
	if r.Theirs, err = store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.company_id=? AND p.state='open' AND NOT p.ours ORDER BY p.due='', p.due LIMIT 6`, x.ID); err != nil {
		return r, err
	}
	r.Way = c.wayTo(m, x)
	if p, err := store.One[desk.Proposal](ctx, c.DB, `SELECT input, why FROM proposal WHERE kind=? AND ref=? ORDER BY id DESC LIMIT 1`, stepBrief, ref("moment", m.ID)); err == nil && m.State == "here" {
		var in Doable
		_ = json.Unmarshal(p.Input, &in)
		r.Points, r.Aim = in.Points, p.Why
	}
	return r, nil
}

var (
	settles = regexp.MustCompile(`(?i)\b(?:vereinbart|abgemacht|ausgemacht|verabredet|verblieben|abgesprochen|geeinigt|einig|zugesagt|versprochen|agreed|settled|promised|arranged)\b`)
	heading = regexp.MustCompile(`(?i)^(?:wir haben )?(?:vereinbart|abgemacht|ausgemacht|verabredet|agreed|settled)(?: ist| war| wurde)?: *`)
)

// agreedLast is what was settled last with a company: the sentences that say so and those a promise was
// read from, taken from the newest talk or mail that has any. A summary of a talk leaves out just this.
func (c *CRM) agreedLast(ctx context.Context, company, not int64) (*Agreed, error) {
	ms, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.id<>? AND m.text<>'' AND m.state<>'off' AND m.thread NOT LIKE 'many:%' AND m.at<=? ORDER BY m.at DESC LIMIT 12`, company, not, store.Now())
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		quotes, err := store.All[string](ctx, c.DB, `SELECT quote FROM promise WHERE moment_id=? AND quote<>'' AND state<>'dropped'`, m.ID)
		if err != nil {
			return nil, err
		}
		var said []string
		for _, s := range form.Sentences(m.Text) {
			// "As agreed" in a mail points back at something else.
			if m.Kind != Mail && settles.MatchString(s) || slices.ContainsFunc(quotes, func(q string) bool { return strings.Contains(s, strings.Trim(q, " .!")) }) {
				said = append(said, s)
			}
		}
		if len(said) > 0 {
			t := strings.Join(said[:min(3, len(said))], " ")
			return &Agreed{MomentID: m.ID, Kind: m.Kind, At: m.At, Text: upper(or(heading.ReplaceAllString(t, ""), t))}, nil
		}
	}
	return nil, nil
}

// wayTo is where to go: a place with a street says it all; "with them" is where the company is.
func (c *CRM) wayTo(m Moment, x Company) string {
	switch home := strings.TrimSpace(x.Street + ", " + x.Zip + " " + x.City); {
	case strings.Contains(m.Place, "://"):
		link, _, _ := strings.Cut(m.Place[max(0, strings.Index(m.Place, "http")):], " ")
		return link
	case strings.ContainsAny(m.Place, "0123456789"):
		return m.Place
	case x.Street != "":
		return home
	}
	return ""
}

// meetings looks at the clock: what begins within a day gets its card, and what is over is asked about.
func (c *CRM) meetings(ctx context.Context) error {
	now := time.Now()
	if err := c.past(ctx); err != nil {
		return err
	}
	soon, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.kind='meeting' AND m.state='here' AND m.company_id IS NOT NULL AND m.at>? AND m.at<?`, store.Now(), store.Time(now.Add(soonest)))
	if err != nil {
		return err
	}
	for _, m := range soon {
		p, err := store.One[desk.Proposal](ctx, c.DB, `SELECT id, state, at FROM proposal WHERE kind=? AND ref=? ORDER BY id DESC LIMIT 1`, stepBrief, ref("moment", m.ID))
		if err == nil && p.State != "gone" { // gone with the hour it was for: it is prepared for the new one
			// Something came in since: what stands on the card may be yesterday's truth.
			n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM moment WHERE company_id=? AND dir<>'none' AND text<>'' AND thread NOT LIKE 'many:%' AND at>? AND at<=? AND id IN (SELECT moment_id FROM x_read)`, m.CompanyID, p.At, store.Now())
			if err != nil || n == 0 || p.State != "open" {
				continue
			}
		} else if err != nil && !errors.Is(err, store.ErrNone) {
			return err
		}
		if err := c.Jobs.Add(ctx, "brief", ref("moment", m.ID), one{m.ID}, time.Time{}); err != nil {
			return err
		}
	}
	local := now.In(c.Config.Zone)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, c.Config.Zone)
	if t := now.Add(-3 * time.Hour); t.Before(today) {
		today = t // one that went on past midnight
	}
	gone, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.kind='meeting' AND m.company_id IS NOT NULL AND m.at NOT LIKE '%T00:00:00.000Z' AND `+ended+` BETWEEN ? AND ? ORDER BY m.at`, store.Time(today), store.Now())
	if err != nil {
		return err
	}
	for _, m := range gone {
		if err := c.askAfter(ctx, m); err != nil {
			return err
		}
	}
	return nil
}

// told says whether somebody wrote down how a meeting was: the invitation's own words do not count.
func (c *CRM) told(ctx context.Context, m Moment) bool {
	if m.Text == "" {
		return false
	}
	yes, err := store.One[bool](ctx, c.DB, `SELECT EXISTS (SELECT 1 FROM kit_change h JOIN kit_act a ON a.id=h.act WHERE h.tbl='moment' AND h.rid=? AND a.at>=? AND (h.kind='i' OR json_extract(h.after,'$.text') IS NOT NULL))`, m.ID, m.At)
	return yes || err != nil
}

// askAfter lays down the one question after a meeting, for the one who was there.
func (c *CRM) askAfter(ctx context.Context, m Moment) error {
	at := ref("moment", m.ID)
	had := func(q string, args ...any) bool {
		n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM `+q, args...)
		return err != nil || n > 0
	}
	ask := m.State == "here" && !c.told(ctx, m) && !had(`proposal WHERE kind=? AND ref=?`, stepAfter, at) &&
		// Told already, as a talk of its own.
		!had(`moment WHERE company_id=? AND id<>? AND kind IN ('meeting','note') AND text<>'' AND by_sub=? AND at BETWEEN ? AND ?`, m.CompanyID, m.ID, m.By, m.At, store.Now())
	if !ask && !had(`proposal WHERE kind=? AND ref=? AND state IN ('open','later')`, stepBrief, at) {
		return nil
	}
	return c.DB.Do(act(auto(ctx), "prepare", "Nach dem Termin gefragt", "Asked about a meeting"), func(ctx context.Context, _ *store.Tx) error {
		if err := c.Desk.Drop(ctx, at, stepBrief); err != nil || !ask {
			return err
		}
		store.Note(ctx, ref("company", m.CompanyID), m.Company)
		in, _ := json.Marshal(Meets{CompanyID: m.CompanyID, Company: m.Company, MomentID: m.ID, At: m.At})
		_, err := c.Desk.Propose(ctx, desk.Proposal{Kind: stepAfter, Input: in, Ref: at, For: c.whoGoes(ctx, m), Rank: 5,
			Title: words.T{De: "Wie war’s bei " + m.Company + "?", En: "How did it go with " + m.Company + "?"}.Both()})
		return err
	})
}

// evening asks once more about the meetings of the day, all on one card. Yesterday's questions go: nobody is nagged.
func (c *CRM) evening(ctx context.Context) error {
	local := time.Now().In(c.Config.Zone)
	today := store.Time(time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, c.Config.Zone))
	if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND kind IN (?,?) AND at<?`, store.Now(), stepAfter, stepEvening, today); err != nil {
		return err
	}
	open, err := store.All[desk.Proposal](ctx, c.DB, `SELECT id, input, for_sub FROM proposal WHERE state='open' AND kind=? ORDER BY id`, stepAfter)
	if err != nil {
		return err
	}
	by := map[string][]Meets{}
	for _, p := range open {
		var m Meets
		if json.Unmarshal(p.Input, &m) == nil {
			by[p.For] = append(by[p.For], m)
		}
	}
	for sub, ms := range by {
		slices.SortFunc(ms, func(a, b Meets) int { return strings.Compare(a.At, b.At) })
		title := words.T{De: "Wie war dein Tag bei den Kunden?", En: "How was your day with the customers?"}
		if len(ms) == 1 {
			title = words.T{De: "Noch kurz: Wie war’s bei " + ms[0].Company + "?", En: "Before the day ends: how did it go with " + ms[0].Company + "?"}
		}
		in, _ := json.Marshal(map[string]any{"meets": ms})
		err := c.DB.Do(act(auto(ctx), "prepare", "Nach dem Tag gefragt", "Asked about the day"), func(ctx context.Context, _ *store.Tx) error {
			for _, m := range ms {
				if err := c.Desk.Drop(ctx, ref("moment", m.MomentID), stepAfter); err != nil {
					return err
				}
			}
			_, err := c.Desk.Propose(ctx, desk.Proposal{Kind: stepEvening, Input: in, Ref: "evening/" + sub, For: sub, Rank: 5, Title: title.Both(),
				Why: words.T{De: "Ein Satz je Termin reicht. Danach frage ich nicht mehr.", En: "One sentence for each is enough. I will not ask again."}.Both()})
			return err
		})
		if err != nil {
			return err
		}
	}
	return c.tomorrow(ctx)
}

// heard keeps what someone told about their meetings. What was agreed is read from it like from everything else.
func (c *CRM) heard(ctx context.Context, p desk.Proposal) error {
	var in struct {
		Meets
		All []Meets `json:"meets"`
	}
	if err := json.Unmarshal(p.Input, &in); err != nil {
		return err
	}
	if p.Kind == stepAfter {
		in.All = []Meets{in.Meets}
	}
	return c.keepTold(ctx, in.All)
}

// keepTold is heard, for the meetings it is about.
func (c *CRM) keepTold(ctx context.Context, all []Meets) error {
	for _, a := range all {
		m, err := c.moment(ctx, a.MomentID)
		if err != nil {
			continue // taken out meanwhile
		}
		store.Note(ctx, ref("company", m.CompanyID), m.Company)
		if a.Said = strings.TrimSpace(a.Said); a.Off {
			if err := c.DB.Update(ctx, "moment", m.ID, store.Set{"state": "off"}); err != nil {
				return err
			}
			what := "The meeting of " + day(m.At) + " (" + m.Title + ") did not take place. Offer to find another day. " + a.Said
			if err := c.Jobs.Add(ctx, "next", ref("company", m.CompanyID), nextIn{ID: m.CompanyID, Asked: true, What: what, By: me(ctx)}, time.Time{}); err != nil {
				return err
			}
			continue
		}
		if err := c.writeDown(ctx, m.ID, a.Recordings); err != nil {
			return err
		}
		if a.Said == "" {
			continue
		}
		if err := c.DB.Update(ctx, "moment", m.ID, store.Set{"text": strings.TrimSpace(m.Text + "\n\n" + a.Said)}); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_read WHERE moment_id=?`, m.ID); err != nil {
			return err
		}
		c.now(ctx, m.CompanyID)
	}
	return nil
}

// soon says that the card's meeting is about to begin.
func (k Card) soon() bool {
	return k.Meeting != nil && !k.Meeting.onlyDay() && time.Until(store.Parse(k.Meeting.At)) < 100*time.Minute
}

// inOrder puts first what the clock makes urgent: a meeting about to begin, one that just ended.
func inOrder(cards []Card) {
	at := func(k Card) int {
		switch k.Proposal.Kind {
		case stepBrief:
			if k.soon() {
				return 9
			}
		case stepAfter, stepEvening:
			return 8
		}
		return k.Proposal.Rank
	}
	slices.SortStableFunc(cards, func(a, b Card) int { return at(b) - at(a) })
}
