package crm

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/ai"
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Settings are the few things people decide once.
type Settings struct {
	Company   string `json:"company" jsonschema:"our company's name"`
	Website   string `json:"website"`
	AboutUs   string `json:"aboutUs" jsonschema:"what we do, for whom, and what it costs: every draft and every search goes by this"`
	Lang      string `json:"lang" jsonschema:"de or en: what the AI writes for us in here"`
	Signature string `json:"signature" jsonschema:"what stands below this person's own mails"`
	Bye       string `json:"bye,omitempty" jsonschema:"the closing line it begins with: a mail with another one (bye) has that in its place"`
	Alone     string `json:"alone" jsonschema:"ask: every mail waits for a yes. answers: the AI answers by itself people who wrote first, half an hour later, so one can still stop it"`
	QuietDays int    `json:"quietDays" jsonschema:"after so many days without an answer the AI prepares a friendly nudge"`
}

func (c *CRM) setting(ctx context.Context, key string) string { return c.DB.Setting(ctx, key, "") }

func (c *CRM) quiet(ctx context.Context) int {
	n, err := strconv.Atoi(c.DB.Setting(ctx, "quiet", "5"))
	if err != nil || n < 1 {
		return 5
	}
	return n
}

func (c *CRM) aboutUs(ctx context.Context) string { return c.setting(ctx, "about") }

func (c *CRM) signature(ctx context.Context, sub, name string) string {
	if s := c.DB.Setting(ctx, "signature."+sub, ""); s != "" {
		return s
	}
	hello := map[bool]string{true: "Viele Grüße", false: "Best regards"}[c.Lang() == "de"]
	return hello + "\n" + name
}

func (c *CRM) current(ctx context.Context) Settings {
	p := who.From(ctx)
	sig := c.signature(ctx, p.Sub, p.Name)
	bye, _ := mail.Ends(sig)
	return Settings{Company: c.Company(ctx), Website: c.setting(ctx, "website"), AboutUs: c.aboutUs(ctx), Lang: c.Lang(), Signature: sig, Bye: bye, Alone: c.DB.Setting(ctx, "alone", "ask"), QuietDays: c.quiet(ctx)}
}

