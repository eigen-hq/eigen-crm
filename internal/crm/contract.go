package crm

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// What was won runs, until its last day if it has one. Before that somebody talks with them, after it
// it no longer counts, and that it was won stays. The view running says the same in SQL.

func (d Deal) runs(today string) bool {
	return d.Stage == Won && (d.RunsUntil == "" || d.Renews > 0 || d.RunsUntil >= today)
}

// period reads 3 months, 6 weeks or 14 days.
func period(s string) (n int, unit string, ok bool) {
	if k, _ := fmt.Sscanf(strings.ToLower(strings.TrimSpace(s)), "%d %s", &n, &unit); k < 2 || n < 1 || n > 1000 {
		return 0, "", false
	}
	unit = strings.TrimSuffix(unit, "s")
	return n, unit, unit == "day" || unit == "week" || unit == "month"
}

// noticeBy is the last day on which notice can be given.
func noticeBy(until, notice string) string {
	end, err := time.Parse(time.DateOnly, until)
	n, unit, ok := period(notice)
	if err != nil || !ok {
		return ""
	}
	switch unit {
	case "month":
		return addMonths(end, -n)
	case "week":
		n *= 7
	}
	return end.AddDate(0, 0, -n).Format(time.DateOnly)
}

// addMonths moves a day by months. The last day of a month stays the last: three months before 31 May is 28 February.
func addMonths(t time.Time, n int) string {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, 0, 0, 0, 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	day := min(t.Day(), last)
	if t.AddDate(0, 0, 1).Day() == 1 {
		day = last
	}
	return first.AddDate(0, 0, day-1).Format(time.DateOnly)
}

// ahead of the last day for notice somebody talks with them: so many days.
const talkAhead = 42

// soonEnds is how many days before it the talk goes before everything else.
const soonEnds = 14

