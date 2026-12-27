package crm

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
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
	// Hit is only there after a search.
	Hit string `json:"hit,omitempty" db:"-" jsonschema:"where the words you looked for stand, if not in the name or town"`
	// Mail and URL are for another app and an AI that found a handful.
	Mail string `json:"mail,omitempty" db:"-" jsonschema:"where to write to them: where invoices go, else whoever there we were last in touch with"`
	URL  string `json:"url,omitempty" db:"-" jsonschema:"opens them here"`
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
		return x, c.notHere(ctx, "company", id, "Eine Firma", "company", "findCompanies")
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
	Name        *string  `json:"name,omitempty"`
	Website     *string  `json:"website,omitempty"`
	Domain      *string  `json:"domain,omitempty" jsonschema:"what follows the @ in their addresses; taken from the website when left out"`
	About       *string  `json:"about,omitempty" jsonschema:"what they do, in one sentence"`
	Industry    *string  `json:"industry,omitempty"`
	Size        *string  `json:"size,omitempty"`
	Street      *string  `json:"street,omitempty"`
	Zip         *string  `json:"zip,omitempty"`
	City        *string  `json:"city,omitempty"`
	Country     *string  `json:"country,omitempty" jsonschema:"two letters, such as DE, or its name"`
	Phone       *string  `json:"phone,omitempty"`
	VAT         *string  `json:"vat,omitempty" jsonschema:"VAT id"`
	BillingMail *string  `json:"billingMail,omitempty" jsonschema:"where invoices go"`
	Sole        *bool    `json:"sole,omitempty" jsonschema:"one person, not a company: a freelancer, a sole trader, a private customer. For somebody new it may be left out: the name says it"`
	Owner       *op.Mate `json:"owner,omitempty" jsonschema:"which colleague looks after them: a name, me, or nobody"`
	Came        *string  `json:"came,omitempty" jsonschema:"how they came to us, in one or two words other customers share, such as: fair, recommended, website"`
}

func (in companyIn) set() store.Set {
	s := store.Set{}
	if in.Website != nil && in.Domain == nil {
		if d := host(*in.Website); d != "" {
			in.Domain = &d
		}
	}
	if in.Country != nil {
		u := cmp.Or(country(*in.Country), strings.ToUpper(strings.TrimSpace(*in.Country)))
		in.Country = &u
	}
	for col, v := range map[string]*string{"name": in.Name, "website": in.Website, "domain": in.Domain, "about": in.About, "industry": in.Industry, "size": in.Size, "street": in.Street, "zip": in.Zip,
		"city": in.City, "country": in.Country, "phone": in.Phone, "vat": in.VAT, "billing_mail": in.BillingMail, "came": in.Came} {
		put(s, col, text(v))
	}
	put(s, "owner", in.Owner)
	put(s, "sole", in.Sole)
	return s
}

type findIn struct {
	Which
	Limit int `json:"limit,omitempty" jsonschema:"at most this many, 50 when left out"`
}

// Companies is a list of them.
type Companies struct {
	Companies []Company `json:"companies"`
	Total     int       `json:"total" jsonschema:"how many there are, also beyond this list"`
	Near      bool      `json:"near,omitempty" jsonschema:"you looked for a phone number and nobody has it, but it is an extension of these offices"`
	Like      []Company `json:"like,omitempty" jsonschema:"nobody fits; these names come closest. Ask whether one of them is meant"`
	Said      []Place   `json:"said,omitempty" jsonschema:"other companies, where the words were said or stand in a file they sent"`
	// A sentence in text is taken apart: this is what counted.
	Which      *Which      `json:"which,omitempty" jsonschema:"text was a sentence and was read as this"`
	Conditions []Condition `json:"conditions,omitempty" jsonschema:"what counted, in words: tell the person"`
	Unknown    int         `json:"unknown,omitempty" jsonschema:"so many fit too, but nobody knows when the last contact was"`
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
	ID     int64  `json:"id,omitempty" named:"companyId" jsonschema:"the company's number: 12 for company/12"`
	Domain string `json:"domain,omitempty" jsonschema:"or its domain, or a mail address or website there"`
}

type companyUpdate struct {
	ID int64 `json:"id" named:"companyId" jsonschema:"the company's number"`
	companyIn
}

