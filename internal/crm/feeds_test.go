package crm

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/mail"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/site"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

const secretly = "https://calendar.example/ical/ida/private-9f3/basic.ics"

// kept has a calendar elsewhere say what these entries say, whoever asks it.
func (b *bench) kept(events ...string) {
	s := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:x\r\nX-WR-CALNAME:Ida privat\r\n"
	for _, e := range events {
		s += "BEGIN:VEVENT\r\n" + strings.ReplaceAll(e, "\n", "\r\n") + "\r\nEND:VEVENT\r\n"
	}
	b.calendar = func(_ context.Context, address string) ([]byte, error) {
		if address != secretly {
			return nil, site.ErrPage
		}
		return []byte(s + "END:VCALENDAR\r\n"), nil
	}
}

// again reads all calendars once more, as every quarter of an hour.
func (b *bench) again() {
	b.t.Helper()
	ids, err := store.All[int64](b.t.Context(), b.DB, `SELECT id FROM x_feed`)
	if err != nil {
		b.t.Fatal(err)
	}
	for _, id := range ids {
		b.readFeed(b.rule(), id)
	}
}

// workday is a time on the nth working day from now on that no holiday takes.
func workday(b *bench, n, hour int) time.Time {
	d := time.Now().In(b.Config.Zone)
	for n > 0 {
		if d = d.AddDate(0, 0, 1); d.Weekday() != time.Saturday && d.Weekday() != time.Sunday && !holiday(d) {
			n--
		}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, b.Config.Zone)
}

func inCalendar(uid string, at time.Time, more string) string {
	return "UID:" + uid + "\nDTSTART:" + at.UTC().Format("20060102T150405Z") + "\nDTEND:" + at.Add(time.Hour).UTC().Format("20060102T150405Z") + "\n" + more
}

// offered are the hours one can pick on a day.
func (b *bench) offered(day time.Time) string {
	b.t.Helper()
	p, err := b.Auth.Active(b.t.Context(), "ida")
	if err != nil {
		b.t.Fatal(err)
	}
	h, err := b.hoursFor(b.t.Context(), p)
	if err != nil {
		b.t.Fatal(err)
	}
	h.Minutes, h.Gap, h.Notice, h.Ahead = 60, 0, 0, 30
	ts, err := b.times(b.t.Context(), h, p, 0, time.Hour)
	if err != nil {
		b.t.Fatal(err)
	}
	var out []string
	for _, t := range ts {
		if t = t.In(b.Config.Zone); t.YearDay() == day.YearDay() && t.Minute() == 0 {
			out = append(out, t.Format("15"))
		}
	}
	return strings.Join(out, " ")
}

