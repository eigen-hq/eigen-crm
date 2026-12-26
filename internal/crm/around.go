package crm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eigen-hq/eigen-kit/agent"
	"github.com/eigen-hq/eigen-kit/auth"
	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// What the cell's other apps know of a customer: what they owe us, what we offered, what they complain
// about. It is asked when somebody looks, with that person's rights, and forgotten a minute later.
// Nothing of it is ever written down here, and whoever may not open the other app gets nothing of it.

// Around is that, for one company and one person.
type Around struct {
	Says   []Saying `json:"says" jsonschema:"what to know before one talks or writes to them, as sentences, the weightiest first; empty: nothing stands in the way"`
	Things []Thing  `json:"things" jsonschema:"their open requests, unpaid invoices and last offers, first what needs care"`
	More   int      `json:"more,omitempty" jsonschema:"how many there are beyond these"`
	Owes   int64    `json:"owes,omitempty" jsonschema:"what they still have to pay us, in cents"`
	Late   int64    `json:"late,omitempty" jsonschema:"what of it is overdue, in cents"`
	// Asks and Missed keep nothing there apart from nobody asked and from no answer.
	Asks   []string `json:"asks" jsonschema:"what there is an app for that this person may open: invoice (with the offers), request; empty: none, so nothing is known"`
	Missed bool     `json:"missed,omitempty" jsonschema:"one of these apps did not answer just now: this is not all, so never say that nothing is open"`
	Upset  string   `json:"upset,omitempty" jsonschema:"since when a complaint of theirs is open: talk to them about it before you offer anything"`
	URL    string   `json:"url,omitempty" jsonschema:"where all their invoices and offers are"`
	Writes string   `json:"writes,omitempty" jsonschema:"the app this person can have an offer written in (writeOffer); left out: none"`
	Sends  bool     `json:"sends,omitempty" jsonschema:"and have it sent from here, with one yes to the mail"`
}

// Saying is one sentence, made by a rule.
type Saying struct {
	Text string `json:"text"`
	Kind string `json:"kind" jsonschema:"invoice, offer or request"`
	// Tip is what to do about it, where it goes before everything else.
	Tip string `json:"tip,omitempty" jsonschema:"what to do first; only where it goes before everything else"`
	URL string `json:"url,omitempty" jsonschema:"where to see it"`
}

// Thing is a paper or a request in another app.
type Thing struct {
	Kind   string `json:"kind" jsonschema:"invoice, offer or request"`
	Title  string `json:"title"`
	State  string `json:"state" jsonschema:"what it is and how it stands, in words"`
	Care   bool   `json:"care,omitempty" jsonschema:"overdue, or a complaint"`
	Amount int64  `json:"amount,omitempty" jsonschema:"what is still to be paid, or was offered without tax, in cents"`
	DealID int64  `json:"dealId,omitempty" jsonschema:"the deal this offer was written for"`
	URL    string `json:"url,omitempty" jsonschema:"where to see it"`
}

const (
	patience = 8 * time.Second // as long as anybody waits for another app
	recent   = time.Minute     // as long as an answer counts
)

// glances are what other apps said a moment ago, for whom they said it.
type glances struct {
	sync.Mutex
	of map[string]*glance
}

type glance struct {
	once  sync.Once
	v     Around
	until time.Time
}

func (c *CRM) arounds() {
	if c.apps == nil {
		switch {
		case c.Demo:
			d := c.demoElsewhere()
			c.apps, c.use, c.Agent.Reach = d.apps, d.use, d.ask
		case c.Cell.Tools != "":
			c.apps, c.use = c.Agent.OtherApps, c.Cell.Use
		}
	}
	op.Add(c.R, op.Op{Name: "getAround", Kind: op.Read, Title: words.T{De: "Rechnungen und Anfragen ansehen", En: "See invoices and requests"},
		About: "What the company's other apps know of a customer right now: overdue and open invoices, the last offers, open requests and complaints, each with a link. Look here before somebody calls, meets or writes to them, or asks whether they owe something. Empty also when the person may not open those apps (asks) or one did not answer (missed)."},
		func(ctx context.Context, in companyID) (Around, error) {
			id, err := c.resolve(ctx, in)
			if err != nil {
				return Around{}, err
			}
			x, err := c.company(ctx, id)
			if err != nil {
				return Around{}, err
			}
			return c.around(ctx, x), nil
		})
}

