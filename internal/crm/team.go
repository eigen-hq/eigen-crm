package crm

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Every company has somebody who looks after it: what is prepared for it goes
// to them. A rule finds them, a person can say otherwise, and customers go to
// a colleague for a holiday and come back by themselves.

// Handover is customers one colleague looks after for another.
type Handover struct {
	ID        int64  `json:"id"`
	From      string `json:"from,omitempty" db:"from_sub"`
	FromName  string `json:"fromName,omitempty" db:"-"`
	To        string `json:"to" db:"to_sub"`
	ToName    string `json:"toName" db:"-"`
	CompanyID int64  `json:"companyId,omitempty" db:"company_id" jsonschema:"one company; absent: all customers of the colleague"`
	Company   string `json:"company,omitempty"`
	Start     string `json:"start" jsonschema:"the first day"`
	Until     string `json:"until,omitempty" jsonschema:"the last day; absent: for good"`
	State     string `json:"state" jsonschema:"planned, on or over"`
	Customers int    `json:"customers" jsonschema:"how many went along"`
	Steps     int    `json:"steps" db:"-" jsonschema:"how many prepared steps went along"`
}

const handoverCols = `SELECT h.id, h.from_sub, h.to_sub, coalesce(h.company_id,0) AS company_id, coalesce(c.name,'') AS company, h.start, h.until, h.state,
  (SELECT count(*) FROM handed WHERE handover_id=h.id AND ref LIKE 'company/%') AS customers FROM handover h LEFT JOIN company c ON c.id=h.company_id `

// Mate is a colleague with what they look after.
type Mate struct {
	Sub       string    `json:"sub"`
	Name      string    `json:"name"`
	Customers int       `json:"customers" jsonschema:"companies they look after"`
	Steps     int       `json:"steps" jsonschema:"prepared steps that wait for them"`
	Gone      bool      `json:"gone,omitempty" jsonschema:"their account is locked or gone, so nobody looks after these"`
	Away      *Handover `json:"away,omitempty" jsonschema:"who looks after their customers right now, or soon"`
}

// Team is everyone who looks after customers.
type Team struct {
	People  []Mate `json:"people"`
	Nobodys int    `json:"nobodys" jsonschema:"companies nobody looks after"`
}

type handIn struct {
	CompanyID int64  `json:"companyId,omitempty" jsonschema:"one company; left out: all customers of the colleague in from"`
	From      string `json:"from,omitempty" jsonschema:"whose customers (sub from listPeople, or me); not needed with companyId"`
	To        string `json:"to" jsonschema:"who takes over (sub from listPeople, or me)"`
	Start     string `json:"start,omitempty" jsonschema:"the first day, 2026-01-31; left out: from now on"`
	Until     string `json:"until,omitempty" jsonschema:"the last day; on the day after everything goes back by itself. Left out: for good"`
}

func (c *CRM) teaming() {
	c.Jobs.Every("team", 10*time.Minute, c.teamwork)
	op.Add(c.R, op.Op{Name: "getTeam", Kind: op.Read, Title: words.T{De: "Team ansehen", En: "See the team"},
		About: "Who looks after how many customers, what waits for whom, who is away and who stands in. For \"who looks after\", \"how much does Ben have\"."},
		func(ctx context.Context, _ none) (Team, error) { return c.mates(ctx) })
	op.Add(c.R, op.Op{Name: "handOver", Kind: op.Write, Title: words.T{De: "Kunden übergeben", En: "Handed over customers"},
		About: "Gives one company, or all customers of a colleague, to another colleague: for a holiday (start and until, they come back by themselves) or for good. What waits on the desk for these customers, open promises and meetings go along. Say afterwards how many went and when they come back."},
		c.handOver, op.May(c.mayHandOver))
	op.Add(c.R, op.Op{Name: "endHandover", Kind: op.Write, Title: words.T{De: "Kunden zurückgegeben", En: "Gave customers back"},
		About: "Ends a handover now, because the colleague is back early or it is not needed: everything that went along goes back. Its number is in getTeam."},
		func(ctx context.Context, in one) (Handover, error) {
			h, err := store.One[Handover](ctx, c.DB, handoverCols+`WHERE h.id=? AND h.state<>'over'`, in.ID)
			if errors.Is(err, store.ErrNone) {
				return h, fault.Missing("Diese Übergabe", "This handover")
			}
			if err != nil {
				return h, err
			}
			if h.Until == "" {
				h.Until = c.day(0)
			}
			return c.named(ctx, h), c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error { return c.giveBack(ctx, h) })
		}, op.May(c.mayEndHandover))
}

