package crm

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// rowsOf finds the rows of a table that are about one of a person's addresses.
func rowsOf[T any](ctx context.Context, c *CRM, p Person, q string) ([]T, error) {
	out := []T{}
	for _, m := range p.Mails {
		more, err := store.All[T](ctx, c.DB, q, strings.ToLower(m))
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

func (c *CRM) forgetting() {
	op.Add(c.R, op.Op{Name: "forgetCompany", Kind: op.Final, Rare: true, Lasting: store.WhyGone, Title: words.T{De: "Firma endgültig gelöscht", En: "Deleted a company for good"}, Does: words.T{De: "Firma endgültig löschen", En: "Delete a company for good"},
		About: "Deletes a company for good, with its people and everything that was said, also from the log. Nothing brings it back. To take something out that does not belong here, use leaveOut: that can be undone."},
		func(ctx context.Context, in one) (Done, error) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return Done{}, err
			}
			return done, c.forgetAll(ctx, x)
		}, op.Card(func(ctx context.Context, in one) (string, string) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			return said(ctx, x.Name+" endgültig löschen", "Delete "+x.Name+" for good"), ref("company", x.ID)
		}), op.May(c.mayForgetCompany))
}

// forgetAll deletes a company for good, with everyone there.
func (c *CRM) forgetAll(ctx context.Context, x Company) error {
	rows, files, err := c.allOf(ctx, x)
	if err != nil {
		return err
	}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.tracesOf(ctx, x); err != nil {
			return err
		}
		if err := c.stayOut(ctx, rows["moment"]); err != nil {
			return err
		}
		return c.erase(ctx, rows, files, ref("company", x.ID))
	})
}

// stayOut keeps that these mails do not belong here. They are still in the mailbox: moved to another folder, or
// our copy of one, they do not bring anybody back.
func (c *CRM) stayOut(ctx context.Context, moments []int64) error {
	for _, id := range moments {
		m, err := store.One[string](ctx, c.DB, `SELECT coalesce(source,'') FROM moment WHERE id=?`, id)
		if err != nil {
			return err
		}
		if err := c.staysOut(ctx, Moment{Source: m}); err != nil {
			return err
		}
	}
	return nil
}

// erase deletes these rows for good, with the files and what stands beside their moments.
func (c *CRM) erase(ctx context.Context, rows map[string][]int64, files []int64, refs ...string) error {
	if err := c.alongside(ctx, rows["moment"]); err != nil {
		return err
	}
	if err := c.DB.Forget(ctx, rows, refs...); err != nil {
		return err
	}
	for _, f := range files {
		if err := c.Files.Forget(ctx, f); err != nil && fault.Of(err).Status != 404 {
			return err
		}
	}
	return nil
}

