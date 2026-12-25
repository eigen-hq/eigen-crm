package crm

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Company is one we do business with, or would like to. A freelancer or a
// private customer is one too, with Sole set.
type Company struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Domain      string `json:"domain,omitempty" jsonschema:"what follows the @ in their addresses"`
	Website     string `json:"website,omitempty"`
	About       string `json:"about,omitempty" jsonschema:"what they do, in one sentence"`
	Industry    string `json:"industry,omitempty"`
	Size        string `json:"size,omitempty" jsonschema:"how many people work there, as said"`
	Street      string `json:"street,omitempty"`
	Zip         string `json:"zip,omitempty"`
	City        string `json:"city,omitempty"`
	Country     string `json:"country,omitempty" jsonschema:"two letters, such as DE"`
	Phone       string `json:"phone,omitempty"`
	VAT         string `json:"vat,omitempty" jsonschema:"VAT id"`
	BillingMail string `json:"billingMail,omitempty" db:"billing_mail" jsonschema:"where invoices go"`
	Sole        bool   `json:"sole,omitempty" jsonschema:"one person, not a company: a freelancer, a sole trader, a private customer"`
	Owner       string `json:"owner,omitempty" jsonschema:"which colleague looks after them (sub from listPeople)"`
	Standing    string `json:"standing,omitempty" jsonschema:"where things stand, in two or three sentences"`
	StandingAt  string `json:"standingAt,omitempty" db:"standing_at"`
	Mood        string `json:"mood,omitempty" jsonschema:"how they feel about us: good, fine, unsure or upset"`
	MoodWhy     string `json:"moodWhy,omitempty" db:"mood_why"`
	Came        string `json:"came,omitempty" jsonschema:"how they came to us, such as: recommended, fair, website"`
	CameQuote   string `json:"cameQuote,omitempty" db:"came_quote" jsonschema:"the sentence that says so"`
	Source      string `json:"source,omitempty" jsonschema:"how the entry got in here: mail, search, website or a list by its name"`
	At          string `json:"at"`

	Stage  Stage  `json:"stage,omitempty" db:"stage" jsonschema:"won: a customer, something they bought runs now. Else of their most important deal; empty: none"`
	Amount *int64 `json:"amount,omitempty" db:"amount" jsonschema:"for a customer what they pay in all, else of that deal; in cents"`
	Per    Per    `json:"per,omitempty" db:"per"`
	// A customer who may buy more stays a customer.
	Beside  Stage  `json:"beside,omitempty" db:"beside" jsonschema:"a customer's further deal under way: its stage"`
	Left    string `json:"left,omitempty" db:"left_on" jsonschema:"they were a customer until this day"`
	LastAt  string `json:"lastAt,omitempty" db:"last_at" jsonschema:"the last contact"`
	LastDir string `json:"lastDir,omitempty" db:"last_dir" jsonschema:"who spoke last: them, us or both"`
	// Warmth says how alive the contact is.
	Warmth string `json:"warmth,omitempty" db:"-" jsonschema:"warm, fine, cooling or cold, by the last contact"`
}

const companyCols = `SELECT c.id, c.name, c.domain, c.website, c.about, c.industry, c.size, c.street, c.zip, c.city, c.country, c.phone, c.vat, c.billing_mail, c.sole, c.owner,
  c.standing, c.standing_at, c.mood, c.mood_why, c.source, c.came, c.came_quote, c.at,
  coalesce(d.stage,'') AS stage, CASE WHEN d.stage='won' THEN (SELECT amount FROM customer WHERE company_id=c.id) ELSE d.amount END AS amount,
  coalesce(CASE WHEN d.stage='won' THEN (SELECT per FROM customer WHERE company_id=c.id) ELSE d.per END,'') AS per,
  CASE WHEN d.stage='won' THEN coalesce((SELECT stage FROM deal WHERE company_id=c.id AND stage NOT IN ('won','lost') ORDER BY coalesce(amount,0) DESC, id DESC LIMIT 1),'') ELSE '' END AS beside,
  CASE WHEN d.stage='won' THEN '' ELSE coalesce((SELECT max(runs_until) FROM deal WHERE company_id=c.id AND stage='won'),'') END AS left_on,
  coalesce(l.at,'') AS last_at, coalesce(l.dir,'') AS last_dir
  FROM company c
  LEFT JOIN deal d ON d.id = (SELECT id FROM deal WHERE company_id=c.id AND (stage<>'won' OR id IN (SELECT id FROM running WHERE company_id=c.id)) ORDER BY CASE stage WHEN 'won' THEN 0 WHEN 'lost' THEN 2 ELSE 1 END, coalesce(amount,0) DESC, id DESC LIMIT 1)
  LEFT JOIN moment l ON l.id = (SELECT id FROM moment WHERE company_id=c.id AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at<=strftime('%Y-%m-%dT%H:%M:%fZ','now') ORDER BY at DESC LIMIT 1) `

