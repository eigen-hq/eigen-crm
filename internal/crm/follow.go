package crm

import (
	"context"
	"encoding/json"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/store"
)

// What follows from what was told or decided, and what no longer does.

// settled takes the steps off the desk that were to win a deal which is won, lost or rests now. What they
// wait for stays: an answer to their mail, what we promised, and what a person asked for. It says what went.
func (c *CRM) settled(ctx context.Context, company int64) (gone []string, err error) {
	ps, err := store.All[desk.Proposal](ctx, c.DB, `SELECT id, kind, title, input FROM proposal WHERE state IN ('open','later','timed','failed') AND ref=? AND by_sub='' AND kind IN (?,?,?,?,?) AND id NOT IN (SELECT proposal_id FROM x_asked) ORDER BY id`,
		ref("company", company), "sendMail", stepCall, stepLetter, stepTask, stepOffer)
	if err != nil {
		return nil, err
	}
	for _, p := range ps {
		var in struct {
			ReplyTo   int64 `json:"replyTo"`
			PromiseID int64 `json:"promiseId"`
			MomentID  int64 `json:"momentId"`
		}
		if json.Unmarshal(p.Input, &in) != nil || in.PromiseID != 0 || c.waits(ctx, max(in.ReplyTo, in.MomentID)) {
			continue
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE id=?`, store.Now(), p.ID); err != nil {
			return nil, err
		}
		gone = append(gone, p.Title)
	}
	return gone, nil
}

// waits says whether a text of theirs has no answer yet.
func (c *CRM) waits(ctx context.Context, moment int64) bool {
	m, err := c.moment(ctx, moment)
	if err != nil || m.Dir != "them" {
		return false
	}
	n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM moment WHERE company_id=? AND dir IN ('us','both') AND state<>'off' AND thread NOT LIKE 'ics:%' AND thread NOT LIKE 'many:%' AND at>? AND at<=?`, m.CompanyID, m.At, store.Now())
	return err == nil && n == 0
}
