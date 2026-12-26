package crm

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/eigen-hq/eigen-kit/table"
)

// What the columns of a list are. Names decide first: those people give, in
// German and English, and those of the exports of Outlook, Google, HubSpot,
// Pipedrive, Lexware, sevdesk and phones. Then what a longer name speaks of
// (hints), and the look of the values. Only
// what stays open after that is asked of a model, and nobody is asked what
// the list answers itself.

// Is says what a column holds.
type Is string

const (
	isFirmName Is = "company"
	isContact  Is = "contact" // whom one speaks with there
	isName     Is = "name"    // a person's or a company's, the list decides
	isFirst    Is = "first"
	isMiddle   Is = "middle"
	isLast     Is = "last"
	isGreeting Is = "salutation"
	isTitle    Is = "title"
	isRole     Is = "role"
	isPart     Is = "department"
	isMail     Is = "mail"
	isPhone    Is = "phone"
	isFirmTel  Is = "companyPhone"
	isMobile   Is = "mobile"
	isWeb      Is = "website"
	isStreet   Is = "street"
	isHouse    Is = "house"
	isZip      Is = "zip"
	isCity     Is = "city"
	isAddress  Is = "address"
	isCountry  Is = "country"
	isIndustry Is = "industry"
	isSize     Is = "size"
	isAbout    Is = "about"
	isVAT      Is = "vat"
	isBilling  Is = "billingMail"
	isNumber   Is = "number"
	isNote     Is = "note"
	isNoteDay  Is = "noteDay"  // of a note, or of what was done or is to be done
	isSubject  Is = "subject"  // of something that was done with them
	isSort     Is = "activity" // call, meeting, task
	isDone     Is = "done"
	isOf       Is = "aboutDeal" // the deal it belonged to
	isOwner    Is = "owner"
	isLastDay  Is = "lastContact"
	isSince    Is = "since"  // a customer since
	isStatus   Is = "status" // customer, prospect, supplier
	isSource   Is = "source"
	isLang     Is = "language"
	isYesAd    Is = "consent"   // newsletter: yes
	isMayAd    Is = "mayAd"     // advertising allowed: yes or no
	isNoAd     Is = "objection" // no advertising: x
	isAdDay    Is = "consentDay"
	isAdHow    Is = "consentHow"
	isSole     Is = "privateOrFirm"
	isDeal     Is = "deal"
	isDealNo   Is = "dealNumber" // its number in the program it comes from
	isAmount   Is = "amount"
	isPer      Is = "per"
	isStage    Is = "stage"
	isOutcome  Is = "outcome" // open, won, lost
	isClose    Is = "closeOn"
	isWonDay   Is = "wonOn"
	isWhyLost  Is = "whyLost"
	isMade     Is = "createdOn"  // when the deal began
	isMoved    Is = "stageSince" // since when it is at its stage
	isEnds     Is = "runsUntil"  // the last day of what they bought
	isNotice   Is = "notice"     // how long before that one has to say so
	isCurrency Is = "currency"
	isPrivate  Is = "private" // where they live, when they were born: not for here
	isHomeTel  Is = "homePhone"
	isHomeMail Is = "homeMail"
	isHomeSt   Is = "homeStreet"
	isHomeZip  Is = "homeZip"
	isHomeCity Is = "homeCity"
	isNothing  Is = "nothing" // left out: a program's own bookkeeping
	isKept     Is = "keep"    // kept as something we know, under the column's name
)

