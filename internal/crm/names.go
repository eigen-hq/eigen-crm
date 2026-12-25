package crm

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/eigen-hq/eigen-kit/table"
)

// How people write names and addresses into a list, and what they mean by it.

var (
	greeted  = regexp.MustCompile(`(?i)^(herrn?|hr\.?|frau|fr\.|mr\.?|mrs\.?|ms\.?|miss|madame|monsieur)(\s+|$)`)
	degree   = regexp.MustCompile(`(?i)(^|\s)((?:prof\.?|professor|dr\.?|doktor)(?:\s*(?:med\.?|dent\.?|vet\.?|jur\.?|iur\.?|rer\.?|nat\.?|pol\.?|phil\.?|oec\.?|ing\.?|h\.\s?c\.?|habil\.?))*)(\s|,|$)`)
	craft    = regexp.MustCompile(`(?i)(^|[\s,])(?:dipl\.?\s?-?\s?(?:ing|kfm|kffr|kauffrau|kaufmann|betriebsw|inform|psych|phys|biol|chem|vw|bw|päd|soz)\.?(?:\s?\((?:fh|ba|uni)\))?|mag\.|ing\.|m\.\s?a\.|b\.\s?a\.|m\.\s?sc\.?|b\.\s?sc\.?|mba|ll\.\s?m\.?|ra(?:in)?|stb)(\s|,|$)`)
	legalRaw = strings.NewReplacer("g.m.b.h.", "gmbh", "g. m. b. h.", "gmbh", "e. kfm.", "ek", "e.kfm.", "ek", "e. kfr.", "ek", "e.kfr.", "ek", "e. k.", "ek", "e.k.", "ek", "e. v.", "ev", "e.v.", "ev", "e. g.", "eg", "e.g.", "eg", "s. a.", "sa", "s.a.", "sa",
		"s.r.l.", "srl", "s.p.a.", "spa", "b.v.", "bv", "n.v.", "nv", "a.g.", "ag", "k.g.", "kg", "o.h.g.", "ohg", "(haftungsbeschränkt)", " haftungsbeschraenkt ", "haftungsbeschränkt", "haftungsbeschraenkt", " und ", " & ", " u. ", " & ", " and ", " & ", "+", " & ")
	legal = strings.Fields("gmbh mbh ggmbh gug ag kg kgaa ohg gbr ug haftungsbeschraenkt ek ev eg se ltd limited inc llc llp corp co company bv nv sa sarl srl spa sas aps oy plc partg partgmbb mbb partnerschaftsgesellschaft cie")
	// trade are parts of words that stand in a company's name and not in a person's.
	trade = strings.Fields(`praxis kanzlei hotel restaurant gasthaus gasthof gaststaette cafe kaffee autohaus baecker metzger fleischer apotheke verlag verein stiftung institut universitaet hochschule schule kita kindergarten klinik krankenhaus
		stadtwerke gemeinde landkreis ministerium verband genossenschaft handel service solution group gruppe holding consult beratung agentur studio werkstatt werft shop laden logistik spedition immobilien versicherung sparkasse druckerei tischlerei schreinerei zimmerei
		elektro sanitaer gartenbau media digital software system design architekt steuerberat ingenieur partner gebrueder soehne technik bauunternehm maschinenbau metallbau dachdecker maler hausverwaltung salon friseur physiotherapie zahnarzt brauerei weingut
		reisebuero catering coworking tagungshaus buero office theater museum labor pharma energie transport textil moebel fahrrad verarbeitung holzbau tiefbau hochbau stahlbau fensterbau ladenbau trockenbau innenausbau treppenbau haustechnik sanierung baumschule floristik
 		schlosserei glaserei fahrschule pension campingplatz imkerei molkerei pizzeria eisdiele bistro kantine schmuck juwelier optik drogerie boutique reinigung waescherei kosmetik physio pflegedienst seniorenheim altenheim pfarramt pfarrei feuerwehr sportverein landratsamt bauhof supermarkt gemeinschaft initiative kollektiv manufaktur handwerk montage`)
	// tradeWords stand for a firm only as a word of their own: a Bauer is somebody.
	tradeWords = strings.Fields("bau bar werk club team amt stadt haus studios bank co company blumen mode markt kirche schuetzen")
	firstNames = map[string]bool{}
)

