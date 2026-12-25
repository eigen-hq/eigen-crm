package crm

import (
	"context"

	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// How one may approach someone for the first time is law, not taste, so a
// rule answers it and no model. It is a rule of thumb that keeps to the safe
// side, checked in December 2026:
//
//   - Germany, § 7 UWG: advertising by mail (and messages) needs consent
//     beforehand, between companies too, except to one's own customers for
//     similar things (§ 7 (3)). A call to a company needs a concrete reason
//     to think they want it. A call to a person who works alone needs their
//     consent, as to any private person.
//   - Austria, § 174 TKG 2021: calls and mails need consent, companies too.
//   - Letters are fine until someone objects.
//   - Whoever asks something on our website has agreed to an answer, not to advertising: consent has to
//     be express and given for that (§ 7 (2) no. 2 UWG; LG Köln, 7 April 2022, 81 O 88/21 on an address
//     typed into a contact form), and even an automatic acknowledgement may carry none (BGH, 15 December
//     2015, VI ZR 134/15). Nobody has proved yet that the address is theirs, either.
//
// Elsewhere it takes the strict reading for mail unless the country is known
// to allow it between companies.

// Basis is why a mail to them is fine.
type Basis string

const (
	Answer   Basis = "answer"   // they wrote to us or spoke with us
	Customer Basis = "customer" // they buy from us, and this is about similar things
	Consent  Basis = "consent"  // they agreed to it, and it is noted when and how
	NoAd     Basis = "no-ad"    // it sells nothing: something they asked for, a running matter
)

// Way is one way to reach them.
type Way struct {
	Kind Kind   `json:"kind"`
	May  string `json:"may" jsonschema:"yes, care (only as the reason says) or no"`
	Why  string `json:"why"`
}

// Contact is how one may approach a company.
type Contact struct {
	Basis Basis  `json:"basis,omitempty" jsonschema:"why mailing them is fine; empty: it is not, for advertising"`
	Ways  []Way  `json:"ways" jsonschema:"the recommended one first"`
	Note  string `json:"note,omitempty"`
}

// mailBetweenCompanies lists where a first mail from company to company is
// allowed until they object. Everywhere else it takes a consent.
var mailBetweenCompanies = map[string]bool{"US": true, "GB": true, "IE": true, "FR": true, "SE": true, "FI": true}

func (c *CRM) contact(ctx context.Context, x Company, people []Person) (Contact, error) {
	type said struct{ Spoke, Asked bool }
	s, err := store.One[said](ctx, c.DB, `SELECT EXISTS (SELECT 1 FROM moment WHERE company_id=?1 AND dir IN ('them','both') AND state<>'off' AND kind<>'enquiry' AND (at<?2 OR id NOT IN (SELECT moment_id FROM x_booked))) AS spoke,
		EXISTS (SELECT 1 FROM moment WHERE company_id=?1 AND (kind='enquiry' OR id IN (SELECT moment_id FROM x_booked))) AS asked`, x.ID, store.Now())
	if err != nil {
		return Contact{}, err
	}
	won, err := store.One[bool](ctx, c.DB, `SELECT EXISTS (SELECT 1 FROM deal WHERE company_id=? AND stage='won')`, x.ID)
	if err != nil {
		return Contact{}, err
	}
	people = still(people)
	agreed, against := false, len(people) > 0
	for _, p := range people {
		agreed = agreed || p.ConsentAt != ""
		against = against && p.ObjectedAt != ""
	}
	if s.Asked && !s.Spoke && !won && !agreed && !against {
		return onlyAsked.in(who.From(ctx).Lang), nil
	}
	return approach(x.Country, x.Sole, s.Spoke, won, agreed, against).in(who.From(ctx).Lang), nil
}

// onlyAsked is for people who came by our website and with whom nobody has spoken yet.
var onlyAsked = func() contact {
	w := words.T{De: "Sie haben über die Webseite gefragt. Die Antwort darauf ist erlaubt, Werbung für anderes braucht weiterhin ihre Zustimmung.", En: "They asked through the website. Answering that is fine, advertising anything else still needs their consent."}
	return contact{Answer, []way{{Mail, "care", w}, {Call, "care", w}, {Letter, "yes", words.T{De: "Ein Brief ist erlaubt, solange niemand widerspricht.", En: "A letter is fine unless they object."}}}}
}()

type way struct {
	kind Kind
	may  string
	why  words.T
}
type contact struct {
	basis Basis
	ways  []way
}

func (c contact) in(lang string) Contact {
	out := Contact{Basis: c.basis}
	for _, w := range c.ways {
		out.Ways = append(out.Ways, Way{w.kind, w.may, w.why.In(lang)})
	}
	return out
}

func approach(country string, sole, spoke, won, agreed, against bool) contact {
	if country == "" {
		country = "DE"
	}
	switch {
	case against:
		no := words.T{De: "Sie haben gesagt, dass sie nicht angesprochen werden möchten.", En: "They said they do not want to be approached."}
		return contact{"", []way{{Mail, "no", no}, {Call, "no", no}, {Letter, "no", no}}}
	case spoke:
		w := words.T{De: "Ihr seid schon im Gespräch.", En: "You are already in touch."}
		call := way{Call, "yes", w}
		if sole || country == "AT" {
			call = way{Call, "care", words.T{De: "Ihr seid schon im Gespräch. Zu eurer gemeinsamen Sache dürft ihr anrufen, ein Werbeanruf für anderes braucht hier ihre Zustimmung.", En: "You are already in touch. Calling about what you are talking about is fine, a sales call about anything else needs their consent here."}}
		}
		return contact{Answer, []way{{Mail, "yes", w}, call, {Letter, "yes", w}}}
	case won && !agreed:
		return toCustomers(country, sole)
	case agreed:
		w := words.T{De: "Sie haben zugestimmt, das ist festgehalten.", En: "They agreed, and it is noted."}
		return contact{Consent, []way{{Mail, "yes", w}, {Call, "yes", w}, {Letter, "yes", w}}}
	}
	letter := way{Letter, "yes", words.T{De: "Ein Brief ist erlaubt, solange niemand widerspricht.", En: "A letter is fine unless they object."}}
	call := way{Call, "care", words.T{De: "Ein Anruf geht mit einem konkreten Grund, warum es genau diese Firma interessiert. Ein Pauschalanruf nicht.", En: "A call is fine with a concrete reason why this particular company would care. Bulk calling is not."}}
	mail := way{Mail, "no", words.T{De: "Eine erste Werbemail braucht hier vorher ihre Zustimmung, auch zwischen Firmen.", En: "A first advertising email needs their consent beforehand here, even between companies."}}
	switch {
	case sole:
		call = way{Call, "no", words.T{De: "Privatleute und alle, die allein arbeiten, dürft ihr nur mit ihrer Zustimmung zur Werbung anrufen.", En: "You may only make a sales call to private people, and to anyone who works alone, if they have agreed to it."}}
		return contact{"", []way{letter, call, mail}}
	case country == "AT":
		call = way{Call, "no", words.T{De: "In Österreich braucht auch ein Werbeanruf bei Firmen vorher die Zustimmung.", En: "In Austria a sales call needs consent first, even to companies."}}
		return contact{"", []way{letter, call, mail}}
	case mailBetweenCompanies[country]:
		mail = way{Mail, "care", words.T{De: "Zwischen Firmen ist eine erste Mail hier erlaubt. Sie sagt, wer schreibt und wie man widerspricht.", En: "Between companies a first email is fine here. It says who is writing and how to opt out."}}
		return contact{"", []way{mail, call, letter}}
	}
	return contact{"", []way{call, letter, mail}}
}

// toCustomers is how one may get in touch with a customer who has not said anything lately: that is advertising
// again, and what was said long ago is no yes to it. Checked in December 2026:
//
//   - Mail: § 7 (3) UWG and § 174 (4) TKG 2021 allow it to one's own customers for similar things, until they
//     object, when every mail says that they can.
//   - Calls: that exception is for mail alone (it names § 7 (2) no. 2, not no. 1). § 7 (2) no. 1 UWG wants at
//     least a presumed consent, which a customer's own running matter gives between companies, and an express
//     one from a private person, as whom someone who works alone is treated here. § 174 (1) TKG 2021 wants
//     consent from everybody. A call that sells nothing, such as when the delivery comes, is no advertising.
func toCustomers(country string, sole bool) contact {
	mail := way{Mail, "yes", words.T{De: "Eine Mail ist hier erlaubt, weil sie bei euch gekauft haben. Darin steht, dass sie widersprechen können.", En: "An email is fine here because they bought from you. It says that they can opt out."}}
	call := way{Call, "care", words.T{De: "Ein Anruf ist in Ordnung, weil es um ihre eigene Sache geht.", En: "A call is fine because it is about their own matter."}}
	letter := way{Letter, "yes", words.T{De: "Ein Brief ist erlaubt, solange niemand widerspricht.", En: "A letter is fine unless they object."}}
	switch {
	case sole:
		call = way{Call, "care", words.T{De: "Zu ihrem laufenden Auftrag dürft ihr anrufen. Ein Werbeanruf braucht bei Privatleuten und allen, die allein arbeiten, vorher ihre Zustimmung.", En: "Calling about their running order is fine. A sales call to private people, and to anyone who works alone, needs their consent first."}}
	case country == "AT":
		call = way{Call, "care", words.T{De: "Zu ihrem laufenden Auftrag dürft ihr anrufen. Ein Werbeanruf braucht in Österreich auch bei Kunden vorher die Zustimmung.", En: "Calling about their running order is fine. In Austria a sales call needs consent first, even to customers."}}
	}
	return contact{Customer, []way{mail, call, letter}}
}

// backInTouch is the same after a long silence. Nothing runs then that a call could be about, so where a
// sales call needs consent it is a no.
func backInTouch(country string, sole, agreed, against bool) contact {
	if against || agreed {
		return approach(country, sole, false, true, agreed, against)
	}
	k := toCustomers(country, sole)
	for i, w := range k.ways {
		if w.kind != Call {
			continue
		}
		switch {
		case sole:
			k.ways[i] = way{Call, "no", words.T{De: "Privatleute und alle, die allein arbeiten, dürft ihr nur mit ihrer Zustimmung zur Werbung anrufen.", En: "You may only make a sales call to private people, and to anyone who works alone, if they have agreed to it."}}
		case country == "AT":
			k.ways[i] = way{Call, "no", words.T{De: "In Österreich braucht ein Werbeanruf auch bei Kunden vorher die Zustimmung.", En: "In Austria a sales call needs consent first, even to customers."}}
		}
	}
	return k
}