func (c *CRM) settings() {
	op.Add(c.R, op.Op{Name: "getSettings", Kind: op.Read, Rare: true, Title: words.T{De: "Einstellungen ansehen", En: "See the settings"},
		About: "What we told the CRM about ourselves, how mails are signed, and what the AI may do by itself."},
		func(ctx context.Context, _ none) (Settings, error) { return c.current(ctx), nil })
	type in struct {
		Company   *string `json:"company,omitempty"`
		Website   *string `json:"website,omitempty"`
		AboutUs   *string `json:"aboutUs,omitempty" jsonschema:"what we do, for whom, and what it costs"`
		Lang      *string `json:"lang,omitempty"`
		Signature *string `json:"signature,omitempty" jsonschema:"of the person themself"`
		Alone     *string `json:"alone,omitempty" jsonschema:"ask or answers"`
		QuietDays *int    `json:"quietDays,omitempty"`
	}
	op.Add(c.R, op.Op{Name: "saveSettings", Kind: op.Write, Rare: true, Title: words.T{De: "Einstellungen geändert", En: "Changed the settings"}, Does: words.T{De: "Einstellungen ändern", En: "Change the settings"}, Lasting: store.WhyAnew,
		About: "Changes the settings given. To let the AI answer by itself use answerAlone."},
		func(ctx context.Context, in in) (Settings, error) {
			if in.Alone != nil && *in.Alone != "ask" && *in.Alone != "answers" || in.Lang != nil && *in.Lang != "de" && *in.Lang != "en" || in.QuietDays != nil && (*in.QuietDays < 1 || *in.QuietDays > 90) {
				return Settings{}, fault.Bad("Das kann ich so nicht einstellen. | | Wähle eine der Möglichkeiten auf der Seite.", "I cannot set it like that. | | Pick one of the choices on the page.")
			}
			if v := who.From(ctx).Via; in.Alone != nil && *in.Alone == "answers" && (v == who.Chat || v == who.Assistant || v == who.Auto) {
				return Settings{}, fault.New(403, "needs-yes",
					"Das braucht ein Ja auf einer Karte. | Danach gehen Mails ohne Rückfrage raus. | Ich lege die Karte hin.",
					"This needs a yes on a card. | From then on emails go out without asking. | Call answerAlone: it lays that card down.")
			}
			days := (*string)(nil)
			if in.QuietDays != nil {
				s := strconv.Itoa(*in.QuietDays)
				days = &s
			}
			for k, v := range map[string]*string{"company": in.Company, "website": in.Website, "about": in.AboutUs, "lang": in.Lang, "signature." + me(ctx): in.Signature, "alone": in.Alone, "quiet": days} {
				if v != nil {
					if err := c.DB.SetSetting(ctx, k, strings.TrimSpace(*v)); err != nil {
						return Settings{}, err
					}
				}
			}
			c.DB.Tell("kit_setting")
			return c.current(ctx), nil
		})
	op.Add(c.R, op.Op{Name: "answerAlone", Kind: op.Reach, Rare: true, Title: words.T{De: "Die KI allein antworten lassen", En: "Let the AI answer by itself"}, Lasting: store.WhyAnew,
		About: "Lets the AI answer people who wrote first by itself, half an hour later, so one can still stop it. Only when the person asks for exactly that. Back to asking each time: saveSettings with alone: ask."},
		func(ctx context.Context, _ none) (Settings, error) {
			if err := c.DB.SetSetting(ctx, "alone", "answers"); err != nil {
				return Settings{}, err
			}
			c.DB.Tell("kit_setting")
			return c.current(ctx), nil
		}, op.Card(func(context.Context, none) (string, string) {
			return map[bool]string{true: "Wer zuerst schreibt, bekommt von mir ohne Rückfrage eine Antwort", false: "Whoever writes first gets an answer from me without asking you"}[c.Lang() == "de"], ""
		}))
	type website struct {
		Website string `json:"website"`
	}
	op.Add(c.R, op.Op{Name: "learnAboutUs", Kind: op.Write, Rare: true, Title: words.T{De: "Unsere Webseite gelesen", En: "Read our website"}, Does: words.T{De: "Unsere Webseite lesen", En: "Read our website"}, Lasting: store.WhyAnew,
		About: "Reads our own website and writes down what we do, for whom and what it costs. The person can change it with saveSettings."},
		func(ctx context.Context, in website) (Settings, error) {
			d := host(in.Website)
			if d == "" {
				return Settings{}, fault.Bad("Das ist keine Adresse einer Webseite. | | Sie sieht zum Beispiel so aus: example.com", "That is not a website address. | | It should look like this: example.com")
			}
			ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
			defer cancel()
			read := c.fetch
			if !c.Demo {
				read = site.Ours(c.Config.URL, in.Website).Read // it may run in this cell
			}
			ps, err := about(ctx, read, in.Website)
			if err != nil {
				return Settings{}, fault.New(502, "site-away", "Ich komme nicht auf eure Webseite. | "+d+" antwortet mir nicht. | Prüf die Adresse, oder erzähl mir in zwei Sätzen, was ihr macht.", "I cannot reach your website. | "+d+" does not answer. | Check the address, or tell me in two sentences what you do.").With(err)
			}
			type us struct {
				Company string `json:"company" jsonschema:"the company's name, without the legal form"`
				About   string `json:"about" jsonschema:"for a colleague who writes to customers: what they offer, for whom, what it costs if that is said, what sets them apart, how they talk to people (du or Sie). Five to eight short sentences. Only what is there"`
			}
			lang := map[bool]string{true: "German", false: "English"}[c.Lang() == "de"]
			u, err := ai.Ask[us](ctx, c.AI, ai.Req{What: "about-us", Effort: "low", Msgs: []ai.Msg{{Role: "user", Text: "These are the pages of the company you work for. Write down in " + lang + " what one has to know to speak for them.\n" + together(ps, 9000)}}})
			if err != nil {
				return Settings{}, err
			}
			set := map[string]string{"website": d, "about": u.About}
			if c.Company(ctx) == "" {
				set["company"] = u.Company
			}
			for k, v := range set {
				if err := c.DB.SetSetting(ctx, k, v); err != nil {
					return Settings{}, err
				}
			}
			c.DB.Tell("kit_setting")
			return c.current(ctx), nil
		})
}

