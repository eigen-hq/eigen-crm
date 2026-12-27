package crm

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/eigen-hq/eigen-kit/form"
	"github.com/eigen-hq/eigen-kit/store"
	"github.com/eigen-hq/eigen-kit/table"
	"github.com/eigen-hq/eigen-kit/who"
	"github.com/eigen-hq/eigen-kit/words"
)

// Every form takes a sentence and fills itself (kit/form). What a rule can read it reads while somebody
// types; the model gets what is left. In a form about something that is there already, only what is surely
// meant goes in: a guess would write over what is right.

func (c *CRM) forms() {
	c.Fills(
		form.Form{Name: "person", About: "Somebody who works at a company we sell to, and how to reach them.", Fields: []form.Field{
			{Name: "name", About: "first and last name, without Mr or Ms"},
			{Name: "role", About: "what they do there, as on a business card: Head of purchasing"},
			{Name: "about", About: "what is good to know when dealing with them. Not what another field has", Else: true},
		}, Rules: c.readPerson, Rest: restPerson},
		form.Form{Name: "customer", About: "A new customer: a company or a single person.", Fields: []form.Field{
			{Name: "name", About: "the company's name, or the person's where there is no company"},
			{Name: "person", About: "who one talks to at the company: first and last name. Left out where the customer is a person"},
			{Name: "city", About: "their town, or the whole address"},
		}, Rules: c.readCustomer, Rest: restCustomer},
		form.Form{Name: "deal", About: "A chance to sell a company something.", Fields: []form.Field{
			{Name: "title", About: "what they want to buy, in a few words, without the price and the day"},
			{Name: "stage", About: "how far it is. found: they may fit, contacted: they heard from us, talking: we talk, offer: they have our offer, won: they said yes, lost: they said no", Of: []string{string(Found), string(Contacted), string(Talking), string(Offer), string(Won), string(Lost)}},
			{Name: "why", About: "why it stands where it stands, and for lost what decided it"},
		}, Rules: c.readDeal, Rest: c.restDeal},
		form.Form{Name: "company", About: "What changed about a company we know.", Fields: []form.Field{
			{Name: "name", About: "its new name"},
			{Name: "about", About: "what they do, in one sentence"},
			{Name: "industry", About: "their industry, one or two words"},
			{Name: "size", About: "how many people work there"},
			{Name: "country", About: "two letters, such as DE", As: func(s string, _ time.Time) (any, bool) { l := country(s); return l, l != "" }},
			{Name: "came", About: "how they came to us, one or two words: recommended, fair, website"},
		}, Rules: readCompany},
		form.Form{Name: "goal", About: "How much new business they want to win in a quarter.", Rules: c.readGoal, Rest: c.restPer},
		form.Form{Name: "promise", About: "Something promised linking us and a customer.", Rules: c.readPromise},
		form.Form{Name: "meeting", About: "A meeting with a customer.", Fields: []form.Field{
			{Name: "title", About: "what it is about, in a few words, without who, when and where"},
			{Name: "place", About: "where it is, if they say so"},
		}, Rules: c.readMeeting, Rest: c.restMeeting},
	)
}