// somebody is this colleague's name, also of one who is gone.
func (c *CRM) somebody(ctx context.Context, sub string) string {
	if sub == "" {
		return ""
	}
	p, err := c.Auth.Get(ctx, sub)
	if err != nil {
		return ""
	}
	return p.Name
}

func (c *CRM) named(ctx context.Context, h Handover) Handover {
	h.FromName, h.ToName = c.somebody(ctx, h.From), c.somebody(ctx, h.To)
	return h
}

// manyOfUs says whether there is a team at all: where one person runs it, nothing of one shows.
func (c *CRM) manyOfUs(ctx context.Context) bool {
	ps, err := c.Auth.People(ctx)
	return err == nil && len(ps) > 1
}

// keeper is whom something prepared for a company goes to; empty: whoever comes first.
func (c *CRM) keeper(ctx context.Context, x Company) string {
	if x.Owner == "" {
		return ""
	}
	if _, err := c.Auth.Active(ctx, x.Owner); err != nil {
		return ""
	}
	return x.Owner
}

// whose finds who looks after a company: whoever wrote and spoke with them
// most in the last year, else whose mailbox they wrote to. What a person set
// stays, and nobody loses a customer to a colleague who did only as much.
func (c *CRM) whose(ctx context.Context, x Company) error {
	type hand struct {
		Sub string `json:"sub" db:"by_sub"`
		N   int    `json:"n"`
	}
	hands, err := store.All[hand](ctx, c.DB, `SELECT by_sub, sum(dir<>'them') AS n FROM moment WHERE company_id=? AND by_sub<>'' AND dir<>'none' AND state<>'off' AND thread NOT LIKE 'many:%' AND at>=? GROUP BY by_sub ORDER BY n DESC, count(*) DESC, max(at) DESC`, x.ID, ago(365))
	if err != nil {
		return err
	}
	now, best := c.keeper(ctx, x), hand{N: -1}
	for _, h := range hands {
		if _, err := c.Auth.Active(ctx, h.Sub); err == nil && (h.N > best.N || h.N == best.N && h.Sub == now) {
			best = h
		}
	}
	if best.Sub == "" && x.Owner == "" {
		if ps, err := c.Auth.People(ctx); err == nil && len(ps) == 1 {
			best.Sub = ps[0].Sub
		}
	}
	if best.Sub == "" || best.Sub == now || best.N == 0 && now != "" {
		return nil
	}
	var away Handover
	if h, ok := c.standIn(ctx, best.Sub); ok {
		away, best.Sub = h, h.To
	}
	if best.Sub == x.Owner {
		return nil
	}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		if err := c.change(ctx, "company", x.ID, store.Set{"owner": best.Sub}); err != nil {
			return err
		}
		if away.ID == 0 {
			return nil
		}
		_, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO handed (handover_id,ref) VALUES (?,?)`, away.ID, ref("company", x.ID))
		return err
	})
}

// standIn is who looks after all customers of someone who is away right now.
func (c *CRM) standIn(ctx context.Context, sub string) (Handover, bool) {
	h, err := store.One[Handover](ctx, c.DB, handoverCols+`WHERE h.from_sub=? AND h.company_id IS NULL AND h.state='on' ORDER BY h.id DESC LIMIT 1`, sub)
	return h, err == nil
}

func (c *CRM) mates(ctx context.Context) (Team, error) {
	var out Team
	people, err := c.Auth.People(ctx)
	if err != nil {
		return out, err
	}
	type much struct {
		Sub string `json:"sub"`
		N   int    `json:"n"`
	}
	has, err := store.All[much](ctx, c.DB, `SELECT owner AS sub, count(*) AS n FROM company GROUP BY owner`)
	if err != nil {
		return out, err
	}
	waits, err := store.All[much](ctx, c.DB, `SELECT for_sub AS sub, count(*) AS n FROM proposal WHERE state IN ('open','failed') AND for_sub<>'' GROUP BY for_sub`)
	if err != nil {
		return out, err
	}
	hs, err := store.All[Handover](ctx, c.DB, handoverCols+`WHERE h.state<>'over' AND h.company_id IS NULL ORDER BY h.start`)
	if err != nil {
		return out, err
	}
	for _, p := range people {
		out.People = append(out.People, Mate{Sub: p.Sub, Name: p.Name})
	}
	at := func(sub string) *Mate {
		for i := range out.People {
			if out.People[i].Sub == sub {
				return &out.People[i]
			}
		}
		return nil
	}
	for _, h := range has {
		if h.Sub == "" {
			out.Nobodys = h.N
		} else if m := at(h.Sub); m != nil {
			m.Customers = h.N
		} else {
			out.People = append(out.People, Mate{Sub: h.Sub, Name: or(c.somebody(ctx, h.Sub), said(ctx, "Jemand, der nicht mehr da ist", "Someone who is gone")), Customers: h.N, Gone: true})
		}
	}
	for _, w := range waits {
		if m := at(w.Sub); m != nil {
			m.Steps = w.N
		}
	}
	for _, h := range hs {
		if m := at(h.From); m != nil && m.Away == nil {
			h := c.named(ctx, h)
			m.Away = &h
		}
	}
	return out, nil
}

func (c *CRM) handOver(ctx context.Context, in handIn) (Handover, error) {
	h := Handover{From: in.From, To: in.To, CompanyID: in.CompanyID, Start: in.Start, Until: in.Until}
	for _, s := range []*string{&h.From, &h.To} {
		if *s == "me" {
			*s = me(ctx)
		}
	}
	if h.CompanyID != 0 {
		x, err := c.company(ctx, h.CompanyID)
		if err != nil {
			return h, err
		}
		h.From, h.Company = x.Owner, x.Name
	} else if h.From == "" {
		return h, fault.Bad("Wessen Kunden sollen weitergehen? | | Nenn den Menschen, oder eine einzelne Firma.", "Whose customers should go? | | Name the person, or a single company.")
	}
	to, err := c.Auth.Active(ctx, h.To)
	if err != nil {
		return h, err
	}
	if h.From == h.To {
		return h, fault.Bad(to.Name+" kümmert sich schon darum. | | Nimm jemand anderen.", to.Name+" looks after them already. | | Choose someone else.")
	}
	today := c.day(0)
	h.Start = max(h.Start, today)
	if first := store.Parse(h.Start); first.IsZero() || h.Until != "" && (store.Parse(h.Until).IsZero() || h.Until < h.Start) {
		return h, fault.Bad("Diese Tage passen nicht zusammen. | Der letzte Tag liegt vor dem ersten, oder ich habe ihn nicht verstanden. | Nenn beide, zum Beispiel vom 5. bis zum 16. Januar.", "These days do not fit. | The last one lies before the first, or I did not understand it. | Name both, such as from January 5 to 16.")
	}
	if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM handover WHERE from_sub=? AND company_id IS NULL AND state<>'over' AND until<>'' AND start<=? AND until>=?`, h.To, or(h.Until, h.Start), h.Start); err != nil || n > 0 {
		return h, errors.Join(err, fault.New(409, "away-too", to.Name+" ist in dieser Zeit selbst nicht da. | Jemand vertritt "+to.Name+" dann schon. | Nimm jemand anderen.", to.Name+" is away then too. | Someone stands in for them already. | Choose someone else."))
	}
	h.State = "on"
	if h.Start > today {
		h.State = "planned"
	}
	return h, c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		// A new word on the same matter takes the place of the one before.
		olds, err := store.All[Handover](ctx, c.DB, handoverCols+`WHERE h.state<>'over' AND coalesce(h.company_id,0)=? AND (h.company_id IS NOT NULL OR h.from_sub=?)`, h.CompanyID, h.From)
		if err != nil {
			return err
		}
		for _, o := range olds {
			if err := c.giveBack(ctx, o); err != nil {
				return err
			}
			if o.CompanyID != 0 && o.State == "on" {
				h.From = o.From
			}
		}
		if h.CompanyID != 0 {
			store.Note(ctx, ref("company", h.CompanyID), h.Company+": "+to.Name)
		} else {
			store.Note(ctx, "", or(c.somebody(ctx, h.From), "?")+" → "+to.Name)
		}
		row := store.Set{"from_sub": h.From, "to_sub": h.To, "start": h.Start, "until": h.Until, "state": h.State, "by_sub": me(ctx), "at": store.Now()}
		if h.CompanyID != 0 {
			row["company_id"] = h.CompanyID
		}
		if h.ID, err = c.DB.Insert(ctx, "handover", row); err != nil {
			return err
		}
		if h.State == "on" {
			if err := c.giveTo(ctx, &h); err != nil {
				return err
			}
		} else if h.Customers, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE owner=? AND ? IN (0,id)`, h.From, h.CompanyID); err != nil {
			return err
		}
		h = c.named(ctx, h)
		return nil
	})
}

// handedSteps picks the prepared steps about companies that are part of a handover (?1).
const handedSteps = `(ref IN (SELECT ref FROM handed WHERE handover_id=?1 AND ref LIKE 'company/%') OR ref IN (SELECT 'moment/'||m.id FROM moment m WHERE 'company/'||m.company_id IN (SELECT ref FROM handed WHERE handover_id=?1)))`

// giveTo moves the customers and what is open with them. How was it is asked of the one who was there.
func (c *CRM) giveTo(ctx context.Context, h *Handover) error {
	end := "9"
	if h.Until != "" {
		end = store.Time(store.Parse(h.Until).AddDate(0, 0, 1))
	}
	run := func(q string, args ...any) (n int64, err error) {
		_, n, err = c.DB.Exec(ctx, q, args...)
		return n, err
	}
	n, err := run(`INSERT INTO handed (handover_id,ref) SELECT ?,'company/'||id FROM company WHERE owner=? AND ? IN (0,id)`, h.ID, h.From, h.CompanyID)
	if err != nil {
		return err
	}
	h.Customers = int(n)
	const among = `'company/'||company_id IN (SELECT ref FROM handed WHERE handover_id=?1)`
	// Whoever a person names stays: mail read later does not change it.
	const fix = `fixed=(SELECT json_group_array(value) FROM (SELECT value FROM json_each(fixed) UNION SELECT 'owner'))`
	for _, q := range []string{
		`INSERT INTO handed (handover_id,ref) SELECT ?1,'promise/'||id FROM promise WHERE state='open' AND ours AND owner=?2 AND ` + among,
		`INSERT INTO handed (handover_id,ref) SELECT ?1,'moment/'||id FROM moment WHERE kind='meeting' AND state='here' AND by_sub=?2 AND at>?4 AND at<?5 AND ` + among,
		`UPDATE company SET owner=?3, ` + fix + ` WHERE 'company/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
		`UPDATE promise SET owner=?3 WHERE 'promise/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
		`UPDATE moment SET by_sub=?3 WHERE 'moment/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
	} {
		if _, err := run(q, h.ID, h.From, h.To, store.Now(), end); err != nil {
			return err
		}
	}
	steps, err := run(`UPDATE proposal SET for_sub=?3 WHERE state IN ('open','later','timed','failed') AND for_sub IN ('',?2) AND kind NOT IN (?4,?5) AND `+handedSteps, h.ID, h.From, h.To, stepAfter, stepEvening)
	h.Steps = int(steps)
	if err == nil && h.Until == "" { // for good is over at once: nothing comes back
		h.State = "over"
	}
	if err != nil {
		return err
	}
	return c.DB.Update(ctx, "handover", h.ID, store.Set{"state": h.State})
}