// Today is what the first page shows.
type Today struct {
	Cards    []Card    `json:"cards" jsonschema:"prepared steps that wait for a decision, most important first"`
	Later    int       `json:"later" jsonschema:"how many were put off"`
	Ahead    []Moment  `json:"ahead" jsonschema:"meetings of the next seven days"`
	Ours     []Promise `json:"ours" jsonschema:"what we promised, due within a week or overdue"`
	Theirs   []Promise `json:"theirs" jsonschema:"what they promised and is overdue"`
	Lately   Lately    `json:"lately"`
	Reading  Reading   `json:"reading"`
	Boxes    int       `json:"boxes" jsonschema:"connected mailboxes"`
	Troubles []Mailbox `json:"troubles" jsonschema:"mailboxes that do not work"`
	Settled  bool      `json:"settled" jsonschema:"the CRM knows what we do"`
	Team     bool      `json:"team" jsonschema:"more than one person works here"`
	Others   int       `json:"others" jsonschema:"steps that wait for colleagues"`
}

// Card is a prepared step with the company it is about.
type Card struct {
	Proposal desk.Proposal `json:"proposal"`
	Company  *Company      `json:"company,omitempty"`
	Meeting  *Moment       `json:"meeting,omitempty" jsonschema:"the meeting it is about"`
	Whose    string        `json:"whose,omitempty" jsonschema:"the colleague it waits for, by name"`
	Dial     string        `json:"dial,omitempty" jsonschema:"for a call: whom, and on which number"`
}

// dial is whom to call at a company and on which number: whoever the step names, else whom we were last in touch with.
func (c *CRM) dial(ctx context.Context, x Company, title string) string {
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return ""
	}
	first := ""
	for _, p := range still(people) {
		ws := strings.Fields(p.Name)
		if p.Call == "" || len(ws) == 0 {
			continue
		}
		if strings.Contains(title, ws[len(ws)-1]) {
			return p.Name + ", " + p.Call
		}
		first = or(first, p.Name+", "+p.Call)
	}
	if first == "" && x.Phone != "" {
		return x.Name + ", " + x.Phone
	}
	return first
}

// Lately is what the AI did since yesterday morning.
type Lately struct {
	Mails     int      `json:"mails" jsonschema:"mails taken in"`
	Facts     int      `json:"facts" jsonschema:"things learned"`
	Promises  int      `json:"promises" jsonschema:"promises noted"`
	Kept      int      `json:"kept" jsonschema:"promises found to be kept"`
	Companies []string `json:"companies" jsonschema:"companies added"`
	Moved     []Deal   `json:"moved" jsonschema:"deals that went on to another stage"`
}