// warmth is how alive a contact is, by a rule: customers may be quiet longer.
func warmth(last string, stage Stage) string {
	t := store.Parse(last)
	if t.IsZero() {
		return ""
	}
	days := time.Since(t).Hours() / 24
	if stage == Won {
		days /= 3
	}
	switch {
	case days <= 10:
		return "warm"
	case days <= 25:
		return "fine"
	case days <= 60:
		return "cooling"
	}
	return "cold"
}

func (c *CRM) company(ctx context.Context, id int64) (Company, error) {
	x, err := store.One[Company](ctx, c.DB, companyCols+`WHERE c.id=?`, id)
	if errors.Is(err, store.ErrNone) {
		return x, fault.Missing("Diese Firma", "This company")
	}
	x.Warmth = warmth(x.LastAt, x.Stage)
	return x, err
}

// domain is the part of an address that names a company; empty at a mail provider.
func domain(mail string) string {
	_, d, ok := strings.Cut(strings.ToLower(strings.TrimSpace(mail)), "@")
	if !ok || site.Shared(d) {
		return ""
	}
	if r, err := publicsuffix.EffectiveTLDPlusOne(d); err == nil {
		return r // mail.example.com is example.com
	}
	return d
}

// host is the domain of a website as people type it.
func host(address string) string {
	address = strings.TrimSpace(strings.ToLower(address))
	if address == "" {
		return ""
	}
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return domain("x@" + u.Hostname())
}

type companyIn struct {
	Name        *string `json:"name,omitempty"`
	Website     *string `json:"website,omitempty"`
	Domain      *string `json:"domain,omitempty" jsonschema:"what follows the @ in their addresses; taken from the website when left out"`
	About       *string `json:"about,omitempty" jsonschema:"what they do, in one sentence"`
	Industry    *string `json:"industry,omitempty"`
	Size        *string `json:"size,omitempty"`
	Street      *string `json:"street,omitempty"`
	Zip         *string `json:"zip,omitempty"`
	City        *string `json:"city,omitempty"`
	Country     *string `json:"country,omitempty" jsonschema:"two letters, such as DE"`
	Phone       *string `json:"phone,omitempty"`
	VAT         *string `json:"vat,omitempty" jsonschema:"VAT id"`
	BillingMail *string `json:"billingMail,omitempty" jsonschema:"where invoices go"`
	Sole        *bool   `json:"sole,omitempty" jsonschema:"one person, not a company: a freelancer, a sole trader, a private customer"`
	Owner       *string `json:"owner,omitempty" jsonschema:"which colleague looks after them (sub from listPeople)"`
	Came        *string `json:"came,omitempty" jsonschema:"how they came to us, in one or two words other customers share, such as: fair, recommended, website"`
}

func (in companyIn) set() store.Set {
	s := store.Set{}
	if in.Website != nil && in.Domain == nil {
		if d := host(*in.Website); d != "" {
			in.Domain = &d
		}
	}
	if in.Country != nil {
		u := strings.ToUpper(strings.TrimSpace(*in.Country))
		in.Country = &u
	}
	for col, v := range map[string]*string{"name": in.Name, "website": in.Website, "domain": in.Domain, "about": in.About, "industry": in.Industry, "size": in.Size, "street": in.Street, "zip": in.Zip,
		"city": in.City, "country": in.Country, "phone": in.Phone, "vat": in.VAT, "billing_mail": in.BillingMail, "owner": in.Owner, "came": in.Came} {
		put(s, col, text(v))
	}
	put(s, "sole", in.Sole)
	return s
}