func init() {
	for _, n := range strings.Fields(`achim adam adrian alex alexander alexandra ali alina andrea andreas andre angela angelika anita anja anke anna anne annette annika antje anton antonia armin arne astrid axel barbara bastian beate beatrix ben benedikt benjamin bernd bernhard bettina
		bianca bjoern boris brigitte britta bruno burkhard carina carla carmen carola caroline carsten catharina cathrin charlotte christa christian christiane christina christine christof christoph claas clara claudia clemens cornelia dagmar daniel daniela david dennis detlef diana dieter dietmar dirk
		dominik doris dorothea eberhard eckhard edith elena elisabeth elke ella emil emilia emma emre erik erika ernst erwin esther eva fabian fatma felix florian frank franz franziska fred frederik frieda friederike friedrich fritz gabi gabriele georg gerald gerd gerhard gertrud gisela gregor gudrun
		guenter guenther guido gustav hanna hannah hannelore hannes hans harald hartmut heide heidi heike heiko heiner heinrich heinz helen helena helga helmut hendrik henning henrik henrike herbert hermann holger horst hubert ida ilona ina ines inga inge ingeborg ingo ingrid irene iris isabel isabell isabella
		jan jana janine jannik jens jessica joachim joerg johann johanna johannes jonas josef judith julia julian juliane jule juergen jutta kai karin karl karla karolin karsten katharina katja katrin kathrin kerstin kevin kim klara klaus konrad konstantin kristin kristina kurt lara lars laura lea lena leon leonie
		linda lisa lothar louisa louis luca lucia ludwig luis luise lukas lutz magdalena maik maike malte mandy manfred manuel manuela marc marcel marco marcus mareike margarete margit maria marianne marie marina mario marion marius mark marko markus marlene martha martin martina mathias matthias max maximilian
		mehmet meike melanie merle michael michaela michel miriam mirjam mohamed mohammed monika moritz mustafa nadine nadja natalie nele nicola nicolas nicole niklas nikolai nils nina nora norbert olaf ole oliver olivia oskar otto pascal patricia patrick paul paula peter petra philip philipp pia rainer ralf ralph ramona
		regina reiner reinhard renate rene ricarda richard rita robert robin roland rolf roman ronald rosemarie rudolf ruediger ruth sabine sabrina samira samuel sandra sara sarah sascha sebastian selina silke silvia simon simone sofia sofie sonja sophia sophie stefan stefanie steffen steffi stephan stephanie susanne svea
		sven svenja sybille sylvia tamara tanja theo theresa thomas thorsten tilo tim timo tina tobias tom torben torsten ulrich ulrike ursula ute uta uwe valentin vanessa vera verena victoria viktor viktoria vincent volker walter waltraud wenke werner wilfried wilhelm willi winfried wolfgang yannick yasemin yusuf yvonne
		alois alfons aloisia annemarie annelies bartholomaeus burkhart christl elfriede ewald ferdinand gabriela georgine gottfried heinrike hedwig hermine hildegard hubertus ignaz irmgard johanne josefa josefine kaspar kilian korbinian kreszenz leonhard leopold lorenz ludmilla luzia magnus marianna mathilde maximiliane melchior nikolaus notburga
		otmar ottilie quirin resi rosa rosina rosi rupert schorsch sepp severin siegfried sieglinde theodor therese traudl trudi valentina veronika vinzenz vroni walburga waltraut wendelin wiebke willibald xaver zenzi ahmet ayse ayla emine fatima hasan hueseyin ibrahim murat serkan zeynep ewa jerzy krzysztof malgorzata marek
		james john mary linda william susan jennifer matthew mark george edward henry jack emily grace lucy alice kate jane joan pierre jean jacques marco giulia giovanni paolo carlos juan jose pedro miguel piotr anna katarzyna agnieszka tomasz pawel`) {
		firstNames[n] = true
	}
}

