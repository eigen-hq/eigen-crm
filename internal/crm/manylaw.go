package crm

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/words"
)

// Whether one mail may go to many is law too, and the law asks two things: what it is about, and what
// there is between us and each of them. Both in December 2026:
//
//   - A word about what already runs between us (closed days, a new price for what they get, a new contact)
//     belongs to the contract: Art. 6 (1) (b) and (f) GDPR. It is no advertising as long as nothing in it is
//     meant to sell. One such line makes the whole mail advertising (BGH, 15 December 2015, VI ZR 134/15 on a
//     slogan below an automatic answer; 10 July 2018, VI ZR 225/17 on a survey that came with an invoice).
//     The same holds for whoever wrote to us lately and waits for something, before anything is sold: steps they
//     asked for before a contract stand in Art. 6 (1) (b) GDPR beside the contract itself. What somebody typed into
//     the page for enquiries does not count: nobody knows yet that the address is theirs.
//   - Advertising by mail takes an express consent beforehand, between companies too (§ 7 (2) no. 2 UWG).
//   - Except to customers (§ 7 (3) UWG): the address came with a sale, it is about our own, similar things,
//     they have not objected, and each mail says clearly that they can object at any time at no cost beyond
//     the usual rates of sending one. The exception is read narrowly (KG, 5 W 59/11), an enquiry is no sale
//     (CJEU, C-654/23, on Art. 13 (2) of Directive 2002/58), and after years of silence it is over (AG München,
//     14 February 2023, 161 C 12736/22).
//   - Austria adds a list where companies and people object to all of it, which has to be looked through
//     first (§ 174 (4) TKG 2021, § 7 (2) ECG). We cannot, so there it takes a consent.
//   - Who objected gets none any more, whatever the reason (Art. 21 (2) and (3) GDPR), and learns of that
//     right in a way that is clear and set apart from the rest (Art. 21 (4)).
//
// A model says what a mail is about. Words that sell make it advertising whatever the model says, and doubt
// counts as advertising. Who gets it, no model says.

// Topic is what a mail to many is about, as the law asks it.
type Topic string

const (
	TopicNews  Topic = "news"  // what already runs between us and them: closed days, a new price for what they get, a new contact
	TopicOffer Topic = "offer" // advertising for our own things, like those they bought
	TopicOther Topic = "other" // any other advertising, such as for a partner
)

// strictest is the one of two that allows less.
func strictest(a, b Topic) Topic {
	rank := []Topic{TopicNews, TopicOffer, TopicOther}
	return rank[max(slices.Index(rank, a), slices.Index(rank, b))]
}

// selling are words that sell. They cost a few customers a harmless line about their right to object, where
// leaving them out could cost us a warning letter.
var selling = regexp.MustCompile(`(?i)rabatt|gutschein|sonderpreis|sonderangebot|aktions?(preis|woche|angebot)|\d ?% (auf|günstiger|weniger|off)|prozent (auf|günstiger|weniger|rabatt)|gratis|geschenkt|neu (im|in unserem|bei uns im) (sortiment|angebot|programm)|jetzt (bestellen|sichern|kaufen|probieren|testen)|nur für kurze zeit|solange der vorrat|unser(e|en)? angebot|wir empfehlen|special offer|discount|voucher|coupon|for free|on sale|order now|new in our|while stocks last|limited time`)

// sells is the part of a text that sells; empty: nothing does.
func sells(text string) string {
	at := selling.FindStringIndex(text)
	if at == nil {
		return ""
	}
	return cut(sentence(text, at[0]), 120)
}

// bond is what there is between us and a company.
type bond struct {
	won, talks, spoke bool
	last              time.Time // the last word or the last sale; zero: nobody knows, as with customers from a list
}

// stillWaits is for how many days somebody who wrote or talked to us still waits for what comes of it.
const stillWaits = 90

// noAsked is a company that has bought nothing and is only in touch with us. "All customers" does not mean them, but whoever
// says it may well be thinking of them too: they stand beside it with their name, and a word takes them in.
const noAsked = "asked"

