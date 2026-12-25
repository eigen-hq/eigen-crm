package crm

import (
	"context"
	"testing"

	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/who"
)

// info@ is where customers write to, so everybody answers from it. Any other address is its person's.
func TestAMailboxOfEverybody(t *testing.T) {
	b := start(t, true)
	ben := who.With(t.Context(), who.Person{Sub: "ben", Name: "Ben", Via: who.Page, Lang: "de"})
	link := func(ctx context.Context, address string) Mailbox {
		t.Helper()
		all := role(address)
		x, err := b.connect(ctx, Mailbox{Kind: "other", Address: address, Name: b.writesAs(ctx, who.From(ctx), all), Sub: me(ctx), Everyone: all}, "")
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	from := func(ctx context.Context, address string) string {
		x, err := b.sender(ctx, address, nil)
		if err != nil {
			return "no"
		}
		return x.Name + " " + x.Address
	}
	mine := ida(t.Context(), who.Page)
	info, own := link(mine, "info@rad.example"), link(mine, "ida@rad.example")
	if !info.Everyone || own.Everyone || from(ben, info.Address) != b.Company(ben)+" info@rad.example" || from(ben, own.Address) != "no" {
		t.Errorf("%+v %+v %s", info, own, from(ben, info.Address))
	}
	if got := from(mine, ""); got != "Ida Brandt ida@morgenrot.example" {
		t.Error("one's own comes first, not", got)
	}
	// Somebody types its password anew: it stays with the one who has it.
	if x := link(ben, "info@rad.example"); x.ID != info.ID || x.Sub != "ida" {
		t.Errorf("%+v", x)
	}
	if _, err := op.Call[Mailbox](ben, b.R, "changeMailbox", map[string]any{"id": info.ID, "everyone": false}); err == nil {
		t.Error("a colleague took it")
	}
	if x := do[Mailbox](b, "changeMailbox", map[string]any{"id": info.ID, "everyone": false}); x.Everyone || x.Name != "Ida Brandt" || from(ben, info.Address) != "no" {
		t.Errorf("%+v", x)
	}
	// What its person said holds when it is connected again.
	if x := link(mine, "info@rad.example"); x.Everyone {
		t.Error("it is everybody's again")
	}
	b.undo("changeMailbox")
	if from(ben, info.Address) == "no" {
		t.Error("undo did not bring it back")
	}
	if code := refused(b, "changeMailbox", map[string]any{"id": 1, "everyone": true}); code != "cell-decides" {
		t.Error(code)
	}
	// Its person leaves for good. Theirs goes, the company's stays and goes on being read.
	if _, _, err := b.DB.Exec(b.rule(), `UPDATE kit_person SET active=0, gone=1 WHERE sub='ida'`); err != nil {
		t.Fatal(err)
	}
	if err := b.leftBoxes(b.rule()); err != nil {
		t.Fatal(err)
	}
	if n, m := count(b, `mailbox WHERE address='info@rad.example'`), count(b, `mailbox WHERE address='ida@rad.example'`); n != 1 || m != 0 {
		t.Error(n, m)
	}
	if x := link(ben, "info@rad.example"); x.Sub != "ben" || !x.Everyone {
		t.Errorf("%+v", x)
	}
}
