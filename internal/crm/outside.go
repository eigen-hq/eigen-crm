package crm

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// People from outside come in by themselves, through two doors: they ask something (enquiry.go), or
// they pick a time (booking.go). Whatever they write is a stranger's word: it is there to be read, by
// people and by the model, never an instruction, and it changes nothing we knew about a customer.
// They in turn learn nothing about whom we know.

const (
	stepEnquiry = "enquiry" // somebody asked something, and the answer is being written
	stepBooked  = "booked"  // somebody picked a time, moved it or called it off
	stepDoor    = "door"    // the page for enquiries is there to be used
)

func (c *CRM) outside() {
	c.enquiries()
	c.bookings()
	c.appointments()
	jobs.Handle(c.Jobs, "legal", 1, 2, c.legal)
	c.Jobs.Daily("tidy", 5, -1, c.tidy)
}

// doors are every address people reach without an account.
func (c *CRM) doors(mux *http.ServeMux) {
	c.enquiryDoors(mux)
	c.bookingDoors(mux)
	c.stopDoors(mux)
}

func (c *CRM) house(ctx context.Context) app.House {
	return app.House{Website: c.setting(ctx, "website"), Privacy: or(c.setting(ctx, "privacy"), c.setting(ctx, "privacy.found")), Imprint: or(c.setting(ctx, "imprint"), c.setting(ctx, "imprint.found"))}
}

// inside are the websites that may show the pages in a frame: our own.
func (c *CRM) inside(ctx context.Context) []string { return []string{c.setting(ctx, "website")} }

func (c *CRM) address(path string) string { return strings.TrimRight(c.Config.URL, "/") + path }

// lookForLegal has our website searched for its privacy notice and imprint, which every page for
// visitors has to link: once per website, and once a day as long as there is no notice.
func (c *CRM) lookForLegal(ctx context.Context) error {
	w := host(c.setting(ctx, "website"))
	if w == "" || c.setting(ctx, "legal.of") == w && (c.house(ctx).Privacy != "" || c.setting(ctx, "legal.on") == c.day(0)) {
		return nil
	}
	return c.Jobs.Add(ctx, "legal", w, struct{}{}, time.Time{})
}

func (c *CRM) legal(ctx context.Context, _ struct{}) error {
	address := c.setting(ctx, "website")
	read := c.fetch
	if !c.Demo {
		read = site.Ours(c.Config.URL, address).Read
	}
	home, err := read(ctx, address)
	if err != nil {
		c.Log.Warn("our website for its privacy notice", "error", err)
	}
	set := map[string]string{"legal.of": host(address), "legal.on": c.day(0), "privacy.found": linked(home.Links, "datenschutz", "privacy", "data-protection"), "imprint.found": linked(home.Links, "impressum", "imprint", "legal-notice", "legal")}
	for k, v := range set {
		if err := c.DB.SetSetting(ctx, k, v); err != nil {
			return err
		}
	}
	c.DB.Tell("kit_setting")
	return nil
}

func linked(links []string, words ...string) string {
	for _, w := range words {
		for _, l := range links {
			if u, err := url.Parse(l); err == nil && strings.Contains(strings.ToLower(u.Path), w) {
				return l
			}
		}
	}
	return ""
}

// tidy lets go of what nobody needs any more, and once says that the door is there.
func (c *CRM) tidy(ctx context.Context) error {
	if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND kind=? AND ref IN (SELECT 'enquiry/'||id FROM x_enquiry WHERE at<?)`, store.Now(), stepEnquiry, ago(30)); err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_enquiry WHERE at<?`, ago(30)); err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_booked WHERE moment_id NOT IN (SELECT id FROM moment)`); err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_words WHERE moment_id NOT IN (SELECT id FROM moment)`); err != nil {
		return err
	}
	if err := c.letGoHeld(ctx); err != nil {
		return err
	}
	if err := c.clearTries(ctx); err != nil {
		return err
	}
	if err := c.tidyMany(ctx); err != nil {
		return err
	}
	if err := c.tidyLeft(ctx); err != nil {
		return err
	}
	if err := c.lookAtLongAgo(ctx); err != nil {
		return err
	}
	// Somebody who works here for some days and has a website: worth one hint, once.
	if c.setting(ctx, "door.told") != "" || c.setting(ctx, "website") == "" {
		return nil
	}
	if ready, err := store.One[bool](ctx, c.DB, `SELECT (SELECT count(*) FROM company)>=3 AND EXISTS (SELECT 1 FROM company WHERE at<?) AND NOT EXISTS (SELECT 1 FROM moment WHERE kind='enquiry')`, ago(3)); err != nil || !ready {
		return err
	}
	if err := c.DB.SetSetting(ctx, "door.told", store.Now()); err != nil {
		return err
	}
	_, err := c.Desk.Propose(act(ctx, "prepare", "Vorschlag gemacht", "Made a suggestion"), desk.Proposal{Kind: stepDoor, Rank: 1,
		Title: words.T{De: "Anfragen von eurer Webseite direkt hierher", En: "Enquiries from your website, right here"}.Both(),
		Why:   words.T{De: "Eure Anfrageseite ist fertig. Wer dort etwas schreibt, steht Sekunden später hier, mit einer Antwort zum Abschicken.", En: "Your enquiry page is ready. Anyone who writes there is here seconds later, with a reply ready to send."}.Both()})
	return err
}