// giveBack ends a handover: what went along and is still with the stand-in goes back, and so does what
// was prepared for these customers meanwhile. Nothing goes back to someone who is gone.
func (c *CRM) giveBack(ctx context.Context, h Handover) error {
	if h.State == "planned" {
		return c.DB.Delete(ctx, "handover", h.ID)
	}
	store.Note(ctx, "", or(c.somebody(ctx, h.To), "?")+" → "+or(c.somebody(ctx, h.From), "?"))
	if _, err := c.Auth.Active(ctx, h.From); err == nil && h.Until != "" {
		for _, q := range []string{
			`UPDATE proposal SET for_sub=?2 WHERE state IN ('open','later','failed') AND for_sub=?3 AND kind NOT IN ('after','evening') AND ?4<>'' AND ` + handedSteps,
			`UPDATE promise SET owner=?2 WHERE state='open' AND owner=?3 AND ?4<>'' AND 'promise/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
			`UPDATE moment SET by_sub=?2 WHERE by_sub=?3 AND at>?4 AND 'moment/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
			`UPDATE company SET owner=?2 WHERE owner=?3 AND ?4<>'' AND 'company/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
		} {
			if _, _, err := c.DB.Exec(ctx, q, h.ID, h.From, h.To, store.Now()); err != nil {
				return err
			}
		}
	}
	return c.DB.Update(ctx, "handover", h.ID, store.Set{"state": "over"})
}

// teamwork begins and ends handovers on their day, and looks for customers whose colleague is gone.
func (c *CRM) teamwork(ctx context.Context) error {
	hs, err := store.All[Handover](ctx, c.DB, handoverCols+`WHERE h.state='planned' AND h.start<=?1 OR h.state='on' AND h.until<>'' AND h.until<?1 ORDER BY h.state, h.id`, c.day(0))
	if err != nil {
		return err
	}
	for _, h := range hs {
		err := c.DB.Do(act(ctx, "handOver", "Kunden übergeben", "Handed over customers"), func(ctx context.Context, _ *store.Tx) error {
			if h.State == "on" {
				return c.giveBack(ctx, h)
			}
			store.Note(ctx, "", or(c.somebody(ctx, h.From), "?")+" → "+or(c.somebody(ctx, h.To), "?"))
			h.State = "on"
			return c.giveTo(ctx, &h)
		})
		if err != nil {
			return err
		}
	}
	return c.orphans(ctx)
}

// orphans lays one card for an admin when a colleague is gone and their customers are nobody's now.
func (c *CRM) orphans(ctx context.Context) error {
	subs, err := store.All[string](ctx, c.DB, `SELECT owner FROM company WHERE owner<>'' GROUP BY owner`)
	if err != nil {
		return err
	}
	people, err := c.Auth.People(ctx)
	if err != nil {
		return err
	}
	for _, sub := range subs {
		var f *fault.Fault
		if _, err := c.Auth.Active(ctx, sub); err == nil || !errors.As(err, &f) || f.Code != "not-here-anymore" {
			continue
		}
		at := "colleague/" + sub
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE ref=? AND (state IN ('open','later','timed','failed') OR decided_at>?)`, at, ago(30)); err != nil || n > 0 {
			continue
		}
		p, ok, err := c.successor(ctx, sub, people)
		if err != nil || !ok {
			return err
		}
		p.Ref = at
		if _, err := c.Desk.Propose(act(ctx, "prepare", "Übergabe vorbereitet", "Prepared a handover"), p); err != nil {
			return err
		}
	}
	return nil
}