type findIn struct {
	Q     string `json:"q,omitempty" jsonschema:"part of a name, domain, city, or of a person's name or address there, or a phone number in any writing; empty: all, the latest contact first"`
	Stage Stage  `json:"stage,omitempty" jsonschema:"only those whose deal is at this stage"`
	Only  Only   `json:"only,omitempty" jsonschema:"only these; empty: all"`
	Owner string `json:"owner,omitempty" jsonschema:"only those this colleague looks after (sub from listPeople, or me); nobody: those without anyone"`
	Limit int    `json:"limit,omitempty" jsonschema:"at most this many, 50 when left out"`
}

// Companies is a list of them.
type Companies struct {
	Companies []Company `json:"companies"`
	Total     int       `json:"total" jsonschema:"how many there are, also beyond this list"`
	Near      bool      `json:"near,omitempty" jsonschema:"you looked for a phone number and nobody has it, but it is an extension of these offices"`
	Said      []Place   `json:"said,omitempty" jsonschema:"other companies, where the words were said or stand in a file they sent"`
}

// Place is where words stand in what was said with a company.
type Place struct {
	CompanyID int64  `json:"companyId"`
	Company   string `json:"company"`
	MomentID  int64  `json:"momentId"`
	At        string `json:"at"`
	Text      string `json:"text" jsonschema:"the words around them; a file's name stands before them when it is one"`
}

type companyID struct {
	ID     int64  `json:"id,omitempty" jsonschema:"the company's number: 12 for company/12"`
	Domain string `json:"domain,omitempty" jsonschema:"or its domain, or a mail address or website there"`
}

type companyUpdate struct {
	ID int64 `json:"id" jsonschema:"the company's number"`
	companyIn
}

