package crm

import (
	"regexp"
	"strconv"
	"strings"
)

var askedColumn = regexp.MustCompile(`(?m)^(\d+)\. ([^:\n]*):`)

// demoList answers for a model where a list or a card is read. nil: it was about something else.
func demoList(f map[string]bool, text string) any {
	switch {
	case f["columns"] && len(f) == 1:
		type guess struct {
			N  int    `json:"n"`
			Is string `json:"is"`
		}
		out := []guess{}
		for _, g := range askedColumn.FindAllStringSubmatch(text, -1) {
			n, _ := strconv.Atoi(g[1])
			out = append(out, guess{n, string(isKept)})
		}
		return map[string]any{"columns": out}
	case f["people"] && len(f) == 1:
		if g, ok := signature(text); ok {
			return map[string]any{"people": []Given{g}}
		}
		if strings.Contains(text, "File "+demoCardName) {
			return map[string]any{"people": []Given{demoCard}}
		}
		return map[string]any{"people": []Given{}}
	}
	return nil
}

// demoCard is what stands on the business card in demodata/.
const demoCardName = "visitenkarte"

var demoCard = Given{Company: "Hafenkontor Nord GmbH", Person: "Jette Albers", Role: "Office Management", Mails: []string{"jette.albers@hafenkontor-nord.example"}, Phone: "040 5550 172-21", Mobile: "0171 555 0172", Website: "hafenkontor-nord.example", Street: "Am Sandtorkai 18", Zip: "20457", City: "Hamburg", Country: "DE"}