// columns are the names of each, the best first, and how its values are read.
var columns = []struct {
	is    Is
	kind  table.Kind
	names string
}{
	{isFirmName, table.Words, "Firma|Firmenname|Unternehmen|Unternehmensname|Name des Unternehmens|Organisation|Kunde|Kundenname|Company|Company name|Organization|Organization name|Organisation Name|Person - Organization|Deal - Organization|Deal - Organisation|Person - Organisation|Associated Company|Primary Associated Company|Zugeordnetes Unternehmen|Zugehöriges Unternehmen|Primäres zugeordnetes Unternehmen|Account|Account name|Customer|Customer name|Betrieb|Arbeitgeber|Geschäftspartner|Debitor|Auftraggeber|Mandant|Klient|Client|Client name|Firma 1|Firma1|Name (Adressattyp Unternehmen)|Name der Firma|Firmierung|Organization 1 - Name|Employer|Business|Business name|Note - Organization|Activity - Organization|Name der Organisation|Associated Company (Primary)|Kunde / Firma|Kunde/Firma|Interessent"},
	{isContact, table.Words, "Ansprechpartner|Ansprechpartnerin|Ansprechperson|Kontaktperson|Kontakt|Kontaktname|Contact person|Contact|Contact name|Deal - Contact person|Deal - Kontaktperson|Associated Contact|Zugeordneter Kontakt|Zugehöriger Kontakt|Partner|Vertreten durch|Inhaber|Geschäftsführer|Owner name|Name der Kontaktperson|Ansprechp.|Anspr.partner|AP"},
	{isName, table.Words, "Name|Vollständiger Name|Vor- und Nachname|Vorname Nachname|Nachname, Vorname|Name, Vorname|Vor- und Zuname|Full name|Person - Name|Person Name|Anzeigename|Display name|Name 1|Name1|Mensch|Person"},
	{isFirst, table.Words, "Vorname|First name|Given name|Forename|Vorname (Adressattyp natürl. Person)|Ansprechpartner Vorname|Vorname Ansprechpartner|Contact first name|Person - First name|Person - Vorname|Rufname"},
	{isMiddle, table.Words, "Weitere Vornamen|Zweiter Vorname|Middle name|Additional name"},
	{isLast, table.Words, "Nachname|Familienname|Zuname|Last name|Family name|Surname|Name (Adressattyp natürl. Person)|Ansprechpartner Nachname|Nachname Ansprechpartner|Ansprechpartner Name|Contact last name|Person - Last name|Person - Nachname"},
	{isGreeting, table.Words, "Anrede|Salutation|Geschlecht|Gender"},
	{isTitle, table.Words, "Akad. Titel|Akademischer Titel|Titel|Title|Name prefix|Namenspräfix|Honorific prefix"},
	{isRole, table.Words, "Position|Funktion|Rolle|Aufgabe|Job title|Jobtitel|Stellenbezeichnung|Berufsbezeichnung|Beruf|Stelle|Tätigkeit|Role|Organization title|Organization 1 - Title|Person - Job title|Person - Position|Jobbezeichnung|Berufsbez."},
	{isPart, table.Words, "Abteilung|Department|Bereich|Organization department|Organization 1 - Department"},
	{isMail, table.Mail, "E-Mail|E-Mail geschäftlich|Email work|E-Mail-Kontakt|Kontakt E-Mail|E-Mail Ansprechpartner|Ansprechpartner E-Mail|Person - Email|Organization - Email|Mailkontakt"},
	{isPhone, table.Phone, "Telefon|Telefonnummer|Telefon geschäftlich|Rufnummer|Festnetz|Durchwahl|Tel. / Handy|Telefon / Handy|Tel. / Mobil|Telefon / Mobil|Telefon/Fax|Phone|Phone number|Business phone|Work phone|Direct phone|Telephone|Fon|Ruf|Person - Phone|Ansprechpartner Telefon|Telefon Ansprechpartner"},
	{isFirmTel, table.Phone, "Zentrale|Telefonzentrale|Telefon Zentrale|Telefon Firma|Firmentelefon|Haupttelefon Firma|Company main phone|Company phone|Main phone|Organization - Phone|Switchboard"},
	{isMobile, table.Phone, "Mobil|Mobiltelefon|Mobilnummer|Mobiltelefonnummer|Telefon mobil|Handy|Handynummer|Mobile|Mobile phone|Mobile phone number|Mobile number|Cell|Cell phone|Funk|Person - Phone - Mobile|WhatsApp"},
	{isWeb, table.Web, "Webseite|Website|Website URL|Homepage|Internet|Internetadresse|Internetseite|Web|Web page|URL|WWW|Domain|Domäne|Domain-Name|Company domain name|Unternehmensdomain|Domain-Name des Unternehmens|Organization - Website"},
	{isStreet, table.Words, "Straße|Straße geschäftlich|Straße und Hausnummer|Straße, Hausnummer|Straße / Nr.|Straße/Hausnummer|Straße, Nr.|Straße Nr.|Rechnungsadresse Straße|Rechnung Straße|Street|Street address|Business street|Address street|Billing street|Address line 1|Adresszeile 1|Straße (Rechnungsadresse)|Strasse 1|Lieferadresse Straße|Shipping street|Street name|Street/road name of Address|Adresse Straße"},
	{isHouse, table.Words, "Hausnummer|Hausnr.|Haus-Nr.|House number|Street number|House number of Address|Nr"},
	{isZip, table.Words, "PLZ|Postleitzahl|Postleitzahl geschäftlich|Rechnungsadresse PLZ|Rechnung PLZ|ZIP|ZIP code|Postal code|Postcode|Business postal code|Address postal code|Billing zip|Billing postal code|Post-/Postleitzahl|PLZ (Rechnungsadresse)|Lieferadresse PLZ|Address postcode|ZIP/Postal code of Address"},
	{isCity, table.Words, "Ort|Stadt|Ort geschäftlich|Wohnort|Firmensitz|Sitz|Standort|Rechnungsadresse Ort|Rechnung Ort|City|Town|Business city|Address city|Billing city|Ort (Rechnungsadresse)|Lieferadresse Ort|City/town/village/locality of Address|Wohnhaft in"},
	{isAddress, table.Words, "Adresse|Anschrift|PLZ Ort|PLZ/Ort|PLZ, Ort|PLZ und Ort|Postleitzahl Ort|Postleitzahl und Ort|Postanschrift|Rechnungsadresse|Rechnungsanschrift|Geschäftsadresse|Firmenadresse|Lieferadresse|Lieferanschrift|Address|Business address|Billing address|Mailing address|Address 1 - Formatted|Full address|Organization - Address|Organisation - Adresse|Ganze Adresse|Vollständige Adresse|Full/combined address of Address|Postal address|Wohnadresse"},
	{isCountry, table.Words, "Land|Land/Region|Land/Region geschäftlich|Rechnungsadresse Land|Country|Country/Region|Business country/region|Business country|Address country|Billing country|Staat|LKZ|Länderkennzeichen|Ländercode|Country code|Nation|Country of Address"},
	{isIndustry, table.Words, "Branche|Industry|Gewerbe|Wirtschaftszweig|Sektor|Sector|Organization - Industry|Industrie"},
	{isSize, table.Words, "Mitarbeiter|Mitarbeiterzahl|Anzahl Mitarbeiter|Anzahl der Mitarbeiter|Mitarbeitende|Zahl der Mitarbeiter|Größe|Unternehmensgröße|Betriebsgröße|Beschäftigte|Employees|Number of employees|Company size|Headcount"},
	{isAbout, table.Words, "Unternehmensbeschreibung|Firmenbeschreibung|Über das Unternehmen|Über uns|About us|Company description|Was sie machen"},
	{isVAT, table.Words, "USt-IdNr.|USt-IdNr|USt-ID|USt.-ID|USt-Id-Nr.|Umsatzsteuer-ID|Umsatzsteueridentifikationsnummer|Umsatzsteuer-Identifikationsnummer|UID|UID-Nummer|EU-UStID|VAT|VAT ID|VAT number|VAT Reg No|Tax ID"},
	{isBilling, table.Mail, "Rechnungsmail|Rechnungs-E-Mail|E-Mail Rechnung|E-Mail für Rechnungen|E-Mail Buchhaltung|Rechnung E-Mail|Billing email|Invoice email|Accounts payable email"},
	{isNumber, table.Words, "Kundennummer|Kunden-Nr.|Kundennr.|Kd-Nr.|KdNr|Kd.Nr.|Kunden-ID|KundenID|Debitorennummer|Debitoren-Nr.|Debitorenkonto|Debitornr|Konto|Kontonummer (Debitor)|Mandantennummer|Mitgliedsnummer|Customer number|Customer no.|Customer ID|Client number|Client ID|Account number|Account no.|Contact number"},
	{isNote, table.Words, "Notiz|Notizen|Bemerkung|Bemerkungen|Anmerkung|Anmerkungen|Kommentar|Kommentare|Info|Infos|Hinweis|Hinweise|Beschreibung|Sonstiges|Freitext|Memo|Verlauf|Historie|Gesprächsnotiz|Note|Notes|Comment|Comments|Remark|Remarks|Description|Contact notes|Deal - Notes|Bem.|Bemerk.|Anm.|Anmerk.|Note - Content|Notiz - Inhalt|Content|Inhalt|Notizinhalt|Note body|Notiztext|Call notes|Anrufnotizen|Meeting description|Meeting-Beschreibung|Internal meeting notes|Interne Meeting-Notizen|Email body|E-Mail-Text|Communication body|Kommunikationstext|Activity - Note|Aktivität - Notiz"},
	{isNoteDay, table.Day, "Datum der Notiz|Notizdatum|Datum Notiz|Datum|Date|Note date|Activity - Due date|Aktivität - Fälligkeitsdatum|Due date|Fälligkeitsdatum|Fällig am|Fällig|Activity date|Aktivitätsdatum|Meeting start time|Meeting-Startzeit|Note - Add time|Notiz - Erstellungsdatum|Notiz - Hinzugefügt am|Erledigt am"},
	{isSubject, table.Words, "Activity - Subject|Aktivität - Betreff|Subject|Betreff|Activity subject|Call title|Anruftitel|Meeting name|Meeting-Name|Task title|Aufgabentitel|Email subject|E-Mail-Betreff"},
	{isSort, table.Words, "Activity - Type|Aktivität - Typ|Aktivität - Aktivitätstyp|Activity type|Aktivitätstyp|Aktivitätsart|Task type|Aufgabentyp"},
	{isDone, table.Words, "Activity - Done|Aktivität - Erledigt|Done|Erledigt|Erledigungsstatus|Aktivität - Status|Task status|Aufgabenstatus|Meeting outcome|Meeting-Ergebnis|Completed"},
	{isOf, table.Words, "Activity - Deal|Aktivität - Deal|Note - Deal|Notiz - Deal|Associated Deal|Zugeordneter Deal|Activity - Lead|Note - Lead"},
	{isOwner, table.Words, "Betreuer|Betreuerin|Kundenbetreuer|Zuständig|Zuständigkeit|Zuständiger Mitarbeiter|Zuständiger|Verantwortlich|Verantwortlicher|Bearbeiter|Sachbearbeiter|Vertriebler|Vertriebsmitarbeiter|Vertreter|Außendienst|Verkäufer|Besitzer|Inhaber des Kontakts|Zuständiger Mitarbeiter für Kontakt|Für Kontakt zuständiger Mitarbeiter|Für Unternehmen zuständiger Mitarbeiter|Für Deal zuständiger Mitarbeiter|Interner Ansprechpartner|Unser Ansprechpartner|Ansprechpartner intern|Owner|Contact owner|Company owner|Deal owner|Account owner|Account manager|Lead owner|Record owner|Sales rep|Sales representative|Assigned to|Person - Owner|Deal - Owner|Organization - Owner|Person - Besitzer|Deal - Besitzer|Organisation - Besitzer|Assigned to user|Zugewiesen an|Zugewiesener Nutzer|Zugewiesen an Nutzer|User|Benutzer|Nutzer|Activity assigned to|Aktivität zugewiesen an|Unternehmenseigentümer"},
	{isLastDay, table.Day, "Letzter Kontakt|Letzter Kontakt am|Letzte Aktivität|Datum der letzten Aktivität|Letztes Aktivitätsdatum|Zuletzt kontaktiert|Letztes Gespräch|Letzter Besuch|Letzte Kontaktaufnahme|Kontakt am|Last contact|Last contacted|Last activity|Last activity date|Last touch|Last modified activity|Person - Last activity date|Deal - Last activity date|Letzter Anruf|Date of last contact|Datum des letzten Kontakts|Last touched"},
	{isSince, table.Since, "Kunde seit|Kundin seit|Kunde ab|Customer since|Client since|Became a customer date|Datum des Kundenabschlusses|Erstkauf|First purchase"},
	{isStatus, table.Words, "Status|Kundenstatus|Kontaktstatus|Kundentyp|Kontakttyp|Typ|Art|Adresstyp|Kontaktart|Lifecycle stage|Lifecycle-Phase|Lifecycle|Type|Customer type|Contact type|Relationship|Beziehung|Lead status|Lead-Status|Kunde ja/nein|Ist Kunde|Is customer"},
	{isSource, table.Words, "Quelle|Herkunft|Kontaktquelle|Lead-Quelle|Leadquelle|Kam über|Empfohlen von|Lead source|Source|Original source|Deal - Source|Lead-Kanal|Leadkanal|Source channel|Quellkanal|Aufmerksam geworden durch|Woher"},
	{isLang, table.Words, "Sprache|Korrespondenzsprache|Language|Preferred language"},
	{isYesAd, table.Words, "Newsletter|Newsletter ja/nein|Newsletter-Anmeldung|Mailing|Rundmail|Einwilligung|Einwilligung Werbung|Einwilligung E-Mail|Werbeeinwilligung|DSGVO|DSGVO-Einwilligung|Opt-in|Opt in|Double-Opt-In|DOI|Consent|Marketing consent|Email consent|Marketing status|Person - Marketing status|Marketing-Status|Subscribed|Abonniert|Email marketing|Accepts email marketing|Accepts marketing|Legal basis for processing contact's data|Rechtliche Grundlage für die Verarbeitung von Kontaktdaten"},
	{isMayAd, table.Words, "Werbung erlaubt|Werbung ok|Werbung erwünscht|Darf angeschrieben werden|Darf kontaktiert werden|Kontakt erlaubt|Mailing erlaubt|Post erlaubt|Anruf erlaubt|Contact allowed|May contact|Advertising allowed"},
	{isNoAd, table.Words, "Keine Werbung|Werbesperre|Werbewiderspruch|Widerspruch|Widerspruch Werbung|Kein Newsletter|Kein Mailing|Nicht kontaktieren|Nicht anrufen|Kontaktsperre|Sperrvermerk|Abgemeldet|Opt-out|Opt out|Email opt out|Do not contact|Do not call|Do not email|Do not mail|Unsubscribed|Unsubscribed from all email|Vom Newsletter abgemeldet|Von allen E-Mails abgemeldet|Robinsonliste"},
	{isAdDay, table.Day, "Einwilligung am|Einwilligung vom|Datum der Einwilligung|Einwilligungsdatum|Opt-in Datum|Opt-in am|Newsletter seit|Newsletter-Anmeldung am|Angemeldet am|DSGVO Datum|Consent date|Opt-in date|Opt-in time|Subscribed at|Subscribed on|Confirm time|Date of consent"},
	{isAdHow, table.Words, "Quelle der Einwilligung|Einwilligung über|Einwilligung durch|Einwilligung wie|Art der Einwilligung|Nachweis|Nachweis der Einwilligung|Opt-in Quelle|Opt-in source|Consent source|Consent method|Consent how|Source of consent"},
	{isSole, table.Words, "Privat/Firma|Privat/Gewerbe|Privat oder Firma|P/G|KZ|Kz.|Kennz.|Kennzeichen|Kundenart|Kundengruppe|Privatkunde|B2B/B2C|Customer group"},
	{isDeal, table.Words, "Deal|Deal-Name|Dealname|Deal name|Deal - Title|Deal - Titel|Geschäft|Opportunity|Opportunity name|Verkaufschance|Chance|Projekt|Projektname|Anfrage|Vorhaben|Deal title|Deal-Titel|Deal - Name|Lead - Title|Lead - Titel"},
	{isDealNo, table.Words, "Deal - ID|Deal ID|Deal-ID|Record ID|Datensatz-ID|Deal - Pipedrive-System-ID|Opportunity ID|Angebotsnummer|Angebots-Nr.|Auftragsnummer|Auftrags-Nr."},
	{isAmount, table.Money, "Betrag|Wert|Auftragswert|Dealwert|Deal-Wert|Volumen|Auftragsvolumen|Potenzial|Potential|Umsatzpotenzial|Angebotssumme|Angebotswert|Auftragssumme|Summe|Amount|Value|Deal - Value|Deal - Wert|Deal value|Amount in company currency|Betrag in Unternehmenswährung|Expected revenue|Erwarteter Umsatz|Deal amount"},
	{isPer, table.Words, "Abrechnung|Abrechnungsintervall|Zahlungsweise|Turnus|Rhythmus|Billing period|Billing interval|Interval|Recurring"},
	{isStage, table.Words, "Phase|Deal-Phase|Dealphase|Deal stage|Deal - Stage|Deal - Phase|Stage|Pipeline stage|Pipeline-Phase|Verkaufsphase|Vertriebsphase|Sales stage|Verkaufsstufe|Stufe|Angebotsstatus"},
	{isOutcome, table.Words, "Deal - Status|Deal status|Deal-Status|Geschäftsstatus|Dealstatus"},
	{isClose, table.Day, "Abschlussdatum|Erwarteter Abschluss|Erwartetes Abschlussdatum|Voraussichtlicher Abschluss|Geplanter Abschluss|Entscheidung am|Entscheidung bis|Close date|Closing date|Expected close date|Erwarteter Abschluss am|Voraussichtliches Abschlussdatum|Deal - Expected close date|Deal - Erwartetes Abschlussdatum|Target close date"},
	{isWonDay, table.Day, "Gewonnen am|Verloren am|Deal - Won time|Deal - Lost time|Deal - Gewonnen am|Deal - Verloren am|Deal - Deal closed on|Deal - Geschlossen am|Won time|Won date|Lost time|Lost date|Closed on|Geschlossen am|Abgeschlossen am"},
	{isWhyLost, table.Words, "Grund|Absagegrund|Verlustgrund|Grund für Verlust|Verloren wegen|Lost reason|Closed lost reason|Deal - Lost reason|Deal - Verlustgrund|Grund für verlorenen Abschluss|Closed won reason|Grund für gewonnenen Abschluss"},
	{isMade, table.Day, "Deal - Deal created|Deal - Add time|Deal - Created|Deal - Deal erstellt|Deal - Erstellungsdatum|Deal created|Create date|Erstellungsdatum|Created|Created at|Created on|Erstellt am|Erstellt|Angelegt am|Angelegt|Anlagedatum"},
	{isMoved, table.Day, "Deal - Last stage change|Last stage change|Deal - Letzter Phasenwechsel|Letzter Phasenwechsel|Date entered current stage|Datum des Eintritts in die aktuelle Phase|In dieser Phase seit|Phase seit"},
	{isEnds, table.Day, "Vertragsende|Vertrag bis|Vertragslaufzeit bis|Laufzeit bis|Laufzeitende|Ende der Laufzeit|Läuft bis|Vertrag endet am|Contract end|Contract end date|End of contract|Subscription end|Renewal date|Expires|Expiry date"},
	{isNotice, table.Words, "Kündigungsfrist|Kündigungsfrist in Monaten|Notice period|Cancellation period"},
	{isCurrency, table.Words, "Währung|Currency|Deal - Currency|Deal - Currency of Value|Currency of Value|Deal - Währung|Währung von Wert"},
	{isHomeTel, table.Phone, "Telefon privat|Telefon (privat)|Privattelefon|Home phone|Home phone 2|Telefon privat 2"},
	{isHomeMail, table.Mail, "E-Mail privat|Private E-Mail|Home email|Personal email|Email home"},
	{isHomeSt, table.Words, "Straße privat|Privatadresse Straße|Home street"},
	{isHomeZip, table.Words, "Postleitzahl privat|PLZ privat|Home postal code"},
	{isHomeCity, table.Words, "Ort privat|Home city"},
	{isPrivate, table.Words, "Geburtstag|Geburtsdatum|Birthday|Date of birth|Jahrestag|Anniversary|Hochzeitstag|Partner/in|Ehepartner|Spouse|Kinder|Children|Region privat|Land/Region privat|Home state|Home country/region|Home country|Home address|Privatadresse|Religion|Konfession|Familienstand|Staatsangehörigkeit|Nationalität|Hobby|Hobbys|Hobbies|IBAN|BIC|Bankverbindung|Kontoinhaber|Bank|SEPA|Personalausweis|Sozialversicherungsnummer|Government ID number"},
	{isNothing, table.Words, "Fax|Telefax|Faxnummer|Fax geschäftlich|Fax privat|Business fax|Home fax|Weiteres Fax|Other fax|Fax number|ID|Nr.|Lfd. Nr.|Lfd Nr|Pos|Zeile|UUID|GUID|Person - ID|Organization - ID|Organisation - ID|Contact ID|Lead ID|Associated Company IDs|Associated Contact IDs|Associated Deal IDs|Primary Associated Company ID|Matchcode|Suchbegriff|Suchname|Kurzname|Initialen|Initials|Suffix|Name suffix|Namenssuffix|Nickname|Spitzname|File as|Speichern unter|Photo|Foto|Bild|Image|Phonetic first name|Phonetic middle name|Phonetic last name|Yomi name|Given name yomi|Family name yomi|Additional name yomi|E-mail type|E-mail 2 type|E-mail 3 type|E-Mail-Typ|E-Mail 2: Typ|E-Mail 3: Typ|E-mail display name|E-mail 2 display name|E-mail 3 display name|E-Mail: Angezeigter Name|E-Mail 2: Angezeigter Name|E-Mail 3: Angezeigter Name|Group membership|Labels|Person - Label|Organization - Label|Label|Priority|Priorität|Vertraulichkeit|Sensitivity|Privat|Private|Verzeichnisserver|Directory server|Benutzer 1|Benutzer 2|Benutzer 3|Benutzer 4|User 1|User 2|User 3|User 4|Reisekilometer|Mileage|Abrechnungsinformation|Billing information|Geändert am|Geändert|Last modified|Last modified date|Modified|Updated at|Update time|Änderungsdatum|Deal - Update time|Person - Update time|Region|Bundesland|State|State/Region|Business state|Region geschäftlich|Kanton|Address region|Address state|Address 1 - PO Box|Address 1 - Extended Address|Address 1 - Region|Postfach|Business address PO box|Pipeline|Deal - Pipeline|Deal - Probability|Wahrscheinlichkeit|Deal - Weighted value|Weighted amount|Forecast amount|Deal probability|Deal - Label|Visible to|Sichtbar für|Zeitzone|Time zone|Latitude|Longitude|Create source|Creator|Deal - Creator|Person - Creator|Organization - Creator|Pinned to deal|Pinned to deal?|Pinned to person|Pinned to organization|Lieferantennummer|Lieferanten-Nr.|Kreditorennummer|Anzahl|Closed deals|Open deals|Offene Deals|Gewonnene Deals|Verlorene Deals|Geschlossene Deals|Abgeschlossene Deals|Won deals|Lost deals|Organization - People|Organisation - Personen|Organization created|Person created|Organization - Add time|Person - Add time|Activity - Add time|Activity - Creator|Marked as done time|Next activity date|Datum der nächsten Aktivität|Due time|Fälligkeitszeit|Duration|Dauer|Bundesstaat/Region|Bundesland/Region|Region of Address|State/county of Address|Apartment/suite no of Address|Marketing contact status|Marketingkontaktstatus|Instant messenger|Archive status|Weighted value|Currency of Weighted value"},
}

