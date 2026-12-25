package crm

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// How a meeting went is told right after it: in a hall, a cellar, a car park. So it may wait for a
// network, and with it what was spoken, which nobody can write down before it is here.

func (c *CRM) afterwards() {
	type meets struct {
		MomentID   int64   `json:"momentId" jsonschema:"the meeting's number"`
		Said       string  `json:"said,omitempty" jsonschema:"how it went, whole, as they told it: facts, promises and the next step are read from it"`
		Off        bool    `json:"off,omitempty" jsonschema:"it did not take place: a new date is prepared"`
		Recordings []int64 `json:"recordings,omitempty" jsonschema:"recordings of it, by file number: they are written down after this"`
	}
	op.Add(c.R, op.Op{Name: "logMeetings", Kind: op.Write, Rare: true, Later: true, Title: words.T{De: "Vom Termin erzählt", En: "Told about a meeting"}, Does: words.T{De: "Vom Termin erzählen", En: "Tell about a meeting"},
		About: "Keeps how meetings that are over went, one entry for each, and settles the question about them. For \"it went well at Harms, they take 20 kg\"."},
		func(ctx context.Context, in struct {
			Meetings []meets `json:"meetings"`
		}) (Moments, error) {
			var out Moments
			told := map[int64]Meets{}
			for _, x := range in.Meetings {
				m, err := c.moment(ctx, x.MomentID)
				if err != nil {
					return out, err
				}
				if m.Kind != Meeting || store.Parse(m.At).After(op.At(ctx)) {
					return out, fault.Bad("Dieser Termin war noch nicht. | | Verschieb ihn, sag ihn ab, oder erzähl danach, wie es war.", "This meeting has not been yet. | | Move it, call it off, or tell afterwards how it went.").Then("updateMoment")
				}
				told[m.ID] = Meets{CompanyID: m.CompanyID, Company: m.Company, MomentID: m.ID, At: m.At, Said: strings.TrimSpace(x.Said), Off: x.Off, Recordings: x.Recordings}
			}
			err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				var all []Meets
				for _, x := range in.Meetings {
					all = append(all, told[x.MomentID])
				}
				if err := c.keepTold(ctx, all); err != nil {
					return err
				}
				return c.answered(ctx, told)
			})
			for _, x := range in.Meetings {
				if err == nil {
					var m Moment
					m, err = c.moment(ctx, x.MomentID)
					out.Moments = append(out.Moments, m)
				}
			}
			return out, err
		})
	jobs.Handle(c.Jobs, "writeDown", 2, 5, c.writtenDown)
}

// answered takes the question after these meetings off the desk. The one of the evening goes once all its meetings are told.
func (c *CRM) answered(ctx context.Context, told map[int64]Meets) error {
	ps, err := store.All[desk.Proposal](ctx, c.DB, `SELECT id, kind, input FROM proposal WHERE state IN ('open','later') AND kind IN (?,?)`, stepAfter, stepEvening)
	if err != nil {
		return err
	}
	for _, p := range ps {
		var one Meets
		var day struct {
			Meets []Meets `json:"meets"`
		}
		if err := json.Unmarshal(p.Input, &one); err != nil {
			return err
		}
		if err := json.Unmarshal(p.Input, &day); err != nil {
			return err
		}
		set := store.Set{"state": "done", "until": "", "decided_by": me(ctx), "decided_at": store.Now()}
		if p.Kind == stepAfter {
			t, ok := told[one.MomentID]
			if !ok {
				continue
			}
			set["input"] = js(t)
		} else {
			rest := slices.DeleteFunc(slices.Clone(day.Meets), func(m Meets) bool { _, ok := told[m.MomentID]; return ok })
			switch {
			case len(rest) == len(day.Meets):
				continue
			case len(rest) > 0:
				set = store.Set{"input": js(map[string]any{"meets": rest})}
			default:
				for i, m := range day.Meets {
					day.Meets[i] = told[m.MomentID]
				}
				set["input"] = js(map[string]any{"meets": day.Meets})
			}
		}
		if err := c.DB.Update(ctx, "proposal", p.ID, set); err != nil {
			return err
		}
	}
	return nil
}

type taped struct {
	Moment int64   `json:"moment"`
	Files  []int64 `json:"files"`
	Sub    string  `json:"sub"`
	Lang   string  `json:"lang"`
	At     string  `json:"at"`
}

func (c *CRM) writeDown(ctx context.Context, moment int64, files []int64) error {
	if len(files) == 0 {
		return nil
	}
	return c.Jobs.Add(ctx, "writeDown", ref("moment", moment), taped{moment, files, me(ctx), who.From(ctx).Lang, store.Now()}, time.Time{})
}

// writtenDown puts what was spoken with its meeting or call, as the person who said it. The recording is
// not kept, unless nobody can make words of it: then it stays there to be heard.
func (c *CRM) writtenDown(ctx context.Context, in taped) error {
	m, err := c.moment(ctx, in.Moment)
	if err != nil {
		return nil // taken out meanwhile
	}
	teller, err := c.Auth.Active(ctx, in.Sub)
	if err != nil {
		return err
	}
	teller.Via, teller.Lang = who.Page, in.Lang
	ctx = who.With(ctx, teller)
	var said []string
	var gone, stay []int64
	for _, id := range in.Files {
		text, err := c.Hear(ctx, id)
		var f *fault.Fault
		switch {
		case err == nil:
			said, gone = append(said, text), append(gone, id)
		case errors.As(err, &f) && (f.Wait == 0 || time.Since(store.Parse(in.At)) > 24*time.Hour):
			c.Log.Warn("a recording nobody can write down", "moment", m.ID, "error", err)
			stay = append(stay, id)
		default:
			return err
		}
	}
	files, err := c.attached(ctx, stay)
	if err != nil {
		return err
	}
	set := store.Set{"text": strings.TrimSpace(m.Text + "\n\n" + strings.Join(said, "\n"))}
	if len(files) > 0 {
		set["files"] = js(append(m.Files, files...))
	}
	err = c.DB.Do(act(ctx, "writeDown", "Aufnahme aufgeschrieben", "Wrote down a recording"), func(ctx context.Context, _ *store.Tx) error {
		store.Note(ctx, ref("company", m.CompanyID), m.Company)
		if err := c.DB.Update(ctx, "moment", m.ID, set); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_read WHERE moment_id=?`, m.ID); err != nil {
			return err
		}
		c.now(ctx, m.CompanyID)
		return nil
	})
	if err != nil {
		return err
	}
	for _, id := range gone {
		if err := c.Files.Forget(ctx, id); err != nil {
			c.Log.Warn("a recording that stays", "file", id, "error", err)
		}
	}
	return nil
}
