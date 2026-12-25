package crm

import (
	"regexp"
	"strings"
)

// A signature is written so that one finds everything in it at a glance. Most of them a rule reads as
// well as a model does, and it reads them where there is none.

var (
	addrIn   = regexp.MustCompile(`[\w.+-]+@[\w-]+(?:\.[\w-]+)+`)
	webIn    = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s|,;]+`)
	numberIn = regexp.MustCompile(`(?:\+|\(?0)[\d][\d\s()/.\-–\x{00A0}]{5,}\d`)
	vatIn    = regexp.MustCompile(`\b(?:DE\s?\d{3}\s?\d{3}\s?\d{3}|ATU\d{8})\b`)
	faxed    = regexp.MustCompile(`(?i)\b(?:fax|telefax|f)\b[.:\s]*$`)
	pocket   = regexp.MustCompile(`(?i)\b(?:mobil|mobile|handy|cell|m)\b[.:\s]*$`)
	bow      = regexp.MustCompile(`(?i)^(?:mit\s+)?(?:freundliche[nr]?|beste[nr]?|viele|liebe|herzliche|sonnige|schöne)?\s*(?:grüße[n]?|gruß|gruss|gruesse[n]?|dank)\b.*$|^(?:best|kind|warm)?\s*regards\b.*$|^(?:mfg|vg|lg|bg|cheers|sincerely|--+|__+)\b?.*$|^i\.\s?[av]\.\s*`)
	small    = regexp.MustCompile(`(?i)\b(?:geschäftsführe?r?(?:in|ung)?:|amtsgericht|registergericht|hrb|hra|handelsregister|sitz der gesellschaft|ust|vat|steuernummer|iban|bic|vertraulich|confidential|datenschutz|registered)\b`)
	bits     = regexp.MustCompile(`\s*[|•·●]\s*|\s{3,}|\t+`)
)

// signature reads who stands in a signature or on a card that is there as words. ok is false when there
// is nobody, or no way to reach them: then it was something else.
func signature(text string) (g Given, ok bool) {
	if len(text) > 4000 {
		return g, false
	}
	for _, m := range addrIn.FindAllString(text, -1) {
		if m = strings.ToLower(m); len(g.Mails) < 3 && !strings.Contains(strings.Join(g.Mails, " "), m) {
			g.Mails = append(g.Mails, m)
		}
	}
	g.VAT = vatIn.FindString(text)
	var firm, rest []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		for _, s := range bits.Split(line, -1) {
			if s = strings.TrimSpace(bow.ReplaceAllString(strings.TrimSpace(s), "")); s == "" || small.MatchString(s) && !zipTown.MatchString(s) && !formed(s) {
				continue
			}
			if w := webIn.FindString(s); w != "" {
				g.Website = or(g.Website, strings.TrimRight(w, "./"))
				continue
			}
			if at := numberIn.FindAllStringIndex(s, -1); at != nil && vatIn.FindString(s) == "" {
				for _, x := range at {
					n := strings.TrimSpace(s[x[0]:x[1]])
					switch before := s[:x[0]]; {
					case faxed.MatchString(before):
					case pocket.MatchString(before) || mobile(n, ""):
						g.Mobile = or(g.Mobile, n)
					default:
						g.Phone = or(g.Phone, n)
					}
				}
				continue
			}
			if addrIn.MatchString(s) || vatIn.MatchString(s) {
				continue
			}
			if st, zip, city, land := address(s); zip != "" {
				if g.Zip == "" {
					g.Street, g.Zip, g.City, g.Country = or(g.Street, st), zip, city, land
				}
				continue
			}
			if streetLike.MatchString(s) {
				g.Street = or(g.Street, s)
				continue
			}
			if land := country(s); land != "" && len(s) > 2 {
				g.Country = or(g.Country, land)
				continue
			}
			switch {
			case g.Person == "" && isHuman(s):
				g.Person, g.Role = called(s, "")
			case formed(s):
				firm = append([]string{s}, firm...)
			case isFirm(s) && len(strings.Fields(s)) < 7:
				firm = append(firm, s)
			case len(strings.Fields(s)) < 9 && !strings.HasSuffix(s, ","):
				rest = append(rest, s)
			}
		}
	}
	if g.Company = first1(firm); g.Person != "" && g.Role == "" {
		g.Role = first1(rest)
	} else if g.Person == "" && g.Company == "" && len(rest) > 0 && len(g.Mails) > 0 {
		// A name no list of names knows: the address tells that it is one.
		if l, _, _ := strings.Cut(g.Mails[0], "@"); sameHuman(byMail(g.Mails[0]), rest[0]) || strings.Contains(strings.ToLower(strings.ReplaceAll(rest[0], " ", "")), l) {
			g.Person, g.Role = rest[0], first1(rest[1:])
		}
	}
	if len(strings.Fields(g.Role)) > 6 {
		g.Role = ""
	}
	return g, (g.Person != "" || g.Company != "") && (len(g.Mails) > 0 || g.Phone != "" || g.Mobile != "" || g.Zip != "")
}