// contracts looks each morning at what ends: it goes on where that was agreed, and where somebody has to talk with
// them the call lies on the desk in time. Once for each end, and once more when it has passed.
func (c *CRM) contracts(ctx context.Context) error {
	ds, err := c.dealsWhere(ctx, `WHERE d.stage='won' AND d.runs_until<>'' ORDER BY d.id`)
	if err != nil {
		return err
	}
	today := c.day(0)
	for _, d := range ds {
		for d.Renews > 0 && d.RunsUntil < today {
			end, err := time.Parse(time.DateOnly, d.RunsUntil)
			if err != nil {
				break
			}
			d.RunsUntil = addMonths(end, d.Renews)
			on := act(ctx, "goesOn", "Vertrag läuft weiter", "Contract goes on")
			store.Note(on, ref("company", d.CompanyID), d.Company)
			if err := c.DB.Update(on, "deal", d.ID, store.Set{"runs_until": d.RunsUntil}); err != nil {
				return err
			}
			d = d.now(today)
		}
		if d.LeftWhy != "" { // they have said that they stop
			continue
		}
		by := or(d.NoticeBy, d.RunsUntil)
		if by < today && d.Runs && d.Renews == 0 {
			by = d.RunsUntil // the notice no longer matters, the end does
		}
		from := addDays(by, -talkAhead)
		if !d.Runs {
			if from = d.RunsUntil; d.RunsUntil < c.day(-talkAhead) {
				continue // long ago: a list that came in, nobody waits for it
			}
		}
		if today < from || d.Runs && by < today {
			continue
		}
		n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE ref=? AND at>=? AND state<>'gone'`, ref("deal", d.ID), c.dawn(from))
		if err != nil {
			return err
		}
		if n == 0 {
			err = c.renewal(ctx, d, by)
		} else if d.Runs && by <= c.day(soonEnds) { // it has been lying there, and now it presses
			_, _, err = c.DB.Exec(ctx, `UPDATE proposal SET rank=5 WHERE ref=? AND state='open' AND kind IN (?,?) AND rank<5`, ref("deal", d.ID), stepCall, stepTask)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func addDays(day string, n int) string {
	t, _ := time.Parse(time.DateOnly, day)
	return t.AddDate(0, 0, n).Format(time.DateOnly)
}

// dawn is when a day begins where the company is.
func (c *CRM) dawn(day string) string {
	t, _ := time.ParseInLocation(time.DateOnly, day, c.Config.Zone)
	return store.Time(t)
}

// renewal lays the talk about an end on the desk. Everything in it is counted or stands in the deal.
func (c *CRM) renewal(ctx context.Context, d Deal, by string) error {
	x, err := c.company(ctx, d.CompanyID)
	if err != nil {
		return err
	}
	w, err := c.whole(ctx, companyID{ID: x.ID})
	if err != nil {
		return err
	}
	in := Doable{CompanyID: x.ID, Phone: x.Phone}
	for _, p := range w.People {
		if tel := or(p.Phone, p.Mobile); in.Who == "" || in.Phone == x.Phone && tel != "" {
			in.Who, in.Phone = p.Name, or(tel, x.Phone)
		}
	}
	who1 := or(in.Who, x.Name)
	both := func(de, en string) string { return words.T{De: de, En: en}.Both() }
	day := func(s string) (de, en string) { return written(s, "de"), written(s, "en") }
	endDe, endEn := day(d.RunsUntil)
	byDe, byEn := day(by)
	p := desk.Proposal{Kind: stepCall, Ref: ref("deal", d.ID), For: c.keeper(ctx, x), Rank: 3}
	switch {
	case !d.Runs:
		p.Title = both(who1+" fragen, ob es weitergeht", "Ask "+who1+" whether it goes on")
		p.Why = both("„"+d.Title+"“ ist am "+endDe+" ausgelaufen und zählt seitdem nicht mehr mit.", "“"+d.Title+"” ended on "+endEn+" and no longer counts since.")
		p.Without = both("Es bleibt dabei: Sie sind dann kein Kunde mehr.", "It stays that way: they are no customer any more.")
	case d.Renews > 0:
		p.Title = both(who1+" vor der Kündigungsfrist anrufen", "Call "+who1+" before the notice day")
		p.Why = both("„"+d.Title+"“ läuft bis "+endDe+". Kündigen können sie bis "+byDe+", danach läuft es "+itoa(d.Renews)+" Monate weiter.", "“"+d.Title+"” runs until "+endEn+". They can give notice until "+byEn+", after that it goes on for "+itoa(d.Renews)+" months.")
		p.Without = both("Sind sie unzufrieden, erfahrt ihr es erst mit der Kündigung.", "If they are unhappy, you only hear of it with their notice.")
	default:
		p.Title = both(who1+" wegen der Verlängerung anrufen", "Call "+who1+" about going on")
		more := [2]string{}
		if d.NoticeBy == by {
			more = [2]string{" Bis " + byDe + " muss feststehen, wie es weitergeht.", " By " + byEn + " it has to be settled how it goes on."}
		}
		p.Why = both("„"+d.Title+"“ läuft bis "+endDe+" und verlängert sich nicht von selbst."+more[0], "“"+d.Title+"” runs until "+endEn+" and does not go on by itself."+more[1])
		p.Without = both("Nach dem "+endDe+" zählt es nicht mehr mit, und sie sehen sich vielleicht anderswo um.", "After "+endEn+" it no longer counts, and they may look elsewhere.")
	}
	if d.Runs && by <= c.day(soonEnds) {
		p.Rank = 5
	}
	in.Points = append(in.Points, both("Frag zuerst, wie zufrieden sie sind.", "Ask first how happy they are."))
	if x.Mood == "unsure" || x.Mood == "upset" {
		in.Points = append(in.Points, both("Sprich an, was war: "+x.MoodWhy+".", "Bring up what happened: "+x.MoodWhy+"."))
	}
	for _, q := range w.Promises {
		if q.State == Open && q.Ours && len(in.Points) < 3 {
			in.Points = append(in.Points, both("Von uns noch offen: "+q.Text+".", "Still open from us: "+q.Text+"."))
		}
	}
	in.Points = append(in.Points, both("Halte fest, bis wann es weitergeht. Ein Satz unten genügt.", "Note until when it goes on. A sentence below is enough."))
	if y := slices.IndexFunc(w.Contact.Ways, func(y Way) bool { return y.Kind == Call }); in.Phone == "" || y >= 0 && w.Contact.Ways[y].May == "no" {
		p.Kind = stepTask
	}
	p.Input, _ = json.Marshal(in)
	ctx = act(ctx, "prepare", "Verlängerung vorgelegt", "Put a renewal on the desk")
	store.Note(ctx, ref("company", x.ID), x.Name)
	_, err = c.Desk.Propose(ctx, p)
	return err
}

// written says a day the way one writes it: 31. März, with the year when it is another one.
func written(day, lang string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	s := t.Format("2 January")
	if lang == "de" {
		s = itoa(t.Day()) + ". " + monthsDe[t.Month()-1]
	}
	if t.Year() != time.Now().Year() {
		s += " " + itoa(t.Year())
	}
	return s
}

var monthsDe = []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}

// termsFrom keeps how long something runs, or that they stop, when a text says so. It changes nothing where it is not
// plain which deal is meant, and nothing a person has set; that they stop is an event like a stage, whoever set the end.
func (c *CRM) termsFrom(ctx context.Context, x Company, m *Moment, l learned) error {
	t := l.Terms
	if m == nil || t.Until == "" && !t.Leaves {
		return nil
	}
	if _, ok := m.proves(t.Quote); !ok || t.Leaves && m.Dir == "us" {
		return nil
	}
	if _, err := time.Parse(time.DateOnly, t.Until); t.Until != "" && err != nil {
		return nil
	}
	ds, err := c.dealsWhere(ctx, `WHERE d.company_id=? AND d.stage<>'lost' ORDER BY d.stage='won', d.id DESC`, x.ID)
	if err != nil {
		return err
	}
	today := c.day(0)
	meant := slices.DeleteFunc(slices.Clone(ds), func(d Deal) bool { return t.Leaves && !d.Runs || d.Stage == Won && !d.Runs })
	if len(meant) == 0 && !t.Leaves { // what had ended goes on
		meant = slices.DeleteFunc(ds, func(d Deal) bool { return d.RunsUntil >= t.Until })
		meant = meant[:min(1, len(meant))]
	}
	if len(meant) != 1 {
		return nil
	}
	d, s := meant[0], store.Set{"terms_quote": strings.TrimSpace(t.Quote), "terms_moment": m.ID}
	if t.Leaves {
		s["runs_until"], s["renews"], s["left_why"] = or(t.Until, or(d.RunsUntil, today)), 0, cut(strings.TrimSpace(t.Why), 40)
	} else {
		raw, err := store.One[string](ctx, c.DB, `SELECT fixed FROM deal WHERE id=?`, d.ID)
		if err != nil || strings.Contains(raw, `"runs_until"`) {
			return err
		}
		s["runs_until"], s["renews"], s["left_why"] = t.Until, max(0, min(t.Renews, 120)), ""
		if _, _, ok := period(t.Notice); ok {
			s["notice"] = strings.ToLower(strings.TrimSpace(t.Notice))
		}
	}
	if err := c.DB.Update(ctx, "deal", d.ID, s); err != nil {
		return err
	}
	return c.Desk.Drop(ctx, ref("deal", d.ID), "")
}

// Those who have not answered for so many times as long as usual, and at least three months, will hardly answer again.
const givenUp, givenUpDays = 4, 90

// Ended says how many deals were put aside.
type Ended struct {
	Ended int `json:"ended" jsonschema:"how many deals"`
}

func (c *CRM) resting() {
	type end struct {
		IDs    []int64 `json:"ids" jsonschema:"the deals"`
		Reason string  `json:"reason,omitempty" jsonschema:"what decided it, in one to three words; no answer when left out"`
	}
	op.Add(c.R, op.Op{Name: "closeDeals", Kind: op.Write, Rare: true, Title: words.T{De: "Stille Geschäfte abgelegt", En: "Put silent deals aside"}, Does: words.T{De: "Stille Geschäfte ablegen", En: "Put silent deals aside"},
		About: "Ends several open deals at once as not won, those that have been silent for long: they no longer count in what is likely to come in. The companies stay, and when somebody writes again a new deal begins. One undo brings all back."},
		func(ctx context.Context, in end) (Ended, error) {
			var out Ended
			if in.Reason = strings.TrimSpace(in.Reason); in.Reason == "" {
				in.Reason = noAnswer.In(c.Lang())
			}
			err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				ds, err := c.dealsWhere(ctx, `WHERE d.stage NOT IN ('won','lost') AND d.id IN (SELECT value FROM json_each(?))`, js(in.IDs))
				if err != nil {
					return err
				}
				for _, d := range ds {
					if err := c.DB.Update(ctx, "deal", d.ID, store.Set{"stage": string(Lost), "stage_at": store.Now(), "rest_until": "", "why": "", "reason": in.Reason, "reason_quote": "", "reason_moment": nil}); err != nil {
						return err
					}
					if err := c.Desk.Drop(ctx, ref("company", d.CompanyID), ""); err != nil {
						return err
					}
				}
				out.Ended = len(ds)
				// A card that asks for no more than what is done now is answered.
				_, _, err = c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND kind='closeDeals' AND NOT EXISTS
					(SELECT 1 FROM json_each(proposal.input,'$.ids') i JOIN deal d ON d.id=i.value WHERE d.stage NOT IN ('won','lost'))`, store.Now())
				return err
			})
			return out, err
		})
}

