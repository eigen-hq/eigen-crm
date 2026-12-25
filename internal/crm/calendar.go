package crm

import (
	"context"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/store"
)

// agenda is what a person has in their days with customers, for their own calendar: the meetings that
// are theirs or everyone's, and what we promised, on the day it is due. What was said stays here:
// the calendar may be with a provider anywhere.
func agenda(ctx context.Context, k *app.Kit) ([]app.Entry, error) {
	var out []app.Entry
	ms, err := store.All[Moment](ctx, k.DB, momentCols+`WHERE m.kind='meeting' AND m.state<>'off' AND m.by_sub IN ('',?) AND m.at>=? ORDER BY m.at DESC LIMIT 1000`, me(ctx), ago(90))
	if err != nil {
		return nil, err
	}
	for _, m := range ms {
		e := app.Entry{UID: ref("moment", m.ID), Ref: ref("moment", m.ID), Title: or(m.Title, said(ctx, "Termin", "Meeting")), Start: m.At, End: m.EndAt, Place: m.Place, Busy: true}
		if m.Company != "" {
			e.Title = m.Company + ": " + e.Title
		}
		if day, only := strings.CutSuffix(m.At, "T00:00:00.000Z"); only && e.End == "" { // told with its day alone
			e.Start = day
		} else if e.End == "" { // nobody said how long: an hour is the usual
			e.End = store.Time(store.Parse(m.At).Add(time.Hour))
		}
		out = append(out, e)
	}
	ps, err := store.All[Promise](ctx, k.DB, promiseCols+`WHERE p.state='open' AND p.ours AND p.due<>'' AND p.owner IN ('',?) ORDER BY p.due DESC LIMIT 1000`, me(ctx))
	for _, p := range ps {
		out = append(out, app.Entry{UID: ref("promise", p.ID), Ref: ref("company", p.CompanyID), Start: p.Due[:min(len(p.Due), len(time.DateOnly))],
			Title: said(ctx, "Zugesagt an ", "Promised to ") + p.Company + ": " + p.Text})
	}
	return out, err
}