// bare is a company's name without what stands for its legal form, folded, so that Müller Bau, MUELLER
// BAU GmbH and Fa. Müller Bau GmbH & Co. KG are the same.
func bare(name string) string {
	var out []string
	for i, w := range tokens(name) {
		if i == 0 && (w == "firma" || w == "fa") || i > 0 && slices.Contains(legal, w) {
			continue
		}
		out = append(out, w)
	}
	return strings.Join(out, "")
}

func tokens(name string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(legalRaw.Replace(strings.ToLower(" "+name+" ")), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if f := table.Fold(w); f != "" {
			out = append(out, f)
		}
	}
	return out
}

var (
	// family are the words before a name that make a private household of it.
	family    = regexp.MustCompile(`(?i)^(?:fam\.?|familie|eheleute|ehepaar|family)\s+`)
	couple    = regexp.MustCompile(`^(?:(\p{L}[\p{L}-]+)\s+)?(\p{L}[\p{L}-]+)\s*(?:\bu\.|\bund\b|\band\b|&|\+)\s*(\p{L}[\p{L}-]+)(?:\s+(\p{L}[\p{L}-]+))?$`) // Huber Hans u. Gabi, Hans und Gabi Huber
	behind    = regexp.MustCompile(`^(.*?)\s*\(([^()]{3,})\)\s*$`)                                                                                           // Frau Brandl (Schwester v. Huber)
	addressed = regexp.MustCompile(`(?i)^(.+?)\s*,\s*((?:hr|fr|herrn?|frau|z\.\s?hd|zhd)\b.*)$`)                                                             // Gasthof zur Post, Hr. Obermeier
)

// bracketed is a name with something in brackets behind it that is no part of it: an address, or what they do.
var bracketed = regexp.MustCompile(`(?i)^([^()<>]*\pL)\s*[(<]([^()<>]*@[^()<>]*|[^()<>]*(?:leit|assist|verwalt|einkauf|vertrieb|buchhalt|sekret|chef|geschäfts|inhaber|technik|manage|head|sales|office|purchas|account)[^()<>]*)[)>]$`)

func fore(w string) bool { return firstNames[table.Fold(strings.Split(w, "-")[0])] }

// trades says whether a name carries a word, a sign or a number that no person is called by.
func trades(name string) bool {
	if formed(name) || strings.ContainsAny(name, "&0123456789") {
		return true
	}
	f, ws := table.Fold(name), tokens(name)
	if len(ws) == 2 && (fore(ws[0]) || fore(ws[1])) { // Anna Fleischer
		return slices.ContainsFunc(ws, func(w string) bool {
			return slices.Contains(tradeWords, w) || !slices.Contains(trade, w) && partOf(trade, w)
		})
	}
	return partOf(trade, f) || slices.ContainsFunc(tradeWords, func(w string) bool { return slices.Contains(ws, w) })
}

func partOf(words []string, s string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return strings.Contains(s, w) })
}

// buysAlone says whether a customer in a list is a person who buys for themselves. Something has to say
// so: how they are addressed, a first name, or an address at one of the big providers where nothing
// speaks of a firm.
func buysAlone(name string, big bool) bool {
	switch ws := strings.Fields(strings.ReplaceAll(name, ",", " ")); {
	case formed(name):
		return false
	case family.MatchString(name), greeted.MatchString(name), len(twoOf(name)) > 0:
		return true
	case degree.MatchString(name):
		return isHuman(name)
	case trades(name):
		return false
	case len(ws) > 1 && len(ws) < 5 && (fore(ws[0]) || fore(ws[len(ws)-1])):
		return true
	default:
		return big && len(ws) < 4
	}
}