var (
	// aName is what a name looks like where nothing else says that it is one: two or three words with a capital.
	aName = regexp.MustCompile(`^((?:(?i:herrn?|frau|mr\.?|mrs\.?|ms\.?)\s+|(?:Dr|Prof)\.\s*)*\p{Lu}[\p{L}'’-]+(?:\s+(?:von|van|de|der|zu|di|al))*(?:\s+\p{Lu}[\p{L}'’-]+){0,2})(?:\s+(.+))?$`)
	leads = regexp.MustCompile(`(?i)^(?:(?:sie|er|she|he)\s+)?(leitet|verantwortet|führt|heads|leads|runs)\s+(?:den|die|das|unseren?|the)?\s*(.+)$`)
	does  = regexp.MustCompile(`(?i)^(?:(?:sie|er|she|he)\s+)?(?:ist|macht|is|does)\s+(?:(?:dort|there|jetzt|now)\s+)?(?:den|die|das|der|the|an?|eine?)?\s*(\p{Lu}.*|[a-z].*)$`)
	// What hangs on a piece once the amount and the day are out of it: "20 kilos for", "decide by".
	loose = regexp.MustCompile(`(?i)^(?:(?:und|and|für|for|es geht um|it is about|sie wollen|they want|neu|new)\s+)+|(?:\s+(?:und|and|für|for|zu|um|à|je|von|bis|am|im|ab|seit|by|at|until|on|of|zum|circa|ca\.?|etwa|rund|about))+$`)
	// Where the street and the town stand in a sentence.
	aStreet = regexp.MustCompile(`((?:(?:Am|An|Auf|Im|Zur|Zum|Unter|Hinter|Vor|St\.|(?:Alt|Neu|Groß|Klein|Hoh|Lang|Ober|Unter)e[rn]?)\s+(?:(?:der|den|dem)\s+)?(?:\p{Lu}[\p{L}-]+\s+)?)?\p{L}[\p{L}.'-]*?(?i:str(?:aße|asse|\.)|weg|platz|allee|gasse|ufer|damm|ring|chaussee|hof|markt)\s*\d{1,4}\s?[a-z]?)(?:$|[\s,;])`)
	aTown   = regexp.MustCompile(`((?:D-|A-|CH-)?\d{4,5}\s+\p{Lu}[\p{L}.-]+(?:\s+(?:am|an der|im|bei|ob der)\s+\p{Lu}[\p{L}-]+|\s+\p{Lu}[\p{L}-]+)?)`)
	fromIn  = regexp.MustCompile(`(?:^|\s)((?:in|aus|from)\s+(\p{Lu}[\p{L}-]+(?:\s+(?:am|an der|im|bei)\s+\p{Lu}[\p{L}-]+)?))`)
	vatSaid = regexp.MustCompile(`(?:^|[^\p{L}\d])(DE\s?\d{3}\s?\d{3}\s?\d{3}|ATU\s?\d{8}|(?:BE|DK|ES|FI|FR|IT|LU|NL|PL|SE|CZ)\s?[A-Z0-9]{8,12})(?:$|[^\p{L}\d])`)

	stageSaid = []struct {
		stage Stage
		re    *regexp.Regexp
	}{
		{Lost, regexp.MustCompile(`(?i)abgesagt|abgelehnt|verloren|haben sich anders entschieden|turned (?:us )?down|declined|\blost\b|said no`)},
		{Won, regexp.MustCompile(`(?i)zugesagt|gewonnen|unterschrieben|beauftragt|haben bestellt|hat bestellt|\bsigned\b|\bwon\b|ordered|said yes`)},
		{Offer, regexp.MustCompile(`(?i)angebot (?:ist |liegt |haben wir )?(?:\p{L}+ )?(?:raus|draußen|verschickt|geschickt|gesendet|vor)\b|(?:haben|hat) (?:unser|ein) angebot|(?:offer|quote) (?:is )?(?:out|sent)|sent (?:them )?(?:an?|the|our) (?:offer|quote)`)},
	}

	restSaid = regexp.MustCompile(`(?i)(?:ruh\p{L}*|pausier\p{L}*|warte[nt]?|erst wieder|wieder (?:ab|melden)|melden sich(?: wieder)?|rests?|paused?|on hold|again)[^,;.]{0,20}$`)
	runsSaid = regexp.MustCompile(`(?i)(?:läuft|laufzeit|vertrag|gilt|runs|contract)[^,;.]{0,20}$`)
)

func capital(s string) string {
	r := []rune(s)
	if len(r) > 0 {
		r[0] = unicode.ToUpper(r[0])
	}
	return string(r)
}

// reach reads how to call and write to them, the same in every form.
func reach(r *form.Reading, mail, phone, mobile string) {
	if l := form.Mails(r.Words); len(l) > 0 && mail != "" {
		r.Said(mail, strings.Join(l, ", "), l[0])
	}
	for _, p := range form.Phones(r.Words, r.Today) {
		if p.Mobile && mobile != "" {
			r.Said(mobile, p.Number, p.Number)
		} else {
			r.Said(phone, p.Number, p.Number)
		}
	}
}

// job is what they do there, the way it stands on a card: "leitet den Einkauf" is "Leitung Einkauf".
func job(s string) string {
	if g := leads.FindStringSubmatch(s); g != nil {
		if strings.HasSuffix(strings.ToLower(g[1]), "s") {
			return "Head of " + g[2]
		}
		return "Leitung " + g[2]
	}
	if g := does.FindStringSubmatch(s); g != nil {
		return capital(g[1])
	}
	return ""
}

