package crm

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// Export is everything kept about one person, as the law lets them ask for (Art. 15 GDPR).
type Export struct {
	Known   Known    `json:"known"`
	Moments []Moment `json:"moments" jsonschema:"every mail, call and meeting with them, in full"`
}

func (c *CRM) forgetting() {
	op.Add(c.R, op.Op{Name: "exportPerson", Kind: op.Read, Title: words.T{De: "Auskunft über einen Menschen", En: "Everything about a person"},
		About: "Everything kept about one person, in full, for when they ask what we have about them."},
		func(ctx context.Context, in one) (Export, error) {
			k, err := op.Call[Known](ctx, c.R, "getPerson", in)
			if err != nil {
				return Export{}, err
			}
			ms, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.id IN (SELECT moment_id FROM moment_person WHERE person_id=?) ORDER BY m.at`, in.ID)
			return Export{k, ms}, err
		})
	op.Add(c.R, op.Op{Name: "forgetPerson", Kind: op.Final, Lasting: "gone for good", Title: words.T{De: "Mensch endgültig gelöscht", En: "Deleted a person for good"},
		About: "Deletes a person for good, with the mails, calls and meetings that were only with them and what we know about them, also from the log. For when they ask for it. Nothing brings it back."},
		func(ctx context.Context, in one) (Done, error) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return Done{}, err
			}
			// Moments with others too stay, without this person's name on them.
			only, err := store.All[int64](ctx, c.DB, `SELECT moment_id FROM moment_person WHERE person_id=?1 AND moment_id NOT IN (SELECT moment_id FROM moment_person WHERE person_id<>?1)`, p.ID)
			if err != nil {
				return Done{}, err
			}
			rows, err := c.gone(ctx, only)
			if err != nil {
				return Done{}, err
			}
			facts, err := store.All[int64](ctx, c.DB, `SELECT id FROM fact WHERE person_id=?`, p.ID)
			if err != nil {
				return Done{}, err
			}
			mails, err := store.All[int64](ctx, c.DB, `SELECT id FROM address WHERE person_id=?`, p.ID)
			if err != nil {
				return Done{}, err
			}
			rows["fact"], rows["address"], rows["person"] = append(rows["fact"], facts...), mails, []int64{p.ID}
			return done, c.DB.Forget(ctx, rows, ref("person", p.ID))
		}, op.Card(func(ctx context.Context, in one) (string, string) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			return said(ctx, p.Name+" endgültig löschen", "Delete "+p.Name+" for good"), ref("person", p.ID)
		}))
	op.Add(c.R, op.Op{Name: "forgetCompany", Kind: op.Final, Lasting: "gone for good", Title: words.T{De: "Firma endgültig gelöscht", En: "Deleted a company for good"},
		About: "Deletes a company for good, with its people and everything that was said, also from the log. Nothing brings it back. To take something out that does not belong here, use leaveOut: that can be undone."},
		func(ctx context.Context, in one) (Done, error) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return Done{}, err
			}
			ms, err := store.All[int64](ctx, c.DB, `SELECT id FROM moment WHERE company_id=?`, x.ID)
			if err != nil {
				return Done{}, err
			}
			rows, err := c.gone(ctx, ms)
			if err != nil {
				return Done{}, err
			}
			for _, t := range []string{"person", "deal", "fact", "promise"} {
				ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE company_id=?`, x.ID)
				if err != nil {
					return Done{}, err
				}
				rows[t] = ids
			}
			if rows["address"], err = store.All[int64](ctx, c.DB, `SELECT a.id FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id=?`, x.ID); err != nil {
				return Done{}, err
			}
			if rows["proposal"], err = store.All[int64](ctx, c.DB, `SELECT id FROM proposal WHERE ref=?`, ref("company", x.ID)); err != nil {
				return Done{}, err
			}
			if rows["alias"], err = store.All[int64](ctx, c.DB, `SELECT id FROM alias WHERE company_id=?`, x.ID); err != nil {
				return Done{}, err
			}
			for _, k := range c.keysOf(ctx, x) { // should they write again one day, they are new
				if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_who WHERE key=?`, k); err != nil {
					return Done{}, err
				}
			}
			rows["company"] = []int64{x.ID}
			return done, c.DB.Forget(ctx, rows, ref("company", x.ID))
		}, op.Card(func(ctx context.Context, in one) (string, string) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			return said(ctx, x.Name+" endgültig löschen", "Delete "+x.Name+" for good"), ref("company", x.ID)
		}))
}

// gone is what goes when these moments go for good; their files go now.
func (c *CRM) gone(ctx context.Context, moments []int64) (map[string][]int64, error) {
	rows := map[string][]int64{"moment": moments}
	for _, id := range moments {
		m, err := c.moment(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, f := range m.Files {
			if f.ID != 0 {
				if err := c.Files.Forget(ctx, f.ID); err != nil {
					return nil, err
				}
			}
		}
		for _, t := range []string{"moment_person", "fact", "promise"} {
			ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE moment_id=?`, id)
			if err != nil {
				return nil, err
			}
			rows[t] = append(rows[t], ids...)
		}
	}
	return rows, nil
}

// sharing keeps the company's Knowledge up to date, so every agent of the
// cell finds what is said with customers. Whoever may open the CRM may read it.
func (c *CRM) sharing() {
	if c.Demo {
		return
	}
	c.Jobs.Every("knowledge", 15*time.Minute, func(ctx context.Context) error {
		type version struct {
			ID int64  `json:"id"`
			V  string `json:"v"`
		}
		vs, err := store.All[version](ctx, c.DB, `SELECT c.id, c.standing_at||'/'||coalesce((SELECT max(id) FROM moment WHERE company_id=c.id),0)||'/'||coalesce((SELECT max(id) FROM fact WHERE company_id=c.id),0)||'/'||coalesce((SELECT group_concat(stage) FROM deal WHERE company_id=c.id),'') AS v FROM company c`)
		if err != nil {
			return err
		}
		all := map[string]string{}
		for _, v := range vs {
			all[ref("company", v.ID)] = v.V
		}
		err = c.Cell.Teach(ctx, all, func(ctx context.Context, id string) (cell.Doc, error) {
			x, err := c.company(ctx, number(id, "company/"))
			if err != nil {
				return cell.Doc{}, err
			}
			body, err := c.situation(ctx, x, 0)
			return cell.Doc{Kind: "company", Title: x.Name, Body: body, URL: strings.TrimSuffix(c.Config.URL, "/") + "/companies/" + fmt.Sprint(x.ID)}, err
		})
		if errors.Is(err, cell.ErrOff) {
			return nil
		}
		return err
	})
}
