package crm

import (
	"context"
	"strings"

	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/words"
)

// Readers says who gets to see the mail that comes in here. People read it before they connect a
// mailbox, so it is what the program does, never what it means to do: sort, judge and welcome in
// mailbox.go, whoever may open this app, and the model that really answers.
type Readers struct {
	AI      string   `json:"ai" jsonschema:"which AI reads, who runs it, and whether the texts leave the cell for it"`
	Kept    string   `json:"kept" jsonschema:"what is not taken in"`
	Seen    string   `json:"seen" jsonschema:"who here sees the mails with customers"`
	Models  []string `json:"models" jsonschema:"the models that read here, by their names; empty: none has answered yet"`
	Outside bool     `json:"outside" jsonschema:"the texts leave the cell for the AI"`
	People  []string `json:"people" jsonschema:"everybody who may open the CRM"`
}

func (c *CRM) readers() {
	op.Add(c.R, op.Op{Name: "getReaders", Kind: op.Read, Rare: true, Title: words.T{De: "Wer die Mails liest", En: "Who reads your mail"},
		About: "Who reads the mail that comes in here: which AI and where it runs, what is not kept, and which colleagues see it. For \"who looks in here\", \"where does our data go\". Give its three sentences as they are."},
		func(ctx context.Context, _ none) (Readers, error) {
			ps, err := c.Auth.People(ctx)
			if err != nil {
				return Readers{}, err
			}
			var out Readers
			var others []string
			for _, p := range ps {
				out.People = append(out.People, p.Name)
				if p.Sub != me(ctx) {
					others = append(others, p.Name)
				}
			}
			out.AI, out.Models, out.Outside = c.thinks(ctx)
			out.Kept = said(ctx, "Was nicht zu Kunden gehört, nehme ich nicht auf. Von Privatem, Werbung und Lieferanten bleibt nur die Adresse und ein Stichwort, warum.",
				"Anything that has nothing to do with customers stays out. From private email, advertising and suppliers I keep only the address and a word on why.")
			switch n := len(others); {
			case n == 0:
				out.Seen = said(ctx, "Mails mit Kunden siehst hier bisher nur du, und jeder, den eure Verwaltung später ins CRM lässt.", "So far only you see emails with customers here, and anyone an admin lets into the CRM later.")
			case n > 6:
				out.Seen = said(ctx, "Mails mit Kunden sehen auch deine "+itoa(n)+" Kollegen, die das CRM öffnen dürfen.", "The "+itoa(n)+" colleagues who may open the CRM see emails with customers too.")
			default:
				out.Seen = said(ctx, "Mails mit Kunden sehen auch deine Kollegen im CRM: ", "Your colleagues in the CRM see emails with customers too: ") + andList(others, said(ctx, " und ", " and ")) + "."
			}
			return out, nil
		})
}

func andList(names []string, and string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + and + names[len(names)-1]
}

// makers are the names people know of who runs a model; any other stands as the cell calls it.
var makers = map[string]string{"anthropic": "Anthropic", "openai": "OpenAI", "mistral": "Mistral", "google": "Google", "gemini": "Google", "azure": "Microsoft Azure", "bedrock": "Amazon Bedrock"}

// thinks says which AI reads here. What the cell runs itself is called cell there.
func (c *CRM) thinks(ctx context.Context) (says string, models []string, outside bool) {
	const few, wenige = " Of a new sender it reads three mails at most to see whether they are a customer.", " Von einem neuen Absender liest sie höchstens drei Mails, um zu sehen, ob es ein Kunde ist."
	if !c.AI.Ready() {
		return said(ctx, "Noch liest hier niemand mit, denn in der Zelle ist keine KI eingeschaltet.", "Nobody reads along yet, for no AI is switched on in the cell."), nil, false
	}
	if c.Demo && c.AI.HTTP != nil {
		return said(ctx, "In dieser Beispielfirma lesen feste Regeln statt einer KI. In eurer Zelle steht hier, welches Modell liest und wer es betreibt.", "In this example company fixed rules read instead of an AI. In your own cell this line says which model reads and who runs it."), nil, false
	}
	var here, there []string
	for _, b := range c.AI.Behind() {
		models = append(models, b.Model)
		switch {
		case b.By == "cell":
			here = append(here, b.Model)
		case b.By != "":
			there = append(there, b.Model+said(ctx, " von ", " by ")+or(makers[strings.ToLower(b.By)], b.By))
		}
	}
	and := said(ctx, " und ", " and ")
	switch {
	case len(there) > 0:
		return said(ctx, "Gelesen werden sie von einer KI: "+andList(there, and)+". Dafür gehen die Texte aus eurer Zelle dorthin."+wenige, "An AI reads them: "+andList(there, and)+". For that the texts leave your cell and go there."+few), models, true
	case len(here) > 0:
		return said(ctx, "Gelesen werden sie von einer KI, die in eurer eigenen Zelle läuft: "+andList(here, and)+". Kein Text verlässt sie dafür."+wenige, "An AI that runs in your own cell reads them: "+andList(here, and)+". No text leaves it for that."+few), models, false
	}
	return said(ctx, "Gelesen werden sie von der KI, die eure Verwaltung in der Zelle eingestellt hat. Welche das ist, steht in der Console unter KI."+wenige, "The AI an admin chose for the cell reads them. Which one it is is in the console, under AI."+few), models, false
}
