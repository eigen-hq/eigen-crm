package crm

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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
// to them. A rule finds them, a person can say otherwise. Customers go to a
// colleague for as long as somebody is away and come back, or for good: then
// they are shared by who knows them and who has room.

// Handover is customers one colleague looks after for another.
type Handover struct {
	ID        int64  `json:"id"`
	From      string `json:"from,omitempty" db:"from_sub"`
	FromName  string `json:"fromName,omitempty" db:"-"`
	To        string `json:"to" db:"to_sub"`
	ToName    string `json:"toName" db:"-" jsonschema:"who took over; several share them: all their names"`
	CompanyID int64  `json:"companyId,omitempty" db:"company_id" jsonschema:"one company; absent: all customers of the colleague"`
	Company   string `json:"company,omitempty"`
	Start     string `json:"start" jsonschema:"the first day"`
	Until     string `json:"until,omitempty" jsonschema:"the last day, when it is known"`
	Away      bool   `json:"away,omitempty" jsonschema:"they come back: after the last day, and where none is known when somebody says so. Absent: for good"`
	State     string `json:"state" jsonschema:"planned, on or over"`
	Customers int    `json:"customers" jsonschema:"how many went along"`
	Steps     int    `json:"steps" db:"-" jsonschema:"how many prepared steps went along"`

	Among  []string  `json:"among,omitempty" db:"among,json" jsonschema:"for good to several colleagues: who they are"`
	Shares []Portion `json:"shares,omitempty" db:"-" jsonschema:"who of them got how many"`
}