func (c *CRM) readPerson(_ context.Context, r *form.Reading) error {
	reach(r, "mails", "phone", "mobile")
	fresh := !strings.HasPrefix(r.About, "person/")
	named, placed := false, false // by these words, also where the field is filled in by hand: then they are read all the same
	for i, p := range r.Texts() {
		if fresh && !named {
			if g := aName.FindStringSubmatch(p); g != nil && (isHuman(g[1]) || len(strings.Fields(g[1])) > 1 && (g[2] == "" || job(g[2]) != "")) {
				name, role := called(g[1], "")
				r.Guess("name", name, g[1])
				named = true
				if role = cmp.Or(role, job(g[2])); role != "" && g[2] != "" {
					r.Guess("role", role, g[2])
					placed = true
				}
				continue
			}
		}
		if j := job(p); j != "" {
			r.Guess("role", j, p)
			placed = true
		} else if fresh && i > 0 && !placed && len(strings.Fields(p)) < 5 {
			r.Guess("role", p, p)
			placed = true
		}
	}
	return nil
}

func restPerson(_ context.Context, r *form.Reading) error {
	if m, _ := r.Get("mails").(string); m != "" {
		m, _, _ = strings.Cut(m, ",")
		if n := byMail(m); !strings.Contains(n, "@") && !role(m) {
			r.Assume("name", n, words.T{De: "aus der Mailadresse", En: "from the email address"})
		}
	}
	return nil
}

func (c *CRM) readCustomer(_ context.Context, r *form.Reading) error {
	reach(r, "mail", "phone", "")
	where(r)
	if g := fromIn.FindStringSubmatch(r.Left()); g != nil {
		r.Guess("city", g[2], g[1])
	}
	var firm, human, other string
	for _, p := range r.Texts() {
		p = afterLabel.ReplaceAllString(p, "")
		switch {
		case human == "" && isHuman(p):
			human = p
		case firm == "" && isFirm(p):
			firm = firmIn(p) // of a sentence without a name to be seen nothing goes in: better empty than half a sentence
		case other == "" && !telling(p) && !noName.MatchString(p):
			other = p
		}
	}
	g := aName.FindStringSubmatch(other)
	if firm == "" && other != "" && (human == "" || strings.Index(r.Words, other) < strings.Index(r.Words, human)) && len(strings.Fields(other)) < 6 {
		firm, other = other, ""
	}
	name := cmp.Or(firm, human)
	if l := form.Sites(r.Words); name == "" && len(l) > 0 {
		name = l[0]
	}
	if name != "" {
		r.Guess("name", name, name)
	}
	if firm != "" && human != "" {
		n, _ := called(human, "")
		r.Guess("person", n, human)
	}
	if other != "" && g != nil && g[2] == "" && (r.Own("city") || !r.Knows("city")) && len(strings.Fields(other)) == 1 {
		r.Guess("city", other, other)
	}
	return nil
}

var (
	// What stands before a name when people tell of a customer: "Neuer Kunde: ", "die ", "Kunde ".
	afterLabel = regexp.MustCompile(`^(?:.*:\s+)?(?:(?i:(?:neuer?|new)\s+)?(?i:kunden?|kundin|neukunde|customer|client|firma)\s+)?(?:(?:der|die|das|dem|den|the|bei|mit|with)\s+)*`)
	noName     = regexp.MustCompile(`(?i)^(?:tel(?:efon)?|fon|mobil|handy|mail|e-?mail|phone|mobile|fax|web(?:site|seite)?)\.?$|^(?:in|aus|from)\s`)
	linking    = strings.Fields("und and & + von vom van de der die das den dem am an auf im in zu zum zur bei beim unter für of the at for la le el")
)

// telling says whether these words tell something, and are no name alone: "Wir haben einen neuen Kunden".
// Who writes everything small gets the benefit of the doubt while it is short.
func telling(p string) bool {
	small, large := 0, 0
	for _, w := range strings.Fields(p) {
		switch c := []rune(w)[0]; {
		case unicode.IsUpper(c) || unicode.IsDigit(c):
			large++
		case !slices.Contains(linking, strings.ToLower(w)):
			small++
		}
	}
	return small > 0 && (large > 0 || small > 3)
}

