package crm

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// What sort of moment it was.
type Kind string

const (
	Mail    Kind = "mail"
	Call    Kind = "call"
	Meeting Kind = "meeting"
	Note    Kind = "note"
	Message Kind = "message" // a chat or social network
	Letter  Kind = "letter"
	Asked   Kind = "enquiry" // left on our website
)

// Heads is who a mail is from and to.
type Heads struct {
	From mail.Who   `json:"from"`
	To   []mail.Who `json:"to"`
	Cc   []mail.Who `json:"cc,omitempty"`
}

// Attached is a file that came along.
type Attached struct {
	ID   int64  `json:"id,omitempty" jsonschema:"to open it; 0: only its name is kept"`
	Name string `json:"name"`
	Mime string `json:"mime"`
	// Both only where one moment is looked at in full.
	Words  string `json:"words,omitempty" jsonschema:"what stands in it"`
	Unread string `json:"unread,omitempty" jsonschema:"why nobody here knows what stands in it. locked: it wants a password. broken: it is damaged. big: too big to read. strange: a format nobody reads. blind: a picture nobody could look at. many: too many files came at once"`
}

// Back is what became of a mail of ours that did not arrive.
type Back struct {
	To  []string `json:"to" jsonschema:"the addresses it did not reach"`
	Why string   `json:"why" jsonschema:"gone: there is no such address. full: the mailbox is full. refused: their mail server did not take it"`
}

// Moment is one thing that was said or happened.
type Moment struct {
	ID        int64      `json:"id"`
	CompanyID int64      `json:"companyId" db:"company_id"`
	Company   string     `json:"company"`
	Kind      Kind       `json:"kind"`
	Dir       string     `json:"dir" jsonschema:"them: from them to us. us: from us to them. both: a talk. none: a note of ours"`
	At        string     `json:"at"`
	EndAt     string     `json:"endAt,omitempty" db:"end_at"`
	Title     string     `json:"title,omitempty"`
	Gist      string     `json:"gist,omitempty" jsonschema:"what it comes down to"`
	Text      string     `json:"text,omitempty"`
	Foot      string     `json:"foot,omitempty" jsonschema:"what stands below their mail"`
	Place     string     `json:"place,omitempty"`
	Heads     Heads      `json:"heads" db:"heads,json"`
	Files     []Attached `json:"files" db:"files,json"`
	State     string     `json:"state" jsonschema:"here. leaving: goes out in a few seconds. sent. off: called off"`
	Back      *Back      `json:"back,omitempty" db:"back,json" jsonschema:"a mail of ours that did not arrive: nobody there has read it"`
	Read      bool       `json:"read" jsonschema:"the AI has read it"`
	By        string     `json:"by,omitempty" db:"by_sub" jsonschema:"the colleague it was with"`
	EnquiryID int64      `json:"enquiryId,omitempty" db:"enquiry_id" jsonschema:"the enquiry of the website it came from"`
	Booked    bool       `json:"booked,omitempty" jsonschema:"the customer picked this time through a link"`
	Many      int64      `json:"many,omitempty" jsonschema:"the message to many (getMany) this mail was part of"`
	// Only in the answer to a change.
	Understood []Learnt `json:"understood,omitempty" db:"-" jsonschema:"only in getMoment: what was read out of it"`
	Note       string   `json:"note,omitempty" db:"-" jsonschema:"what comes of the change: a mail that waits for a yes, or another meeting at the same time. Tell the person"`
	Source     string   `json:"-" db:"source"`
	Thread     string   `json:"-" db:"thread"`
	MailboxID  *int64   `json:"-" db:"mailbox_id"`
	Words      []Words  `json:"-" db:"-"` // what stands in its files, once they were opened
}

const momentCols = `SELECT m.id, coalesce(m.company_id,0) AS company_id, coalesce(c.name,'') AS company, m.kind, m.dir, m.at, m.end_at, m.title, m.gist, m.text, m.foot, m.place, m.heads, m.files, m.state, m.back, m.by_sub, (m.text='' AND m.files NOT LIKE '%"id":%' OR m.id IN (SELECT moment_id FROM x_read)) AS read,
  CASE WHEN m.source LIKE 'ask:%' THEN CAST(substr(m.source,5) AS INTEGER) ELSE 0 END AS enquiry_id, m.id IN (SELECT moment_id FROM x_booked) AS booked, CASE WHEN m.thread LIKE 'many:%' THEN CAST(substr(m.thread,6) AS INTEGER) ELSE 0 END AS many, coalesce(m.source,'') AS source, m.thread, m.mailbox_id FROM moment m LEFT JOIN company c ON c.id=m.company_id `