const handoverCols = `SELECT h.id, h.from_sub, h.to_sub, coalesce(h.company_id,0) AS company_id, coalesce(c.name,'') AS company, h.start, h.until, h.away, h.among, h.state,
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

// Portion is what one of several colleagues gets of somebody's customers.
type Portion struct {
	To        string   `json:"to"`
	ToName    string   `json:"toName"`
	Customers int      `json:"customers" jsonschema:"how many they get"`
	Known     int      `json:"known" jsonschema:"how many of these they were in touch with in the last year"`
	Has       int      `json:"has" jsonschema:"how many they look after already"`
	Names     []string `json:"names" jsonschema:"some of those they get, the ones they know first"`
	ids       []int64
}

// Split is how somebody's customers are best shared.
type Split struct {
	Customers int       `json:"customers" jsonschema:"how many there are"`
	Shares    []Portion `json:"shares" jsonschema:"who gets how many, most first"`
}

type splitIn struct {
	From  op.Whose  `json:"from" jsonschema:"whose customers; nobody: those nobody looks after"`
	Among []op.Mate `json:"among,omitempty" jsonschema:"only these colleagues; left out: everyone who looks after customers and is here"`
}

type handIn struct {
	CompanyID int64     `json:"companyId,omitempty" jsonschema:"one company; left out: all customers of the colleague in from"`
	From      op.Whose  `json:"from,omitempty" jsonschema:"whose customers; nobody: all that nobody looks after; not needed with companyId"`
	To        op.Mate   `json:"to,omitempty" jsonschema:"who takes over. For good it may be left out: then they are shared the way getSplit says"`
	Among     []op.Mate `json:"among,omitempty" jsonschema:"or for good to several colleagues, who share them the way getSplit says"`
	Start     op.Day    `json:"start,omitempty" jsonschema:"the first day; left out: from now on"`
	Until     op.Day    `json:"until,omitempty" jsonschema:"they are away until this day; on the day after everything goes back by itself"`
	Away      bool      `json:"away,omitempty" jsonschema:"they are away and nobody knows for how long: everything goes back with endHandover. Without this and until it is for good"`
}

func (c *CRM) teaming() {
	c.Jobs.Every("team", 10*time.Minute, c.teamwork)
	op.Add(c.R, op.Op{Name: "getTeam", Kind: op.Read, Title: words.T{De: "Team ansehen", En: "See the team"},
		About: "Who looks after how many customers, what waits for whom, who is away and who stands in. For \"who looks after\", \"how much does Ben have\"."},
		func(ctx context.Context, _ none) (Team, error) { return c.mates(ctx) })
	op.Add(c.R, op.Op{Name: "handOver", Kind: op.Write, Rare: true, Title: words.T{De: "Kunden übergeben", En: "Handed over customers"}, Does: words.T{De: "Kunden übergeben", En: "Hand over customers"},
		About: "Gives one company, or all customers of a colleague or of nobody, to somebody else: while a colleague is away (until, or away when nobody knows how long) or for good, then also to several who share them. What waits on the desk for these customers, open promises and meetings go along. Say afterwards how many went to whom and when they come back."},
		c.handOver, op.May(c.mayHandOver))
	op.Add(c.R, op.Op{Name: "getSplit", Kind: op.Read, Rare: true, Title: words.T{De: "Aufteilung ansehen", En: "See how to share"},
		About: "Who best takes over the customers of a colleague who leaves for good, or those nobody looks after: each goes to whoever was in touch with them most in the last year, the rest to whoever has the fewest. Only a look: handOver does it."},
		func(ctx context.Context, in splitIn) (Split, error) {
			return c.split(ctx, ofWhom(in.From), subs(in.Among))
		})
	op.Add(c.R, op.Op{Name: "endHandover", Kind: op.Write, Rare: true, Title: words.T{De: "Kunden zurückgegeben", En: "Gave customers back"}, Does: words.T{De: "Kunden zurückgeben", En: "Give customers back"},
		About: "A colleague is back, or a handover is not needed: ends it now, and everything that went along goes back. Its number is in getTeam."},
		func(ctx context.Context, in one) (Handover, error) {
			h, err := store.One[Handover](ctx, c.DB, handoverCols+`WHERE h.id=? AND h.state<>'over'`, in.ID)
			if errors.Is(err, store.ErrNone) {
				return h, fault.Missing("Diese Übergabe", "This handover")
			}
			if err != nil {
				return h, err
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
	h.FromName, h.ToName = c.somebody(ctx, h.From), c.takers(ctx, h)
	return h
}

// takers are the names of all who take over.
func (c *CRM) takers(ctx context.Context, h Handover) string {
	if len(h.Among) == 0 {
		return c.somebody(ctx, h.To)
	}
	var names []string
	for _, s := range h.Among {
		names = append(names, or(c.somebody(ctx, s), "?"))
	}
	return listed(names, said(ctx, " und ", " and "))
}

// passes says for the log from whom to whom.
func (c *CRM) passes(ctx context.Context, h Handover) string {
	from := said(ctx, "Ohne jemanden", "Without anyone")
	if h.From != "" {
		from = or(c.somebody(ctx, h.From), "?")
	}
	return from + " → " + or(c.takers(ctx, h), "?")
}

// listed is one, two and three.
func listed(names []string, and string) string {
	if n := len(names) - 1; n > 0 {
		return strings.Join(names[:n], ", ") + and + names[n]
	}
	return strings.Join(names, "")
}

// ofWhom is the owner somebody means: nobody's have none.
func ofWhom(w op.Whose) string {
	if w == op.Nobody {
		return ""
	}
	return string(w)
}

func subs(ms []op.Mate) []string {
	var out []string
	for _, m := range ms {
		if !slices.Contains(out, string(m)) {
			out = append(out, string(m))
		}
	}
	return out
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

// ownerFixed marks who looks after a company as said by a person.
const ownerFixed = `fixed=(SELECT json_group_array(value) FROM (SELECT value FROM json_each(fixed) UNION SELECT 'owner'))`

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
			out.People = append(out.People, Mate{Sub: h.Sub, Name: or(c.somebody(ctx, h.Sub), said(ctx, "Jemand, der nicht mehr da ist", "Someone who has left")), Customers: h.N, Gone: true})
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
	h := Handover{From: ofWhom(in.From), To: string(in.To), Among: subs(in.Among), CompanyID: in.CompanyID, Start: string(in.Start), Until: string(in.Until), Away: in.Away || in.Until != ""}
	if h.CompanyID != 0 {
		x, err := c.company(ctx, h.CompanyID)
		if err != nil {
			return h, err
		}
		h.From, h.Company = x.Owner, x.Name
	} else if in.From == "" {
		return h, fault.Bad("Wessen Kunden sollen weitergehen? | | Nenn den Menschen, oder eine einzelne Firma.", "Whose customers should move? | | Name the person, or a single company.")
	}
	switch several := h.To == "" && len(h.Among) != 1; {
	case several && (h.Away || h.CompanyID != 0):
		return h, fault.Bad("Wer übernimmt? | Aufteilen kann ich nur alle Kunden von jemandem, und nur für immer. | Nenn einen Menschen.", "Who takes over? | I can only share all customers of somebody, and only for good. | Name one person.")
	case several && len(h.Among) == 0:
		s, err := c.split(ctx, h.From, nil)
		if err != nil {
			return h, err
		}
		for _, x := range s.Shares {
			h.Among = append(h.Among, x.To)
		}
	}
	if len(h.Among) == 1 {
		h.To = h.Among[0]
	}
	if h.To != "" {
		h.Among = nil
	}
	if h.From == "" && h.Away {
		return h, fault.Bad("Um diese Firmen kümmert sich niemand, also können sie auch zu niemandem zurück. | | Gib sie für immer weiter.", "Nobody looks after these companies, so they cannot go back to anyone. | | Hand them over for good.")
	}
	today := c.day(0)
	h.Start = max(h.Start, today)
	if h.Until != "" && h.Until < h.Start {
		return h, fault.Bad("Diese Tage passen nicht zusammen. | Der letzte Tag liegt vor dem ersten. | Nenn beide, zum Beispiel vom 5. bis zum 16. Januar.", "These days do not fit. | The last one lies before the first. | Name both, such as from January 5 to 16.")
	}
	for _, sub := range append(slices.Clone(h.Among), h.To) {
		if sub == "" {
			continue
		}
		to, err := c.Auth.Active(ctx, sub)
		if err != nil {
			return h, err
		}
		if h.From == sub {
			return h, fault.Bad(to.Name+" kümmert sich schon darum. | | Nimm jemand anderen.", to.Name+" already looks after them. | | Choose someone else.")
		}
		if n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM handover WHERE from_sub=? AND company_id IS NULL AND state<>'over' AND away AND start<=? AND (until='' OR until>=?)`, sub, or(h.Until, h.Start), h.Start); err != nil || n > 0 {
			return h, errors.Join(err, fault.New(409, "away-too", to.Name+" ist in dieser Zeit selbst nicht da. | Jemand vertritt "+to.Name+" dann schon. | Nimm jemand anderen.", to.Name+" is away then too. | Someone is already covering for them. | Choose someone else."))
		}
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
			store.Note(ctx, ref("company", h.CompanyID), h.Company+": "+c.takers(ctx, h))
		} else {
			store.Note(ctx, "", c.passes(ctx, h))
		}
		row := store.Set{"from_sub": h.From, "to_sub": h.To, "among": js(append([]string{}, h.Among...)), "start": h.Start, "until": h.Until, "away": h.Away, "state": h.State, "by_sub": me(ctx), "at": store.Now()}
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

