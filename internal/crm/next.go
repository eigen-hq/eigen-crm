package crm

import (
	"context"
	_ "embed"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

//go:embed next.md
var nextPrompt string

// Kinds of prepared steps that are the person's own to do. A mail has the
// operation sendMail instead, which its yes runs.
const (
	stepCall   = "call"
	stepLetter = "letter"
	stepTask   = "task"
	stepBrief  = "brief" // what to know before a meeting
)

type step struct {
	Do      string   `json:"do" jsonschema:"mail, call, meeting, letter, offer, task or nothing"`
	Title   string   `json:"title"`
	Why     string   `json:"why"`
	Without string   `json:"without"`
	Rank    int      `json:"rank" jsonschema:"5 to 1"`
	To      []string `json:"to" jsonschema:"mail addresses, or for a call the person's name; only people of this company"`
	Cc      []string `json:"cc"`
	Subject string   `json:"subject" jsonschema:"empty for an answer in the same thread"`
	Text    string   `json:"text" jsonschema:"the mail or letter"`
	ReplyTo int      `json:"replyTo" jsonschema:"the number of the text it answers, 0: none"`
	Points  []string `json:"points" jsonschema:"for a call or task: what to say or do, one short sentence each, at most five"`
	Start   string   `json:"start" jsonschema:"for a meeting whose time was agreed: when, in UTC (RFC 3339)"`
	Minutes int      `json:"minutes"`
	Place   string   `json:"place"`
	Again   string   `json:"again" jsonschema:"for nothing: the day to look again, 2026-01-31, or empty"`
	Lines   []ware   `json:"lines" jsonschema:"only for offer: what they get, one line for each thing"`
	Papers  []int64  `json:"papers" jsonschema:"for a mail: the numbers of our papers that go along, out of the list of them; mostly none"`
	Missing []string `json:"missing" jsonschema:"for a mail: papers they asked us for that are not on that list, each in one to three words, such as: product sheet; mostly none"`
	Promise int64    `json:"promise" jsonschema:"the number of our open promise this step keeps, from the list; 0: none"`
	Later   string   `json:"later" jsonschema:"only with missing: the whole mail once more as it reads when that cannot go along now, honest about it"`
}

// Doable is the input of a step that is the person's own, for its card.
type Doable struct {
	CompanyID int64    `json:"companyId"`
	Who       string   `json:"who,omitempty"`
	Phone     string   `json:"phone,omitempty"`
	Points    []string `json:"points"`
	Text      string   `json:"text,omitempty"`
	Address   string   `json:"address,omitempty"`
	MomentID  int64    `json:"momentId,omitempty"`
	PromiseID int64    `json:"promiseId,omitempty"` // it is kept with this
	Said      string   `json:"said,omitempty"`      // what came of it, in the person's words
	Missed    []string `json:"missed,omitempty"`    // when nobody picked up
}

func (c *CRM) stepping() {
	jobs.Handle(c.Jobs, "next", 2, 6, c.next)
	jobs.Handle(c.Jobs, "brief", 1, 4, c.brief)
	c.Jobs.Daily("day", 6, -1, c.morning)
	type prepare struct {
		CompanyID int64  `json:"companyId"`
		What      string `json:"what,omitempty" jsonschema:"what it should do, in the person's words; empty: whatever matters most now"`
	}
	op.Add(c.R, op.Op{Name: "prepareNext", Kind: op.Write, Title: words.T{De: "Nächsten Schritt angestoßen", En: "Asked for the next step"}, Does: words.T{De: "Nächsten Schritt vorbereiten", En: "Prepare the next step"},
		About: "Has the next step with a company worked out in the background and laid on the desk. For many companies at once or when the person does not wait for it; in a conversation write the mail yourself with sendMail instead."},
		func(ctx context.Context, in prepare) (Done, error) {
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Done{}, err
			}
			if in.What == "" {
				if err := c.reachable(ctx, x); err != nil {
					return Done{}, err
				}
			}
			store.Note(ctx, ref("company", x.ID), x.Name)
			return done, c.Jobs.Add(ctx, "next", ref("company", x.ID), nextIn{ID: x.ID, Asked: true, What: in.What, By: me(ctx)}, time.Time{})
		})
}

