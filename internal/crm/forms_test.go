package crm

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/eigen-hq/eigen-kit/form"
	"github.com/eigen-hq/eigen-kit/words"
)

// What somebody types into a form, and what stands in its fields then. ~ is what was assumed.
func TestASentenceFillsEachForm(t *testing.T) {
	b := start(t, true)
	y := time.Now().In(b.Config.Zone).Year()
	friday := form.Days("Freitag", time.Now().In(b.Config.Zone))[0].Last
	for _, x := range []struct{ form, about, words, want string }{
		{"person", "company/1", "Jana Fiedler, leitet den Einkauf, 0171 2345678, jana.fiedler@hafen.example", "mails=jana.fiedler@hafen.example mobile=0171 2345678 name=Jana Fiedler role=Leitung Einkauf"},
		{"person", "company/1", "Dr. Karim Haddad, Küchenchef, 040 123456, bitte nicht vor zehn anrufen", "about=Bitte nicht vor zehn anrufen name=Dr. Karim Haddad phone=040 123456 role=Küchenchef"},
		{"person", "company/1", "Mia Wolf runs the bar, mia@hafen.example", "mails=mia@hafen.example name=Mia Wolf role=Head of bar"},
		{"person", "company/1", "miriam.sommer@hafen.example", "mails=miriam.sommer@hafen.example name~Miriam Sommer"},
		{"person", "person/1", "neue Nummer 0171 2345678", "mobile=0171 2345678"},
		{"customer", "", "Hotel Astra in Hamburg, Frau Kessler, 040 1234567", "city=Hamburg name=Hotel Astra person=Frau Kessler phone=040 1234567"},
		{"customer", "", "Gesa Eichner, gesa@gmx.de", "mail=gesa@gmx.de name=Gesa Eichner"},
		{"customer", "", "Brandt & Partner GmbH, Hafenstraße 4, 20457 Hamburg", "city=Hafenstraße 4, 20457 Hamburg name=Brandt & Partner GmbH"},
		{"customer", "", "lena.vogt@seeblick.example", "mail=lena.vogt@seeblick.example name~seeblick.example person~Lena Vogt"},
		{"customer", "", "www.seeblick.example", "name=www.seeblick.example"},
		{"deal", "company/1", "20 kg Espresso im Monat für 480 €, sie entscheiden bis Freitag", "amount=48000 closeOn=" + friday + " per~month title=20 kg Espresso im Monat"},
		{"deal", "company/1", "Siebträger für 4.800 € einmalig, Angebot ist raus", "amount=480000 per=once stage=offer title=Siebträger"},
		{"deal", "deal/1", "doch nur 600 € im Monat, ruht bis Freitag", "amount=60000 per=month restUntil=" + friday},
		{"company", "company/1", "umgezogen in die Hafenstraße 4, 20457 Hamburg, Rechnungen an buchhaltung@hafen.example, USt-ID DE 123 456 789", "billingMail=buchhaltung@hafen.example city=Hamburg street=Hafenstraße 4 vat=DE123456789 zip=20457"},
		{"goal", "", "im ersten Quartal 2030 60.000 €, davon Ben 20k", "all=6000000 parts=map[ben:2000000] per~year quarter=2030-Q1"},
		{"goal", "", fmt.Sprintf("bis Ende Dezember %d 5.000 € einmalig", y), fmt.Sprintf("all=500000 per=once quarter=%d-Q4", y)},
		{"promise", "company/1", "Muster schicken bis Freitag", "due=" + friday + " text=Muster schicken"},
		{"promise", "company/1", "Sie melden sich am Freitag wegen der Mengen", "due=" + friday + " ours=false text=melden sich, wegen der Mengen"},
	} {
		r := do[form.Read](b, "readForm", form.In{Form: x.form, About: x.about, Words: x.words, Deep: true})
		var l []string
		for _, k := range slices.Sorted(maps.Keys(r.Fields)) {
			v := r.Fields[k]
			sign := "="
			if v.Quote == "" {
				sign = "~"
				if words.Read(v.Why, "de") == "" {
					t.Errorf("%q: %s is assumed and does not say why", x.words, k)
				}
			}
			l = append(l, fmt.Sprintf("%s%s%v", k, sign, v.Value))
		}
		if got := strings.Join(l, " "); got != x.want {
			t.Errorf("%s: %q\n got %s\nwant %s", x.form, x.words, got, x.want)
		}
	}
}