// lapsed is after how long without a word somebody no longer counts as a customer here.
const lapsed = 2 * 365 * 24 * time.Hour

// mayGet says why somebody does not get a mail to many; empty: they do.
func mayGet(about Topic, x Company, p Person, b bond, now time.Time) string {
	switch asleep := !b.last.IsZero() && now.Sub(b.last) > lapsed; {
	case p.ObjectedAt != "":
		return "objected"
	case p.Left != "":
		return "left"
	case p.ConsentAt != "":
		return ""
	case about == TopicNews && (b.won && !asleep || b.talks):
		return ""
	case b.won && asleep:
		return "asleep"
	case about == TopicNews:
		return "nothing"
	case about == TopicOffer && x.Country == "AT":
		return "austria"
	case about == TopicOffer && (b.won || b.spoke && !x.Sole && mailBetweenCompanies[x.Country]):
		return ""
	}
	return "consent"
}

// whyNot says it for people. Their names stand beside it.
var whyNot = map[string]words.T{
	"out":      {De: "Von dir herausgenommen", En: "Taken out by you"},
	"objected": {De: "Möchten keine Mails von euch", En: "Do not want mail from you"},
	"left":     {De: "Arbeiten dort nicht mehr", En: "No longer work there"},
	"consent":  {De: "Das wäre Werbung, und zugestimmt haben sie nicht", En: "This would be advertising, and they have not agreed to it"},
	"austria":  {De: "In Österreich braucht Werbung ihre Zustimmung oder einen Blick in die Sperrliste, und den kann ich nicht tun", En: "In Austria advertising needs their consent or a check against the list of people who object, which I cannot do"},
	"asleep":   {De: "Seit über zwei Jahren kein Kontakt mehr", En: "No contact for more than two years"},
	"nothing":  {De: "Haben nichts bei euch gekauft und zuletzt auch keine Mail geschrieben", En: "Have bought nothing from you, and have not sent an email lately"},
	noAsked:    {De: "Noch keine Kunden", En: "Not customers yet"},
	"address":  {De: "Von ihnen habt ihr keine Mailadresse", En: "You have no email address for them"},
	"dead":     {De: "Dort kam schon einmal eine Mail zurück", En: "An email to them bounced before"},
	"twice":    {De: "Haben sie schon bekommen", En: "Already have it"},
	"most":     {De: "Mehr als 500 auf einmal gehen nicht über ein gewöhnliches Postfach", En: "More than 500 at once are too many for an ordinary mailbox"},
	"stopped":  {De: "Ging nicht mehr hinaus", En: "Did not go out before it stopped"},
}

// besideWhy says why somebody who only asked is not in it, by what the law would say to taking them in; empty: it may.
func besideWhy(no string) words.T {
	switch no {
	case "":
		return words.T{De: "Noch keine Kunden, aber mit euch im Gespräch", En: "Not customers yet, but in touch with you"}
	case "nothing":
		return words.T{De: "Haben bisher nur über eure Anfrageseite geschrieben. Sag es ihnen in eurer Antwort", En: "Have only written through your enquiry page so far. Tell them in your reply"}
	}
	yet, why := whyNot[noAsked], whyNot[no]
	return words.T{De: yet.De + ". " + why.De, En: yet.En + ". " + why.En}
}

// verdict says to the person what the law makes of the mail.
func (t Topic) verdict() words.T {
	switch t {
	case TopicNews:
		return words.T{De: "Keine Werbung: Es geht um das, was zwischen euch schon läuft.", En: "Not advertising: it is about business you already have."}
	case TopicOffer:
		return words.T{De: "Das ist Werbung. Eure Kunden dürfen sie bekommen, solange jede Mail sagt, wie man widerspricht. Das steht unten in jeder.", En: "This is advertising. Your customers may get it as long as every email says how to opt out. It says so at the end of each."}
	}
	return words.T{De: "Das ist Werbung für etwas anderes als das, was sie bei euch kaufen. Die dürfen nur Leute bekommen, die zugestimmt haben.", En: "This is advertising for something other than what they buy from you. Only people who agreed to it may get it."}
}