type nextIn struct {
	ID    int64  `json:"id"`
	Asked bool   `json:"asked,omitempty"`
	What  string `json:"what,omitempty"`
	By    string `json:"by,omitempty"` // who asked: it goes to them
	// Promise is one a colleague made who does not look after this customer: the step for it is theirs.
	Promise int64 `json:"promise,omitempty"`
}

// reasons says why something should happen with a company now. A rule finds
// them, so no model is asked where there is nothing to do.
// upset is since when a complaint of theirs is open and nobody has talked to them: it goes before any sale.
func (c *CRM) reasons(ctx context.Context, x Company, w Whole, a Around) (out []string, rank int) {
	add := func(r int, s string) { out, rank = append(out, s), max(rank, r) }
	today := c.day(0)
	quiet := c.quiet(ctx)
	var last, mine *Moment
	spoken := false
	for i := range w.Moments {
		m := &w.Moments[i]
		if strings.HasPrefix(m.Thread, "ics:") || m.Many != 0 {
			continue // goes with a time they picked or to many at once, and waits for nothing
		}
		if m.Kind == Call || m.Kind == Meeting {
			spoken = true
		}
		if m.Kind == Asked && spoken {
			continue // somebody has talked to them since
		}
		if m.Kind == Mail || m.Kind == Message || m.Kind == Asked {
			if last == nil {
				last = m
			}
			if m.Dir == "us" && mine == nil {
				mine = m
			}
		}
	}
	since := func(m *Moment) int { return int(time.Since(store.Parse(m.At)).Hours() / 24) }
	for i := range w.Moments {
		m := &w.Moments[i]
		if m.Dir == "none" || m.Many != 0 { // our own note, a call nobody answered, or one mail to many
			continue
		}
		if m.Back != nil && since(m) < 14 {
			add(5, "Our mail of "+day(m.At)+" ("+m.Title+") did not reach "+strings.Join(m.Back.To, ", ")+": "+m.Back.says()+". Nobody there has read it.")
			return out, rank
		}
		break // they were spoken to since
	}
	keeper := c.keeper(ctx, x)
	for _, p := range w.Promises {
		if p.State == Open && p.Ours && p.Due != "" && p.Due <= c.day(1) && (p.Owner == "" || p.Owner == keeper) {
			add(5, "We promised: "+p.Text+", due "+p.Due+". (Open promise "+strconv.FormatInt(p.ID, 10)+")")
		}
	}
	if a.Upset != "" && !talkedSince(w, a.Upset) {
		return append([]string{"A complaint of theirs is open since " + day(a.Upset) + ", and nobody has talked to them since. It comes first: call them, ask how it stands and listen. Sell nothing today. Everything else waits until they are content."}, out...), 5
	}
	d, open := c.openDeal(ctx, x.ID)
	if open && d.RestUntil > today { // it rests, until they write themselves
		if last != nil && last.Dir == "them" && since(last) < 45 && last.At > c.restsSince(ctx, d) {
			add(5, "They wrote last and have no answer yet, "+itoa(since(last))+" days now.")
		}
		return out, rank
	}
	sells := open && a.Upset == ""
	if at := c.drafted(ctx, d); at != "" && (last == nil || last.Dir == "us" || last.At < at) {
		add(4, "An offer for them was written on "+day(at)+" and still waits as a draft in the app for offers. It has to be checked and sent there, a task.")
	} else if last != nil && last.Dir == "them" && since(last) < 45 {
		add(5, "They wrote last and have no answer yet, "+itoa(since(last))+" days now.")
	}
	for _, p := range w.Promises {
		if p.State == Open && !p.Ours && p.Due != "" && p.Due < today {
			add(3, "They promised: "+p.Text+", it was due "+p.Due+" and nothing came.")
		}
	}
	if p := c.unfinished(ctx, x, w); p != nil {
		add(4, "In our own old list stands: „"+p.Quote+"“. As far as we know nobody has done it yet: propose a day for it. (Open promise "+itoa(int(p.ID))+")")
	}
	if tried, _ := c.tries(ctx, x.ID); len(tried) >= enough {
		add(4, "We called "+itoa(len(tried))+" times and nobody picked up, last on "+day(tried[len(tried)-1])+". Another call is not the way: write a few lines, or a letter where a mail is not allowed.")
	}
	if sent, posted := c.letter(w); sells {
		switch {
		case d.RestUntil != "":
			add(3, "We let it rest until "+d.RestUntil+". That day has come.")
		case d.Stage == Found:
			add(2, "They are new: found and chosen, and never heard from us.")
		case len(w.Ahead) > 0:
		case posted:
			add(2, "Our letter of "+sent+" has no answer. A letter is easily put aside: come back to it once, in a way that is allowed, and let go after that.")
		case last != nil && last.Dir == "us" && since(last) >= quiet:
			// Twice is enough: then one lets go in a friendly way.
			if n := unanswered(w); n <= 3 {
				add(3, "We wrote last, "+itoa(since(last))+" days ago, and they have not answered. That was our mail number "+itoa(n)+" without an answer.")
			}
		case d.CloseOn != "" && d.CloseOn <= c.day(2):
			add(4, "They wanted to decide by "+d.CloseOn+".")
		}
	}
	for i := range w.Moments {
		if m := &w.Moments[i]; (m.Kind == Meeting || m.Kind == Call) && m.Dir != "none" && since(m) <= 2 && (mine == nil || mine.At < m.At) && sells {
			add(4, "There was a "+string(m.Kind)+" on "+day(m.At)+" and nobody has written since.")
			break
		}
	}
	if len(out) == 0 && sells && len(w.Ahead) == 0 && unanswered(w) <= 3 {
		if o, err := c.outlook(ctx, whom{}); err == nil {
			for _, s := range o.Stuck {
				if s.Deal.ID == d.ID {
					add(2, "The deal stands at this stage for "+itoa(s.Days)+" days, usually it is "+itoa(s.Usual)+". Find in the texts what they were waiting for, and take that up. Do not say how long it has been.")
				}
			}
		}
	}
	return out, rank
}

