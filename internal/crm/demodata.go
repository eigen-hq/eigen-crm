package crm

import (
	"github.com/eigen-hq/eigen-kit/desk"
	"github.com/eigen-hq/eigen-kit/store"
)

func demoCompanies() []demoCompany {
	return []demoCompany{
		{
			company: store.Set{"name": "Hotel Astra", "domain": "hotel-astra.example", "website": "https://hotel-astra.example", "about": "Hotel mit 86 Zimmern am Fischmarkt, bekannt für sein Frühstück.", "industry": "Hotel", "size": "60", "street": "Große Elbstraße 112", "zip": "22767", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 860", "mood": "good", "mood_why": "Fragt konkret nach Details, die nur zählen, wenn man kaufen will",
				"standing": "Frau Sommer will ab Januar auf euren Kaffee umstellen, wenn Schulung und Liefertag passen. Das Angebot über 60 kg im Monat liegt seit sechs Tagen bei ihr. Entscheiden wird sie zusammen mit Herrn Krüger, dem der Preis wichtig ist."},
			people: []store.Set{{"name": "Miriam Sommer", "role": "Leitung Einkauf", "mail": "m.sommer@hotel-astra.example", "phone": "+49 40 5550 861", "lang": "de"}, {"name": "Volker Krüger", "role": "Direktor", "mail": "krueger@hotel-astra.example", "lang": "de"}},
			deal:   store.Set{"title": "Frühstück und Bar, 60 kg im Monat", "stage": "offer", "amount": euros(1188), "per": "month", "close_on": "", "why": "Das Angebot liegt vor, sie klärt letzte Fragen."}, since: 6, steps: []demoStage{{24, Talking}},
			told: []told{
				{days: -24, clock: "14:05", kind: Mail, dir: "them", title: "Kaffee für unser Frühstück", gist: "Sucht einen neuen Röster fürs Frühstück, 60 kg im Monat", body: "Guten Tag Frau Brandt,\n\neine Kollegin aus dem Café Lindgrün hat Sie empfohlen. Wir suchen für unser Frühstück und die Bar einen neuen Röster. Wir brauchen etwa 60 Kilo im Monat. Mit unserem jetzigen Lieferanten sind wir nicht mehr glücklich, er kommt immer öfter zu spät.\n\nHaben Sie Kapazität für ein Haus unserer Größe?\n\nMiriam Sommer"},
				{days: -23, clock: "09:12", kind: Mail, dir: "us", title: "Re: Kaffee für unser Frühstück", gist: "Ja, und Vorschlag für eine Verkostung im Haus", body: "Guten Tag Frau Sommer,\n\nja, 60 Kilo im Monat rösten wir gut mit. Am besten probieren Sie zuerst. Ich komme gern mit allen drei Röstungen zu Ihnen ins Haus.\n\nPasst Ihnen nächste Woche Dienstag oder Mittwoch am Vormittag?", thread: "hotelastra0@demo.example"},
				{days: -16, clock: "10:00", kind: Meeting, dir: "both", title: "Verkostung im Hotel", gist: "Hafen kam am besten an, der Preis ist Herrn Krüger wichtig", minutes: 60, place: "Hotel Astra", body: "Verkostung mit Frau Sommer und Herrn Krüger. Hafen kam mit Abstand am besten an, für die Bar wollen sie Deich dazu. Herr Krüger fragt sofort nach dem Preis und will nicht über 20 Euro je Kilo. Sie haben zwei Maschinen von Dalla Corte. Der jetzige Vertrag läuft bis Ende Januar."},
				{days: -6, clock: "16:40", kind: Mail, dir: "us", title: "Unser Angebot für das Hotel Astra", gist: "Angebot: 60 kg im Monat zu 19,80 Euro je Kilo, frei Haus", body: "Guten Tag Frau Sommer,\n\nwie besprochen unser Angebot: 45 kg Hafen und 15 kg Deich im Monat, 19,80 Euro je Kilo, frei Haus, monatlich kündbar.\n\nEine Mühle für die Bar stellen wir Ihnen dazu. Sagen Sie mir gern, was noch offen ist."},
				{days: 0, clock: "08:14", kind: Mail, dir: "them", title: "Re: Unser Angebot für das Hotel Astra", gist: "Fragt nach Schulung fürs Team und Lieferung am Montag vor 7 Uhr", body: "Guten Morgen Frau Brandt,\n\ndas Angebot sieht gut aus, danke. Zwei Dinge wüssten wir gern noch, bevor wir zusagen:\n\nIst eine Schulung für unser Frühstücksteam dabei? Das sind acht Leute. Und können Sie montags vor 7 Uhr liefern, bevor das Frühstück losgeht?\n\nWenn das passt, würden wir gern noch vor dem Jahreswechsel entscheiden.\n\nMiriam Sommer", thread: "hotelastra3@demo.example"},
			},
			facts:   []demoFact{{"Bedarf", "Etwa 60 kg im Monat", "Wir brauchen etwa 60 Kilo im Monat.", 0, 0}, {"Entscheidung", "Frau Sommer mit Herrn Krüger, möglichst vor dem Jahreswechsel", "würden wir gern noch vor dem Jahreswechsel entscheiden", 4, 0}, {"Maschine", "Dalla Corte", "Sie haben zwei Maschinen von Dalla Corte.", 2, 0}, {"Heutiger Lieferant", "Kommt immer öfter zu spät", "er kommt immer öfter zu spät", 0, 0}, {"Preis", "Nicht über 20 Euro je Kilo", "will nicht über 20 Euro je Kilo", 2, 2}, {"Vertrag", "Der jetzige läuft bis Ende Januar", "Der jetzige Vertrag läuft bis Ende Januar.", 2, 0}, {"Empfohlen von", "Café Lindgrün", "eine Kollegin aus dem Café Lindgrün hat Sie empfohlen", 0, 0}},
			promise: []demoPromise{{true, "Angebot schicken", -6, "", 2, true, false}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Op: "sendMail", Kind: "sendMail", Rank: 5, Title: "Antwort an Miriam Sommer",
					Why:     "Sie hat heute früh zwei Fragen gestellt und will noch vor dem Jahreswechsel zusagen. Pünktlichkeit zählt für sie: Der jetzige Lieferant [kommt immer öfter zu spät](#moment/" + itoa(int(i.told[0])) + ").",
					Without: "Sie entscheidet vielleicht ohne diese Antwort, oder erst im neuen Jahr.",
					Input:   input(mailIn{CompanyID: i.company, To: []string{"m.sommer@hotel-astra.example"}, Subject: "Re: Unser Angebot für das Hotel Astra", ReplyTo: i.told[4], Text: "Guten Morgen Frau Sommer,\n\nbeides geht. Die Schulung für Ihr Frühstücksteam ist dabei: Ich komme für zwei Stunden zu Ihnen, acht Leute passen gut in einen Termin.\n\nUnd montags liefern wir vor 7 Uhr. Sie wären die erste Station der Tour, damit der Kaffee sicher vor dem Frühstück da ist.\n\nEine Kleinigkeit noch: Die Rechnung vom Adventsbrunch ist bei uns noch offen. Schauen Sie bitte kurz nach?\n\nWenn Sie bis zum 30. Dezember zusagen, bekommen Sie die erste Lieferung am ersten Montag im Januar. Soll ich Ihnen den Termin für die Schulung gleich dazu vorschlagen?"})}
			},
		},
		{
			company: store.Set{"name": "Werft 9 Coworking", "domain": "werft9.example", "website": "https://werft9.example", "about": "Coworking mit 120 Plätzen in einer alten Schiffbauhalle.", "industry": "Coworking", "size": "9", "street": "Hermann-Blohm-Straße 3", "zip": "20457", "city": "Hamburg", "country": "DE", "mood": "good", "mood_why": "Redet schon über den Aufstellort der Mühle", "owner": "ida",
				"standing": "Jan will weg von den Kapseln und erst einmal probieren. Du hast ihm gestern am Telefon das Probepaket bis morgen versprochen. Wenn es seinen Leuten schmeckt, geht es um 35 kg im Monat."},
			people: []store.Set{{"name": "Jan Petersen", "role": "Leiter Haus und Technik", "mail": "jan@werft9.example", "phone": "+49 171 5550 913", "lang": "de"}},
			deal:   store.Set{"title": "Weg von den Kapseln, 35 kg im Monat", "stage": "talking", "amount": euros(752), "per": "month", "why": "Will probieren und dann entscheiden."}, since: 1,
			told: []told{
				{days: -9, clock: "11:30", kind: Mail, dir: "them", title: "Kaffee ohne Kapseln", gist: "Will weg von Kapseln, 120 Leute, Budget offen", body: "Moin,\n\nwir haben hier 120 Leute und einen Berg Kapselmüll. Das soll aufhören. Was würdet ihr uns empfehlen?\n\nJan"},
				{days: -8, clock: "09:02", kind: Mail, dir: "us", title: "Re: Kaffee ohne Kapseln", gist: "Zwei Vollautomaten und Vorschlag zu telefonieren", body: "Moin Jan,\n\nbei 120 Leuten passen zwei Vollautomaten mit eigener Mühle. Lass uns kurz telefonieren, dann rechne ich dir das durch.", thread: "werft9coworking0@demo.example"},
				{days: -1, clock: "15:20", kind: Call, dir: "both", title: "Telefonat mit Jan", gist: "Probepaket bis morgen, dann entscheidet das Haus gemeinsam", body: "Jan am Telefon: Sie rechnen mit 35 Kilo im Monat. Er will erst probieren, dann stimmt das ganze Haus ab. Ich schicke ihm bis übermorgen das Probepaket mit allen drei Sorten. Er meldet sich danach mit dem Ergebnis der Abstimmung. Sie haben noch zwei alte Jura stehen."},
			},
			facts:   []demoFact{{"Bedarf", "35 kg im Monat", "Sie rechnen mit 35 Kilo im Monat.", 2, 0}, {"Entscheidung", "Das ganze Haus stimmt ab", "dann stimmt das ganze Haus ab", 2, 0}, {"Maschine", "Jura", "Sie haben noch zwei alte Jura stehen.", 2, 0}, {"Antrieb", "Kapselmüll soll aufhören", "einen Berg Kapselmüll. Das soll aufhören", 0, 0}},
			promise: []demoPromise{{true, "Probepaket mit allen drei Sorten schicken", 1, "Ich schicke ihm bis übermorgen das Probepaket", 2, false, true}, {false, "Ergebnis der Abstimmung melden", 9, "Er meldet sich danach mit dem Ergebnis der Abstimmung.", 2, false, true}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepTask, Rank: 5, Title: "Probepaket für Jan packen",
					Why: "Du hast es ihm [gestern am Telefon](#moment/" + itoa(int(i.told[2])) + ") bis morgen versprochen. Heute muss es zur Post, damit es ankommt.", Without: "Es kommt nach dem versprochenen Tag an.",
					Input: input(Doable{CompanyID: i.company, PromiseID: i.promises[0], Who: "Jan Petersen", Points: []string{"Je 250 g Hafen, Alster und Deich, als ganze Bohne", "Mahlgrad für die alte Jura dazuschreiben", "Karte: Wie habt ihr abgestimmt?"}, Address: "Werft 9 Coworking\nJan Petersen\nHermann-Blohm-Straße 3\n20457 Hamburg"})}
			},
		},
		{
			company: store.Set{"name": "Stadtbäckerei Harms", "domain": "baeckerei-harms.example", "website": "https://baeckerei-harms.example", "about": "Familienbäckerei mit sieben Filialen in Harburg.", "industry": "Bäckerei", "size": "85", "street": "Lüneburger Straße 40", "zip": "21073", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 770", "mood": "unsure", "mood_why": "Schwankt zwischen Preis und Qualität",
				"standing": "Das größte offene Angebot: 180 kg im Monat für alle sieben Filialen. Herr Harms wollte sich bis gestern entscheiden und hat sich nicht gemeldet. Ein Mitbewerber ist billiger, sein Sohn ist für euch."},
			people: []store.Set{{"name": "Rolf Harms", "role": "Inhaber", "mail": "rolf@baeckerei-harms.example", "phone": "+49 172 5550 771", "lang": "de"}, {"name": "Timo Harms", "role": "Filialen", "mail": "timo@baeckerei-harms.example", "lang": "de"}},
			deal:   store.Set{"title": "Alle sieben Filialen, 180 kg im Monat", "stage": "offer", "amount": euros(3564), "per": "month", "close_on": demoDay(-1), "why": "Angebot liegt vor, ein Mitbewerber ist billiger."}, since: 13, steps: []demoStage{{30, Talking}},
			told: []told{
				{days: -30, clock: "10:00", kind: Meeting, dir: "both", title: "Erstes Gespräch in Harburg", gist: "Kaffee soll zum Brot passen, sieben Filialen", minutes: 90, place: "Harburg", body: "Mit Rolf und Timo Harms in der Backstube. Sieben Filialen, zusammen 180 Kilo im Monat. Timo findet, der Kaffee muss so gut sein wie das Brot. Rolf schaut auf den Preis. Überall stehen Maschinen von WMF."},
				{days: -13, clock: "12:10", kind: Mail, dir: "us", title: "Angebot für Ihre sieben Filialen", gist: "Angebot: 180 kg im Monat zu 19,80 Euro je Kilo", body: "Guten Tag Herr Harms,\n\nanbei unser Angebot für alle sieben Filialen: 180 kg im Monat zu 19,80 Euro je Kilo, Lieferung jeden Dienstag in die Backstube.\n\nBeste Grüße nach Harburg"},
				{days: -7, clock: "17:45", kind: Mail, dir: "them", title: "Re: Angebot für Ihre sieben Filialen", gist: "Ein anderer ist zwei Euro billiger, Entscheidung in einer Woche", body: "Hallo Frau Brandt,\n\ndanke. Ein anderer Röster liegt zwei Euro je Kilo darunter. Timo möchte trotzdem Ihren. Ich entscheide mich in den nächsten sechs Tagen und melde mich.\n\nHarms", thread: "stadtbäckereiharms1@demo.example"},
				{days: -7, clock: "18:20", kind: Mail, dir: "us", title: "Re: Angebot für Ihre sieben Filialen", gist: "Verstanden, meldet euch gern bei Fragen", body: "Hallo Herr Harms,\n\ndanke für die offenen Worte. Wenn es hilft: Timo kann jederzeit mit seinen Leuten bei uns in der Rösterei probieren kommen.", thread: "stadtbäckereiharms1@demo.example"},
			},
			facts:   []demoFact{{"Bedarf", "180 kg im Monat, sieben Filialen", "Sieben Filialen, zusammen 180 Kilo im Monat.", 0, 0}, {"Mitbewerber", "Zwei Euro je Kilo billiger", "Ein anderer Röster liegt zwei Euro je Kilo darunter.", 2, 0}, {"Haltung", "Will euren Kaffee", "Timo möchte trotzdem Ihren.", 2, 2}, {"Maschine", "WMF", "Überall stehen Maschinen von WMF.", 0, 0}},
			promise: []demoPromise{{false, "Entscheidung mitteilen", -1, "Ich entscheide mich in den nächsten sechs Tagen und melde mich.", 2, false, true}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepCall, Rank: 4, Title: "Rolf Harms anrufen",
					Why: "Er wollte sich [bis gestern](#moment/" + itoa(int(i.told[2])) + ") entscheiden. Am Telefon lässt sich über den Preis reden, in einer Mail wird daraus schnell ein Nein.", Without: "Der andere Röster bekommt den Zuschlag, weil er zuletzt da war.",
					Input: input(Doable{CompanyID: i.company, Who: "Rolf Harms", Phone: "+49 172 5550 771", Points: []string{"Frag zuerst, wie die Woche vor den Feiertagen lief.", "Dann offen: Woran hängt es noch, nur an den zwei Euro?", "Was für euch spricht: Timo will den Kaffee, und ihr liefert dienstags direkt in die Backstube.", "Wenn es der Preis ist: Biete an, mit zwei Filialen für einen Monat zu beginnen.", "Halt am Ende einen Tag fest, an dem er entscheidet."}})}
			},
		},
		{
			company: store.Set{"name": "Tagungshaus Moorhof", "domain": "moorhof.example", "website": "https://moorhof.example", "about": "Tagungshaus mit 40 Betten im Alten Land.", "industry": "Tagung", "size": "22", "street": "Am Deich 2", "zip": "21635", "city": "Jork", "country": "DE", "mood": "fine", "mood_why": "Sachlich, interessiert",
				"standing": "Erstes Treffen steht an. Frau Oltmanns vergleicht drei Röster und achtet auf Bio-Siegel. Ob ihr nach Jork liefert, hat sie noch nicht gefragt."},
			people: []store.Set{{"name": "Karin Oltmanns", "role": "Hausleitung", "mail": "oltmanns@moorhof.example", "phone": "+49 4162 5550 12", "lang": "de"}},
			deal:   store.Set{"title": "Kaffee für Tagungen, 25 kg im Monat", "stage": "talking", "amount": euros(537), "per": "month", "why": "Vergleicht drei Röster."}, since: 12,
			told: []told{
				{days: -12, clock: "13:22", kind: Mail, dir: "them", title: "Anfrage Bio-Kaffee", gist: "Sucht Bio-Kaffee für Tagungen, vergleicht drei Röster", body: "Guten Tag,\n\nwir suchen Kaffee für unser Tagungshaus, ungefähr 25 Kilo im Monat. Wichtig ist uns ein Bio-Siegel. Ich spreche mit drei Röstereien und würde Sie gern kennenlernen.\n\nKarin Oltmanns"},
				{days: -11, clock: "10:15", kind: Mail, dir: "us", title: "Re: Anfrage Bio-Kaffee", gist: "Einladung in die Rösterei", body: "Guten Tag Frau Oltmanns,\n\nkommen Sie gern zu uns in die Rösterei, dann sehen und schmecken Sie alles. Unsere Hausröstung Alster ist bio-zertifiziert.", thread: "tagungshausmoorhof0@demo.example"},
				{days: 1, clock: "10:00", kind: Meeting, dir: "both", title: "Besuch in der Rösterei", minutes: 60, place: "Rösterei, Ottenser Hauptstraße 21"},
			},
			facts: []demoFact{{"Bedarf", "Ungefähr 25 kg im Monat", "ungefähr 25 Kilo im Monat", 0, 0}, {"Wichtig", "Bio-Siegel", "Wichtig ist uns ein Bio-Siegel.", 0, 0}, {"Mitbewerber", "Spricht mit drei Röstereien", "Ich spreche mit drei Röstereien", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepBrief, Rank: 4, For: "ida", Ref: ref("moment", i.told[2]), Title: "Dein Termin mit Tagungshaus Moorhof", Why: "Gut wäre, wenn sie mit einem Probepaket und einem festen Tag für das Angebot nach Hause fährt.",
					Input: input(Doable{CompanyID: i.company, MomentID: i.told[2], Address: "Rösterei, Ottenser Hauptstraße 21", Points: []string{"Karin Oltmanns leitet das Haus und vergleicht drei Röstereien.", "Ihr geht es zuerst um das Bio-Siegel. Nur Alster hat es, zeig ihr den Nachweis.", "Frag, welche Maschine sie haben, das wissen wir noch nicht.", "Jork liegt außerhalb der Tour: Klär, ob eine Lieferung alle zwei Wochen reicht."}})}
			},
		},
		{
			company: store.Set{"name": "Kanzlei Brandis & Partner", "domain": "brandis-partner.example", "website": "https://brandis-partner.example", "about": "Wirtschaftskanzlei mit 34 Leuten in der Innenstadt.", "industry": "Kanzlei", "size": "34", "street": "Neuer Wall 55", "zip": "20354", "city": "Hamburg", "country": "DE", "mood": "fine", "mood_why": "Kurz angebunden, aber freundlich",
				"standing": "Frau Wolter fand das Probepaket gut und wollte es im Partnerkreis ansprechen. Seit eurer Nachfrage vor neun Tagen ist es still."},
			people: []store.Set{{"name": "Beate Wolter", "role": "Büroleitung", "mail": "wolter@brandis-partner.example", "lang": "de"}},
			deal:   store.Set{"title": "Büro am Neuen Wall, 15 kg im Monat", "stage": "talking", "amount": euros(360), "per": "month", "why": "Wartet auf den Partnerkreis."}, since: 20,
			told: []told{
				{days: -20, clock: "15:40", kind: Mail, dir: "them", title: "Probepaket", gist: "Probepaket kam gut an, spricht es im Partnerkreis an", body: "Sehr geehrte Frau Brandt,\n\nvielen Dank für das Paket, der milde hat allen am besten geschmeckt. Ich spreche es in der nächsten Partnerrunde an.\n\nB. Wolter"},
				{days: -9, clock: "09:50", kind: Mail, dir: "us", title: "Re: Probepaket", gist: "Fragt, wie die Partnerrunde war", body: "Sehr geehrte Frau Wolter,\n\ndas freut mich. Wie war die Partnerrunde? Wenn es Fragen gab, beantworte ich sie gern.", thread: "kanzleibrandis&partner0@demo.example"},
			},
			facts: []demoFact{{"Geschmack", "Alster kam am besten an", "der milde hat allen am besten geschmeckt", 0, 0}, {"Entscheidung", "Partnerrunde", "Ich spreche es in der nächsten Partnerrunde an.", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Op: "sendMail", Kind: "sendMail", Rank: 3, Title: "Freundlich nachhaken bei Beate Wolter", Why: "Seit neun Tagen keine Antwort. Es ist erst die zweite Nachfrage, und der Start im Januar gibt einen guten Grund.", Without: "Das Thema geht über die Feiertage unter.",
					Input: input(mailIn{CompanyID: i.company, To: []string{"wolter@brandis-partner.example"}, Subject: "Re: Probepaket", ReplyTo: i.told[1], Text: "Sehr geehrte Frau Wolter,\n\nvor den Feiertagen kommt vieles zusammen, deshalb nur kurz: Soll ich Ihnen für die Partnerrunde eine halbe Seite mit Preis und Ablauf schreiben? Dann müssen Sie nichts zusammentragen.\n\nEin Start wäre ab der zweiten Januarwoche möglich."})}
			},
		},
		{
			company: store.Set{"name": "Alster Digital GmbH", "domain": "alster-digital.example", "website": "https://alster-digital.example", "about": "Agentur für Onlineshops, 52 Leute.", "industry": "Agentur", "size": "52", "street": "Schanzenstraße 75", "zip": "20357", "city": "Hamburg", "country": "DE", "vat": "DE000000001", "billing_mail": "rechnung@alster-digital.example", "mood": "upset", "mood_why": "Zwei Lieferungen kamen zu spät", "owner": "jonas",
				"standing": "Guter Kunde seit März, 24 kg im Monat. Zwei Lieferungen kamen zuletzt zu spät, Nadine war deutlich verärgert. Jonas hat die Tour umgestellt, die Lieferung am Montag war pünktlich."},
			people: []store.Set{{"name": "Nadine Roth", "role": "Office Management", "mail": "nadine@alster-digital.example", "phone": "+49 40 5550 525", "lang": "de"}},
			deal:   store.Set{"title": "Büro Schanze, 24 kg im Monat", "stage": "won", "amount": euros(516), "per": "month", "reason": "Geschmack"}, since: 280, steps: []demoStage{{330, Talking}, {301, Offer}},
			hum: []int{160, 159, 145, 144, 130, 117, 116, 102, 88, 87, 74, 60, 59, 45, 31, 30},
			told: []told{
				{days: -10, clock: "08:55", kind: Mail, dir: "them", title: "Schon wieder kein Kaffee", gist: "Verärgert: zum zweiten Mal kam die Lieferung zu spät", body: "Hi Jonas,\n\ndas ist jetzt das zweite Mal in Folge, dass montags nichts da ist. 52 Leute ohne Kaffee sind kein Spaß. Was ist da los?\n\nNadine"},
				{days: -10, clock: "10:05", kind: Mail, dir: "us", title: "Re: Schon wieder kein Kaffee", gist: "Entschuldigung, die Tour ist umgestellt", body: "Hi Nadine,\n\ndu hast recht, das war unser Fehler. Ich habe die Tour umgestellt, ihr seid ab jetzt vor 9 Uhr dran. Die letzte Lieferung geht auf uns.", thread: "alsterdigitalgmbh0@demo.example"},
				{days: -3, clock: "09:10", kind: Mail, dir: "them", title: "Re: Schon wieder kein Kaffee", gist: "Diesmal war alles pünktlich", body: "Diesmal war um 8:40 alles da, danke! Unsere Franke mahlt übrigens etwas grob, könnt ihr bei Gelegenheit mal schauen?", thread: "alsterdigitalgmbh0@demo.example"},
			},
			facts: []demoFact{{"Maschine", "Franke", "Unsere Franke mahlt übrigens etwas grob", 2, 0}, {"Wichtig", "Montags vor 9 Uhr", "dass montags nichts da ist", 0, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepCall, Rank: 5, Title: "Nadine Roth wegen der Mühle anrufen",
					Why:     "Sie hat vor drei Tagen [um einen Blick auf die Mühle gebeten](#moment/" + itoa(int(i.told[2])) + "), und niemand hat geantwortet. Jetzt ist eine Beschwerde daraus geworden. Die kommt zuerst, und am besten am Telefon.",
					Without: "Nach zwei späten Lieferungen ist das der dritte Ärger in einem Monat.",
					Input:   input(Doable{CompanyID: i.company, Who: "Nadine Roth", Phone: "+49 40 5550 525", Points: []string{"Sag zuerst, dass ihre Bitte liegen geblieben ist.", "Frag, wie der Kaffee gerade schmeckt, und hör zu.", "Biete an, die Franke am Montag gegen 9 Uhr einzustellen, das dauert zehn Minuten.", "Sag ihr, wen sie direkt anrufen kann, wenn wieder etwas ist."}})}
			},
		},
		{
			company: store.Set{"name": "Café Lindgrün", "domain": "lindgruen.example", "website": "https://lindgruen.example", "about": "Café mit eigener Backstube in Winterhude.", "industry": "Café", "size": "11", "street": "Mühlenkamp 32", "zip": "22303", "city": "Hamburg", "country": "DE", "mood": "good", "mood_why": "Empfiehlt euch weiter",
				"standing": "Eure treuste Kundin: 48 kg im Monat seit zwei Jahren. Lena hat euch dem Hotel Astra empfohlen. Bedankt habt ihr euch dafür noch nicht."},
			people: []store.Set{{"name": "Lena Lindgrün", "role": "Inhaberin", "mail": "lena@lindgruen.example", "phone": "+49 176 5550 320", "lang": "de"}},
			deal:   store.Set{"title": "Café, 48 kg im Monat", "stage": "won", "amount": euros(1032), "per": "month"}, since: 710, steps: []demoStage{{724, Talking}, {718, Offer}},
			hum: []int{175, 168, 161, 154, 147, 140, 133, 126, 119, 112, 105, 98, 91, 84, 77, 70, 63, 56, 49, 42, 35, 28, 21, 14, 7, 6},
			told: []told{{days: -299, clock: "09:15", kind: Mail, dir: "them", title: "Noch ein Jahr", gist: "Bleibt ein weiteres Jahr dabei", body: "Liebe Ida,\n\n" + demoStays() + " Falls sich bei uns etwas ändert, sage ich es vier Wochen vorher.\n\nLena"},
				{days: -4, clock: "12:30", kind: Mail, dir: "them", title: "Januar", gist: "Im Januar zwei Wochen Betriebsferien", body: "Liebe Ida,\n\nim Januar machen wir zwei Wochen zu, vom 4. bis 17. Bitte da nichts liefern. Danach brauche ich eher mehr, wir bekommen eine zweite La Marzocco.\n\nLena"},
				{days: 1, clock: "14:30", kind: Meeting, dir: "both", title: "Zweite Maschine ansehen", minutes: 45, place: "Café Lindgrün, Mühlenkamp 32"}},
			facts: []demoFact{{"Maschine", "La Marzocco", "wir bekommen eine zweite La Marzocco", 1, 0}, {"Betriebsferien", "4. bis 17. Januar, keine Lieferung", "vom 4. bis 17. Bitte da nichts liefern", 1, 0}},
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepBrief, Rank: 4, For: "ida", Ref: ref("moment", i.told[2]), Title: "Dein Termin mit Café Lindgrün", Why: "Danach steht fest, wie viel Lena ab dem 18. Januar bekommt.",
					Input: input(Doable{CompanyID: i.company, MomentID: i.told[2], Points: []string{"Bedank dich: Lena hat euch dem Hotel Astra empfohlen.", "Ab dem 18. Januar braucht sie mehr. Rechnet zusammen aus, wie viel.", "Frag, wer die neuen Leute an der zweiten Maschine einweist."}})}
			},
		},
		{
			company: store.Set{"name": "Nordlicht Filmproduktion", "domain": "nordlicht-film.example", "website": "https://nordlicht-film.example", "about": "Produziert Dokumentarfilme, 18 Leute.", "industry": "Film", "size": "18", "city": "Hamburg", "country": "DE", "mood": "good", "mood_why": "Hat schnell zugesagt",
				"standing": "Gestern zugesagt: 12 kg im Monat ab Januar. Offen ist nur noch der erste Liefertag."},
			people: []store.Set{{"name": "Aylin Demir", "role": "Produktionsleitung", "mail": "aylin@nordlicht-film.example", "lang": "de"}},
			deal:   store.Set{"title": "Büro und Drehs, 12 kg im Monat", "stage": "won", "amount": euros(288), "per": "month", "why": "Hat gestern zugesagt.", "reason": "Schnelles Angebot"}, since: 1, steps: []demoStage{{12, Contacted}, {8, Offer}},
			told: []told{
				{days: -8, clock: "11:00", kind: Mail, dir: "us", title: "Kaffee für Büro und Drehs", gist: "Angebot: 12 kg im Monat, auch in der Thermoskanne für Drehs", body: "Hallo Aylin,\n\n12 kg im Monat zu 24 Euro je Kilo, frei Haus. Für Drehs leihen wir euch zwei große Kannen."},
				{days: -1, clock: "17:12", kind: Mail, dir: "them", title: "Re: Kaffee für Büro und Drehs", gist: "Sagt zu, Start im Januar", body: "Hallo Ida,\n\nmachen wir! Start gern im Januar. Wann kommt die erste Lieferung?\n\nAylin", thread: "nordlichtfilmproduktion0@demo.example"},
			},
			facts: []demoFact{{"Besonderheit", "Braucht Kaffee auch für Drehs", "Start gern im Januar", 1, 0}},
		},
		{
			company: store.Set{"name": "Fahrradmanufaktur Eilbek", "domain": "eilbek-raeder.example", "website": "https://eilbek-raeder.example", "about": "Baut Räder nach Maß, 26 Leute.", "industry": "Handwerk", "size": "26", "street": "Wandsbeker Chaussee 174", "zip": "22089", "city": "Hamburg", "country": "DE", "mood": "fine", "mood_why": "War interessiert, dann still",
				"standing": "Wollte nach dem Umzug der Werkstatt neu über Kaffee nachdenken. Der Umzug war für Ende November geplant, seitdem kein Kontakt."},
			people: []store.Set{{"name": "Sven Matthiesen", "role": "Geschäftsführer", "mail": "sven@eilbek-raeder.example", "phone": "+49 40 5550 260", "lang": "de"}},
			deal:   store.Set{"title": "Werkstatt und Laden, 10 kg im Monat", "stage": "contacted", "amount": euros(240), "per": "month", "why": "Wartet auf den Umzug."}, since: 41,
			told: []told{{days: -41, clock: "16:00", kind: Call, dir: "both", title: "Kurzes Telefonat", gist: "Erst nach dem Umzug Ende November wieder melden", body: "Sven ziehen gerade um. Er will nach dem Umzug Ende November neu darüber nachdenken. Freut sich, wenn wir uns dann melden."}},
		},
		{
			company: store.Set{"name": "Elbkontor Versicherungsmakler", "domain": "elbkontor.example", "website": "https://elbkontor.example", "about": "Maklerbüro mit 40 Leuten am Baumwall.", "industry": "Versicherung", "size": "40", "street": "Baumwall 7", "zip": "20459", "city": "Hamburg", "country": "DE", "phone": "+49 40 5550 990",
				"standing": "Aus deiner Suche übernommen. Sie haben noch nie von euch gehört."},
			people: []store.Set{{"name": "Friederike Halbach", "role": "Geschäftsführerin"}},
			deal:   store.Set{"title": "Büro am Baumwall", "stage": "found"}, since: 1,
			card: func(i demoIDs) *desk.Proposal {
				return &desk.Proposal{Kind: stepLetter, Rank: 2, Title: "Brief an Friederike Halbach", Why: "Sie passen gut: 40 Leute, zehn Minuten entfernt, viele Kundentermine im Haus. Eine erste Werbemail ist in Deutschland ohne Zustimmung nicht erlaubt, ein Brief schon.", Without: "Sie erfahren nichts von euch.",
					Input: input(Doable{CompanyID: i.company, Who: "Friederike Halbach", Phone: "+49 40 5550 990", Address: "Elbkontor Versicherungsmakler\nFriederike Halbach\nBaumwall 7\n20459 Hamburg", Points: []string{}, Text: "Sehr geehrte Frau Halbach,\n\nwir rösten Kaffee in Ottensen, zehn Minuten mit dem Lastenrad vom Baumwall entfernt.\n\nBei Ihnen sitzen jeden Tag Kunden am Tisch. Wir würden Ihnen gern zeigen, was ein guter Kaffee dabei ausmacht: mit einem Probepaket für Ihr Büro, drei Sorten, kostenlos.\n\nWenn Sie es haben möchten, genügt ein kurzer Anruf oder eine Mail an hallo@morgenrot.example. Möchten Sie keine Post mehr von uns, sagen Sie es uns bitte, dann kommt keine mehr."})}
			},
		},
		{
			company: store.Set{"name": "Medienhaus Kieler Straße", "domain": "medienhaus-ks.example", "about": "Vermietet Studios und Büros.", "industry": "Medien", "size": "15", "city": "Hamburg", "country": "DE", "mood": "fine",
				"standing": "Bekommt im Februar ein neues Haushaltsjahr. Bis dahin ruht es, wie von Herrn Aydin gewünscht."},
			people: []store.Set{{"name": "Cem Aydin", "role": "Verwaltung", "mail": "aydin@medienhaus-ks.example", "lang": "de"}},
			deal:   store.Set{"title": "Studios, 20 kg im Monat", "stage": "talking", "amount": euros(430), "per": "month", "rest_until": demoDay(41), "why": "Budget erst ab Februar."}, since: 26,
			told: []told{{days: -26, clock: "14:00", kind: Mail, dir: "them", title: "Kaffee nächstes Jahr", gist: "Budget erst ab Februar, bitte dann melden", body: "Hallo Frau Brandt,\n\nleider ist das Budget für dieses Jahr weg. Bitte melden Sie sich im Februar noch einmal.\n\nC. Aydin"}},
		},
		{
			company: store.Set{"name": "Praxis Dr. Vogt", "domain": "praxis-vogt.example", "about": "Zahnarztpraxis in Eimsbüttel.", "industry": "Praxis", "size": "7", "city": "Hamburg", "country": "DE", "sole": 1, "mood": "good",
				"standing": "Kleiner, treuer Kunde: 6 kg im Monat, bestellt immer selbst."},
			people: []store.Set{{"name": "Dr. Helene Vogt", "role": "Zahnärztin", "mail": "vogt@praxis-vogt.example", "lang": "de"}},
			deal:   store.Set{"title": "Praxis, 6 kg im Monat", "stage": "won", "amount": euros(144), "per": "month"}, since: 390, steps: []demoStage{{402, Talking}},
			hum: []int{170, 141, 110, 82, 52, 22},
		},
		{
			company: store.Set{"name": "Studio Nord Architekten", "domain": "studio-nord.example", "about": "Architekturbüro, 20 Leute.", "industry": "Architektur", "size": "20", "city": "Hamburg", "country": "DE", "mood": "fine",
				"standing": "Haben sich im November für einen Anbieter mit Mietmaschine entschieden. Der Vertrag dort läuft ein Jahr."},
			people: []store.Set{{"name": "Paul Reimers", "role": "Partner", "mail": "reimers@studio-nord.example", "lang": "de"}},
			deal:   store.Set{"title": "Büro, 12 kg im Monat", "stage": "lost", "amount": euros(288), "per": "month", "why": "Wollten eine Mietmaschine dazu, die wir nicht haben.", "reason": "Mietmaschine"}, since: 33, steps: []demoStage{{58, Talking}, {44, Offer}},
			told:  []told{{days: -33, clock: "09:30", kind: Mail, dir: "them", title: "Absage", gist: "Nehmen einen Anbieter mit Mietmaschine", body: "Hallo Ida,\n\nwir haben uns für einen Anbieter entschieden, bei dem die Maschine zur Miete dabei ist. Der Vertrag läuft ein Jahr. Am Kaffee lag es nicht.\n\nPaul"}},
			facts: []demoFact{{"Grund der Absage", "Wollten eine Mietmaschine dazu", "bei dem die Maschine zur Miete dabei ist", 0, 0}, {"Vertrag", "Läuft ein Jahr beim anderen Anbieter", "Der Vertrag läuft ein Jahr.", 0, 0}},
		},
	}
}
