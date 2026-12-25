package crm

import (
	"context"
	_ "embed"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/jobs"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

//go:embed read.md
var readPrompt string

func itoa(n int) string { return strconv.Itoa(n) }

type one struct {
	ID int64 `json:"id"`
}

func (c *CRM) readings() {
	jobs.Handle(c.Jobs, "read", 3, 6, c.read)
}

// soon lines a company up for reading. Several mails in a row are read at once.
func (c *CRM) soon(ctx context.Context, company int64) { c.lineUp(ctx, company, 20*time.Second) }

// now is soon for something a person just told: they are looking.
func (c *CRM) now(ctx context.Context, company int64) { c.lineUp(ctx, company, 0) }

func (c *CRM) lineUp(ctx context.Context, company int64, wait time.Duration) {
	if err := c.Jobs.Add(ctx, "read", ref("company", company), one{company}, time.Now().Add(wait)); err != nil {
		c.Log.Error("reading", "company", company, "error", err)
	}
}

func (c *CRM) fill(ctx context.Context, s string) string {
	lang := "German"
	if c.Lang() != "de" {
		lang = "English"
	}
	return strings.NewReplacer("{{company}}", or(c.Company(ctx), "our company"), "{{about}}", or(c.aboutUs(ctx), "Nothing is known yet."), "{{lang}}", lang, "{{today}}", time.Now().In(c.Config.Zone).Format("Monday, 2006-01-02")).Replace(s)
}

type learned struct {
	Company struct {
		Name     string `json:"name" jsonschema:"as the company writes itself, with its legal form, never the name of a person"`
		About    string `json:"about" jsonschema:"what they do, in one sentence"`
		Industry string `json:"industry"`
		Size     string `json:"size" jsonschema:"how many people work there"`
		Website  string `json:"website"`
		Street   string `json:"street"`
		Zip      string `json:"zip"`
		City     string `json:"city"`
		Country  string `json:"country" jsonschema:"two letters"`
		Phone    string `json:"phone" jsonschema:"the company's, not a person's"`
		VAT      string `json:"vat"`
	} `json:"company" jsonschema:"often in the signature; empty what is not there"`
	People []struct {
		Mail  string `json:"mail"`
		Name  string `json:"name"`
		Role  string `json:"role"`
		Phone string `json:"phone"`
		Lang  string `json:"lang" jsonschema:"the language they write in, two letters"`
	} `json:"people" jsonschema:"people on their side, from signatures and texts"`
	Gists []struct {
		N    int    `json:"n" jsonschema:"the text's number"`
		Gist string `json:"gist" jsonschema:"what it comes down to, in one line of at most 14 words, starting with what they or we want or say, not with who writes"`
	} `json:"gists" jsonschema:"one for each new text"`
	Facts []struct {
		Key    string `json:"key"`
		Value  string `json:"value"`
		Person string `json:"person" jsonschema:"the name, when it is about one person"`
		N      int    `json:"n" jsonschema:"the text it stands in"`
		Quote  string `json:"quote"`
		Asked  int64  `json:"asked" jsonschema:"the number of the standing question it answers, 0: none"`
	} `json:"facts"`
	Promises []struct {
		Ours   bool   `json:"ours" jsonschema:"true: we said we would. false: they did"`
		Text   string `json:"text" jsonschema:"what, as a short phrase without a subject: send the sample"`
		Due    string `json:"due" jsonschema:"the day, 2026-01-31; empty when none was said"`
		Person string `json:"person" jsonschema:"who on their side"`
		N      int    `json:"n"`
		Quote  string `json:"quote"`
	} `json:"promises"`
	KeptIDs []int64 `json:"keptIds" jsonschema:"numbers of open promises from the list that are done now"`
	Deal    struct {
		Title   string  `json:"title" jsonschema:"what they would buy, in a few words"`
		Stage   string  `json:"stage" jsonschema:"contacted, talking, offer, won, lost, or empty: no deal"`
		Amount  float64 `json:"amount" jsonschema:"in euros or their currency, 0 when nobody named one"`
		Per     string  `json:"per" jsonschema:"once, month or year"`
		CloseOn string  `json:"closeOn" jsonschema:"the day they mean to decide, 2026-01-31, or empty"`
		Why     string  `json:"why" jsonschema:"why this stage, in one sentence"`
		Reason  string  `json:"reason" jsonschema:"only for won and lost: what decided it, in one to three words that would fit other deals too"`
		Quote   string  `json:"quote" jsonschema:"the sentence that says so"`
		N       int     `json:"n" jsonschema:"the text it stands in"`
	} `json:"deal"`
	Terms struct {
		Until  string `json:"until" jsonschema:"the last day of what they buy or bought from us, 2027-03-31; empty when nobody said it"`
		Notice string `json:"notice" jsonschema:"how long before that day notice has to be given: 3 months, 6 weeks, 14 days; or empty"`
		Renews int    `json:"renews" jsonschema:"by how many months it goes on by itself when nobody gives notice; 0: it ends, or nobody said"`
		Leaves bool   `json:"leaves" jsonschema:"true only when they say that they stop buying from us or give notice"`
		Why    string `json:"why" jsonschema:"only when they leave: what decided it, in one to three words that would fit others too"`
		Quote  string `json:"quote" jsonschema:"the sentence that says so"`
		N      int    `json:"n" jsonschema:"the text it stands in"`
	} `json:"terms" jsonschema:"how long what they buy from us runs, or that they stop; mostly empty"`
	Came struct {
		How   string `json:"how" jsonschema:"in one or two words other customers share: recommended, fair, web search"`
		Quote string `json:"quote"`
		N     int    `json:"n" jsonschema:"the text it stands in"`
	} `json:"came" jsonschema:"how they came to us, when somebody says it; mostly empty"`
	Objections []struct {
		N     int    `json:"n" jsonschema:"the text it stands in"`
		Quote string `json:"quote"`
	} `json:"objections" jsonschema:"texts of theirs that say they do not want to be written to or called with offers any more"`
	Aside    []int  `json:"aside" jsonschema:"numbers of texts that have no place in a CRM at all"`
	Standing string `json:"standing"`
	Mood     string `json:"mood" jsonschema:"good, fine, unsure or upset: how they feel about us, by their words"`
	MoodWhy  string `json:"moodWhy" jsonschema:"in a few words"`
}

const perRound = 12 // texts read at a time

// read goes through what is new with a company and keeps its entry right.
func (c *CRM) read(ctx context.Context, in one) error {
	x, err := c.company(ctx, in.ID)
	if err != nil {
		return nil // gone meanwhile
	}
	fresh, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.company_id=? AND (m.text<>'' OR m.files LIKE '%"id":%') AND m.state IN ('here','sent') AND m.at<=? AND m.id NOT IN (SELECT moment_id FROM x_read) ORDER BY m.at LIMIT ?`, x.ID, store.Now(), perRound)
	if err != nil {
		return err
	}
	if len(fresh) == 0 {
		return c.Jobs.Add(ctx, "next", ref("company", x.ID), one{x.ID}, time.Time{})
	}
	// A visitor's words are read by themselves: less may follow from them.
	stranger, full := fresh[0].Kind == Asked, len(fresh) == perRound
	if n := slices.IndexFunc(fresh, func(m Moment) bool { return (m.Kind == Asked) != stranger }); n > 0 {
		fresh, full = fresh[:n], true
	}
	if err := c.withFiles(ctx, fresh); err != nil {
		return err
	}
	know, err := c.situation(ctx, x, len(fresh))
	if err != nil {
		return err
	}
	var t strings.Builder
	t.WriteString("What the CRM knows so far:\n" + know)
	asked, err := store.All[Question](ctx, c.DB, `SELECT id, text, short FROM question ORDER BY id`)
	if err != nil {
		return err
	}
	for _, q := range asked {
		t.WriteString("Standing question " + strconv.FormatInt(q.ID, 10) + " (key: " + q.Short + "): " + q.Text + "\n")
	}
	t.WriteString(c.usedReasons(ctx) + "\n\nNew texts, oldest first:\n")
	seen := map[string]bool{} // the same signature says nothing new
	left := allAsked
	for i, m := range fresh {
		t.WriteString("\n--- " + itoa(i+1) + ". " + c.head(m) + "\n" + cut(m.Text, 9000) + "\n")
		if m.Foot != "" && !seen[m.Foot] {
			seen[m.Foot] = true
			t.WriteString("[below it] " + m.Foot + "\n")
		}
		for _, w := range m.Words {
			t.WriteString(w.told(m.Dir, wordsAsked, &left))
		}
	}
	l, err := ai.Ask[learned](ctx, c.AI, ai.Req{What: "read", Effort: "low", Msgs: []ai.Msg{{Role: "system", Text: c.fill(ctx, readPrompt)}, {Role: "user", Text: t.String()}}})
	if err != nil {
		return err
	}
	ctx = act(auto(ctx), "read", "Gelesen und verstanden", "Read and understood")
	if err := c.whose(ctx, x); err != nil {
		return err
	}
	for i := range l.Facts {
		for _, q := range asked {
			if l.Facts[i].Asked == q.ID {
				l.Facts[i].Key = q.Short
			}
		}
	}
	if stranger {
		if l, err = c.addsOnly(ctx, x, l); err != nil {
			return err
		}
	}
	aged(fresh, &l)
	if fresh, err = c.aside(ctx, x, fresh, l.Aside); err != nil {
		return err
	}
	if err := c.learn(ctx, x, fresh, l); err != nil {
		return err
	}
	if full {
		return c.Jobs.Add(ctx, "read", ref("company", x.ID), in, time.Time{})
	}
	return c.Jobs.Add(ctx, "next", ref("company", x.ID), one{x.ID}, time.Time{})
}

// head is the line above a text: what it is, when, and between whom.
func (c *CRM) head(m Moment) string {
	at := store.Parse(m.At).In(c.Config.Zone).Format("Monday, 2006-01-02 15:04")
	switch m.Kind {
	case Mail:
		who := "from them"
		if m.Dir == "us" {
			who = "from us"
		}
		var to []string
		for _, w := range m.Heads.To {
			to = append(to, or(w.Name, w.Address))
		}
		return "Mail " + who + ", " + at + ", " + m.Heads.From.Name + " <" + m.Heads.From.Address + "> to " + strings.Join(to, ", ") + ", subject: " + m.Title + m.Back.told()
	case Note:
		return "Our own note, " + at + ". " + m.Title
	case Asked:
		return "Left on our website by a visitor, " + at + ", who says to be " + tame(m.Heads.From.Name, 120) + " <" + m.Heads.From.Address + ">. Nobody has checked who it is"
	}
	return "Our notes on a " + string(m.Kind) + " with them, " + at + ". " + m.Title
}

func (b *Back) says() string {
	switch b.Why {
	case "gone":
		return "there is no such address"
	case "full":
		return "the mailbox is full"
	}
	return "their mail server did not take it"
}

func (b *Back) told() string {
	if b == nil {
		return ""
	}
	return ". IT DID NOT ARRIVE at " + strings.Join(b.To, ", ") + ": " + b.says()
}

// situation is what the CRM knows about a company, for a model to read.
func (c *CRM) situation(ctx context.Context, x Company, skip int) (string, error) {
	w, err := c.whole(ctx, companyID{ID: x.ID})
	if err != nil {
		return "", err
	}
	var s strings.Builder
	line := func(k, v string) {
		if strings.TrimSpace(v) != "" {
			s.WriteString(k + ": " + v + "\n")
		}
	}
	line("Company", x.Name)
	line("Website", x.Website)
	line("About", x.About)
	line("Industry", x.Industry)
	line("Size", x.Size)
	line("Address", strings.TrimSpace(x.Street+" "+x.Zip+" "+x.City+" "+x.Country))
	for _, p := range w.People {
		mails := slices.Clone(p.Mails)
		for i, a := range mails {
			if c.deadEnd(ctx, a) {
				mails[i] += " (leads nowhere, a mail to it came back)"
			}
		}
		line("Person", strings.Trim(p.Name+", "+p.Role+", "+strings.Join(mails, " ")+", "+or(p.Phone, p.Mobile), ", "))
	}
	for _, d := range w.Deals {
		a := ""
		if d.Amount != nil {
			a = ", " + strconv.FormatFloat(float64(*d.Amount)/100, 'f', 2, 64) + " per " + string(d.Per)
		}
		line("Deal", d.Title+", stage "+string(d.Stage)+" since "+day(d.StageAt)+a+". "+d.Why)
	}
	for _, f := range w.Facts {
		line("Fact", strings.TrimPrefix(f.Person+": ", ": ")+f.Key+": "+f.Value)
	}
	for _, p := range w.Promises {
		if p.State == Open {
			who := "they"
			if p.Ours {
				who = "we"
			}
			line("Open promise "+strconv.FormatInt(p.ID, 10), who+": "+p.Text+strings.TrimSuffix(", due "+p.Due, ", due "))
		}
	}
	for _, m := range w.Ahead {
		line("Meeting ahead", store.Parse(m.At).In(c.Config.Zone).Format("2006-01-02 15:04")+" "+m.Title+" "+m.Place)
	}
	line("Standing", x.Standing)
	n := 0
	for _, m := range w.Moments {
		if n >= 12 || !m.Read && skip > 0 {
			continue
		}
		n++
		line("Earlier, "+day(m.At), string(m.Kind)+" ("+m.Dir+"): "+or(m.Gist, m.Title)+m.Back.told())
	}
	return s.String(), nil
}

func day(at string) string { return at[:min(len(at), 10)] }

var space = regexp.MustCompile(`[\s\p{Pd}"'„“”‚‘’»«>*_]+`)

// proven says whether a quote really stands in a text. Line breaks, quote
// marks and dashes may differ, words may not.
func proven(quote, text string) bool {
	q := strings.Trim(space.ReplaceAllString(strings.ToLower(quote), " "), " .…")
	return len([]rune(q)) >= 4 && strings.Contains(space.ReplaceAllString(strings.ToLower(text), " "), q)
}

var (
	digits = regexp.MustCompile(`\D+`)
	signs  = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

// there gives v back only if it stands in the text: a number or an address a
// model wrote from memory is worse than none. A phone number may be written
// another way, its last seven digits may not.
func there(v, text string) string {
	v = strings.TrimSpace(v)
	d := digits.ReplaceAllString(v, "")
	if len(d) >= 7 && strings.IndexFunc(v, unicode.IsLetter) < 0 {
		if !strings.Contains(digits.ReplaceAllString(text, ""), d[len(d)-7:]) {
			return ""
		}
		return v
	}
	flat := func(s string) string { return signs.ReplaceAllString(strings.ToLower(s), "") }
	if !strings.Contains(flat(text), flat(v)) {
		return ""
	}
	return v
}

func (c *CRM) learn(ctx context.Context, x Company, fresh []Moment, l learned) error {
	var said strings.Builder
	for _, m := range fresh {
		if m.ID == 0 {
			continue
		}
		said.WriteString(m.Text + "\n" + m.Foot + "\n")
		for _, w := range m.Words {
			if m.Dir == "them" {
				said.WriteString(w.Text + "\n")
			}
		}
	}
	k := &l.Company
	k.Name = there(k.Name, said.String())
	for _, v := range []*string{&k.Street, &k.Zip, &k.City, &k.Phone, &k.VAT} {
		*v = there(*v, said.String())
	}
	for i := range l.People {
		l.People[i].Phone = there(l.People[i].Phone, said.String())
	}
	at := func(n int) *Moment {
		if n < 1 || n > len(fresh) || fresh[n-1].ID == 0 {
			return nil
		}
		return &fresh[n-1]
	}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		store.Note(ctx, ref("company", x.ID), x.Name)
		s := store.Set{"standing": strings.TrimSpace(l.Standing), "standing_at": store.Now()}
		if contains([]string{"good", "fine", "unsure", "upset"}, l.Mood) {
			s["mood"], s["mood_why"] = l.Mood, l.MoodWhy
		}
		for col, v := range map[string][2]string{"about": {x.About, k.About}, "industry": {x.Industry, k.Industry}, "size": {x.Size, k.Size}, "website": {x.Website, k.Website}, "street": {x.Street, k.Street}, "zip": {x.Zip, k.Zip},
			"city": {x.City, k.City}, "country": {x.Country, strings.ToUpper(k.Country)}, "phone": {x.Phone, k.Phone}, "vat": {x.VAT, k.VAT}} {
			if v[0] == "" && strings.TrimSpace(v[1]) != "" {
				s[col] = strings.TrimSpace(v[1])
			}
		}
		people, err := c.peopleOf(ctx, x.ID)
		if err != nil {
			return err
		}
		someone := func(n string) bool {
			return slices.ContainsFunc(people, func(p Person) bool { return strings.EqualFold(p.Name, n) || contains(p.Mails, strings.ToLower(n)) })
		}
		if k.Name != "" && !someone(k.Name) && (x.Name == x.Domain || x.Name == "" || someone(x.Name)) {
			if s["name"] = k.Name; someone(x.Name) {
				s["sole"] = false // it went by the name of whoever wrote first
			}
		}
		if err := c.change(ctx, "company", x.ID, s); err != nil {
			return err
		}
		for _, p := range l.People {
			if err := c.meet(ctx, x, &people, strings.ToLower(strings.TrimSpace(p.Mail)), strings.TrimSpace(p.Name), p.Role, p.Phone, p.Lang); err != nil {
				return err
			}
		}
		named := func(n string) any {
			for _, p := range people {
				if n != "" && (strings.EqualFold(p.Name, n) || strings.HasSuffix(strings.ToLower(p.Name), " "+strings.ToLower(n))) {
					return p.ID
				}
			}
			return nil
		}
		for _, g := range l.Gists {
			if m := at(g.N); m != nil && g.Gist != "" {
				if err := c.DB.Update(ctx, "moment", m.ID, store.Set{"gist": strings.TrimSpace(g.Gist)}); err != nil {
					return err
				}
			}
		}
		for _, f := range l.Facts {
			m := at(f.N)
			if m == nil || f.Key == "" || f.Value == "" {
				continue
			}
			file, ok := m.proves(f.Quote)
			if !ok {
				continue
			}
			if err := c.keepFactIn(ctx, x.ID, named(f.Person), f.Asked, f.Key, f.Value, f.Quote, m.ID, file, ""); err != nil {
				return err
			}
		}
		for _, id := range l.KeptIDs {
			if _, _, err := c.DB.Exec(ctx, `UPDATE promise SET state='kept', done_at=? WHERE id=? AND company_id=? AND state='open'`, store.Now(), id, x.ID); err != nil {
				return err
			}
		}
		for _, p := range l.Promises {
			m := at(p.N)
			if m == nil || p.Text == "" {
				continue
			}
			file, ok := m.proves(p.Quote)
			if !ok {
				continue
			}
			if store.Parse(p.Due).IsZero() {
				p.Due = ""
			}
			owner := ""
			if p.Ours {
				owner = m.By
			}
			if _, err := c.DB.Insert(ctx, "promise", store.Set{"company_id": x.ID, "person_id": named(p.Person), "moment_id": m.ID, "ours": p.Ours, "text": p.Text, "due": p.Due, "quote": p.Quote, "file_id": null(file), "owner": owner, "at": m.At}); err != nil {
				return err
			}
		}
		for _, o := range l.Objections {
			if m := at(o.N); m != nil && m.Dir == "them" && proven(o.Quote, m.says()) {
				if err := c.objects(ctx, x, *m, o.Quote); err != nil {
					return err
				}
			}
		}
		if m := at(l.Came.N); m != nil && x.Came == "" && strings.TrimSpace(l.Came.How) != "" {
			if _, ok := m.proves(l.Came.Quote); ok {
				if err := c.change(ctx, "company", x.ID, store.Set{"came": cut(l.Came.How, 40), "came_quote": strings.TrimSpace(l.Came.Quote), "came_moment": m.ID}); err != nil {
					return err
				}
			}
		}
		sure(fresh, &l)
		if err := c.termsFrom(ctx, x, at(l.Terms.N), l); err != nil {
			return err
		}
		if x, err = c.company(ctx, x.ID); err != nil { // what had ended may go on now
			return err
		}
		if err := c.dealFrom(ctx, x, l); err != nil {
			return err
		}
		if err := c.because(ctx, x, at(l.Deal.N), l); err != nil {
			return err
		}
		for _, m := range fresh {
			if m.ID == 0 {
				continue
			}
			if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_read (moment_id) VALUES (?)`, m.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// aside takes mails out again that have no place here: someone's private life, their health, an application
// for a job. They are gone for good, with their files. In the mailbox they stay. What is left of them in the
// list is an empty place, so that the numbers still fit.
func (c *CRM) aside(ctx context.Context, x Company, fresh []Moment, which []int) ([]Moment, error) {
	fresh = slices.Clone(fresh)
	for _, n := range which {
		if n < 1 || n > len(fresh) || !strings.HasPrefix(fresh[n-1].Source, "mail:") {
			continue
		}
		m := fresh[n-1]
		out := act(ctx, "leaveOut", "Private Mail wieder herausgenommen", "Took a private mail out again")
		store.Note(out, ref("company", x.ID), x.Name)
		if err := c.DB.Do(out, func(ctx context.Context, _ *store.Tx) error {
			if err := c.staysOut(ctx, m); err != nil {
				return err
			}
			rows, err := c.gone(ctx, []int64{m.ID})
			if err != nil {
				return err
			}
			return c.DB.Forget(ctx, rows)
		}); err != nil {
			return nil, err
		}
		fresh[n-1] = Moment{}
	}
	return fresh, nil
}

// objects notes the no somebody wrote themselves, with their sentence.
func (c *CRM) objects(ctx context.Context, x Company, m Moment, quote string) error {
	from := strings.ToLower(m.Heads.From.Address)
	if from == "" {
		return nil
	}
	id, err := store.One[int64](ctx, c.DB, `SELECT person_id FROM address WHERE mail=?`, from)
	if err != nil { // a desk such as info@, which is nobody until now
		if id, err = c.DB.Insert(ctx, "person", store.Set{"company_id": x.ID, "name": or(m.Heads.From.Name, from), "at": store.Now()}); err != nil {
			return err
		}
		if err := c.setMails(ctx, id, []string{from}); err != nil {
			return err
		}
	}
	p, err := c.person(ctx, id)
	if err != nil || p.ObjectedAt != "" {
		return err
	}
	return c.object(ctx, p, m.At, words.T{De: "Schrieb selbst: „" + cut(quote, 200) + "“", En: "Wrote: \"" + cut(quote, 200) + "\""}.In(c.Lang()))
}

func (c *CRM) keepFact(ctx context.Context, company int64, person any, question int64, key, value, quote string, moment int64, url string) error {
	return c.keepFactIn(ctx, company, person, question, key, value, quote, moment, 0, url)
}

// null is a number for a column that may be empty.
func null(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// keepFactIn adds what was learned; file is the one its sentence stands in. What a person said stays, and what they called wrong does not come back.
func (c *CRM) keepFactIn(ctx context.Context, company int64, person any, question int64, key, value, quote string, moment, file int64, url string) error {
	if question != 0 {
		if n, _ := store.One[int](ctx, c.DB, `SELECT count(*) FROM question WHERE id=?`, question); n == 0 {
			question = 0
		} else {
			person = nil
		}
	}
	type had struct {
		ID    int64  `json:"id"`
		Value string `json:"value"`
		By    string `json:"by" db:"by_sub"`
		Old   bool   `json:"old"`
	}
	olds, err := store.All[had](ctx, c.DB, `SELECT id, value, by_sub, old FROM fact WHERE company_id=? AND person_id IS ? AND key=? COLLATE NOCASE AND coalesce(question_id,0)=?`, company, person, key, question)
	if err != nil {
		return err
	}
	for _, o := range olds {
		if strings.EqualFold(o.Value, value) || o.By != "" && !o.Old {
			return nil
		}
	}
	for _, o := range olds {
		if !o.Old {
			if err := c.DB.Update(ctx, "fact", o.ID, store.Set{"old": 1}); err != nil {
				return err
			}
		}
	}
	s := store.Set{"company_id": company, "person_id": person, "key": key, "value": value, "quote": quote, "url": url, "at": store.Now()}
	if moment != 0 {
		s["moment_id"], s["file_id"] = moment, null(file)
	}
	if question != 0 {
		s["question_id"] = question
	}
	_, err = c.DB.Insert(ctx, "fact", s)
	return err
}

// meet completes a person from what a signature says, or adds them.
func (c *CRM) meet(ctx context.Context, x Company, people *[]Person, mail, name, role, phone, lang string) error {
	if name == "" && mail == "" {
		return nil
	}
	for i := range *people {
		p := &(*people)[i]
		if !(mail != "" && contains(p.Mails, mail) || name != "" && strings.EqualFold(p.Name, name)) {
			continue
		}
		s := store.Set{}
		if name != "" && strings.Contains(p.Name, "@") {
			s["name"], p.Name = name, name
		}
		if p.Mobile != "" && dial(phone, "") == dial(p.Mobile, "") {
			phone = "" // it is there already, as their own
		}
		for col, v := range map[string][2]string{"role": {p.Role, role}, "phone": {p.Phone, phone}, "lang": {p.Lang, strings.ToLower(lang)}} {
			if v[0] == "" && strings.TrimSpace(v[1]) != "" {
				s[col] = strings.TrimSpace(v[1])
			}
		}
		return c.change(ctx, "person", p.ID, s)
	}
	if name == "" || mail == "" && role == "" || mail != "" && (key(mail) != x.Domain || c.has(ctx, mail)) {
		return nil // not surely someone of theirs
	}
	id, err := c.DB.Insert(ctx, "person", store.Set{"company_id": x.ID, "name": name, "role": role, "phone": phone, "lang": strings.ToLower(lang), "at": store.Now()})
	if err != nil {
		return err
	}
	*people = append(*people, Person{ID: id, CompanyID: x.ID, Name: name})
	if mail != "" {
		return c.setMails(ctx, id, []string{mail})
	}
	return nil
}

func (c *CRM) dealFrom(ctx context.Context, x Company, l learned) error {
	to := Stage(l.Deal.Stage)
	if to.rank() < 1 {
		return nil
	}
	s := store.Set{}
	if l.Deal.Amount > 0 {
		s["amount"] = int64(math.Round(l.Deal.Amount * 100))
		s["per"] = string(Once)
		if p := Per(l.Deal.Per); p == Monthly || p == Yearly {
			s["per"] = string(p)
		}
	}
	if !store.Parse(l.Deal.CloseOn).IsZero() {
		s["close_on"] = l.Deal.CloseOn
	}
	d, ok := c.openDeal(ctx, x.ID)
	if !ok {
		if x.Stage == Won && (to == Won || to == Contacted) || to == Lost && (l.Deal.Title == "" || x.Stage != "") {
			return nil // nothing new begins with it
		}
		s["company_id"], s["title"], s["stage"], s["stage_at"], s["why"], s["at"] = x.ID, or(l.Deal.Title, x.Name), string(to), store.Now(), l.Deal.Why, store.Now()
		_, err := c.DB.Insert(ctx, "deal", s)
		return err
	}
	if l.Deal.Title != "" && d.Title == x.Name {
		s["title"] = l.Deal.Title
	}
	if err := c.change(ctx, "deal", d.ID, s); err != nil {
		return err
	}
	if to.rank() > d.Stage.rank() {
		return c.move(ctx, d, to, l.Deal.Why)
	}
	if l.Deal.Why != "" {
		return c.DB.Update(ctx, "deal", d.ID, store.Set{"why": l.Deal.Why})
	}
	return nil
}
