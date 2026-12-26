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
		{"customer", "", "Wir haben einen neuen Kunden, die Nordlicht GmbH aus Hamburg", "city=Hamburg name=Nordlicht GmbH"},
		{"customer", "", "Ich habe heute mit der Nordlicht GmbH telefoniert, Frau Peters", "name=Nordlicht GmbH person=Frau Peters"},
		{"customer", "", "Neuer Kunde: Café Sonne in Altona, Herr Tamm", "city=Altona name=Café Sonne person=Herr Tamm"},
		{"customer", "", "Wir haben einen neuen Kunden, Lindwurm", "name=Lindwurm"},
		{"customer", "", "Heute hat sich die Praxis Dr. Kern gemeldet, Tel 040 998877", "name=Praxis Dr. Kern phone=040 998877"},
		{"customer", "", "Die Hansen & Söhne GmbH & Co. KG, Kiel", "city=Kiel name=Die Hansen & Söhne GmbH & Co. KG"},
		{"customer", "", "wir haben mit der nordlicht gmbh gesprochen, in kiel", ""},
		{"deal", "company/1", "20 kg Espresso im Monat für 480 €, sie entscheiden bis Freitag", "amount=48000 closeOn=" + friday + " per~month title=20 kg Espresso im Monat"},
		{"deal", "company/1", "Siebträger für 4.800 € einmalig, Angebot ist raus", "amount=480000 per=once stage=offer title=Siebträger"},
		{"deal", "deal/1", "doch nur 600 € im Monat, ruht bis Freitag", "amount=60000 per=month restUntil=" + friday},
		{"company", "company/1", "umgezogen in die Hafenstraße 4, 20457 Hamburg, Rechnungen an buchhaltung@hafen.example, USt-ID DE 123 456 789", "billingMail=buchhaltung@hafen.example city=Hamburg street=Hafenstraße 4 vat=DE123456789 zip=20457"},
		{"goal", "", "im ersten Quartal 2030 60.000 €, davon Ben 20k", "all=6000000 parts=map[ben:2000000] per~year quarter=2030-Q1"},
		{"goal", "", fmt.Sprintf("bis Ende Dezember %d 5.000 € einmalig", y), fmt.Sprintf("all=500000 per=once quarter=%d-Q4", y)},
		{"promise", "company/1", "Muster schicken bis Freitag", "due=" + friday + " text=Muster schicken"},
		{"meeting", "company/1", "Freitag um 10 bei ihnen, Verkostung mit Frau Sommer", "day=" + friday + " from=10:00 personIds=[1] place=Große Elbstraße 112, 22767 Hamburg title=Verkostung"},
		{"meeting", "company/1", "Besuch am Freitag von 14 bis 15:30 Uhr bei uns", "day=" + friday + " from=14:00 place=Bei uns title=Besuch to=15:30"},
		{"meeting", "company/1", "Mühle einstellen, Freitag 9 Uhr, dauert zwei Stunden", "day=" + friday + " from=09:00 title=Mühle einstellen to=11:00"},
		{"meeting", "company/1", "Friday at 3 by phone, prices for next year", "day=" + friday + " from=15:00 place=Am Telefon title=Prices for next year"},
		{"meeting", "company/1", "Freitag 12:30 Uhr im Café Lindgrün", "day=" + friday + " from=12:30 place=Im Café Lindgrün title~Termin mit Hotel Astra"},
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

// What somebody put in by hand stays, and its words in the sentence turn up in no other field.
func TestAFieldByHandKeepsItsWords(t *testing.T) {
	b := start(t, true)
	for _, x := range []struct {
		form, words string
		has         map[string]any
		want        string
	}{
		{"customer", "Hotel Astra in Hamburg, Frau Kessler", map[string]any{"city": "Kiel"}, "name=Hotel Astra person=Frau Kessler"},
		{"customer", "Frau Kessler, Brandt GmbH, Hamburg", map[string]any{"city": "Kiel"}, "name=Brandt GmbH person=Frau Kessler"},
		{"customer", "Brandt GmbH, Frau Kessler", map[string]any{"name": "Brandt & Partner"}, "person=Frau Kessler"},
		{"person", "Jana Fiedler, leitet den Einkauf", map[string]any{"name": "Jana Fiedler-Voss"}, "role=Leitung Einkauf"},
		{"person", "Karim Haddad, Küchenchef, bitte nicht vor zehn anrufen", map[string]any{"role": "Koch"}, "about=Bitte nicht vor zehn anrufen name=Karim Haddad"},
		{"deal", "20 kg Espresso im Monat für 480 €", map[string]any{"title": "Espresso"}, "amount=48000 per~month"},
	} {
		r := do[form.Read](b, "readForm", form.In{Form: x.form, About: "company/1", Words: x.words, Has: x.has, Deep: true})
		var l []string
		for _, k := range slices.Sorted(maps.Keys(r.Fields)) {
			l = append(l, fmt.Sprintf("%s%s%v", k, map[bool]string{true: "=", false: "~"}[r.Fields[k].Quote != ""], r.Fields[k].Value))
		}
		if got := strings.Join(l, " "); got != x.want {
			t.Errorf("%s: %q\n got %s\nwant %s", x.form, x.words, got, x.want)
		}
	}
}
