package crm

import (
	"context"
	"time"

	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/store"
)

// The colleagues of the example: Mara, who is out with customers all day, and
// Ben, who calls people from the office. Around them stands what a company
// has after a few years: deals won and lost, each with its reason.

type demoStage struct {
	days  int // ago
	stage Stage
}

func (c *CRM) demoTeam(ctx context.Context, at func(int, string) time.Time) error {
	now := time.Now()
	boxes := map[string]int64{}
	err := c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		for _, p := range demoPeople[2:] {
			id, err := c.DB.Insert(ctx, "mailbox", store.Set{"kind": "cell", "address": p.Email, "name": p.Name, "sub": p.Sub, "since": store.Time(now.AddDate(0, -3, 0)), "at": store.Now()})
			if err != nil {
				return err
			}
			boxes[p.Sub] = id
			if _, _, err := c.DB.Exec(ctx, `INSERT INTO x_box (mailbox_id,state,seen,looked_at,through) VALUES (?1,'on',240,?2,?2)`, id, store.Now()); err != nil {
				return err
			}
		}
		_, _, err := c.DB.Exec(ctx, `UPDATE deal SET reason_quote='bei dem die Maschine zur Miete dabei ist', reason_moment=(SELECT m.id FROM moment m WHERE m.company_id=deal.company_id AND m.title='Absage') WHERE reason='Mietmaschine'`)
		return err
	})
	if err != nil {
		return err
	}
	for i, d := range append(demoField(), demoOffice()...) {
		if err := c.demoAdd(ctx, d, boxes[d.by], at, now.Add(-time.Duration(40+i*2)*time.Hour)); err != nil {
			return err
		}
	}
	for i, d := range demoYears() {
		if err := c.demoAdd(ctx, d, boxes[d.by], at, now.Add(-time.Duration(100+i*9)*time.Hour)); err != nil {
			return err
		}
	}
	return c.demoSays(ctx)
}

