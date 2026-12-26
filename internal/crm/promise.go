package crm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/words"
)

// js writes a value as the JSON a column keeps.
func js(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Fact is something we know about them, with its proof.
type Fact struct {
	ID         int64  `json:"id"`
	CompanyID  int64  `json:"companyId" db:"company_id"`
	PersonID   *int64 `json:"personId,omitempty" db:"person_id"`
	Person     string `json:"person,omitempty"`
	QuestionID *int64 `json:"questionId,omitempty" db:"question_id"`
	Key        string `json:"key" jsonschema:"what it is about, in one or two words"`
	Value      string `json:"value"`
	Quote      string `json:"quote,omitempty" jsonschema:"the sentence that proves it"`
	MomentID   *int64 `json:"momentId,omitempty" db:"moment_id" jsonschema:"where that sentence stands"`
	FileID     *int64 `json:"fileId,omitempty" db:"file_id" jsonschema:"when it stands in a file that came along: which"`
	File       string `json:"file,omitempty" jsonschema:"that file's name"`
	URL        string `json:"url,omitempty"`
	By         string `json:"by,omitempty" db:"by_sub" jsonschema:"the colleague who said it; empty: read by the AI"`
	At         string `json:"at"`
	Own        bool   `json:"own,omitempty" db:"-" jsonschema:"one of our own details, such as a segment: several companies have it, so one can filter by it"`
}

const factCols = `SELECT f.id, f.company_id, f.person_id, coalesce(p.name,'') AS person, f.question_id, f.key, f.value, f.quote, f.moment_id, k.id AS file_id, coalesce(k.name,'') AS file, f.url, f.by_sub, f.at FROM fact f LEFT JOIN person p ON p.id=f.person_id LEFT JOIN kit_file k ON k.id=f.file_id `

// State of a promise.
type State string

const (
	Open    State = "open"
	Kept    State = "kept"
	Dropped State = "dropped"
)

// Promise is what one side said it would do.
type Promise struct {
	ID        int64  `json:"id"`
	CompanyID int64  `json:"companyId" db:"company_id"`
	Company   string `json:"company"`
	Ours      bool   `json:"ours" jsonschema:"true: we promised it. false: they did"`
	Text      string `json:"text"`
	Due       string `json:"due,omitempty" jsonschema:"the day it is due"`
	Quote     string `json:"quote,omitempty"`
	MomentID  *int64 `json:"momentId,omitempty" db:"moment_id"`
	FileID    *int64 `json:"fileId,omitempty" db:"file_id" jsonschema:"when it stands in a file that came along: which"`
	File      string `json:"file,omitempty" jsonschema:"that file's name"`
	Person    string `json:"person,omitempty" jsonschema:"who on their side"`
	Owner     string `json:"owner,omitempty" jsonschema:"the colleague who takes care of it"`
	State     State  `json:"state"`
	DoneAt    string `json:"doneAt,omitempty" db:"done_at"`
	At        string `json:"at"`
}

const promiseCols = `SELECT p.id, p.company_id, c.name AS company, p.ours, p.text, p.due, p.quote, p.moment_id, k.id AS file_id, coalesce(k.name,'') AS file, coalesce(x.name,'') AS person, p.owner, p.state, p.done_at, p.at
  FROM promise p JOIN company c ON c.id=p.company_id LEFT JOIN person x ON x.id=p.person_id LEFT JOIN kit_file k ON k.id=p.file_id `

// Promises is a list of them.
type Promises struct {
	Promises []Promise `json:"promises"`
	Kept     int       `json:"kept" jsonschema:"how many were kept so far"`
}

func (c *CRM) promise(ctx context.Context, id int64) (Promise, error) {
	p, err := store.One[Promise](ctx, c.DB, promiseCols+`WHERE p.id=?`, id)
	if errors.Is(err, store.ErrNone) {
		return p, fault.Missing("Diese Zusage", "This promise")
	}
	return p, err
}

func (c *CRM) promises() {
	op.Add(c.R, op.Op{Name: "listPromises", Kind: op.Read, Title: words.T{De: "Zusagen ansehen", En: "See promises"},
		About: "Open promises with all companies, the earliest due first: what we said we would do, and what they said."},
		func(ctx context.Context, _ none) (Promises, error) {
			ps, err := store.All[Promise](ctx, c.DB, promiseCols+`WHERE p.state='open' ORDER BY p.due='', p.due, p.id LIMIT 200`)
			if err != nil {
				return Promises{}, err
			}
			kept, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM promise WHERE state='kept'`)
			return Promises{Promises: ps, Kept: kept}, err
		})
	type add struct {
		CompanyID int64   `json:"companyId"`
		Ours      bool    `json:"ours" jsonschema:"true: we do it. false: they said they would"`
		Text      string  `json:"text" jsonschema:"what, as a short sentence without a subject: send the sample"`
		Due       op.Day  `json:"due,omitempty" jsonschema:"the day it is due, 2026-01-31. An hour is not kept: it lies on Today from the morning"`
		Owner     op.Mate `json:"owner,omitempty" jsonschema:"the colleague who takes care of it: a name or me"`
	}
	op.Add(c.R, op.Op{Name: "addPromise", Kind: op.Write, Retold: []string{"text"}, Title: words.T{De: "Zusage festgehalten", En: "Noted a promise"}, Does: words.T{De: "Zusage festhalten", En: "Note a promise"},
		About: "Keeps something to do for a company, or something they said they would do. On its day it comes up by itself, for ours with the work prepared. Promises in mails and notes are kept by themselves."},
		func(ctx context.Context, in add) (Promise, error) {
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Promise{}, err
			}
			if in.Text = strings.TrimSpace(in.Text); in.Text == "" {
				return Promise{}, fault.Bad("Was ist zugesagt? | | Schreib es in ein paar Worten.", "What was promised? | | Say it in a few words.")
			}
			store.Note(ctx, ref("company", x.ID), x.Name)
			id, err := c.DB.Insert(ctx, "promise", store.Set{"company_id": x.ID, "ours": in.Ours, "text": in.Text, "due": in.Due, "owner": in.Owner, "at": store.Now()})
			if err != nil {
				return Promise{}, err
			}
			return c.promise(ctx, id)
		})
	type update struct {
		ID    int64    `json:"id"`
		State *State   `json:"state,omitempty" jsonschema:"kept: it is done. dropped: no longer needed. open: still to do"`
		Text  *string  `json:"text,omitempty"`
		Due   *op.Day  `json:"due,omitempty" jsonschema:"the day it is due; empty: no day"`
		Owner *op.Mate `json:"owner,omitempty"`
	}
	op.Add(c.R, op.Op{Name: "updatePromise", Kind: op.Write, Retold: []string{"text"}, Title: words.T{De: "Zusage geändert", En: "Changed a promise"}, Does: words.T{De: "Zusage ändern", En: "Change a promise"},
		About: "Marks a promise as kept or no longer needed, or changes its day."},
		func(ctx context.Context, in update) (Promise, error) {
			p, err := c.promise(ctx, in.ID)
			if err != nil {
				return p, err
			}
			s := store.Set{}
			put(s, "text", text(in.Text))
			put(s, "due", text(in.Due))
			put(s, "owner", text(in.Owner))
			if in.State != nil {
				s["state"], s["done_at"] = string(*in.State), ""
				if *in.State != Open {
					s["done_at"] = store.Now()
				}
			}
			if len(s) == 0 {
				return p, nil
			}
			store.Note(ctx, ref("company", p.CompanyID), p.Text)
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				if err := c.DB.Update(ctx, "promise", p.ID, s); err != nil || in.State == nil || *in.State == Open {
					return err
				}
				return c.Desk.Drop(ctx, ref("promise", p.ID), "") // done or no longer needed: so is its step
			})
			if err != nil {
				return p, err
			}
			return c.promise(ctx, p.ID)
		})
	type fact struct {
		ID        int64  `json:"id,omitempty" jsonschema:"the fact to change; left out: a new one"`
		CompanyID int64  `json:"companyId,omitempty"`
		PersonID  *int64 `json:"personId,omitempty" jsonschema:"when it is about one person there"`
		Key       string `json:"key,omitempty" jsonschema:"what it is about, in one or two words: decision, budget, today"`
		Value     string `json:"value,omitempty" jsonschema:"empty: the fact is wrong and goes"`
	}
	op.Add(c.R, op.Op{Name: "setFact", Kind: op.Write, Retold: []string{"value"}, Title: words.T{De: "Wissen festgehalten", En: "Noted a fact"}, Does: words.T{De: "Wissen festhalten", En: "Note a fact"},
		About: "Keeps, corrects or removes something we know about a company or a person there. What a person said is kept over what the AI read."},
		func(ctx context.Context, in fact) (Done, error) {
			s := store.Set{"value": strings.TrimSpace(in.Value), "by_sub": me(ctx), "at": store.Now()}
			if in.ID != 0 {
				f, err := store.One[Fact](ctx, c.DB, factCols+`WHERE f.id=?`, in.ID)
				if err != nil {
					return Done{}, fault.Missing("Diese Angabe", "This fact")
				}
				store.Note(ctx, ref("company", f.CompanyID), f.Key)
				if in.Value == "" {
					return done, c.DB.Update(ctx, "fact", f.ID, store.Set{"old": 1, "by_sub": me(ctx)}) // stays as an answer: this was wrong
				}
				if in.Key != "" {
					s["key"] = in.Key
				}
				if in.Value != f.Value {
					s["quote"], s["moment_id"] = "", nil
				}
				return done, c.DB.Update(ctx, "fact", f.ID, s)
			}
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Done{}, err
			}
			if in.Key == "" || in.Value == "" {
				return Done{}, fault.Bad("Was soll ich mir merken? | | Sag, worum es geht und was gilt.", "What should I keep in mind? | | Tell me what it is about and what is true.")
			}
			store.Note(ctx, ref("company", x.ID), in.Key)
			s["company_id"], s["person_id"], s["key"] = x.ID, in.PersonID, in.Key
			_, err = c.DB.Insert(ctx, "fact", s)
			return done, err
		})
}