// unanswered is how many mails of ours in a row have no answer.
func unanswered(w Whole) (n int) {
	for _, m := range w.Moments {
		if m.Kind != Mail && m.Kind != Message && m.Kind != Asked || strings.HasPrefix(m.Thread, "ics:") || m.Many != 0 {
			continue
		}
		if m.Dir != "us" {
			break
		}
		n++
	}
	return n
}

// talkedSince says whether we got in touch with them after a time.
func talkedSince(w Whole, at string) bool {
	return slices.ContainsFunc(w.Moments, func(m Moment) bool {
		return m.At > at && (m.Dir == "us" || m.Dir == "both") && m.Many == 0 && !strings.HasPrefix(m.Thread, "ics:")
	})
}

// letter is the one letter of ours nobody has answered, once it had two weeks. After a second one lets go.
func (c *CRM) letter(w Whole) (string, bool) {
	var at []string
	for _, m := range w.Moments {
		if m.Dir == "none" {
			continue
		}
		if m.Kind != Letter || m.Dir != "us" {
			break
		}
		at = append(at, m.At)
	}
	if len(at) != 1 || time.Since(store.Parse(at[0])) < 14*24*time.Hour {
		return "", false
	}
	return day(at[0]), true
}

// next works out the next step with a company and lays it on the desk.
func (c *CRM) next(ctx context.Context, in nextIn) error {
	x, err := c.company(ctx, in.ID)
	if err != nil {
		return nil
	}
	w, err := c.whole(ctx, companyID{ID: x.ID})
	if err != nil {
		return err
	}
	if in.Promise == 0 && !in.Asked {
		if err := c.owed(ctx, x, w); err != nil {
			return err
		}
	}
	if !in.Asked && !slices.ContainsFunc(w.Contact.Ways, func(y Way) bool { return y.May != "no" }) {
		return nil // they do not want to hear from us
	}
	why, rank := c.reasons(ctx, x, w, Around{})
	var a Around
	if len(why) > 0 && in.Promise == 0 { // what other apps know is asked only where a step would follow
		if a = c.seenBy(ctx, x, or(in.By, c.keeper(ctx, x))); a.Upset != "" && !in.Asked {
			why, rank = c.reasons(ctx, x, w, a)
		}
	}
	if in.Promise != 0 {
		p, err := c.promise(ctx, in.Promise)
		if err != nil || p.State != Open || p.CompanyID != x.ID {
			return nil
		}
		in.By = p.Owner
		why, rank = []string{"We promised: " + p.Text + ", due " + p.Due + ". (Open promise " + strconv.FormatInt(p.ID, 10) + ") " + c.somebody(ctx, p.Owner) + " does it: prepare exactly this for them, nothing else."}, 5
	}
	if in.Asked {
		why, rank = append(why, "Someone here asked for it."+strings.TrimSuffix(" What they want: "+in.What, " What they want: ")), max(rank, 4)
	}
	if len(why) == 0 {
		if d, open := c.openDeal(ctx, x.ID); open && d.RestUntil <= c.day(0) && unanswered(w) > 3 {
			return c.looked(ctx, x, words.T{De: "Drei Nachfragen blieben ohne Antwort. Von selbst schreibe ich nicht noch einmal.", En: "Three reminders stayed without an answer. I will not write again by myself."}.Both())
		}
		return nil
	}
	if !in.Asked && rank < 5 && x.Source != "search" && c.enough(ctx, x) {
		return nil // it is looked at again tomorrow; whom they just picked they want to hear of
	}
	ctx = act(auto(ctx), "prepare", "Nächsten Schritt vorbereitet", "Prepared the next step")
	know, err := c.situation(ctx, x, 0)
	if err != nil {
		return err
	}
	var t strings.Builder
	t.WriteString("Why something should happen now:\n- " + strings.Join(why, "\n- ") + "\n\nWhat the CRM knows:\n" + know)
	if a.Late > 0 {
		t.WriteString("\nAn invoice of theirs is overdue. A mail or call to them does not act as if it were not: one friendly half sentence or point, without amount, number or pressure.\n")
	}
	t.WriteString("\nHow one may approach them:\n")
	for _, k := range w.Contact.Ways {
		t.WriteString("- " + string(k.Kind) + ": " + k.May + ". " + k.Why + "\n")
	}
	if app, ok := c.writes(ctx, x, in.By); ok {
		if d, _ := c.openDeal(ctx, x.ID); c.drafted(ctx, d) == "" {
			t.WriteString("\nAn offer can be written in " + app + " with one yes.\n")
		}
	}
	if l, ok := c.picksWith(ctx, x); ok {
		t.WriteString("\nWhere they pick a time to talk with " + l.Name + " themselves: " + l.URL + "\n")
	}
	texts, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND (m.text<>'' OR m.files LIKE '%"id":%') AND m.state IN ('here','sent','leaving') AND m.at<=? ORDER BY m.at DESC LIMIT 6`, x.ID, store.Now())
	if err != nil {
		return err
	}
	if err := c.knownFiles(ctx, texts); err != nil {
		return err
	}
	papers, err := c.shelf(ctx)
	if err != nil {
		return err
	}
	t.WriteString(shelfFor(papers))
	t.WriteString("\nThe last texts, newest first:\n")
	left := allAsked / 2
	for i, m := range texts {
		t.WriteString("\n--- " + itoa(i+1) + ". " + c.head(ctx, m) + "\n" + cut(m.Text, 5000) + "\n")
		for _, a := range m.Files {
			if w := slices.IndexFunc(m.Words, func(w Words) bool { return w.File == a.ID }); w >= 0 {
				t.WriteString(m.Words[w].told(m.Dir, wordsAsked/3, &left))
			} else {
				t.WriteString("[a file came with it: " + tame(a.Name, 80) + "]\n") // what went out once is not sent again
			}
		}
	}
	s, err := ai.Ask[step](ctx, c.AI, ai.Req{What: "next", Effort: "medium", Msgs: []ai.Msg{{Role: "system", Text: strings.ReplaceAll(c.fill(ctx, nextPrompt), "{{learned}}", c.taught(ctx, x.ID))}, {Role: "user", Text: t.String()}}})
	if err != nil {
		return err
	}
	newest := func() int64 {
		n, _ := store.One[int64](ctx, c.DB, `SELECT coalesce(max(id),0) FROM proposal`)
		m, _ := store.One[int64](ctx, c.DB, `SELECT coalesce(max(id),0) FROM moment`)
		return n + m
	}
	was := newest()
	if err := c.lay(ctx, x, w, texts, papers, s, rank, in); err != nil || newest() != was || in.Promise != 0 {
		return err
	}
	return c.looked(ctx, x, s.Why) // nothing came of it: the page says why
}

// enough says whether so much lies on somebody's desk already that more would only weigh on it, such
// as after a list with hundreds of open deals came in.
func (c *CRM) enough(ctx context.Context, x Company) bool {
	n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE state='open' AND by_sub='' AND for_sub=? AND ref LIKE 'company/%'`, c.keeper(ctx, x))
	return n >= 12
}