// tool finds what another app offers the person in ctx, by what it is called there.
func (c *CRM) tool(ctx context.Context, name string) (agent.OtherApp, string, bool) {
	if c.apps == nil || who.From(ctx).Sub == "" {
		return agent.OtherApp{}, "", false
	}
	for _, a := range c.apps(ctx) {
		if t := a.Name + "_" + name; slices.Contains(a.Tools, t) {
			return a, t, true
		}
	}
	return agent.OtherApp{}, "", false
}

// linkTo is where a thing opens in another app. Only a web address is one.
func linkTo(a agent.OtherApp, kind string, id int64) string {
	u, err := url.Parse(a.URL)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return ""
	}
	return strings.TrimRight(a.URL, "/") + "/to/" + ref(kind, id)
}

// around asks the other apps, once a minute for each person: the page and a card on it ask at once.
func (c *CRM) around(ctx context.Context, x Company) Around {
	p := who.From(ctx)
	if c.apps == nil || p.Sub == "" {
		return Around{Says: []Saying{}, Things: []Thing{}, Asks: []string{}}
	}
	k := strings.Join([]string{p.Sub, string(p.Via), p.Lang, itoa(int(x.ID))}, "/")
	c.seen.Lock()
	g := c.seen.of[k]
	if g == nil || time.Now().After(g.until) {
		if c.seen.of == nil || len(c.seen.of) > 2000 {
			c.seen.of = map[string]*glance{}
		}
		g = &glance{until: time.Now().Add(recent)}
		c.seen.of[k] = g
	}
	c.seen.Unlock()
	g.once.Do(func() {
		// Whoever asked first may leave the page: the others still wait for it.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), patience)
		defer cancel()
		g.v = c.lookAround(ctx, x)
	})
	return g.v
}

// anew forgets what was said about a company, because something was just done there.
func (c *CRM) anew(company int64) {
	c.seen.Lock()
	defer c.seen.Unlock()
	for k := range c.seen.of {
		if strings.HasSuffix(k, "/"+itoa(int(company))) {
			delete(c.seen.of, k)
		}
	}
}

type paper struct {
	ID     int64   `json:"id"`
	Kind   string  `json:"kind"` // quote, invoice or cancellation
	Number string  `json:"number"`
	State  string  `json:"state"`
	Title  string  `json:"title"`
	Day    string  `json:"day"`
	Due    string  `json:"due"`
	Net    float64 `json:"net"` // euros
	Gross  float64 `json:"gross"`
	Paid   float64 `json:"paid"`
	SentAt string  `json:"sentAt"`
	Late   int     `json:"late"` // days
}

// account is what an app that writes invoices knows of a customer.
type account struct {
	Partner struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		CRM   string `json:"crm"`
		Party struct {
			Email string `json:"email"`
		} `json:"party"`
	} `json:"partner"`
	Papers []paper `json:"papers"`
}

type request struct {
	ID         int64    `json:"id"`
	Email      string   `json:"email"`
	Subject    string   `json:"subject"`
	Gist       string   `json:"gist"`
	Topic      string   `json:"topicTitle"`
	State      string   `json:"state"` // working, you: they wait for us. waiting: we wait for them
	Kinds      []string `json:"kinds"`
	WaitsSince string   `json:"waitsSince"`
	At         string   `json:"at"`
}

