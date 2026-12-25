package crm

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/op"
	"github.com/eigen-hq/eigen-kit/who"
)

// An assistant writes a whole mail with its goodbye. The card and the mail have one, in the mail's language.
func TestOneGoodbyeIsEnough(t *testing.T) {
	b := start(t, true)
	x := b.named("Café Lindgrün")
	to := do[Whole](b, "getCompany", map[string]any{"id": x.ID}).People[0].Mails[0]
	lay := func(text string) (in mailIn, asks string) {
		t.Helper()
		out, err := op.Call[desk.Waiting](ida(t.Context(), who.Assistant), b.R, "sendMail", map[string]any{"companyId": x.ID, "to": []string{to}, "subject": "Montag", "text": text})
		if err != nil {
			t.Fatal(err)
		}
		p, err := b.Desk.Get(ida(t.Context(), who.Page), out.Proposal)
		if err != nil || json.Unmarshal(p.Input, &in) != nil {
			t.Fatal(err)
		}
		return in, b.R.Get("sendMail").Text(ida(t.Context(), who.Page), p.Input)
	}
	if in, asks := lay("Hallo Lena,\n\nder Kaffee kommt am Montag.\n\nViele Grüße\nIda"); in.Text != "Hallo Lena,\n\nder Kaffee kommt am Montag." || in.Bye != "" || strings.Count(asks, "Viele Grüße") != 1 {
		t.Errorf("%+v\n%s", in, asks)
	}
	if in, asks := lay("Hi Lena,\n\nyour coffee is on its way and we will be there on Monday."); in.Bye != "Best regards" || !strings.HasSuffix(asks, "Best regards\nIda Brandt") {
		t.Errorf("%+v\n%s", in, asks)
	}
}
