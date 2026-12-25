package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// The evening before a day with several visits there is one card for it: the visits in order, what
// overlaps, and for a long gap one customer nearby who should hear from us. The card keeps only the day.
// What it shows is looked up when somebody opens it, so a meeting that moved since stands where it is.

const stepTomorrow = "tomorrow"

// Stop is one meeting of a day.
type Stop struct {
	MomentID  int64  `json:"momentId"`
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	Title     string `json:"title,omitempty"`
	At        string `json:"at"`
	EndAt     string `json:"endAt"`
	WholeDay  bool   `json:"wholeDay,omitempty" jsonschema:"only the day is known, no time"`
	Way       string `json:"way,omitempty" jsonschema:"the address to go to, or the link to join"`
	Over      string `json:"over,omitempty" jsonschema:"the meeting before it that is not over yet when this one begins"`
	zip       string
}

// Nearby is somebody to see between two visits.
type Nearby struct {
	From    string `json:"from" jsonschema:"when the time between two visits begins"`
	To      string `json:"to"`
	ID      int64  `json:"id" jsonschema:"the company's number"`
	Name    string `json:"name"`
	Near    string `json:"near" jsonschema:"the visit it is close to, by postcode"`
	Address string `json:"address"`
	Who     string `json:"who,omitempty" jsonschema:"whom to call"`
	Phone   string `json:"phone"`
	Why     string `json:"why" jsonschema:"how long nobody has talked to them"`
	Last    string `json:"last,omitempty" jsonschema:"what was said last"`
}

// Day is a person's day with customers.
type Day struct {
	Day    string  `json:"day"`
	Stops  []Stop  `json:"stops"`
	Nearby *Nearby `json:"nearby,omitempty" jsonschema:"for a gap of two hours or more: a customer of theirs close by who should hear from us. Propose to call and ask whether a short visit suits"`
}

const room = 2 * time.Hour // enough to see somebody in between

func (c *CRM) tomorrows() {
	op.Add(c.R, op.Op{Name: "getDay", Kind: op.Read, Title: words.T{De: "Einen Tag ansehen", En: "See a day"},
		About: "This person's meetings of one day in order, which of them overlap, and for a long gap a customer nearby who should hear from them. For \"what does tomorrow look like\", \"whom could I visit in between\"."},
		func(ctx context.Context, in struct {
			Day string `json:"day,omitempty" jsonschema:"such as 2026-01-31; left out: tomorrow"`
		}) (Day, error) {
			in.Day = or(in.Day, c.day(1))
			if _, err := time.Parse(time.DateOnly, in.Day); err != nil {
				return Day{}, fault.Bad("Welcher Tag? | Den Tag habe ich nicht verstanden. | Nenn ihn zum Beispiel so: 2026-01-31.", "Which day? | I did not understand the day. | Name it like this: 2026-01-31.")
			}
			return c.visitsOn(ctx, me(ctx), in.Day)
		})
}

var postcode = regexp.MustCompile(`\b\d{5}\b`)

// whereAt is the postcode a meeting takes place at; empty where nobody can tell, or nobody has to go.
func whereAt(m Moment, x Company) string {
	if strings.Contains(m.Place, "://") {
		return ""
	}
	if z := postcode.FindString(m.Place); z != "" {
		return z
	}
	for _, s := range []string{x.Name, x.Street, x.City} {
		if s != "" && strings.Contains(m.Place, s) {
			return x.Zip
		}
	}
	if m.Place == "" {
		return x.Zip
	}
	return ""
}