func (c *CRM) lookAround(ctx context.Context, x Company) Around {
	var (
		wg     sync.WaitGroup
		acc    account
		reqs   []request
		no, on error
		asks   = []string{}
	)
	books, _, has := c.tool(ctx, "getPartner")
	if has {
		asks = append(asks, "invoice")
		wg.Go(func() { acc, no = c.account(ctx, x) })
	}
	desk, find, ok := c.tool(ctx, "findRequests")
	if ok {
		asks = append(asks, "request")
		wg.Go(func() { reqs, on = c.requests(ctx, find, x) })
	}
	wg.Wait()
	pen, _, _ := c.tool(ctx, "createDocument")
	_, _, sends := c.tool(ctx, "sendDocument")
	a := Around{Says: []Saying{}, Things: []Thing{}, Writes: pen.Title, Sends: sends, Asks: asks, Missed: silent(no) || silent(on) || c.Agent.Away(ctx)}
	c.asks(ctx, &a, desk, reqs)
	if acc.Partner.ID != 0 {
		c.owes(ctx, &a, books, x, acc)
	}
	slices.SortStableFunc(a.Things, func(p, q Thing) int { return num(q.Care) - num(p.Care) })
	if n := len(a.Things); n > 6 {
		a.Things, a.More = a.Things[:6], n-6
	}
	return a
}

func num(b bool) int {
	if b {
		return 1
	}
	return 0
}

// account finds a customer in the app that writes the invoices: by our number for them, else by name.
// One who only sounds alike is somebody else.
func (c *CRM) account(ctx context.Context, x Company) (account, error) {
	var a account
	_, t, ok := c.tool(ctx, "getPartner")
	if !ok {
		return a, cell.ErrOff
	}
	if err := c.use(ctx, t, map[string]any{"crm": ref("company", x.ID), "name": x.Name}, &a); err != nil {
		c.hush(err, "invoices")
		return account{}, err
	}
	p := a.Partner
	if p.CRM == ref("company", x.ID) || p.CRM == "" && (strings.EqualFold(strings.TrimSpace(p.Name), x.Name) || x.Domain != "" && domain(p.Party.Email) == x.Domain) {
		return a, nil
	}
	return account{}, nil
}

// requests finds what people of a company have open at the service desk, by their addresses.
func (c *CRM) requests(ctx context.Context, tool string, x Company) ([]request, error) {
	keys := c.keysOf(ctx, x)
	if len(keys) > 5 {
		keys = keys[:5]
	}
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		out []request
		bad error
	)
	for _, k := range keys {
		in := map[string]any{"open": true, "limit": 50}
		if strings.Contains(k, "@") {
			in["email"] = k
		} else {
			in["text"] = "@" + k
		}
		wg.Go(func() {
			var l struct {
				Requests []request `json:"requests"`
			}
			if err := c.use(ctx, tool, in, &l); err != nil {
				c.hush(err, "requests")
				mu.Lock()
				defer mu.Unlock()
				bad = err
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for _, r := range l.Requests {
				// Somebody else may have written their address into a request of their own.
				if key(r.Email) == k && !slices.ContainsFunc(out, func(o request) bool { return o.ID == r.ID }) {
					out = append(out, r)
				}
			}
		})
	}
	wg.Wait()
	slices.SortFunc(out, func(p, q request) int { return strings.Compare(p.since(), q.since()) })
	return out, bad
}

// silent says whether an app gave no answer. That it does not know a customer is one.
func silent(err error) bool {
	var f *fault.Fault
	return err != nil && !errors.Is(err, cell.ErrOff) && !(errors.As(err, &f) && f.Code == "no-partner")
}

// hush keeps what went wrong in another app to the log: the page is whole without it.
func (c *CRM) hush(err error, what string) {
	if !silent(err) || errors.Is(err, auth.ErrAway) {
		return
	}
	c.Log.Info("another app did not say", "what", what, "error", err)
}

func (r request) since() string { return or(r.WaitsSince, r.At) }

// complaint says whether somebody is not content: by what the service desk took it for, or by its name.
func (r request) complaint() bool {
	for _, k := range r.Kinds {
		switch k {
		case "unhappy", "staff", "money", "danger", "law":
			return true
		}
	}
	s := strings.ToLower(r.Topic + " " + r.Subject + " " + r.Gist)
	return slices.ContainsFunc([]string{"reklam", "beschwer", "complain"}, func(w string) bool { return strings.Contains(s, w) })
}