// twoOf are the two people of a name such as "Huber Hans u. Gabi".
func twoOf(name string) []string {
	g := couple.FindStringSubmatch(strings.TrimSpace(name))
	if g == nil {
		return nil
	}
	switch a, b, c, d := g[1], g[2], g[3], g[4]; {
	case a != "" && d == "" && fore(b) && fore(c): // Huber Hans u. Gabi
		return []string{b + " " + a, c + " " + a}
	case a == "" && d != "" && fore(b) && fore(c): // Hans und Gabi Huber
		return []string{b + " " + d, c + " " + d}
	case a != "" && d != "" && fore(a) && fore(c): // Hans Huber und Gabi Moser
		return []string{a + " " + b, c + " " + d}
	}
	return nil
}

// turned says whether a list writes the last name first, by the names one can tell.
func turned(names []string) bool {
	first, last := 0, 0
	for _, n := range names {
		if w := strings.Fields(n); len(w) == 2 && !strings.Contains(n, ",") {
			if a, b := fore(w[0]), fore(w[1]); a && !b {
				first++
			} else if b && !a {
				last++
			}
		}
	}
	return last*4 > first
}

// turn puts a first name to the front where it stands behind: Müller Josef.
func turn(name string) string {
	if w := strings.Fields(name); len(w) == 2 && !strings.Contains(name, ",") && !fore(w[0]) && fore(w[1]) && !greeted.MatchString(name) && !degree.MatchString(name) {
		return w[1] + " " + w[0]
	}
	return name
}

// formed says whether a name carries a legal form, by which it is a company and quite sure one of its name.
func formed(name string) bool {
	ws := tokens(name)
	for i, w := range ws {
		if i > 0 && w != "co" && slices.Contains(legal, w) {
			return true
		}
	}
	return false
}

// isFirm says whether a name is a company's, as far as one can see.
func isFirm(name string) bool { return trades(name) && len(twoOf(name)) == 0 }

// isHuman says whether a name is a person's, as far as one can see.
func isHuman(name string) bool {
	if greeted.MatchString(name) {
		return !formed(name)
	}
	if at := degree.FindStringIndex(name); at != nil { // Dr. Kern, and not the Praxis Dr. Kern
		return !formed(name) && (at[0] == 0 || !trades(name[:at[0]]))
	}
	if isFirm(name) {
		return false
	}
	if last, first, ok := strings.Cut(name, ","); ok && len(strings.Fields(last)) <= 3 {
		w := strings.Fields(first)
		return len(w) > 0 && firstNames[table.Fold(strings.Split(w[0], "-")[0])]
	}
	w := strings.Fields(name)
	return len(w) > 1 && len(w) < 5 && firstNames[table.Fold(strings.Split(w[0], "-")[0])]
}