// firmIn is the company's name in what somebody says of it, as it stands there: "Nordlicht GmbH" of "Ich habe
// mit der Nordlicht GmbH telefoniert". It is the words written large around the one that makes it a company.
func firmIn(p string) string {
	if !telling(p) {
		return p
	}
	from, to := -1, -1
	for _, at := range append(aWord.FindAllStringIndex(p, -1), []int{len(p), len(p)}) {
		w := p[at[0]:at[1]]
		c, _ := utf8.DecodeRuneInString(w)
		switch {
		case w != "" && (unicode.IsUpper(c) || unicode.IsDigit(c)):
			if from < 0 {
				from = at[0]
			}
			to = at[1]
		case w != "" && from >= 0 && slices.Contains(linking, w): // counts once another large one follows
		case from >= 0:
			if n := p[from:to]; isFirm(n) {
				return n
			}
			from = -1
		}
	}
	return ""
}

var aWord = regexp.MustCompile(`\S+`)

// where reads the address into one field, as one line.
func where(r *form.Reading) {
	town := aTown.FindString(r.Words)
	street := aStreet.FindStringSubmatchIndex(r.Words)
	switch {
	case town != "" && street != nil && street[2] < strings.Index(r.Words, town):
		q := r.Words[street[2] : strings.Index(r.Words, town)+len(town)]
		r.Said("city", strings.TrimSpace(r.Words[street[2]:street[3]])+", "+town, q)
	case town != "":
		r.Said("city", town, town)
	case street != nil:
		r.Said("city", r.Words[street[2]:street[3]], r.Words[street[2]:street[3]])
	}
}

func restCustomer(_ context.Context, r *form.Reading) error {
	m, _ := r.Get("mail").(string)
	if m == "" {
		return nil
	}
	why := words.T{De: "aus der Mailadresse", En: "from the email address"}
	human := byMail(m)
	if strings.Contains(human, "@") || role(m) {
		human = ""
	}
	if d := domain(m); d != "" {
		if r.Assume("name", d, why); human != "" && r.Get("name") != human {
			if n, _ := r.Get("name").(string); !isHuman(n) {
				r.Assume("person", human, why)
			}
		}
	} else if human != "" {
		r.Assume("name", human, why)
	}
	return nil
}

func (c *CRM) readDeal(_ context.Context, r *form.Reading) error {
	fresh := !strings.HasPrefix(r.About, "deal/")
	// What an hour costs says nothing about what the deal is worth.
	if l := slices.DeleteFunc(form.Euros(r.Words), func(x form.Sum) bool { return x.Per == "hour" }); len(l) > 0 {
		x := l[0]
		if x.Per == "quarter" {
			x.Cents, x.Per = 4*x.Cents, string(Yearly)
		}
		if r.Said("amount", x.Cents, x.Quote); x.Per != "" {
			r.Said("per", x.Per, x.Quote)
		}
	}
	for _, d := range form.Days(r.Words, r.Today) {
		switch before := r.Words[:d.Where()]; {
		case restSaid.MatchString(before):
			r.Said("restUntil", d.First, d.Quote)
		case runsSaid.MatchString(before):
			r.Said("runsUntil", d.Last, d.Quote)
		default:
			r.Guess("closeOn", d.Last, d.Quote)
		}
	}
	for _, x := range stageSaid {
		if q := x.re.FindString(r.Words); q != "" {
			r.Guess("stage", string(x.stage), q)
			break
		}
	}
	if fresh {
		for _, p := range r.Texts() {
			if t := strings.TrimSpace(loose.ReplaceAllString(p, "")); len([]rune(t)) > 3 && !deciding.MatchString(t) {
				r.Guess("title", capital(t), t)
				break
			}
		}
	}
	return nil
}

var deciding = regexp.MustCompile(`(?i)^(?:(?:sie|they|wollen|will|die)\s+)*(?:entscheid\p{L}*|decid\p{L}*|decision|ruht|läuft)`)

func (c *CRM) restDeal(ctx context.Context, r *form.Reading) error {
	if strings.HasPrefix(r.About, "deal/") || r.Get("amount") == nil {
		return nil
	}
	if per, q := form.Often(r.Words); q != "" && per != "quarter" && per != "hour" {
		r.Assume("per", per, words.T{De: "ihr spracht von „" + q + "“", En: "you said “" + q + "”"})
	}
	if per, err := store.One[Per](ctx, c.DB, `SELECT per FROM deal WHERE amount>0 AND per<>'' GROUP BY per ORDER BY count(*) DESC, per LIMIT 1`); err == nil {
		r.Assume("per", string(per), asUsual)
	}
	return nil
}