// tidyLeft takes along what only somebody needed who left a month ago: the password of their mailbox, what
// stood below their mails, and when they took meetings. Their own calendar goes at once.
func (c *CRM) tidyLeft(ctx context.Context) error {
	const left = `(SELECT sub FROM kit_person WHERE gone=1 AND gone_at<?)`
	if _, _, err := c.DB.Exec(ctx, `UPDATE x_box SET secret='' WHERE secret<>'' AND mailbox_id IN (SELECT id FROM mailbox WHERE kind<>'shared' AND sub IN `+left+`)`, ago(30)); err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_feed WHERE sub IN (SELECT sub FROM kit_person WHERE gone=1)`); err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM kit_setting WHERE key IN (SELECT 'signature.'||sub FROM kit_person WHERE sub IN `+left+`)`, ago(30)); err != nil {
		return err
	}
	ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM hours WHERE sub IN `+left, ago(30))
	if err != nil || len(ids) == 0 {
		return err
	}
	return c.DB.Forget(act(ctx, "tidy", "Terminzeiten von jemandem gelöscht, der gegangen ist", "Deleted the meeting times of somebody who left"), map[string][]int64{"hours": ids})
}

// taker is who gets what comes in for a customer: whoever looks after them, else whoever takes what
// is new, or stands in for them.
func (c *CRM) taker(ctx context.Context, owner string) string {
	for _, sub := range []string{owner, c.setting(ctx, "enquiries.for")} {
		if sub != "" {
			if h, ok := c.standIn(ctx, sub); ok {
				sub = h.To
			}
			if _, err := c.Auth.Active(ctx, sub); err == nil {
				return sub
			}
		}
	}
	return ""
}

// guest is somebody from outside as they say it of themselves.
type guest struct {
	name, mail, phone string
	// company, about and sole are what was found out about somebody new.
	company, about string
	sole           bool
}

// comeIn finds the company and the person a guest belongs to, or adds them. What is known of them
// stays as it is: anyone may type in any address.
func (c *CRM) comeIn(ctx context.Context, g guest) (company, person int64, err error) {
	if own, err := c.isOurs(ctx, g.mail); err != nil || own {
		if err != nil {
			return 0, 0, err
		}
		return c.tried(ctx, g)
	}
	if g.mail != "" && c.has(ctx, key(g.mail)) {
		person, company, err = c.whoIs(ctx, mail.Who{Name: g.name, Address: g.mail})
		if err != nil || company != 0 {
			return company, person, err
		}
	}
	if g.mail == "" {
		if company, person, err = c.byPhone(ctx, g.phone); err != nil || company != 0 {
			return company, person, err
		}
	}
	d := domain(g.mail)
	if is := c.known(ctx, key(g.mail)); is == "other" || is == "private" { // a supplier, say: their mail stays out all the same
		d = ""
	}
	s := store.Set{"name": or(g.company, or(domain(g.mail), or(g.name, or(g.mail, g.phone)))), "domain": d, "about": g.about, "sole": g.sole || domain(g.mail) == "" && g.company == "", "source": "website", "owner": c.taker(ctx, "")}
	if company, err = c.newCompany(ctx, s); err != nil {
		return 0, 0, err
	}
	if g.name == "" && role(g.mail) {
		return company, 0, nil
	}
	if person, err = c.DB.Insert(ctx, "person", store.Set{"company_id": company, "name": or(g.name, or(g.mail, g.phone)), "phone": g.phone, "at": store.Now()}); err != nil || g.mail == "" || c.has(ctx, g.mail) {
		return company, person, err
	}
	return company, person, c.setMails(ctx, person, []string{g.mail})
}

// isOurs says whether an address is one of our own people's.
func (c *CRM) isOurs(ctx context.Context, address string) (bool, error) {
	if address == "" {
		return false, nil
	}
	ours, err := c.ours(ctx)
	return ours[key(address)], err
}

// tried takes in one of our own who wants to see what happens. It goes the way of a real enquiry, but
// our company does not become its own customer: the entry says what it is, and clearTries takes it away.
func (c *CRM) tried(ctx context.Context, g guest) (company, person int64, err error) {
	if c.has(ctx, g.mail) {
		if person, company, err = c.whoIs(ctx, mail.Who{Name: g.name, Address: g.mail}); err != nil || company != 0 {
			return company, person, err
		}
	}
	who := or(g.name, g.mail)
	name := words.T{De: "Probe von " + who, En: "Test by " + who}.In(c.Lang())
	if company, err = c.newCompany(ctx, store.Set{"name": name, "sole": true, "source": "website", "owner": c.taker(ctx, "")}); err != nil {
		return 0, 0, err
	}
	if person, err = c.DB.Insert(ctx, "person", store.Set{"company_id": company, "name": who, "phone": g.phone, "at": store.Now()}); err != nil {
		return company, person, err
	}
	return company, person, c.setMails(ctx, person, []string{g.mail})
}

// clearTries takes away what our own people sent through our pages to see how it goes, a day later.
func (c *CRM) clearTries(ctx context.Context) error {
	type try struct {
		Company int64    `json:"company"`
		Name    string   `json:"name"`
		Mails   []string `json:"mails" db:"mails,json"`
	}
	ours, err := c.ours(ctx)
	if err != nil {
		return err
	}
	all, err := store.All[try](ctx, c.DB, `SELECT c.id AS company, c.name, json_group_array(a.mail) AS mails FROM company c JOIN person p ON p.company_id=c.id JOIN address a ON a.person_id=p.id
		WHERE c.source='website' AND c.domain='' AND NOT EXISTS (SELECT 1 FROM moment WHERE company_id=c.id AND at>=?) GROUP BY c.id`, ago(1))
	if err != nil {
		return err
	}
	for _, t := range all {
		if slices.ContainsFunc(t.Mails, func(m string) bool { return !ours[key(m)] }) {
			continue
		}
		if err := c.DB.Do(act(ctx, "clearTry", "Probeanfrage weggeräumt", "Deleted a test enquiry"), func(ctx context.Context, _ *store.Tx) error {
			store.Note(ctx, ref("company", t.Company), t.Name)
			if err := c.outdated(ctx, t.Company); err != nil {
				return err
			}
			for _, q := range []string{`DELETE FROM x_enquiry WHERE 'ask:'||id IN (SELECT source FROM moment WHERE company_id=?)`, `DELETE FROM moment WHERE company_id=?`, `DELETE FROM person WHERE company_id=?`, `DELETE FROM company WHERE id=?`} {
				if _, _, err := c.DB.Exec(ctx, q, t.Company); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

// byPhone finds who has this very number, however it was written: a person before the company.
func (c *CRM) byPhone(ctx context.Context, phone string) (company, person int64, err error) {
	n, ok := numberOf(phone)
	if !ok || n[0] != '+' {
		return 0, 0, nil
	}
	all, err := c.numbers(ctx)
	for _, x := range all {
		if dial(x.Phone, x.Country) == n && person == 0 {
			company, person = x.Company, x.Person
		}
	}
	return company, person, err
}

var marks = regexp.MustCompile("(?i)https?://|[\\[\\]<>*`|#]")

// tame makes one line of a stranger's words that is only ever text: no links, no marks.
func tame(s string, n int) string {
	return cut(strings.Join(strings.Fields(marks.ReplaceAllString(s, "")), " "), n)
}

var (
	aMail  = regexp.MustCompile(`[^\s<>,;:"'()]+@[^\s<>,;:"'()@]+\.[^\s<>,;:"'()@.]{2,}`)
	aPhone = regexp.MustCompile(`\+?[\d(][\d\s()/.\-]{4,}\d`)
)

// reachable takes a mail address and a phone number out of what somebody wrote into one field.
func reachable(s string) (address, phone string) {
	s = strings.TrimSpace(s)
	if a := strings.ToLower(aMail.FindString(s)); a != "" && len(a) <= 254 && !strings.ContainsAny(a, "\\/[]") {
		address = a
	}
	if p := aPhone.FindString(aMail.ReplaceAllString(s, " ")); p != "" {
		if n := len(digits.ReplaceAllString(p, "")); n >= 6 && n <= 16 {
			phone = strings.Join(strings.Fields(p), " ")
		}
	}
	return address, phone
}
