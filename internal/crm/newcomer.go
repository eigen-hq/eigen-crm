package crm

import (
	"context"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Somebody new comes in with what one has at hand: a name, a number, an address. Whether that is a company
// or a person the name says, and a person is entered along with it, so that one can write and call right away.

type companyNew struct {
	companyIn
	Mail    string `json:"mail,omitempty" jsonschema:"a mail address of theirs, best of the one who one talks to"`
	Person  string `json:"person,omitempty" jsonschema:"who one talks to there. A single customer needs none: it is them"`
	Another bool   `json:"another,omitempty" jsonschema:"one of this name is here, and this is really another one"`
}

func (c *CRM) newcomers() {
	op.Add(c.R, op.Op{Name: "createCompany", Kind: op.Write, Said: []string{"mail", "person", "name", "website", "domain", "street", "zip", "city", "phone", "vat", "billingMail"}, Retold: []string{"about", "industry", "size", "came"}, Brief: briefOneCompany, Title: words.T{De: "Kunde angelegt", En: "Added a customer"}, Does: words.T{De: "Kunde anlegen", En: "Add a customer"},
		About: "Adds a company or a single customer, with who one talks to there: a name is enough, or the web address in its place. Look with findCompanies first. What their website says about them is filled in by itself a moment later, and mail with them comes in once their website, domain or address is known. A person whose address belongs to a company that is here is entered there: the answer is that company."}, c.newcomer)
}

func (c *CRM) newcomer(ctx context.Context, in companyNew) (Company, error) {
	s := in.set()
	byAddress(s)
	get := func(k string) string { v, _ := s[k].(string); return v }
	name := get("name")
	if name == "" {
		return Company{}, fault.Bad("Wie heißt der Kunde? | Ohne Namen finde ich ihn später nicht. | Gib einen Namen an, von einer Firma oder einem Menschen.", "What is the customer called? | Without a name I cannot find them later. | Give a name, of a company or a person.")
	}
	sole := isHuman(name) || !isFirm(name) && ownMail(name, in.Mail)
	if in.Sole != nil {
		sole = *in.Sole
	}
	if s["sole"] = sole; sole {
		name, _ = called(name, "")
		s["name"] = name
	}
	if at := get("city"); strings.ContainsAny(at, ",0123456789") { // the whole address in one line
		street, zip, city, land := address(at)
		s["city"] = city
		for k, v := range map[string]string{"street": street, "zip": zip, "country": land} {
			if get(k) == "" {
				s[k] = v
			}
		}
	}
	mails, err := addresses([]string{in.Mail})
	if err != nil {
		return Company{}, err
	}
	at := domain(in.Mail)
	person, _ := called(in.Person, "")
	switch {
	case person != "":
	case sole:
		person = name
	case len(mails) > 0:
		if person = byMail(mails[0]); role(mails[0]) || strings.Contains(person, "@") {
			person = name // the address of all of them
		}
	}
	if sole && at != "" && get("domain") == "" {
		if id, err := c.resolve(ctx, companyID{Domain: at}); err == nil {
			_, err := c.joins(ctx, id, person, get("phone"), mails)
			if err != nil {
				return Company{}, err
			}
			return c.company(ctx, id)
		}
		if bears(at, name) { // gesa@eichner-foto.example is her own, gesa@hafen.example is not
			s["domain"] = at
		}
	} else if get("domain") == "" && at != "" {
		s["domain"] = at
	}
	if !in.Another && !who.From(ctx).Via.Hand() {
		if err := c.namesake(ctx, name, s); err != nil {
			return Company{}, err
		}
	}
	var id int64
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if id, err = c.newCompany(ctx, s); err != nil || person == "" {
			return err
		}
		_, err = c.joins(ctx, id, person, get("phone"), mails)
		return err
	})
	if err != nil {
		return Company{}, err
	}
	return c.company(ctx, id)
}

// namesake refuses a second customer of the same name where nothing says that it is another one.
func (c *CRM) namesake(ctx context.Context, name string, s store.Set) error {
	get := func(k string) string { v, _ := s[k].(string); return v }
	all, err := store.All[Company](ctx, c.DB, companyCols)
	if err != nil {
		return err
	}
	for _, x := range all {
		if bare(x.Name) == bare(name) && bare(name) != "" && near(get("zip"), get("city"), x.Zip, x.City) && !apart([2]string{get("street"), dial(get("phone"), x.Country)}, [2]string{x.Street, dial(x.Phone, x.Country)}) {
			at := strings.TrimSuffix(x.Name+", "+x.City, ", ")
			return fault.New(409, "there-already",
				at+" gibt es hier schon. | Ein zweiter Eintrag würde teilen, was wir über sie wissen. | Nimm den vorhandenen: "+ref("company", x.ID)+".",
				at+" is here already. | A second entry would split what we know about them. | Use the one there is, "+ref("company", x.ID)+": updateCompany changes it, createPerson adds somebody. If this is really another one, give its town, or another: true.").Then("getCompany")
		}
	}
	return nil
}

// ownMail says whether an address at one of the big providers bears the name: gesa@gmx.de is a Gesa, and
// no company is called like that.
func ownMail(name, mail string) bool {
	l, _, ok := strings.Cut(mail, "@")
	return ok && domain(mail) == "" && len(strings.Fields(name)) > 1 && bears(l, name)
}

// bears says whether a part of the name stands in an address.
func bears(address, name string) bool {
	return slices.ContainsFunc(nameParts(name), func(p string) bool { return len(p) > 3 && strings.Contains(table.Fold(address), table.Fold(p)) })
}

// joins enters somebody at a company. A mobile number is theirs, any other may be everybody's there.
func (c *CRM) joins(ctx context.Context, company int64, name, phone string, mails []string) (id int64, err error) {
	x, err := c.company(ctx, company)
	if err != nil {
		return 0, err
	}
	people, err := c.peopleOf(ctx, company)
	if err != nil {
		return 0, err
	}
	for _, p := range people {
		if sameHuman(p.Name, name) {
			return p.ID, c.setMails(ctx, p.ID, append(p.Mails, mails...))
		}
	}
	p := store.Set{"company_id": company, "name": name, "at": store.Now()}
	if mobile(phone, x.Country) {
		p["mobile"] = phone
	} else if phone != x.Phone {
		p["phone"] = phone
	}
	return id, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if id, err = c.DB.Insert(ctx, "person", p); err != nil {
			return err
		}
		store.Note(ctx, ref("company", company), name)
		return c.setMails(ctx, id, mails)
	})
}