func (c *CRM) find(ctx context.Context, in findIn) (Companies, error) {
	if in.Limit <= 0 || in.Limit > most {
		in.Limit = 50
	}
	if in.Owner == "me" {
		in.Owner = me(ctx)
	}
	like := "%" + strings.NewReplacer("%", "", "_", "").Replace(strings.TrimSpace(in.Q)) + "%"
	where := `WHERE (?1='%%' OR c.name LIKE ?1 OR c.domain LIKE ?1 OR c.city LIKE ?1 OR c.about LIKE ?1 OR EXISTS (SELECT 1 FROM person p LEFT JOIN address a ON a.person_id=p.id WHERE p.company_id=c.id AND (p.name LIKE ?1 OR a.mail LIKE ?1)))
		AND (?2='' OR d.stage=?2) AND (?4='' OR c.owner=?4 OR ?4='nobody' AND c.owner='') ` + in.Only.where()
	var out Companies
	cs, near, ok, err := c.callers(ctx, in.Q)
	if err != nil {
		return out, err
	}
	if ok {
		like, out.Near = "%%", near
		ids, _ := whose(cs)
		where += `AND c.id IN (` + ids + `) `
	}
	if out.Companies, err = store.All[Company](ctx, c.DB, companyCols+where+`ORDER BY (c.name LIKE replace(?1,'%','')||'%' AND ?1<>'%%') DESC, coalesce(l.at, c.at) DESC LIMIT ?3`, like, string(in.Stage), in.Limit, in.Owner); err != nil {
		return out, err
	}
	for i := range out.Companies {
		x := &out.Companies[i]
		x.Warmth = warmth(x.LastAt, x.Stage)
	}
	if !ok && in.Stage == "" && in.Only == "" && in.Owner == "" {
		if out.Said, err = c.saidAt(ctx, in.Q, out.Companies); err != nil {
			return out, err
		}
	}
	if out.Total = len(out.Companies); out.Total == in.Limit {
		if out.Total, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM (`+companyCols+where+`)`, like, string(in.Stage), 0, in.Owner); err != nil {
			return out, err
		}
	}
	return out, nil
}

// Week is what was said in one week: for the picture of a contact over time.
type Week struct {
	From string `json:"from"`
	Them int    `json:"them"`
	Us   int    `json:"us"`
	Both int    `json:"both" jsonschema:"calls and meetings"`
}

// Whole is everything about a company.
type Whole struct {
	Company  Company   `json:"company"`
	People   []Person  `json:"people"`
	Deals    []Deal    `json:"deals"`
	Ahead    []Moment  `json:"ahead" jsonschema:"meetings to come"`
	Moments  []Moment  `json:"moments" jsonschema:"what was said, newest first, each in one line; getMoment has the whole text, listMoments the older ones"`
	More     bool      `json:"more" jsonschema:"there are older moments"`
	Facts    []Fact    `json:"facts" jsonschema:"what we know, each with the sentence that proves it"`
	Promises []Promise `json:"promises" jsonschema:"open ones first"`
	Weeks    []Week    `json:"weeks" jsonschema:"the last 26 weeks"`
	Rhythm   Rhythm    `json:"rhythm" jsonschema:"how often you usually talk, and whether it has gone quiet"`
	Reading  bool      `json:"reading" jsonschema:"new things are being read right now"`
	Contact  Contact   `json:"contact" jsonschema:"how one may approach them"`
	Site     *Site     `json:"site,omitempty" jsonschema:"what their website gave; left out: nobody looked yet"`
	// Steps and Still belong together: the one is there where the other is empty.
	Steps []desk.Proposal `json:"steps" jsonschema:"prepared steps that wait for a decision, what comes first on top"`
	Still *Still          `json:"still,omitempty" jsonschema:"only when no step waits: why"`
}

func (c *CRM) resolve(ctx context.Context, in companyID) (int64, error) {
	if in.ID != 0 {
		return in.ID, nil
	}
	if strings.Contains(in.Domain, "@") {
		if id, err := store.One[int64](ctx, c.DB, `SELECT p.company_id FROM address a JOIN person p ON p.id=a.person_id WHERE a.mail=?`, strings.ToLower(in.Domain)); err == nil {
			return id, nil
		}
		in.Domain = domain(in.Domain)
	} else {
		in.Domain = host(in.Domain)
	}
	id, err := store.One[int64](ctx, c.DB, `SELECT id FROM company WHERE domain=?1 AND domain<>'' UNION ALL SELECT company_id FROM alias WHERE domain=?1 LIMIT 1`, in.Domain)
	if err != nil {
		return 0, fault.Missing("Diese Firma", "This company")
	}
	return id, nil
}

func (c *CRM) whole(ctx context.Context, in companyID) (Whole, error) {
	var w Whole
	id, err := c.resolve(ctx, in)
	if err != nil {
		return w, err
	}
	if w.Company, err = c.company(ctx, id); err != nil {
		return w, err
	}
	now := store.Now()
	read := func(f func() error) {
		if err == nil {
			err = f()
		}
	}
	read(func() error { w.People, err = c.peopleOf(ctx, id); return err })
	read(func() error {
		w.Deals, err = c.dealsWhere(ctx, `WHERE d.company_id=? ORDER BY CASE d.stage WHEN 'lost' THEN 2 WHEN 'won' THEN 1 ELSE 0 END, d.id DESC`, id)
		return err
	})
	read(func() error {
		w.Ahead, err = store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND (m.at>? OR m.at=? AND m.kind='meeting' AND m.end_at='') AND m.state<>'off' ORDER BY m.at LIMIT 5`, id, now, c.day(0)+"T00:00:00.000Z")
		return err
	})
	read(func() error {
		w.Moments, err = store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.at<=? AND m.state<>'off' ORDER BY m.at DESC, m.id DESC LIMIT 31`, id, now)
		return err
	})
	read(func() error {
		w.Facts, err = store.All[Fact](ctx, c.DB, factCols+`WHERE f.company_id=? AND f.old=0 ORDER BY f.id DESC`, id)
		return err
	})
	read(func() error {
		w.Promises, err = store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.company_id=? AND (p.state='open' OR p.done_at>?) ORDER BY p.state='open' DESC, p.due='' , p.due, p.id DESC LIMIT 40`, id, store.Time(time.Now().AddDate(0, 0, -60)))
		return err
	})
	read(func() error { w.Weeks, err = c.weeks(ctx, id); return err })
	read(func() error { w.Rhythm, err = c.rhythm(ctx, id); return err })
	read(func() error { w.Contact, err = c.contact(ctx, w.Company, w.People); return err })
	read(func() error { c.opened(ctx, w.Company); w.Site, err = c.siteOf(ctx, w.Company); return err })
	if err != nil {
		return w, err
	}
	if len(w.Moments) > 30 {
		w.Moments, w.More = w.Moments[:30], true
	}
	for i := range w.Moments {
		w.Moments[i].Text = "" // one line each here; the whole text is one step away
	}
	w.Reading, err = store.One[bool](ctx, c.DB, `SELECT EXISTS (SELECT 1 FROM kit_job WHERE kind='read' AND key=? AND state IN ('waiting','running'))`, ref("company", id))
	return w, err
}

