package crm

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// Whoever is sorted out of the mail is nowhere to be seen, and once in a while it is a customer. So one
// can look who it was and why, and say that they belong here. What came to somebody's own mailbox is
// theirs alone, as far as it is no customer: colleagues only see that there is something.

// Outsider is a sender whose mail stays out.
type Outsider struct {
	Address string `json:"address" jsonschema:"their domain, or their whole address at a big mail provider"`
	Name    string `json:"name,omitempty"`
	Is      string `json:"is" jsonschema:"other (a supplier, an office), private, bulk (newsletters and machines) or taken-out (somebody here took them out)"`
	Why     string `json:"why,omitempty"`
	At      string `json:"at"`
}

// Outsiders is everybody the mail was looked through for and who is not here.
type Outsiders struct {
	Senders []Outsider `json:"senders" jsonschema:"from the shared mailboxes and your own, the latest first"`
	N       int        `json:"n" jsonschema:"how many there are"`
	Hidden  int        `json:"hidden,omitempty" jsonschema:"more from colleagues' own mailboxes: only they see who"`
}

// leftOf are the senders left out (at most ?2), without those who came to be here otherwise. ?1 is who asks.
const leftOf = `FROM (
    SELECT key, name, is_a, why, at, EXISTS (SELECT 1 FROM mailbox b WHERE b.address=x_who.mailbox AND (b.kind='shared' OR b.sub=?1)) AS mine FROM x_who WHERE is_a<>'relation' AND key NOT IN (SELECT key FROM judged)
    UNION ALL SELECT j.key, coalesce(w.name,''), 'taken-out', '', j.at, 1 FROM judged j LEFT JOIN x_who w ON w.key=j.key WHERE j.is_a<>'relation')
  WHERE key NOT IN (SELECT domain FROM company UNION SELECT domain FROM alias UNION SELECT mail FROM address)`

func (c *CRM) leavingOut() {
	type leftIn struct {
		Q string `json:"text,omitempty" also:"q" jsonschema:"a part of the name or the address"`
	}
	op.Add(c.R, op.Op{Name: "listLeftOut", Kind: op.Read, Rare: true, Title: words.T{De: "Wen ich aus den Mails weglasse", En: "Whom I leave out of the email"},
		About: "Senders in the mail who were not taken in, with the reason: suppliers, newsletters, private ones. For \"why is ... not here\". If one is a customer after all: takeInSender."},
		func(ctx context.Context, in leftIn) (Outsiders, error) {
			out := Outsiders{Senders: []Outsider{}}
			var err error
			if out.Senders, err = store.All[Outsider](ctx, c.DB, `SELECT key AS address, name, is_a AS "is", why, at `+leftOf+` AND mine AND (instr(lower(name),?2)>0 OR instr(key,?2)>0) ORDER BY is_a='bulk', at DESC, key LIMIT 500`, me(ctx), strings.ToLower(strings.TrimSpace(in.Q))); err != nil {
				return out, err
			}
			if out.N, err = store.One[int](ctx, c.DB, `SELECT count(*) `+leftOf+` AND mine`, me(ctx)); err != nil {
				return out, err
			}
			out.Hidden, err = store.One[int](ctx, c.DB, `SELECT count(*) `+leftOf+` AND NOT mine`, me(ctx))
			return out, err
		})
	type sender struct {
		Address string `json:"address" jsonschema:"from listLeftOut"`
	}
	op.Add(c.R, op.Op{Name: "takeInSender", Kind: op.Write, Rare: true, Title: words.T{De: "Doch aufgenommen", En: "Taken in after all"}, Does: words.T{De: "Doch aufnehmen", En: "Take in after all"},
		About: "A sender who was left out belongs here after all: makes the company and brings in their mail of the last months."},
		func(ctx context.Context, in sender) (Company, error) {
			k := strings.ToLower(strings.TrimSpace(in.Address))
			s, err := store.One[Outsider](ctx, c.DB, `SELECT key AS address, name, is_a AS "is", why, at `+leftOf+` AND mine AND key=?2`, me(ctx), k)
			if errors.Is(err, store.ErrNone) {
				return Company{}, fault.New(404, "not-left-out", "Diesen Absender habe ich nicht weggelassen. | Vielleicht ist er schon hier, oder er hat euch nie geschrieben. | Such nach dem Namen.", "I did not leave this sender out. | They may be here already, or they never wrote to you. | Search for the name.").Then("findCompanies")
			}
			if err != nil {
				return Company{}, err
			}
			var id int64
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if id, err = c.fromSender(ctx, k, or(s.Name, called1(k)), strings.Contains(k, "@")); err != nil {
					return err
				}
				if _, _, err := c.DB.Exec(ctx, `DELETE FROM judged WHERE key=?`, k); err != nil {
					return err
				}
				return c.fromTheStart(ctx)
			})
			if err != nil {
				return Company{}, err
			}
			return c.company(ctx, id)
		})
}

// called1 is what a company is called whose address is all one has: zimmerei-hold.de is Zimmerei Hold.
func called1(k string) string {
	name, _, _ := strings.Cut(k, "@")
	if name == k {
		if i := strings.LastIndex(k, "."); i > 0 {
			name = k[:i]
		}
	}
	ws := strings.FieldsFunc(name, func(r rune) bool { return strings.ContainsRune("-._", r) })
	for i, w := range ws {
		r := []rune(w)
		r[0] = unicode.ToUpper(r[0])
		ws[i] = string(r)
	}
	return or(strings.Join(ws, " "), k)
}

// fromSender makes the company for someone known by their mail only, and for an address at a big provider the person.
func (c *CRM) fromSender(ctx context.Context, k, name string, sole bool) (int64, error) {
	s := store.Set{"name": name, "sole": sole, "source": "mail"}
	if !strings.Contains(k, "@") {
		s["domain"] = k
	}
	id, err := c.newCompany(ctx, s)
	if err != nil || s["domain"] != nil {
		return id, err
	}
	p, err := c.DB.Insert(ctx, "person", store.Set{"company_id": id, "name": name, "at": store.Now()})
	if err != nil {
		return id, err
	}
	return id, c.setMails(ctx, p, []string{k})
}

// fromTheStart goes through the mail of the last months once more: what came from someone nobody knew then
// belongs to somebody now.
func (c *CRM) fromTheStart(ctx context.Context) error {
	if c.Demo {
		return nil
	}
	if _, _, err := c.DB.Exec(ctx, `UPDATE x_box SET places='{}'`); err != nil {
		return err
	}
	boxes, err := c.boxes(ctx)
	for _, b := range boxes {
		if err := c.Jobs.Add(ctx, "look", ref("mailbox", b.ID), map[string]int64{"id": b.ID}, time.Time{}); err != nil {
			return err
		}
	}
	return err
}

// leaveBulk remembers whose newsletters and automatic mails were passed over.
func (c *CRM) leaveBulk(ctx context.Context, box string, ms []mail.Mail) error {
	seen := map[string]bool{}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		for _, m := range ms {
			k := key(m.From.Address)
			if seen[k] {
				continue
			}
			seen[k] = true
			if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO x_who (key,name,is_a,at,mailbox) VALUES (?,?,'bulk',?,?)`, k, m.From.Name, store.Time(m.At), box); err != nil {
				return err
			}
		}
		return nil
	})
}
