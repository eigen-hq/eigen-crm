package crm

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// What somebody tells in a breath after a visit is more than a note: a promise, the next meeting, who does
// what, who left. Here is what the reading makes of it, and how it is shown to whoever told it.

// pledged is a promise as the model read it.
type pledged struct {
	Ours   bool   `json:"ours" jsonschema:"true: we said we would. false: they did"`
	Text   string `json:"text" jsonschema:"what, as a short phrase without a subject: send the sample"`
	Due    string `json:"due" jsonschema:"the day, 2026-01-31; empty when none was said"`
	Person string `json:"person" jsonschema:"who on their side"`
	Who    string `json:"who" jsonschema:"for ours: which colleague does it, by name, when the text names somebody else than who tells it; else empty"`
	N      int    `json:"n"`
	Quote  string `json:"quote"`
}

// met is a meeting to come as the model read it.
type met struct {
	ID      int64  `json:"id" jsonschema:"the number of the meeting ahead that moves or is called off; 0: a new one"`
	Start   string `json:"start" jsonschema:"when it begins, as the clock on the wall shows it: 2026-01-14T10:00. Only the day, 2026-01-14, when no time was said"`
	Minutes int    `json:"minutes" jsonschema:"how long; 0: nobody said"`
	Title   string `json:"title" jsonschema:"what it is about, in a few words"`
	Place   string `json:"place" jsonschema:"where, when it was said"`
	Person  string `json:"person" jsonschema:"who on their side"`
	Who     string `json:"who" jsonschema:"which colleague goes, by name, when it is somebody else than who tells it; else empty"`
	Off     bool   `json:"off" jsonschema:"it does not take place"`
	N       int    `json:"n" jsonschema:"the text it stands in"`
	Quote   string `json:"quote"`
}

type leftThem struct {
	Person string `json:"person"`
	N      int    `json:"n" jsonschema:"the text it stands in"`
	Quote  string `json:"quote"`
}

// clock reads a time the way it was said, in our zone. whole: only its day is known.
func (c *CRM) clock(s string) (at time.Time, whole, ok bool) {
	s = strings.Replace(strings.TrimSpace(s), " ", "T", 1)
	if len(s) >= 16 { // a zone behind it was made up: what was said is the clock on the wall
		at, err := time.ParseInLocation("2006-01-02T15:04", s[:16], c.Config.Zone)
		return at, false, err == nil
	}
	at, err := time.ParseInLocation(time.DateOnly, s, c.Config.Zone)
	return at, true, err == nil
}

