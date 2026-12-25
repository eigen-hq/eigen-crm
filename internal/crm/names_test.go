package crm

import "testing"

func TestNamesAsPeopleWriteThem(t *testing.T) {
	for in, want := range map[string]string{
		"Dr. Sommer, Miriam":        "Dr. Miriam Sommer",
		"Sommer, Dr. Miriam":        "Dr. Miriam Sommer",
		"Herr Tim Wolf":             "Tim Wolf",
		"Herrn Prof. Dr. med. Wolf": "Prof. Dr. Wolf",
		"Frau Sommer":               "Frau Sommer",
		"SOMMER Miriam":             "Miriam Sommer",
		"MIRIAM SOMMER":             "Miriam Sommer",
		"von der Heide, Jan-Ole":    "Jan-Ole von der Heide",
		"Dipl.-Ing. Karin Holt":     "Karin Holt",
		"tim wolf":                  "Tim Wolf",
		"Wolf, Tim, Dr.":            "Dr. Tim Wolf",
	} {
		if got, _ := called(in, ""); got != want {
			t.Errorf("%q: %q, not %q", in, got, want)
		}
	}
	if n, r := called("Miriam Sommer, Leitung Einkauf", ""); n != "Miriam Sommer" || r != "Leitung Einkauf" {
		t.Error(n, r)
	}
	if n, _ := called("Wolf", "Herr"); n != "Herr Wolf" {
		t.Error(n)
	}
	for _, x := range [][3]string{{"Miriam Sommer", "M. Sommer", "y"}, {"Dr. Miriam Sommer", "Frau Sommer", "y"}, {"Tim Harms", "Rolf Harms", ""}, {"Sommer, Miriam", "Miriam Sommer", "y"}} {
		if sameHuman(x[0], x[1]) != (x[2] == "y") {
			t.Error(x)
		}
	}
	if len(several("Frau Sommer / Herr Krüger")) != 2 || len(several("Herr und Frau Wolf")) != 1 || len(several("Frau Sommer und Herr Krüger")) != 2 || len(several("Sommer")) != 1 {
		t.Error("several people in one cell")
	}
}

func TestOneCompanyInAllItsForms(t *testing.T) {
	for _, x := range [][2]string{{"Müller Bau GmbH", "MUELLER BAU"}, {"Müller Bau GmbH & Co. KG", "Fa. Müller Bau G.m.b.H."}, {"Holz Wolf e.K.", "Holz Wolf e. Kfm."}, {"Weber und Söhne OHG", "Weber & Söhne"}, {"Nordlicht UG (haftungsbeschränkt)", "Nordlicht UG"}} {
		if bare(x[0]) != bare(x[1]) {
			t.Errorf("%q is %q, %q is %q", x[0], bare(x[0]), x[1], bare(x[1]))
		}
	}
	if bare("AG City") == bare("City") || bare("Müller Bau") == bare("Müller Dach") {
		t.Error("two companies became one")
	}
	for _, n := range []string{"Holz Wolf e.K.", "Kanzlei am Markt", "Hotel Astra", "4711 Duft", "Weber & Söhne"} {
		if !isFirm(n) || isHuman(n) {
			t.Error(n, "is a company")
		}
	}
	for _, n := range []string{"Miriam Sommer", "Sommer, Miriam", "Herr Wolf", "Dr. Karin Holt"} {
		if !isHuman(n) {
			t.Error(n, "is a person")
		}
	}
}

func TestAddressInOneCell(t *testing.T) {
	for in, want := range map[string][4]string{
		"Hauptstr. 5, 70173 Stuttgart":               {"Hauptstr. 5", "70173", "Stuttgart", ""},
		"Hauptstr. 5\n70173 Stuttgart\nDeutschland":  {"Hauptstr. 5", "70173", "Stuttgart", "DE"},
		"Hauptstr. 5a 70173 Stuttgart":               {"Hauptstr. 5a", "70173", "Stuttgart", ""},
		"D-70173 Stuttgart":                          {"", "70173", "Stuttgart", "DE"},
		"Ring 7, A-1010 Wien":                        {"Ring 7", "1010", "Wien", "AT"},
		"Bad Homburg":                                {"", "", "Bad Homburg", ""},
		"Hinterhaus, Gartenweg 3, 20457 Hamburg, DE": {"Hinterhaus, Gartenweg 3", "20457", "Hamburg", "DE"},
	} {
		s, z, c, l := address(in)
		if got := [4]string{s, z, c, l}; got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
}

func TestANumberInAnyWriting(t *testing.T) {
	for _, s := range []string{"0711 2345 678", "0711/2345-678", "+49 (0) 711 2345678", "0049 711 2345678", "(0711) 23 45 678", "+49711-2345678", "497112345678", "Tel. 0711.2345678"} {
		if d := dial(s, ""); d != "+497112345678" {
			t.Errorf("%q: %s", s, d)
		}
	}
	if dial("01 5550 12", "AT") != "+431555012" || dial("2345678", "") != "2345678" {
		t.Error(dial("01 5550 12", "AT"), dial("2345678", ""))
	}
	// A spreadsheet took them for amounts and dropped the zero.
	if tidy("7112345678", "") != "07112345678" || tidy("497112345678", "DE") != "+49 7112345678" || tidy("0711/2345-0", "") != "0711/2345-0" {
		t.Error(tidy("7112345678", ""), tidy("497112345678", "DE"))
	}
	for _, x := range []struct {
		q, has string
		want   int
	}{{"0711 2345 678", "+49 711 2345-678", 3}, {"0711 2345 678", "0711/2345-0", 1}, {"0711 2345", "0711 2345-678", 2}, {"2345678", "0711 2345-678", 3}, {"0711 9345 678", "0711 2345-0", 0}} {
		n, ok := numberOf(x.q)
		if !ok || match(n, x.has, "") != x.want {
			t.Errorf("%v: %d", x, match(n, x.has, ""))
		}
	}
	if _, ok := numberOf("Hotel 2000"); ok {
		t.Error("words are no number")
	}
	if !mobile("0171 5550 913", "") || mobile("0711 2345", "") {
		t.Error("whose phone it is")
	}
}

func TestSignature(t *testing.T) {
	g, ok := signature("Viele Grüße\n\nDr. Miriam Sommer\nLeiterin Einkauf\n\nHotel Seeblick GmbH & Co. KG\nUferstraße 12a | 88131 Lindau\nT +49 (0)8382 1234-15 | F +49 8382 1234-99\nMobil: 0171 / 234 56 78\nmiriam.sommer@seeblick-lindau.example\nwww.seeblick-lindau.example\n\nGeschäftsführer: Tim Wolf, Amtsgericht Kempten HRB 1234")
	if !ok || g.Person != "Dr. Miriam Sommer" || g.Role != "Leiterin Einkauf" || g.Company != "Hotel Seeblick GmbH & Co. KG" || g.Street != "Uferstraße 12a" || g.Zip != "88131" || g.City != "Lindau" || g.Phone != "+49 (0)8382 1234-15" || g.Mobile != "0171 / 234 56 78" || g.Mails[0] != "miriam.sommer@seeblick-lindau.example" || g.Website != "www.seeblick-lindau.example" {
		t.Errorf("%+v %v", g, ok)
	}
	if g, ok := signature("Können wir morgen über das Angebot sprechen? Ich bin bis vier im Büro."); ok {
		t.Errorf("no signature, but %+v", g)
	}
}