// objecting is the line below every mail that advertises. The program writes it, and nobody can take it out.
func objecting(way, link string) string {
	switch way {
	case "du":
		return "Du möchtest solche Mails nicht mehr? Dann antworte kurz mit „Abmelden“ oder klick hier, jederzeit und kostenlos: " + link
	case "sie":
		return "Sie möchten solche Mails nicht mehr? Dann antworten Sie kurz mit „Abmelden“ oder klicken Sie hier, jederzeit und kostenlos: " + link
	}
	return "Would you rather not get emails like this? Reply with \"unsubscribe\" or click here, at any time and free of charge: " + link
}

// signingOff is a short answer that says nothing but no. Longer ones are read like any other mail.
var signingOff = regexp.MustCompile(`(?i)^\W*((bitte|please)\W+)?(mich\W+|uns\W+)?(abmelden|abbestellen|austragen|unsubscribe|stopp?|remove me|keine (weiteren )?(mails?|e-mails?|werbung|newsletter)( mehr)?|no more (mails?|emails?))(\W+(bitte|please|danke|thanks|thank you))*\W*$`)

// signsOff says whether an answer to a mail to many is somebody's no, and with which words.
func signsOff(subject, text string) string {
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		} else if signingOff.MatchString(l) {
			return l
		}
		break // whatever comes first is what they say
	}
	if signingOff.MatchString(subject) {
		return subject
	}
	return ""
}

// absent is the subject of an answer nobody wrote. Most say so in their head, some only here.
var absent = regexp.MustCompile(`(?i)^\W*(automatische antwort|automatic reply|auto(matic)?[- ]?(reply|response|antwort)|abwesenheits(notiz|benachrichtigung|assistent)|abwesend\b|out of (the )?office|réponse automatique|risposta automatica|respuesta automática)`)

var (
	iban    = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]{4}){3,7}(?: ?[A-Z0-9]{1,3})?\b`)
	anyLink = regexp.MustCompile(`(?i)\b(?:https?://|www\.)[^\s<>"]+`)
	figures = regexp.MustCompile(`\d+(?:[.,]\d+)*`)
)

// unusual is what somebody should look at twice before many get it. ours says whether an address is our own.
func unusual(said, text string, ours func(string) bool) (out []words.T) {
	add := func(de, en string) { out = append(out, words.T{De: de, En: en}) }
	if a := iban.FindString(text); a != "" {
		add("Im Text steht eine Bankverbindung: "+a+". Vergleich sie, bevor das hinausgeht.", "The text holds bank details: "+a+". Compare them before this goes out.")
	}
	rest := iban.ReplaceAllString(text, " ")
	for _, l := range anyLink.FindAllString(rest, -1) {
		l = strings.TrimRight(l, ".,;:!?)")
		u, err := url.Parse(map[bool]string{true: "https://"}[!strings.Contains(l, "://")] + l)
		if err != nil || !ours("x@"+u.Hostname()) {
			add("Der Link führt nicht auf eure Webseite: "+l, "This link does not lead to your website: "+l)
		}
	}
	rest = anyLink.ReplaceAllString(rest, " ")
	for _, a := range aMail.FindAllString(rest, -1) {
		if !ours(a) {
			add("Diese Adresse ist nicht von euch: "+a, "This address is not one of yours: "+a)
		}
	}
	rest = aMail.ReplaceAllString(rest, " ")
	var odd []string
	had := figures.FindAllString(said, -1)
	for _, f := range figures.FindAllString(rest, -1) {
		if !slices.Contains(had, f) && !slices.Contains(odd, f) && !strings.Contains(said, f) {
			odd = append(odd, f)
		}
	}
	if len(odd) > 0 {
		n := strings.Join(odd, ", ")
		add("Steht im Text, aber nicht in dem, was du gesagt hast: "+n, "Stands in the text, but not in what you said: "+n)
	}
	return out
}
