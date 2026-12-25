package crm

import (
	"slices"
	"strings"
	"testing"

	"github.com/eigen-hq/eigen-kit/app"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/who"
)

// In one's own calendar stand one's own meetings and promises and those of nobody in particular,
// and nothing of what was said.
func TestAgenda(t *testing.T) {
	b := start(t, false)
	x := do[Company](b, "createCompany", map[string]any{"name": "Hotel Astra"})
	put := func(table string, s store.Set) {
		t.Helper()
		given, _ := s["at"].(string)
		s["company_id"], s["at"] = x.ID, or(given, store.Now())
		if _, err := b.DB.Insert(t.Context(), table, s); err != nil {
			t.Fatal(err)
		}
	}
	day := b.day(3)
	meeting := func(title, by, state, at, end string) {
		put("moment", store.Set{"kind": "meeting", "dir": "both", "title": title, "by_sub": by, "state": state, "at": at, "end_at": end, "text": "Der Preis ist geheim.", "place": "Hamburg"})
	}
	meeting("Verkostung", "ida", "here", day+"T08:00:00.000Z", "")
	meeting("Besuch", "", "here", day+"T00:00:00.000Z", "")
	meeting("Schulung", "ida", "here", day+"T10:00:00.000Z", day+"T12:00:00.000Z")
	meeting("Jonas trifft sie", "jonas", "here", day+"T08:00:00.000Z", "")
	meeting("Abgesagt", "ida", "off", day+"T08:00:00.000Z", "")
	for _, p := range []store.Set{
		{"text": "Muster schicken", "ours": true, "due": day}, {"text": "von Jonas", "ours": true, "due": day, "owner": "jonas"},
		{"text": "ihre Zusage", "ours": false, "due": day}, {"text": "ohne Tag", "ours": true}, {"text": "erledigt", "ours": true, "due": day, "state": "kept"},
	} {
		put("promise", p)
	}
	es, err := agenda(ida(t.Context(), who.Rule), b.Kit)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range es {
		got = append(got, strings.Join([]string{e.Title, e.Start, e.End, map[bool]string{true: "busy"}[e.Busy]}, "|"))
		if strings.Contains(e.Note, "geheim") || e.Ref == "" || slices.ContainsFunc(es, func(o app.Entry) bool { return o.UID == e.UID && o != e }) {
			t.Errorf("%+v", e)
		}
	}
	slices.Sort(got)
	want := []string{
		"Hotel Astra: Besuch|" + day + "||busy",
		"Hotel Astra: Schulung|" + day + "T10:00:00.000Z|" + day + "T12:00:00.000Z|busy",
		"Hotel Astra: Verkostung|" + day + "T08:00:00.000Z|" + day + "T09:00:00.000Z|busy",
		"Zugesagt an Hotel Astra: Muster schicken|" + day + "||",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
