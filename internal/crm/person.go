package crm

import (
	"context"
	"errors"
	"maps"
	"net/mail"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Person is someone at a company.
type Person struct {
	ID         int64    `json:"id"`
	CompanyID  int64    `json:"companyId" db:"company_id"`
	Company    string   `json:"company"`
	Name       string   `json:"name"`
	Role       string   `json:"role,omitempty"`
	Mails      []string `json:"mails" db:"mails,json"`
	Phone      string   `json:"phone,omitempty"`
	Mobile     string   `json:"mobile,omitempty"`
	Call       string   `json:"call,omitempty" jsonschema:"the number to call them on: their mobile, else the one at their desk"`
	About      string   `json:"about,omitempty"`
	Lang       string   `json:"lang,omitempty" jsonschema:"the language they write in, two letters"`
	ConsentAt  string   `json:"consentAt,omitempty" db:"consent_at" jsonschema:"since when they agree to being sent offers"`
	ConsentHow string   `json:"consentHow,omitempty" db:"consent_how" jsonschema:"how they gave it"`
	ObjectedAt string   `json:"objectedAt,omitempty" db:"objected_at" jsonschema:"since when they do not want to be approached"`
	Left       string   `json:"left,omitempty" db:"left_on" jsonschema:"since when they no longer work there: nobody writes to them any more, what was said stays"`
	LastAt     string   `json:"lastAt,omitempty" db:"last_at" jsonschema:"the last contact"`
}

const personCols = `SELECT p.id, coalesce(p.company_id,0) AS company_id, coalesce(c.name,'') AS company, p.name, p.role, p.phone, p.mobile, coalesce(nullif(p.mobile,''),p.phone) AS call, p.about, p.lang, p.consent_at, p.consent_how, p.objected_at, p.left_on,
  (SELECT json_group_array(mail) FROM (SELECT mail FROM address WHERE person_id=p.id ORDER BY id)) AS mails,
  coalesce((SELECT max(m.at) FROM moment_person x JOIN moment m ON m.id=x.moment_id WHERE x.person_id=p.id AND m.dir<>'none' AND m.at<=strftime('%Y-%m-%dT%H:%M:%fZ','now') AND m.state<>'off' AND m.thread NOT LIKE 'many:%'),'') AS last_at
  FROM person p LEFT JOIN company c ON c.id=p.company_id `

// peopleOf are the people of a company, whoever one last had to do with first. Those who left come last.
func (c *CRM) peopleOf(ctx context.Context, company int64) ([]Person, error) {
	return store.All[Person](ctx, c.DB, personCols+`WHERE p.company_id=? ORDER BY p.left_on<>'', last_at DESC, p.id`, company)
}

// still are those who work there today.
func still(people []Person) []Person {
	return slices.DeleteFunc(slices.Clone(people), func(p Person) bool { return p.Left != "" })
}

func (c *CRM) person(ctx context.Context, id int64) (Person, error) {
	p, err := store.One[Person](ctx, c.DB, personCols+`WHERE p.id=?`, id)
	if errors.Is(err, store.ErrNone) {
		return p, c.notHere(ctx, "person", id, "Einen Menschen mit der Nummer", "person", "findPeople")
	}
	return p, err
}

// People is a list of them.
type People struct {
	People []Person `json:"people"`
	Near   bool     `json:"near,omitempty" jsonschema:"you looked for a phone number and nobody has it, but it is an extension of the office where these work"`
	Like   []Person `json:"like,omitempty" jsonschema:"nobody is called that; these names come closest. Ask whether one of them is meant"`
}

// Known is a person with what one wants to know when they call or write.
type Known struct {
	Person   Person    `json:"person"`
	Company  Company   `json:"company"`
	Deals    []Deal    `json:"deals"`
	Moments  []Moment  `json:"moments" jsonschema:"the last ten"`
	Promises []Promise `json:"promises" jsonschema:"open ones"`
	Facts    []Fact    `json:"facts"`
}

type personIn struct {
	CompanyID *int64    `json:"companyId,omitempty"`
	Name      *string   `json:"name,omitempty"`
	Role      *string   `json:"role,omitempty"`
	Mails     *[]string `json:"mails,omitempty" jsonschema:"all their addresses, the usual one first"`
	Phone     *string   `json:"phone,omitempty"`
	Mobile    *string   `json:"mobile,omitempty"`
	About     *string   `json:"about,omitempty" jsonschema:"what is good to know about them, for work"`
	Lang      *string   `json:"lang,omitempty"`
	Left      *op.Day   `json:"left,omitempty" jsonschema:"the day from which on they no longer work there; empty: they do after all. To say it today, leaveOut"`
}

func (in personIn) set() store.Set {
	s := store.Set{}
	put(s, "company_id", in.CompanyID)
	put(s, "name", text(in.Name))
	put(s, "role", text(in.Role))
	put(s, "phone", text(in.Phone))
	put(s, "mobile", text(in.Mobile))
	put(s, "about", text(in.About))
	put(s, "lang", text(in.Lang))
	put(s, "left_on", text(in.Left))
	return s
}

func (c *CRM) setMails(ctx context.Context, person int64, mails []string) error {
	var good []string
	for _, m := range mails {
		if m = strings.ToLower(strings.TrimSpace(m)); m == "" {
			continue
		}
		if _, err := mail.ParseAddress(m); err != nil {
			return fault.Bad("„"+m+"“ ist keine Mailadresse. | | Schau noch einmal nach.", "\""+m+"\" is not an email address. | | Have another look.")
		}
		if other, err := store.One[Person](ctx, c.DB, personCols+`JOIN address a ON a.person_id=p.id WHERE a.mail=? AND p.id<>?`, m, person); err == nil {
			return fault.New(409, "address-taken", "Diese Adresse gehört schon jemandem. | "+m+" steht bei "+other.Name+". | Trag sie dort aus, oder nimm den vorhandenen Eintrag.",
				"This address already belongs to someone. | "+m+" is with "+other.Name+". | Remove it there, or use the entry that exists.")
		}
		if !slices.Contains(good, m) {
			good = append(good, m)
		}
	}
	has, err := store.All[string](ctx, c.DB, `SELECT mail FROM address WHERE person_id=? ORDER BY id`, person)
	if err != nil || slices.Equal(has, good) {
		return err
	}
	p, err := c.person(ctx, person)
	if err != nil {
		return err
	}
	if err := c.keepNo(ctx, p.ObjectedAt, slices.DeleteFunc(has, func(m string) bool { return slices.Contains(good, m) })...); err != nil {
		return err
	}
	if _, _, err := c.DB.Exec(ctx, `DELETE FROM address WHERE person_id=?`, person); err != nil {
		return err
	}
	for _, m := range good {
		if _, err := c.DB.Insert(ctx, "address", store.Set{"person_id": person, "mail": m}); err != nil {
			return err
		}
	}
	return c.stillNo(ctx, person, good...)
}

func (c *CRM) people() {
	type findPeople struct {
		Q string `json:"text,omitempty" also:"q" jsonschema:"words in any order: a name, and what else is known, such as the company, the town, a mail address; or a phone number. Empty: the latest contacts"`
	}
	type found struct {
		Person
		URL string `json:"url"`
	}
	short := op.Short(func(_ context.Context, p People) any {
		if len(p.People) > wholeUntil {
			return p
		}
		return struct {
			People
			List []found `json:"people"`
		}{p, each(p.People, func(x Person) found { return found{x, c.opens("person", x.ID)} })}
	})
	op.Add(c.R, op.Op{Name: "findPeople", Kind: op.Read, Brief: short, Title: words.T{De: "Menschen suchen", En: "Find people"},
		About: "Finds people at the companies we know, by name, mail address, company, or by the phone number of someone who called. The number of a front desk leads to a company: findCompanies. Our own colleagues are in listPeople."},
		func(ctx context.Context, in findPeople) (People, error) {
			if cs, near, ok, err := c.callers(ctx, in.Q); ok || err != nil {
				_, ids := whose(cs)
				if err != nil || ids == "" {
					return People{People: []Person{}}, err
				}
				ps, err := store.All[Person](ctx, c.DB, personCols+`WHERE p.id IN (`+ids+`) ORDER BY last_at DESC LIMIT 50`)
				return People{People: ps, Near: near}, err
			}
			ws := wants(in.Q)
			if len(ws) == 0 {
				ps, err := store.All[Person](ctx, c.DB, personCols+`ORDER BY last_at DESC, p.id DESC LIMIT 50`)
				return People{People: ps}, err
			}
			x, err := c.everyone(ctx)
			if err != nil {
				return People{}, err
			}
			found := x.people(ws)
			ps, err := store.All[Person](ctx, c.DB, personCols+`WHERE p.id IN (`+those(slices.Collect(maps.Keys(found)))+`) ORDER BY last_at DESC, p.id DESC`)
			slices.SortStableFunc(ps, func(a, b Person) int { return found[b.ID] - found[a.ID] })
			out := People{People: ps[:min(len(ps), 50)]}
			if len(ps) > 0 || err != nil {
				return out, err
			}
			// Nobody is called that, but a company is: then its people are meant.
			if cs, _ := x.search(ws); len(cs) > 0 && !who.From(ctx).Via.Hand() {
				var ids []int64
				for _, h := range cs[:min(len(cs), 5)] {
					ids = append(ids, h.id)
				}
				ps, err := store.All[Person](ctx, c.DB, personCols+`WHERE p.company_id IN (`+those(ids)+`) ORDER BY last_at DESC, p.id DESC LIMIT 50`)
				if len(ps) > 0 || err != nil {
					return People{People: ps}, err
				}
			}
			for _, h := range x.near(ws, 3) {
				if p, err := c.person(ctx, h.person); err == nil {
					out.Like = append(out.Like, p)
				}
			}
			return out, nil
		})
	type personID struct {
		ID   int64  `json:"id,omitempty" jsonschema:"the person's number: 7 for person/7"`
		Mail string `json:"mail,omitempty" jsonschema:"or one of their mail addresses"`
	}
	op.Add(c.R, op.Op{Name: "getPerson", Kind: op.Read, Brief: briefPerson, Title: words.T{De: "Mensch ansehen", En: "See a person"},
		About: "Who someone is, by number or mail address: their company and who looks after it, open deals, the last contacts, open promises and what we know about them."},
		func(ctx context.Context, in personID) (Known, error) {
			var k Known
			var err error
			if in.ID == 0 {
				if in.ID, err = store.One[int64](ctx, c.DB, `SELECT person_id FROM address WHERE mail=?`, strings.ToLower(strings.TrimSpace(in.Mail))); err != nil {
					return k, fault.Missing("Diesen Menschen", "This person")
				}
			}
			if k.Person, err = c.person(ctx, in.ID); err != nil {
				return k, err
			}
			if k.Company, err = c.company(ctx, k.Person.CompanyID); err != nil {
				return k, err
			}
			if k.Deals, err = c.dealsWhere(ctx, `WHERE d.company_id=? AND d.stage<>'lost' ORDER BY d.id DESC`, k.Company.ID); err != nil {
				return k, err
			}
			if k.Moments, err = store.All[Moment](ctx, c.DB, momentCols+`WHERE m.id IN (SELECT moment_id FROM moment_person WHERE person_id=?) AND m.state<>'off' ORDER BY m.at DESC LIMIT 10`, in.ID); err != nil {
				return k, err
			}
			for i := range k.Moments {
				k.Moments[i].Text = ""
			}
			if k.Promises, err = store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.company_id=? AND p.state='open' ORDER BY p.due=''  , p.due`, k.Company.ID); err != nil {
				return k, err
			}
			k.Facts, err = store.All[Fact](ctx, c.DB, factCols+`WHERE f.person_id=? AND f.old=0 ORDER BY f.id DESC`, in.ID)
			return k, err
		})
	op.Add(c.R, op.Op{Name: "createPerson", Kind: op.Write, Said: []string{"name", "mails", "phone", "mobile"}, Retold: []string{"role", "about"}, Title: words.T{De: "Mensch angelegt", En: "Added a person"}, Does: words.T{De: "Mensch anlegen", En: "Add a person"},
		About: "Adds someone at a company we know. Look with findPeople first. A customer without a company gets a company of their own with sole set."},
		func(ctx context.Context, in personIn) (Person, error) {
			s := in.set()
			if n, _ := s["name"].(string); n == "" {
				return Person{}, fault.Bad("Wie heißt der Mensch? | | Gib einen Namen an.", "What is this person called? | | Give me a name.")
			}
			if in.CompanyID == nil {
				return Person{}, fault.Bad("Zu welcher Firma gehört der Mensch? | Hier hängt jeder an einer Firma, auch wer allein arbeitet. | Such die Firma oder leg sie an.", "Which company do they belong to? | Everyone here belongs to a company, even people who work alone. | Find the company or add it.").Then("createCompany")
			}
			x, err := c.company(ctx, *in.CompanyID)
			if err != nil {
				return Person{}, err
			}
			var id int64
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				s["at"] = store.Now()
				var err error
				if id, err = c.DB.Insert(ctx, "person", s); err != nil {
					return err
				}
				store.Note(ctx, ref("company", x.ID), *in.Name)
				if in.Mails != nil {
					return c.setMails(ctx, id, *in.Mails)
				}
				return nil
			})
			if err != nil {
				return Person{}, err
			}
			return c.person(ctx, id)
		})
	type update struct {
		ID int64 `json:"id"`
		personIn
	}
	op.Add(c.R, op.Op{Name: "updatePerson", Kind: op.Write, Said: []string{"name", "mails", "phone", "mobile"}, Retold: []string{"role", "about"}, Title: words.T{De: "Mensch geändert", En: "Changed a person"}, Does: words.T{De: "Mensch ändern", En: "Change a person"},
		About: "Changes someone's details or moves them to another company. Only the fields given change. What is set here stays: the AI does not write over it later."},
		func(ctx context.Context, in update) (Person, error) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return p, err
			}
			store.Note(ctx, ref("company", p.CompanyID), p.Name)
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if err := c.change(ctx, "person", p.ID, in.set()); err != nil {
					return err
				}
				if in.Left != nil && *in.Left == "" { // they do work there: what was read about it is not true
					ids, err := store.All[int64](ctx, c.DB, `SELECT id FROM fact WHERE person_id=? AND key IN (?,?)`, p.ID, worksThere.De, worksThere.En)
					if err != nil {
						return err
					}
					for _, id := range ids {
						if err := c.DB.Delete(ctx, "fact", id); err != nil {
							return err
						}
					}
				}
				if in.Mails != nil {
					return c.setMails(ctx, p.ID, *in.Mails)
				}
				return nil
			})
			if err != nil {
				return p, err
			}
			return c.person(ctx, p.ID)
		})
	type consent struct {
		ID  int64  `json:"id" jsonschema:"the person's number"`
		Yes bool   `json:"yes" jsonschema:"true: they agreed to be sent offers. false: they do not want to be approached"`
		How string `json:"how" jsonschema:"when and how they said so, such as: asked for our news at the fair on 3 March. This is the proof."`
	}
	op.Add(c.R, op.Op{Name: "noteConsent", Kind: op.Write, Rare: true, Title: words.T{De: "Einwilligung festgehalten", En: "Noted a consent"}, Does: words.T{De: "Einwilligung festhalten", En: "Note a consent"},
		About: "Keeps that someone agreed to being sent offers, or that they do not want to be approached. Only what they really said, with when and how: it is the proof the law asks for. When they do not want it any more, keep that right away, without asking."},
		func(ctx context.Context, in consent) (Person, error) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return p, err
			}
			if strings.TrimSpace(in.How) == "" {
				return p, fault.Bad("Wie haben sie das gesagt? | Ohne diesen Satz ist es kein Nachweis. | Schreib kurz auf, wann und wie.", "How did they say so? | Without that sentence it proves nothing. | Write down briefly when and how.")
			}
			store.Note(ctx, ref("company", p.CompanyID), p.Name)
			if !in.Yes {
				if err := c.object(ctx, p, store.Now(), in.How); err != nil {
					return p, err
				}
				return c.person(ctx, p.ID)
			}
			if err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				for _, m := range p.Mails {
					h, err := c.mark(ctx, m)
					if err != nil {
						return err
					}
					if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_never WHERE hash=?`, h); err != nil {
						return err
					}
				}
				return c.DB.Update(ctx, "person", p.ID, store.Set{"consent_at": store.Now(), "consent_how": in.How, "objected_at": ""})
			}); err != nil {
				return p, err
			}
			return c.person(ctx, p.ID)
		}, op.Asks("Noting that they agreed", func(_ context.Context, in consent) bool { return in.Yes }), op.Card(func(ctx context.Context, in consent) (string, string) {
			p, err := c.person(ctx, in.ID)
			if err != nil {
				return "", ""
			}
			return said(ctx, p.Name+" hat Angeboten zugestimmt?", "Did "+p.Name+" agree to offers?"), ref("person", p.ID)
		}))
}