// Moments is a stretch of them.
type Moments struct {
	Moments []Moment `json:"moments"`
}

func (c *CRM) moment(ctx context.Context, id int64) (Moment, error) {
	m, err := store.One[Moment](ctx, c.DB, momentCols+`WHERE m.id=?`, id)
	if errors.Is(err, store.ErrNone) {
		return m, fault.Missing("Diesen Eintrag", "This entry")
	}
	return m, err
}

// movedTo is when a meeting begins and ends once it begins at another time: it stays as long as it was.
func (m Moment) movedTo(start time.Time) store.Set {
	s := store.Set{"at": store.Time(start), "end_at": ""}
	if long := store.Parse(m.EndAt).Sub(store.Parse(m.At)); m.EndAt != "" && long > 0 {
		s["end_at"] = store.Time(start.Add(long))
	}
	return s
}

var endsFirst = fault.Bad("Wann hört es auf? | Das Ende liegt vor dem Anfang. | Nenn mir beide Zeiten noch einmal, oder nur den Anfang.", "When does it end? | The end lies before the beginning. | Give me both times once more, or only the beginning.")

func ago(days int) string { return store.Time(time.Now().AddDate(0, 0, -days)) }

type momentIn struct {
	CompanyID int64   `json:"companyId"`
	Kind      Kind    `json:"kind"`
	At        op.When `json:"at,omitempty" jsonschema:"when: a day, 2026-01-31, or a time, 2026-01-31 10:00, local; now when left out. In the future for a meeting to come"`
	EndAt     op.When `json:"endAt,omitempty" jsonschema:"when it ends, after at; left out: nobody said"`
	Title     string  `json:"title,omitempty" jsonschema:"what it was about, in a few words"`
	Text      string  `json:"text,omitempty" jsonschema:"what was said, as told, in full: facts, promises and the next step are read from it"`
	Place     string  `json:"place,omitempty"`
	PersonIDs []int64 `json:"personIds,omitempty" jsonschema:"who was there from their side"`
	Dir       string  `json:"dir,omitempty" jsonschema:"for a message or letter: them (from them) or us (from us)"`
	FileIDs   []int64 `json:"fileIds,omitempty" jsonschema:"files that go with it"`
}

func (c *CRM) attached(ctx context.Context, ids []int64) ([]Attached, error) {
	out := []Attached{}
	for _, id := range ids {
		f, err := c.File(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, Attached{ID: f.ID, Name: f.Name, Mime: f.Mime})
	}
	return out, nil
}

func (c *CRM) with(ctx context.Context, moment int64, people []int64) error {
	for _, p := range people {
		if _, _, err := c.DB.Exec(ctx, `INSERT OR IGNORE INTO moment_person (moment_id, person_id) VALUES (?,?)`, moment, p); err != nil {
			return err
		}
	}
	return nil
}

// mentioned finds the people of a company whose name stands in a text.
func (c *CRM) mentioned(ctx context.Context, company int64, text string) (out []int64, err error) {
	people, err := c.peopleOf(ctx, company)
	if err != nil {
		return nil, err
	}
	words := map[string]bool{}
	for _, w := range signs.Split(strings.ToLower(text), -1) {
		words[w] = true
	}
	for _, p := range people {
		names := signs.Split(strings.ToLower(p.Name), -1)
		if last := names[len(names)-1]; len(last) > 2 && words[last] || len(names) > 1 && len(names[0]) > 2 && words[names[0]] {
			out = append(out, p.ID)
		}
	}
	if len(out) > 1 { // Rolf and Timo Harms: a first name that is there decides
		var by []int64
		for _, p := range people {
			if contains(out, p.ID) && words[signs.Split(strings.ToLower(p.Name), -1)[0]] {
				by = append(by, p.ID)
			}
		}
		if len(by) > 0 {
			out = by
		}
	}
	return out, nil
}

