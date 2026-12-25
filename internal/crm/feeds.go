package crm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/eigen-hq/eigen-kit/auth"
	"github.com/eigen-hq/eigen-kit/fault"
	"github.com/eigen-hq/eigen-kit/ical"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// The calendar somebody keeps elsewhere. Google, Outlook, Apple and nearly every other one gives it out at a
// secret address (iCalendar), and it is read there again and again. Two things come of it: nobody books a
// time that is taken, and a meeting with somebody we know is prepared like one of our own. Of everything
// else only the times are kept.

// Feed is one of them, as its person sees it. The address is never shown again: it opens the calendar like a password.
type Feed struct {
	ID    int64  `json:"id"`
	Name  string `json:"name" jsonschema:"what the calendar calls itself"`
	Host  string `json:"host" jsonschema:"where it is kept"`
	Read  string `json:"readAt" db:"read_at" jsonschema:"when it was last read"`
	Tried string `json:"triedAt" db:"tried_at"`
	Ahead int    `json:"ahead" jsonschema:"meetings with customers to come that were taken over from it"`
	Fault string `json:"fault,omitempty" jsonschema:"why it cannot be read right now; until it can, its times as they were last known are kept free"`
}

const (
	feedCols = `SELECT id, name, host, read_at, tried_at, fault, (SELECT count(*) FROM x_fed d JOIN moment m ON m.id=d.moment_id WHERE d.feed_id=x_feed.id AND m.state='here' AND m.at>strftime('%Y-%m-%dT%H:%M:%fZ','now')) AS ahead FROM x_feed `
	// feedShut: for a day nobody got in. A calendar that is only away for an hour is no news.
	feedShut = `fault<>'' AND read_at<strftime('%Y-%m-%dT%H:%M:%fZ','now','-1 day')`

	feedDays = 95       // days ahead that are read: a page takes bookings for up to 90
	feedNear = 21       // days ahead for which meetings with customers come over
	feedMost = 20 << 20 // bytes
	feedsAll = 10       // calendars of one person
	feedPace = 15 * time.Minute
)

func (c *CRM) feedsOf(ctx context.Context, sub string) ([]Feed, error) {
	return store.All[Feed](ctx, c.DB, feedCols+`WHERE sub=? ORDER BY id`, sub)
}

func (c *CRM) feeds() {
	if c.calendar == nil {
		c.calendar = func(ctx context.Context, address string) ([]byte, error) {
			data, _, err := site.Fetch(ctx, address, feedMost)
			return data, err
		}
		if c.Demo {
			c.calendar = demoCalendar
		}
	}
	op.Add(c.R, op.Op{Name: "connectCalendar", Kind: op.Write, Rare: true, Counter: "disconnectCalendar", Closed: "the address opens the calendar like a password, so the person pastes it themselves, in the settings under Calendar",
		Title: words.T{De: "Kalender verbunden", En: "Connected a calendar"}, Does: words.T{De: "Kalender verbinden", En: "Connect a calendar"},
		About: "Connects a calendar this person keeps at Google, Outlook, Apple or elsewhere, by its secret address (iCalendar). Its times are no longer offered on their booking page, and meetings with customers in it are prepared."},
		func(ctx context.Context, in struct {
			Address string `json:"address" jsonschema:"the secret address, https:// or webcal://, most often ending in .ics"`
		}) (Feed, error) {
			return c.addFeed(ctx, in.Address)
		})
	op.Add(c.R, op.Op{Name: "disconnectCalendar", Kind: op.Write, Rare: true, Lasting: words.T{De: "Die Adresse ist gelöscht. Mit ihr verbindest du den Kalender jederzeit neu.", En: "The address is deleted. With it you can connect the calendar again any time."}.Both(),
		Title: words.T{De: "Kalender getrennt", En: "Disconnected a calendar"}, Does: words.T{De: "Kalender trennen", En: "Disconnect a calendar"},
		About: "Stops reading one of this person's calendars from elsewhere (its number is in getMeetingLink under calendars). Meetings with customers that came from it stay."},
		func(ctx context.Context, in struct {
			ID int64 `json:"id"`
		}) (Done, error) {
			f, err := store.One[Feed](ctx, c.DB, feedCols+`WHERE id=? AND sub=?`, in.ID, me(ctx))
			if err != nil {
				return Done{}, fault.Missing("Diesen Kalender", "This calendar")
			}
			store.Note(ctx, "", who.From(ctx).Name) // others read the log: whose, not what it is called
			_, _, err = c.DB.Exec(ctx, `DELETE FROM x_feed WHERE id=?`, f.ID)
			c.DB.Tell("x_feed")
			return done, err
		})
	c.Jobs.Every("feeds", feedPace, func(ctx context.Context) error {
		ids, err := store.All[int64](ctx, c.DB, `SELECT f.id FROM x_feed f JOIN kit_person p ON p.sub=f.sub WHERE p.gone=0 AND f.tried_at<=? ORDER BY f.tried_at LIMIT 200`, store.Time(time.Now().Add(-feedPace+time.Minute)))
		for _, id := range ids {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			c.readFeed(ctx, id)
		}
		return err
	})
}