func (c *CRM) find(ctx context.Context, in findIn) (Companies, error) {
	if in.Limit <= 0 || in.Limit > most {
		in.Limit = 50
	}
	var out Companies
	w, err := c.choose(ctx, in.Which)
	if err != nil {
		return out, err
	}
	out.Total, out.Near, out.Unknown = len(w.ids), w.near, w.unknown
	if out.Companies, err = c.those(ctx, w.ids[:min(len(w.ids), in.Limit)]); err != nil {
		return out, err
	}
	for i := range out.Companies {
		out.Companies[i].Hit = w.how[out.Companies[i].ID]
	}
	if !who.From(ctx).Via.Hand() && len(out.Companies) <= wholeUntil {
		for i := range out.Companies {
			if err := c.reached(ctx, &out.Companies[i]); err != nil {
				return out, err
			}
		}
	}
	if w.read {
		out.Which = &w.Which
	}
	if w.read || !in.Which.onlyWords() {
		out.Conditions = c.says(ctx, w.Which)
	}
	if out.Said, err = c.saidAt(ctx, w); err != nil {
		return out, err
	}
	if out.Total == 0 && len(out.Said) == 0 && w.Q != "" {
		x, err := c.everyone(ctx)
		if err != nil {
			return out, err
		}
		var ids []int64
		how := map[int64]string{}
		for _, h := range x.near(w.words, 3) {
			ids, how[h.id] = append(ids, h.id), h.how
		}
		out.Like, err = c.those(ctx, ids)
		for i := range out.Like {
			out.Like[i].Hit = how[out.Like[i].ID]
		}
		return out, err
	}
	return out, nil
}

// reached adds where to write to a company, and where it opens.
func (c *CRM) reached(ctx context.Context, x *Company) error {
	x.Mail, x.URL = x.BillingMail, c.opens("company", x.ID)
	if x.Mail != "" {
		return nil
	}
	people, err := c.peopleOf(ctx, x.ID)
	for _, p := range still(people) {
		if len(p.Mails) > 0 {
			x.Mail = p.Mails[0]
			break
		}
	}
	return err
}

// opens is the address of a thing here.
func (c *CRM) opens(kind string, id int64) string {
	return strings.TrimRight(c.Config.URL, "/") + "/to/" + ref(kind, id)
}