var (
	wanted  table.Columns
	allKind = map[Is]table.Kind{}
)

// hints say what a longer name speaks of, where the values fit: programs give their fields new names
// more often than they change what is in them.
var hints = []struct {
	is    Is
	words *regexp.Regexp // in the folded name
	fits  func(string) bool
}{
	{isNothing, regexp.MustCompile(`trafficsource|trafficquelle|drilldown|detaillierteinfos|recordsource|datensatzquelle|numberof(?:associated|times|sales|form|page|event|unique|open|child|sessions|email)|anzahlder(?:zugeordneten|verkaufs|formular|seiten|ereignis|konver|offenen|sitzung|email|mal|versuche|vertriebs)|hubspot|meetingstool|pageseen|seiteaufgerufen|lastmodified|letztenaenderung|createdby|updatedby|erstelltvon|aktualisiertvon|sharedteams|sharedusers|geteilte|mergeddeal|mergedcontact|mergedcompany|zusammengefuehrte|ownerassigned|zuweisungan|forecast|prognose|weighted|gewichtet|exchangerate|wechselkurs|probability|wahrscheinlichkeit|daystoclose|tagebiszum|isclosed|istabgeschlossen|dealscore|activitiestodo|totalactivities|doneactivities|emailmessages|aktivitaeten(?:zu|insgesamt|gesamt)|erledigteaktivitaeten|emailnachrichten|sichtbarfuer|visibleto|companycurrency|unternehmenswaehrung|nextactivity|naechstenaktivitaet`), nil},
	{isWhyLost, regexp.MustCompile(`(?:verlust|verloren|lost).*(?:grund|reason)|(?:grund|reason).*(?:verlust|verloren|lost)`), nil},
	{isCurrency, regexp.MustCompile(`waehrung|currency`), nil},
	{isNotice, regexp.MustCompile(`kuendigungsfrist|noticeperiod`), nil},
	{isEnds, regexp.MustCompile(`vertragsende|laufzeitende|contractend|laeuftbis|laufzeitbis|renewaldate`), isDay},
	{isWonDay, regexp.MustCompile(`gewonn|gewinn|wontime|wondate|losttime|lostdate|verloren|verlust|closedon`), isDay},
	{isMoved, regexp.MustCompile(`(?:phase|stage).*(?:wechsel|change|aenderung|seit|since|entered)|(?:letzte|last).*(?:phase|stage)`), isDay},
	{isLastDay, regexp.MustCompile(`(?:letzte|last).*(?:aktivitaet|activity|kontakt|contact)`), isDay},
	{isClose, regexp.MustCompile(`(?:erwartet|voraussichtlich|expected).*(?:abschluss|close)`), isDay},
	{isMade, regexp.MustCompile(`erstell|created|hinzugefuegt|addtime|createdate`), isDay},
	{isNoteDay, regexp.MustCompile(`faellig|duedate`), isDay},
}