// asks says what they wait for at the service desk, the longest first.
func (c *CRM) asks(ctx context.Context, a *Around, app agent.OtherApp, l []request) {
	var cross, wait []request
	for _, r := range l {
		t := Thing{Kind: "request", Title: cut(or(r.Gist, r.Subject), 160), URL: linkTo(app, "request", r.ID), Care: r.complaint()}
		since := c.since(ctx, r.since())
		switch {
		case t.Care:
			cross = append(cross, r)
			t.State = said(ctx, "Reklamation, offen "+since, "Complaint, open "+since)
		case r.State == "waiting":
			t.State = said(ctx, "Anfrage, wartet auf ihre Antwort", "Request, waiting for their reply")
		default:
			wait = append(wait, r)
			t.State = said(ctx, "Anfrage, wartet "+since+" auf euch", "Request, waiting for you "+since)
		}
		if t.Title == "" {
			t.Title = said(ctx, "Anfrage "+itoa(int(r.ID)), "Request "+itoa(int(r.ID)))
		}
		a.Things = append(a.Things, t)
	}
	if n := len(cross); n > 0 {
		r := cross[0]
		a.Upset = or(r.since(), store.Now())
		since := c.since(ctx, r.since())
		s := Saying{Kind: "request", URL: linkTo(app, "request", r.ID), Tip: said(ctx, "Klär das zuerst, alles andere kann warten.", "Sort this out first, everything else can wait.")}
		if n == 1 {
			s.Text = said(ctx, upper(since)+" ist eine Reklamation offen", "A complaint has been open "+since) + gist(r)
		} else {
			s.Text = said(ctx, inWords("de", n)+" Reklamationen sind offen, die älteste "+since+".", inWords("en", n)+" complaints are open, the oldest "+since+".")
		}
		a.Says = append(a.Says, s)
	}
	if n := len(wait); n > 0 {
		r := wait[0]
		since := c.since(ctx, r.since())
		s := Saying{Kind: "request", URL: linkTo(app, "request", r.ID)}
		if n == 1 {
			s.Text = said(ctx, upper(since)+" wartet eine Anfrage von dort auf Antwort", "A request of theirs has been waiting for a reply "+since) + gist(r)
		} else {
			s.Text = said(ctx, inWords("de", n)+" Anfragen von dort warten auf Antwort, die älteste "+since+".", inWords("en", n)+" requests of theirs are waiting for a reply, the oldest "+since+".")
		}
		a.Says = append(a.Says, s)
	}
}

// cross says whether a complaint of theirs is open, as far as whoever looks after them may see it: then
// no mail leaves without somebody's yes.
func (c *CRM) cross(ctx context.Context, x Company, sub string) bool {
	return c.seenBy(ctx, x, sub).Upset != ""
}

// seenBy is what the other apps say of a customer to one colleague, asked while nobody looks. What a step rests
// on is never more than that a complaint is open or a bill overdue: nothing else of it is told or kept.
func (c *CRM) seenBy(ctx context.Context, x Company, sub string) Around {
	p, err := c.Auth.Active(ctx, sub)
	if err != nil {
		return Around{}
	}
	p.Via, p.Lang = who.Auto, c.Lang()
	return c.around(who.With(ctx, p), x)
}

func gist(r request) string {
	g := strings.TrimRight(cut(or(r.Gist, r.Subject), 140), ". ")
	if g == "" {
		return "."
	}
	return ": " + g + "."
}