// agreed enters a meeting somebody told about, or moves one they told has changed. It answers its number.
func (c *CRM) agreed(ctx context.Context, x Company, m Moment, q met, person int64, by string) (int64, error) {
	at, whole, ok := c.clock(q.Start)
	now := time.Now().In(c.Config.Zone)
	if ok && (whole && at.Format(time.DateOnly) < now.Format(time.DateOnly) || !whole && at.Before(now)) {
		return 0, nil // that was the one they come from
	}
	if q.ID != 0 {
		a, err := c.moment(ctx, q.ID)
		if err != nil || a.CompanyID != x.ID || a.Kind != Meeting || a.State == "off" || !q.Off && !ok {
			return 0, nil
		}
		in := movedIn{ID: a.ID, Off: q.Off, Minutes: q.Minutes, Known: true}
		if !q.Off {
			if old := store.Parse(a.At).In(c.Config.Zone); whole && !a.onlyDay() { // another day, the same time
				at = time.Date(at.Year(), at.Month(), at.Day(), old.Hour(), old.Minute(), 0, 0, c.Config.Zone)
			}
			in.Start = op.Time(store.Time(at))
		}
		if a.Booked { // a mail leaves with it at once: that needs a yes
			raw, _ := json.Marshal(in)
			title := words.T{De: "Termin mit " + x.Name + " verschieben", En: "Move the meeting with " + x.Name}
			if q.Off {
				title = words.T{De: "Termin mit " + x.Name + " absagen", En: "Cancel the meeting with " + x.Name}
			}
			_, err := c.Desk.Propose(ctx, desk.Proposal{Op: "changeAppointment", Kind: "changeAppointment", Input: raw, Title: title.Both(), Why: "„" + q.Quote + "“", Ref: ref("moment", a.ID), For: c.whoGoes(ctx, a), Rank: 5})
			return 0, err
		}
		_, err = c.rearrange(ctx, a, in)
		return a.ID, err
	}
	if !ok || q.Off {
		return 0, nil
	}
	s := store.Set{"at": store.Time(at), "end_at": ""}
	if whole {
		s["at"] = at.Format(time.DateOnly) + "T00:00:00.000Z"
	} else if q.Minutes > 0 {
		s["end_at"] = store.Time(at.Add(time.Duration(q.Minutes) * time.Minute))
	}
	put(s, "place", &q.Place)
	with := []int64{}
	if person != 0 {
		with = append(with, person)
	}
	// It may stand here already, from an invitation or because somebody told it before.
	next := at.AddDate(0, 0, 1)
	day := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, c.Config.Zone)
	had, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.kind='meeting' AND m.state='here' AND (m.at BETWEEN ? AND ? OR m.at=?) ORDER BY m.id`, x.ID, store.Time(day), store.Time(time.Date(next.Year(), next.Month(), next.Day(), 0, 0, 0, 0, c.Config.Zone)), at.Format(time.DateOnly)+"T00:00:00.000Z")
	if err != nil {
		return 0, err
	}
	for _, h := range had {
		if h.At == s["at"] || whole || h.onlyDay() {
			if h.onlyDay() && !whole {
				if err := c.DB.Update(ctx, "moment", h.ID, s); err != nil {
					return 0, err
				}
			}
			return h.ID, c.with(ctx, h.ID, with)
		}
	}
	s["company_id"], s["kind"], s["dir"], s["by_sub"] = x.ID, string(Meeting), "both", by
	s["title"] = or(cut(strings.TrimSpace(q.Title), 80), words.T{De: "Termin", En: "Meeting"}.In(c.Lang()))
	id, err := c.DB.Insert(ctx, "moment", s)
	if err != nil {
		return 0, err
	}
	return id, c.with(ctx, id, with)
}

// worksThere is the key of the fact that somebody is gone, which was read and nobody has confirmed yet: nobody writes
// to them any more, and what was said stays.
var worksThere = words.T{De: "Arbeitet dort", En: "Works there"}

// noLonger keeps that somebody has left, and offers to take them out where that can be done.
func (c *CRM) noLonger(ctx context.Context, x Company, p Person, m Moment, file int64, quote string) (int64, error) {
	id, err := c.keepFactIn(ctx, x.ID, p.ID, 0, worksThere.In(c.Lang()), words.T{De: "nicht mehr", En: "no longer"}.In(c.Lang()), quote, m.ID, file, "")
	if err != nil || id == 0 {
		return 0, err
	}
	o := c.R.Get("leaveOut")
	if o == nil || o.In.Properties["personId"] == nil {
		return id, nil
	}
	raw, _ := json.Marshal(map[string]any{"personId": p.ID})
	_, err = c.Desk.Propose(ctx, desk.Proposal{Op: "leaveOut", Kind: "leaveOut", Input: raw, Ref: ref("person", p.ID), For: or(m.By, c.keeper(ctx, x)), Rank: 2,
		Title:   words.T{De: p.Name + " herausnehmen", En: "Take " + p.Name + " out"}.Both(),
		Why:     words.T{De: "„" + quote + "“ Was mit " + p.Name + " besprochen wurde, bleibt.", En: "\"" + quote + "\" What was said with " + p.Name + " stays."}.Both(),
		Without: words.T{De: p.Name + " steht weiter unter den Ansprechpartnern. Schreiben werde ich dorthin nicht mehr.", En: p.Name + " still stands among the people there. I will not write to them any more."}.Both()})
	return id, err
}

// hasLeft says whether somebody no longer works there: a person said so, or it was read.
func (c *CRM) hasLeft(ctx context.Context, person int64) bool {
	n, err := store.One[int](ctx, c.DB, `SELECT (SELECT count(*) FROM person WHERE id=? AND left_on<>'') + (SELECT count(*) FROM fact WHERE person_id=? AND key IN (?,?) AND old=0)`, person, person, worksThere.De, worksThere.En)
	return err == nil && n > 0
}

// took notes what was read out of a moment.
func (c *CRM) took(ctx context.Context, m *Moment, what string, ref int64) error {
	if m == nil || what != "read" && ref == 0 {
		return nil
	}
	_, _, err := c.DB.Exec(ctx, `INSERT INTO x_taken (moment_id, what, ref, at, act) VALUES (?,?,?,?,(SELECT act FROM kit_now)) ON CONFLICT DO UPDATE SET at=excluded.at, act=excluded.act`, m.ID, what, ref, store.Now())
	return err
}

// rests are the readings of these moments alone: when a note is taken back, what it said goes too.
func (c *CRM) rests(ctx context.Context, table string, rows []int64) ([]int64, error) {
	if table != "moment" || len(rows) > 500 { // of a list nothing is read right away
		return nil, nil
	}
	return store.All[int64](ctx, c.DB, `SELECT DISTINCT act FROM x_taken t WHERE moment_id IN (`+those(rows)+`) AND act<>0 AND NOT EXISTS (SELECT 1 FROM x_taken o WHERE o.act=t.act AND o.moment_id NOT IN (`+those(rows)+`)) ORDER BY act`)
}

// Learnt is one thing read out of what somebody told.
type Learnt struct {
	What   string `json:"what" jsonschema:"fact, promise, kept (a promise that is done now), meeting, person (somebody new), left (somebody no longer works there), or of a deal: amount, stage, day"`
	Ref    int64  `json:"ref" jsonschema:"its number, to change it: a fact (setFact), promise (updatePromise), moment (changeAppointment), person (updatePerson) or deal (updateDeal)"`
	Text   string `json:"text"`
	Key    string `json:"key,omitempty" jsonschema:"of a fact: what it is about"`
	At     string `json:"at,omitempty" jsonschema:"the day a promise is due or a deal decided, or when a meeting begins"`
	Off    bool   `json:"off,omitempty" jsonschema:"the meeting is called off"`
	Ours   bool   `json:"ours,omitempty" jsonschema:"we promised it"`
	Who    string `json:"who,omitempty" jsonschema:"the colleague who does it or goes there"`
	Amount *int64 `json:"amount,omitempty" jsonschema:"in cents"`
	Per    Per    `json:"per,omitempty"`
	Stage  Stage  `json:"stage,omitempty"`
	Quote  string `json:"quote,omitempty" jsonschema:"the words it was read from"`
}

// understood is what was read out of a moment, as it stands now.
func (c *CRM) understood(ctx context.Context, moment int64) ([]Learnt, error) {
	type taken struct {
		What string `json:"what"`
		Ref  int64  `json:"ref"`
	}
	// What a later text said about the same deal is no longer this one's.
	rows, err := store.All[taken](ctx, c.DB, `SELECT what, ref FROM x_taken t WHERE moment_id=? AND what<>'read' AND NOT (what IN ('amount','stage','day') AND EXISTS (SELECT 1 FROM x_taken l WHERE l.what=t.what AND l.ref=t.ref AND l.moment_id>t.moment_id))
		ORDER BY CASE what WHEN 'amount' THEN 1 WHEN 'fact' THEN 2 WHEN 'meeting' THEN 3 WHEN 'promise' THEN 4 WHEN 'kept' THEN 5 WHEN 'person' THEN 6 WHEN 'left' THEN 7 ELSE 8 END, ref LIMIT 20`, moment)
	if err != nil {
		return nil, err
	}
	var out []Learnt
	for _, r := range rows {
		l := Learnt{What: r.What, Ref: r.Ref}
		switch r.What {
		case "fact", "left":
			f, err := store.One[Fact](ctx, c.DB, factCols+`WHERE f.id=? AND f.old=0`, r.Ref)
			if err != nil {
				continue // taken back, or somebody knew better
			}
			l.Key, l.Text, l.Quote = f.Key, f.Value, f.Quote
			if r.What == "left" {
				l.Key, l.Text = "", f.Person
			} else if f.Person != "" {
				l.Key = f.Person + ", " + f.Key
			}
		case "promise", "kept":
			p, err := c.promise(ctx, r.Ref)
			if err != nil || p.State == Dropped || r.What == "kept" && p.State != Kept {
				continue
			}
			l.Text, l.At, l.Ours, l.Quote = p.Text, p.Due, p.Ours, p.Quote
			if p.Owner != me(ctx) {
				l.Who = c.somebody(ctx, p.Owner)
			}
		case "meeting":
			m, err := c.moment(ctx, r.Ref)
			if err != nil {
				continue
			}
			l.Text, l.At, l.Off = strings.TrimSuffix(m.Title+", "+m.Place, ", "), m.At, m.State == "off"
			if m.By != me(ctx) {
				l.Who = c.somebody(ctx, m.By)
			}
		case "person":
			p, err := c.person(ctx, r.Ref)
			if err != nil {
				continue
			}
			l.Text = strings.TrimSuffix(p.Name+", "+p.Role, ", ")
		default:
			d, err := c.deal(ctx, r.Ref)
			if err != nil {
				continue
			}
			l.Text = d.Title
			switch r.What {
			case "amount":
				l.Amount, l.Per = d.Amount, d.Per
			case "stage":
				l.Stage = d.Stage
			case "day":
				l.At = d.CloseOn
			}
		}
		out = append(out, l)
	}
	return out, nil
}

// Told is what somebody told lately and what was understood.
type Told struct {
	MomentID   int64    `json:"momentId,omitempty" jsonschema:"where it was kept; absent: they told nothing in the last quarter of an hour"`
	CompanyID  int64    `json:"companyId,omitempty"`
	Company    string   `json:"company,omitempty"`
	Understood []Learnt `json:"understood"`
}

func (c *CRM) telling() {
	op.Add(c.R, op.Op{Name: "getUnderstood", Kind: op.Read, Rare: true, Title: words.T{De: "Nachgesehen, was angekommen ist", En: "Looked at what was understood"},
		About: "What was read out of the last thing this person told, in the last quarter of an hour: facts, promises, meetings, people, the deal. For \"did you get that right?\". For an older entry getMoment has it."},
		func(ctx context.Context, _ none) (Told, error) {
			t := Told{Understood: []Learnt{}}
			ms, err := store.All[Moment](ctx, c.DB, momentCols+`JOIN x_taken t ON t.moment_id=m.id AND t.what='read' WHERE t.at>=? AND m.by_sub=? AND m.kind IN ('call','meeting','note','message') AND m.company_id IS NOT NULL ORDER BY t.at DESC, m.id DESC LIMIT 1`, store.Time(time.Now().Add(-15*time.Minute)), me(ctx))
			if err != nil || len(ms) == 0 {
				return t, err
			}
			t.MomentID, t.CompanyID, t.Company = ms[0].ID, ms[0].CompanyID, ms[0].Company
			l, err := c.understood(ctx, ms[0].ID)
			t.Understood = append(t.Understood, l...)
			return t, err
		})
}

// ourTeam names the colleagues for the model, where there is more than one.
func ourTeam(team []who.Person) string {
	if len(team) < 2 {
		return ""
	}
	names := []string{}
	for _, p := range team {
		names = append(names, p.Name)
	}
	slices.Sort(names)
	return "Colleagues of ours: " + strings.Join(names, ", ") + "\n"
}
