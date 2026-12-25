package crm

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// Which times are free: the hours a person gives, less holidays, days off and whatever they have on.

// Stretch is a part of a weekday, in the company's time zone.
type Stretch struct {
	Day  int    `json:"day" jsonschema:"1 is Monday, 7 is Sunday"`
	From string `json:"from" jsonschema:"09:00"`
	To   string `json:"to" jsonschema:"17:00"`
}

// Off is some days off, the last one too.
type Off struct {
	From op.Day `json:"from" jsonschema:"2026-08-03"`
	To   op.Day `json:"to" jsonschema:"2026-08-14; the same day for a single one"`
}

type span struct{ from, to time.Time }

func clock(s string) (minutes int, ok bool) {
	t, err := time.Parse("15:04", s)
	if s == "24:00" {
		return 24 * 60, true
	}
	return t.Hour()*60 + t.Minute(), err == nil
}

// free are the times one can still pick, each the start of a talk.
func (h Hours) free(now time.Time, zone *time.Location, busy []span) (out []time.Time) {
	long, gap := time.Duration(h.Minutes)*time.Minute, time.Duration(h.Gap)*time.Minute
	soonest, step := now.Add(time.Duration(h.Notice)*time.Hour), 30
	if h.Minutes <= 20 {
		step = h.Minutes
	}
	today := now.In(zone)
	for i := 0; i <= h.Ahead; i++ {
		d := time.Date(today.Year(), today.Month(), today.Day()+i, 0, 0, 0, 0, zone)
		day := op.Day(d.Format(time.DateOnly))
		if holiday(d) || slices.ContainsFunc(h.Away, func(o Off) bool { return o.From <= day && day <= o.To }) {
			continue
		}
		for _, s := range h.Week {
			from, _ := clock(s.From)
			to, _ := clock(s.To)
			if s.Day%7 != int(d.Weekday()) {
				continue
			}
			for m := from; m+h.Minutes <= to; m += step {
				t := time.Date(d.Year(), d.Month(), d.Day(), 0, m, 0, 0, zone)
				if t.Before(soonest) || slices.ContainsFunc(busy, func(b span) bool { return t.Before(b.to.Add(gap)) && t.Add(long).After(b.from.Add(-gap)) }) {
					continue
				}
				out = append(out, t.UTC())
			}
		}
	}
	slices.SortFunc(out, time.Time.Compare)
	return slices.CompactFunc(out, time.Time.Equal)
}

// holiday says whether nobody works on a day anywhere in the country the company's time zone stands
// for. What only some regions keep is a day off a person says themselves.
func holiday(d time.Time) bool {
	y, m, n := d.Date()
	// Easter by the calendar's own arithmetic (Butcher and Meeus).
	a, b, c := y%19, y/100, y%100
	h := (19*a + b - b/4 - (b-(b+8)/25+1)/3 + 15) % 30
	l := (32 + 2*(b%4) + 2*(c/4) - h - c%4) % 7
	k := (a + 11*h + 22*l) / 451
	easter := time.Date(y, time.Month((h+l-7*k+114)/31), (h+l-7*k+114)%31+1, 0, 0, 0, 0, d.Location())
	after := int(time.Date(y, m, n, 12, 0, 0, 0, time.UTC).Sub(time.Date(y, easter.Month(), easter.Day(), 12, 0, 0, 0, time.UTC)).Hours() / 24)
	day := int(m)*100 + n
	var fixed, moving []int
	switch d.Location().String() {
	case "Europe/Berlin", "Europe/Busingen":
		fixed, moving = []int{101, 501, 1003, 1225, 1226}, []int{-2, 1, 39, 50}
	case "Europe/Vienna":
		fixed, moving = []int{101, 106, 501, 815, 1026, 1101, 1208, 1225, 1226}, []int{1, 39, 50, 60}
	case "Europe/Zurich":
		fixed, moving = []int{101, 801, 1225}, []int{39}
	default:
		fixed = []int{101}
	}
	return contains(fixed, day) || contains(moving, after)
}