// split shares somebody's customers, or nobody's. Knowing a customer counts for more than having room.
func (c *CRM) split(ctx context.Context, from string, among []string) (Split, error) {
	out := Split{Shares: []Portion{}}
	people, err := c.Auth.People(ctx)
	if err != nil {
		return out, err
	}
	var can []*Portion
	busy := false
	for _, p := range people {
		if p.Sub == from || len(among) > 0 && !slices.Contains(among, p.Sub) {
			continue
		}
		if _, away := c.standIn(ctx, p.Sub); away && len(among) == 0 {
			continue
		}
		s := &Portion{To: p.Sub, ToName: p.Name, Names: []string{}}
		if s.Has, err = store.One[int](ctx, c.DB, `SELECT count(*) FROM company WHERE owner=?`, p.Sub); err != nil {
			return out, err
		}
		busy = busy || s.Has > 0
		can = append(can, s)
	}
	type firm struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	xs, err := store.All[firm](ctx, c.DB, `SELECT id, name FROM company WHERE owner=? ORDER BY id`, from)
	if err != nil || len(can) == 0 {
		return out, err
	}
	type hand struct {
		ID  int64  `json:"id"`
		Sub string `json:"sub"`
	}
	hands, err := store.All[hand](ctx, c.DB, `SELECT m.company_id AS id, m.by_sub AS sub FROM moment m JOIN company c ON c.id=m.company_id WHERE c.owner=? AND m.by_sub<>'' AND m.dir<>'none' AND m.state<>'off' AND m.thread NOT LIKE 'many:%' AND m.at>=? GROUP BY m.company_id, m.by_sub ORDER BY count(*) DESC, max(m.at) DESC`, from, ago(365))
	if err != nil {
		return out, err
	}
	knows := map[int64]*Portion{}
	for _, h := range hands {
		if i := slices.IndexFunc(can, func(s *Portion) bool { return s.To == h.Sub }); i >= 0 && knows[h.ID] == nil {
			knows[h.ID] = can[i]
		}
	}
	give := func(s *Portion, x firm) {
		if s.Customers, s.ids = s.Customers+1, append(s.ids, x.ID); len(s.Names) < 5 {
			s.Names = append(s.Names, x.Name)
		}
	}
	for _, x := range xs {
		if s := knows[x.ID]; s != nil {
			s.Known++
			give(s, x)
		}
	}
	for _, x := range xs {
		if knows[x.ID] != nil {
			continue
		}
		var least *Portion
		for _, s := range can { // who looks after none so far does something else here, unless they were named
			if (len(among) > 0 || !busy || s.Has > 0) && (least == nil || s.Has+s.Customers < least.Has+least.Customers) {
				least = s
			}
		}
		give(least, x)
	}
	slices.SortStableFunc(can, func(a, b *Portion) int { return b.Customers - a.Customers })
	for _, s := range can {
		if s.Customers > 0 {
			out.Customers, out.Shares = out.Customers+s.Customers, append(out.Shares, *s)
		}
	}
	return out, nil
}