// allOf is what goes with a company: its rows, and the files nothing else has.
func (c *CRM) allOf(ctx context.Context, x Company) (map[string][]int64, []int64, error) {
	ms, err := store.All[int64](ctx, c.DB, `SELECT id FROM moment WHERE company_id=?`, x.ID)
	if err != nil {
		return nil, nil, err
	}
	rows, files, err := c.gone(ctx, ms)
	if err != nil {
		return nil, nil, err
	}
	for _, t := range []string{"person", "deal", "fact", "promise", "many_to", "alias"} {
		if rows[t], err = store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE company_id=?`, x.ID); err != nil {
			return nil, nil, err
		}
	}
	if rows["address"], err = store.All[int64](ctx, c.DB, `SELECT a.id FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id=?`, x.ID); err != nil {
		return nil, nil, err
	}
	if rows["proposal"], err = store.All[int64](ctx, c.DB, `SELECT id FROM proposal WHERE ref=?1 OR kind IN (?2,?7) AND (instr(why, '(#'||?1||')')>0 OR instr(title||' '||why, ?3)>0)
		OR ref IN (SELECT 'moment/'||id FROM moment WHERE company_id=?4) OR ref IN (SELECT 'deal/'||id FROM deal WHERE company_id=?4) OR kind=?5 AND instr(input, ?6)>0
		OR op=?8 AND EXISTS (SELECT 1 FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id=?4 AND instr(lower(title||input), lower(a.mail))>0)`, ref("company", x.ID), app.Report, x.Name, x.ID, stepEvening, `"companyId":`+fmt.Sprint(x.ID)+`,`, stepForecast, agent.StepThere); err != nil {
		return nil, nil, err
	}
	rows["company"] = []int64{x.ID}
	return rows, files, nil
}

// tracesOf takes a company with its people out of the places beside its entry.
func (c *CRM) tracesOf(ctx context.Context, x Company) error {
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return err
	}
	for _, p := range people {
		if err := c.traces(ctx, p); err != nil {
			return err
		}
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM kit_job WHERE state<>'running' AND key=?`, ref("company", x.ID)); err != nil {
		return err
	}
	for _, k := range c.keysOf(ctx, x) { // should they write again one day, they are new
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_who WHERE key=?`, k); err != nil {
			return err
		}
	}
	return c.dropLists(ctx, store.Now())
}

// traces takes a person out of the places beside their entry: what their address was taken for, mails that
// wait to be sorted, what they left on our page, and companies whose page named them.
func (c *CRM) traces(ctx context.Context, p Person) error {
	if err := c.keepNo(ctx, p.ObjectedAt, p.Mails...); err != nil {
		return err
	}
	for _, m := range p.Mails {
		m = strings.ToLower(m)
		for _, q := range []string{`DELETE FROM x_who WHERE key=?1`, `DELETE FROM judged WHERE key=?1`, `DELETE FROM x_enquiry WHERE lower(mail)=?1`,
			`DELETE FROM x_wait WHERE key=?1 OR lower(json_extract(mail,'$.from.address'))=?1`, `DELETE FROM kit_job WHERE instr(lower(payload),?1)>0`} {
			if _, _, err := c.DB.Exec(ctx, q, m); err != nil {
				return err
			}
		}
	}
	if err := c.letGoHeld(ctx); err != nil {
		return err
	}
	if err := c.unnameMany(ctx, p); err != nil {
		return err
	}
	// What the log says about rows that are long gone, such as an address they had before.
	type row struct {
		Tbl string `db:"tbl"`
		Rid int64  `db:"rid"`
	}
	old, err := rowsOf[row](ctx, c, p, `SELECT DISTINCT tbl, rid FROM kit_change WHERE instr(lower(coalesce(before,'')||coalesce(after,'')),?1)>0`)
	if err != nil {
		return err
	}
	quiet := map[string][]int64{}
	for _, r := range old {
		quiet[r.Tbl] = append(quiet[r.Tbl], r.Rid)
	}
	named, err := rowsOf[int64](ctx, c, p, `SELECT id FROM prospect WHERE lower(mail)=?1`)
	if err != nil {
		return err
	}
	also, err := store.All[int64](ctx, c.DB, `SELECT id FROM prospect WHERE company_id=? AND person=? AND person<>''`, p.CompanyID, p.Name)
	if err != nil {
		return err
	}
	for _, id := range append(named, also...) {
		if err := c.DB.Update(ctx, "prospect", id, store.Set{"person": "", "mail": "", "phone": ""}); err != nil {
			return err
		}
	}
	quiet["prospect"] = append(quiet["prospect"], append(named, also...)...)
	return c.DB.Silence(ctx, quiet)
}

// unname takes a person out of what stays: the heads of mails with others too,
// the steps prepared, and our own words about their company, where N. N. stands
// for them from now on. What others wrote in their own mails stays as it is.
func (c *CRM) unname(ctx context.Context, p Person, going map[string][]int64) error {
	last := p.Name[strings.LastIndexByte(p.Name, ' ')+1:]
	first, _, _ := strings.Cut(p.Name, " ")
	ways := []string{}
	for _, m := range p.Mails {
		ways = append(ways, `(?i:`+regexp.QuoteMeta(m)+`)`)
	}
	if len(last) > 2 {
		word := regexp.QuoteMeta(last)
		if last[0] < 0x80 { // \b knows only plain letters
			word = `\b` + word
		}
		if last[len(last)-1] < 0x80 {
			word += `\b`
		}
		ways = append(ways, `((Herrn?|Frau|Mr\.?|Ms\.?|Mrs\.?|Dr\.|Prof\.)\s+)*(`+regexp.QuoteMeta(first)+`\s+)?`+word)
	}
	if len(ways) == 0 {
		return nil
	}
	them := regexp.MustCompile(strings.Join(ways, "|"))
	names := them.MatchString
	shared, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.id IN (SELECT moment_id FROM moment_person WHERE person_id=?)`, p.ID)
	if err != nil {
		return err
	}
	for _, m := range shared {
		if slices.Contains(going["moment"], m.ID) {
			continue
		}
		is := func(w mail.Who) bool { return contains(p.Mails, strings.ToLower(w.Address)) }
		h := m.Heads
		with := store.Set{}
		if is(h.From) {
			h.From, with["foot"] = mail.Who{}, ""
		}
		h.To, h.Cc = slices.DeleteFunc(slices.Clone(h.To), is), slices.DeleteFunc(slices.Clone(h.Cc), is)
		with["heads"] = js(h)
		if err := c.DB.Update(ctx, "moment", m.ID, with); err != nil {
			return err
		}
	}
	type step struct {
		ID   int64  `json:"id"`
		Text string `json:"text"`
	}
	// What a standing order found can name anyone.
	steps, err := store.All[step](ctx, c.DB, `SELECT id, title||' '||why||' '||without||' '||input||' '||result AS text FROM proposal WHERE ref IN (?,?) OR ref IN (SELECT 'moment/'||id FROM moment WHERE company_id=?) OR ref IN (SELECT 'deal/'||id FROM deal WHERE company_id=?) OR kind IN (?,?,?)`, ref("company", p.CompanyID), ref("person", p.ID), p.CompanyID, p.CompanyID, app.Report, stepEvening, stepForecast)
	if err != nil {
		return err
	}
	for _, s := range steps {
		if !names(s.Text) {
			continue
		}
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM proposal WHERE id=?`, s.ID); err != nil {
			return err
		}
	}
	for table, words := range map[string][]string{"company": {"standing", "mood_why", "about", "came", "came_quote"}, "deal": {"title", "why", "reason", "reason_quote", "terms_quote", "left_why"}, "fact": {"value", "quote"}, "promise": {"text", "quote"}, "moment": {"title", "gist", "text"}} {
		at := "company_id"
		if table == "company" {
			at = "id"
		}
		for _, w := range words {
			q := `SELECT id, ` + w + ` AS text FROM ` + table + ` WHERE ` + at + `=? AND ` + w + `<>''`
			if table == "moment" && w == "text" {
				q += ` AND (source IS NULL OR source LIKE 'list:%' OR source LIKE 'card:%') AND state<>'sent'` // our own notes, not letters
			}
			all, err := store.All[step](ctx, c.DB, q, p.CompanyID)
			if err != nil {
				return err
			}
			for _, r := range all {
				if !names(r.Text) || slices.Contains(going[table], r.ID) {
					continue
				}
				if err := c.DB.Update(ctx, table, r.ID, store.Set{w: them.ReplaceAllString(r.Text, "N. N.")}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// gone is what goes with these moments: their rows, and the files nothing else has.
func (c *CRM) gone(ctx context.Context, moments []int64) (map[string][]int64, []int64, error) {
	rows := map[string][]int64{"moment": moments}
	if len(moments) == 0 {
		return rows, nil, nil
	}
	var err error
	for _, t := range []string{"moment_person", "fact", "promise"} {
		if rows[t], err = store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE moment_id IN (`+those(moments)+`)`); err != nil {
			return nil, nil, err
		}
	}
	// A paper of ours stays, and so does what a mail to others holds too.
	files, err := store.All[int64](ctx, c.DB, `WITH had AS MATERIALIZED (SELECT m.id IN (`+those(moments)+`) AS goes, json_extract(f.value,'$.id') AS file FROM moment m, json_each(m.files) f WHERE m.files LIKE '%"id":%')
		SELECT DISTINCT file FROM had WHERE goes AND file>0 AND file NOT IN (SELECT file FROM had WHERE NOT goes AND file IS NOT NULL) AND file NOT IN (SELECT file_id FROM edition)`)
	return rows, files, err
}

