package crm

import "testing"

func TestWhoCalled(t *testing.T) {
	b := start(t, false)
	do[TakenIn](b, "takeInContacts", map[string]any{"entries": []Given{
		{Company: "Seeblick GmbH", Phone: "0711/23 45-0", Website: "seeblick.example"},
		{Company: "Seeblick GmbH", Person: "Miriam Sommer", Phone: "+49 (0)711 2345-678", Mobile: "0171 5550199", Mails: []string{"sommer@seeblick.example"}},
		{Company: "Kanzlei Nord", Person: "Tim Wolf", Phone: "040 555010"},
	}})
	who := func(q string) string {
		p := do[People](b, "findPeople", map[string]any{"q": q})
		x := do[Companies](b, "findCompanies", map[string]any{"q": q})
		out := ""
		if len(p.People) == 1 {
			out = p.People[0].Name
		}
		for _, c := range x.Companies {
			out += "@" + c.Name
		}
		if x.Near {
			out += "?"
		}
		return out
	}
	for q, want := range map[string]string{
		"0711 2345 678": "Miriam Sommer@Seeblick GmbH", "+497112345678": "Miriam Sommer@Seeblick GmbH", "0049 711 2345678": "Miriam Sommer@Seeblick GmbH", "2345-678": "Miriam Sommer@Seeblick GmbH", "01715550199": "Miriam Sommer@Seeblick GmbH",
		"0711 23450": "@Seeblick GmbH", "0711 2345 99": "Miriam Sommer@Seeblick GmbH?", "040/55 50 10": "Tim Wolf@Kanzlei Nord", "030 999999": "", "Sommer": "Miriam Sommer@Seeblick GmbH",
	} {
		if got := who(q); got != want {
			t.Errorf("%s: %q, want %q", q, got, want)
		}
	}
}