// addFeed reads a calendar right away: whoever pastes an address learns at once whether it is one.
func (c *CRM) addFeed(ctx context.Context, address string) (Feed, error) {
	address = strings.TrimSpace(address)
	if rest, ok := strings.CutPrefix(address, "webcal://"); ok {
		address = "https://" + rest
	}
	u, err := url.Parse(address)
	if err == nil && u.Scheme == "" {
		address = "https://" + address
		u, err = url.Parse(address)
	}
	if err != nil || !strings.Contains(u.Hostname(), ".") || u.Scheme != "https" && u.Scheme != "http" {
		return Feed{}, fault.Bad("Das ist keine Adresse eines Kalenders. | Sie beginnt mit https:// oder webcal:// und endet meist auf .ics. | Wo du sie findest, steht gleich darunter.", "That is not a calendar's address. | It starts with https:// or webcal:// and mostly ends in .ics. | Where to find it is described just below.")
	}
	if strings.EqualFold(u.Hostname(), host(c.Config.URL)) {
		return Feed{}, fault.Bad("Das ist die Adresse, unter der du deine Termine von hier siehst. | Die kenne ich ja schon. | Nimm die von dem Kalender, in dem deine übrigen Termine stehen.", "That is the address where you see your dates from here. | Those I know already. | Take the one of the calendar that holds your other dates.")
	}
	p := who.From(ctx)
	sum := sha256.Sum256([]byte(address))
	hash := hex.EncodeToString(sum[:])
	have, err := store.All[string](ctx, c.DB, `SELECT hash FROM x_feed WHERE sub=?`, p.Sub)
	if err != nil {
		return Feed{}, err
	}
	if len(have) >= feedsAll && !contains(have, hash) {
		return Feed{}, fault.Bad("Mehr als zehn Kalender schaue ich nicht durch. | | Trenn zuerst einen, den du nicht mehr brauchst.", "I do not go through more than ten calendars. | | Disconnect one you no longer need first.")
	}
	got, err := c.bring(ctx, address)
	if err != nil {
		return Feed{}, unread(err)
	}
	sealed, err := auth.Seal(c.Auth.Box(), address)
	if err != nil {
		return Feed{}, err
	}
	name := cut(or(got.Name, u.Hostname()), 80)
	store.Note(ctx, "", p.Name)
	if !contains(have, hash) {
		// The same calendar at a new address, as after somebody renewed it there: it takes the old one's place.
		if _, _, err := c.DB.Exec(ctx, `UPDATE x_feed SET hash=?1 WHERE id=(SELECT id FROM x_feed WHERE sub=?2 AND host=?3 AND name=?4 AND fault<>'' ORDER BY id LIMIT 1)`, hash, p.Sub, u.Hostname(), name); err != nil {
			return Feed{}, err
		}
	}
	if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_feed (sub,secret,hash,name,host,at,read_at,tried_at) VALUES (?1,?2,?3,?4,?5,?6,?6,?6) ON CONFLICT(sub,hash) DO UPDATE SET secret=?2, fault=''`, p.Sub, sealed, hash, name, u.Hostname(), store.Now()); err != nil {
		return Feed{}, err
	}
	id, err := store.One[int64](ctx, c.DB, `SELECT id FROM x_feed WHERE sub=? AND hash=?`, p.Sub, hash)
	if err == nil {
		err = c.keepFeed(ctx, id, p.Sub, got)
	}
	if err != nil {
		return Feed{}, err
	}
	return store.One[Feed](ctx, c.DB, feedCols+`WHERE id=?`, id)
}

// bring gets a calendar and lays out what is on from yesterday on.
func (c *CRM) bring(ctx context.Context, address string) (ical.Feed, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	data, err := c.calendar(ctx, address)
	if err != nil {
		return ical.Feed{}, err
	}
	return ical.Read(ctx, data, time.Now().AddDate(0, 0, -1), time.Now().AddDate(0, 0, feedDays), c.Config.Zone)
}

// unread says why a calendar cannot be read, and what to do about it.
func unread(err error) error {
	switch s := site.Status(err); {
	case errors.Is(err, site.ErrPage), errors.Is(err, ical.ErrNone):
		return fault.New(422, "no-calendar", "Dort steht eine Webseite, kein Kalender. | Das ist wohl die Adresse, unter der du selbst deinen Kalender ansiehst. Ich brauche die geheime, die meist auf .ics endet. | Wo du sie findest, steht gleich darunter.", "There is a web page there, not a calendar. | That is probably the address where you look at your calendar yourself. I need the secret one, which mostly ends in .ics. | Where to find it is described just below.").With(err)
	case errors.Is(err, site.ErrBig):
		return fault.New(422, "calendar-big", "Dieser Kalender ist zu groß für mich. | Er hat mehr als 20 MB. | Leg für die Arbeit einen eigenen Kalender an und verbinde den.", "This calendar is too big for me. | It has more than 20 MB. | Set up a calendar of its own for work and connect that one.").With(err)
	case s == 401 || s == 403 || s == 404 || s == 410:
		return fault.New(422, "calendar-shut", "Unter dieser Adresse gibt es keinen Kalender, oder ich darf nicht hinein. | Vielleicht fehlt beim Kopieren ein Stück, oder die Adresse wurde inzwischen erneuert. | Kopier sie dort noch einmal ganz.", "There is no calendar at this address, or I may not see it. | Perhaps a piece was lost when you copied it, or the address has been renewed since. | Copy the whole of it there once more.").With(err)
	}
	return fault.New(502, "calendar-away", "Der Kalender antwortet gerade nicht. | Das liegt an dem Anbieter oder am Netz, nicht an dir. | Versuch es in ein paar Minuten noch einmal.", "The calendar does not answer right now. | It is the provider or the network, not you. | Try again in a few minutes.").With(err)
}

// readFeed reads a calendar again. Where that fails, what was known of it holds on.
func (c *CRM) readFeed(ctx context.Context, id int64) {
	type kept struct{ Sub, Secret string }
	k, err := store.One[kept](ctx, c.DB, `SELECT sub, secret FROM x_feed WHERE id=?`, id)
	if err != nil {
		return // disconnected meanwhile
	}
	var address string
	var got ical.Feed
	if err = auth.Unseal(c.Auth.Box(), k.Secret, &address); err == nil {
		got, err = c.bring(ctx, address)
	}
	if err == nil {
		err = c.keepFeed(ctx, id, k.Sub, got)
	}
	if err == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	// The address stays out of the log: it is in what went wrong.
	f := fault.Of(unread(err))
	c.Log.Warn("a calendar kept elsewhere", "id", id, "code", f.Code, "status", site.Status(err))
	s := f.Both()
	if _, _, err := c.DB.Exec(ctx, `UPDATE x_feed SET tried_at=?, fault=? WHERE id=?`, store.Now(), strings.TrimSpace(s.Error), id); err != nil {
		c.Log.Error("a calendar kept elsewhere", "id", id, "error", err)
	}
	c.DB.Tell("x_feed")
}

// keepFeed keeps when somebody has something on, and brings over their meetings with customers.
func (c *CRM) keepFeed(ctx context.Context, id int64, sub string, f ical.Feed) error {
	mine, err := c.mine(ctx, sub, f.Name)
	if err != nil {
		return err
	}
	// What is here already counts from here: it may be about to move.
	type meet struct{ Source, At string }
	known, err := store.All[meet](ctx, c.DB, `SELECT source, at FROM moment WHERE kind='meeting' AND source LIKE 'ics:%' AND at>? AND by_sub IN ('',?) AND id NOT IN (SELECT moment_id FROM x_fed)`, store.Time(time.Now().AddDate(0, 0, -2)), sub)
	if err != nil {
		return err
	}
	here := map[string]string{}
	for _, m := range known {
		here[m.Source] = m.At
	}
	busy := [][2]string{}
	var ours []ical.Event
	for _, e := range f.Events {
		at, ok := here["ics:"+e.UID]
		if ok && (!e.Repeats || at == store.Time(e.Start)) || declined(e, mine) {
			continue
		}
		if e.End.After(e.Start) && e.Shown != ical.Free && (!e.Day || e.Shown == ical.Busy || goneAway.MatchString(e.Title)) {
			from, to := store.Time(e.Start), store.Time(e.End)
			if n := len(busy); n > 0 && from <= busy[n-1][1] {
				busy[n-1][1] = max(busy[n-1][1], to)
			} else {
				busy = append(busy, [2]string{from, to})
			}
		}
		if !e.Day && e.Start.After(time.Now()) && e.Start.Before(time.Now().AddDate(0, 0, feedNear)) {
			ours = append(ours, e)
		}
	}
	if _, _, err := c.DB.Exec(ctx, `UPDATE x_feed SET busy=?, read_at=?2, tried_at=?2, fault='' WHERE id=?`, js(busy), store.Now(), id); err != nil {
		return err
	}
	c.DB.Tell("x_feed")
	return c.fed(ctx, id, sub, ours)
}

// mine are the addresses a person is invited at. Google calls a calendar by one of them.
func (c *CRM) mine(ctx context.Context, sub, name string) (map[string]bool, error) {
	all, err := store.All[string](ctx, c.DB, `SELECT address FROM mailbox WHERE sub=?1 AND kind<>'shared' UNION SELECT email FROM kit_person WHERE sub=?1`, sub)
	out := map[string]bool{strings.ToLower(name): true}
	for _, a := range all {
		out[strings.ToLower(a)] = true
	}
	return out, err
}

func declined(e ical.Event, mine map[string]bool) bool {
	return slices.ContainsFunc(e.Guests, func(w ical.Who) bool { return w.Answer == "DECLINED" && mine[w.Address] })
}

// fed brings over the meetings with somebody we know, moves those that moved and calls off what is gone.
func (c *CRM) fed(ctx context.Context, feed int64, sub string, events []ical.Event) error {
	ours, err := c.ours(ctx)
	if err != nil {
		return err
	}
	type kept struct {
		ID     int64  `json:"id"`
		Source string `json:"source"`
		Said   string `json:"said"`
		Loose  bool   `json:"loose"` // from a calendar that was disconnected
	}
	had, err := store.All[kept](ctx, c.DB, `SELECT m.id, m.source, d.said, d.feed_id IS NULL AS loose FROM x_fed d JOIN moment m ON m.id=d.moment_id WHERE (d.feed_id=?1 OR d.feed_id IS NULL AND m.by_sub=?2) AND m.at>?3`, feed, sub, store.Now())
	if err != nil {
		return err
	}
	old := map[string]kept{}
	for _, k := range had {
		old[k.Source] = k
	}
	ctx = act(who.As(ctx, who.Rule), "takeMeeting", "Termin aus dem Kalender übernommen", "Took over a meeting from the calendar")
	for _, e := range events {
		source := "ics:" + e.UID
		if e.Repeats { // each time of it is a meeting of its own
			source += "#" + e.Start.UTC().Format(time.DateOnly)
		}
		s := store.Set{"at": store.Time(e.Start), "end_at": store.Time(e.End), "title": cut(e.Title, 300), "place": cut(e.Place, 500), "state": "here"}
		said := js(s)
		k, ok := old[source]
		delete(old, source)
		if k.Loose {
			if _, _, err := c.DB.Exec(ctx, `UPDATE x_fed SET feed_id=? WHERE moment_id=?`, feed, k.ID); err != nil {
				return err
			}
		}
		if ok && k.Said == said {
			continue
		}
		if ok {
			if err := c.remeet(ctx, k.ID, s, said); err != nil {
				return err
			}
			continue
		}
		if err := c.meetFrom(ctx, feed, sub, source, said, s, e, ours); err != nil {
			return err
		}
	}
	for _, k := range old {
		// One further off than what comes over is not gone, it moved away: it is off until it comes near again.
		if k.Said != "" && !k.Loose {
			if err := c.remeet(ctx, k.ID, store.Set{"state": "off"}, ""); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *CRM) meetFrom(ctx context.Context, feed int64, sub, source, said string, s store.Set, e ical.Event, ours map[string]bool) error {
	if n, err := store.One[int](ctx, c.DB, `SELECT (SELECT count(*) FROM moment WHERE source=?1)+(SELECT count(*) FROM x_booked WHERE uid=?2)`, source, e.UID); err != nil || n > 0 {
		return err // it came by mail, or a colleague's calendar has it too
	}
	if no, err := c.saidNo(ctx, source); err != nil || no != "" {
		return err
	}
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		var company int64
		var people []int64
		for _, w := range append([]ical.Who{e.Organizer}, e.Guests...) {
			if w.Address == "" || ours[key(w.Address)] {
				continue
			}
			p, x, err := c.whoIs(ctx, mail.Who{Name: w.Name, Address: w.Address})
			if err != nil {
				return err
			}
			if x == 0 || company != 0 && x != company {
				continue
			}
			company = x
			if p != 0 && !contains(people, p) {
				people = append(people, p)
			}
		}
		if company == 0 {
			return nil
		}
		x, err := c.company(ctx, company)
		if err != nil {
			return err
		}
		store.Note(ctx, ref("company", company), x.Name)
		s["company_id"], s["kind"], s["dir"], s["source"], s["by_sub"], s["text"] = company, string(Meeting), "both", source, sub, cut(e.About, 4000)
		id, err := c.DB.Insert(ctx, "moment", s)
		if err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_fed (moment_id,feed_id,said) VALUES (?,?,?)`, id, feed, said); err != nil {
			return err
		}
		if err := c.with(ctx, id, people); err != nil {
			return err
		}
		c.soon(ctx, company)
		return nil
	})
}

