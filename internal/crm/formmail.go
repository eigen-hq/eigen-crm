package crm

import (
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/store"
)

// Most websites have a form already, and send what people write there as a mail: from the website itself, or
// from an address nobody reads. Taken as what it looks like, that is a mail of our own or one of a machine,
// and the best thing that can come in is lost. It is an enquiry of whoever filled the form in.

var (
	// formBox is how websites call the address their forms send from.
	formBox = regexp.MustCompile(`(?i)^(?:wordpress|typo3|joomla|drupal|contao|www(?:-data|run)?|web(?:site|seite|master|server|form\w*)?|form\w*|(?:kontakt|contact)(?:form\w*)?|anfragen?|enquir\w*|inquir\w*|no-?reply|do-?not-?reply|server|apache|cgi\w*|shop|info|mail)([-+._].*)?@`)
	// formWord is what the subject of such a mail speaks of.
	formWord = regexp.MustCompile(`(?i)formular|\bform\b|kontakt|contact|anfrage|enquir|inquir|nachricht (?:von|über)|message (?:from|via)|webseite|website|homepage|submission|angebotsanfrage|rückruf|call ?back`)
	// labelled is a field and what somebody wrote into it: Telefon: 040 1234.
	labelled = regexp.MustCompile(`^\s*[*•-]?\s*\*{0,2}(\pL[\pL\d .,/()&'?!-]{0,60}?)\*{0,2}\s*:\*{0,2}\s*(.*)$`)
	// inRow is the same in the rows of a table, which have no colon.
	inRow = regexp.MustCompile(`(?i)^\s*((?:ihr |your |vor- und )?(?:vorname|nachname|name|firma|unternehmen|company|e-?mail(?:-?adresse| address)?|telefon(?:nummer)?|phone(?: number)?|handy|mobil|betreff|subject|nachricht|ihre nachricht|message|anliegen|kommentar|comment))\s*\*?(?:\s+(.*))?$`)
	// besides is what a website writes below by itself.
	besides = regexp.MustCompile(`(?i)^(?:-- ?|_{3,}|-{3,}|(?:diese|this)\s.*(?:kontaktformular|formular|contact form|form on|website|webseite).*|(?:gesendet|sent|submitted)\s+(?:von|über|from|via|on)\b.*|powered by.*|ip(?:-adresse| address)?\s*:.*|(?:user[- ]agent|browser|referrer|referer|seite|page|url|datum|date|uhrzeit|time)\s*:.*)$`)
)

// maybeForm says by the head of a mail whether a form of a website may have sent it: from the website to nobody
// but us. What stands in it decides (readForm).
func maybeForm(ours map[string]bool, m mail.Mail) bool {
	from := m.From.Address
	if from == "" || len(m.InReplyTo) > 0 || m.Returned != nil || m.Header != nil && len(m.Header["list-id"])+len(m.Header["list-unsubscribe"]) > 0 {
		return false
	}
	to := append(slices.Clone(m.To), m.Cc...)
	if len(to) == 0 || slices.ContainsFunc(to, func(w mail.Who) bool { return !ours[key(w.Address)] }) {
		return false
	}
	asks := len(m.ReplyTo) == 1 && !ours[key(m.ReplyTo[0].Address)] && !strings.EqualFold(m.ReplyTo[0].Address, from)
	if ours[key(from)] {
		return asks || formBox.MatchString(from) && (domain(from) != "" || strings.EqualFold(from, to[0].Address))
	}
	return m.Bulk != "" && asks && formWord.MatchString(m.Subject) // a service that keeps forms for others
}