func isDay(s string) bool {
	_, ok := table.WritingOf(nil, "de").Day(s)
	return ok
}

func init() {
	for _, c := range columns {
		wanted, allKind[c.is] = append(wanted, table.Column{Field: string(c.is), Names: strings.Split(c.names, "|"), Kind: c.kind}), c.kind
	}
}

// col is one column of a list and what it holds.
type col struct {
	n        int // from 0
	name     string
	is       Is
	how      string // name, look, model or said: how one knows
	examples []string
	filled   int
}

// sheetOf picks the sheet of a workbook where most of what we want is, or the one asked for.
func sheetOf(t table.Table, want string) (best table.Table, all []string) {
	most := -1
	for _, s := range append([]table.Table{t}, t.More...) {
		if s.Name != "" {
			all = append(all, s.Name)
		}
		s = s.Flat(wanted)
		n := min(len(s.Head(wanted).Of), 12)*100000 + min(len(s.Rows), 50000)
		if want != "" && s.Name == want {
			n += 1 << 30
		}
		if n > most {
			most, best = n, s
		}
	}
	best.More = nil
	return best, all
}

// understand says what each column of a table is, without a model.
func understand(t table.Table) (head int, cols []col) {
	h := t.Head(wanted)
	wide := 0
	for _, r := range t.Rows {
		wide = max(wide, len(r))
	}
	cols = make([]col, wide)
	for j, names := 0, t.Titles(h.Row); j < wide; j++ {
		if cols[j].n = j; j < len(names) {
			cols[j].name = strings.Join(strings.Fields(names[j]), " ")
		}
	}
	for is, js := range h.Of {
		for _, j := range js {
			cols[j].is, cols[j].how = Is(is), "name"
			if slices.Contains(h.Seen, is) {
				cols[j].how = "look"
			}
		}
	}
	for j := range cols {
		seen := map[string]bool{}
		for _, r := range t.Rows[h.Row+1:] {
			if j < len(r) && r[j] != "" {
				if cols[j].filled++; len(cols[j].examples) < 40 && !seen[r[j]] {
					seen[r[j]] = true
					cols[j].examples = append(cols[j].examples, r[j])
				}
			}
		}
	}
	settle(cols)
	return h.Row, cols
}

