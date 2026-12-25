package crm

import (
	"regexp"
	"slices"
	"strings"
	"time"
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
