package store

import (
	"context"
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/eigen-hq/eigen-kit/who"
)

var things = Part{Name: "test", FS: fstest.MapFS{"001_things.sql": {Data: []byte(`
CREATE TABLE firm (id INTEGER PRIMARY KEY, name TEXT NOT NULL, size INTEGER, tags TEXT NOT NULL DEFAULT '[]');
CREATE TABLE person (id INTEGER PRIMARY KEY, firm INTEGER NOT NULL REFERENCES firm(id), name TEXT NOT NULL);
CREATE TABLE call (id INTEGER PRIMARY KEY, person INTEGER NOT NULL REFERENCES person(id) ON DELETE CASCADE, title TEXT NOT NULL);
CREATE TABLE link (a INTEGER NOT NULL, b INTEGER NOT NULL, UNIQUE (a, b));
CREATE VIRTUAL TABLE x_find USING fts5(title, tokenize='trigram remove_diacritics 1');
`)}}}

type firm struct {
	ID   int64    `json:"id"`
	Name string   `json:"name"`
	Size *int64   `json:"size"`
	Tags []string `json:"tags" db:"tags,json"`
}

func open(t *testing.T) *DB {
	t.Helper()
	d, err := Open(t.Context(), t.TempDir(), things)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func act(ctx context.Context, op string) (context.Context, *Act) {
	a := &Act{Op: op}
	return Begin(who.With(ctx, who.Person{Sub: "m", Name: "Mara", Via: who.Page}), a), a
}

func TestUndoTakesBackWhatNobodyChangedSince(t *testing.T) {
	d := open(t)
	ctx, a := act(t.Context(), "add")
	id, err := d.Insert(ctx, "firm", Set{"name": "Müller", "size": 4, "tags": []string{"x"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx2, b := act(t.Context(), "change")
	if err := d.Update(ctx2, "firm", id, Set{"name": "Mueller", "size": 5}); err != nil {
		t.Fatal(err)
	}
	ctx3, _ := act(t.Context(), "resize")
	if err := d.Update(ctx3, "firm", id, Set{"size": 9}); err != nil {
		t.Fatal(err)
	}
	// The name comes back, the size somebody set later stays.
	ctx4, _ := act(t.Context(), "undo")
	if _, err := d.Undo(ctx4, b.ID()); err != nil {
		t.Fatal(err)
	}
	f, err := One[firm](t.Context(), d, `SELECT * FROM firm WHERE id=?`, id)
	if err != nil || f.Name != "Müller" || *f.Size != 9 || f.Tags[0] != "x" {
		t.Fatalf("%+v %v", f, err)
	}
	if ctx5, _ := act(t.Context(), "undo"); true {
		if _, err := d.Undo(ctx5, b.ID()); err == nil {
			t.Fatal("undone twice")
		}
	}
	log, err := d.Log(t.Context(), LogQuery{}, "de")
	if err != nil || len(log) != 4 || log[2].Undone == 0 || log[0].ByName != "Mara" {
		t.Fatalf("%+v %v", log, err)
	}
	// Something hangs on the firm: its adding is not undone alone, and nothing is half done.
	if _, err := d.Insert(t.Context(), "person", Set{"firm": id, "name": "Eva"}); err != nil {
		t.Fatal(err)
	}
	ctx6, _ := act(t.Context(), "undo")
	if _, err := d.Undo(ctx6, a.ID()); err == nil {
		t.Fatal("a firm with people went")
	}
	if n, _ := One[int](t.Context(), d, `SELECT count(*) FROM firm`); n != 1 {
		t.Fatal("the firm is gone")
	}
}

// A list is taken back: what somebody has worked on since stays and is named, and what the app only read
// out of it goes along. Taken back itself, the undo brings all of it again.
func TestUndoOfManyKeepsWhatIsMoreByNow(t *testing.T) {
	d := open(t)
	d.Derives("read")
	add := func(ctx context.Context, table string, s Set) int64 {
		t.Helper()
		id, err := d.Insert(ctx, table, s)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	ctx, list := act(t.Context(), "list")
	firms, people := map[string]int64{}, map[string]int64{}
	for _, n := range []string{"Called", "Read", "Renamed", "Only listed", "Undone"} {
		firms[n] = add(ctx, "firm", Set{"name": n})
		people[n] = add(ctx, "person", Set{"firm": firms[n], "name": "Eva"})
	}
	hand, _ := act(t.Context(), "call")
	add(hand, "call", Set{"person": people["Called"], "title": "Rückruf"})
	self, _ := act(t.Context(), "read")
	add(who.As(self, who.Auto), "call", Set{"person": people["Read"], "title": "found in it"})
	for n, to := range map[string]string{"Renamed": "Renamed by hand", "Undone": "Something else"} {
		ctx, a := act(t.Context(), "rename")
		if err := d.Update(ctx, "firm", firms[n], Set{"name": to}); err != nil {
			t.Fatal(err)
		}
		if n == "Undone" {
			ctx, _ = act(t.Context(), "undo")
			if _, err := d.Undo(ctx, a.ID()); err != nil {
				t.Fatal(err)
			}
		}
	}
	card := add(self, "proposal", Set{"title": "Call them", "ref": fmt.Sprint("firm/", firms["Read"]), "at": Now()})
	is := func(when, want string) {
		t.Helper()
		names, err := All[string](t.Context(), d, `SELECT name FROM firm ORDER BY id`)
		calls, err2 := One[int](t.Context(), d, `SELECT count(*) FROM call`)
		state, err3 := One[string](t.Context(), d, `SELECT state FROM proposal WHERE id=?`, card)
		if got := fmt.Sprintf("%v %d %s", names, calls, state); err != nil || err2 != nil || err3 != nil || got != want {
			t.Fatalf("%s: %s instead of %s (%v %v %v)", when, got, want, err, err2, err3)
		}
	}
	ctx, u := act(t.Context(), "undo")
	got, err := d.Undo(ctx, list.ID())
	if err != nil || fmt.Sprint(got.Stays) != "[Called Renamed by hand]" || got.More != 0 {
		t.Fatalf("%+v %v", got, err)
	}
	is("taken back", "[Called Renamed by hand] 1 gone")
	ctx, _ = act(t.Context(), "undo")
	if _, err := d.Undo(ctx, u.ID()); err != nil {
		t.Fatal(err)
	}
	is("here again", "[Called Read Renamed by hand Only listed Undone] 2 open")

	// One thing alone goes with what came to it by itself, until somebody has done something there.
	for _, byHand := range []bool{false, true} {
		ctx, one := act(t.Context(), "add")
		p := add(ctx, "person", Set{"firm": add(ctx, "firm", Set{"name": "Alone"}), "name": "Eva"})
		mail, _ := act(t.Context(), "mail")
		add(who.As(mail, who.Auto), "call", Set{"person": p, "title": "wrote"})
		if byHand {
			add(hand, "call", Set{"person": p, "title": "Rückruf"})
		}
		ctx, _ = act(t.Context(), "undo")
		if _, err := d.Undo(ctx, one.ID()); (err != nil) != byHand {
			t.Fatalf("by hand %v: %v", byHand, err)
		}
	}
}

func TestUndoBringsBackWhatWasDeleted(t *testing.T) {
	d := open(t)
	id, _ := d.Insert(t.Context(), "firm", Set{"name": "Weg"})
	p, _ := d.Insert(t.Context(), "person", Set{"firm": id, "name": "Eva"})
	if _, err := d.Insert(t.Context(), "link", Set{"a": id, "b": p}); err != nil {
		t.Fatal(err)
	}
	ctx, a := act(t.Context(), "delete")
	err := d.Do(ctx, func(ctx context.Context, tx *Tx) error {
		for _, q := range []string{`DELETE FROM link`, `DELETE FROM person`, `DELETE FROM firm`} {
			if _, err := tx.ExecContext(ctx, q); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, u := act(t.Context(), "undo")
	if got, err := d.Undo(ctx, a.ID()); err != nil || got.Back != 3 {
		t.Fatal(got, err)
	}
	if n, _ := One[int](t.Context(), d, `SELECT count(*) FROM person JOIN firm ON firm.id=person.firm JOIN link ON link.a=firm.id`); n != 1 {
		t.Fatal("not all of it is back")
	}
	// An undo is undone like anything else.
	ctx, _ = act(t.Context(), "undo")
	if _, err := d.Undo(ctx, u.ID()); err != nil {
		t.Fatal(err)
	}
	if n, _ := One[int](t.Context(), d, `SELECT count(*) FROM person`); n != 0 {
		t.Fatal("the undo was not undone")
	}
}

func TestLogIsOnlyAddedTo(t *testing.T) {
	d := open(t)
	ctx, _ := act(t.Context(), "add")
	if _, err := d.Insert(ctx, "firm", Set{"name": "A"}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`DELETE FROM kit_act`, `UPDATE kit_act SET by_name='x'`, `DELETE FROM kit_change`} {
		if _, _, err := d.Exec(t.Context(), q); err == nil {
			t.Fatalf("%s went through", q)
		}
	}
}

func TestForgetLeavesTheEntryWithoutItsContent(t *testing.T) {
	d := open(t)
	ctx, a := act(t.Context(), "add")
	id, err := d.Insert(ctx, "firm", Set{"name": "Ben Müller"})
	if err != nil {
		t.Fatal(err)
	}
	Note(ctx, "firm/1", "Ben Müller")
	ctx, b := act(t.Context(), "rename")
	Note(ctx, "firm/1", "Ben Müller")
	if err := d.Update(ctx, "firm", id, Set{"name": "Ben Kurz"}); err != nil {
		t.Fatal(err)
	}
	ctx, _ = act(t.Context(), "forget")
	if err := d.Forget(ctx, map[string][]int64{"firm": {id}}, "firm/1"); err != nil {
		t.Fatal(err)
	}
	if n, _ := One[int](t.Context(), d, `SELECT (SELECT count(*) FROM kit_change WHERE before LIKE '%Ben%' OR after LIKE '%Ben%') + (SELECT count(*) FROM kit_act WHERE note LIKE '%Ben%') + (SELECT count(*) FROM firm)`); n != 0 {
		t.Fatal("something of them is left")
	}
	if es, _ := d.Log(t.Context(), LogQuery{}, "en"); len(es) != 3 || es[1].ByName != "Mara" {
		t.Fatalf("the entries: %+v", es)
	}
	ctx, _ = act(t.Context(), "undo")
	if u, err := d.Undo(ctx, b.ID()); err != nil || u.Back != 0 {
		t.Fatalf("undone after all: %+v %v", u, err)
	}
	if _, err := d.write.ExecContext(t.Context(), `UPDATE kit_act SET note='x' WHERE id=?`, a.ID()); err == nil {
		t.Fatal("the log can be written over")
	}
}