func (c *CRM) weeks(ctx context.Context, id int64) ([]Week, error) {
	const n = 26
	now := time.Now().In(c.Config.Zone)
	monday := time.Date(now.Year(), now.Month(), now.Day()-(int(now.Weekday())+6)%7, 0, 0, 0, 0, c.Config.Zone)
	start := monday.AddDate(0, 0, -7*(n-1))
	type row struct {
		At  string `json:"at"`
		Dir string `json:"dir"`
	}
	rows, err := store.All[row](ctx, c.DB, `SELECT at, dir FROM moment WHERE company_id=? AND at>=? AND at<=? AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%'`, id, store.Time(start), store.Now())
	out := make([]Week, n)
	for i := range out {
		out[i].From = start.AddDate(0, 0, 7*i).Format(time.DateOnly)
	}
	for _, r := range rows {
		i := min(n-1, int(store.Parse(r.At).Sub(start).Hours()/(24*7)))
		switch r.Dir {
		case "them":
			out[i].Them++
		case "us":
			out[i].Us++
		default:
			out[i].Both++
		}
	}
	return out, err
}

var taken = fault.New(409, "company-exists",
	"Diese Firma gibt es schon. | Eine andere Firma hier hat dieselbe Webseite. | Öffne sie oder führ die beiden zusammen.",
	"This company is already here. | Another company here has the same website. | Open it, or merge the two.").Then("mergeCompanies")