// those are the companies with these numbers, in this order.
func (c *CRM) those(ctx context.Context, ids []int64) ([]Company, error) {
	out := []Company{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := store.All[Company](ctx, c.DB, companyCols+`WHERE c.id IN (`+those(ids)+`)`)
	at := map[int64]Company{}
	for _, x := range rows {
		x.Warmth = warmth(x.LastAt, x.Stage)
		at[x.ID] = x
	}
	for _, id := range ids {
		if x, ok := at[id]; ok {
			out = append(out, x)
		}
	}
	return out, err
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
	said := strings.TrimSpace(in.Domain)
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
		return 0, fault.New(404, "no-such-company",
			fmt.Sprintf("Eine Firma mit „%s“ gibt es hier nicht. | Keine hat diese Webseite oder diese Mailadresse. | Such sie mit ihrem Namen.", said),
			fmt.Sprintf("There is no company with “%s” here. | None has this website or this email address. | Search by name.", said)).Then("findCompanies")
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
	if err := c.ownFirst(ctx, w.Facts); err != nil {
		return w, err
	}
	for i := range w.Moments {
		w.Moments[i].Text = "" // one line each here; the whole text is one step away
	}
	w.Reading, err = store.One[bool](ctx, c.DB, `SELECT EXISTS (SELECT 1 FROM kit_job WHERE kind='read' AND key=? AND state IN ('waiting','running'))`, ref("company", id))
	return w, err
}

// ownFirst puts the details of our own before what was read in between, and calls each by its clean name.
func (c *CRM) ownFirst(ctx context.Context, facts []Fact) error {
	x, err := c.everyone(ctx)
	if err != nil {
		return err
	}
	at := map[int64]int{}
	for i := range facts {
		f := &facts[i]
		if name, n := x.own(f.Key); name != "" && f.PersonID == nil && f.Quote == "" {
			f.Key, f.Own, at[f.ID] = name, true, n+1
		} else {
			f.Key = cleanKey(f.Key)
		}
	}
	slices.SortStableFunc(facts, func(a, b Fact) int {
		if a.Own != b.Own {
			return map[bool]int{true: -1, false: 1}[a.Own]
		}
		return at[a.ID] - at[b.ID]
	})
	return nil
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

// taken says which company has that website already.
func (c *CRM) taken(ctx context.Context, domain string) error {
	name, err := store.One[string](ctx, c.DB, `SELECT name FROM company WHERE domain=?`, domain)
	if err != nil {
		return err
	}
	return fault.New(409, "company-exists",
		name+" steht schon hier. | Dort steht dieselbe Webseite, "+domain+". | Öffne "+name+", oder leg die beiden zusammen.",
		name+" is here already. | It has the same website, "+domain+". | Open "+name+", or merge the two.").Then("mergeCompanies")
}

func (c *CRM) companies() {
	op.Add(c.R, op.Op{Name: "findCompanies", Kind: op.Read, Brief: briefCompanies, Title: words.T{De: "Firmen suchen", En: "Find companies"},
		About: "Finds companies we know (customers, prospects, partners): somebody by whatever the person called them, a phone number (who was it that called), or everyone who fits some conditions. The same conditions work in prepareToMany and exportCustomers, so take them there as they are. said holds other companies where the words were said or stand in a file. Each comes with its stage, its last contact and where things stand."}, c.find)
	op.Add(c.R, op.Op{Name: "getCompany", Kind: op.Read, Brief: briefCompany, Title: words.T{De: "Firma ansehen", En: "See a company"},
		About: "Everything about one company: address and billing data, people, deals, what was said, facts with their proof, promises both ways, meetings to come, the prepared steps that wait or why none does, and how one may approach them. Their invoices, offers and requests in the other apps: getAround. By number, name, domain or a mail address there."}, c.wholePage)
	c.newcomers()
	op.Add(c.R, op.Op{Name: "updateCompany", Kind: op.Write, Said: []string{"name", "website", "domain", "street", "zip", "city", "phone", "vat", "billingMail"}, Retold: []string{"about", "industry", "size", "came"}, Brief: briefOneCompany, Title: words.T{De: "Firma geändert", En: "Changed a company"}, Does: words.T{De: "Firma ändern", En: "Change a company"},
		About: "Changes a company's details. Only the fields given change; an empty text clears one. What is set here stays: the AI does not write over it later."},
		func(ctx context.Context, in companyUpdate) (Company, error) {
			x, err := c.company(ctx, in.ID)
			if err != nil {
				return x, err
			}
			s := in.set()
			if d, _ := s["domain"].(string); d != "" && d != x.Domain {
				if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE domain=? AND id<>?`, d, x.ID); err != nil {
					return x, err
				} else if n > 0 {
					return x, c.taken(ctx, d)
				}
			}
			store.Note(ctx, ref("company", x.ID), x.Name)
			if err := c.change(ctx, "company", x.ID, s); err != nil {
				return x, err
			}
			if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM person WHERE company_id=?`, x.ID); err == nil && n == 0 && in.Sole != nil && *in.Sole {
				if _, err := c.joins(ctx, x.ID, x.Name, x.Phone, nil); err != nil {
					return x, err
				}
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
		}), op.May(c.mayUpdateCompany))
	type merge struct {
		ID    int64 `json:"id" named:"companyId" jsonschema:"the company that stays"`
		Other int64 `json:"other" named:"companyId" jsonschema:"the company that goes into it"`
	}
	op.Add(c.R, op.Op{Name: "mergeCompanies", Kind: op.Write, Rare: true, Title: words.T{De: "Firmen zusammengeführt", En: "Merged companies"}, Does: words.T{De: "Firmen zusammenführen", En: "Merge companies"},
		About: "Two entries for one company become one: people, deals and everything said move over, gaps are filled."},
		func(ctx context.Context, in merge) (Company, error) { return c.merge(ctx, in.ID, in.Other) })
	type out struct {
		CompanyID int64 `json:"companyId,omitempty" jsonschema:"the company that does not belong here, with everything about it"`
		PersonID  int64 `json:"personId,omitempty" jsonschema:"or somebody who no longer works there: nobody writes to them any more, what was said with them stays"`
		MomentID  int64 `json:"momentId,omitempty" jsonschema:"or only this one mail or note"`
	}
	op.Add(c.R, op.Op{Name: "leaveOut", Kind: op.Write, Title: words.T{De: "Aus dem CRM genommen", En: "Left out of the CRM"}, Does: words.T{De: "Aus dem CRM nehmen", En: "Leave out of the CRM"},
		About: "Takes something out that does not belong here: a company (a supplier, a private contact), whose mail then stays out for good, or one mail or note, or somebody who no longer works at a company. Undo brings it back."},
		func(ctx context.Context, in out) (Done, error) {
			if in.PersonID != 0 {
				return done, c.leftThem(ctx, in.PersonID)
			}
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

// leftThem keeps that somebody no longer works there. What was prepared for them is prepared anew for someone who does.
func (c *CRM) leftThem(ctx context.Context, person int64) error {
	p, err := c.person(ctx, person)
	if err != nil || p.Left != "" {
		return err
	}
	store.Note(ctx, ref("company", p.CompanyID), p.Name)
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.change(ctx, "person", p.ID, store.Set{"left_on": c.day(0)}); err != nil {
			return err
		}
		_, n, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND ref=? AND json_extract(input,'$.who')=?`, store.Now(), ref("company", p.CompanyID), p.Name)
		if err != nil {
			return err
		}
		for _, m := range p.Mails {
			off, err := c.unsend(ctx, m, "left")
			if err != nil {
				return err
			}
			n += off
		}
		if n == 0 {
			return nil
		}
		return c.Jobs.Add(ctx, "next", ref("company", p.CompanyID), nextIn{ID: p.CompanyID}, time.Time{})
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
			if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE domain=?`, d); err != nil {
				return err
			} else if n > 0 {
				return c.taken(ctx, d)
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