// lay turns the model's step into a card, and checks it on the way: only
// people of this company, only ways that are allowed.
func (c *CRM) lay(ctx context.Context, x Company, w Whole, texts []Moment, papers []Paper, s step, rank int, in nextIn) error {
	asked := in.Asked
	may := func(k Kind) bool {
		for _, y := range w.Contact.Ways {
			if y.Kind == k {
				return y.May != "no"
			}
		}
		return false
	}
	theirs := func(list []string) (out []string) {
		for _, a := range list {
			a = strings.ToLower(strings.TrimSpace(a))
			if slices.ContainsFunc(w.People, func(p Person) bool { return p.Left != "" && (contains(p.Mails, a) || strings.EqualFold(p.Name, a)) }) {
				continue
			}
			ok := x.Domain != "" && domain(a) == x.Domain
			for _, p := range w.People {
				ok = ok || contains(p.Mails, a) || strings.EqualFold(p.Name, a) && len(p.Mails) > 0
				if strings.EqualFold(p.Name, a) && len(p.Mails) > 0 {
					a = p.Mails[0]
				}
			}
			for _, p := range w.People {
				ok = ok && !(contains(p.Mails, a) && c.hasLeft(ctx, p.ID))
			}
			if ok && strings.Contains(a, "@") && !c.deadEnd(ctx, a) {
				out = append(out, a)
			}
		}
		return out
	}
	p := desk.Proposal{Title: s.Title, Why: s.Why, Without: s.Without, Ref: ref("company", x.ID), Rank: max(1, min(5, s.Rank)), For: c.keeper(ctx, x)}
	if in.By != "" {
		p.For = in.By
	}
	if asked {
		p.Rank = 5
	} else if rank < p.Rank {
		p.Rank = rank
	}
	if in.Promise != 0 {
		p.Ref, p.Rank = ref("promise", in.Promise), 5
	}
	keeps := int64(0) // the promise this step keeps
	for _, q := range w.Promises {
		if q.State == Open && q.Ours && (q.ID == in.Promise || in.Promise == 0 && q.ID == s.Promise) {
			keeps = q.ID
			p.Why = strings.TrimSpace(c.toldBy(ctx, q, p.For) + " " + p.Why)
		}
	}
	whole := true // nothing they asked for is still to be found
	asks := false // on our website: whose address that is, nobody has checked
	if len(texts) > 0 && texts[0].Kind == Asked {
		p.For = c.taker(ctx, x.Owner)
	}
	if q := c.unfinished(ctx, x, w); keeps == 0 && q != nil && rank == 4 {
		keeps = q.ID
	}
	mine := Doable{CompanyID: x.ID, PromiseID: keeps, Points: s.Points, Text: s.Text, Phone: x.Phone, Address: strings.TrimSpace(x.Name + "\n" + x.Street + "\n" + x.Zip + " " + x.City)}
	var people []Person
	people = append(people, w.People...)
	if len(s.To) > 0 {
		for _, q := range people {
			if strings.EqualFold(q.Name, s.To[0]) || contains(q.Mails, strings.ToLower(s.To[0])) {
				mine.Who, mine.Phone = q.Name, or(q.Call, x.Phone)
			}
		}
	}
	var input any = mine
	switch s.Do {
	case "mail", "meeting":
		m := mailIn{CompanyID: x.ID, PromiseID: keeps, To: theirs(s.To), Cc: theirs(s.Cc), Subject: s.Subject, Text: strings.TrimSpace(s.Text)}
		if s.ReplyTo >= 1 && s.ReplyTo <= len(texts) && (texts[s.ReplyTo-1].Kind == Mail || texts[s.ReplyTo-1].Kind == Asked) {
			t := texts[s.ReplyTo-1]
			m.ReplyTo, asks = t.ID, t.Kind == Asked
			m.Subject = or(m.Subject, c.answering(t))
			if len(m.To) == 0 && t.Dir == "them" && t.Heads.From.Address != "" {
				m.To = []string{t.Heads.From.Address}
			}
		}
		if m.Text == "" || len(m.To) == 0 || !may(Mail) {
			return nil
		}
		if s.Do == "meeting" && !store.Parse(s.Start).IsZero() && store.Parse(s.Start).After(time.Now()) {
			m.Meeting = &Meet{Title: or(s.Subject, x.Name), Start: op.Time(s.Start), Minutes: s.Minutes, Place: s.Place}
		}
		m.FileIDs, m.Missing = along(papers, s)
		if whole = len(m.Missing) == 0; !whole {
			m.Later = strings.TrimSpace(s.Later)
		}
		p.Op, p.Kind, input = "sendMail", "sendMail", m
	case "call":
		if !may(Call) {
			return nil
		}
		p.Kind = stepCall
		if len(texts) > 0 && texts[0].Kind == Asked { // one reads their words before one calls
			mine.MomentID = texts[0].ID
			input = mine
		}
	case "letter":
		if !may(Letter) || strings.TrimSpace(s.Text) == "" {
			return nil
		}
		p.Kind = stepLetter
	case "offer", "task":
		if o, ok := c.offerFrom(ctx, x, s, texts); ok && s.Do == "offer" {
			if _, ok := c.writes(ctx, x, in.By); ok {
				p.Op, p.Kind, input = stepOffer, stepOffer, o
				break
			}
		}
		if s.Do == "offer" && len(mine.Points) == 0 {
			for _, l := range s.Lines {
				mine.Points = append(mine.Points, strings.TrimSpace(l.Title))
			}
		}
		p.Kind = stepTask
		for _, q := range w.Promises {
			if q.State == Open && q.Ours && q.Due != "" && q.Due <= c.day(1) && !asked && keeps == 0 {
				keeps = q.ID
			}
		}
		mine.PromiseID = keeps
		input = mine
	default:
		if t := store.Parse(s.Again); t.After(time.Now()) {
			return c.Jobs.Add(ctx, "next", ref("company", x.ID), nextIn{ID: x.ID}, t.Add(6*time.Hour))
		}
		return nil
	}
	p.Input, _ = json.Marshal(input)
	cross := p.Op == "sendMail" && c.alone(ctx, c.R.Get("sendMail")) && c.cross(ctx, x, p.For)
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		// One step per company. What a person asked for in a talk is theirs and stays.
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state='open' AND ref=? AND by_sub='' AND kind<>?`, store.Now(), p.Ref, stepBrief); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_looked WHERE company_id=?`, x.ID); err != nil {
			return err
		}
		store.Note(ctx, p.Ref, x.Name)
		if p.Op == "sendMail" && whole && !asked && !asks && c.alone(ctx, c.R.Get("sendMail")) && w.Contact.Basis == Answer && rank >= 3 && !cross {
			_, err := c.R.Run(op.Granted(ctx), "sendMail", p.Input)
			return err
		}
		p, err := c.Desk.Propose(ctx, p)
		if err != nil || !asked {
			return err
		}
		_, _, err = c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_asked (proposal_id) VALUES (?)`, p.ID)
		return err
	})
}

// outdated takes prepared steps off the desk that a new mail of theirs overtook.
// What someone said yes to for later does not leave now: it is back with the reason.
func (c *CRM) outdated(ctx context.Context, company int64) error {
	if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND ref=? AND by_sub='' AND kind<>?`, store.Now(), ref("company", company), stepBrief); err != nil {
		return err
	}
	said := words.T{De: "Inzwischen haben sie geschrieben, deshalb ist das noch nicht raus.", En: "They have written in the meantime, so this has not gone out yet."}.Both()
	_, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='open', until='', why=trim(why||' '||?) WHERE state='timed' AND ref=?`, said, ref("company", company))
	return err
}

// taught is what people changed and declined lately: the next draft learns from it.
// Where mails go out without a yes it learns from this company alone: what stands in a mail to another
// customer must not end up in theirs.
func (c *CRM) taught(ctx context.Context, company int64) string {
	where, args := "", []any{}
	if c.DB.Setting(ctx, "alone", "ask") == "answers" {
		where, args = " AND ref=?", []any{ref("company", company)}
	}
	type said struct {
		Title  string `json:"title"`
		Answer string `json:"answer"`
	}
	var b strings.Builder
	if s, _ := store.All[said](ctx, c.DB, `SELECT title, answer FROM proposal WHERE state='no' AND answer<>''`+where+` ORDER BY decided_at DESC LIMIT 12`, args...); len(s) > 0 {
		b.WriteString("\nWhat they declined lately, and why. Do not make the same mistake again:\n")
		for _, x := range s {
			b.WriteString("- " + x.Title + ": " + cut(x.Answer, 300) + "\n")
		}
	}
	if len(args) > 0 {
		where, args = " AND company_id=?", []any{company}
	}
	if s, _ := store.All[string](ctx, c.DB, `SELECT text FROM moment WHERE dir='us' AND kind='mail' AND state='sent' AND thread NOT LIKE 'ics:%' AND thread NOT LIKE 'many:%' AND length(text) BETWEEN 120 AND 1500`+where+` ORDER BY at DESC LIMIT 4`, args...); len(s) > 0 {
		b.WriteString("\nMails they sent lately. Write the way they do:\n")
		for _, x := range s {
			b.WriteString("---\n" + cut(x, 900) + "\n")
		}
	}
	return b.String()
}

// morning looks at every company where a day makes a difference.
func (c *CRM) morning(ctx context.Context) error {
	if err := c.leftBoxes(ctx); err != nil {
		return err
	}
	if err := c.belongs(ctx); err != nil {
		return err
	}
	for _, look := range []func(context.Context) error{c.foresee, c.contracts, c.silent, c.quietOnes} {
		if err := look(ctx); err != nil {
			return err
		}
	}
	ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM company WHERE id IN (SELECT company_id FROM deal WHERE stage NOT IN ('won','lost')) OR id IN (SELECT company_id FROM promise WHERE state='open' AND due<>'' AND due<=?)
		OR id IN (SELECT p.company_id FROM promise p JOIN moment m ON m.id=p.moment_id WHERE p.state='open' AND p.ours AND p.due='' AND m.source LIKE 'list:%')`, c.day(1))
	if err != nil {
		return err
	}
	for _, id := range ids {
		// A step that waits already stays as it is, unless something came up that goes before it.
		if ps, _ := store.All[desk.Proposal](ctx, c.DB, `SELECT id, kind, for_sub, by_sub, at FROM proposal WHERE ref=? AND state IN ('open','timed') AND kind<>?`, ref("company", id), stepBrief); len(ps) > 0 && !c.overtaken(ctx, id, ps) {
			continue
		}
		if err := c.Jobs.Add(ctx, "next", ref("company", id), nextIn{ID: id}, time.Time{}); err != nil {
			return err
		}
	}
	return c.meetings(ctx)
}