// handedSteps picks the prepared steps about companies that are part of a handover (?1).
const handedSteps = `(ref IN (SELECT ref FROM handed WHERE handover_id=?1 AND ref LIKE 'company/%') OR ref IN (SELECT 'moment/'||m.id FROM moment m WHERE 'company/'||m.company_id IN (SELECT ref FROM handed WHERE handover_id=?1)))`

// giveTo moves the customers and what is open with them. How was it is asked of the one who was there.
func (c *CRM) giveTo(ctx context.Context, h *Handover) error {
	if len(h.Among) == 0 {
		if err := c.giveSome(ctx, h, h.To, `? IN (0,id)`, h.CompanyID); err != nil {
			return err
		}
	} else {
		s, err := c.split(ctx, h.From, h.Among)
		if err != nil {
			return err
		}
		for _, x := range s.Shares {
			if err := c.giveSome(ctx, h, x.To, `id IN (`+those(x.ids)+`)`); err != nil {
				return err
			}
		}
		h.Shares = s.Shares
	}
	if !h.Away { // for good is over at once: nothing comes back
		h.State = "over"
	}
	return c.DB.Update(ctx, "handover", h.ID, store.Set{"state": h.State})
}

func (c *CRM) giveSome(ctx context.Context, h *Handover, to, which string, args ...any) error {
	end := "9"
	if h.Until != "" {
		end = store.Time(store.Parse(h.Until).AddDate(0, 0, 1))
	}
	run := func(q string, args ...any) (n int64, err error) {
		_, n, err = c.DB.Exec(ctx, q, args...)
		return n, err
	}
	n, err := run(`INSERT INTO handed (handover_id,ref) SELECT ?,'company/'||id FROM company WHERE owner=? AND `+which, append([]any{h.ID, h.From}, args...)...)
	if err != nil {
		return err
	}
	h.Customers += int(n)
	const mine = `owner=?2 AND 'company/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`
	const among = `company_id IN (SELECT id FROM company WHERE ` + mine + `)`
	// Whoever a person names stays: mail read later does not change it.
	const fix = ownerFixed
	// The companies go last: by them the rest is found, also when several share them.
	for _, q := range []string{
		`INSERT INTO handed (handover_id,ref) SELECT ?1,'promise/'||id FROM promise WHERE state='open' AND ours AND owner=?2 AND ` + among,
		`INSERT INTO handed (handover_id,ref) SELECT ?1,'moment/'||id FROM moment WHERE kind='meeting' AND state='here' AND by_sub=?2 AND at>?4 AND at<?5 AND ` + among,
		`UPDATE promise SET owner=?3 WHERE owner=?2 AND 'promise/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
		`UPDATE moment SET by_sub=?3 WHERE by_sub=?2 AND 'moment/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
	} {
		if _, err := run(q, h.ID, h.From, to, store.Now(), end); err != nil {
			return err
		}
	}
	steps, err := run(`UPDATE proposal SET for_sub=?3 WHERE state IN ('open','later','timed','failed') AND for_sub IN ('',?2) AND kind NOT IN (?4,?5) AND (ref IN (SELECT 'company/'||id FROM company WHERE `+mine+`) OR ref IN (SELECT 'moment/'||id FROM moment WHERE `+among+`))`, h.ID, h.From, to, stepAfter, stepEvening)
	if err != nil {
		return err
	}
	h.Steps += int(steps)
	if h.Away { // their evening shows a day somebody else has now
		if _, err := run(`UPDATE proposal SET state='gone', decided_at=? WHERE state IN ('open','later') AND kind=? AND for_sub=?`, store.Now(), stepTomorrow, h.From); err != nil {
			return err
		}
	}
	_, err = run(`UPDATE company SET owner=?3, `+fix+` WHERE `+mine, h.ID, h.From, to)
	return err
}