// demoField are the four Mara sees today: one is over, one begins soon.
func demoField() []demoCompany {
	return []demoCompany{
		{
			by: "mara",
			company: store.Set{"name": "Café Pontonblick", "domain": "pontonblick.example", "about": "Café mit Terrasse an den Landungsbrücken.", "industry": "Café", "size": "14", "street": "Brückenstraße 4", "zip": "20359", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 310", "mood": "good", "mood_why": "Bestellt regelmäßig und fragt nach Neuem",
				"standing": "Kunde seit drei Monaten, 30 kg im Monat. Frau Okoro überlegt, im Winter auch ihren zweiten Laden mit euch zu machen."},
			people: []store.Set{{"name": "Ada Okoro", "role": "Inhaberin", "mail": "ada@pontonblick.example", "phone": "+49 151 5550 311", "lang": "de"}},
			deal:   store.Set{"title": "Café, 30 kg im Monat", "stage": "won", "amount": euros(645), "per": "month", "reason": "Geschmack", "reason_quote": "der Kaffee war einfach der beste"}, since: 92, steps: []demoStage{{140, Contacted}, {121, Talking}, {108, Offer}},
			hum: []int{88, 74, 60, 46, 32, 18},
			told: []told{
				{days: -5, clock: "11:20", kind: Mail, dir: "them", title: "Zweiter Laden", gist: "Möchte über den zweiten Laden in Altona sprechen", body: "Liebe Frau Wendt,\n\nim Februar machen wir in Altona einen zweiten Laden auf. Können wir darüber sprechen, wenn Sie das nächste Mal da sind?\n\nAda Okoro"},
				{in: -100, kind: Meeting, dir: "both", title: "Zweiter Laden in Altona", minutes: 60, place: "Café Pontonblick, Brückenstraße 4"},
			},
			facts: []demoFact{{"Vorhaben", "Zweiter Laden in Altona ab Februar", "im Februar machen wir in Altona einen zweiten Laden auf", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepAfter, Rank: 5, Ref: ref("moment", i.told[1]), Title: "Wie war’s bei Café Pontonblick?", Input: input(Meets{CompanyID: i.company, Company: "Café Pontonblick", MomentID: i.told[1], At: store.Time(time.Now().Add(-100 * time.Minute).Round(15 * time.Minute))})}
			},
		},
		{
			by: "mara",
			company: store.Set{"name": "Hotel Lotsenkoje", "domain": "lotsenkoje.example", "about": "Boutiquehotel mit 34 Zimmern am Hafen.", "industry": "Hotel", "size": "25", "street": "Bernhard-Nocht-Straße 61", "zip": "20359", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 640", "mood": "fine", "mood_why": "Vergleicht nüchtern, will Zahlen sehen",
				"standing": "Das Angebot über 40 kg im Monat liegt seit neun Tagen vor. Herr Sato will verstehen, was die Mühle kostet. Frau Lindqvist aus dem Frühstück ist schon überzeugt."},
			people: []store.Set{{"name": "Kenji Sato", "role": "Direktor", "mail": "sato@lotsenkoje.example", "phone": "+49 40 5550 641", "lang": "de"}, {"name": "Freja Lindqvist", "role": "Leitung Frühstück", "mail": "lindqvist@lotsenkoje.example", "phone": "+49 171 5550 642", "lang": "de"}},
			deal:   store.Set{"title": "Frühstück und Zimmer, 40 kg im Monat", "stage": "offer", "amount": euros(860), "per": "month", "close_on": demoDay(17), "why": "Angebot liegt vor, die Kosten der Mühle sind offen."}, since: 9, steps: []demoStage{{38, Contacted}, {30, Talking}},
			told: []told{
				{days: -19, clock: "10:00", kind: Meeting, dir: "both", title: "Verkostung mit dem Frühstücksteam", gist: "Hafen gefällt, die alte Mühle ist zu laut für den Gastraum", minutes: 45, place: "Hotel Lotsenkoje", body: "Mit Freja Lindqvist und ihrem Team. Hafen gefällt allen. Die alte Mühle ist zu laut für den Gastraum. Sie braucht eine leise. Entscheiden wird Herr Sato."},
				{days: -9, clock: "15:30", kind: Mail, dir: "us", title: "Angebot für das Hotel Lotsenkoje", gist: "Angebot: 40 kg im Monat zu 21,50 Euro je Kilo", body: "Guten Tag Herr Sato,\n\nanbei das Angebot für 40 kg im Monat zu 21,50 Euro je Kilo, frei Haus.\n\nIch bringe Ihnen beim nächsten Termin die Daten der leisen Mühle mit."},
				{days: -2, clock: "09:05", kind: Mail, dir: "them", title: "Re: Angebot für das Hotel Lotsenkoje", gist: "Will vor dem Ja wissen, was die leise Mühle kostet", body: "Guten Tag Frau Wendt,\n\ndanke. Bevor ich zusage, möchte ich wissen, was die leise Mühle uns kostet. Ich schicke Ihnen vorher noch unsere Zahlen vom letzten Jahr.\n\nK. Sato", thread: "hotellotsenkoje1@demo.example"},
				{in: 45, kind: Meeting, dir: "both", title: "Angebot durchgehen", minutes: 45, place: "Bernhard-Nocht-Straße 61, 20359 Hamburg"},
			},
			facts:   []demoFact{{"Bedarf", "40 kg im Monat", "anbei das Angebot für 40 kg im Monat", 1, 0}, {"Mühle", "Die alte ist zu laut für den Gastraum", "Die alte Mühle ist zu laut für den Gastraum.", 0, 2}, {"Entscheidet", "Er allein, nach Zahlen", "Entscheiden wird Herr Sato.", 0, 1}},
			promise: []demoPromise{{true, "Daten der leisen Mühle mitbringen", 0, "Ich bringe Ihnen beim nächsten Termin die Daten der leisen Mühle mit.", 1, false, true}, {false, "Zahlen vom letzten Jahr schicken", -1, "Ich schicke Ihnen vorher noch unsere Zahlen vom letzten Jahr.", 2, false, true}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepBrief, Rank: 4, Ref: ref("moment", i.told[3]), Title: "Dein Termin mit Hotel Lotsenkoje", Why: "Heute nennt Herr Sato den Tag, an dem er entscheidet, und die Mühle ist kein offener Punkt mehr.",
					Input: input(Doable{CompanyID: i.company, MomentID: i.told[3], Points: []string{"Fang mit der Mühle an: Sie ist das Einzige, was ihn noch aufhält.", "Seine Zahlen vom letzten Jahr fehlen. Frag danach, dann rechnet ihr gemeinsam.", "Freja Lindqvist ist schon überzeugt. Lass sie erzählen, was sich am Morgen ändert.", "Wenn er Ja sagt: Der erste Montag im Februar ist auf der Tour noch frei."}})}
			},
		},
		{
			by: "mara",
			company: store.Set{"name": "Kulturhaus Ankerplatz", "domain": "ankerplatz.example", "about": "Konzerte und Theater mit eigener Bar.", "industry": "Kultur", "size": "18", "street": "Stresemannstraße 210", "zip": "22769", "city": "Hamburg", "country": "DE", "mood": "good",
				"standing": "Erster Besuch steht an. Milo Brandauer sucht für die Bar einen Kaffee, der auch um Mitternacht noch schmeckt."},
			people: []store.Set{{"name": "Milo Brandauer", "role": "Leitung Bar", "mail": "milo@ankerplatz.example", "phone": "+49 160 5550 218", "lang": "de"}},
			deal:   store.Set{"title": "Bar im Kulturhaus, 22 kg im Monat", "stage": "talking", "amount": euros(473), "per": "month", "why": "Möchte erst probieren."}, since: 6, steps: []demoStage{{15, Contacted}},
			told: []told{
				{days: -6, clock: "18:40", kind: Mail, dir: "them", title: "Kaffee für die Bar", gist: "Sucht Kaffee für die Bar, etwa 22 kg im Monat", body: "Hi Mara,\n\nkomm gern vorbei. Wir brauchen etwa 22 Kilo im Monat, das meiste davon abends. Wichtig ist, dass es schnell geht, in der Pause stehen 200 Leute an.\n\nMilo"},
				{in: 190, kind: Meeting, dir: "both", title: "Bar ansehen und probieren", minutes: 60, place: "Stresemannstraße 210, 22769 Hamburg"},
			},
			facts: []demoFact{{"Bedarf", "22 kg im Monat", "Wir brauchen etwa 22 Kilo im Monat", 0, 0}, {"Wichtig", "Es muss schnell gehen, 200 Leute in der Pause", "in der Pause stehen 200 Leute an", 0, 1}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepBrief, Rank: 4, Ref: ref("moment", i.told[1]), Title: "Dein Termin mit Kulturhaus Ankerplatz", Why: "Ein Probeabend mit einem Datum wäre ein guter Schluss.",
					Input: input(Doable{CompanyID: i.company, MomentID: i.told[1], Points: []string{"Ihr duzt euch.", "Tempo zählt mehr als Vielfalt: Zeig, wie viele Tassen in zehn Minuten gehen.", "Frag, welche Maschine an der Bar steht."}})}
			},
		},
		{
			by: "mara",
			company: store.Set{"name": "Backstube Flutlicht", "domain": "flutlicht.example", "about": "Bäckerei mit drei Läden in Wandsbek.", "industry": "Bäckerei", "size": "32", "street": "Schloßstraße 12", "zip": "22041", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 480", "mood": "unsure", "mood_why": "Hatte schon zweimal Pech mit Lieferanten",
				"standing": "Drei Läden, zusammen 55 kg im Monat. Frau Yıldırım hatte zweimal Ärger mit Lieferanten und will sehen, wie ihr liefert."},
			people: []store.Set{{"name": "Derya Yıldırım", "role": "Geschäftsführerin", "mail": "derya@flutlicht.example", "phone": "+49 172 5550 481", "lang": "de"}},
			deal:   store.Set{"title": "Drei Läden, 55 kg im Monat", "stage": "talking", "amount": euros(1089), "per": "month", "why": "Will die Lieferung verstehen, bevor sie wechselt."}, since: 14, steps: []demoStage{{33, Contacted}},
			told: []told{
				{days: -14, clock: "08:10", kind: Call, dir: "both", title: "Telefonat mit Derya Yıldırım", gist: "Drei Läden, 55 kg, Lieferung vor sechs Uhr", body: "Sie haben drei Läden und brauchen zusammen 55 Kilo im Monat. Die Lieferung muss vor sechs Uhr da sein. Mit zwei Lieferanten hat sie schlechte Erfahrungen gemacht."},
				{in: 320, kind: Meeting, dir: "both", title: "Tour und Liefertage klären", minutes: 45, place: "Schloßstraße 12, 22041 Hamburg"},
			},
			facts: []demoFact{{"Bedarf", "55 kg im Monat für drei Läden", "Sie haben drei Läden und brauchen zusammen 55 Kilo im Monat.", 0, 0}, {"Lieferung", "Vor sechs Uhr morgens", "Die Lieferung muss vor sechs Uhr da sein.", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepBrief, Rank: 4, Ref: ref("moment", i.told[1]), Title: "Dein Termin mit Backstube Flutlicht", Why: "Ein fester Liefertag für einen ersten Laden, als Probe für vier Wochen.",
					Input: input(Doable{CompanyID: i.company, MomentID: i.told[1], Points: []string{"Zweimal hat sie ein Lieferant sitzen lassen. Sag offen, was ihr tut, wenn die Tour ausfällt.", "Vor sechs Uhr heißt: erste Station. Klär vorher mit Jonas, ob das geht.", "Schlag einen Laden als Probe vor, nicht gleich alle drei."}})}
			},
		},
	}
}