// alongside takes along what stands beside these moments.
func (c *CRM) alongside(ctx context.Context, moments []int64) error {
	if len(moments) == 0 {
		return nil
	}
	in := `(` + those(moments) + `)`
	for _, q := range []string{
		`DELETE FROM x_booked WHERE moment_id IN ` + in,
		`DELETE FROM x_enquiry WHERE id IN (SELECT CAST(substr(source,5) AS INTEGER) FROM moment WHERE source LIKE 'ask:%' AND id IN ` + in + `)`,
		`DELETE FROM x_words WHERE moment_id IN ` + in,
		`DELETE FROM kit_job WHERE state<>'running' AND key IN (SELECT 'moment/'||id FROM moment WHERE id IN ` + in + `)`,
	} {
		if _, _, err := c.DB.Exec(ctx, q); err != nil {
			return err
		}
	}
	// A sentence goes with the mail it stands in: why a deal went as it did, its terms, how they came to us.
	for _, x := range [][2]string{{"deal", "reason"}, {"deal", "terms"}, {"company", "came"}} {
		ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM `+x[0]+` WHERE `+x[1]+`_moment IN `+in)
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			continue
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE `+x[0]+` SET `+x[1]+`_quote='', `+x[1]+`_moment=NULL WHERE id IN (`+those(ids)+`)`); err != nil {
			return err
		}
		if err := c.DB.Silence(ctx, map[string][]int64{x[0]: ids}); err != nil {
			return err
		}
	}
	return nil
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