// called is a person's name as one says it: Dr. Miriam Sommer for "Sommer, Dr. Miriam", Tim Wolf for
// "Herr Tim Wolf". Where only the last name is known, Frau Sommer says more than Sommer. What stands
// behind a comma and is no name is what they do.
func called(said, salutation string) (name, role string) {
	s := strings.Join(strings.Fields(strings.Trim(strings.TrimSpace(said), ",;")), " ")
	if g := bracketed.FindStringSubmatch(s); g != nil { // Renate Dietzel (r.dietzel@…), Renate Rößler (Leitung Verwaltung)
		if s = g[1]; !strings.Contains(g[2], "@") {
			role = g[2]
		}
	}
	for {
		g := greeted.FindStringSubmatch(s)
		if g == nil {
			break
		}
		salutation, s = or(salutation, g[1]), strings.TrimSpace(s[len(g[0]):])
	}
	title := ""
	for {
		g := degree.FindStringSubmatchIndex(s)
		if g == nil {
			break
		}
		title = strings.TrimSpace(title + " " + degrees(s[g[4]:g[5]]))
		s = strings.TrimSpace(strings.TrimSpace(s[:g[4]]) + " " + s[g[5]:])
	}
	s = strings.Join(strings.Fields(craft.ReplaceAllString(s, "$1 $2")), " ")
	s = strings.Trim(strings.ReplaceAll(s, " ,", ","), ", ")
	if a, b, ok := strings.Cut(s, ","); ok {
		a, b = strings.TrimSpace(a), strings.Trim(b, ", ")
		if w := strings.Fields(a); len(w) > 1 && firstNames[table.Fold(w[0])] && !firstNames[table.Fold(strings.Fields(b + " x")[0])] {
			s, role = a, b
		} else {
			s = b + " " + a
		}
	}
	w := strings.Fields(s)
	if len(w) > 1 && loud(w[0]) && !loud(w[len(w)-1]) { // SOMMER Miriam
		w = append(w[1:], w[0])
	}
	for i, x := range w {
		if loud(x) || len(w) > 1 && x == strings.ToLower(x) && !slices.Contains(strings.Fields("von van der den de zu zum zur vom am di da del la le ten ter und"), x) {
			w[i] = proper(x)
		}
	}
	name = strings.Join(w, " ")
	if len(w) == 1 && title == "" && salutation != "" {
		switch g := table.Fold(salutation); g {
		case "frau", "fr", "mrs", "ms", "miss", "madame":
			title = map[bool]string{true: "Frau", false: "Ms"}[g[0] == 'f']
		case "herr", "herrn", "hr":
			title = "Herr"
		case "mr":
			title = "Mr"
		}
	}
	return strings.TrimSpace(title + " " + name), role
}

// degrees is a title the way it stands before a name.
func degrees(title string) string {
	var out []string
	for _, w := range strings.Fields(strings.ReplaceAll(strings.ToLower(title), ".", ". ")) {
		switch strings.Trim(w, ".") {
		case "prof", "professor":
			out = append(out, "Prof.")
		case "dr", "doktor":
			out = append(out, "Dr.")
		}
	}
	return strings.Join(out, " ")
}

func loud(w string) bool {
	return len([]rune(w)) > 2 && w == strings.ToUpper(w) && w != strings.ToLower(w) && !strings.Contains(w, ".")
}

func proper(w string) string {
	r, up := []rune(strings.ToLower(w)), true
	for i, x := range r {
		if up {
			r[i] = unicode.ToUpper(x)
		}
		up = x == '-' || x == '\''
	}
	return string(r)
}

// several splits a cell that names more than one person: "Frau Sommer / Herr Krüger".
func several(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '/' || r == ';' || r == '\n' })
	if len(parts) == 1 {
		parts = both.Split(s, -1)
		for _, p := range parts {
			if !greeted.MatchString(strings.TrimSpace(p)) || len(strings.Fields(p)) < 2 {
				return []string{s}
			}
		}
	}
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p == "" {
			continue
		}
		if len(strings.Fields(p)) < 2 {
			return []string{s}
		}
		out = append(out, p)
	}
	return out
}

var both = regexp.MustCompile(`\s+(?:und|u\.|&|and)\s+`)

// sameHuman says whether two names mean one person at one company: Miriam Sommer is also M. Sommer,
// Dr. Miriam Sommer and Frau Sommer.
func sameHuman(a, b string) bool {
	x, y := nameParts(a), nameParts(b)
	if len(x) == 0 || len(y) == 0 || x[len(x)-1] != y[len(y)-1] {
		return false
	}
	if len(x) == 1 || len(y) == 1 {
		return true
	}
	return x[0] == y[0] || (len(x[0]) == 1 || len(y[0]) == 1) && x[0][0] == y[0][0]
}

func nameParts(s string) []string {
	n, _ := called(s, "")
	n = degree.ReplaceAllString(greeted.ReplaceAllString(n, ""), " ")
	var out []string
	for _, w := range strings.Fields(n) {
		if f := table.Fold(w); f != "" && f != "dr" && f != "prof" {
			out = append(out, f)
		}
	}
	return out
}

// countries are how lists name them. Two letters are one already.
var countries = map[string]string{}

