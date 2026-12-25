package crm

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/eigen-hq/eigen-kit/store"
)

// One mail to many still talks to each the way one always does. How that is stands in the mails: ours
// first, theirs when we never wrote. Who left no trace gets "Sie" and their full name, which is never wrong.

// The ways a mail to many talks to somebody.
const (
	wayDu  = "du"
	waySie = "sie"
	wayEn  = "en"
)

var (
	saysDu    = regexp.MustCompile(`(?i)(^|[^\p{L}])(du|dir|dich|deine?[mnrs]?|euch|euer|eure[mnrs]?)([^\p{L}]|$)`)
	saysSie   = regexp.MustCompile(`[\p{Ll},;:] (Sie|Ihnen|Ihr|Ihre[mnrs]?)([^\p{L}]|$)`)
	inGerman  = regexp.MustCompile(`(?i)(^|[^\p{L}])(und|der|die|das|wir|ist|ihr|ihnen|sie|nicht|für|mit|euch|bitte|danke|gruß|grüße)([^\p{L}]|$)`)
	notGerman = regexp.MustCompile(`(?i)(^|[^\p{L}])(the|and|you|your|we|is|for|please|thanks|regards|le|la|les|vous|nous|merci|el|los|gracias|il|per|grazie|het|een|jullie|og|jeg|och)([^\p{L}]|$)`)
	// greets is a first line that greets. One that names a time of the day fits only that day.
	greets   = regexp.MustCompile(`(?i)^(hallo|hi|hey|moin( moin)?|liebe[rs]?|guten tag|sehr geehrte[rs]?|servus|grüezi|grüß gott|dear|hello)( [^,;:!?]{2,50})[,!]?$`)
	twoNames = regexp.MustCompile(`(?i) (und|and) |[&+]`)
)

// speaks says how a text talks to its reader: du, sie, en, or nothing when it does not show.
func speaks(text string) string {
	text = " " + strings.Join(strings.Fields(text), " ") + " "
	if g, l := len(inGerman.FindAllString(text, -1)), len(notGerman.FindAllString(text, -1)); l >= 3 && l > 2*g {
		return wayEn
	}
	d, s := len(saysDu.FindAllString(text, -1)), len(saysSie.FindAllString(text, -1))
	switch {
	case strings.Contains(text, " Sehr geehrte"), s > d:
		return waySie
	case d > s:
		return wayDu
	}
	return ""
}

// manner is how somebody is written to.
type manner struct {
	Way     string `json:"way"`     // du, sie or en
	Hello   string `json:"hello"`   // the first line
	Learned string `json:"learned"` // the day of the mail that shows it; empty: nothing does
	Fixed   bool   `json:"fixed"`   // a person said so
}

// mannerOf learns it from the last mails with them.
func (c *CRM) mannerOf(ctx context.Context, p Person, x Company) (manner, error) {
	said, err := store.One[manner](ctx, c.DB, `SELECT way, hello, learned, fixed FROM many_to WHERE person_id=? AND fixed=1 ORDER BY id DESC LIMIT 1`, p.ID)
	if err == nil || !errors.Is(err, store.ErrNone) {
		return said, err
	}
	ms, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.id IN (SELECT moment_id FROM moment_person WHERE person_id=?) AND m.kind IN ('mail','message','letter','enquiry') AND m.dir IN ('us','them') AND m.state<>'off' AND m.text<>'' AND m.thread NOT LIKE 'many:%' ORDER BY m.at DESC LIMIT 16`, p.ID)
	if err != nil {
		return manner{}, err
	}
	var out manner
	for _, dir := range []string{"us", "them"} {
		for _, m := range ms {
			if m.Dir != dir {
				continue
			}
			l, _, _ := strings.Cut(strings.TrimSpace(m.Text), "\n")
			reader := p.Name
			if dir == "them" && len(m.Heads.To) > 0 {
				reader = m.Heads.To[0].Name
			}
			if w := or(speaks(m.Text), hailed(l, reader)); w != "" && out.Way == "" {
				out.Way, out.Learned = w, day(m.At)
			}
			if dir == "us" && out.Hello == "" && len(m.Heads.To) <= 1 {
				out.Hello = greeting(l, p.Name)
			}
		}
	}
	switch l := strings.ToLower(p.Lang); {
	case l != "" && l != "de":
		if out.Way != wayEn {
			out = manner{Way: wayEn}
		}
	case out.Way != "":
	case l == "" && (c.Lang() != "de" && x.Country == "" || x.Country != "" && !contains([]string{"DE", "AT", "CH", "LI", "LU"}, x.Country)):
		out.Way = wayEn
	default:
		out.Way = waySie
	}
	if out.Hello == "" || speaksEnglish(out.Hello) != (out.Way == wayEn) {
		if out.Hello = greet(out.Way, p.Name); p.Name == x.Name && !x.Sole { // nobody is known there, only the company's address
			out.Hello = greet(out.Way, "")
		}
	}
	return out, nil
}

// hailed says it by the greeting: Frau Brandt is "Sie", Ida is "du".
func hailed(line, name string) string {
	g := greets.FindStringSubmatch(strings.TrimSpace(line))
	if g == nil || speaksEnglish(line) {
		return ""
	}
	first, last := halves(name)
	switch to := strings.TrimSpace(g[3]); {
	case greeted.MatchString(to) || degree.MatchString(to):
		return waySie
	case first != "" && strings.EqualFold(to, strings.Fields(first)[0]) && !strings.EqualFold(first, last):
		return wayDu
	}
	return ""
}

func speaksEnglish(hello string) bool {
	return strings.HasPrefix(hello, "Dear ") || strings.HasPrefix(hello, "Hello ")
}

// greeting takes the first line of a mail when it greets this very person, and can be said again on any day.
func greeting(line, name string) string {
	g := greets.FindStringSubmatch(strings.TrimSpace(line))
	if g == nil || twoNames.MatchString(g[3]) {
		return ""
	}
	first, last := halves(name)
	for _, n := range []string{first, last} {
		if len([]rune(n)) > 1 && strings.Contains(strings.ToLower(g[3]), strings.ToLower(n)) {
			return strings.TrimRight(strings.TrimSpace(line), ",!") + ","
		}
	}
	return ""
}

// greet is the first line for somebody of whom nothing better is known.
func greet(way, name string) string {
	word := map[string]string{wayDu: "Hallo", waySie: "Guten Tag"}[way]
	if word == "" {
		word = "Hello"
	}
	first, _ := halves(name)
	if first == "" || isFirm(name) || strings.Contains(name, "@") {
		return word + ","
	} else if way == wayDu {
		return word + " " + first + ","
	}
	return word + " " + strings.TrimSpace(name) + ","
}