// owes says what they still have to pay, and how the last offers stand.
func (c *CRM) owes(ctx context.Context, a *Around, app agent.OtherApp, x Company, acc account) {
	a.URL = linkTo(app, "partner", acc.Partner.ID)
	deals, err := c.withOffers(ctx, app, x, acc.Papers)
	if err != nil {
		c.Log.Warn("offers of a company", "error", err)
	}
	late, first := 0, paper{}
	offers := 0
	for _, p := range acc.Papers {
		name := strings.TrimSpace(p.Number)
		link := linkTo(app, "document", p.ID)
		if p.Kind == "invoice" && p.State == "open" {
			left := cents(p.Gross - p.Paid)
			a.Owes += left
			t := Thing{Kind: "invoice", Amount: left, URL: link, Title: or(p.Title, said(ctx, "Rechnung", "Invoice")), Care: p.Late > 0}
			what := strings.TrimSpace(said(ctx, "Rechnung ", "Invoice ") + name)
			switch {
			case p.Late > 0:
				a.Late += left
				if late++; p.Late > first.Late {
					first = p
				}
				t.State = what + said(ctx, ", seit "+daysLate(ctx, p.Late)+" überfällig", ", "+daysLate(ctx, p.Late)+" overdue")
			case p.Due != "":
				t.State = what + said(ctx, ", fällig am "+c.dayOf(ctx, p.Due), ", due on "+c.dayOf(ctx, p.Due))
			default:
				t.State = what + said(ctx, ", offen", ", open")
			}
			a.Things = append(a.Things, t)
		}
		if p.Kind != "quote" {
			continue
		}
		var deal *Deal
		for i := range deals {
			if deals[i].Doc == app.Name+"/"+ref("document", p.ID) {
				deal = &deals[i]
			}
		}
		if offers++; offers > 2 && deal == nil || p.State == "declined" && p.Day < c.day(-90) {
			continue
		}
		t := Thing{Kind: "offer", Amount: cents(p.Net), URL: link, Title: or(p.Title, said(ctx, "Angebot", "Offer"))}
		if deal != nil {
			t.DealID = deal.ID
		}
		what := strings.TrimSpace(said(ctx, "Angebot ", "Offer ") + name)
		switch p.State {
		case "draft":
			t.State = said(ctx, "Entwurf eines Angebots, noch nicht gesendet", "Draft offer, not sent yet")
			if deal != nil {
				a.Says = append(a.Says, Saying{Kind: "offer", URL: link, Text: said(ctx, "Euer Angebot"+inQuotes(" „", p.Title, "“")+" liegt noch als Entwurf in "+app.Title+" und wartet darauf, dass es jemand abschickt.", "Your offer"+inQuotes(" “", p.Title, "”")+" is still a draft in "+app.Title+", waiting for somebody to send it.")})
			}
		case "sent":
			t.State = what + said(ctx, ", gesendet am "+c.dayOf(ctx, or(p.SentAt, p.Day)), ", sent on "+c.dayOf(ctx, or(p.SentAt, p.Day)))
		case "accepted":
			t.State = what + said(ctx, ", angenommen", ", accepted")
		case "declined":
			t.State = what + said(ctx, ", abgelehnt", ", declined")
		default:
			t.State = what
		}
		a.Things = append(a.Things, t)
	}
	if late == 0 {
		return
	}
	s := Saying{Kind: "invoice", URL: linkTo(app, "document", first.ID)}
	if late == 1 {
		s.Text = said(ctx, "Eine Rechnung über "+inEuros(ctx, a.Late)+" ist seit "+daysLate(ctx, first.Late)+" überfällig.", "An invoice of "+inEuros(ctx, a.Late)+" is "+daysLate(ctx, first.Late)+" overdue.")
	} else {
		s.URL = or(a.URL, s.URL)
		s.Text = said(ctx, inWords("de", late)+" Rechnungen sind überfällig, zusammen "+inEuros(ctx, a.Late)+".", inWords("en", late)+" invoices are overdue, "+inEuros(ctx, a.Late)+" together.")
	}
	// A complaint weighs more than money, money more than a question.
	i := 0
	for i < len(a.Says) && a.Says[i].Tip != "" {
		i++
	}
	a.Says = slices.Insert(a.Says, i, s)
}

// cents turns the euros other apps speak in into what we count in.
func cents(euros float64) int64 { return int64(math.Round(euros * 100)) }

