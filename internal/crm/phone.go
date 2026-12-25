package crm

import (
	"context"
	"regexp"
	"strings"

	"github.com/eigen-hq/eigen-kit/store"
)

// A number is written in a dozen ways: 0711/23 45-678, +49 (0)711 2345678,
// 0049711... Here they are one, so that whoever called is found.

// lead is what a country's numbers begin with.
var lead = map[string]string{"DE": "49", "AT": "43", "CH": "41", "LI": "423", "LU": "352", "NL": "31", "BE": "32", "FR": "33", "DK": "45", "PL": "48", "CZ": "420", "ES": "34", "PT": "351",
	"GB": "44", "IE": "353", "US": "1", "CA": "1", "SE": "46", "NO": "47", "FI": "358", "HU": "36", "SK": "421", "SI": "386", "HR": "385", "RO": "40", "BG": "359", "GR": "30", "TR": "90", "UA": "380"}

var (
	aside     = regexp.MustCompile(`\(\s*0\s*\)`)                                               // +49 (0) 711: one leaves it out from abroad
	extension = regexp.MustCompile(`(?i)\s*(?:app(?:arat)?|durchwahl|dw|ext|extension)[.:\s]+`) // -678 by its name
	dashed    = regexp.MustCompile(`^(.*\d)\s*[-–]\s*(\d{1,4})$`)
	onlyPhone = regexp.MustCompile(`^(?i:tel\.?|telefon|\s|:)*[+\d][\d\s()/.\-–\x{00A0}]*$`)
)

// dial is a number the way every phone understands it, +497112345678. One
// without its area code stays as its bare digits.
func dial(s, country string) string {
	s = aside.ReplaceAllString(extension.ReplaceAllString(strings.TrimSpace(s), ""), "")
	far := strings.HasPrefix(strings.TrimLeft(s, " ("), "+")
	n := digits.ReplaceAllString(s, "")
	own := or(lead[country], "49")
	switch {
	case n == "":
		return ""
	case far:
		return "+" + n
	case strings.HasPrefix(n, "00"):
		return "+" + n[2:]
	case strings.HasPrefix(n, "0"):
		return "+" + own + n[1:]
	case strings.HasPrefix(n, own) && len(n) > 10:
		return "+" + n
	}
	return n
}

// tidy is a number as one writes it down. A spreadsheet that took it for an
// amount has lost the zero in front.
func tidy(s, country string) string {
	s = strings.Join(strings.Fields(aside.ReplaceAllString(s, " ")), " ")
	n := digits.ReplaceAllString(s, "")
	if s != n || len(n) < 9 || n[0] == '0' || country != "" && lead[country] == "" || country == "US" || country == "CA" {
		return s
	}
	if d := dial(n, country); d[0] == '+' {
		return "+" + or(lead[country], "49") + " " + n[len(or(lead[country], "49")):]
	}
	return "0" + n
}

// mobile says whether a number is somebody's own phone.
func mobile(s, country string) bool {
	d := dial(s, country)
	for _, p := range []string{"+4915", "+4916", "+4917", "+436", "+4174", "+4175", "+4176", "+4177", "+4178", "+4179"} {
		if strings.HasPrefix(d, p) {
			return true
		}
	}
	return false
}

// landline says whether a number is surely nobody's own phone, whatever column it stands in.
func landline(s, country string) bool {
	d := dial(s, country)
	return strings.HasPrefix(d, "+49") && len(d) > 8 && !mobile(s, country)
}

// trunk is what all numbers of an office begin with: +497112345 of 0711 2345-0. Empty where one cannot tell.
func trunk(s, country string) string {
	g := dashed.FindStringSubmatch(strings.TrimSpace(s))
	if g == nil {
		return ""
	}
	if b := dial(g[1], country); strings.HasPrefix(b, "+") && len(b) >= 9 {
		return b
	}
	return ""
}

// numberOf is the number someone looks for; ok is false when it is words, or too short to mean anyone.
func numberOf(q string) (n string, ok bool) {
	if !onlyPhone.MatchString(q) || len(digits.ReplaceAllString(q, "")) < 5 {
		return "", false
	}
	return dial(q, ""), true
}

// match says how well a number that is written down fits the one looked for: 3 it is it, 2 one goes
// on where the other ends, 1 it is another extension in the same house, 0 not at all.
func match(q, has, country string) int {
	d := dial(has, country)
	switch {
	case d == "":
		return 0
	case d == q, len(q) >= 6 && q[0] != '+' && strings.HasSuffix(d, q):
		return 3
	case strings.HasPrefix(d, q), q[0] != '+' && strings.Contains(d, q):
		return 2
	}
	if t := trunk(has, country); t != "" && strings.HasPrefix(q, t) && len(q)-len(t) <= 5 {
		return 1
	}
	return 0
}

// caller is who a number belongs to.
type caller struct{ company, person int64 }

// line is a number somebody here has.
type line struct {
	Company int64  `json:"company"`
	Person  int64  `json:"person"`
	Phone   string `json:"phone"`
	Country string `json:"country"`
}

func (c *CRM) numbers(ctx context.Context) ([]line, error) {
	return store.All[line](ctx, c.DB, `SELECT id AS company, 0 AS person, phone, country FROM company WHERE phone<>''
		UNION ALL SELECT p.company_id, p.id, p.phone, c.country FROM person p JOIN company c ON c.id=p.company_id WHERE p.phone<>''
		UNION ALL SELECT p.company_id, p.id, p.mobile, c.country FROM person p JOIN company c ON c.id=p.company_id WHERE p.mobile<>''`)
}

// callers finds everyone a number leads to, only the best matches; near says that it is another
// extension of their office. ok is false when it was no number that was looked for. At a few thousand
// numbers a look at each is quicker than a table that has to be kept.
func (c *CRM) callers(ctx context.Context, q string) (out []caller, near, ok bool, err error) {
	n, ok := numberOf(q)
	if !ok {
		return nil, false, false, nil
	}
	rows, err := c.numbers(ctx)
	best := 1
	for _, r := range rows {
		if m := match(n, r.Phone, r.Country); m > best {
			best, out = m, []caller{{r.Company, r.Person}}
		} else if m == best {
			out = append(out, caller{r.Company, r.Person})
		}
	}
	return out, best == 1 && len(out) > 0, true, err
}

// whose is the two halves of what a number leads to, as lists for SQL.
func whose(cs []caller) (companies, people string) {
	var a, b []int64
	for _, x := range cs {
		a = append(a, x.company)
		if x.person != 0 {
			b = append(b, x.person)
		}
	}
	return those(a), those(b)
}

// those is a list of numbers for SQL.
func those(ids []int64) string {
	var b strings.Builder
	for i, id := range ids {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(itoa(int(id)))
	}
	return b.String()
}