// readForm finds in a mail of a website who wrote there, and what. ok is false when it is none.
func readForm(ours map[string]bool, m mail.Mail) (a ask, address, phone string, ok bool) {
	text := m.Text
	if strings.TrimSpace(text) == "" || len(m.Quote) > len(text) { // Von: and Datum: on top look like a mail that is answered
		text += "\n" + m.Quote
	}
	in, n := fieldsOf(text, labelled), 0
	if len(in) < 2 {
		if rows := fieldsOf(text, inRow); len(rows) > len(in) {
			in = rows
		}
	}
	for k, vs := range in {
		if k != "" {
			n++
		}
		if low := strings.ToLower(k); low == "von" || low == "from" || low == "absender" || low == "sender" { // Max Muster <max@muster.example>
			at, _ := reachable(vs[0])
			if name := strings.Trim(strings.TrimSpace(aMail.ReplaceAllString(vs[0], "")), "<>()[], "); name != "" {
				in["name"] = append(in["name"], name)
			}
			if delete(in, k); at != "" {
				in["mail"] = []string{at}
			}
		} else if low == "betreff" || low == "subject" {
			if delete(in, k); vs[0] != "" && !strings.EqualFold(strings.TrimSpace(vs[0]), strings.TrimSpace(m.Subject)) {
				in["Betreff"] = vs
			}
		}
	}
	a, _ = fromForm(in)
	if loose := strings.TrimSpace(strings.Join(in[""], "\n")); loose != "" && a.Text == "" {
		a.Text = loose
	}
	if len(m.ReplyTo) == 1 && !ours[key(m.ReplyTo[0].Address)] {
		address = strings.ToLower(m.ReplyTo[0].Address)
		if a.Name == "" && !strings.Contains(m.ReplyTo[0].Name, "@") {
			a.Name = m.ReplyTo[0].Name
		}
	}
	at, phone := reachable(a.Reach)
	if address = or(address, at); address != "" && ours[key(address)] {
		address = ""
	}
	// Somebody of us who writes to us with another address for the answer is no form: its fields, its sender or its
	// subject show one.
	form := n >= 2 || formBox.MatchString(m.From.Address) || formWord.MatchString(m.Subject)
	return a, address, phone, form && strings.TrimSpace(a.Text) != "" && (address != "" || phone != "" && n >= 2)
}

// fieldsOf takes the lines of a form's mail apart. What stands below a field goes with it, for a message has
// many lines; "" is what stands before the first.
func fieldsOf(text string, field *regexp.Regexp) url.Values {
	in, k := url.Values{}, ""
	add := func(s string) {
		if was := in[k]; len(was) > 0 {
			in[k][len(was)-1] = strings.TrimRight(was[len(was)-1]+"\n"+s, " ")
		} else if strings.TrimSpace(s) != "" {
			in[k] = []string{s}
		}
	}
	for l := range strings.SplitSeq(text, "\n") {
		l = strings.TrimSpace(strings.TrimLeft(l, "> "))
		if besides.MatchString(l) {
			continue
		}
		g := field.FindStringSubmatch(l)
		// Inside a message only what is a field for sure begins a new one: "Eins noch: bitte ohne Zucker" is none.
		if g == nil || strings.HasPrefix(g[2], "//") || messageField(k) && !inRow.MatchString(g[1]) {
			add(l)
			continue
		}
		k = strings.TrimSpace(strings.Trim(g[1], "*"))
		if low := strings.ToLower(k); low == "nachrichtentext" || low == "message body" {
			k = "message"
		}
		if in[k] == nil || strings.TrimSpace(in[k][0]) == "" {
			in[k] = []string{g[2]}
		} else {
			add(g[2])
		}
	}
	for k, vs := range in {
		if vs[0] = strings.TrimSpace(vs[0]); vs[0] == "" {
			delete(in, k)
		}
	}
	return in
}

func messageField(k string) bool {
	low := strings.ToLower(k)
	return slices.ContainsFunc([]string{"message", "nachricht", "anliegen", "kommentar", "comment", "frage", "anfrage", "question", "enquiry", "inquiry", "text"}, func(w string) bool { return strings.Contains(low, w) })
}

// byForm takes in what somebody wrote into a form of our website that came as a mail. One of long ago, when a
// mailbox is read for the first time, and one that somebody has answered since, ask for nothing any more.
func (c *CRM) byForm(ctx context.Context, m mail.Mail, a ask, address, phone string) error {
	if m.At.Before(time.Now().AddDate(0, 0, -7)) {
		return nil
	}
	if address != "" {
		n, err := store.One[int](ctx, c.DB, `SELECT (SELECT count(*) FROM moment m JOIN moment_person mp ON mp.moment_id=m.id JOIN address a ON a.person_id=mp.person_id WHERE a.mail=?1 AND m.dir='us' AND m.kind='mail' AND m.at>?2)
			+(SELECT count(*) FROM x_wait WHERE key=?3 AND dir='us' AND at>?2)`, address, store.Time(m.At), key(address))
		if err != nil || n > 0 {
			return err
		}
	}
	a.form, a.Text, a.Name = true, cut(strings.TrimSpace(a.Text), mostWords), cut(strings.Join(strings.Fields(a.Name), " "), 120)
	return c.keepAsk(ctx, a, address, phone, c.Lang(), m.At)
}