type briefing struct {
	Points []string `json:"points" jsonschema:"what to know and what to ask, most important first, one short sentence each, at most four"`
	Aim    string   `json:"aim" jsonschema:"what this meeting should end with, in one sentence"`
}

const briefPrompt = `Someone at {{company}} meets a company soon and has one minute to prepare. Tell them what a very good assistant would say on the way there: what was said last, what is open, what matters to the people they meet, what to ask, what not to forget (above all what we promised). Only what stands below. Beside your points they see by themselves who comes, what was said last and which promises are open: do not repeat those, say what follows from them. In {{lang}}, short sentences, names instead of roles. Today is {{today}}.

About {{company}}:
{{about}}`

// brief prepares a meeting.
func (c *CRM) brief(ctx context.Context, in one) error {
	m, err := c.moment(ctx, in.ID)
	if err != nil || m.State == "off" {
		return nil
	}
	x, err := c.company(ctx, m.CompanyID)
	if err != nil {
		return nil
	}
	if time.Now().After(store.Parse(m.At)) {
		return nil
	}
	know, err := c.situation(ctx, x, 0)
	if err != nil {
		return err
	}
	at := store.Parse(m.At).In(c.Config.Zone)
	begins := at.Format("Monday, 2006-01-02 15:04")
	if m.onlyDay() {
		begins = store.Parse(m.At).Format("Monday, 2006-01-02") + ", no hour agreed yet"
	}
	b, err := ai.Ask[briefing](ctx, c.AI, ai.Req{What: "brief", Effort: "low", Msgs: []ai.Msg{{Role: "system", Text: c.fill(ctx, briefPrompt)}, {Role: "user", Text: "The meeting: " + m.Title + ", " + begins + ", " + m.Place + "\n\n" + know}}})
	if err != nil && time.Until(at) > 2*time.Hour {
		return err // it is tried again; close to the meeting, what is counted has to do
	}
	ctx = act(auto(ctx), "prepare", "Termin vorbereitet", "Prepared a meeting")
	store.Note(ctx, ref("company", x.ID), x.Name)
	raw, _ := json.Marshal(Doable{CompanyID: x.ID, Points: b.Points, MomentID: m.ID, Address: m.Place})
	_, err = c.Desk.Propose(ctx, desk.Proposal{Kind: stepBrief, Input: raw, Title: words.T{De: "Dein Termin mit " + x.Name, En: "Your meeting with " + x.Name}.Both(), Why: b.Aim, Ref: ref("moment", m.ID), For: c.whoGoes(ctx, m), Rank: 4})
	return err
}

