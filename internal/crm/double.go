package crm

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/words"
)

// Doubles come by themselves: one mails, another is typed in, a third stands in a list. A rule finds
// who is most likely one and the same and lays down one card at a time, with what speaks for it.
// Whatever a person has decided about two of them is never asked again.

const stepDouble = "double"

// Pair is what a card about a double says beside its question.
type pair struct {
	op       string
	id, gone int64
	title    string
	signs    []words.T
	score    int
}

func (p pair) ref() string {
	return "double/" + p.op + "/" + itoa(int(min(p.id, p.gone))) + "-" + itoa(int(max(p.id, p.gone)))
}

type mergeIn struct {
	ID    int64 `json:"id" jsonschema:"the one that stays"`
	Other int64 `json:"other" jsonschema:"the one that goes into it"`
}

func (c *CRM) doubles() {
	jobs.Handle(c.Jobs, "double", 1, 3, c.double)
	c.Jobs.Daily("doubles", 5, -1, func(ctx context.Context) error { return c.double(ctx, none{}) })
	op.Add(c.R, op.Op{Name: "mergePeople", Kind: op.Write, Rare: true, Title: words.T{De: "Einträge zusammengelegt", En: "Merged two entries"}, Does: words.T{De: "Einträge zusammenlegen", En: "Merge two entries"},
		About: "Two entries for one person become one: addresses, numbers, mails and what we know move over, gaps are filled. If one of them objected to advertising, that stays."},
		func(ctx context.Context, in mergeIn) (Person, error) { return c.mergePeople(ctx, in.ID, in.Other) })
}

// soonDouble looks for the next double in a moment.
func (c *CRM) soonDouble(ctx context.Context) error {
	return c.Jobs.Add(ctx, "double", "double", none{}, time.Now().Add(2*time.Second))
}