// successor recommends who takes over: whoever knows most of them already, else whoever has the fewest.
func (c *CRM) successor(ctx context.Context, gone string, people []who.Person) (desk.Proposal, bool, error) {
	n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE owner=?`, gone)
	if err != nil {
		return desk.Proposal{}, false, err
	}
	var best, admin who.Person
	knows, load := -1, 0
	for _, p := range people {
		if _, away := c.standIn(ctx, p.Sub); away || p.Sub == gone {
			continue
		}
		if p.Admin && admin.Sub == "" {
			admin = p
		}
		k, err := store.One[int](ctx, c.DB, `SELECT count(DISTINCT m.company_id) FROM moment m JOIN company c ON c.id=m.company_id WHERE c.owner=? AND m.by_sub=? AND m.dir<>'none' AND m.at>=?`, gone, p.Sub, ago(365))
		if err != nil {
			return desk.Proposal{}, false, err
		}
		l, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE owner=?`, p.Sub)
		if err != nil {
			return desk.Proposal{}, false, err
		}
		if k > knows || k == knows && l < load {
			best, knows, load = p, k, l
		}
	}
	if best.Sub == "" {
		return desk.Proposal{}, false, nil
	}
	name, take := or(c.somebody(ctx, gone), "?"), first(best.Name)
	take, _, _ = strings.Cut(take, " ")
	why := words.T{De: take + " hat gerade am wenigsten Kunden.", En: take + " has the fewest customers right now."}
	if knows > 0 {
		why = words.T{De: take + " hatte mit " + few(knows, "einer davon", "davon") + " schon zu tun und kennt sie am besten.", En: take + " has been in touch with " + itoa(knows) + " of them and knows them best."}
	}
	in, _ := json.Marshal(handIn{From: gone, To: best.Sub})
	return desk.Proposal{Op: "handOver", Kind: "handOver", Input: in, For: admin.Sub, Rank: 5,
		Title: words.T{De: "Wer übernimmt die Kunden von " + name + "?", En: "Who takes over the customers of " + name + "?"}.Both(),
		Why: words.T{De: "Das Konto ist gesperrt oder gelöscht, und " + few(n, "eine Firma hat", "Firmen haben") + " jetzt niemanden, der sich kümmert. ",
			En: "The account is locked or gone, and nobody looks after " + itoa(n) + " of your companies now. "}.Both() + why.Both(),
		Without: words.T{De: "Was dort ansteht, sieht jeder und fühlt sich niemand zuständig.", En: "Everyone sees what comes up there, and nobody feels it is theirs."}.Both()}, true, nil
}

// few writes a small number with its word: eine Firma, 4 Firmen.
func few(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return itoa(n) + " " + many
}

// everyones are the open cards of all colleagues, most important first.
func (c *CRM) everyones(ctx context.Context) ([]desk.Proposal, error) {
	return store.All[desk.Proposal](ctx, c.DB, `SELECT id, op, input, kind, title, why, without, ref, for_sub, talk, rank, state, until, answer, result, by_sub, at, decided_by, decided_at, first FROM proposal WHERE state IN ('open','failed') ORDER BY rank DESC, id LIMIT 200`)
}

// belongs gives every company somebody that has nobody yet.
func (c *CRM) belongs(ctx context.Context) error {
	xs, err := store.All[Company](ctx, c.DB, companyCols+`WHERE c.owner=''`)
	if err != nil || len(xs) == 0 {
		return err
	}
	ctx = act(ctx, "handOver", "Zuständige gefunden", "Found who looks after them")
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		for _, x := range xs {
			if err := c.whose(ctx, x); err != nil {
				return err
			}
		}
		return nil
	})
}