// givesUp ends what they promised and nobody waits for any more: a month after its day, or three without one.
func (c *CRM) givesUp(ctx context.Context) error {
	ps, err := store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.state='open' AND NOT p.ours AND (p.due<>'' AND p.due<? OR p.due='' AND p.at<?) LIMIT 500`, c.day(-30), ago(90))
	if err != nil || len(ps) == 0 {
		return err
	}
	return c.DB.Do(act(auto(ctx), "givesUp", "Alte Zusagen von Kunden abgelegt", "Put old promises of customers aside"), func(ctx context.Context, _ *store.Tx) error {
		for _, p := range ps {
			if err := c.DB.Update(ctx, "promise", p.ID, store.Set{"state": string(Dropped), "done_at": store.Now()}); err != nil {
				return err
			}
		}
		return nil
	})
}

// silent offers to put aside what has been silent for long, all of one colleague in one card. The card grows with what
// falls silent; a no holds for a month.
func (c *CRM) silent(ctx context.Context) error {
	b, err := c.ledger(ctx)
	if err != nil {
		return err
	}
	of := map[string][]Deal{}
	for _, d := range b.deals {
		if d.Silent {
			sub := c.keeper(ctx, Company{Owner: d.Owner})
			of[sub] = append(of[sub], d)
		}
	}
	for sub, ds := range of {
		at := "silent/" + or(sub, "all")
		type lies struct {
			ID    int64  `json:"id"`
			State string `json:"state"`
			IDs   string `json:"ids"`
		}
		old, err := store.All[lies](ctx, c.DB, `SELECT id, state, coalesce(json_extract(input,'$.ids'),'') AS ids FROM proposal WHERE ref=? AND (state IN ('open','later') OR state IN ('no','done') AND decided_at>=?) ORDER BY id DESC`, at, ago(30))
		if err != nil {
			return err
		}
		ids := []int64{}
		var sum Worth
		for _, d := range ds {
			ids = append(ids, d.ID)
			sum.add(d.worth())
		}
		slices.Sort(ids)
		if len(old) > 0 && (old[0].State != "open" || old[0].IDs == js(ids)) {
			continue
		}
		if err := c.Desk.Drop(ctx, at, ""); err != nil {
			return err
		}
		in, _ := json.Marshal(map[string]any{"ids": ids})
		_, err = c.Desk.Propose(act(ctx, "prepare", "Stille Geschäfte gesammelt", "Collected silent deals"), desk.Proposal{Op: "closeDeals", Kind: "closeDeals", Input: in, Ref: at, For: sub, Rank: 2,
			Title:   words.T{De: itoa(len(ds)) + " Geschäfte ablegen, die lange still sind", En: "Put " + itoa(len(ds)) + " deals aside that have been silent for long"}.Both(),
			Why:     words.T{De: "Bei ihnen kam seit mindestens drei Monaten nichts mehr. Im Ausblick zählen sie kaum noch, und zwischen den anderen stehen sie im Weg.", En: "Nothing has come from them for at least three months. In the outlook they hardly count any more, and among the others they are in the way."}.Both(),
			Without: words.T{De: "Sie bleiben stehen, zwischen denen, bei denen etwas geht.", En: "They stay where they are, between those where something moves."}.Both()})
		for _, d := range ds { // one question about them is enough
			if err == nil {
				_, err = c.settled(ctx, d.CompanyID)
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// silence is for how many days a deal has been silent. While it rests as agreed, or a meeting is set, it is not.
func silence(d Deal, now time.Time) int {
	last := d.since()
	if t := store.Parse(d.LastAt); t.After(last) {
		last = t
	}
	if t := store.Parse(d.RestUntil); t.After(last) {
		last = t
	}
	if last.IsZero() || d.Ahead != "" || last.After(now) {
		return 0
	}
	return int(now.Sub(last).Hours() / 24)
}

// since is from when a deal's time at its stage is reckoned. A list may not say it: then from the last contact, or the day it was made.
func (d Deal) since() time.Time { return store.Parse(cmp.Or(d.StageAt, d.LastAt, d.At)) }
