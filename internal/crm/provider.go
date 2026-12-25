package crm

import (
	"context"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// MailProvider is what one has to know before typing a password.
type MailProvider struct {
	Name string      `json:"name,omitempty" jsonschema:"whose mailboxes these are; empty: another provider, where address and password usually do"`
	Hint string      `json:"hint,omitempty" jsonschema:"what the person has to do there first, or can do besides"`
	Link string      `json:"link,omitempty" jsonschema:"where they do it"`
	Shut *fault.Said `json:"shut,omitempty" jsonschema:"no program gets in there with a password: why, and what works instead. Missing: it can be connected"`
}

// provider is a big one that wants more than the password people know, or lets no program in at all.
type provider struct {
	name string
	// its own addresses, and how the servers are called that take mail for a company's domain there
	own, takes []string
	shut       bool
	hint       words.T
	link       string
}

var providers = []provider{
	// Microsoft lets no program in with a password any more: companies since 2022
	// (learn.microsoft.com, Deprecation of Basic authentication in Exchange Online), private mailboxes since
	// September 2024 (support.microsoft.com, Modern Authentication Methods now needed to continue syncing Outlook Email).
	{name: "Microsoft", own: []string{"outlook.com", "outlook.de", "hotmail.com", "hotmail.de", "live.com", "live.de", "msn.com"}, takes: []string{".outlook.com", ".mx.microsoft", ".office.com"}, shut: true,
		hint: words.T{De: "Eure Zelle kann auch die ganze Firma von Microsoft herüberholen, mit Mails und Kalendern. Das macht die Verwaltung in der Console unter „Bring deine Firma hierher“.", En: "Your cell can also bring the whole company over from Microsoft, with mail and calendars. An admin does that in the console, under \"Bring your company here\"."}},
	{name: "Google", own: []string{"gmail.com", "googlemail.com"}, takes: []string{".google.com", ".googlemail.com"}, link: "https://myaccount.google.com/apppasswords",
		hint: words.T{De: "Google will hier ein App-Passwort statt deines eigenen: 16 Buchstaben, die nur für dieses Programm gelten. Dafür muss bei Google die Bestätigung in zwei Schritten an sein.", En: "Google wants an app password here instead of your own: 16 letters that are good for this program only. For that, 2-Step Verification has to be on at Google."}},
	{name: "Apple", own: []string{"icloud.com", "me.com", "mac.com"}, takes: []string{".icloud.com"}, link: "https://account.apple.com/account/manage",
		hint: words.T{De: "Apple will hier ein app-spezifisches Passwort statt deines eigenen. Du legst es im Apple Account unter „Anmeldung und Sicherheit“ an.", En: "Apple wants an app-specific password here instead of your own. You create it in your Apple Account, under \"Sign-In and Security\"."}},
	{name: "GMX", own: []string{"gmx.de", "gmx.net", "gmx.at", "gmx.ch"}, hint: words.T{De: "Bei GMX schaltest du zuerst in den Einstellungen unter „POP3/IMAP Abruf“ den Zugriff für andere Programme ein.", En: "At GMX, first switch on access for other programs in the settings, under \"POP3/IMAP\"."}},
	{name: "WEB.DE", own: []string{"web.de"}, hint: words.T{De: "Bei WEB.DE schaltest du zuerst in den Einstellungen unter „POP3/IMAP Abruf“ den Zugriff für andere Programme ein.", En: "At WEB.DE, first switch on access for other programs in the settings, under \"POP3/IMAP\"."}},
	{name: "Telekom", own: []string{"t-online.de", "magenta.de"}, hint: words.T{De: "Die Telekom will hier das Passwort für E-Mail-Programme. Das ist ein eigenes, du legst es im E-Mail Center an.", En: "Telekom wants the password for email programs here. It is a separate one that you create in its E-Mail Center."}},
}

// mailHosts are the servers that take a domain's mail, the first choice first. Behind a filter another
// company's name stands there: then where Outlook looks for its settings shows whose the mailboxes are.
func mailHosts(ctx context.Context, domain string) []string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var out []string
	mx, _ := net.DefaultResolver.LookupMX(ctx, domain)
	for _, m := range mx {
		out = append(out, m.Host)
	}
	if h, err := net.DefaultResolver.LookupCNAME(ctx, "autodiscover."+domain); err == nil {
		out = append(out, h)
	}
	for i, h := range out {
		out[i] = strings.ToLower(strings.TrimSuffix(h, "."))
	}
	return out
}

// mailProvider recognizes who has the mailbox of an address, before anybody types a password.
func (c *CRM) mailProvider(ctx context.Context, address string) (provider, *fault.Fault) {
	_, d, _ := strings.Cut(strings.ToLower(strings.TrimSpace(address)), "@")
	if d == "" || !strings.Contains(d, ".") {
		return provider{}, nil
	}
	i := slices.IndexFunc(providers, func(p provider) bool { return slices.Contains(p.own, d) })
	if i < 0 && c.hosts != nil {
		for _, h := range c.hosts(ctx, d) {
			if i = slices.IndexFunc(providers, func(p provider) bool {
				return slices.ContainsFunc(p.takes, func(end string) bool { return strings.HasSuffix(h, end) })
			}); i >= 0 {
				break
			}
		}
	}
	if i < 0 {
		return provider{}, nil
	}
	p := providers[i]
	if !p.shut {
		return p, nil
	}
	return p, fault.New(409, "mailbox-no-passwords",
		"Die Postfächer von "+d+" liegen bei "+p.name+", und dort komme ich noch nicht hinein. | "+p.name+" lässt andere Programme nicht mehr mit einem Passwort herein, auch nicht mit einem App-Passwort. Gib deines also gar nicht erst ein. | Fang mit eurer Kundenliste an: Auch die Kontakte aus Outlook lese ich, wie sie sind.",
		"The mailboxes of "+d+" are at "+p.name+", and I cannot get in there yet. | "+p.name+" no longer lets other programs in with a password, not even an app password. So do not enter yours. | Start with your customer list: I can read the contacts from Outlook just as they are.").Then("readContacts")
}

func (c *CRM) mailProviders() {
	if !c.Demo {
		c.hosts = mailHosts
	}
	op.Add(c.R, op.Op{Name: "getMailProvider", Kind: op.Read, Rare: true, Title: words.T{De: "Anbieter eines Postfachs erkennen", En: "Recognize a mailbox's provider"},
		About: "Says what connecting a mailbox at this address takes, before anyone types a password: whose it is, what kind of password it wants, and whether it can be connected at all. The person types the password on the page of the settings, never tell it to an AI."},
		func(ctx context.Context, in struct {
			Address string `json:"address" jsonschema:"the whole mail address"`
		}) (MailProvider, error) {
			p, shut := c.mailProvider(ctx, in.Address)
			lang := who.From(ctx).Lang
			out := MailProvider{Name: p.name, Hint: p.hint.In(lang), Link: p.link}
			if shut != nil {
				s := shut.Say(lang)
				out.Shut = &s
			}
			return out, nil
		})
}
