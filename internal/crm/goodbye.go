package crm

import (
	"context"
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
