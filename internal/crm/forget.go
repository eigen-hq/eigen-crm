package crm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// Export is everything kept about one person, as the law lets them ask for (Art. 15 GDPR).
type Export struct {
	Known   Known       `json:"known"`
	Moments []Moment    `json:"moments" jsonschema:"every mail, call and meeting with them, in full, with what stands in the files"`
	Sorted  []Sorted    `json:"sorted" jsonschema:"what their address was taken for when mail came in"`
	Waiting []Unseen    `json:"waiting" jsonschema:"mails of theirs that nobody has sorted yet"`
	Found   []Found1    `json:"found" jsonschema:"where they stand as the contact of a company that was looked at as a possible customer"`
	Asked   []Left      `json:"asked" jsonschema:"what they left on our page, as long as it is kept there"`
	Many    []theirMany `json:"many" jsonschema:"messages to many they were or were not part of"`
}

// Sorted is what an address was taken for.
type Sorted struct {
	Address string `json:"address"`
	Is      string `json:"is"`
	Why     string `json:"why,omitempty"`
	At      string `json:"at"`
}

// Unseen is a mail that waits to be sorted.
type Unseen struct {
	At   string          `json:"at"`
	Mail json.RawMessage `json:"mail"`
}

// Found1 is a possible customer whose page named them.
type Found1 struct {
	Company string `json:"company"`
	Person  string `json:"person"`
	Phone   string `json:"phone,omitempty"`
	Mail    string `json:"mail,omitempty"`
	URL     string `json:"url,omitempty"`
	At      string `json:"at"`
}