var asUsual = words.T{De: "wie meist bei euch", En: "as with most of your deals"}

// restPer is what a goal counts, as setGoal does when nobody says it.
func (c *CRM) restPer(ctx context.Context, r *form.Reading) error {
	if per, err := store.One[Per](ctx, c.DB, `SELECT CASE WHEN sum(per='once')>sum(per<>'once') THEN 'once' ELSE 'year' END FROM deal WHERE amount>0`); err == nil {
		r.Assume("per", string(per), asUsual)
	}
	return nil
}

func readCompany(_ context.Context, r *form.Reading) error {
	reach(r, "billingMail", "phone", "")
	if l := form.Sites(r.Words); len(l) > 0 {
		r.Said("website", l[0], l[0])
	}
	if g := vatSaid.FindStringSubmatch(r.Words); g != nil {
		r.Said("vat", strings.ReplaceAll(g[1], " ", ""), g[1])
	}
	if g := aStreet.FindStringSubmatch(r.Words); g != nil {
		r.Said("street", capital(strings.TrimSpace(g[1])), g[1])
	}
	if t := aTown.FindString(r.Words); t != "" {
		_, zip, city, _ := address(t)
		r.Said("zip", zip, t)
		r.Said("city", city, t)
	}
	return nil
}

var (
	quarterSaid = regexp.MustCompile(`(?i)(?:(erste|zweite|dritte|vierte|first|second|third|fourth|[1-4](?:\.|st|nd|rd|th))[nsm]?\s+(?:quartal|quarter)|\bq\s?([1-4]))(?:\s*[/ ]?\s*(20\d\d))?`)
	quarterNext = regexp.MustCompile(`(?i)(nächste[nsmr]?|kommende[nsmr]?|next|diese[nsmr]?|laufende[nsmr]?|this)\s+(?:quartal|quarter)`)
	ofMe        = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(ich|i|me|mein\p{L}*|my)(?:$|[^\p{L}])`)
	goalOf      = regexp.MustCompile(`(?i)^\s*(?:für|for|von|by)\s+(\p{L}+)`)
)

// readGoal reads "bis Ende März 60.000 €, Ben 20.000": whose name stands before an amount has it as their own.
func (c *CRM) readGoal(ctx context.Context, r *form.Reading) error {
	now := r.Today
	if g := quarterSaid.FindStringSubmatch(r.Words); g != nil {
		n := strings.IndexAny("1234", (g[1] + g[2])[:1]) + 1
		if n == 0 {
			n = map[string]int{"er": 1, "fi": 1, "zw": 2, "se": 2, "dr": 3, "th": 3, "vi": 4, "fo": 4}[strings.ToLower(g[1][:2])]
		}
		y, _ := strconv.Atoi(g[3])
		if y == 0 {
			if y = now.Year(); n < (int(now.Month())+2)/3 {
				y++
			}
		}
		r.Said("quarter", strconv.Itoa(y)+"-Q"+strconv.Itoa(n), g[0])
	} else if g := quarterNext.FindStringSubmatch(r.Words); g != nil {
		at := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
		if w := strings.ToLower(g[1]); w[0] == 'n' || w[0] == 'k' {
			at = at.AddDate(0, 3, 0)
		}
		r.Said("quarter", quarter(at), g[0])
	} else if l := form.Days(r.Words, r.Today); len(l) > 0 {
		at, _ := time.Parse(time.DateOnly, l[0].Last)
		r.Said("quarter", quarter(at), l[0].Quote)
	}
	team, err := store.All[struct {
		Sub  string `json:"sub"`
		Name string `json:"name"`
	}](ctx, c.DB, `SELECT sub, name FROM kit_person WHERE active=1 AND gone=0`)
	if err != nil {
		return err
	}
	whose := func(s string) string {
		for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) }) {
			for _, p := range team {
				if n := strings.Fields(p.Name); len(n) > 0 && (table.Fold(n[0]) == table.Fold(w) || table.Fold(n[0])+"s" == table.Fold(w)) {
					return p.Sub
				}
			}
		}
		if len(team) > 1 && ofMe.MatchString(s) {
			return who.From(ctx).Sub
		}
		return ""
	}
	parts, first, at := map[string]int64{}, "", 0
	for _, x := range form.Figures(r.Words, r.Today) {
		if x.Cents < 10000 { // "Q1", "2 of us": nobody's goal is below a hundred
			continue
		}
		sub := whose(r.Words[at:max(at, x.Where())])
		at = x.Where() + len(x.Quote)
		if g := goalOf.FindStringSubmatch(r.Words[at:]); g != nil && whose(g[1]) != "" {
			sub = whose(g[1])
			at += len(g[0])
		}
		if x.Per == string(Yearly) || x.Per == string(Once) {
			r.Said("per", x.Per, x.Quote)
		}
		if sub == "" {
			r.Said("all", x.Cents, x.Quote)
		} else {
			parts[sub], first = x.Cents, cmp.Or(first, x.Quote)
		}
	}
	if len(parts) > 0 {
		r.Said("parts", parts, first)
	}
	return nil
}

var theyDo = regexp.MustCompile(`(?i)^(sie|er|die|der|they|she|he|frau|herr|mr|ms)\.?\s+`)

// readPromise reads "Muster schicken bis Freitag".
func (c *CRM) readPromise(_ context.Context, r *form.Reading) error {
	for _, d := range form.Days(r.Words, r.Today) {
		r.Said("due", d.Last, d.Quote)
	}
	if g := theyDo.FindString(r.Words); g != "" {
		r.Said("ours", false, strings.TrimSpace(g))
	}
	if strings.HasPrefix(r.About, "promise/") {
		return nil
	}
	var l []string
	for _, p := range r.Pieces() {
		if p = strings.TrimSpace(loose.ReplaceAllString(p, "")); p != "" {
			l = append(l, p)
		}
	}
	if len(l) > 0 {
		r.Guess("text", strings.Join(l, ", "), l[0])
	}
	return nil
}

var (
	atTheirs = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(bei (?:ihnen|ihm|ihr|denen)|vor ort|(?:at|to) (?:their|his|her) (?:place|office)|on site)(?:$|[^\p{L}])`)
	atOurs   = regexp.MustCompile(`(?i)(?:^|[^\p{L}])(bei uns|hier im haus|(?:at|to) our (?:place|office)|with us)(?:$|[^\p{L}])`)
	byPhone  = regexp.MustCompile(`(?i)(?:^|[^\p{L}])((?:am|per) telefon|telefonisch|(?:by|on the) phone)(?:$|[^\p{L}])`)
	byVideo  = regexp.MustCompile(`(?i)(?:^|[^\p{L}])((?:per |über |als |by |on |via )?(?:videoanruf|videocall|video call|video|teams|zoom|online))(?:$|[^\p{L}])`)
	atSome   = regexp.MustCompile(`(?:^|\s)((?:[Ii]m|[Ii]n der|[Ii]n den|[Aa]uf der|[Aa]m|[Aa]t the|[Aa]t)\s+(\p{Lu}[\p{L}'’-]+(?:\s+\p{Lu}[\p{L}'’-]+){0,2}))`)
	// withWho is what names somebody at the end of a piece: "Verkostung mit Frau Kessler".
	withWho  = regexp.MustCompile(`(?i)(?:^|\s+)(?:mit|with)(?:\s+(?:herrn?|frau|mr\.?|mrs\.?|ms\.?|dr\.?|\||ihnen|ihm|ihr|them|him|her|und|and|\p{Lu}[\p{L}'’-]+))*\s*$`)
	aMeeting = regexp.MustCompile(`(?i)^(?:(?:ein|der|neuer|a|the|new)\s+)?(?:termin|treffen|meeting|appointment)$`)
)