// About is what a file tells of. abouts are in the order one has to read them.
type About string

const (
	aboutFirms  About = "companies"
	aboutPeople About = "people"
	aboutDeals  About = "deals"
	aboutDone   About = "activities"
	aboutNotes  About = "notes"
)

var abouts = []About{aboutFirms, aboutPeople, aboutDeals, aboutDone, aboutNotes}

// jotted says whether a list is nothing but notes, each with whom it is about.
func jotted(cols []col) bool {
	return has(cols, isNote) && !has(cols, isMail, isPhone, isMobile, isStreet, isZip, isCity, isAddress, isWeb, isDeal, isAmount, isStage, isOutcome, isNumber) && has(cols, isFirmName, isContact, isName, isOf) && has(cols, isNoteDay, isMade)
}

func aboutOf(cols []col) About {
	switch {
	case history(cols):
		return aboutDone
	case jotted(cols):
		return aboutNotes
	case has(cols, isDeal, isAmount, isStage, isOutcome):
		return aboutDeals
	case has(cols, isFirst, isLast, isContact) || !has(cols, isFirmName) && has(cols, isMail, isMobile):
		return aboutPeople
	}
	return aboutFirms
}

var prefixed = regexp.MustCompile(`(?i)^(?:deal|person|organi[sz]ation|activity|aktivität|note|notiz|lead) - `)