func TestACalendarElsewhere(t *testing.T) {
	b := start(t, false)
	one, two, three := workday(b, 1, 10), workday(b, 2, 14), workday(b, 3, 9)
	b.kept(
		inCalendar("dentist", one, "SUMMARY:Zahnarzt"),
		inCalendar("maybe", one.Add(3*time.Hour), "SUMMARY:Yoga\nTRANSP:TRANSPARENT"),
		inCalendar("no", two, "SUMMARY:Vereinssitzung\nATTENDEE;PARTSTAT=DECLINED:mailto:ida@morgenrot.example"),
		"UID:off\nDTSTART;VALUE=DATE:"+three.Format("20060102")+"\nSUMMARY:Urlaub",
		"UID:birthday\nDTSTART;VALUE=DATE:"+two.Format("20060102")+"\nSUMMARY:Geburtstag Oma")
	f := do[Feed](b, "connectCalendar", map[string]any{"address": " webcal://" + strings.TrimPrefix(secretly, "https://")})
	if f.Name != "Ida privat" || f.Host != "calendar.example" || f.Fault != "" || f.Ahead != 0 {
		t.Errorf("%+v", f)
	}
	if a, c, d := b.offered(one), b.offered(two), b.offered(three); a != "09 11 12 13 14 15 16" || c != "09 10 11 12 13 14 15 16" || d != "" {
		t.Errorf("%q, %q, %q", a, c, d)
	}
	// Only the times are here, and the address is locked.
	if n := count(b, `x_feed WHERE busy LIKE '%Zahnarzt%' OR secret LIKE '%calendar%' OR name LIKE '%http%'`) + count(b, `kit_act WHERE title_de||title_en||note LIKE '%privat%'`) + count(b, `moment`); n != 0 {
		t.Error("more is kept than the times")
	}
	// Once more is no second one.
	do[Feed](b, "connectCalendar", map[string]any{"address": secretly})
	if l := do[MeetingLink](b, "getMeetingLink", nil); len(l.Calendars) != 1 || l.Calendars[0].ID != f.ID {
		t.Errorf("%+v", l.Calendars)
	}
	if s, err := b.oneOfUs(t.Context(), "ida"); err != nil || !slices.ContainsFunc(s.Parts, func(p app.Part) bool { return p.What.De == "Kalender, die du verbunden hast" && p.Count == 1 }) {
		t.Errorf("one's own data leaves it out: %v", err)
	}
	ben := who.With(t.Context(), who.Person{Sub: "ben", Name: "Ben", Via: who.Page, Lang: "de"})
	if l, err := op.Call[MeetingLink](ben, b.R, "getMeetingLink", map[string]any{"sub": "ida"}); err != nil || len(l.Calendars) != 0 {
		t.Errorf("a colleague sees it: %+v %v", l.Calendars, err)
	}
	if _, err := op.Call[Done](ben, b.R, "disconnectCalendar", map[string]any{"id": f.ID}); err == nil {
		t.Error("a colleague disconnected it")
	}
	if _, no := b.asks("connectCalendar", map[string]any{"address": secretly}); no != "person-only" {
		t.Error("an AI got the address:", no)
	}

	// While it cannot be read, what was known holds. After a day its person hears of it.
	b.calendar = func(context.Context, string) ([]byte, error) { return nil, errors.New("dial " + secretly) }
	b.again()
	if a := b.offered(one); a != "09 11 12 13 14 15 16" {
		t.Errorf("%q", a)
	}
	mine := ida(t.Context(), who.Page)
	wait := func() []app.Waiting {
		l, err := waiting(mine, b.Kit)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	if l := wait(); len(l) != 0 {
		t.Errorf("news after a minute: %+v", l)
	}
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE x_feed SET read_at=?`, ago(2)); err != nil {
		t.Fatal(err)
	}
	if l := wait(); len(l) != 1 || !strings.Contains(l[0].Title, "Ida privat") {
		t.Errorf("%+v", l)
	}
	do[Done](b, "disconnectCalendar", map[string]any{"id": f.ID})
	if a := b.offered(one); a != "09 10 11 12 13 14 15 16" {
		t.Errorf("%q", a)
	}
}

func TestWhatIsNoCalendar(t *testing.T) {
	b := start(t, false)
	b.kept()
	for in, want := range map[string]string{"kalender": "input", "": "input", b.address("/calendar/abc.ics"): "input", "https://calendar.example/u/0/r": "no-calendar"} {
		if got := refused(b, "connectCalendar", map[string]any{"address": in}); got != want {
			t.Errorf("%q: %s, not %s", in, got, want)
		}
	}
	b.calendar = func(context.Context, string) ([]byte, error) { return []byte("<html>"), nil }
	if got := refused(b, "connectCalendar", map[string]any{"address": secretly}); got != "no-calendar" {
		t.Error(got)
	}
	if n := count(b, `x_feed`); n != 0 {
		t.Error("kept all the same")
	}
}

// A meeting with somebody we know is one here too, and goes along with the calendar it came from.
func TestAMeetingFromTheCalendar(t *testing.T) {
	b := start(t, true)
	const guest = "\nLOCATION:Große Elbstraße 112\nORGANIZER:mailto:ida@morgenrot.example\nATTENDEE:mailto:m.sommer@hotel-astra.example"
	at := workday(b, 4, 11)
	astra := b.named("Hotel Astra")
	before := count(b, `moment`)
	b.kept(inCalendar("astra", at, "SUMMARY:Verkostung"+guest), inCalendar("own", at.Add(2*time.Hour), "SUMMARY:Privat\nATTENDEE:mailto:oma@familie.example"))
	f := do[Feed](b, "connectCalendar", map[string]any{"address": secretly})
	find := func() Moment {
		t.Helper()
		m, err := store.One[Moment](t.Context(), b.DB, momentCols+`WHERE m.source='ics:astra'`)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	m := find()
	if f.Ahead != 1 || count(b, `moment`) != before+1 || m.CompanyID != astra.ID || m.Kind != Meeting || m.Title != "Verkostung" || m.At != store.Time(at) || m.By != "ida" || count(b, `moment_person WHERE moment_id=?`, m.ID) != 1 {
		t.Fatalf("%d %+v", f.Ahead, m)
	}
	// It moves there: it moves here.
	at = at.Add(time.Hour)
	b.kept(inCalendar("astra", at, "SUMMARY:Verkostung"+guest))
	b.again()
	if m = find(); m.At != store.Time(at) || m.State != "here" {
		t.Errorf("not moved: %+v", m)
	}
	// Somebody called it off here. As long as the calendar says nothing new, that holds.
	do[any](b, "changeAppointment", map[string]any{"id": m.ID, "off": true, "known": true})
	b.again()
	if m = find(); m.State != "off" {
		t.Error("it is back")
	}
	at = at.Add(time.Hour)
	b.kept(inCalendar("astra", at, "SUMMARY:Verkostung"+guest))
	if b.again(); find().State != "here" {
		t.Error("the new time is not here")
	}
	// Its address was renewed there. The new one takes the old one's place, and the meeting goes on moving along.
	good := b.calendar
	b.calendar = func(context.Context, string) ([]byte, error) { return nil, site.ErrPage }
	b.again()
	b.calendar = func(ctx context.Context, _ string) ([]byte, error) { return good(ctx, secretly) }
	if g := do[Feed](b, "connectCalendar", map[string]any{"address": secretly + "?new"}); g.ID != f.ID || g.Fault != "" || g.Ahead != 1 || count(b, `x_feed`) != 1 {
		t.Errorf("%+v", g)
	}
	// Disconnected, the meeting stays. Connected again, it is no second one and moves along as before.
	b.calendar = good
	do[Done](b, "disconnectCalendar", map[string]any{"id": f.ID})
	if m = find(); m.State != "here" || m.At != store.Time(at) {
		t.Errorf("gone with its calendar: %+v", m)
	}
	at = at.Add(-time.Hour)
	b.kept(inCalendar("astra", at, "SUMMARY:Verkostung"+guest))
	if g := do[Feed](b, "connectCalendar", map[string]any{"address": secretly}); g.Ahead != 1 || find().At != store.Time(at) {
		t.Errorf("%+v %+v", g, find())
	}
	b.kept()
	if b.again(); find().State != "off" {
		t.Error("gone there, but not here")
	}
	// What somebody took out does not come back.
	b.kept(inCalendar("astra", at, "SUMMARY:Verkostung"+guest))
	b.again()
	do[any](b, "leaveOut", map[string]any{"momentId": m.ID})
	if b.again(); count(b, `moment WHERE source='ics:astra'`) != 0 {
		t.Error("it came back")
	}
}

// Every week with a customer: each time is a meeting. One that came by mail is not there twice.
func TestMeetingsThatRepeat(t *testing.T) {
	b := start(t, true)
	at := workday(b, 1, 9)
	with := "\nATTENDEE:mailto:m.sommer@hotel-astra.example"
	b.must(func(ctx context.Context) error {
		return b.invited(ctx, b.named("Hotel Astra").ID, "them", "ida", mail.Invite{UID: "bymail", Method: "REQUEST", Title: "Besuch", Start: at.Add(3 * time.Hour), End: at.Add(4 * time.Hour)}, nil)
	})
	b.kept(inCalendar("jour", at, "SUMMARY:Jour fixe\nRRULE:FREQ=WEEKLY;COUNT=2"+with), inCalendar("bymail", at.Add(3*time.Hour), "SUMMARY:Besuch"+with))
	do[Feed](b, "connectCalendar", map[string]any{"address": secretly})
	if n, m := count(b, `moment WHERE source LIKE 'ics:jour#%'`), count(b, `moment WHERE title='Besuch'`); n != 2 || m != 1 {
		t.Errorf("%d times, %d visits", n, m)
	}
	if s := b.offered(at); slices.Contains(strings.Fields(s), "09") || slices.Contains(strings.Fields(s), "12") {
		t.Error("taken, and offered:", s)
	}
}