func (c *CRM) companies() {
	op.Add(c.R, op.Op{Name: "findCompanies", Kind: op.Read, Title: words.T{De: "Firmen suchen", En: "Find companies"},
		About: "Finds companies we know (customers, prospects, partners), by name, domain, city, someone working there or a phone number (who was it that called), and by words that were said or stand in a file they sent (said). Each comes with its stage, its last contact and where things stand."}, c.find)
	op.Add(c.R, op.Op{Name: "getCompany", Kind: op.Read, Title: words.T{De: "Firma ansehen", En: "See a company"},
		About: "Everything about one company: address and billing data, people, deals, what was said, facts with their proof, promises both ways, meetings to come, the prepared steps that wait or why none does, and how one may approach them. By number, domain or a mail address there."}, c.wholePage)
	op.Add(c.R, op.Op{Name: "createCompany", Kind: op.Write, Title: words.T{De: "Firma angelegt", En: "Added a company"},
		About: "Adds a company, or a single customer (sole). Look with findCompanies first. The name is enough, or the web address in its place: what their website says about them is filled in by itself a moment later. Mail with them comes in by itself once the website or domain is known."},
		func(ctx context.Context, in companyIn) (Company, error) {
			s := in.set()
			byAddress(s)
			if n, _ := s["name"].(string); n == "" {
				return Company{}, fault.Bad("Wie heißt die Firma? | Ohne Namen finde ich sie später nicht. | Gib ihr einen Namen.", "What is the company called? | Without a name I cannot find it later. | Give it a name.")
			}
			id, err := c.newCompany(ctx, s)
			if err != nil {
				return Company{}, err
			}
			return c.company(ctx, id)
		})
	op.Add(c.R, op.Op{Name: "updateCompany", Kind: op.Write, Title: words.T{De: "Firma geändert", En: "Changed a company"},
		About: "Changes a company's details. Only the fields given change; an empty text clears one. What is set here stays: the AI does not write over it later."},
		func(ctx context.Context, in companyUpdate) (Company, error) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return x, err
			}
			s := in.set()
			if d, _ := s["domain"].(string); d != "" && d != x.Domain {
				if n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE domain=? AND id<>?`, d, x.ID); n > 0 {
					return x, taken
				}
			}
			store.Note(ctx, ref("company", x.ID), x.Name)
			if err := c.change(ctx, "company", x.ID, s); err != nil {
				return x, err
			}
			y, err := c.company(ctx, x.ID)
			if err == nil {
				err = c.moved(ctx, x, y)
			}
			return y, err
		}, op.Asks("Changing where their invoices go", func(ctx context.Context, in companyUpdate) bool {
			if in.BillingMail == nil {
				return false
			}
			x, err := c.company(ctx, in.ID)
			return err == nil && !strings.EqualFold(x.BillingMail, strings.TrimSpace(*in.BillingMail))
		}), op.Card(func(ctx context.Context, in companyUpdate) (string, string) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			return said(ctx, "Rechnungen an "+x.Name+" gehen woandershin", "Invoices to "+x.Name+" go elsewhere"), ref("company", x.ID)
		}))
	type merge struct {
		ID    int64 `json:"id" jsonschema:"the company that stays"`
		Other int64 `json:"other" jsonschema:"the company that goes into it"`
	}
	op.Add(c.R, op.Op{Name: "mergeCompanies", Kind: op.Write, Title: words.T{De: "Firmen zusammengeführt", En: "Merged companies"},
		About: "Two entries for one company become one: people, deals and everything said move over, gaps are filled."},
		func(ctx context.Context, in merge) (Company, error) { return c.merge(ctx, in.ID, in.Other) })
	type out struct {
		CompanyID int64 `json:"companyId,omitempty" jsonschema:"the company that does not belong here, with everything about it"`
		MomentID  int64 `json:"momentId,omitempty" jsonschema:"or only this one mail or note"`
	}
	op.Add(c.R, op.Op{Name: "leaveOut", Kind: op.Write, Title: words.T{De: "Aus dem CRM genommen", En: "Left out of the CRM"},
		About: "Takes something out that does not belong here: a company (a supplier, a private contact), whose mail then stays out for good, or one mail or note. Undo brings it back."},
		func(ctx context.Context, in out) (Done, error) {
			if in.MomentID != 0 {
				m, err := c.moment(ctx, in.MomentID)
				if err != nil {
					return Done{}, err
				}
				store.Note(ctx, ref("company", m.CompanyID), m.Title)
				return done, c.letGo(ctx, `id=?`, m.ID, func(ctx context.Context) error {
					if err := c.staysOut(ctx, m); err != nil {
						return err
					}
					return c.DB.Delete(ctx, "moment", m.ID)
				})
			}
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Done{}, err
			}
			store.Note(ctx, "", x.Name)
			return done, c.letGo(ctx, `company_id=?`, x.ID, func(ctx context.Context) error {
				if err := c.keepNos(ctx, x.ID); err != nil {
					return err
				}
				for _, k := range c.keysOf(ctx, x) {
					if _, _, err := c.DB.Exec(ctx, `INSERT INTO judged (key,is_a,at) VALUES (?,'other',?) ON CONFLICT(key) DO UPDATE SET is_a='other'`, k, store.Now()); err != nil {
						return err
					}
				}
				if err := c.Desk.Drop(ctx, ref("company", x.ID), ""); err != nil {
					return err
				}
				if _, _, err := c.DB.Exec(ctx, `DELETE FROM person WHERE company_id=?`, x.ID); err != nil {
					return err
				}
				return c.DB.Delete(ctx, "company", x.ID)
			})
		})
}

// letGo lets sent mails go too, which otherwise stay.
func (c *CRM) letGo(ctx context.Context, where string, arg any, f func(ctx context.Context) error) error {
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_letgo SELECT id FROM moment WHERE `+where, arg); err != nil {
			return err
		}
		if err := f(ctx); err != nil {
			return err
		}
		_, _, err := c.DB.Exec(ctx, `DELETE FROM x_letgo`)
		return err
	})
}

