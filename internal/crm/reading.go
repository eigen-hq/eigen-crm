package crm

import (
	"context"
	"math"
	"time"

	"github.com/eigen-hq/eigen-kit/store"
)

// Reading says how far the AI is with what is new to it: the mail of a mailbox just connected, the
// notes a list brought along, or what came today.
type Reading struct {
	Now       bool `json:"now" jsonschema:"something is being read right now"`
	Mails     int  `json:"mails" jsonschema:"looked at"`
	Companies int  `json:"companies"`
	People    int  `json:"people"`
	Left      int  `json:"left" jsonschema:"companies still to be read"`
	List      int  `json:"list,omitempty" jsonschema:"companies whose notes from a list are still to be read"`
	// First is there while a mailbox just connected is gone through.
	First *FirstLook `json:"first,omitempty" jsonschema:"the first look through a mailbox of theirs is still under way, so what is not here may still come. Missing: it is over"`
}

// FirstLook is what a mailbox just connected has brought so far.
type FirstLook struct {
	Looking bool       `json:"looking" jsonschema:"mails are still being looked at; after that they are sorted and read"`
	Mails   int        `json:"mails" jsonschema:"looked at in it so far"`
	Senders int        `json:"senders" jsonschema:"addresses not yet sorted into customer or not"`
	Out     int        `json:"out" jsonschema:"addresses that are no customers: their mail was not taken in"`
	Found   int        `json:"found" jsonschema:"companies found in it so far"`
	Newest  []Newcomer `json:"newest" jsonschema:"the companies found last, newest first"`
	Minutes int        `json:"minutes,omitempty" jsonschema:"about how long it still takes, by the pace so far; missing while that cannot be known"`
	Fault   string     `json:"fault,omitempty" jsonschema:"why it is not getting on right now; it tries again by itself"`
}

// Newcomer is a company that has just come in.
type Newcomer struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Domain string `json:"domain"`
	About  string `json:"about" jsonschema:"what they do or where things stand; empty until its mails are read"`
}

// atWork is what is still to be sorted, read or prepared. What waits for the model a few minutes counts, a step planned for later does not.
const atWork = `(EXISTS (SELECT 1 FROM x_wait) OR EXISTS (SELECT 1 FROM kit_job WHERE kind IN ('judge','read','next') AND state IN ('waiting','running') AND run_at<=strftime('%Y-%m-%dT%H:%M:%fZ','now','+5 minutes')))`

func (c *CRM) reading(ctx context.Context) (Reading, error) {
	r, err := store.One[Reading](ctx, c.DB, `SELECT
		EXISTS (SELECT 1 FROM kit_job WHERE kind IN ('read','judge') AND state IN ('waiting','running') AND run_at<=strftime('%Y-%m-%dT%H:%M:%fZ','now','+1 minute')) OR EXISTS (SELECT 1 FROM mailbox b LEFT JOIN x_box x ON x.mailbox_id=b.id WHERE coalesce(x.state,'first')='first') AS now,
		(SELECT coalesce(sum(seen),0) FROM x_box) AS mails, (SELECT count(*) FROM company) AS companies, (SELECT count(*) FROM person) AS people,
		(SELECT count(*) FROM kit_job WHERE kind='read' AND state IN ('waiting','running')) AS left`)
	if err != nil || !r.Now && r.Mails == 0 {
		return r, err
	}
	if r.Now {
		if r.List, err = store.One[int](ctx, c.DB, `SELECT count(DISTINCT company_id) FROM moment WHERE source>='list:' AND source<'list;' AND text<>'' AND id NOT IN (SELECT moment_id FROM x_read)`); err != nil {
			return r, err
		}
	}
	r.First, err = c.firstLook(ctx)
	return r, err
}

// firstLook is about the person's own mailbox, or about the company's first one, which everybody waits for.
func (c *CRM) firstLook(ctx context.Context) (*FirstLook, error) {
	type begun struct {
		Boxes int    `json:"boxes"`
		Look  int    `json:"look"`
		Mails int    `json:"mails"`
		Since string `json:"since"`
		Fault string `json:"fault"`
	}
	b, err := store.One[begun](ctx, c.DB, `SELECT count(*) AS boxes, coalesce(sum(coalesce(x.state,'first')='first'),0) AS look, coalesce(sum(x.seen),0) AS mails, coalesce(min(b.at),'') AS since,
		coalesce(max(CASE WHEN x.state='first' THEN x.fault END),'') AS fault
		FROM mailbox b LEFT JOIN x_box x ON x.mailbox_id=b.id WHERE coalesce(x.through,'')='' AND coalesce(x.state,'first')<>'trouble' AND NOT (`+ownerAway+`) AND (b.sub=? OR NOT EXISTS (SELECT 1 FROM x_box WHERE through<>''))`, me(ctx))
	if err != nil || b.Boxes == 0 {
		return nil, err
	}
	if b.Look == 0 {
		if busy, err := store.One[bool](ctx, c.DB, `SELECT `+atWork); err != nil || !busy {
			return nil, err
		}
	}
	f := FirstLook{Looking: b.Look > 0, Mails: b.Mails, Fault: b.Fault}
	type counted struct {
		Senders int `json:"senders"`
		Out     int `json:"out"`
		Found   int `json:"found"`
		Left    int `json:"left"`
	}
	n, err := store.One[counted](ctx, c.DB, `SELECT (SELECT count(DISTINCT key) FROM x_wait) AS senders, (SELECT count(*) FROM x_who WHERE is_a<>'relation' AND at>=?1) AS out,
		(SELECT count(*) FROM company WHERE source='mail' AND at>=?1) AS found, (SELECT count(DISTINCT key) FROM kit_job WHERE kind IN ('read','next') AND state IN ('waiting','running')) AS left`, b.Since)
	if err != nil {
		return nil, err
	}
	f.Senders, f.Out, f.Found = n.Senders, n.Out, n.Found
	if f.Newest, err = store.All[Newcomer](ctx, c.DB, `SELECT id, name, domain, CASE WHEN about<>'' THEN about ELSE standing END AS about FROM company WHERE source='mail' AND at>=? ORDER BY id DESC LIMIT 9`, b.Since); err != nil || f.Looking {
		return &f, err
	}
	// How long: what is left, at the pace of the last companies read. Of the senders still to be sorted
	// as many are customers as of those before.
	type pace struct {
		N    int    `json:"n"`
		From string `json:"from"`
		To   string `json:"to"`
	}
	p, err := store.One[pace](ctx, c.DB, `SELECT count(*) AS n, coalesce(min(at),'') AS "from", coalesce(max(at),'') AS "to" FROM (SELECT at FROM kit_act WHERE op='read' AND at>=? ORDER BY id DESC LIMIT 12)`, b.Since)
	if err != nil || p.N < 4 {
		return &f, err
	}
	each := store.Parse(p.To).Sub(store.Parse(p.From)) / time.Duration(p.N-1)
	left := float64(n.Left) + float64(n.Senders)*float64(n.Found)/float64(max(n.Found+n.Out, 1))
	f.Minutes = max(1, int(math.Ceil(left*each.Minutes())))
	return &f, nil
}

// lookedThrough ends the first look, once nothing of it is left to do.
func (c *CRM) lookedThrough(ctx context.Context, box int64) error {
	_, _, err := c.DB.Exec(ctx, `UPDATE x_box SET through=? WHERE mailbox_id=? AND through='' AND state='on' AND NOT `+atWork, store.Now(), box)
	return err
}