// readMeeting reads "Donnerstag um 10 bei ihnen, Verkostung mit Frau Kessler".
func (c *CRM) readMeeting(ctx context.Context, r *form.Reading) error {
	for _, d := range form.Days(r.Words, r.Today) {
		r.Said("day", d.First, d.Quote)
	}
	if l := form.Times(r.Words); len(l) > 0 {
		l[0].From, l[0].To = byDay(l[0].From, l[0].Quote), byDay(l[0].To, l[0].Quote)
		r.Said("from", l[0].From, l[0].Quote)
		if l[0].To != "" {
			r.Said("to", l[0].To, l[0].Quote)
		} else if t := form.Lengths(r.Words); len(t) > 0 {
			if at, err := time.Parse("15:04", l[0].From); err == nil {
				if end := at.Add(time.Duration(t[0].Minutes) * time.Minute); end.Day() == at.Day() {
					r.Said("to", end.Format("15:04"), t[0].Quote)
				}
			}
		}
	}
	x, err := c.about(ctx, r)
	if err != nil {
		return err
	}
	if g := atTheirs.FindStringSubmatch(r.Words); g != nil {
		place := strings.TrimSpace(strings.Trim(x.Street+", "+strings.TrimSpace(x.Zip+" "+x.City), ", "))
		r.Said("place", cmp.Or(place, x.Name), g[1])
	} else if g := atOurs.FindStringSubmatch(r.Words); g != nil {
		r.Said("place", said(ctx, "Bei uns", "At our place"), g[1])
	} else if g := byPhone.FindStringSubmatch(r.Words); g != nil {
		r.Said("place", said(ctx, "Am Telefon", "By phone"), g[1])
	} else if g := byVideo.FindStringSubmatch(r.Words); g != nil {
		r.Said("place", "Video", g[1])
	} else if g := aStreet.FindStringSubmatch(r.Words); g != nil {
		r.Said("place", capital(strings.TrimSpace(g[1])), g[1])
	} else if g := atSome.FindStringSubmatch(r.Left()); g != nil {
		r.Guess("place", capital(g[1]), g[1])
	}
	if x.ID != 0 {
		ids, err := c.mentioned(ctx, x.ID, r.Words)
		if err != nil {
			return err
		}
		if q := c.calledBy(ctx, x.ID, ids, r.Words); q != "" {
			r.Said("personIds", ids, q)
		}
	}
	for _, p := range r.Texts() {
		p = strings.TrimSpace(withWho.ReplaceAllString(loose.ReplaceAllString(p, ""), ""))
		if len([]rune(p)) > 2 && !aMeeting.MatchString(p) {
			r.Guess("title", capital(p), p)
			break
		}
	}
	return nil
}