// fromWhere is the program a list was exported from, by what it writes above its columns.
func fromWhere(t table.Table, head int) string {
	if head < 0 || head >= len(t.Rows) {
		return ""
	}
	n := 0
	for _, v := range t.Rows[head] {
		if n += len(prefixed.FindString(v)); slices.Contains([]string{"Record ID", "Datensatz-ID", "Record ID - Contact", "Record ID - Company"}, strings.TrimSpace(v)) {
			return "HubSpot"
		}
	}
	if n > 20 {
		return "Pipedrive"
	}
	return ""
}

// written is a value nobody has a field for, the way people write it: 2028-07-24 00:00:00 is a day.
func (c col) written(v, lang string) string {
	if c.share(isDay) > 0.8 {
		if d, ok := table.WritingOf(c.examples, lang).Day(v); ok {
			return dayIn(d, lang)
		}
	}
	return v
}

func has(cols []col, is ...Is) bool {
	return slices.ContainsFunc(cols, func(c col) bool { return c.filled > 0 && slices.Contains(is, c.is) })
}

// share is how many of a column's values are of a sort.
func (c col) share(f func(string) bool) float64 {
	n := 0
	for _, v := range c.examples {
		if f(v) {
			n++
		}
	}
	return float64(n) / float64(max(1, len(c.examples)))
}

