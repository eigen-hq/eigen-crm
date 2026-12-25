package crm

import (
	"testing"

	"github.com/eigen-hq/eigen-kit/who"
)

func TestAFileIsTheirsUntilItStandsSomewhere(t *testing.T) {
	b := start(t, true)
	id := b.file("Kalkulation.txt", "Nur für mich.")
	mara := who.With(t.Context(), who.Person{Sub: "mara", Name: "Mara Wendt", Via: who.Page, Lang: "de"})
	opens := func(want bool) {
		t.Helper()
		if _, err := b.File(mara, id); (err == nil) != want {
			t.Fatalf("a colleague opens it: %v, want %v", err, want)
		}
	}
	opens(false)
	if _, err := b.File(ida(t.Context(), who.Page), id); err != nil {
		t.Fatal("whoever brought it opens it", err)
	}
	do[any](b, "addMoment", map[string]any{"companyId": b.named("Hotel Astra").ID, "kind": "note", "text": "Die Kalkulation dazu.", "fileIds": []int64{id}})
	opens(true)
	b.undo("addMoment")
	opens(false)
	id = do[Shelved](b, "keepPaper", map[string]any{"fileId": id, "name": "Kalkulation"}).Paper.FileID
	opens(true)
}