func (c *CRM) today() {
	op.Add(c.R, op.Op{Name: "getToday", Kind: op.Read, Brief: briefToday, Title: words.T{De: "Heute ansehen", En: "See today"},
		About: "What matters today: prepared steps to decide, meetings, promises that are due, and what the AI took care of since yesterday. For \"what is up\", \"what do I have to do\". With team: of all colleagues, with whose it is."},
		func(ctx context.Context, in struct {
			Team bool `json:"team,omitempty" jsonschema:"what is on everybody's desk, not only on this person's"`
		}) (Today, error) {
			var t Today
			sub := me(ctx)
			all, err := c.everyones(ctx)
			if err != nil {
				return t, err
			}
			t.Team = c.manyOfUs(ctx)
			var ps []desk.Proposal
			for _, p := range all {
				theirs := p.For != "" && p.For != sub
				if theirs {
					t.Others++
				}
				if !theirs || in.Team {
					ps = append(ps, p)
				}
			}
			for _, p := range ps {
				k := Card{Proposal: p}
				id := number(p.Ref, "company/")
				if d := number(p.Ref, "deal/"); d != 0 {
					id, _ = store.One[int64](ctx, c.DB, `SELECT company_id FROM deal WHERE id=?`, d)
				}
				if m := number(p.Ref, "moment/"); m != 0 {
					if at, err := c.moment(ctx, m); err == nil {
						at.Text, at.Foot = "", ""
						id, k.Meeting = at.CompanyID, &at
					}
				}
				for _, t := range []string{"promise", "person"} {
					if n := number(p.Ref, t+"/"); n != 0 {
						id, _ = store.One[int64](ctx, c.DB, `SELECT company_id FROM `+t+` WHERE id=?`, n)
					}
				}
				if p.For != "" && p.For != sub {
					k.Whose = c.somebody(ctx, p.For)
				}
				if id != 0 {
					if x, err := c.company(ctx, id); err == nil {
						k.Company = &x
						if p.Kind == stepCall && !who.From(ctx).Via.Hand() {
							k.Dial = c.dial(ctx, x, p.Title)
						}
					}
				}
				t.Cards = append(t.Cards, k)
			}
			t.Cards = c.within(t.Cards)
			inOrder(t.Cards)
			now, week := store.Now(), time.Now().AddDate(0, 0, 7)
			since := store.Time(time.Now().Add(-26 * time.Hour))
			get := func(f func() error) {
				if err == nil {
					err = f()
				}
			}
			get(func() error {
				t.Later, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE state IN ('later','timed') AND (for_sub='' OR for_sub=?)`, sub)
				return err
			})
			get(func() error {
				t.Ahead, err = store.All[Moment](ctx, c.DB, momentCols+`WHERE m.kind='meeting' AND m.state<>'off' AND (coalesce(nullif(m.end_at,''),m.at)>? OR m.at=?) AND m.at<? AND (? OR m.by_sub IN ('',?)) ORDER BY m.at LIMIT 20`, now, c.day(0)+"T00:00:00.000Z", store.Time(week), in.Team, sub)
				return err
			})
			get(func() error {
				t.Ours, err = store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.state='open' AND p.ours=1 AND p.due<>'' AND p.due<=? AND (? OR p.owner IN ('',?)) ORDER BY p.due LIMIT 20`, c.day(7), in.Team, sub)
				return err
			})
			get(func() error {
				t.Theirs, err = store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.state='open' AND p.ours=0 AND p.due<>'' AND p.due<? AND (? OR c.owner IN ('',?)) ORDER BY p.due LIMIT 20`, c.day(0), in.Team, sub)
				return err
			})
			get(func() error {
				l := &t.Lately
				if l.Mails, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM moment WHERE kind='mail' AND dir='them' AND at>=? AND at<=?`, since, now); err != nil {
					return err
				}
				if l.Facts, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM fact WHERE by_sub='' AND old=0 AND at>=?`, since); err != nil {
					return err
				}
				if l.Promises, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM promise WHERE moment_id IS NOT NULL AND at>=?`, since); err != nil {
					return err
				}
				if l.Kept, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM promise WHERE state='kept' AND done_at>=?`, since); err != nil {
					return err
				}
				if l.Companies, err = store.All[string](ctx, c.DB, `SELECT name FROM company WHERE at>=? AND source IN ('mail','website') ORDER BY id DESC LIMIT 30`, since); err != nil {
					return err
				}
				l.Moved, err = c.dealsWhere(ctx, `WHERE d.stage_at>=? AND d.at<d.stage_at ORDER BY d.stage_at DESC LIMIT 10`, since)
				return err
			})
			get(func() error { t.Reading, err = c.reading(ctx); return err })
			if err != nil {
				return t, err
			}
			bs, err := c.boxes(ctx)
			t.Boxes = len(bs)
			for _, b := range bs {
				if b.State == "trouble" && b.Sub == sub {
					t.Troubles = append(t.Troubles, b)
				}
			}
			t.Settled = c.aboutUs(ctx) != ""
			return t, err
		})
}