// demoOffice is what lies on Ben's desk: a call nobody answered yesterday, a letter without an answer, a customer who went quiet.
func demoOffice() []demoCompany {
	return []demoCompany{
		{
			by: "ben",
			company: store.Set{"name": "Druckerei Wellenkamp", "domain": "wellenkamp.example", "about": "Druckerei mit 28 Leuten in Billbrook.", "industry": "Druckerei", "size": "28", "street": "Liebigstraße 80", "zip": "22113", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 720", "mood": "fine",
				"standing": "Herr Wellenkamp wollte nach dem Weihnachtsgeschäft über 18 kg im Monat sprechen. Gestern ging er nicht ans Telefon."},
			people: []store.Set{{"name": "Uwe Wellenkamp", "role": "Inhaber", "mail": "uwe@wellenkamp.example", "phone": "+49 40 5550 721", "lang": "de"}},
			deal:   store.Set{"title": "Pausenraum, 18 kg im Monat", "stage": "talking", "amount": euros(432), "per": "month", "why": "Wollte nach dem Weihnachtsgeschäft sprechen."}, since: 24, steps: []demoStage{{40, Contacted}},
			told: []told{
				{days: -24, clock: "13:15", kind: Mail, dir: "them", title: "Kaffee im Pausenraum", gist: "Nach dem Weihnachtsgeschäft gern telefonieren, 18 kg im Monat", body: "Hallo Herr Arslan,\n\nim Moment läuft hier alles auf vollen Touren. Rufen Sie mich nach dem Weihnachtsgeschäft an, dann reden wir über die 18 Kilo im Monat.\n\nUwe Wellenkamp"},
				{days: -1, clock: "10:20", kind: Call, dir: "none", title: "Uwe Wellenkamp nicht erreicht"},
			},
			facts: []demoFact{{"Bedarf", "18 kg im Monat", "dann reden wir über die 18 Kilo im Monat", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepCall, Rank: 4, Title: "Uwe Wellenkamp anrufen", Why: "Er hat [selbst darum gebeten](#moment/" + itoa(int(i.told[0])) + "), nach dem Weihnachtsgeschäft angerufen zu werden.", Without: "Er denkt, ihr habt ihn vergessen.",
					Input: input(Doable{CompanyID: i.company, Who: "Uwe Wellenkamp", Phone: "+49 40 5550 721", Missed: []string{store.Time(clockOn(-1, 10, 20))}, Points: []string{"Frag, wie das Weihnachtsgeschäft lief.", "18 Kilo für den Pausenraum: Wer trinkt mit, auch die Spätschicht?", "Biete das Probepaket an und nenn gleich einen Tag, an dem es kommt."}})}
			},
		},
		{
			by: "ben",
			company: store.Set{"name": "Reederei Tjarksen", "domain": "tjarksen.example", "about": "Reederei mit 60 Leuten im Hafen.", "industry": "Reederei", "size": "60", "street": "Am Kaiserkai 30", "zip": "20457", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 830",
				"standing": "Ihr habt vor 17 Tagen einen Brief geschickt. Eine Antwort kam noch nicht."},
			people: []store.Set{{"name": "Imke Tjarksen", "role": "Geschäftsführerin", "phone": "+49 40 5550 831", "lang": "de"}},
			deal:   store.Set{"title": "Büro am Kaiserkai", "stage": "contacted"}, since: 17, steps: []demoStage{{20, Found}},
			told: []told{{days: -17, clock: "09:00", kind: Letter, dir: "us", title: "Brief an Imke Tjarksen", gist: "Lädt zu einem Probepaket ein", body: "Sehr geehrte Frau Tjarksen,\n\nauf Ihrer Seite steht, dass Sie im Herbst eine Dachterrasse mit Café-Bar für Ihr Team gebaut haben. Dazu passt ein Kaffee, der zehn Minuten entfernt geröstet wird.\n\nWir schicken Ihnen gern ein Probepaket mit drei Sorten, kostenlos."}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepCall, Rank: 2, Title: "Imke Tjarksen nach dem Brief anrufen", Why: "Euer [Brief](#moment/" + itoa(int(i.told[0])) + ") ist seit 17 Tagen ohne Antwort. Ein Anruf geht hier, weil es einen konkreten Grund gibt: ihre neue Café-Bar auf der Dachterrasse. Danach lassen wir es gut sein.", Without: "Der Brief bleibt liegen, und niemand weiß, ob er ankam.",
					Input: input(Doable{CompanyID: i.company, Who: "Imke Tjarksen", Phone: "+49 40 5550 831", Points: []string{"Sag zuerst, dass du wegen des Briefs anrufst.", "Frag, wie die neue Café-Bar läuft und wer sich darum kümmert.", "Biete das Probepaket an. Wenn sie nicht möchte, bedank dich und frag nicht weiter."}})}
			},
		},
		{
			by: "ben",
			company: store.Set{"name": "Tischlerei Eichlohe", "domain": "eichlohe.example", "about": "Tischlerei für Möbel und Ladenbau, 19 Leute.", "industry": "Handwerk", "size": "19", "street": "Rahlstedter Weg 9", "zip": "22159", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 270", "mood": "good",
				"standing": "Kunde seit fast zwei Jahren, 14 kg im Monat. Frau Eichlohe wollte im neuen Jahr eine zweite Maschine für die Werkstatt, seitdem ist es still."},
			people: []store.Set{{"name": "Gesa Eichlohe", "role": "Inhaberin", "mail": "gesa@eichlohe.example", "phone": "+49 40 5550 271", "lang": "de"}},
			deal:   store.Set{"title": "Werkstatt und Büro, 14 kg im Monat", "stage": "won", "amount": euros(336), "per": "month"}, since: 716, steps: []demoStage{{724, Offer}},
			hum:   []int{250, 236, 221, 208, 193, 179, 166, 151, 137, 122, 108, 95, 81},
			told:  []told{{days: -66, clock: "16:30", kind: Mail, dir: "them", title: "Zweite Maschine", gist: "Will im neuen Jahr eine zweite Maschine für die Werkstatt", body: "Moin Ben,\n\nim neuen Jahr wollen wir für die Werkstatt eine zweite Maschine. Erinner mich ruhig, ich vergesse das sonst.\n\nGesa"}},
			facts: []demoFact{{"Vorhaben", "Zweite Maschine für die Werkstatt im neuen Jahr", "im neuen Jahr wollen wir für die Werkstatt eine zweite Maschine", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Op: "sendMail", Kind: "sendMail", Rank: 2, Title: "Gesa Eichlohe an die zweite Maschine erinnern", Without: "Sie kauft die Maschine woanders, und den Kaffee dann vielleicht auch.",
					Why:   "Sie hat [darum gebeten](#moment/" + itoa(int(i.told[0])) + "), im neuen Jahr daran erinnert zu werden. Am " + demoDate(14) + " seid ihr außerdem zwei Jahre im Geschäft.\n\nSonst sprecht ihr etwa alle 2 Wochen, jetzt ist es seit 2 Monaten still. Eine Mail ist hier erlaubt, weil sie bei euch gekauft haben. Darin steht, dass sie widersprechen können.",
					Input: input(mailIn{CompanyID: i.company, To: []string{"gesa@eichlohe.example"}, Subject: "Die zweite Maschine für die Werkstatt", Text: "Moin Gesa,\n\ndu wolltest, dass ich dich an die zweite Maschine für die Werkstatt erinnere, hier bin ich.\n\nFür 19 Leute reicht eine kleine mit eigener Mühle. Wenn du magst, bringe ich nächste Woche zwei zum Ansehen mit und stelle sie bei euch auf. Passt dir Mittwoch oder Donnerstag besser?\n\nMails wie dieser kann man jederzeit widersprechen, ein kurzes Wort genügt."})}
			},
		},
		{
			by: "ben",
			company: store.Set{"name": "Steuerbüro Vossgrund", "domain": "vossgrund.example", "about": "Steuerbüro mit 16 Leuten in Barmbek.", "industry": "Steuerberatung", "size": "16", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 560", "mood": "fine",
				"standing": "Interessiert, aber mitten im Jahresabschluss. Herr Vossgrund meldet sich im Januar."},
			people: []store.Set{{"name": "Henning Vossgrund", "role": "Inhaber", "mail": "h.vossgrund@vossgrund.example", "phone": "+49 40 5550 561", "lang": "de"}},
			deal:   store.Set{"title": "Büro in Barmbek, 9 kg im Monat", "stage": "talking", "amount": euros(216), "per": "month", "why": "Meldet sich nach dem Jahresabschluss."}, since: 11, steps: []demoStage{{19, Contacted}},
			told:    []told{{days: -11, clock: "14:50", kind: Call, dir: "both", title: "Telefonat mit Henning Vossgrund", gist: "Will nach dem Jahresabschluss probieren, 9 kg im Monat", body: "Er braucht etwa 9 Kilo im Monat. Gerade steckt er im Jahresabschluss. Er meldet sich im Januar."}},
			facts:   []demoFact{{"Bedarf", "9 kg im Monat", "Er braucht etwa 9 Kilo im Monat.", 0, 0}},
			promise: []demoPromise{{false, "Sich im Januar melden", 20, "Er meldet sich im Januar.", 0, false, true}},
		},
	}
}