var (
	vatLike    = regexp.MustCompile(`^(?:DE\s?\d{3}\s?\d{3}\s?\d{3}|ATU\d{8}|CHE-?\d{3}.?\d{3}.?\d{3}.*)$`)
	streetLike = regexp.MustCompile(`(?i)(?:stra(?:ß|ss)e|str\.?|weg|platz|allee|ring|gasse|damm|ufer|chaussee|markt|hof|street|road|avenue)\s*\d+\s*[a-z]?(?:\s*[-–/]\s*\d+\s*[a-z]?)?$`)
	zipLike    = regexp.MustCompile(`^(?:[A-Z]{1,2}-)?\d{4,5}$`)
	mailLook   = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[a-zA-Z]{2,}$`)
	webLook    = regexp.MustCompile(`(?i)^(?:https?://)?(?:[\p{L}\d-]+\.)+\p{L}{2,}/?\S*$`)
	yesLike    = regexp.MustCompile(`(?i)^(?:ja|j|nein|n|yes|y|no|x|true|false|wahr|falsch|0|1)$`)
)

// phoneLook says whether a value is a phone number and no other number: it begins like one.
func phoneLook(s string) bool {
	_, ok := numberOf(s)
	return ok && len(digits.ReplaceAllString(s, "")) > 6 && strings.IndexByte("0+(", s[0]) >= 0
}

// history says whether a list tells what was done with customers, call by call: it names a subject or
// a sort of it and no money. A deal such a row names is what it was about, not another deal.
func history(cols []col) bool {
	return has(cols, isSubject, isSort) && !has(cols, isAmount, isStage, isOutcome, isClose, isWonDay)
}

// settle decides by the values what the names leave open.
func settle(cols []col) {
	for i := range cols {
		c := &cols[i]
		if c.is != "" || c.filled == 0 {
			continue
		}
		for _, h := range hints {
			if h.words.MatchString(table.Fold(c.name)) && (h.fits == nil || c.share(h.fits) > 0.8) {
				c.is, c.how = h.is, "name"
				break
			}
		}
	}
	first, last, past, deals := has(cols, isFirst), has(cols, isLast), history(cols), has(cols, isDeal, isAmount, isStage, isClose)
	for i := range cols {
		c := &cols[i]
		if c.filled == 0 {
			continue
		}
		look := func(is Is) { c.is, c.how = is, "look" }
		switch c.is {
		case "": // no name, or one nobody knows
			many := len(c.examples) >= 40 || len(c.examples)*2 > c.filled
			switch {
			case c.share(mailLook.MatchString) > 0.8 && !many: // the same few over and over: who looks after them
				look(isOwner)
			case c.share(mailLook.MatchString) > 0.8 && !has(cols, isMail):
				look(isMail)
			case c.share(vatLike.MatchString) > 0.8:
				look(isVAT)
			case c.share(phoneLook) > 0.8 && many && !has(cols, isPhone, isMobile):
				look(isPhone)
			case c.share(func(s string) bool { return host(s) != "" && webLook.MatchString(s) }) > 0.8 && !has(cols, isWeb):
				look(isWeb)
			case c.share(zipLike.MatchString) > 0.8 && !has(cols, isZip) && c.name == "":
				look(isZip)
			case c.share(func(s string) bool { return zipTown.MatchString(s) }) > 0.8 && !has(cols, isCity):
				look(isAddress) // the other half of an address, whatever stands above it
			case c.share(streetLike.MatchString) > 0.6 && !has(cols, isStreet):
				look(isStreet)
			case c.share(formed) > 0.3 && !has(cols, isFirmName):
				look(isFirmName)
			case c.share(isHuman) > 0.6 && !has(cols, isContact, isName, isLast):
				look(isContact)
			case c.share(func(s string) bool { return sideOf(s) != "" }) > 0.9 && len(c.examples) > 1 && !has(cols, isSole):
				look(isSole)
			}
		case isFirmName, isStatus: // Kunde: x
			switch {
			case c.share(yesLike.MatchString) > 0.9 && !strings.Contains(strings.ToLower(c.name), "name"):
				look(isStatus)
			case c.is == isStatus && past && c.share(func(s string) bool { return sortOf(s) != "" }) > 0.5:
				look(isSort)
			case c.is == isStatus && past && c.share(func(s string) bool { _, ok := doneOf(s); return ok }) > 0.5:
				look(isDone)
			}
		case isTitle: // Mr, Dr., or what they do
			if c.share(func(s string) bool { return greeted.MatchString(s) }) > 0.5 {
				look(isGreeting)
			} else if c.share(func(s string) bool { return degree.MatchString(s) }) < 0.3 {
				if has(cols, isRole) {
					c.is = isKept
				} else {
					look(isRole)
				}
			}
		case isHouse:
			if !goesOn(cols, i) {
				c.is = isNothing
			}
		case isAddress: // beside a postal code and a town it is the street
			if has(cols, isZip) && !has(cols, isStreet) && c.share(func(s string) bool { _, zip, _, _ := address(s); return zip != "" }) < 0.3 {
				look(isStreet)
			}
		case isNumber: // an account of a program, not of a customer
			if strings.EqualFold(c.name, "Konto") && c.share(func(s string) bool { return len(s) < 10 }) < 0.8 {
				c.is = isPrivate
			}
		case isName:
			switch {
			case first && !last:
				c.is = isLast
			case last || has(cols, isContact):
				if has(cols, isFirmName) && !has(cols, isTitle) && c.share(func(s string) bool { return degree.MatchString(s) }) > 0 {
					c.is = isTitle // their name once more, and only here with its Dr.
				} else if !has(cols, isFirmName) {
					look(isFirmName)
				} // else their name once more, and all there is where the parts are empty
			}
		case isNoteDay:
			if !has(cols, isNote) && !past {
				c.is = isKept
			}
		case isSole:
			if c.share(func(s string) bool { return sideOf(s) != "" }) < 0.5 {
				c.is = isKept
			}
		case isSubject:
			if !past { // of an offer
				c.is = map[bool]Is{true: isKept, false: isDeal}[has(cols, isDeal) || !deals]
			}
		case isSort, isDone, isOf:
			if !past && !(c.is == isOf && has(cols, isNote)) {
				c.is = isNothing
			}
		case isDeal:
			if past {
				c.is = isOf
			}
		case isDealNo, isMade, isMoved:
			if c.is == isMade && !has(cols, isNoteDay) && (past || jotted(cols)) {
				c.is = isNoteDay
			} else if !deals || past {
				c.is = map[bool]Is{true: isKept, false: isNothing}[c.is == isDealNo && strings.Contains(table.Fold(c.name), "nummer")]
			}
		case isEnds, isNotice:
			if !deals {
				c.is = isKept
			}
		case isPer:
			if !has(cols, isAmount) {
				c.is = isKept
			}
		}
	}
	// Status beside a deal is the deal's: won, lost, open.
	if has(cols, isDeal, isAmount, isClose) && !has(cols, isOutcome) {
		for i := range cols {
			if c := &cols[i]; c.is == isStatus && c.share(func(s string) bool { return stageOf(s) != "" }) > 0.6 {
				c.is, c.how = isOutcome, "look"
			}
		}
	}
	// One mail only, and it is called private: then it is theirs.
	if !has(cols, isMail) {
		for i := range cols {
			if cols[i].is == isHomeMail {
				cols[i].is = isMail
			}
		}
	}
}

// goesOn says whether a column of numbers goes on with the street. A bare "Nr" does only right behind
// it, and the running number of a list never does.
func goesOn(cols []col, i int) bool {
	c := cols[i]
	at := slices.IndexFunc(cols, func(x col) bool { return x.is == isStreet && x.filled > 0 })
	if at < 0 || at != i-1 && !strings.HasPrefix(table.Fold(c.name), "ha") && !strings.Contains(table.Fold(c.name), "number") || cols[at].share(func(s string) bool { return strings.ContainsAny(s, "0123456789") }) > 0.5 {
		return false
	}
	up := 0
	for k := 1; k < len(c.examples); k++ {
		if itoa(k+1) == c.examples[k] {
			up++
		}
	}
	return up*2 < len(c.examples) && c.share(func(s string) bool { return len(s) < 9 && s[0] >= '0' && s[0] <= '9' }) >= 0.7
}

// open are the columns nobody understands yet.
func openCols(cols []col) (out []*col) {
	for i := range cols {
		if c := &cols[i]; c.is == "" && c.filled > 0 {
			out = append(out, c)
		}
	}
	return out
}

// reading takes the rows of a table by what its columns are.
func reading(t table.Table, head int, cols []col, lang string) table.List {
	h := table.Head{Row: head, Of: map[string][]int{}}
	want := slices.Clone(wanted)
	order := slices.Clone(cols)
	// The names' own order says which of two is the better one: business before other, 1 before 2.
	rank := map[int]int{}
	for _, js := range t.Head(wanted).Of {
		for k, j := range js {
			rank[j] = k
		}
	}
	slices.SortStableFunc(order, func(a, b col) int { return cmp.Compare(rank[a.n], rank[b.n]) })
	for _, c := range order {
		switch c.is {
		case "", isNothing, isPrivate:
		case isKept:
			f := "keep:" + itoa(c.n)
			want = append(want, table.Column{Field: f, Names: []string{c.name}})
			h.Of[f] = []int{c.n}
		default:
			h.Of[string(c.is)] = append(h.Of[string(c.is)], c.n)
		}
	}
	return t.With(h, want, lang)
}

// stageOf reads how far a deal is from the word a list has for it. Empty: it does not say.
func stageOf(s string) Stage {
	f := table.Fold(s)
	in := func(list string) bool {
		return slices.ContainsFunc(strings.Fields(list), func(w string) bool { return strings.Contains(f, w) })
	}
	switch {
	case f == "":
		return ""
	case in("verloren lost abgesagt absage abgelehnt rejected disqualif unqualif nichtgeworden keininteresse storniert"):
		return Lost
	case in("gewonnen won beauftragt auftragerteilt auftragerhalten closedwon unterschrieben signed abgeschlossen"), f == "auftrag", f == "kunde", f == "customer":
		return Won
	case f == "qualified" || f == "qualifiziert": // the first step in Pipedrive: chosen, and not spoken to yet
		return Found
	case in("decisionmaker entscheidungstraeger entscheider"):
		return Talking
	case in("angebot offer proposal quote vertrag contract verhandl negotiat entscheid decision"):
		return Offer
	case in("termin appointment demo praesent meeting gespraech talking qualif interess kennenlern besuch bedarf discovery kaufbereit"):
		return Talking
	case in("kontakt contact angesprochen angerufen angeschrieben attempt erstanruf"):
		return Contacted
	case f == "open" || f == "offen" || f == "inbearbeitung" || f == "inprogress" || f == "laufend" || f == "aktiv":
		return Talking
	case in("neu new lead idee potenzi target cold kalt backlog eingang"):
		return Found
	}
	return ""
}

// kindOf reads what a company is to us from a list's own word: customer, prospect, supplier or
// former. Empty: it does not say.
func kindOf(s string) string {
	f := table.Fold(s)
	in := func(list string) bool {
		return slices.ContainsFunc(strings.Fields(list), func(w string) bool { return strings.Contains(f, w) })
	}
	switch {
	case in("ehemal former exkunde altkunde inaktiv inactive churned gekuendigt verloren"):
		return "former"
	case in("interess prospect lead potenz potential neukontakt anfrage opportunity subscriber wunschkunde keinkunde nochkein"):
		return "prospect"
	case in("lieferant supplier vendor kreditor dienstleister"):
		return "supplier"
	case in("kunde customer client klient mandant bestands stammk debitor evangelist abnehmer kaeufer"):
		return "customer"
	}
	return ""
}

// sideOf reads whether a customer is a private person or a firm: P and G, privat and gewerblich.
func sideOf(s string) string {
	switch f := table.Fold(s); {
	case slices.Contains(strings.Fields("p pk privat private privatkunde privatkundin privatperson b2c person consumer endkunde"), f):
		return "private"
	case slices.Contains(strings.Fields("g gk f fk firma firmen firmenkunde gewerbe gewerblich gewerbekunde geschaeftskunde geschaeftlich unternehmen b2b company business commercial"), f):
		return "firm"
	}
	return ""
}

// sortOf reads what sort of thing was done with somebody. A mail and a task are only noted: what a mail
// said, and whether it was answered, such a list does not tell.
func sortOf(s string) Kind {
	f := table.Fold(s)
	in := func(list string) bool {
		return slices.ContainsFunc(strings.Fields(list), func(w string) bool { return strings.Contains(f, w) })
	}
	switch {
	case in("mail aufgabe task todo deadline frist notiz note fax nachricht message"):
		return Note
	case in("anruf call telefon phone"):
		return Call
	case in("termin meeting besuch treffen lunch mittagessen appointment demo praesentation visit"):
		return Meeting
	}
	return ""
}

// doneOf reads whether something is done. ok is false when it does not say.
func doneOf(s string) (done, ok bool) {
	switch f := table.Fold(s); f {
	case "done", "erledigt", "completed", "abgeschlossen", "complete", "wahrgenommen", "verbunden", "connected":
		return true, true
	case "todo", "zuerledigen", "nichterledigt", "offen", "open", "notstarted", "nichtbegonnen", "inprogress", "inbearbeitung", "waiting", "wartet", "deferred", "aufgeschoben", "geplant", "scheduled", "planned", "unerledigt":
		return false, true
	}
	return table.YesOrNo(s)
}

// recurs are words for what one pays for again and again.
var recurs = regexp.MustCompile(`(?i)wartung|abo\b|abonnement|vertrag|lizenz|miete|pflege|support|hosting|service|betreuung|flat|leasing|jahres|jährlich|p\.\s?a\.|subscription|licen[cs]e|maintenance|retainer|annual|yearly|\bplan\b|saas`)

func perOf(s string) Per {
	f := table.Fold(s)
	switch {
	case strings.Contains(f, "monat") || strings.Contains(f, "month"):
		return Monthly
	case strings.Contains(f, "jahr") || strings.Contains(f, "jaehr") || strings.Contains(f, "annual") || strings.Contains(f, "year"):
		return Yearly
	}
	return Once
}

// book says whether a list is somebody's address book rather than a list of customers: there family
// and the dentist stand beside them.
func book(name string, cols []col) bool {
	if strings.HasSuffix(strings.ToLower(name), ".vcf") {
		return true
	}
	return slices.ContainsFunc(cols, func(c col) bool {
		return slices.Contains([]string{"E-mail Display Name", "E-Mail: Angezeigter Name", "Phone 1 - Value", "E-mail 1 - Value", "Group Membership", "Telefon geschäftlich", "Business Phone", "Home Phone", "Telefon privat"}, c.name)
	})
}

// objects finds the sentence in a note with which somebody says no to advertising.
var objects = regexp.MustCompile(`(?i)[^.!?;\n]*(?:\bkeine?n?\s+(?:werbung|werbemails?|werbepost|werbeanrufe?|newsletter|mailings?|weiteren? (?:anrufe?|mails?|kontakt))|\bnicht (?:mehr )?(?:anrufen|anschreiben|kontaktieren|melden)|werbe(?:sperre|widerspruch)|widerspricht (?:der )?werbung|do not (?:call|contact|e?-?mail)|no (?:ads|advertising|marketing|newsletter))[^.!?;\n]*[.!?]?`)

// against says whether a value is a no that somebody gave.
func against(s string) bool {
	f := table.Fold(s)
	return slices.ContainsFunc(strings.Fields("abgemeldet unsubscribed widerruf widerspr optout optedout gesperrt keinewerbung abbestellt withdrawn cleaned revoked"), func(w string) bool { return strings.Contains(f, w) })
}

// agrees says whether a value is a yes to advertising.
func agrees(s string) bool {
	if yes, ok := table.YesOrNo(s); ok {
		return yes
	}
	f := table.Fold(s)
	return slices.ContainsFunc(strings.Fields("angemeldet subscribed erteilt granted optin optedin bestaetigt confirmed zugestimmt einwilligung liegtvor aktiv consent abonniert"), func(w string) bool { return strings.Contains(f, w) }) && !against(s) && !strings.HasPrefix(f, "kein") && !strings.HasPrefix(f, "no") && !strings.HasPrefix(f, "nicht") && !strings.HasPrefix(f, "un")
}