// keysOf is what a company's mail is recognized by.
func (c *CRM) keysOf(ctx context.Context, x Company) []string {
	keys := []string{}
	if x.Domain != "" {
		keys = append(keys, x.Domain)
	}
	more, _ := store.All[string](ctx, c.DB, `SELECT domain FROM alias WHERE company_id=?`, x.ID)
	keys = append(keys, more...)
	mails, _ := store.All[string](ctx, c.DB, `SELECT a.mail FROM address a JOIN person p ON p.id=a.person_id WHERE p.company_id=?`, x.ID)
	for _, m := range mails {
		if domain(m) != x.Domain || x.Domain == "" {
			keys = append(keys, key(m))
		}
	}
	return keys
}

func (c *CRM) newCompany(ctx context.Context, s store.Set) (id int64, err error) {
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		d, _ := s["domain"].(string)
		if d != "" {
			if n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE domain=?`, d); n > 0 {
				return taken
			}
			// Someone wants them here, whatever was judged before.
			if _, _, err := c.DB.Exec(ctx, `DELETE FROM judged WHERE key=?`, d); err != nil {
				return err
			}
			if w, _ := s["website"].(string); w == "" {
				s["website"] = d
			}
		}
		s["at"] = store.Now()
		if s["owner"] == nil {
			s["owner"] = who.From(ctx).Sub
		}
		var err error
		if id, err = c.DB.Insert(ctx, "company", s); err != nil {
			return err
		}
		n, _ := s["name"].(string)
		store.Note(ctx, ref("company", id), n)
		c.lookUp(ctx, id)
		return nil
	})
	return id, err
}

func (c *CRM) merge(ctx context.Context, keep, gone int64) (Company, error) {
	a, err := c.company(ctx, keep)
	if err != nil {
		return a, err
	}
	b, err := c.company(ctx, gone)
	if err != nil {
		return a, err
	}
	if a.ID == b.ID {
		return a, fault.Bad("Das ist zweimal dieselbe Firma. | | Such die andere heraus.", "That is the same company twice. | | Pick the other one.")
	}
	store.Note(ctx, ref("company", a.ID), a.Name+" + "+b.Name)
	err = c.DB.Do(ctx, func(ctx context.Context, tx *store.Tx) error {
		for _, t := range []string{"person", "deal", "moment", "fact", "promise", "prospect", "many_to"} {
			if _, err := tx.ExecContext(ctx, `UPDATE `+t+` SET company_id=? WHERE company_id=?`, a.ID, b.ID); err != nil {
				return err
			}
		}
		if err := c.Desk.Drop(ctx, ref("company", b.ID), ""); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE alias SET company_id=? WHERE company_id=?`, a.ID, b.ID); err != nil {
			return err
		}
		if err := c.DB.Delete(ctx, "company", b.ID); err != nil {
			return err
		}
		if a.Domain != "" && b.Domain != "" {
			if _, err := c.DB.Insert(ctx, "alias", store.Set{"company_id": a.ID, "domain": b.Domain}); err != nil {
				return err
			}
		}
		fill := store.Set{}
		for col, v := range map[string][2]string{"domain": {a.Domain, b.Domain}, "website": {a.Website, b.Website}, "about": {a.About, b.About}, "industry": {a.Industry, b.Industry}, "size": {a.Size, b.Size}, "street": {a.Street, b.Street},
			"zip": {a.Zip, b.Zip}, "city": {a.City, b.City}, "country": {a.Country, b.Country}, "phone": {a.Phone, b.Phone}, "vat": {a.VAT, b.VAT}, "billing_mail": {a.BillingMail, b.BillingMail}} {
			if v[0] == "" && v[1] != "" {
				fill[col] = v[1]
			}
		}
		if !who.From(ctx).Via.Hand() {
			delete(fill, "billing_mail") // where invoices go a person says
		}
		if len(fill) > 0 {
			if err := c.DB.Update(ctx, "company", a.ID, fill); err != nil {
				return err
			}
		}
		return c.joined(ctx, a.ID)
	})
	if err != nil {
		return a, err
	}
	c.soon(ctx, a.ID)
	return c.company(ctx, a.ID)
}