func init() {
	for code, names := range map[string]string{
		"DE": "d deutschland germany brd ger deu allemagne bundesrepublikdeutschland", "AT": "a oesterreich austria aut", "CH": "schweiz switzerland suisse che", "LI": "liechtenstein fl", "LU": "luxemburg luxembourg l", "NL": "niederlande netherlands holland nld thenetherlands", "BE": "belgien belgium b",
		"FR": "frankreich france f fra", "IT": "italien italy i ita", "ES": "spanien spain e esp", "PT": "portugal p", "GB": "grossbritannien uk unitedkingdom england gbr vereinigteskoenigreich greatbritain schottland scotland wales", "IE": "irland ireland irl", "DK": "daenemark denmark dk dnk", "SE": "schweden sweden s swe",
		"NO": "norwegen norway n nor", "FI": "finnland finland fin", "PL": "polen poland pol", "CZ": "tschechien tschechischerepublik czechrepublic czechia cze", "SK": "slowakei slovakia svk", "HU": "ungarn hungary h hun", "SI": "slowenien slovenia", "HR": "kroatien croatia", "RO": "rumaenien romania", "BG": "bulgarien bulgaria",
		"GR": "griechenland greece", "TR": "tuerkei turkey tuerkiye", "UA": "ukraine", "EE": "estland estonia", "LV": "lettland latvia", "LT": "litauen lithuania", "US": "usa vereinigtestaaten unitedstates unitedstatesofamerica vereinigtestaatenvonamerika", "CA": "kanada canada", "CN": "china", "JP": "japan", "IN": "indien india", "AU": "australien australia",
	} {
		for _, n := range strings.Fields(names) {
			countries[n] = code
		}
	}
}

// country is its two letters; empty when nobody can tell.
func country(s string) string {
	if c := countries[table.Fold(s)]; c != "" {
		return c
	}
	if s = strings.ToUpper(strings.TrimSpace(s)); len(s) == 2 && s[0] >= 'A' && s[0] <= 'Z' && s[1] >= 'A' && s[1] <= 'Z' {
		return s
	}
	return ""
}

var (
	zipTown = regexp.MustCompile(`^(?:([A-Z]{1,3})\s?[-–\s]\s?)?(\d{4,5})\s+(\p{L}.*)$`)
	townZip = regexp.MustCompile(`^(\p{L}[\p{L}\s.()/-]*?)\s+(\d{4,5})$`)
	inLine  = regexp.MustCompile(`^(.*\d\s?[a-zA-Z]?)\s+((?:[A-Z]{1,3}\s?-\s?)?\d{4,5}\s+\p{L}.*)$`) // Hauptstr. 5 70173 Stuttgart
)

// address takes apart what stands in one cell: Hauptstr. 5, 70173 Stuttgart, Deutschland.
func address(s string) (street, zip, city, land string) {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' || r == ';' || r == '|' })
	for i := range parts {
		parts[i] = strings.Join(strings.Fields(parts[i]), " ")
	}
	parts = slices.DeleteFunc(parts, func(p string) bool { return p == "" })
	if len(parts) == 1 {
		if g := inLine.FindStringSubmatch(parts[0]); g != nil {
			parts = g[1:]
		}
	}
	for i, p := range parts {
		if g := zipTown.FindStringSubmatch(p); g != nil {
			land, zip, city = country(g[1]), g[2], g[3]
		} else if g := townZip.FindStringSubmatch(p); g != nil && i > 0 {
			zip, city = g[2], g[1]
		} else {
			continue
		}
		street = strings.Join(parts[:i], ", ")
		for _, r := range parts[i+1:] {
			land = or(country(r), land)
		}
		return street, zip, city, land
	}
	if len(parts) > 0 && strings.ContainsAny(parts[0], "0123456789") {
		street = parts[0]
		if len(parts) > 1 {
			if land = country(parts[len(parts)-1]); land == "" || len(parts) > 2 {
				city = parts[1]
			}
		}
		return street, "", city, land
	}
	if len(parts) == 1 {
		city = parts[0]
	}
	return street, zip, city, land
}