// double lays down the clearest pair nobody has decided about, when no other waits.
func (c *CRM) double(ctx context.Context, _ none) error {
	type card struct {
		ID    int64           `json:"id"`
		Op    string          `json:"op"`
		Input json.RawMessage `json:"input" db:"input,json"`
	}
	open, err := store.All[card](ctx, c.DB, `SELECT id, op, input FROM proposal WHERE kind=? AND state IN ('open','later')`, stepDouble)
	if err != nil {
		return err
	}
	waits := false
	for _, o := range open {
		var in mergeIn
		_ = json.Unmarshal(o.Input, &in)
		n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM `+map[bool]string{true: "person", false: "company"}[o.Op == "mergePeople"]+` WHERE id IN (?,?)`, in.ID, in.Other)
		if err != nil {
			return err
		}
		if n == 2 {
			waits = true
			continue
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE id=?`, store.Now(), o.ID); err != nil {
			return err
		}
	}
	if waits {
		return nil
	}
	ps, err := c.pairs(ctx)
	if err != nil || len(ps) == 0 {
		return err
	}
	said, err := store.All[string](ctx, c.DB, `SELECT ref FROM proposal WHERE kind=? AND state<>'gone'`, stepDouble)
	if err != nil {
		return err
	}
	ps = slices.DeleteFunc(ps, func(p pair) bool { return slices.Contains(said, p.ref()) })
	if len(ps) == 0 {
		return nil
	}
	p := ps[0]
	var why []string
	for _, s := range p.signs {
		why = append(why, s.Both())
	}
	raw, _ := json.Marshal(mergeIn{p.id, p.gone})
	without := words.T{De: "Mails und Notizen verteilen sich weiter auf zwei Einträge.", En: "Emails and notes keep ending up in two places."}
	return c.DB.Do(act(ctx, "prepare", "Doppelten Eintrag gefunden", "Found a double entry"), func(ctx context.Context, _ *store.Tx) error {
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE kind=? AND state IN ('open','later')`, stepDouble); err != nil || n > 0 {
			return err // somebody else looked at the same time
		}
		_, err = c.Desk.Propose(ctx, desk.Proposal{Op: p.op, Kind: stepDouble, Input: raw, Ref: p.ref(), Rank: 2, Title: p.title, Why: strings.Join(why, ". ") + ".", Without: without.Both()})
		return err
	})
}

// pairs are all that are most likely the same, the clearest first.
func (c *CRM) pairs(ctx context.Context) (out []pair, err error) {
	es, err := store.All[entry](ctx, c.DB, `SELECT id, name, domain, website, street, zip, city, country, phone, industry, size, vat, about, billing_mail, source, fixed, owner FROM company ORDER BY id`)
	if err != nil {
		return nil, err
	}
	ps, err := store.All[someone](ctx, c.DB, `SELECT id, coalesce(company_id,0) AS company_id, name, role, phone, mobile, lang, consent_at, objected_at, fixed FROM person ORDER BY id`)
	if err != nil {
		return nil, err
	}
	type count struct {
		ID int64 `json:"id"`
		N  int   `json:"n"`
	}
	much := func(q string) (map[int64]int, error) {
		m := map[int64]int{}
		ns, err := store.All[count](ctx, c.DB, q)
		for _, n := range ns {
			m[n.ID] = n.N
		}
		return m, err
	}
	weight, err := much(`SELECT id, 3*(SELECT count(*) FROM deal WHERE company_id=c.id)+(SELECT count(*) FROM moment WHERE company_id=c.id)+(SELECT count(*) FROM fact WHERE company_id=c.id)+(domain<>'') AS n FROM company c`)
	if err != nil {
		return nil, err
	}
	talks, err := much(`SELECT person_id AS id, count(*) AS n FROM moment_person GROUP BY person_id`)
	if err != nil {
		return nil, err
	}
	type addr struct {
		ID   int64  `json:"id"`
		Mail string `json:"mail"`
	}
	as, err := store.All[addr](ctx, c.DB, `SELECT person_id AS id, mail FROM address`)
	if err != nil {
		return nil, err
	}
	mails := map[int64][]string{}
	for _, a := range as {
		mails[a.ID] = append(mails[a.ID], a.Mail)
	}
	staff := map[int64][]*someone{}
	for i := range ps {
		staff[ps[i].Company] = append(staff[ps[i].Company], &ps[i])
	}

	// Only who shares something is compared, so thousands of them take no time.
	groups := map[string][]*entry{}
	for i := range es {
		e := &es[i]
		e.bare, e.people = bare(e.Name), staff[e.ID]
		for _, k := range []string{"n:" + e.bare, "v:" + strings.ReplaceAll(e.VAT, " ", ""), "t:" + dial(e.Phone, e.Country), "d:" + e.Domain, "d:" + host(e.Website)} {
			if len(k) > 4 && !slices.Contains(groups[k], e) && !slices.Contains(socials, strings.TrimPrefix(k, "d:")) {
				groups[k] = append(groups[k], e)
			}
		}
	}
	seen := map[[2]int64]bool{}
	for _, g := range groups {
		if len(g) > 8 { // a chain, or a name everyone has
			continue
		}
		for i, a := range g {
			for _, b := range g[i+1:] {
				if a, b = first2(a, b); seen[[2]int64{a.ID, b.ID}] {
					continue
				}
				seen[[2]int64{a.ID, b.ID}] = true
				if signs, score := alike(a, b); score >= 4 {
					if weight[b.ID] > weight[a.ID] {
						a, b = b, a
					}
					title := words.T{De: a.Name + " steht zweimal hier", En: a.Name + " is here twice"}
					if a.bare != b.bare {
						title = words.T{De: "Sind " + a.Name + " und " + b.Name + " dieselbe Firma?", En: "Are " + a.Name + " and " + b.Name + " the same company?"}
					}
					out = append(out, pair{"mergeCompanies", a.ID, b.ID, title.Both(), signs, score})
				}
			}
		}
	}
	for _, e := range es {
		for i, a := range e.people {
			for _, b := range e.people[i+1:] {
				signs, score := alikePeople(a, b, mails[a.ID], mails[b.ID])
				if score < 4 {
					continue
				}
				x, y := a, b
				if talks[y.ID] > talks[x.ID] || talks[y.ID] == talks[x.ID] && len(nameParts(y.Name)) > len(nameParts(x.Name)) {
					x, y = y, x
				}
				title := words.T{De: x.Name + " steht bei " + e.Name + " zweimal", En: x.Name + " is at " + e.Name + " twice"}
				if x.Name != y.Name {
					title = words.T{De: "Sind " + x.Name + " und " + y.Name + " bei " + e.Name + " derselbe Mensch?", En: "Are " + x.Name + " and " + y.Name + " at " + e.Name + " the same person?"}
				}
				out = append(out, pair{"mergePeople", x.ID, y.ID, title.Both(), signs, score})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b pair) int {
		return cmp.Or(cmp.Compare(b.score, a.score), strings.Compare(a.op, b.op), cmp.Compare(a.id, b.id), cmp.Compare(a.gone, b.gone))
	})
	return out, nil
}

func first2(a, b *entry) (*entry, *entry) {
	if a.ID > b.ID {
		return b, a
	}
	return a, b
}

// alike weighs what speaks for two companies being one, and what against it. Four is enough to ask.
func alike(a, b *entry) (signs []words.T, score int) {
	add := func(n int, de, en string) { signs, score = append(signs, words.T{De: de, En: en}), score+n }
	both := func(x, y string) bool { return x != "" && y != "" }
	va, vb := strings.ReplaceAll(a.VAT, " ", ""), strings.ReplaceAll(b.VAT, " ", "")
	if both(va, vb) {
		if va != vb {
			return nil, 0
		}
		add(5, "Dieselbe USt-IdNr.", "The same VAT id")
	}
	if both(a.Country, b.Country) && a.Country != b.Country {
		return nil, 0
	}
	sa, sb := or(host(a.Website), a.Domain), or(host(b.Website), b.Domain)
	if both(sa, sb) && !slices.Contains(socials, sa) {
		if sa == sb || sa == b.Domain || sb == a.Domain {
			add(4, "Dieselbe Webseite, "+sa, "The same website, "+sa)
		} else {
			score -= 2
		}
	}
	switch {
	case a.bare != b.bare:
		if !related(a.Name, b.Name) {
			score -= 3
		}
	case table.Fold(a.Name) == table.Fold(b.Name):
		add(3, "Derselbe Name", "The same name")
	default:
		add(3, "Derselbe Name, nur anders geschrieben: "+a.Name+" und "+b.Name, "The same name, only written another way: "+a.Name+" and "+b.Name)
	}
	if ta := dial(a.Phone, a.Country); both(ta, dial(b.Phone, b.Country)) && ta == dial(b.Phone, b.Country) {
		add(3, "Dieselbe Telefonnummer, "+a.Phone, "The same phone number, "+a.Phone)
	}
	switch {
	case both(a.City, b.City) && !near("", a.City, "", b.City), both(a.Zip, b.Zip) && a.Zip != b.Zip:
		score -= 3 // two branches are two
	case both(a.Street, b.Street) && house(a.Street) == house(b.Street) && both(a.City+a.Zip, b.City+b.Zip):
		add(3, "Dieselbe Adresse, "+a.Street, "The same address, "+a.Street)
	case both(a.City, b.City):
		add(1, "Beide in "+a.City, "Both in "+a.City)
	case a.bare == b.bare && len(a.bare) > 6 && (a.City+a.Street+a.Phone == "" || b.City+b.Street+b.Phone == ""):
		score++ // one of them has nothing that could speak against it
	}
	for _, p := range a.people {
		if x := nameParts(p.Name); len(x) > 1 && slices.ContainsFunc(b.people, func(q *someone) bool { return slices.Equal(nameParts(q.Name), x) }) {
			add(2, p.Name+" steht bei beiden", p.Name+" is at both")
			break
		}
	}
	return signs, score
}

// house is a street and its number, however it is written.
func house(s string) string {
	f := table.Fold(s)
	return strings.ReplaceAll(f, "strasse", "str")
}

func alikePeople(a, b *someone, ma, mb []string) (signs []words.T, score int) {
	x, y := nameParts(a.Name), nameParts(b.Name)
	if !sameHuman(a.Name, b.Name) {
		return nil, 0
	}
	add := func(n int, de, en string) { signs, score = append(signs, words.T{De: de, En: en}), score+n }
	if len(x) > 1 && slices.Equal(x, y) {
		add(4, "Derselbe Name", "The same name")
	} else {
		add(1, "Beide Namen können denselben Menschen meinen", "Both names can mean the same person")
	}
	for _, p := range []string{a.Phone, a.Mobile} {
		if d := dial(p, ""); d != "" && (d == dial(b.Phone, "") || d == dial(b.Mobile, "")) {
			add(3, "Dieselbe Nummer, "+p, "The same number, "+p)
			break
		}
	}
	for _, m := range ma {
		l, _, _ := strings.Cut(m, "@")
		if slices.ContainsFunc(mb, func(n string) bool { return strings.HasPrefix(n, l+"@") }) && len(l) > 3 {
			add(3, "Dieselbe Mailadresse, nur bei einem anderen Anbieter", "The same mail address, only with another provider")
			break
		}
	}
	return signs, score
}

func (c *CRM) mergePeople(ctx context.Context, keep, gone int64) (Person, error) {
	a, err := c.person(ctx, keep)
	if err != nil {
		return a, err
	}
	b, err := c.person(ctx, gone)
	if err != nil {
		return a, err
	}
	if a.ID == b.ID {
		return a, fault.Bad("Das ist zweimal derselbe Eintrag. | | Such den anderen heraus.", "That is the same entry twice. | | Pick the other one.")
	}
	store.Note(ctx, ref("company", a.CompanyID), a.Name)
	err = c.DB.Do(ctx, func(ctx context.Context, tx *store.Tx) error {
		for _, q := range []string{
			`UPDATE address SET person_id=?1 WHERE person_id=?2`,
			`UPDATE many_to SET person_id=?1 WHERE person_id=?2`,
			`UPDATE moment_person SET person_id=?1 WHERE person_id=?2 AND moment_id NOT IN (SELECT moment_id FROM moment_person WHERE person_id=?1)`,
			`UPDATE fact SET person_id=?1 WHERE person_id=?2`,
			`UPDATE promise SET person_id=?1 WHERE person_id=?2`,
		} {
			if _, err := tx.ExecContext(ctx, q, a.ID, b.ID); err != nil {
				return err
			}
		}
		if err := c.DB.Delete(ctx, "person", b.ID); err != nil {
			return err
		}
		fill := store.Set{}
		for col, v := range map[string][2]string{"role": {a.Role, b.Role}, "phone": {a.Phone, b.Phone}, "mobile": {a.Mobile, b.Mobile}, "about": {a.About, b.About}, "lang": {a.Lang, b.Lang}} {
			if v[0] == "" && v[1] != "" {
				fill[col] = v[1]
			}
		}
		if len(nameParts(b.Name)) > len(nameParts(a.Name)) {
			fill["name"] = b.Name
		}
		// A no holds for the person, whichever of the two it was written down with.
		switch {
		case a.ObjectedAt == "" && b.ObjectedAt != "":
			fill["objected_at"], fill["consent_at"], fill["consent_how"] = b.ObjectedAt, "", b.ConsentHow
		case a.ObjectedAt == "" && a.ConsentAt == "" && b.ConsentAt != "":
			fill["consent_at"], fill["consent_how"] = b.ConsentAt, b.ConsentHow
		}
		if a.Left == "" && b.Left != "" {
			fill["left_on"] = b.Left
		}
		if len(fill) == 0 {
			return nil
		}
		return c.DB.Update(ctx, "person", a.ID, fill)
	})
	if err != nil {
		return a, err
	}
	return c.person(ctx, a.ID)
}

// joined puts people together who stand at a company twice since two became one.
func (c *CRM) joined(ctx context.Context, company int64) error {
	ps, err := c.peopleOf(ctx, company)
	if err != nil {
		return err
	}
	for i, a := range ps {
		for _, b := range ps[:i] {
			if x := nameParts(a.Name); len(x) > 1 && slices.Equal(x, nameParts(b.Name)) {
				if _, err := c.mergePeople(ctx, b.ID, a.ID); err != nil {
					return err
				}
				break
			}
		}
	}
	return nil
}