// busy is what a person has on: their meetings here, and what their calendars in other apps say.
func (c *CRM) busy(ctx context.Context, sub string, but int64) ([]span, error) {
	type row struct {
		At  string `json:"at"`
		End string `json:"end" db:"end_at"`
	}
	rows, err := store.All[row](ctx, c.DB, `SELECT at, end_at FROM moment WHERE kind='meeting' AND state<>'off' AND by_sub IN ('',?) AND id<>? AND at>?`, sub, but, store.Time(time.Now().AddDate(0, 0, -2)))
	out := make([]span, 0, len(rows))
	for _, r := range rows {
		s := span{store.Parse(r.At), store.Parse(r.End)}
		if day, whole := strings.CutSuffix(r.At, "T00:00:00.000Z"); whole && r.End == "" { // told with its day alone
			if s.from, err = time.ParseInLocation(time.DateOnly, day, c.Config.Zone); err != nil {
				return nil, err
			}
			s.to = s.from.AddDate(0, 0, 1)
		} else if !s.to.After(s.from) { // nobody said how long: an hour is the usual
			s.to = s.from.Add(time.Hour)
		}
		out = append(out, s)
	}
	return out, err
}

// calendars keeps for a moment what the calendars in other apps said: many people may look at one page.
type calendars struct {
	sync.Mutex
	of map[string]heardOf
}

type heardOf struct {
	at    time.Time
	spans []span
}

// elsewhere is when this person has something on outside the CRM: in other apps of the cell, and in the
// calendars they connected.
func (c *CRM) elsewhere(ctx context.Context, p who.Person, days int, fresh time.Duration) []span {
	var here, there []span
	var wg sync.WaitGroup
	wg.Go(func() { here = c.inApps(ctx, p, days, fresh) })
	wg.Go(func() { there = c.inFeeds(ctx, p.Sub, fresh) })
	wg.Wait()
	return append(slices.Clone(here), there...)
}

// inApps asks the calendars this person has in other apps of the cell. Any app counts that offers
// a tool which reads what is on between two days. Without one, or when it does not answer in time,
// the CRM's own meetings decide.
func (c *CRM) inApps(ctx context.Context, p who.Person, days int, fresh time.Duration) []span {
	if c.tools == nil {
		return nil
	}
	c.others.Lock()
	had, ok := c.others.of[p.Sub]
	c.others.Unlock()
	if ok && time.Since(had.at) < fresh {
		return had.spans
	}
	p.Via = who.Rule
	ctx, cancel := context.WithTimeout(who.With(ctx, p), 6*time.Second)
	defer cancel()
	ts, err := c.tools(ctx)
	if err != nil {
		c.Log.Warn("other apps' calendars", "error", err)
		return had.spans // what they said last is better than nothing
	}
	from := time.Now().In(c.Config.Zone).AddDate(0, 0, -1)
	var out []span
	for _, t := range ts {
		in, ok := between(t, from, from.AddDate(0, 0, days+3))
		if !ok {
			continue
		}
		var said json.RawMessage
		if err := c.use(ctx, t.Name, in, &said); err != nil {
			c.Log.Warn("another app's calendar", "tool", t.Name, "error", err)
			continue
		}
		out = append(out, spansOf(said, c.Config.Zone)...)
	}
	c.others.Lock()
	defer c.others.Unlock()
	if c.others.of == nil {
		c.others.of = map[string]heardOf{}
	}
	c.others.of[p.Sub] = heardOf{time.Now(), out}
	return out
}

var (
	aboutDays = regexp.MustCompile(`(?i)(event|appointment|calendar|agenda|meeting|busy|termin)`)
	firstDay  = []string{"from", "start", "since", "after", "begin", "startdate", "timemin", "starttime", "fromdate"}
	lastDay   = []string{"to", "end", "until", "before", "enddate", "timemax", "endtime", "todate"}
)

