package crm

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// A no to being approached (Art. 21 (2) and (3) GDPR, § 7 UWG) belongs to the address, whatever becomes
// of its entry: it holds for every way a mail can take there, and it outlasts the person's data. What is
// kept for that is a hash, which is as little as it takes (Art. 21 (3), recital 65).

// mark is an address as x_never keeps it.
func (c *CRM) mark(ctx context.Context, address string) (string, error) {
	salt := c.DB.Setting(ctx, "never", "")
	if salt == "" {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		salt = hex.EncodeToString(b)
		if err := c.DB.SetSetting(ctx, "never", salt); err != nil {
			return "", err
		}
	}
	h := sha256.Sum256([]byte(salt + "\n" + strings.ToLower(strings.TrimSpace(address))))
	return hex.EncodeToString(h[:]), nil
}

// object notes someone's no. What was prepared to be sent to them is off the desk with it.
func (c *CRM) object(ctx context.Context, p Person, at, how string) error {
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.DB.Update(ctx, "person", p.ID, store.Set{"consent_at": "", "consent_how": strings.TrimSpace(how), "objected_at": at}); err != nil {
			return err
		}
		for _, m := range p.Mails {
			if _, err := c.unsend(ctx, m, "objected"); err != nil {
				return err
			}
		}
		return nil
	})
}

// unsend takes off the desk what was prepared for an address that gets nothing more, and says how much that was.
func (c *CRM) unsend(ctx context.Context, address, why string) (int64, error) {
	_, n, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later','timed','failed') AND op='sendMail'
		AND (EXISTS (SELECT 1 FROM json_each(input,'$.to') WHERE lower(value)=?2) OR EXISTS (SELECT 1 FROM json_each(input,'$.cc') WHERE lower(value)=?2))`, store.Now(), address)
	if err != nil {
		return 0, err
	}
	_, _, err = c.DB.Exec(ctx, `UPDATE many_to SET no=? WHERE mail=? AND state='' AND no=''`, why, address)
	return n, err
}

// keepNo keeps the no of addresses that leave their entry.
func (c *CRM) keepNo(ctx context.Context, at string, mails ...string) error {
	if at == "" {
		return nil
	}
	for _, m := range mails {
		h, err := c.mark(ctx, m)
		if err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_never (hash,at) VALUES (?,?)`, h, at); err != nil {
			return err
		}
	}
	return nil
}

// keepNos does it for everyone at a company who said no.
func (c *CRM) keepNos(ctx context.Context, company int64) error {
	people, err := c.peopleOf(ctx, company)
	if err != nil {
		return err
	}
	for _, p := range people {
		if err := c.keepNo(ctx, p.ObjectedAt, p.Mails...); err != nil {
			return err
		}
	}
	return nil
}

// saidNo says since when an address wants no mail, although nobody here has it. Empty: it never said so.
func (c *CRM) saidNo(ctx context.Context, address string) (string, error) {
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM x_never`); err != nil || n == 0 {
		return "", err
	}
	h, err := c.mark(ctx, address)
	if err != nil {
		return "", err
	}
	at, err := store.One[string](ctx, c.DB, `SELECT at FROM x_never WHERE hash=?`, h)
	if errors.Is(err, store.ErrNone) {
		return "", nil
	}
	return at, err
}

// stillNo gives someone who came back their own no again.
func (c *CRM) stillNo(ctx context.Context, person int64, mails ...string) error {
	for _, m := range mails {
		at, err := c.saidNo(ctx, m)
		if err != nil {
			return err
		}
		if at == "" {
			continue
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE person SET objected_at=?, consent_at='', consent_how=? WHERE id=? AND objected_at=''`, at,
			words.T{De: "Hat schon früher widersprochen", En: "Objected before"}.In(c.Lang()), person); err != nil {
			return err
		}
	}
	return nil
}

// unwanted refuses a mail when anyone it goes to said no or no longer works there: in To or in Cc, whatever
// company it is about. Only an answer to what they wrote themselves since then, or in the same mail, is fine.
func (c *CRM) unwanted(ctx context.Context, to []string, answers *Moment) error {
	for _, a := range to {
		since := func(at string) bool {
			return at != "" && (answers == nil || answers.Dir != "them" || answers.At < at || !strings.EqualFold(answers.Heads.From.Address, a))
		}
		p, err := store.One[Person](ctx, c.DB, personCols+`JOIN address ad ON ad.person_id=p.id WHERE ad.mail=?`, a)
		at, name, how := p.ObjectedAt, p.Name, p.ConsentHow
		if errors.Is(err, store.ErrNone) {
			name = a
			at, err = c.saidNo(ctx, a)
		}
		if err != nil {
			return err
		}
		if since(p.Left) {
			return fault.New(409, "left", p.Name+" arbeitet nicht mehr bei "+p.Company+". | Die Mail käme bei niemandem an, der dort noch zuständig ist. | Schreib jemand anderem dort. Stimmt es nicht, sag es bei "+p.Name+".",
				p.Name+" no longer works at "+p.Company+". | The email would reach nobody who is in charge there. | Write to someone else there. If it is wrong, say so with "+p.Name+".").Then("updatePerson")
		}
		if !since(at) {
			continue
		}
		return fault.New(409, "objected",
			name+" möchte keine Mails von euch. | "+strings.TrimSpace("Das ist seit "+dayIn(at, "de")+" festgehalten. "+dot(how))+" | Schreib jemand anderem dort, oder ändere es, falls sich das geklärt hat.",
			name+" does not want mail from you. | "+strings.TrimSpace("Noted on "+dayIn(at, "en")+". "+dot(how))+" | Write to someone else there, or change it if they have changed their mind.").Then("noteConsent")
	}
	return nil
}

// staysOut keeps that a mail or a meeting does not belong here, for when its mailbox or calendar is looked through once more.
func (c *CRM) staysOut(ctx context.Context, m Moment) error {
	if !strings.HasPrefix(m.Source, "mail:") && !strings.HasPrefix(m.Source, "ics:") {
		return nil
	}
	return c.keepNo(ctx, store.Now(), m.Source)
}

func dayIn(at, lang string) string {
	t := store.Parse(at)
	if lang == "de" {
		return t.Format("02.01.2006")
	}
	return t.Format("2 January 2006")
}

func dot(s string) string {
	if s = strings.TrimSpace(s); s == "" || strings.HasSuffix(s, ".") {
		return s
	}
	return s + "."
}

// addresses reads what somebody gave as recipients: each once, the way a mail server knows it.
func addresses(list []string) ([]string, error) {
	out := []string{}
	for _, a := range list {
		if a = strings.TrimSpace(a); a == "" {
			continue
		}
		w, err := mail.ParseAddress(a)
		if err != nil {
			return nil, fault.Bad("„"+a+"“ ist keine Mailadresse. | | Schau noch einmal nach.", "\""+a+"\" is not an email address. | | Have another look.")
		}
		if m := strings.ToLower(w.Address); !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out, nil
}
