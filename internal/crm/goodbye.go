package crm

import (
	"context"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/who"
)

// signatureFor is the signature under a mail to many in one way of speaking.
func signatureFor(way, signature string) string {
	lang := "de"
	if way == wayEn {
		lang = "en"
	}
	return mail.Signature(signature, mail.ByeFor(lang, signature))
}

// putRight takes from a mail that an AI wrote what stands below every mail anyway.
func (c *CRM) putRight(ctx context.Context, in mailIn) mailIn {
	in.To, in.Cc = c.atTheirs(ctx, in.CompanyID, in.To), c.atTheirs(ctx, in.CompanyID, in.Cc)
	p := who.From(ctx)
	sig := c.signature(ctx, p.Sub, p.Name)
	all := sig + "\n" + p.Name + "\n" + c.Company(ctx)
	body, bye := mail.Goodbye(in.Text, all)
	if in.Text = body; in.Bye == "" {
		in.Bye = bye
	}
	if in.Later != "" {
		in.Later, _ = mail.Goodbye(in.Later, all)
	}
	if in.Bye == "" {
		in.Bye = mail.ByeFor(mail.Tongue(in.Text), sig)
	}
	if usual, _ := mail.Ends(sig); strings.EqualFold(in.Bye, usual) {
		in.Bye = ""
	}
	return in
}

// atTheirs puts addresses in the place of names: an AI writes to Frau Sommer. A name that fits nobody there,
// or two, stays as it is, and the check of the addresses says so.
func (c *CRM) atTheirs(ctx context.Context, company int64, to []string) []string {
	if !slices.ContainsFunc(to, func(a string) bool { return !strings.Contains(a, "@") }) {
		return to
	}
	people, err := c.peopleOf(ctx, company)
	if err != nil {
		return to
	}
	out := slices.Clone(to)
	for i, a := range out {
		name, _ := called(a, "")
		if strings.Contains(a, "@") || name == "" {
			continue
		}
		var found []string
		for _, p := range people {
			_, last := halves(p.Name)
			_, meant := halves(name)
			if at := c.live(ctx, p); at != "" && (sameHuman(p.Name, name) || last != "" && strings.EqualFold(last, or(meant, name)) && (greeted.MatchString(a) || len(strings.Fields(name)) == 1)) {
				found = append(found, at)
			}
		}
		if len(found) == 1 {
			out[i] = found[0]
		}
	}
	return out
}
