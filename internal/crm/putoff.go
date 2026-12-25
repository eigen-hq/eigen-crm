package crm

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Somebody is ill, or the day is too full: everything that lies on it moves in one go, and comes back in one
// go. What others count on stays, and is named: a meeting is for two.

type putOffIn struct {
	Day    op.Day  `json:"day,omitempty" jsonschema:"which day's work, 2026-12-29; left out: what lies on Today now, with everything overdue"`
	To     op.Day  `json:"to" jsonschema:"the day it comes back, 2027-01-04"`
	Except []int64 `json:"except,omitempty" jsonschema:"prepared steps that stay, by their numbers"`
}

// PutOff is what moved to another day, and what did not.
type PutOff struct {
	To       string    `json:"to"`
	Steps    []string  `json:"steps" jsonschema:"prepared steps that come back on that day"`
	Promises []string  `json:"promises" jsonschema:"promises of ours that are now due then"`
	Meetings []Staying `json:"meetings" jsonschema:"they stay, because somebody expects us: changeAppointment moves one and tells them"`
	Note     string    `json:"note"`
}

// Staying is a meeting on the day everything else left.
type Staying struct {
	ID      int64  `json:"id"`
	At      string `json:"at"`
	Title   string `json:"title"`
	Company string `json:"company"`
}

func (c *CRM) puttingOff() {
	op.Add(c.R, op.Op{Name: "postponeDay", Kind: op.Write, Title: words.T{De: "Den Tag verschoben", En: "Put off a day"}, Does: words.T{De: "Den Tag verschieben", En: "Put off a day"},
		About: "Moves everything of one day to another in one go: the person's prepared steps and what they promised by then. For \"I am ill\", \"push everything from Friday to next week\". Meetings stay and are named in the answer, for others come to them. One undo brings all of it back."}, c.postponeDay)
}

func (c *CRM) postponeDay(ctx context.Context, in putOffIn) (PutOff, error) {
	today, from, to, sub := c.day(0), string(in.Day), string(in.To), me(ctx)
	if from == "" {
		from = today
	}
	switch {
	case from < today:
		return PutOff{}, fault.Bad("Dieser Tag ist schon vorbei. | Was davon noch offen ist, liegt heute auf dem Tisch. | Verschieb den heutigen Tag.", "That day is over. | What is still open of it is on the desk today. | Leave day out to move what is there now.")
	case to <= from:
		return PutOff{}, fault.Bad("Auf wann soll ich das legen? | Es geht nur auf einen späteren Tag. | Nenn einen, der danach kommt.", "When should it come back? | It can only move to a later day. | Name one that comes after it.")
	}
	out := PutOff{To: to, Steps: []string{}, Promises: []string{}, Meetings: []Staying{}}
	begins, ends := in.day(from, c.Config.Zone)
	comes := store.Time(midday(to, c.Config.Zone).Add(-5 * time.Hour)) // seven in the morning, before anybody looks
	alone := !c.manyOfUs(ctx)                                          // what is nobody's is for whoever comes first, and stays there for them
	err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		type card struct {
			ID    int64
			Title string
		}
		ps, err := store.All[card](ctx, c.DB, `SELECT id, title FROM proposal WHERE (?1=?2 AND state IN ('open','failed') OR state='later' AND until>=?3 AND until<?4) AND (for_sub=?5 OR ?6 AND for_sub='') AND kind NOT IN (?7,?8) ORDER BY rank DESC, id`,
			from, today, begins, ends, sub, alone, stepBrief, stepTomorrow)
		if err != nil {
			return err
		}
		for _, p := range ps {
			if slices.Contains(in.Except, p.ID) {
				continue
			}
			if err := c.DB.Update(ctx, "proposal", p.ID, store.Set{"state": "later", "until": comes}); err != nil {
				return err
			}
			out.Steps = append(out.Steps, words.Read(p.Title, who.From(ctx).Lang))
		}
		qs, err := store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.state='open' AND p.ours=1 AND p.due<>'' AND (p.due=?1 OR ?1=?2 AND p.due<?1) AND (p.owner=?3 OR ?4 AND p.owner='') ORDER BY p.due`, from, today, sub, alone)
		if err != nil {
			return err
		}
		for _, q := range qs {
			if err := c.DB.Update(ctx, "promise", q.ID, store.Set{"due": to}); err != nil {
				return err
			}
			out.Promises = append(out.Promises, q.Text+" ("+q.Company+")")
		}
		ms, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.kind='meeting' AND m.state='here' AND m.at>=? AND m.at<? AND m.at>=? AND m.by_sub IN ('',?) ORDER BY m.at`, begins, ends, store.Time(time.Now().Add(-time.Hour)), sub)
		if err != nil {
			return err
		}
		for _, m := range ms {
			out.Meetings = append(out.Meetings, Staying{m.ID, m.At, m.Title, m.Company})
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	out.Note = c.putOffNote(ctx, out)
	return out, nil
}

// day is when a day begins and ends here, as the database keeps it.
func (putOffIn) day(day string, zone *time.Location) (begins, ends string) {
	t, _ := time.ParseInLocation(time.DateOnly, day, zone)
	return store.Time(t), store.Time(t.AddDate(0, 0, 1))
}

func midday(day string, zone *time.Location) time.Time {
	t, _ := time.ParseInLocation(time.DateOnly, day, zone)
	return time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, zone)
}

func (c *CRM) putOffNote(ctx context.Context, out PutOff) string {
	on := func(lang string) string {
		s := dated(midday(out.To, time.UTC), lang)
		return s[:strings.LastIndex(s, ", ")]
	}
	n, q := len(out.Steps), len(out.Promises)
	if n+q == 0 {
		return said(ctx, "Da lag nichts, was sich verschieben lässt.", "There was nothing on it that can move.")
	}
	var de, en []string
	if n > 0 {
		de, en = append(de, few(n, "ein Schritt", "Schritte")), append(en, few(n, "one step", "steps"))
	}
	if q > 0 {
		de, en = append(de, few(q, "eine Zusage", "Zusagen")), append(en, few(q, "one promise", "promises"))
	}
	comes := words.T{De: " kommen am ", En: " come back on "}
	if n+q == 1 {
		comes = words.T{De: " kommt am ", En: " comes back on "}
	}
	note := words.T{De: upper(strings.Join(de, " und ")) + comes.De + on("de") + " wieder.", En: upper(strings.Join(en, " and ")) + comes.En + on("en") + "."}
	if m := len(out.Meetings); m > 0 {
		at := store.Parse(out.Meetings[0].At).In(c.Config.Zone).Format("15:04")
		who := or(out.Meetings[0].Company, out.Meetings[0].Title)
		if m == 1 {
			note.De += " Dein Termin um " + at + " Uhr mit " + who + " steht noch."
			note.En += " Your meeting with " + who + " at " + at + " still stands."
		} else {
			note.De += " " + itoa(m) + " Termine stehen noch, der erste um " + at + " Uhr mit " + who + "."
			note.En += " " + itoa(m) + " meetings still stand, the first at " + at + " with " + who + "."
		}
	}
	return said(ctx, note.De, note.En)
}
