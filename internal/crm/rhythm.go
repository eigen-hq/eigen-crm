package crm

import (
	"context"
	_ "embed"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// Customers one has done business with have a rhythm: how often one usually
// talks. When the silence is clearly longer, one true reason to get in touch
// is looked for. Without one nothing happens.

//go:embed rhythm.md
var rhythmPrompt string

// Rhythm is how often one talks with a customer, and how long it has been quiet.
type Rhythm struct {
	Every int  `json:"every,omitempty" jsonschema:"the usual days between two contacts; absent: too few contacts to know"`
	Since int  `json:"since" jsonschema:"days since the last contact"`
	Quiet bool `json:"quiet" jsonschema:"clearly longer than usual"`
}

// beat finds the rhythm in the days one was in touch, oldest first. Few contacts have none: then half a year is long.
func beat(days []time.Time, now time.Time) Rhythm {
	if len(days) == 0 {
		return Rhythm{}
	}
	var gaps []int
	for i := 1; i < len(days); i++ {
		if g := int(days[i].Sub(days[i-1]).Hours()/24 + .5); g > 0 {
			gaps = append(gaps, g)
		}
	}
	r := Rhythm{Since: int(now.Sub(days[len(days)-1]).Hours() / 24)}
	limit := 180
	if len(gaps) >= 4 {
		slices.Sort(gaps)
		r.Every = gaps[len(gaps)/2]
		// Longer than twice the usual, and longer than the pauses they had now and then.
		limit = max(21, 2*r.Every, gaps[len(gaps)*9/10]*5/4)
	}
	r.Quiet = r.Since > limit
	return r
}

func (c *CRM) rhythm(ctx context.Context, company int64) (Rhythm, error) {
	days, err := store.All[string](ctx, c.DB, `SELECT DISTINCT date(at) FROM moment WHERE company_id=? AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at<=? AND at>=? ORDER BY 1`, company, store.Now(), ago(730))
	if err != nil {
		return Rhythm{}, err
	}
	var ts []time.Time
	for _, d := range days {
		ts = append(ts, store.Parse(d))
	}
	return beat(ts, time.Now()), nil
}

// spells says a number of days the way people do; since is the form after "seit".
func spells(days int, since bool) words.T {
	n, de, en := days, "Tage", "days"
	switch {
	case days >= 60:
		n, de, en = (days+15)/30, "Monate", "months"
	case days >= 11:
		n, de, en = (days+3)/7, "Wochen", "weeks"
	}
	if since {
		de = strings.TrimSuffix(de, "n") + "n"
	}
	return words.T{De: itoa(n) + " " + de, En: itoa(n) + " " + en}
}

func (r Rhythm) says(lang string) string {
	usual, now := spells(r.Every, false), spells(r.Since, true)
	if r.Every == 0 {
		return words.T{De: "Seit " + now.De + " habt ihr nicht miteinander gesprochen.", En: "You have not talked for " + now.En + "."}.In(lang)
	}
	return words.T{De: "Sonst sprecht ihr etwa alle " + usual.De + ", jetzt ist es seit " + now.De + " still.", En: "You usually talk about every " + usual.En + ", now it has been quiet for " + now.En + "."}.In(lang)
}

// quietOnes lines up customers who went quiet: at most two a day for each colleague, the longest silence first.
func (c *CRM) quietOnes(ctx context.Context) error {
	xs, err := store.All[Company](ctx, c.DB, companyCols+`WHERE EXISTS (SELECT 1 FROM running WHERE company_id=c.id)
		AND NOT EXISTS (SELECT 1 FROM deal WHERE company_id=c.id AND stage NOT IN ('won','lost'))
		AND NOT EXISTS (SELECT 1 FROM moment WHERE company_id=c.id AND kind='meeting' AND state='here' AND at>?1)
		AND NOT EXISTS (SELECT 1 FROM proposal WHERE ref='company/'||c.id AND state IN ('open','later','timed','failed'))`, store.Now())
	if err != nil {
		return err
	}
	type one2 struct {
		x Company
		r Rhythm
	}
	var quiet []one2
	for _, x := range xs {
		r, err := c.rhythm(ctx, x.ID)
		if err != nil {
			return err
		}
		if !r.Quiet {
			continue
		}
		// Whoever said no, or got a mail that nobody answered, is left alone for another round.
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE ref=? AND at>?`, ref("company", x.ID), ago(max(30, r.Every))); err != nil || n > 0 {
			continue
		}
		quiet = append(quiet, one2{x, r})
	}
	slices.SortFunc(quiet, func(a, b one2) int { return b.r.Since*a.r.Every - a.r.Since*b.r.Every })
	had := map[string]int{}
	for _, q := range quiet {
		if had[q.x.Owner]++; had[q.x.Owner] > 2 {
			continue
		}
		if err := c.Jobs.Add(ctx, "quiet", ref("company", q.x.ID), one{q.x.ID}, time.Time{}); err != nil {
			return err
		}
	}
	return nil
}

type quietStep struct {
	Do       string   `json:"do" jsonschema:"mail, call, letter or nothing"`
	Reason   int      `json:"reason" jsonschema:"the number of the reason below it rests on, 0: a sentence of the texts"`
	Quote    string   `json:"quote" jsonschema:"the sentence of the texts it rests on"`
	N        int      `json:"n" jsonschema:"the text it stands in"`
	Title    string   `json:"title"`
	Why      string   `json:"why"`
	Without  string   `json:"without"`
	To       []string `json:"to" jsonschema:"mail addresses, or for a call or letter the person's name"`
	Subject  string   `json:"subject"`
	Text     string   `json:"text" jsonschema:"the mail or letter"`
	Points   []string `json:"points"`
	Occasion string   `json:"occasion" jsonschema:"the reason in a few words"`
}

// grounds are the true reasons a rule finds: what is open, and the day it began.
func (c *CRM) grounds(x Company, w Whole) (out []string) {
	for _, p := range w.Promises {
		switch {
		case p.State != Open:
		case p.Ours:
			out = append(out, "We said on "+day(p.At)+" that we would: "+p.Text+". It is still open.")
		default:
			out = append(out, "They said on "+day(p.At)+" that they would: "+p.Text+". Nobody has come back to it.")
		}
	}
	for _, m := range w.Moments {
		if m.Dir == "none" {
			continue
		}
		if m.Dir == "them" {
			out = append(out, "Their last word of "+day(m.At)+" has no answer from us: "+or(m.Gist, m.Title)+".")
		}
		break
	}
	now := time.Now().In(c.Config.Zone)
	for _, d := range w.Deals {
		at := store.Parse(d.StageAt).In(c.Config.Zone)
		if !d.Runs || at.IsZero() {
			continue
		}
		for _, year := range []int{now.Year(), now.Year() + 1} {
			n, that := year-at.Year(), time.Date(year, at.Month(), at.Day(), 12, 0, 0, 0, c.Config.Zone)
			if away := that.Sub(now).Hours() / 24; n >= 1 && away > -14 && away < 28 {
				out = append(out, "On "+that.Format("January 2")+" it is "+itoa(n)+" years that they buy from us: "+d.Title+".")
			}
		}
	}
	return out
}

// getInTouch prepares one step with a customer who went quiet, if there is a true reason.
func (c *CRM) getInTouch(ctx context.Context, in one) error {
	x, err := c.company(ctx, in.ID)
	if err != nil {
		return nil
	}
	w, err := c.whole(ctx, companyID{ID: x.ID})
	if err != nil {
		return err
	}
	r, err := c.rhythm(ctx, x.ID)
	if err != nil || !r.Quiet {
		return err // they were in touch since
	}
	there := still(w.People)
	agreed, against := false, len(there) > 0
	for _, p := range there {
		agreed = agreed || p.ConsentAt != ""
		against = against && p.ObjectedAt != ""
	}
	w.Contact = backInTouch(x.Country, x.Sole, agreed, against).in(c.Lang())
	texts, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND m.text<>'' AND m.state IN ('here','sent') AND m.at<=? ORDER BY m.at DESC LIMIT 10`, x.ID, store.Now())
	if err != nil {
		return err
	}
	know, err := c.situation(ctx, x, 0)
	if err != nil {
		return err
	}
	var t strings.Builder
	grounds := c.grounds(x, w)
	t.WriteString("They usually are in touch every " + itoa(r.Every) + " days. The last time was " + itoa(r.Since) + " days ago.\n\nReasons that are true:\n")
	for i, g := range grounds {
		t.WriteString(itoa(i+1) + ". " + g + "\n")
	}
	if len(grounds) == 0 {
		t.WriteString("None by the numbers. Look in the texts.\n")
	}
	t.WriteString("\nWhat the CRM knows:\n" + know + "\nHow one may approach them:\n")
	for _, k := range w.Contact.Ways {
		t.WriteString("- " + string(k.Kind) + ": " + k.May + ". " + k.Why + "\n")
	}
	t.WriteString("\nThe last texts, newest first:\n")
	for i, m := range texts {
		t.WriteString("\n--- " + itoa(i+1) + ". " + c.head(ctx, m) + "\n" + cut(m.Text, 3000) + "\n")
	}
	s, err := ai.Ask[quietStep](ctx, c.AI, ai.Req{What: "quiet", Effort: "medium", Msgs: []ai.Msg{{Role: "system", Text: strings.ReplaceAll(c.fill(ctx, rhythmPrompt), "{{learned}}", c.taught(ctx, x.ID))}, {Role: "user", Text: t.String()}}})
	if err != nil {
		return err
	}
	why := s.Why
	switch {
	case s.Reason >= 1 && s.Reason <= len(grounds):
	case s.N >= 1 && s.N <= len(texts) && proven(s.Quote, texts[s.N-1].Title+"\n"+texts[s.N-1].Text):
		why += words.T{De: " [Da steht es](#", En: " [It says so here](#"}.In(c.Lang()) + ref("moment", texts[s.N-1].ID) + ")."
	default:
		return nil // no reason that is true, so no contact
	}
	why += "\n\n" + r.says(c.Lang())
	for _, k := range w.Contact.Ways {
		if string(k.Kind) == s.Do {
			why += " " + k.Why
		}
	}
	if s.Do == "mail" {
		s.Text = mayObject(s.Text, c.langOf(ctx, x, w.People, s.To...))
	}
	ctx = act(auto(ctx), "prepare", "Nächsten Schritt vorbereitet", "Prepared the next step")
	return c.lay(ctx, x, w, texts, nil, step{Do: s.Do, Title: s.Title, Why: why, Without: s.Without, Rank: 2, To: s.To, Subject: s.Subject, Text: s.Text, Points: s.Points}, 2, nextIn{ID: x.ID}, nil, false)
}

// langOf is the language a company is written to in: that of whom it goes to, or of what was written with them, or
// of their country. Our own settings say nothing about it: an app in English has customers in Hamburg.
func (c *CRM) langOf(ctx context.Context, x Company, people []Person, to ...string) string {
	i := slices.IndexFunc(people, func(p Person) bool { return len(to) > 0 && contains(p.Mails, strings.ToLower(to[0])) })
	p := Person{Name: x.Name}
	if i >= 0 {
		p = people[i]
	}
	if m, err := c.mannerOf(ctx, p, x); err == nil && m.Way == wayEn {
		return "en"
	}
	return "de"
}

// mayObject adds the line the law asks for in every such mail to a customer (§ 7 (3) no. 4 UWG), unless it is there.
func mayObject(text, lang string) string {
	low := strings.ToLower(text)
	if strings.TrimSpace(text) == "" || strings.Contains(low, "widersprech") || strings.Contains(low, "object to") {
		return text
	}
	line := "You can object to emails like this at any time. A quick reply is enough."
	if lang == "de" {
		line = "Mails wie dieser kann man jederzeit widersprechen, ein kurzes Wort genügt."
	}
	return strings.TrimSpace(text) + "\n\n" + line
}

func (c *CRM) keepingInTouch() { jobs.Handle(c.Jobs, "quiet", 1, 4, c.getInTouch) }