// remeet moves a meeting along with its calendar, or calls it off. What was prepared was for another time.
func (c *CRM) remeet(ctx context.Context, id int64, s store.Set, said string) error {
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		m, err := c.moment(ctx, id)
		if err != nil {
			return err
		}
		store.Note(ctx, ref("company", m.CompanyID), m.Company)
		if err := c.DB.Update(ctx, "moment", id, s); err != nil {
			return err
		}
		if _, _, err := c.DB.Exec(ctx, `UPDATE x_fed SET said=? WHERE moment_id=?`, said, id); err != nil {
			return err
		}
		c.soon(ctx, m.CompanyID)
		return c.Desk.Drop(ctx, ref("moment", id), "")
	})
}

// inFeeds is when somebody has something on by the calendars they connected.
func (c *CRM) inFeeds(ctx context.Context, sub string, fresh time.Duration) (out []span) {
	old, err := store.All[int64](ctx, c.DB, `SELECT id FROM x_feed WHERE sub=? AND tried_at<?`, sub, store.Time(time.Now().Add(-fresh)))
	if err == nil && len(old) > 0 {
		// Whoever looks at the page does not wait for a calendar that hangs: what was known holds.
		asking, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		var wg sync.WaitGroup
		for _, id := range old {
			wg.Go(func() { c.readFeed(asking, id) })
		}
		wg.Wait()
	}
	all, err := store.All[string](ctx, c.DB, `SELECT busy FROM x_feed WHERE sub=?`, sub)
	if err != nil {
		c.Log.Error("calendars kept elsewhere", "error", err)
	}
	for _, s := range all {
		var busy [][2]string
		_ = json.Unmarshal([]byte(s), &busy)
		for _, b := range busy {
			out = append(out, span{store.Parse(b[0]), store.Parse(b[1])})
		}
	}
	return out
}