// decided does what follows from a yes: a call someone made, a letter they
// posted and a promise they kept are part of the story too.
func (c *CRM) decided(ctx context.Context, p desk.Proposal) error {
	if p.Kind == stepDouble {
		return c.soonDouble(ctx) // the next one, if there is one
	}
	if p.Op == "sendToMany" {
		return c.manyDecided(ctx, p)
	}
	if p.State != "done" || p.Op != "" {
		return nil
	}
	if p.Kind == stepAfter || p.Kind == stepEvening {
		return c.heard(ctx, p)
	}
	var in Doable
	if err := json.Unmarshal(p.Input, &in); err != nil || in.CompanyID == 0 {
		return err
	}
	x, err := c.company(ctx, in.CompanyID)
	if err != nil {
		return err
	}
	in.Said = strings.TrimSpace(in.Said)
	m := store.Set{"company_id": x.ID, "at": store.Now(), "title": p.Title, "by_sub": me(ctx), "text": in.Said}
	if in.PromiseID != 0 {
		if err := c.DB.Update(ctx, "promise", in.PromiseID, store.Set{"state": string(Kept), "done_at": store.Now()}); err != nil {
			return err
		}
	}
	switch p.Kind {
	case stepCall:
		_, err := c.spoke(ctx, x, in.Who, in.Said, time.Now())
		return err
	case stepLetter:
		m["kind"], m["dir"], m["text"] = string(Letter), "us", in.Text
	case stepEnquiry:
		m["kind"], m["dir"], m["title"] = string(Message), "us", words.T{De: "Anfrage beantwortet", En: "Answered the enquiry"}.In(c.Lang())
	case stepTask:
		if in.Said == "" {
			return nil
		}
		m["kind"], m["dir"] = string(Note), "none"
	default:
		return nil
	}
	id, err := c.DB.Insert(ctx, "moment", m)
	if err != nil {
		return err
	}
	if err := c.along(ctx, id, x.ID, in.Who); err != nil {
		return err
	}
	if d, ok := c.openDeal(ctx, x.ID); ok && d.Stage == Found {
		if err := c.move(ctx, d, Contacted, ""); err != nil {
			return err
		}
	}
	if in.Said != "" {
		c.now(ctx, x.ID) // reads what came of it, and prepares what follows
	}
	return nil
}