// byDay is the hour people mean when they meet: "um 3" is in the afternoon. Whoever writes 03:00 or 3 am means it.
func byDay(at, quote string) string {
	if at < "01" || at >= "06" || strings.Contains(quote, "0"+at[1:2]) || strings.Contains(strings.ToLower(quote), "am") {
		return at
	}
	return string(at[0]+1) + string(at[1]+2) + at[2:]
}

// about is the company a form is for.
func (c *CRM) about(ctx context.Context, r *form.Reading) (Company, error) {
	n, ok := strings.CutPrefix(r.About, "company/")
	id, err := strconv.ParseInt(n, 10, 64)
	if !ok || err != nil {
		return Company{}, nil
	}
	return c.company(ctx, id)
}

// calledBy is the word in a sentence that names one of them.
func (c *CRM) calledBy(ctx context.Context, company int64, ids []int64, s string) string {
	people, err := c.peopleOf(ctx, company)
	if err != nil {
		return ""
	}
	for _, p := range people {
		if !contains(ids, p.ID) {
			continue
		}
		for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && r != '-' }) {
			if len(w) > 2 && slices.ContainsFunc(strings.Fields(p.Name), func(n string) bool { return strings.EqualFold(n, w) }) {
				return w
			}
		}
	}
	return ""
}

func (c *CRM) restMeeting(ctx context.Context, r *form.Reading) error {
	x, err := c.about(ctx, r)
	if err != nil || x.ID == 0 {
		return err
	}
	r.Assume("title", said(ctx, "Termin mit "+x.Name, "Meeting with "+x.Name), words.T{De: "worum es geht, hat noch niemand gesagt", En: "nobody said yet what it is about"})
	people, err := c.peopleOf(ctx, x.ID)
	if err != nil {
		return err
	}
	people = slices.DeleteFunc(people, func(p Person) bool { return p.Left != "" })
	if len(people) == 1 {
		r.Assume("personIds", []int64{people[0].ID}, words.T{De: people[0].Name + " ist dabei", En: people[0].Name + " is there"})
	}
	return nil
}
