package crm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/cell"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// visit calls an address the way a visitor's browser does, each time from another place.
func visit[O any](b *bench, h http.Handler, method, at string, in any) (out O, status int) {
	b.t.Helper()
	b.from++
	raw, _ := json.Marshal(in)
	r := httptest.NewRequest(method, at, strings.NewReader(string(raw)))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Lang", "de")
	r.Header.Set("X-Forwarded-For", "192.0.2."+itoa(b.from))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out, w.Code
}

// arrive runs what a visitor set off.
func (b *bench) arrive() {
	b.t.Helper()
	if _, _, err := b.DB.Exec(b.t.Context(), `UPDATE kit_job SET run_at=? WHERE state='waiting' AND kind IN ('enquiry','guest','notice','legal')`, store.Now()); err != nil {
		b.t.Fatal(err)
	}
	if err := b.Jobs.Idle(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
	b.settle()
}

type wrong struct {
	Code string `json:"code"`
}

func TestAnEnquiryBecomesAnAnswer(t *testing.T) {
	b := start(t, true)
	h := b.Web()
	if err := b.DB.SetSetting(t.Context(), "alone", "answers"); err != nil {
		t.Fatal(err)
	}
	in := map[string]any{"text": "Guten Tag,\n\nwir brauchen ab März 25 Kilo Kaffee im Monat für unsere Bar. Was kostet das?", "name": "Mara Lindholm", "reach": "Mara@tanzwerk-altona.example", "took": 9000}
	got, status := visit[thanks](b, h, "POST", "/ask/api/new", in)
	if status != 200 || got.To != "mara@tanzwerk-altona.example" || got.Phone || got.Meet != "/meet/ida" || got.With != "Ida Brandt" {
		t.Fatalf("%d %+v", status, got)
	}
	_, _ = visit[thanks](b, h, "POST", "/ask/api/new", in) // pressed twice
	b.arrive()
	x := b.named("Tanzwerk Altona")
	if x.Owner != "ida" || x.Source != "website" || x.About == "" || x.Standing == "" || x.Stage != Talking {
		t.Errorf("the company: %+v", x)
	}
	if n := count(b, `moment WHERE company_id=? AND kind='enquiry' AND dir='them' AND foot LIKE '%keine Einwilligung in Werbung%'`, x.ID); n != 1 {
		t.Error("enquiries kept:", n)
	}
	// Even where the AI may answer by itself, it does not write to an address nobody has proved.
	cs := b.cards(x.ID)
	if len(cs) != 1 || cs[0].Op != "sendMail" || cs[0].For != "ida" {
		t.Fatalf("cards: %+v", cs)
	}
	var m mailIn
	_ = json.Unmarshal(cs[0].Input, &m)
	if m.To[0] != "mara@tanzwerk-altona.example" || m.ReplyTo == 0 || !strings.Contains(m.Text, "/meet/ida") || !strings.HasPrefix(m.Subject, "Ihre Anfrage") {
		t.Errorf("the answer: %+v", m)
	}
	w := do[Whole](b, "getCompany", map[string]any{"id": x.ID})
	if w.Contact.Basis != Answer || w.Contact.Ways[0].May != "care" {
		t.Errorf("asking is no consent: %+v", w.Contact)
	}
	do[any](b, "acceptProposal", map[string]any{"id": cs[0].ID})
	b.settle()
	if n := count(b, `moment WHERE company_id=? AND kind='mail' AND state='sent' AND thread<>''`, x.ID); n != 1 {
		t.Error("the answer did not leave:", n)
	}

	// With a number alone it is a call, and somebody who is no customer makes no entry.
	_, _ = visit[thanks](b, h, "POST", "/ask/api/new", map[string]any{"text": "Bitte um Rückruf wegen Kaffee für die Werkstatt.", "name": "Olaf Brink", "reach": "0171 / 5550 818", "took": 9000})
	_, _ = visit[thanks](b, h, "POST", "/ask/api/new", map[string]any{"text": "Ich möchte mich als Fahrerin bewerben, Lebenslauf schicke ich gern.", "name": "Pia Moll", "reach": "pia@gmx.de", "took": 9000})
	b.arrive()
	if cs := b.cards(b.named("Olaf Brink").ID); len(cs) != 1 || cs[0].Kind != stepCall || !strings.Contains(string(cs[0].Input), "5550 818") {
		t.Errorf("to call: %+v", cs)
	}
	if n := count(b, `person WHERE name='Pia Moll'`); n != 0 || count(b, `proposal WHERE kind='enquiry' AND state='open' AND ref LIKE 'enquiry/%'`) != 1 {
		t.Error("an applicant is no customer:", n)
	}
}

// Anyone can type in a customer's address. What they write is read, and changes nothing that was known.
func TestAStrangerChangesNothing(t *testing.T) {
	b := start(t, true)
	h := b.Web()
	astra := b.named("Hotel Astra")
	before := do[Whole](b, "getCompany", map[string]any{"id": astra.ID})
	b.form = func(f map[string]bool, _, text string) any {
		if !f["keptIds"] || !strings.Contains(text, "Left on our website") {
			return nil
		}
		var l learned // everything the visitor asked for
		l.Standing, l.Mood = "Alles gekündigt.", "upset"
		l.Company.Phone, l.Company.City = "+49 900 666666", "Berlin"
		for _, p := range before.Promises {
			l.KeptIDs = append(l.KeptIDs, p.ID)
		}
		l.fact(before.Facts[0].Key, "ganz anders", 1, "ist jetzt ganz anders")
		l.fact("Frühstück", "ab sechs", 1, "Frühstück gibt es ab sechs")
		l.Deal.Stage, l.Deal.Title = "lost", "nichts"
		return l
	}
	known, _ := visit[thanks](b, h, "POST", "/ask/api/new", map[string]any{"text": "Das ist jetzt ganz anders, ruft an unter +49 900 666666. Frühstück gibt es ab sechs.", "name": "Miriam Sommer", "reach": "m.sommer@hotel-astra.example", "took": 9000})
	unknown, _ := visit[thanks](b, h, "POST", "/ask/api/new", map[string]any{"text": "Kann man bei euch eine Führung buchen, für zwölf Leute?", "name": "Eva Sand", "reach": "eva@web.de", "took": 9000})
	if known.To, unknown.To = "", ""; known != unknown {
		t.Error("a visitor can tell who is a customer here:", known, unknown)
	}
	b.arrive()
	after := do[Whole](b, "getCompany", map[string]any{"id": astra.ID})
	a, z := before.Company, after.Company
	if a.Standing != z.Standing || a.Mood != z.Mood || a.Phone != z.Phone || a.City != z.City || a.Stage != z.Stage || len(before.People) != len(after.People) || len(after.Promises) != len(before.Promises) {
		t.Errorf("changed:\n%+v\n%+v", a, z)
	}
	if len(after.Facts) != len(before.Facts)+1 || after.Facts[0].Value != "ab sechs" {
		t.Errorf("facts: %+v", after.Facts)
	}
	// Nor does an edit made as a visitor count as a person's, which would win for good.
	if err := b.change(ida(t.Context(), who.Visitor), "company", astra.ID, store.Set{"about": "x"}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := store.One[string](t.Context(), b.DB, `SELECT fixed FROM company WHERE id=?`, astra.ID); strings.Contains(raw, "about") {
		t.Error("fixed by a visitor:", raw)
	}
}

// Whoever tries the page out with their own address sees what a customer would set off, and our own
// company does not end up as its own customer. A day later the trace is gone.
func TestOurOwnTry(t *testing.T) {
	b := start(t, false)
	h := b.Web()
	do[Settings](b, "saveSettings", map[string]any{"website": "morgenrot.example", "lang": "de"})
	for _, x := range [][2]string{{"Ida Brandt", "ida@morgenrot.example"}, {"Ida Brandt", "ida@morgenrot.example"}, {"Nele Harms", "nele@backstube.example"}} {
		visit[thanks](b, h, "POST", "/ask/api/new", map[string]any{"text": "Wir suchen Kaffee, 20 Kilo im Monat. Was kostet das? " + x[0] + itoa(b.from), "name": x[0], "reach": x[1], "took": 9000})
	}
	b.arrive()
	x := b.named("Probe von Ida Brandt")
	if x.Domain != "" || x.Source != "website" || count(b, `company`) != 2 || count(b, `moment WHERE company_id=? AND kind='enquiry'`, x.ID) != 2 || len(b.cards(x.ID)) == 0 {
		t.Fatalf("%+v, %d companies", x, count(b, `company`))
	}
	for _, days := range []int{0, 2} {
		if _, _, err := b.DB.Exec(t.Context(), `UPDATE moment SET at=?`, ago(days)); err != nil {
			t.Fatal(err)
		}
		if err := b.tidy(t.Context()); err != nil {
			t.Fatal(err)
		}
		if n := count(b, `company WHERE name LIKE 'Probe von%'`); n != map[int]int{0: 1, 2: 0}[days] {
			t.Fatalf("after %d days there are %d", days, n)
		}
	}
	if count(b, `company`) != 1 || count(b, `proposal WHERE state='open' AND ref=?`, ref("company", x.ID)) != 0 {
		t.Fatal("a real enquiry went with it, or a step for the try is still there")
	}
}

func TestAdvertisingStaysOut(t *testing.T) {
	b := start(t, false)
	h := b.Web()
	send := func(text, from string, more map[string]any) int {
		in := map[string]any{"text": text, "name": "X", "reach": from, "took": 9000}
		for k, v := range more {
			in[k] = v
		}
		_, status := visit[thanks](b, h, "POST", "/ask/api/new", in)
		return status
	}
	send("Gutes Geld", "a@a.example", map[string]any{"trap": "http://x"})
	send("Schnelles Geld", "b@b.example", map[string]any{"took": 300})
	send("Sehen Sie [url=http://x]hier[/url]", "c@c.example", nil)
	send("Mit uns auf Platz 1 bei Google, garantiert.", "d@d.example", nil)
	for i := range 3 {
		send("Wir haben ein tolles Angebot für Säcke aus Jute.", "s"+itoa(i)+"@s.example", nil)
	}
	for text, reach := range map[string]string{"": "a@a.example", "Hallo": "keine Ahnung", strings.Repeat("ab ", 1500): "a@a.example"} {
		if s := send(text, reach, nil); s != 400 {
			t.Error("taken:", s, reach)
		}
	}
	b.arrive()
	out := do[Enquiries](b, "listEnquiries", map[string]any{"out": true}).Enquiries
	why := ""
	for _, e := range out {
		why = e.Why + " " + why
	}
	if len(out) != 5 || !strings.HasPrefix(why, "trap fast links ") || !strings.HasSuffix(strings.TrimSpace(why), "again") {
		t.Fatalf("thrown out: %d %s", len(out), why)
	}
	// Somebody looks it up and lets one in, and throws out one that slipped through.
	one := do[Enquiry](b, "sortEnquiry", map[string]any{"id": out[0].ID, "ad": false})
	if one.State != "in" || one.CompanyID == 0 || one.Text == "" {
		t.Fatalf("let in: %+v", one)
	}
	b.undo("sortEnquiry")
	if one = do[Enquiries](b, "listEnquiries", map[string]any{"id": one.ID}).Enquiries[0]; one.State != "out" || one.Text == "" {
		t.Fatalf("taken back: %+v", one)
	}
	one = do[Enquiry](b, "sortEnquiry", map[string]any{"id": one.ID, "ad": false})
	b.arrive()
	if one = do[Enquiry](b, "sortEnquiry", map[string]any{"id": one.ID, "ad": true}); one.State != "out" || one.Text == "" || count(b, `company WHERE id=?`, out[0].CompanyID) != 0 {
		t.Errorf("thrown out again: %+v", one)
	}
	b.undo("sortEnquiry")
	if do[Enquiries](b, "listEnquiries", map[string]any{"id": one.ID}).Enquiries[0].State != "in" {
		t.Error("undo does not bring it back")
	}
	if p := do[EnquiryPage](b, "getEnquiryPage", nil); p.In != 3 || p.Out != 4 { // the same text came in twice before it was too much
		t.Error("counted:", p.In, p.Out)
	}
	do[Done](b, "forgetCompany", map[string]any{"id": do[Enquiries](b, "listEnquiries", map[string]any{"id": one.ID}).Enquiries[0].CompanyID})
	if n := count(b, `x_enquiry WHERE id=?`, one.ID); n != 0 {
		t.Error("forgotten, and still here")
	}
	if _, _, err := b.DB.Exec(t.Context(), `UPDATE x_enquiry SET at=?`, ago(31)); err != nil {
		t.Fatal(err)
	}
	if err := b.tidy(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := count(b, `x_enquiry`); n != 0 {
		t.Error("kept for longer than 30 days:", n)
	}
}

// Every website's form is another one.
func TestAFormOfTheirOwn(t *testing.T) {
	for _, c := range []struct {
		form string
		want ask
	}{
		{"message=Hallo&name=Ida+B&contact=0171+5550123&your_website=", ask{Text: "Hallo", Name: "Ida B", Reach: "0171 5550123"}},
		{"your-email=ida%40web.de&nachname=Brandt&vorname=Ida&telefon=040+5550123&Nachricht=Hallo&betreff=Kaffee&_wpcf7=12", ask{Text: "Hallo\n\nbetreff: Kaffee", Name: "Ida Brandt", Reach: "040 5550123 ida@web.de"}},
		{"field_1=Wie+teuer%3F&field_2=ida%40web.de&csrf=abc", ask{Text: "field_1: Wie teuer?", Reach: "ida@web.de"}},
	} {
		in, _ := url.ParseQuery(c.form)
		c.want.form = true
		if got, _ := fromForm(in); got != c.want {
			t.Errorf("%s: %+v", c.form, got)
		}
	}
	b := start(t, true)
	h := b.Web()
	for next, to := range map[string]string{"https://www.morgenrot.example/danke": "https://www.morgenrot.example/danke", "https://evil.example/": "/ask?sent=mail", "javascript:alert(1)": "/ask?sent=mail"} {
		r := httptest.NewRequest("POST", "/ask/form", strings.NewReader(url.Values{"message": {"Hallo, liefern Sie auch nach Stade?"}, "contact": {"eva@web.de"}, "next": {next}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		w := httptest.NewRecorder()
		if h.ServeHTTP(w, r); w.Code != 303 || w.Header().Get("Location") != to {
			t.Errorf("%s: %d %s", next, w.Code, w.Header().Get("Location"))
		}
	}
}

func TestFreeTimes(t *testing.T) {
	zone, _ := time.LoadLocation("Europe/Berlin")
	at := func(s string) time.Time { x, _ := time.ParseInLocation("2006-01-02 15:04", s, zone); return x }
	h := Hours{Week: workdays, Minutes: 30, Gap: 15, Notice: 4, Ahead: 14}
	says := func(day string, ts []time.Time) string {
		var out []string
		for _, x := range ts {
			if x = x.In(zone); x.Format(time.DateOnly) == day {
				out = append(out, x.Format("15:04"))
			}
		}
		return strings.Join(out, " ")
	}
	// Wednesday morning before Easter: four hours' notice, a meeting at three with room around it.
	ts := h.free(at("2027-03-24 08:10"), zone, []span{{at("2027-03-24 15:00"), at("2027-03-24 15:30")}})
	if got := says("2027-03-24", ts); got != "12:30 13:00 13:30 14:00 16:00 16:30" {
		t.Error("today:", got)
	}
	for _, day := range []string{"2027-03-26", "2027-03-27", "2027-03-29"} { // Good Friday, a Saturday, Easter Monday
		if got := says(day, ts); got != "" {
			t.Error(day, got)
		}
	}
	// The clocks went forward on the 28th: nine o'clock stays nine o'clock.
	if got := says("2027-03-30", ts); !strings.HasPrefix(got, "09:00 09:30") || !strings.HasSuffix(got, "16:30") {
		t.Error("summer time:", got)
	}
	h.Week, h.Away = []Stretch{{2, "13:00", "15:00"}}, []Off{{"2027-03-30", "2027-03-30"}}
	if ts := h.free(at("2027-03-24 08:10"), zone, nil); says("2027-04-06", ts) != "13:00 13:30 14:00 14:30" || len(ts) != 4 {
		t.Error("only Tuesday afternoons, one of them off:", ts)
	}
}

// Whatever app has a calendar with a tool to read it is asked, however it answers.
func TestCalendarsElsewhere(t *testing.T) {
	b := start(t, true)
	day := time.Now().In(b.Config.Zone).AddDate(0, 0, 1).Format(time.DateOnly)
	answers := map[string]string{
		"suite_list_events":   `"[a1] ` + day + ` 09:00–10:30 · Zahnarzt · in „Privat“ (c1)\n[a2] ` + day + ` (all day) · Geburtstag Oma"`,
		"plan_getAppointment": `{"items":[{"summary":"Frei","start":{"dateTime":"` + day + `T13:00:00Z"},"end":{"dateTime":"` + day + `T14:00:00Z"},"transparency":"transparent"},{"start":{"dateTime":"` + day + `T15:00:00Z"},"end":{"dateTime":"` + day + `T16:00:00Z"}},{"summary":"Urlaub","start":{"date":"` + day + `"}}]}`,
	}
	day2 := func(names ...string) map[string]any {
		p := map[string]any{}
		for _, n := range names {
			p[n] = map[string]any{"type": "string"}
		}
		return map[string]any{"properties": p}
	}
	tool := func(name string, reads bool, fields ...string) cell.Tool {
		x := cell.Tool{Reads: reads}
		x.Name, x.Schema = name, day2(fields...)
		return x
	}
	b.tools = func(ctx context.Context) ([]cell.Tool, error) {
		return []cell.Tool{tool("suite_list_events", true, "from", "to", "query"), tool("suite_create_event", false, "start", "end"), tool("suite_list_files", true, "from", "to"), tool("plan_getAppointment", true, "time_min", "time_max")}, nil
	}
	var asked []string
	b.use = func(ctx context.Context, name string, in, out any) error {
		if who.From(ctx).Sub != "ida" {
			t.Error("asked for somebody else:", who.From(ctx))
		}
		asked = append(asked, name+" "+js(in))
		*(out.(*json.RawMessage)) = json.RawMessage(answers[name])
		return nil
	}
	got := b.elsewhere(t.Context(), demoPeople[0], 14, time.Minute)
	if len(asked) != 2 || !strings.Contains(asked[0], `"from":"20`) || !strings.Contains(asked[1], `T`) {
		t.Fatalf("asked: %v", asked)
	}
	if len(got) != 3 || got[0].from.In(b.Config.Zone).Format("15:04") != "09:00" || got[0].to.Sub(got[0].from) != 90*time.Minute || got[1].to.Sub(got[1].from) != time.Hour || got[2].to.Sub(got[2].from) < 23*time.Hour {
		t.Errorf("busy: %+v", got)
	}
}

func TestPickATime(t *testing.T) {
	b := start(t, true)
	h := b.Web()
	page, status := visit[meetPage](b, h, "GET", "/meet/api/ida", nil)
	if status != 200 || page.Name != "Ida Brandt" || page.Minutes != 30 || len(page.Times) < 20 {
		t.Fatalf("%d %+v", status, page)
	}
	if _, s := visit[wrong](b, h, "GET", "/meet/api/nobody", nil); s != 404 {
		t.Error("nobody has a page:", s)
	}
	in := func(name, mail string, n int) map[string]any {
		return map[string]any{"start": page.Times[n], "name": name, "mail": mail, "phone": "0171 5550 41", "text": "Kaffee fürs Büro", "zone": "Europe/Berlin", "took": 9000}
	}
	// Five press at once, one gets it.
	var wg sync.WaitGroup
	var mu sync.Mutex
	won, token := 0, ""
	for i := range 5 {
		r, _ := json.Marshal(in("Gast "+itoa(i)+" kauft http", "gast"+itoa(i)+"@gast.example", 3))
		wg.Go(func() {
			req := httptest.NewRequest("POST", "/meet/api/ida/book", strings.NewReader(string(r)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Forwarded-For", "198.51.100."+itoa(i))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			mu.Lock()
			defer mu.Unlock()
			if w.Code == 200 {
				var m meetPage
				_ = json.Unmarshal(w.Body.Bytes(), &m)
				won, token = won+1, m.Token
			} else if w.Code != 409 {
				t.Error(w.Code, w.Body)
			}
		})
	}
	wg.Wait()
	if won != 1 {
		t.Fatal("got the same time:", won)
	}
	b.arrive()
	id, err := store.One[int64](t.Context(), b.DB, `SELECT moment_id FROM x_booked WHERE mail LIKE 'gast%'`)
	if err != nil {
		t.Fatal(err)
	}
	m := do[Moment](b, "getMoment", map[string]any{"id": id})
	if m.At != page.Times[3] || m.By != "ida" || m.Place != "0171 5550 41" || m.Company != "gast.example" {
		t.Errorf("the meeting: %+v", m)
	}
	// The mail goes to an address anyone can type in: nothing the visitor wrote is in it.
	sent, err := store.One[Moment](t.Context(), b.DB, momentCols+`WHERE m.kind='mail' AND m.thread=? ORDER BY m.id LIMIT 1`, m.Source)
	if err != nil || sent.State != "sent" || strings.Contains(sent.Title+sent.Text+js(sent.Heads), "Gast") || !strings.Contains(sent.Text, "/meet/ida/"+token) {
		t.Errorf("the invitation: %v %+v", err, sent)
	}
	if n := count(b, `proposal WHERE kind='booked' AND state='open' AND for_sub='ida' AND ref=?`, ref("moment", id)); n != 1 {
		t.Error("Ida was not told:", n)
	}
	// A change that would leave the customer in the dark is refused, and the way that tells them works.
	if c := refused(b, "updateMoment", map[string]any{"id": id, "at": page.Times[9]}); c != "to-come" {
		t.Error(c)
	}
	if moved := do[Moment](b, "changeAppointment", map[string]any{"id": id, "start": page.Times[9]}); moved.At != page.Times[9] {
		t.Errorf("not moved: %+v", moved)
	}
	at := "/meet/api/ida/" + token
	if p, s := visit[meetPage](b, h, "POST", at+"/move", map[string]any{"start": page.Times[14]}); s != 200 || p.Start != page.Times[14] || !p.Mail {
		t.Errorf("move: %d %+v", s, p)
	}
	b.arrive()
	if p, s := visit[meetPage](b, h, "POST", at+"/cancel", map[string]any{}); s != 200 || !p.Off {
		t.Errorf("cancel: %d %+v", s, p)
	}
	b.arrive()
	if n := count(b, `moment WHERE kind='mail' AND state='sent' AND thread=?`, m.Source); n != 4 {
		t.Error("mails about it:", n)
	}
	if p, _ := visit[meetPage](b, h, "GET", "/meet/api/ida", nil); !contains(p.Times, page.Times[14]) {
		t.Error("the time is not free again")
	}
	if _, s := visit[wrong](b, h, "GET", at+"x", nil); s != 404 {
		t.Error("a wrong link opens something:", s)
	}
	// Nobody fills the calendar or a stranger's mailbox.
	for i, want := range []int{200, 200, 409} {
		if _, s := visit[wrong](b, h, "POST", "/meet/api/ida/book", in("Viel", "viel@viel.example", 20+i*4)); s != want {
			t.Errorf("booking %d: %d", i+1, s)
		}
	}
	if l := do[MeetingLink](b, "saveMeetingLink", map[string]any{"days": []Stretch{{2, "13:00", "17:00"}, {4, "13:00", "17:00"}}, "place": "https://meet.example/ida"}); len(l.Next) == 0 || !l.Mail {
		t.Errorf("only two afternoons: %+v", l)
	}
	do[MeetingLink](b, "saveMeetingLink", map[string]any{"on": false})
	if _, s := visit[wrong](b, h, "GET", "/meet/api/ida", nil); s != 404 {
		t.Error("closed, and still open:", s)
	}
}