// demoDate says a day from now the way one writes it: 8. Januar.
func demoDate(n int) string {
	d := demoNow().AddDate(0, 0, n)
	return itoa(d.Day()) + ". " + []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}[d.Month()-1]
}

func clockOn(days, hour, minute int) time.Time {
	n := demoNow()
	return time.Date(n.Year(), n.Month(), n.Day()+days, hour, minute, 0, 0, n.Location())
}

// demoYears are the deals of the last months that are decided, so that there is something to compare and to learn from.
func demoYears() []demoCompany {
	was := func(by, name, domain, about, industry, person, title string, kg int64, days int, steps []demoStage, reason, last string) demoCompany {
		stage, word := Won, "Sagt zu"
		if days < 0 {
			stage, word, days = Lost, "Sagt ab", -days
		}
		price := 2400
		if kg >= 50 {
			price = 1980
		} else if kg >= 20 {
			price = 2150
		}
		d := demoCompany{by: by, since: days, steps: steps,
			company: store.Set{"name": name, "domain": domain, "about": about, "industry": industry, "city": "Hamburg", "country": "DE", "mood": "fine", "standing": word + ": " + last},
			people:  []store.Set{{"name": person, "mail": "kontakt@" + domain, "lang": "de"}},
			deal:    store.Set{"title": title, "stage": string(stage), "amount": kg * int64(price), "per": "month", "reason": reason},
			told:    []told{{days: -days, clock: "10:45", kind: Mail, dir: "them", title: "Unsere Entscheidung", gist: word, body: "Guten Tag,\n\n" + last + "\n\n" + person}},
		}
		if stage == Won {
			for n := days - 14; n > 0; n -= 14 { // since then they order every other week
				d.hum = append(d.hum, n)
			}
		}
		return d
	}
	// Approached, and no answer ever came.
	cold := func(by, name, domain, about, industry, person, title string, kg int64, days int) demoCompany {
		d := was(by, name, domain, about, industry, person, title, kg, -days, []demoStage{{days + 24, Contacted}}, "Keine Antwort", "")
		d.company["standing"] = "Angeschrieben, aber es kam nie eine Antwort."
		d.told = []told{{days: -days - 24, clock: "09:40", kind: Mail, dir: "us", title: "Kaffee aus der Nachbarschaft", gist: "Erste Ansprache", body: "Guten Tag,\n\nwir rösten ein paar Straßen weiter und bringen euch gern eine Kostprobe vorbei. Passt es nächste Woche?"}}
		return d
	}
	return []demoCompany{
		cold("ida", "Galerie Süderfleet", "suederfleet.example", "Galerie mit Ausstellungen und Lesungen.", "Kultur", "Isa Reimers", "Ausschank bei Eröffnungen, 6 kg im Monat", 6, 31),
		cold("ben", "Reisebüro Windrose", "windrose-reisen.example", "Reisebüro mit vier Filialen.", "Handel", "Tomke Harder", "Vier Filialen, 9 kg im Monat", 9, 70),
		cold("ida", "Kletterhalle Steilküste", "steilkueste.example", "Kletterhalle mit Bistro.", "Sport", "Nils Ovelgönne", "Bistro, 14 kg im Monat", 14, 88),
		cold("mara", "Hausverwaltung Elbgrund", "elbgrund.example", "Hausverwaltung mit 30 Leuten.", "Immobilien", "Karin Stoever", "Büro, 8 kg im Monat", 8, 115),
		cold("ben", "Tonstudio Nachtfalter", "nachtfalter-ton.example", "Tonstudio mit zwei Aufnahmeräumen.", "Medien", "Levin Marx", "Küche im Studio, 4 kg im Monat", 4, 140),
		was("ben", "Weinhandlung Rebenreich", "rebenreich.example", "Weinhandlung mit Verkostungsraum.", "Handel", "Tilda Rebenreich", "Verkostungsraum, 20 kg im Monat", 20, 27, []demoStage{{61, Contacted}, {47, Talking}, {38, Offer}}, "Geschmack", "wir nehmen euch, der milde passt am besten zu unseren Gästen."),
		was("mara", "Yogahaus Gezeiten", "gezeiten-yoga.example", "Yogastudio mit Café.", "Sport", "Runa Falk", "Café im Studio, 12 kg im Monat", 12, 56, []demoStage{{90, Contacted}, {77, Talking}, {66, Offer}}, "Schnelles Angebot", "ihr wart die Einzigen, die nach einem Tag ein Angebot geschickt haben. Das machen wir."),
		was("ida", "Planwerk Nordheide", "planwerk-nordheide.example", "Ingenieurbüro für Brücken, 48 Leute.", "Planung", "Joris Hemken", "Büro, 26 kg im Monat", 26, 118, []demoStage{{160, Talking}, {135, Offer}}, "Regional", "dass der Kaffee aus der Nachbarschaft kommt, hat den Ausschlag gegeben. Wir sagen zu."),
		was("ben", "Abendschule Barkhof", "barkhof.example", "Abendschule mit Cafeteria.", "Bildung", "Merle Quast", "Cafeteria, 52 kg im Monat", 52, 149, []demoStage{{195, Contacted}, {181, Talking}, {164, Offer}}, "Geschmack", "im Kollegium hat euer Kaffee mit Abstand gewonnen, wir möchten bestellen."),
		was("mara", "Buchhandlung Eselsohr", "eselsohr.example", "Buchhandlung mit Lesecafé.", "Handel", "Ansgar Thiele", "Lesecafé, 8 kg im Monat", 8, -22, []demoStage{{49, Contacted}, {40, Talking}}, "Kein Bedarf", "wir schließen das Lesecafé im Frühjahr und brauchen deshalb keinen Kaffee mehr."),
		was("ben", "Fitness Kaimauer", "kaimauer.example", "Fitnessstudio mit Theke.", "Sport", "Dario Lenz", "Theke, 15 kg im Monat", 15, -63, []demoStage{{101, Contacted}, {84, Talking}, {75, Offer}}, "Preis", "der Kaffee ist gut, aber der Preis je Kilo ist uns zu hoch."),
		was("ida", "Klinik am Moorteich", "moorteich-klinik.example", "Fachklinik mit 120 Betten.", "Gesundheit", "Dr. Vera Sandkamp", "Cafeteria, 60 kg im Monat", 60, -96, []demoStage{{172, Contacted}, {150, Talking}, {128, Offer}}, "Anderer Anbieter", "wir bleiben bei unserem Anbieter, der auch die Automaten betreut."),
		was("ben", "Autohaus Weidendamm", "weidendamm.example", "Autohaus mit Wartebereich.", "Handel", "Knut Weidendamm", "Wartebereich, 10 kg im Monat", 10, -124, []demoStage{{158, Contacted}, {139, Offer}}, "Preis", "für den Wartebereich ist uns der Preis zu hoch, da tut es etwas Einfaches."),
	}
}

// demoSays fills in the quote for each reason above: the sentence stands in their mail.
func (c *CRM) demoSays(ctx context.Context) error {
	return c.DB.Do(ctx, func(ctx context.Context, _ *store.Tx) error {
		rows, err := store.All[Moment](ctx, c.DB, momentCols+`WHERE m.title='Unsere Entscheidung'`)
		if err != nil {
			return err
		}
		for _, m := range rows {
			quote := first(m.Text)
			if _, _, err := c.DB.Exec(ctx, `UPDATE deal SET reason_quote=?, reason_moment=? WHERE company_id=? AND reason<>''`, quote, m.ID, m.CompanyID); err != nil {
				return err
			}
		}
		return nil
	})
}