func (c *CRM) visitsOn(ctx context.Context, sub, on string) (Day, error) {
	d := Day{Day: on, Stops: []Stop{}}
	begin, err := time.ParseInLocation(time.DateOnly, on, c.Config.Zone)
	if err != nil {
		return d, err
	}
	ms, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.kind='meeting' AND m.state='here' AND m.company_id IS NOT NULL AND (m.at>=? AND m.at<? AND m.at NOT LIKE '%T00:00:00.000Z' OR m.at=?) ORDER BY m.at`,
		store.Time(begin), store.Time(begin.AddDate(0, 0, 1)), on+"T00:00:00.000Z")
	if err != nil {
		return d, err
	}
	for _, m := range ms {
		if c.whoGoes(ctx, m) != sub {
			continue
		}
		x, err := c.company(ctx, m.CompanyID)
		if err != nil {
			return d, err
		}
		s := Stop{MomentID: m.ID, CompanyID: x.ID, Company: x.Name, Title: m.Title, At: m.At, EndAt: store.Time(over(m)), WholeDay: m.onlyDay(), Way: c.wayTo(m, x), zip: whereAt(m, x)}
		for _, o := range d.Stops {
			if !s.WholeDay && !o.WholeDay && o.EndAt > s.At {
				s.Over = o.Company
			}
		}
		d.Stops = append(d.Stops, s)
	}
	for i := 1; i < len(d.Stops) && d.Nearby == nil; i++ {
		a, b := d.Stops[i-1], d.Stops[i]
		if a.WholeDay || store.Parse(b.At).Sub(store.Parse(a.EndAt)) < room || store.Parse(b.At).Before(time.Now()) {
			continue
		}
		if d.Nearby, err = c.nearby(ctx, sub, a, b); err != nil {
			return d, err
		}
	}
	return d, nil
}

// nearby finds whom one could see between two visits: a customer of one's own a few postcodes away, whom
// nobody has talked to for long. Postcodes alone say how close, no map service is asked.
func (c *CRM) nearby(ctx context.Context, sub string, a, b Stop) (*Nearby, error) {
	xs, err := store.All[Company](ctx, c.DB, companyCols+`WHERE c.owner IN ('',?1) AND c.zip<>'' AND c.id NOT IN (?2,?3)
		AND EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage<>'lost' AND rest_until<=?4)
		AND NOT EXISTS (SELECT 1 FROM moment WHERE company_id=c.id AND kind='meeting' AND state='here' AND at>?5)`, sub, a.CompanyID, b.CompanyID, c.day(0), store.Now())
	if err != nil {
		return nil, err
	}
	type due struct {
		x     Company
		near  string
		same  int // how much of the postcode is the same
		since int
		why   string
	}
	var all []due
	for _, x := range xs {
		q := due{x: x}
		for _, s := range []Stop{a, b} {
			for n := 5; n > max(q.same, 1); n-- {
				if len(s.zip) == 5 && len(x.Zip) == 5 && s.zip[:n] == x.Zip[:n] {
					q.near, q.same = s.Company, n
				}
			}
		}
		if q.same == 0 {
			continue
		}
		r, err := c.rhythm(ctx, x.ID)
		if err != nil {
			return nil, err
		}
		if _, open := c.openDeal(ctx, x.ID); !r.Quiet && (!open || r.Since < 14) {
			continue
		}
		q.since, q.why = r.Since, r.says(who.From(ctx).Lang)
		all = append(all, q)
	}
	slices.SortStableFunc(all, func(a, b due) int { return max(-1, min(1, (b.same-a.same)*1000+b.since-a.since)) })
	for _, q := range all {
		people, err := c.peopleOf(ctx, q.x.ID)
		if err != nil {
			return nil, err
		}
		k, err := c.contact(ctx, q.x, people)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(k.Ways, func(w Way) bool { return w.Kind == Call && w.May == "no" }) {
			continue
		}
		n := &Nearby{From: a.EndAt, To: b.At, ID: q.x.ID, Name: q.x.Name, Near: q.near, Phone: q.x.Phone, Why: q.why,
			Address: strings.Trim(q.x.Street+", "+q.x.Zip+" "+q.x.City, ", ")}
		for _, p := range people {
			if p.Call != "" && !c.hasLeft(ctx, p.ID) {
				n.Who, n.Phone = p.Name, p.Call
				break
			}
		}
		if n.Phone == "" {
			continue
		}
		n.Last, _ = store.One[string](ctx, c.DB, `SELECT gist FROM moment WHERE company_id=? AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at<=? ORDER BY at DESC LIMIT 1`, q.x.ID, store.Now())
		return n, nil
	}
	return nil, nil
}

// tomorrow lays down the card for a day with more than one visit. With one, that visit's own card is enough.
func (c *CRM) tomorrow(ctx context.Context) error {
	on := c.day(1)
	people, err := c.Auth.People(ctx)
	if err != nil {
		return err
	}
	for _, p := range people {
		d, err := c.visitsOn(ctx, p.Sub, on)
		if err != nil {
			return err
		}
		if len(d.Stops) < 2 {
			continue
		}
		say := func(lang string) string {
			first := slices.IndexFunc(d.Stops, func(s Stop) bool { return !s.WholeDay })
			out := numbers[lang][min(len(d.Stops), 12)] + words.T{De: " Termine", En: " meetings"}.In(lang)
			if first >= 0 {
				out += words.T{De: ", der erste um ", En: ", the first at "}.In(lang) + store.Parse(d.Stops[first].At).In(c.Config.Zone).Format("15:04")
			}
			if slices.ContainsFunc(d.Stops, func(s Stop) bool { return s.Over != "" }) {
				out += words.T{De: ". Zwei überschneiden sich", En: ". Two of them overlap"}.In(lang)
			}
			return out + "."
		}
		in, _ := json.Marshal(map[string]string{"day": on})
		err = c.DB.Do(act(auto(ctx), "prepare", "Den morgigen Tag vorbereitet", "Prepared tomorrow"), func(ctx context.Context, _ *store.Tx) error {
			_, err := c.Desk.Propose(ctx, desk.Proposal{Kind: stepTomorrow, Input: in, Ref: "tomorrow/" + p.Sub, For: p.Sub, Rank: 4,
				Title: words.T{De: "Dein Tag morgen", En: "Your day tomorrow"}.Both(), Why: words.T{De: say("de"), En: say("en")}.Both()})
			return err
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// past takes away what has had its time: the card of a day that is here, each visit has its own then, and
// what was prepared for a meeting of yesterday or for one that does not take place.
func (c *CRM) past(ctx context.Context) error {
	if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND kind=? AND json_extract(input,'$.day')<=?`, store.Now(), stepTomorrow, c.day(0)); err != nil {
		return err
	}
	today, err := time.ParseInLocation(time.DateOnly, c.day(0), c.Config.Zone)
	if err != nil {
		return err
	}
	_, _, err = c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND kind=? AND ref NOT IN (SELECT 'moment/'||m.id FROM moment m WHERE m.kind='meeting' AND m.state<>'off' AND (`+ended+`>=? OR m.at=?))`, store.Now(), stepBrief, store.Time(today), c.day(0)+"T00:00:00.000Z")
	return err
}

// within leaves out the cards of single meetings that open from the card of their day.
func (c *CRM) within(cards []Card) []Card {
	days := map[string]bool{}
	for _, k := range cards {
		var in struct{ Day string }
		if k.Proposal.Kind == stepTomorrow && json.Unmarshal(k.Proposal.Input, &in) == nil {
			days[k.Proposal.For+in.Day] = true
		}
	}
	return slices.DeleteFunc(cards, func(k Card) bool {
		return k.Proposal.Kind == stepBrief && k.Meeting != nil && days[k.Proposal.For+store.Parse(k.Meeting.At).In(c.Config.Zone).Format(time.DateOnly)]
	})
}