func (c *CRM) moments() {
	op.Add(c.R, op.Op{Name: "addMoment", Kind: op.Write, Said: []string{"place"}, Retold: []string{"text"}, Brief: briefOneMoment, Title: words.T{De: "Festgehalten", En: "Noted"}, Does: words.T{De: "Festhalten, was war", En: "Note what happened"},
		About: "Keeps something that happened with a company: a call, a meeting (also one to come), a note, a message or a letter. Give the whole story in text as the person told it. A mail or chat somebody pastes or forwards is a note, with its day in at and who wrote it in text. Facts, promises and the next step are then read from it by themselves, a few seconds later (getUnderstood): do not add those again."},
		func(ctx context.Context, in momentIn) (Moment, error) {
			x, err := c.company(ctx, in.CompanyID)
			if err != nil {
				return Moment{}, err
			}
			at := time.Now()
			if in.At != "" {
				at = store.Parse(string(in.At))
			}
			if in.Kind == Mail || in.Kind == Asked { // real ones come in by themselves; this is one that somebody passed on
				in.Kind = Note
			}
			dir := map[Kind]string{Call: "both", Meeting: "both", Note: "none", Message: "them", Letter: "us"}[in.Kind]
			if in.Dir == "us" || in.Dir == "them" {
				dir = in.Dir
			}
			end := store.Parse(string(in.EndAt))
			if !end.IsZero() && end.Before(at) {
				return Moment{}, endsFirst
			}
			files, err := c.attached(ctx, in.FileIDs)
			if err != nil {
				return Moment{}, err
			}
			var id int64
			err = c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
				var err error
				s := store.Set{"company_id": x.ID, "kind": string(in.Kind), "dir": dir, "at": store.Time(at), "title": strings.TrimSpace(in.Title), "text": strings.TrimSpace(in.Text), "place": in.Place, "files": js(files), "by_sub": who.From(ctx).Sub}
				if !end.IsZero() {
					s["end_at"] = store.Time(end)
				}
				if id, err = c.DB.Insert(ctx, "moment", s); err != nil {
					return err
				}
				store.Note(ctx, ref("company", x.ID), x.Name)
				if len(in.PersonIDs) == 0 {
					if in.PersonIDs, err = c.mentioned(ctx, x.ID, in.Title+" "+in.Text); err != nil {
						return err
					}
				}
				return c.with(ctx, id, in.PersonIDs)
			})
			if err != nil {
				return Moment{}, err
			}
			if !at.After(time.Now()) && (strings.TrimSpace(in.Text) != "" || len(files) > 0) {
				c.now(ctx, x.ID)
			}
			if in.Kind == Meeting && at.After(time.Now()) && at.Before(time.Now().Add(soonest)) { // soon: it is prepared now, not with the next look at the clock
				if err := c.Jobs.Add(ctx, "brief", ref("moment", id), one{id}, time.Time{}); err != nil {
					return Moment{}, err
				}
			}
			m, err := c.moment(ctx, id)
			m.Note = c.clash(ctx, m)
			return m, err
		})
	type momentID struct {
		ID int64 `json:"id" jsonschema:"the moment's number"`
	}
	op.Add(c.R, op.Op{Name: "getMoment", Kind: op.Read, Brief: briefOneMoment, Title: words.T{De: "Eintrag ansehen", En: "See an entry"},
		About: "One mail, call, meeting or note in full, with what stands in the files that came with it."},
		func(ctx context.Context, in momentID) (Moment, error) {
			m, err := c.moment(ctx, in.ID)
			if err != nil {
				return m, err
			}
			ms := []Moment{m}
			if ms[0].Understood, err = c.understood(ctx, m.ID); err != nil {
				return m, err
			}
			err = c.filled(ctx, ms, wordsAsked)
			return ms[0], err
		})
	type update struct {
		ID    int64    `json:"id"`
		At    *op.When `json:"at,omitempty"`
		EndAt *op.When `json:"endAt,omitempty" jsonschema:"left out: it stays as long as it was"`
		Title *string  `json:"title,omitempty"`
		Text  *string  `json:"text,omitempty"`
		Place *string  `json:"place,omitempty"`
	}
	op.Add(c.R, op.Op{Name: "updateMoment", Kind: op.Write, Brief: briefOneMoment, Title: words.T{De: "Eintrag geändert", En: "Changed an entry"}, Does: words.T{De: "Eintrag ändern", En: "Change an entry"},
		About: "Changes a call, a meeting or a note: completes what was said, puts right when and where it was. A meeting that is still to come moves with changeAppointment. Mails stay as they were written."},
		func(ctx context.Context, in update) (Moment, error) {
			m, err := c.moment(ctx, in.ID)
			if err != nil {
				return m, err
			}
			if m.Kind == Mail || m.Kind == Asked {
				return m, fault.New(409, "mail-stays", "Eine Mail bleibt, wie sie geschrieben wurde. | | Halt eine Notiz dazu fest, oder nimm sie ganz heraus.", "An email stays as it was written. | | Add a note about it, or take it out.")
			}
			if (in.At != nil || in.EndAt != nil) && m.Kind == Meeting && m.At > store.Now() {
				return m, fault.New(409, "to-come", "Dieser Termin steht noch bevor. | Von einer Änderung hier würde bei "+m.Company+" niemand etwas hören. | Verschieb ihn so, dass sie es erfahren.",
					"This meeting is still to come. | Nobody at "+m.Company+" would hear of a change made here. | Move it in a way that tells them.").Then("changeAppointment")
			}
			s := store.Set{}
			at, end := store.Parse(m.At), store.Parse(m.EndAt)
			for i, v := range []*op.When{in.At, in.EndAt} {
				if v == nil {
					continue
				}
				t := store.Parse(string(*v))
				if t.IsZero() {
					return m, fault.Bad("Wann ist das? | Ich habe den Tag nicht verstanden. | Nenn einen Tag und eine Uhrzeit.", "When is that? | I did not understand the day. | Give me a day and a time.")
				}
				if i == 0 {
					at, s = t, m.movedTo(t)
				} else {
					end, s["end_at"] = t, store.Time(t)
				}
			}
			if in.EndAt != nil && end.Before(at) {
				return m, endsFirst
			}
			put(s, "title", text(in.Title))
			put(s, "text", text(in.Text))
			put(s, "place", text(in.Place))
			if len(s) > 0 {
				store.Note(ctx, ref("company", m.CompanyID), m.Company)
				if err := c.DB.Update(ctx, "moment", m.ID, s); err != nil {
					return m, err
				}
			}
			if in.Text != nil && *in.Text != m.Text {
				if _, _, err := c.DB.Exec(ctx, `DELETE FROM x_read WHERE moment_id=?`, m.ID); err != nil {
					return m, err
				}
				c.now(ctx, m.CompanyID)
			}
			return c.moment(ctx, m.ID)
		})
	type list struct {
		CompanyID int64   `json:"companyId,omitempty"`
		Before    op.When `json:"before,omitempty" jsonschema:"only what was before this day or time, to see older ones"`
		Q         string  `json:"text,omitempty" also:"q" jsonschema:"words to look for in everything that was said, with all companies or one"`
		Limit     int     `json:"limit,omitempty" jsonschema:"30 when left out"`
	}
	op.Add(c.R, op.Op{Name: "listMoments", Kind: op.Read, Brief: briefMoments, Title: words.T{De: "Gesagtes durchsuchen", En: "Look through what was said"},
		About: "Mails, calls, meetings and notes, newest first: of one company, or those in which words appear, also in the files that came with them. For questions like who asked about delivery times. With text what stands around the words comes along, and the file it stands in."},
		func(ctx context.Context, in list) (Moments, error) {
			if in.Limit <= 0 || in.Limit > 200 {
				in.Limit = 30
			}
			if in.Before == "" {
				in.Before = op.When(store.Now())
			}
			where, args := `WHERE m.state<>'off' AND m.at<? AND (?=0 OR m.company_id=?)`, []any{in.Before.Begins(c.Config.Zone), in.CompanyID, in.CompanyID}
			for _, w := range strings.Fields(in.Q) {
				if len([]rune(w)) < 3 {
					where += ` AND (m.title LIKE '%'||?||'%' OR m.text LIKE '%'||?||'%')`
					args = append(args, w, w)
					continue
				}
				where += ` AND m.id IN (SELECT rowid FROM x_find WHERE x_find MATCH ?)`
				args = append(args, `"`+strings.ReplaceAll(w, `"`, `""`)+`"`)
			}
			ms, err := store.All[Moment](ctx, c.DB, momentCols+where+` ORDER BY m.at DESC, m.id DESC LIMIT ?`, append(args, in.Limit)...)
			if err == nil && in.Q != "" {
				err = c.knownFiles(ctx, ms)
			}
			for i := range ms {
				ms[i].Text, ms[i].Foot = ms[i].where(strings.Fields(in.Q)), ""
			}
			return Moments{ms}, err
		})
}

// around is the part of a text where a word stands; nothing without words.
func around(s string, words []string) string {
	if len(words) == 0 {
		return ""
	}
	low := strings.ToLower(s)
	for _, w := range words {
		if i := strings.Index(low, strings.ToLower(w)); i >= 0 && len(low) == len(s) {
			from, to := max(0, i-120), min(len(s), i+len(w)+180)
			for from > 0 && s[from]&0xC0 == 0x80 {
				from--
			}
			for to < len(s) && s[to]&0xC0 == 0x80 {
				to++
			}
			return strings.Join(strings.Fields(s[from:to]), " ")
		}
	}
	return cut(strings.Join(strings.Fields(s), " "), 200)
}

func contains[T comparable](s []T, v T) bool { return slices.Contains(s, v) }