// Left is what somebody left on our page.
type Left struct {
	At    string `json:"at"`
	Name  string `json:"name"`
	Mail  string `json:"mail"`
	Phone string `json:"phone,omitempty"`
	Text  string `json:"text"`
}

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
	op.Add(c.R, op.Op{Name: "exportPerson", Kind: op.Read, Title: words.T{De: "Auskunft über einen Menschen", En: "Everything about a person"},
		About: "Everything kept about one person, in full, for when they ask what we have about them."},
		func(ctx context.Context, in one) (Export, error) {
			k, err := op.Call[Known](ctx, c.R, "getPerson", in)
			if err != nil {
				return Export{}, err
			}
			out := Export{Known: k}
			if out.Moments, err = store.All[Moment](ctx, c.DB, momentCols+`WHERE m.id IN (SELECT moment_id FROM moment_person WHERE person_id=?) ORDER BY m.at`, in.ID); err != nil {
				return out, err
			}
			if err = c.filled(ctx, out.Moments, wordsKept); err != nil {
				return out, err
			}
			if out.Sorted, err = rowsOf[Sorted](ctx, c, k.Person, `SELECT key AS address, is_a AS "is", why, at FROM x_who WHERE key=?1 UNION ALL SELECT key, is_a, '', at FROM judged WHERE key=?1`); err != nil {
				return out, err
			}
			if out.Waiting, err = rowsOf[Unseen](ctx, c, k.Person, `SELECT at, mail FROM x_wait WHERE key=?1 OR lower(json_extract(mail,'$.from.address'))=?1 ORDER BY at`); err != nil {
				return out, err
			}
			if out.Found, err = rowsOf[Found1](ctx, c, k.Person, `SELECT name AS company, person, phone, mail, url, at FROM prospect WHERE lower(mail)=?1`); err != nil {
				return out, err
			}
			if out.Many, err = c.manyOf(ctx, in.ID); err != nil {
				return out, err
			}
			out.Asked, err = rowsOf[Left](ctx, c, k.Person, `SELECT at, name, mail, phone, text FROM x_enquiry WHERE lower(mail)=?1 ORDER BY at`)
			return out, err
		})
	op.Add(c.R, op.Op{Name: "forgetPerson", Kind: op.Final, Lasting: "gone for good", Title: words.T{De: "Mensch endgültig gelöscht", En: "Deleted a person for good"},
		About: "Deletes a person for good, with the mails, calls and meetings that were only with them and what we know about them, also from the log. Someone who stands for themselves goes with their whole entry. For when they ask for it. Nothing brings it back. If they objected to being approached, that still holds should they ever come back: only a hash of the address is kept for it."},
		func(ctx context.Context, in one) (Done, error) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return Done{}, err
			}
			if x, err := c.company(ctx, p.CompanyID); err == nil && (x.Sole || strings.EqualFold(x.Name, p.Name)) {
				if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM person WHERE company_id=?`, x.ID); err != nil {
					return Done{}, err
				} else if n == 1 { // the company is this person
					return done, c.forgetAll(ctx, x)
				}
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
			if rows["many_to"], err = store.All[int64](ctx, c.DB, `SELECT id FROM many_to WHERE person_id=?`, p.ID); err != nil {
				return Done{}, err
			}
			if err := c.dropLists(ctx, store.Now()); err != nil { // they may stand in one
				return Done{}, err
			}
			return done, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if err := c.traces(ctx, p); err != nil {
					return err
				}
				if err := c.unname(ctx, p, rows); err != nil {
					return err
				}
				return c.DB.Forget(ctx, rows, ref("person", p.ID))
			})
		}, op.Card(func(ctx context.Context, in one) (string, string) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			return said(ctx, p.Name+" endgültig löschen", "Delete "+p.Name+" for good"), ref("person", p.ID)
		}), op.May(c.mayForgetPerson))
	op.Add(c.R, op.Op{Name: "forgetCompany", Kind: op.Final, Lasting: "gone for good", Title: words.T{De: "Firma endgültig gelöscht", En: "Deleted a company for good"},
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
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return err
	}
	ms, err := store.All[int64](ctx, c.DB, `SELECT id FROM moment WHERE company_id=?`, x.ID)
	if err != nil {
		return err
	}
	rows, err := c.gone(ctx, ms)
	if err != nil {
		return err
	}
	for _, t := range []string{"person", "deal", "fact", "promise", "many_to"} {
		ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE company_id=?`, x.ID)
		if err != nil {
			return err
		}
		rows[t] = ids
	}
	if rows["address"], err = store.All[int64](ctx, c.DB, `SELECT a.id FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id=?`, x.ID); err != nil {
		return err
	}
	if rows["proposal"], err = store.All[int64](ctx, c.DB, `SELECT id FROM proposal WHERE ref=?1 OR kind IN (?2,?7) AND (instr(why, '(#'||?1||')')>0 OR instr(title||' '||why, ?3)>0)
		OR ref IN (SELECT 'moment/'||id FROM moment WHERE company_id=?4) OR ref IN (SELECT 'deal/'||id FROM deal WHERE company_id=?4) OR kind=?5 AND instr(input, ?6)>0`, ref("company", x.ID), app.Report, x.Name, x.ID, stepEvening, `"companyId":`+fmt.Sprint(x.ID)+`,`, stepForecast); err != nil {
		return err
	}
	if rows["alias"], err = store.All[int64](ctx, c.DB, `SELECT id FROM alias WHERE company_id=?`, x.ID); err != nil {
		return err
	}
	for _, p := range people {
		if err := c.traces(ctx, p); err != nil {
			return err
		}
	}
	jobs := []string{ref("company", x.ID)}
	for _, m := range ms {
		jobs = append(jobs, ref("moment", m))
	}
	for _, k := range jobs {
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM kit_job WHERE state<>'running' AND key=?`, k); err != nil {
			return err
		}
	}
	for _, k := range c.keysOf(ctx, x) { // should they write again one day, they are new
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_who WHERE key=?`, k); err != nil {
			return err
		}
	}
	if err := c.dropLists(ctx, store.Now()); err != nil {
		return err
	}
	rows["company"] = []int64{x.ID}
	return c.DB.Forget(ctx, rows, ref("company", x.ID))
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
func (c *CRM) unname(ctx context.Context, p Person, rows map[string][]int64) error {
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
	quiet := map[string][]int64{}
	shared, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.id IN (SELECT moment_id FROM moment_person WHERE person_id=?)`, p.ID)
	if err != nil {
		return err
	}
	for _, m := range shared {
		if slices.Contains(rows["moment"], m.ID) {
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
		quiet["moment"] = append(quiet["moment"], m.ID)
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
		if names(s.Text) {
			rows["proposal"] = append(rows["proposal"], s.ID)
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
				if !names(r.Text) || slices.Contains(rows[table], r.ID) {
					continue
				}
				if err := c.DB.Update(ctx, table, r.ID, store.Set{w: them.ReplaceAllString(r.Text, "N. N.")}); err != nil {
					return err
				}
				quiet[table] = append(quiet[table], r.ID)
			}
		}
	}
	return c.DB.Silence(ctx, quiet)
}

// gone is what goes when these moments go for good; their files go now.
func (c *CRM) gone(ctx context.Context, moments []int64) (map[string][]int64, error) {
	rows := map[string][]int64{"moment": moments}
	for _, id := range moments {
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_booked WHERE moment_id=?`, id); err != nil {
			return nil, err
		}
		m, err := c.moment(ctx, id)
		if err != nil {
			return nil, err
		}
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_enquiry WHERE id=?`, m.EnquiryID); err != nil {
			return nil, err
		}
		for _, f := range m.Files {
			if f.ID != 0 {
				if err := c.dropFile(ctx, f.ID, moments); err != nil {
					return nil, err
				}
			}
		}
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_words WHERE moment_id=?`, id); err != nil {
			return nil, err
		}
		for _, t := range []string{"moment_person", "fact", "promise"} {
			ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM `+t+` WHERE moment_id=?`, id)
			if err != nil {
				return nil, err
			}
			rows[t] = append(rows[t], ids...)
		}
		for _, x := range [][2]string{{"deal", "reason"}, {"deal", "terms"}, {"company", "came"}} { // a sentence goes with what it stood in
			ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM `+x[0]+` WHERE `+x[1]+`_moment=?`, id)
			if err != nil {
				return nil, err
			}
			if len(ids) == 0 {
				continue
			}
			if _, _, err := c.DB.Exec(ctx, `UPDATE `+x[0]+` SET `+x[1]+`_quote='', `+x[1]+`_moment=NULL WHERE `+x[1]+`_moment=?`, id); err != nil {
				return nil, err
			}
			if err := c.DB.Silence(ctx, map[string][]int64{x[0]: ids}); err != nil {
				return nil, err
			}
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