// giveBack ends a handover: what went along and is still with the stand-in goes back, and so does what
// was prepared for these customers meanwhile. Nothing goes back to someone who is gone.
func (c *CRM) giveBack(ctx context.Context, h Handover) error {
	if h.State == "planned" {
		return c.DB.Delete(ctx, "handover", h.ID)
	}
	store.Note(ctx, "", c.passes(ctx, Handover{From: h.To, To: h.From}))
	if _, err := c.Auth.Active(ctx, h.From); err == nil && h.Away {
		with := h.To // where they are now: whoever stands in may be away in turn
		if o, ok := c.standIn(ctx, h.To); ok {
			with = o.To
		}
		for _, q := range []string{
			`UPDATE proposal SET for_sub=?2 WHERE state IN ('open','later','failed') AND for_sub IN (?3,?5) AND kind NOT IN ('after','evening') AND ?4<>'' AND ` + handedSteps,
			`UPDATE promise SET owner=?2 WHERE state='open' AND owner IN (?3,?5) AND ?4<>'' AND 'promise/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
			`UPDATE moment SET by_sub=?2 WHERE by_sub IN (?3,?5) AND at>?4 AND 'moment/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
			`UPDATE company SET owner=?2 WHERE owner IN (?3,?5) AND ?4<>'' AND 'company/'||id IN (SELECT ref FROM handed WHERE handover_id=?1)`,
		} {
			if _, _, err := c.DB.Exec(ctx, q, h.ID, h.From, h.To, store.Now(), with); err != nil {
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
			store.Note(ctx, "", c.passes(ctx, h))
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
		asked := func(ctx context.Context) bool {
			n, err := store.One[int](ctx, c.DB, `SELECT count(*) FROM proposal WHERE ref=? AND (state IN ('open','later','timed','failed') OR decided_at>?)`, at, ago(30))
			return err != nil || n > 0
		}
		if asked(ctx) {
			continue
		}
		p, ok, err := c.successor(ctx, sub, people)
		if err != nil || !ok {
			return err
		}
		p.Ref = at
		if err := c.DB.Do(act(ctx, "prepare", "Übergabe vorbereitet", "Prepared a handover"), func(ctx context.Context, _ *store.Tx) error {
			if asked(ctx) { // meanwhile, by the clock or by a colleague who has just left
				return nil
			}
			_, err := c.Desk.Propose(ctx, p)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// successor recommends who takes over from somebody who is gone, in one card with one yes.
func (c *CRM) successor(ctx context.Context, gone string, people []who.Person) (desk.Proposal, bool, error) {
	s, err := c.split(ctx, gone, nil)
	if err != nil || len(s.Shares) == 0 {
		return desk.Proposal{}, false, err
	}
	in := handIn{From: op.Whose(gone)}
	var de, en []string
	for _, x := range s.Shares {
		in.Among = append(in.Among, op.Mate(x.To))
		known := words.T{}
		if x.Known > 0 {
			known = words.T{De: ", " + itoa(x.Known) + " davon schon in Kontakt", En: ", in touch with " + itoa(x.Known) + " of them already"}
		}
		name, _, _ := strings.Cut(x.ToName, " ")
		de, en = append(de, name+" ("+itoa(x.Customers)+known.De+")"), append(en, name+" ("+itoa(x.Customers)+known.En+")")
	}
	why := words.T{De: "Am besten teilen sie sich auf: ", En: "They are best shared: "}
	if len(s.Shares) == 1 {
		in.To, in.Among = in.Among[0], nil
		why = words.T{De: "Am besten passt es zu ", En: "It suits best: "}
	}
	why = words.T{De: why.De + listed(de, " und ") + ".", En: why.En + listed(en, " and ") + "."}
	admin := ""
	for _, p := range people {
		if _, away := c.standIn(ctx, p.Sub); p.Admin && !away {
			admin = p.Sub
			break
		}
	}
	name := or(c.somebody(ctx, gone), "?")
	raw, _ := json.Marshal(in)
	return desk.Proposal{Op: "handOver", Kind: "handOver", Input: raw, For: admin, Rank: 5,
		Title: words.T{De: "Wer übernimmt die Kunden von " + name + "?", En: "Who takes over the customers of " + name + "?"}.Both(),
		Why: words.T{De: "Das Konto ist gesperrt oder gelöscht, und " + few(s.Customers, "eine Firma hat", "Firmen haben") + " jetzt niemanden, der sich kümmert. ",
			En: "The account is locked or gone, and nobody looks after " + itoa(s.Customers) + " of your companies now. "}.Both() + why.Both(),
		Without: words.T{De: "Was dort ansteht, sieht jeder und fühlt sich niemand zuständig.", En: "Everyone sees what comes up there, and nobody feels responsible."}.Both()}, true, nil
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
