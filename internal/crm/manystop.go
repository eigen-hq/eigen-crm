package crm

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// The link below a mail that advertises leads here. Saying no takes one press and no reason (Art. 21 (2) and
// (3) GDPR), and it holds for every mail that would advertise, whoever sends it (objection.go). Opening the
// page alone does nothing: programs that check links for viruses open every one of them.

// stopPage is what somebody sees who does not want such mails any more.
type stopPage struct {
	Mail  string `json:"mail"` // so much of it that they know it is theirs, and nobody else learns it
	Done  bool   `json:"done"`
	Probe bool   `json:"probe,omitempty"`
}

var noMore = words.T{De: "Möchte keine Werbung mehr", En: "Wants no more advertising"}

func (c *CRM) stopDoors(mux *http.ServeMux) {
	mux.HandleFunc("GET /stop/{token}", c.Front(app.Front{File: "stop.html", Title: words.T{De: "Keine Mails mehr", En: "No more advertising"}}))
	app.Visit(c.Kit, mux, app.Door{At: "GET /stop/api/{token}", PerMinute: 40}, func(ctx context.Context, v app.Visitor, _ none) (stopPage, error) {
		return c.stopping(ctx, v.PathValue("token"), false)
	})
	app.Visit(c.Kit, mux, app.Door{At: "POST /stop/api/{token}", PerMinute: 10, Title: noMore}, func(ctx context.Context, v app.Visitor, _ none) (stopPage, error) {
		return c.stopping(ctx, v.PathValue("token"), true)
	})
	// Mail programs with a button of their own for it press it like this (RFC 8058): one POST, no cookies, no
	// redirect.
	mux.HandleFunc("POST /stop/{token}", c.Limit(60, func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if r.FormValue("List-Unsubscribe") != "One-Click" {
			http.Error(w, "List-Unsubscribe=One-Click is missing", http.StatusBadRequest)
			return
		}
		ctx := store.Begin(who.With(r.Context(), who.Person{Via: who.Visitor, Lang: c.Lang()}), &store.Act{Op: "POST /stop/{token}", Title: noMore})
		switch _, err := c.stopping(ctx, r.PathValue("token"), true); {
		case errors.Is(err, store.ErrNone):
			http.Error(w, "unknown", http.StatusNotFound)
		case err != nil:
			c.Log.Error("a one-click no", "error", err)
			http.Error(w, "please try again", http.StatusInternalServerError)
		}
	}))
}

// stopping shows whose link it is, and notes their no when they press.
func (c *CRM) stopping(ctx context.Context, token string, press bool) (stopPage, error) {
	if token == "probe" { // the link in a sample somebody sent themselves
		return stopPage{Mail: "probe", Probe: true, Done: press}, nil
	}
	g, err := store.One[Getter](ctx, c.DB, getterCols+`WHERE t.stop=? AND t.stop<>''`, hashOf(token))
	if err != nil {
		return stopPage{}, err
	}
	p, err := c.person(ctx, g.PersonID)
	if err != nil {
		return stopPage{}, store.ErrNone
	}
	out := stopPage{Mail: veiled(g.Mail), Done: p.ObjectedAt != ""}
	if !press || out.Done {
		return out, nil
	}
	store.Note(ctx, ref("company", g.CompanyID), g.Company)
	at := store.Parse(g.SentAt).In(c.Config.Zone)
	err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.object(ctx, p, store.Now(), words.T{De: "Über den Link in der Mail vom " + at.Format("02.01.2006"), En: "Through the link in the email of " + at.Format("2 January 2006")}.In(c.Lang())); err != nil {
			return err
		}
		if !slices.Contains(p.Mails, g.Mail) { // they have another address by now, and mean this one too
			return c.keepNo(ctx, store.Now(), g.Mail)
		}
		return nil
	})
	out.Done = err == nil
	return out, err
}

// veiled is an address its owner knows again: n...@alster.example.
func veiled(address string) string {
	name, at, ok := strings.Cut(address, "@")
	if !ok || name == "" {
		return ""
	}
	return string([]rune(name)[:1]) + "...@" + at
}

// theirMany is what is kept about somebody because of messages to many.
type theirMany struct {
	Title string `json:"title"`
	At    string `json:"at,omitempty" jsonschema:"when it went to them; empty: it did not"`
	Mail  string `json:"mail,omitempty"`
	Hello string `json:"hello,omitempty"`
	More  string `json:"more,omitempty" jsonschema:"what was written only for them"`
	Text  string `json:"text,omitempty" jsonschema:"a mail only for them that has not gone out"`
	No    string `json:"no,omitempty" jsonschema:"why they do not get it"`
}

func (c *CRM) manyOf(ctx context.Context, person int64) ([]theirMany, error) {
	return store.All[theirMany](ctx, c.DB, `SELECT m.title, t.at, t.mail, t.hello, t.more, t.own_text AS text, t.no FROM many_to t JOIN many m ON m.id=t.many_id WHERE t.person_id=? ORDER BY t.id`, person)
}

// unnameMany takes somebody out of what many got. Their name stands there only if somebody wrote it in.
func (c *CRM) unnameMany(ctx context.Context, p Person) error {
	ways := []string{regexp.QuoteMeta(p.Name)}
	if _, last := halves(p.Name); len(last) > 2 {
		ways = append(ways, `(Herrn?|Frau|Mr\.?|Ms\.?|Mrs\.?)\s+((Dr|Prof)\.\s+)*`+regexp.QuoteMeta(last))
	}
	for _, m := range p.Mails {
		ways = append(ways, regexp.QuoteMeta(m))
	}
	them := regexp.MustCompile(`(?i)` + strings.Join(ways, "|"))
	type row struct {
		ID   int64  `json:"id"`
		Text string `json:"text"`
	}
	var quiet []int64
	for _, col := range []string{"title", "said", "whom", "why", "varies", "texts"} {
		all, err := store.All[row](ctx, c.DB, `SELECT id, `+col+` AS text FROM many`)
		if err != nil {
			return err
		}
		for _, r := range all {
			if !them.MatchString(r.Text) {
				continue
			}
			if err := c.DB.Update(ctx, "many", r.ID, store.Set{col: them.ReplaceAllString(r.Text, "N. N.")}); err != nil {
				return err
			}
			quiet = append(quiet, r.ID)
		}
	}
	var refs []string
	for _, id := range quiet {
		refs = append(refs, ref("many", id))
		// A draft that names them is no longer what somebody wanted to say.
		if _, _, err := c.DB.Exec(ctx, `UPDATE many SET state='off' WHERE id=? AND state='draft'`, id); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE ref=? AND state IN ('open','later','timed','failed')`, store.Now(), ref("many", id)); err != nil {
			return err
		}
	}
	if err := c.DB.Silence(ctx, map[string][]int64{"many": quiet}); err != nil {
		return err
	}
	return c.DB.Forget(ctx, nil, refs...) // what the log calls them
}

// tidyMany lets go of drafts nobody decided on for three months: who would get them has long changed.
func (c *CRM) tidyMany(ctx context.Context) error {
	old := store.Time(time.Now().AddDate(0, -3, 0))
	if _, _, err := c.DB.Exec(ctx, `UPDATE proposal SET state='gone', decided_at=? WHERE op='sendToMany' AND state IN ('open','later') AND ref IN (SELECT 'many/'||id FROM many WHERE state='draft' AND at<?)`, store.Now(), old); err != nil {
		return err
	}
	_, _, err := c.DB.Exec(ctx, `UPDATE many SET state='off' WHERE state='draft' AND at<?`, old)
	return err
}