// inEuros writes an amount out: 1.240 Euro, 412,30 Euro.
func inEuros(ctx context.Context, cents int64) string {
	de := who.From(ctx).Lang == "de"
	dot, comma := ",", "."
	if de {
		dot, comma = ".", ","
	}
	n := strconv.FormatInt(cents/100, 10)
	for i := len(n) - 3; i > 0; i -= 3 {
		n = n[:i] + dot + n[i:]
	}
	if r := cents % 100; r != 0 {
		n += comma + strconv.Itoa(int(r/10)) + strconv.Itoa(int(r%10))
	}
	return n + said(ctx, " Euro", " euros")
}

var numbers = map[string][]string{"de": {"Keine", "Eine", "Zwei", "Drei", "Vier", "Fünf", "Sechs", "Sieben", "Acht", "Neun", "Zehn", "Elf", "Zwölf"}, "en": {"No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"}}

// inWords is a number at the start of a sentence.
func inWords(lang string, n int) string {
	if w := numbers[lang]; n >= 0 && n < len(w) {
		return w[n]
	}
	return itoa(n)
}

func daysLate(ctx context.Context, n int) string {
	if n == 1 {
		return said(ctx, "einem Tag", "one day")
	}
	return said(ctx, itoa(n)+" Tagen", itoa(n)+" days")
}

// since says how long something lasts the way people do: seit gestern, seit Dienstag, seit 12 Tagen.
func (c *CRM) since(ctx context.Context, at string) string {
	t := store.Parse(at).In(c.Config.Zone)
	now := time.Now().In(c.Config.Zone)
	from := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	switch n := int(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Sub(from).Hours() / 24); {
	case n <= 0:
		return said(ctx, "seit heute", "since today")
	case n == 1:
		return said(ctx, "seit gestern", "since yesterday")
	case n < 7:
		return said(ctx, "seit "+weekdays["de"][t.Weekday()], "since "+weekdays["en"][t.Weekday()])
	default:
		return said(ctx, "seit "+itoa(n)+" Tagen", "for "+itoa(n)+" days")
	}
}

// dayOf writes a day out: 3. Januar.
func (c *CRM) dayOf(ctx context.Context, at string) string {
	t := store.Parse(at)
	if len(at) > 10 {
		t = t.In(c.Config.Zone)
	}
	if t.IsZero() {
		return at
	}
	return said(ctx, itoa(t.Day())+". "+germanMonths[t.Month()-1], t.Format("January 2"))
}

func upper(s string) string {
	r := []rune(s)
	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

// follow moves a deal along with the offer written for it, once for each step: out, accepted, declined.
// Whoever moves it elsewhere afterwards has the last word.
func (c *CRM) follow(ctx context.Context, d Deal, p paper) error {
	state, at := p.State, store.Now()
	if state == "sent" { // what they wrote since then is not answered by it
		at = c.wentAt(p)
	}
	type news struct {
		to       Stage
		kind     Kind
		dir      string
		what, of words.T
	}
	n, ok := map[string]news{
		"sent":     {Offer, Message, "us", words.T{De: "Angebot ist raus", En: "The offer is out"}, words.T{De: "Euer Angebot liegt vor.", En: "They have your offer."}},
		"accepted": {Won, Message, "them", words.T{De: "Angebot angenommen", En: "Offer accepted"}, words.T{De: "Sie haben das Angebot angenommen.", En: "They accepted the offer."}},
		"declined": {Lost, Note, "them", words.T{De: "Angebot abgelehnt", En: "Offer declined"}, words.T{De: "Sie haben das Angebot abgelehnt.", En: "They declined the offer."}},
	}[state]
	if !ok || d.Doc == "" {
		return nil
	}
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM x_offer WHERE deal_id=? AND doc=? AND state=?`, d.ID, d.Doc, state); n > 0 || err != nil {
		return err
	}
	if err := c.notToSend(ctx, d.Doc); err != nil {
		return err
	}
	ctx = act(auto(ctx), "followOffer", "Geschäft mit dem Angebot weiterbewegt", "Moved a deal along with its offer")
	err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		// Beside the log: taking the step back does not make it happen again.
		if _, n, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_offer (deal_id,doc,state) VALUES (?,?,?)`, d.ID, d.Doc, state); n == 0 || err != nil {
			return err
		}
		now, err := c.deal(ctx, d.ID)
		if err != nil {
			return err
		}
		store.Note(ctx, ref("company", now.CompanyID), now.Company)
		if _, err := c.DB.Insert(ctx, "moment", store.Set{"company_id": now.CompanyID, "kind": string(n.kind), "dir": n.dir, "at": at, "title": n.what.In(c.Lang()), "gist": n.what.In(c.Lang()) + ": " + now.Title, "source": "doc:" + d.Doc + ":" + state}); err != nil {
			return err
		}
		if now.Stage == Won || now.Stage == Lost || now.Stage.rank() >= n.to.rank() {
			return nil
		}
		if err := c.move(ctx, now, n.to, n.of.In(c.Lang())); err != nil {
			return err
		}
		return c.outdated(ctx, now.CompanyID)
	})
	if err != nil || state != "accepted" {
		return err
	}
	return c.Jobs.Add(ctx, "next", ref("company", d.CompanyID), nextIn{ID: d.CompanyID}, time.Time{})
}