// between fills in a tool that lists what is on between two days, by what its fields are called.
func between(t cell.Tool, from, to time.Time) (map[string]string, bool) {
	if !t.Reads || !aboutDays.MatchString(t.Name) {
		return nil, false
	}
	var s struct {
		Properties map[string]struct {
			Format      string `json:"format"`
			Pattern     string `json:"pattern"`
			Description string `json:"description"`
		} `json:"properties"`
		Required []string `json:"required"`
	}
	raw, _ := json.Marshal(t.Schema)
	if json.Unmarshal(raw, &s) != nil {
		return nil, false
	}
	in := map[string]string{}
	for k, p := range s.Properties {
		flat := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k))
		at := to
		if contains(firstDay, flat) {
			at = from
		} else if !contains(lastDay, flat) {
			continue
		}
		in[k] = at.Format(time.DateOnly)
		if p.Format == "date-time" || strings.Contains(flat, "time") || strings.Contains(p.Description, "3339") {
			in[k] = at.UTC().Format(time.RFC3339)
		}
	}
	return in, len(in) == 2 && !slices.ContainsFunc(s.Required, func(k string) bool { return in[k] == "" })
}

// aLine is an entry in plain words: 2026-11-23 14:00–15:00, or from one day and time to another.
var aLine = regexp.MustCompile(`(\d{4}-\d\d-\d\d)(?:[T ](\d\d:\d\d)(?::\d\d(?:\.\d+)?)?(Z|[+-]\d\d:\d\d)?)?(?:\s*(?:-|–|—|/|to|bis|until)\s*(?:(\d{4}-\d\d-\d\d)[T ]?)?(?:(\d\d:\d\d)(?::\d\d(?:\.\d+)?)?(Z|[+-]\d\d:\d\d)?)?)?`)

// gone is what a whole day is called when somebody is not there. A birthday is a whole day too.
var goneAway = regexp.MustCompile(`(?i)urlaub|ferien|\bfrei\b|krank|abwesen|reise|messe|vacation|holiday|leave|\boff\b|\baway\b|sick|out of office|trade fair`)

// spansOf reads when somebody is busy out of whatever a calendar answers: entries with a start and an
// end, or lines with a day and times. Only the times are kept, never what they are about.
func spansOf(raw json.RawMessage, zone *time.Location) (out []span) {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	when := func(v any) string {
		if m, ok := v.(map[string]any); ok { // {"dateTime": …} or {"date": …}
			for _, k := range []string{"dateTime", "date", "at"} {
				if s, ok := m[k].(string); ok {
					return s
				}
			}
		}
		s, _ := v.(string)
		return s
	}
	add := func(line, title string) {
		m := aLine.FindStringSubmatch(line)
		if m == nil {
			return
		}
		at := func(day, clock, off string) time.Time {
			if off != "" {
				t, _ := time.Parse("2006-01-02T15:04Z07:00", day+"T"+clock+off)
				return t
			}
			t, _ := time.ParseInLocation("2006-01-02T15:04", day+"T"+or(clock, "00:00"), zone)
			return t
		}
		s := span{from: at(m[1], m[2], m[3])}
		switch {
		case s.from.IsZero():
			return
		case m[2] == "": // whole days
			if !goneAway.MatchString(title) {
				return
			}
			s.to = at(or(m[4], m[1]), "", "").AddDate(0, 0, 1)
		case m[5] == "":
			s.to = s.from.Add(time.Hour)
		default:
			s.to = at(or(m[4], m[1]), m[5], m[6])
		}
		if s.to.After(s.from) {
			out = append(out, s)
		}
	}
	var walk func(v any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			for _, l := range strings.Split(v, "\n") {
				add(l, l)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		case map[string]any:
			from, to := "", ""
			for k, x := range v {
				switch flat := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k)); {
				case contains(firstDay, flat) || flat == "startsat" || flat == "at":
					from = when(x)
				case contains(lastDay, flat) || flat == "endsat":
					to = when(x)
				}
			}
			if from == "" {
				for _, x := range v {
					if _, plain := x.(string); !plain {
						walk(x)
					}
				}
				return
			}
			says, _ := json.Marshal(v)
			low := strings.ToLower(string(says))
			if strings.Contains(low, `"cancelled"`) || strings.Contains(low, `"transparent"`) || strings.Contains(low, `"free"`) || v["busy"] == false {
				return
			}
			if to != "" {
				from += " / " + to
			}
			add(from, low)
		}
	}
	walk(v)
	return out
}
