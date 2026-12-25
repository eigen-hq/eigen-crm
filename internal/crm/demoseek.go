package crm

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eigen-hq/eigen-kit/store"
)

var (
	eats     = regexp.MustCompile(`(?i)gastronom|essen gehen|restaurant|hospitality`)
	eateries = []string{"Hotel", "Café", "Bäckerei", "Tagung"}
	longAgo  = regexp.MustCompile(`(?i)\b(lang|lange|länger|ewig|long|ages|a while)\b`)
)

// demoWish reads the sentences of the example's search that its rules leave over: people who feed others, a long time.
func demoWish(system, text string) any {
	out := map[string]any{"only": "", "stage": "", "colleague": "", "cities": []string{}, "industries": []string{}, "amountFrom": 0, "amountTo": 0, "noneSince": "", "spokenSince": "", "details": []Detail{}, "words": []string{}}
	if buyers.MatchString(text) {
		out["only"] = "customers"
	}
	if eats.MatchString(text) {
		out["industries"] = slices.DeleteFunc(strings.Split(after(system, "Industries: "), "; "), func(s string) bool { return !slices.Contains(eateries, s) })
	}
	if longAgo.MatchString(text) {
		out["noneSince"] = time.Now().AddDate(0, -2, 0).Format(time.DateOnly)
	}
	return out
}

// demoLeftOut is whom the example's mail was sorted out for. One of them might be a customer.
func (c *CRM) demoLeftOut(ctx context.Context, at func(int, string) time.Time) error {
	for i, w := range [][5]string{
		{"kantine-elbufer.example", "Kantine Elbufer", "other", "fragt nach einer Rechnung vom Hoffest", "hallo@morgenrot.example"},
		{"kontor-hansa.example", "Rohkaffee Kontor Hansa", "other", "liefert euch den Rohkaffee", "hallo@morgenrot.example"},
		{"stb-lindemann.example", "Steuerbüro Lindemann", "other", "macht eure Buchhaltung", "ida@morgenrot.example"},
		{"roesterbedarf.example", "Rösterbedarf Süd", "other", "verkauft euch Tüten und Etiketten", "hallo@morgenrot.example"},
		{"praxis-sommerfeld.example", "Praxis Dr. Sommerfeld", "private", "bestätigt einen Arzttermin", "ida@morgenrot.example"},
		{"gastromesse.example", "Gastromesse Nord", "bulk", "", "hallo@morgenrot.example"},
		{"paket-nord.example", "Paket Nord", "bulk", "", "hallo@morgenrot.example"},
	} {
		if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_who (key,name,is_a,why,at,mailbox) VALUES (?,?,?,?,?,?)`, w[0], w[1], w[2], w[3], store.Time(at(-2-3*i, "10:20")), w[4]); err != nil {
			return err
		}
	}
	return nil
}

// demoDetails are details of the example's own, as they came with its old customer list.
func (c *CRM) demoDetails(ctx context.Context) error {
	for _, d := range [][3]string{{"Alster Digital GmbH", "Dienstag", "A"}, {"Café Lindgrün", "Dienstag", "A"}, {"Hotel Lotsenkoje", "Montag", "A"}, {"Praxis Dr. Vogt", "Donnerstag", "B"}, {"Druckerei Wellenkamp", "Donnerstag", "B"}, {"Backstube Flutlicht", "Montag", "B"}, {"Steuerbüro Vossgrund", "Donnerstag", "B"}} {
		id, err := store.One[int64](ctx, c.DB, `SELECT id FROM company WHERE name=?`, d[0])
		if err != nil {
			return err
		}
		for i, key := range []string{"Liefertag", "Preisgruppe"} {
			if _, err := c.DB.Insert(ctx, "fact", store.Set{"company_id": id, "key": key, "value": d[i+1], "by_sub": "jonas", "at": store.Now()}); err != nil {
				return err
			}
		}
	}
	return nil
}