// withOffers are a company's deals that have an offer in the other app, each moved to where its offer is.
func (c *CRM) withOffers(ctx context.Context, app agent.OtherApp, x Company, papers []paper) ([]Deal, error) {
	if err := c.offerFor(ctx, app, x, papers); err != nil {
		return nil, err
	}
	deals, err := c.dealsWhere(ctx, `WHERE d.company_id=? AND d.doc<>''`, x.ID)
	for _, d := range deals {
		for _, p := range papers {
			if p.Kind == "quote" && d.Doc == app.Name+"/"+ref("document", p.ID) {
				err = errors.Join(err, c.follow(ctx, d, p))
			}
		}
	}
	return deals, err
}

// offerFor keeps with a deal the offer somebody wrote for it in the other app itself, so that the deal moves
// along with it too. Only where there is no doubt: one deal under way, no offer of its own yet, and an offer that
// went out since it began. Taken back, it is not done again.
func (c *CRM) offerFor(ctx context.Context, app agent.OtherApp, x Company, papers []paper) error {
	open, err := c.dealsWhere(ctx, `WHERE d.company_id=? AND d.stage NOT IN ('won','lost')`, x.ID)
	if err != nil || len(open) != 1 || open[0].Doc != "" {
		return err
	}
	d, p := open[0], paper{}
	since := store.Parse(d.At).In(c.Config.Zone).Format(time.DateOnly)
	for _, q := range papers {
		if q.Kind == "quote" && (q.State == "sent" || q.State == "accepted") && q.Day >= since && q.Day >= p.Day {
			p = q
		}
	}
	doc := app.Name + "/" + ref("document", p.ID)
	if n, err := store.One[int](ctx, c.DB, `SELECT (SELECT count(*) FROM deal WHERE doc=?1)+(SELECT count(*) FROM x_offer WHERE deal_id=?2 AND doc=?1)`, doc, d.ID); p.ID == 0 || n > 0 || err != nil {
		return err
	}
	by := me(ctx)
	return c.DB.Do(act(auto(ctx), "followOffer", "Angebot zum Geschäft gefunden", "Found the offer for a deal"), func(ctx context.Context, _ *store.Tx) error {
		known := []string{"found"}
		if d.Stage.rank() >= Offer.rank() { // somebody said so already
			known = append(known, "sent")
		}
		for _, s := range known {
			if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_offer (deal_id,doc,state) VALUES (?,?,?)`, d.ID, doc, s); err != nil {
				return err
			}
		}
		store.Note(ctx, ref("company", x.ID), x.Name)
		s := store.Set{"doc": doc, "doc_by": by}
		if net := cents(p.Net); d.Amount == nil && net > 0 {
			s["amount"], s["per"] = net, string(Once)
		}
		return c.DB.Update(ctx, "deal", d.ID, s)
	})
}

// offersOut looks each night how the offers under way stand, in the name of whoever wrote them or looks
// after the customer, as long as they are signed in. When somebody looks at the customer it is seen at once.
func (c *CRM) offersOut(ctx context.Context) error {
	if c.use == nil {
		return nil
	}
	type sent struct {
		ID int64  `json:"id"`
		By string `json:"by" db:"doc_by"`
	}
	l, err := store.All[sent](ctx, c.DB, `SELECT id, doc_by FROM deal WHERE doc<>'' AND stage NOT IN ('won','lost')`)
	if err != nil {
		return err
	}
	for _, s := range l {
		d, err := c.deal(ctx, s.ID)
		if err != nil {
			continue
		}
		for _, sub := range slices.Compact([]string{s.By, d.Owner}) {
			p, err := c.Auth.Active(ctx, sub)
			if err != nil {
				continue
			}
			p.Via, p.Lang = who.Auto, c.Lang()
			doc, err := c.docOf(who.With(ctx, p), d.Doc)
			if err != nil {
				c.hush(err, "an offer")
				continue
			}
			if err := c.follow(ctx, d, doc); err != nil {
				return err
			}
			break
		}
	}
	return c.offersElsewhere(ctx)
}

// offersElsewhere looks whether deals without an offer have one in the other app by now.
func (c *CRM) offersElsewhere(ctx context.Context) error {
	xs, err := store.All[Company](ctx, c.DB, companyCols+`WHERE (SELECT count(*) FROM deal WHERE company_id=c.id AND stage NOT IN ('won','lost'))=1
		AND EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage NOT IN ('won','lost') AND doc='') ORDER BY c.id DESC LIMIT 500`)
	if err != nil {
		return err
	}
	for _, x := range xs {
		p, err := c.Auth.Active(ctx, c.keeper(ctx, x))
		if err != nil {
			continue
		}
		p.Via, p.Lang = who.Auto, c.Lang()
		if err := c.lookElsewhere(who.With(ctx, p), x); err != nil {
			c.hush(err, "an offer")
		}
	}
	return ctx.Err()
}

func (c *CRM) lookElsewhere(ctx context.Context, x Company) error {
	app, _, ok := c.tool(ctx, "getPartner")
	if !ok {
		return nil
	}
	asking, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	acc, err := c.account(asking, x)
	if err != nil {
		return nil // said in the log already
	}
	_, err = c.withOffers(ctx, app, x, acc.Papers)
	return err
}

// wentAt is when an offer left: the moment or the day the other app names, never later than now.
func (c *CRM) wentAt(p paper) string {
	for _, s := range []string{p.SentAt, p.Day} {
		at, err := time.Parse(time.RFC3339, s)
		if err != nil {
			if at, err = time.ParseInLocation(time.DateOnly, s, c.Config.Zone); err != nil {
				continue
			}
			at = at.Add(12 * time.Hour)
		}
		return min(store.Time(at), store.Now())
	}
	return store.Now()
}

// docOf asks how a paper stands in the app it was written in.
func (c *CRM) docOf(ctx context.Context, doc string) (paper, error) {
	app, at, _ := strings.Cut(doc, "/")
	id := number(at, "document/")
	if c.use == nil || id == 0 {
		return paper{}, cell.ErrOff
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	var d paper
	if err := c.use(ctx, app+"_getDocument", map[string]any{"id": id}, &d); err != nil {
		return d, fmt.Errorf("%s_getDocument: %w", app, err) // that app itself says only what it does not know
	}
	return d, nil
}

// exact writes cents as the euros other apps take, without a detour over a fraction.
func exact(cents int64) json.Number {
	s := strconv.FormatInt(cents, 10)
	for len(s) < 3 {
		s = "0" + s
	}
	return json.Number(s[:len(s)-2] + "." + s[len(s)-2:])
}

// inQuotes is a name in its marks, or nothing where there is none.
func inQuotes(open, name, end string) string {
	if name == "" {
		return ""
	}
	return open + name + end
}
