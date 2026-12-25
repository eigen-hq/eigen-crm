// What a column of a list can hold, in the words people have for it.
import type { T } from "@cell/app";
import type { Preview } from "./api";

type Is = Preview["files"][number]["columns"][number]["is"];
export const kinds: { name: T; of: [Is, T][] }[] = [
  {
    name: { de: "Firma", en: "Company" },
    of: [
      ["company", { de: "Name der Firma", en: "Name of the company" }],
      ["companyPhone", { de: "Telefon der Zentrale", en: "Phone at the front desk" }],
      ["website", { de: "Webseite", en: "Website" }],
      ["industry", { de: "Branche", en: "Industry" }],
      ["size", { de: "Wie viele dort arbeiten", en: "How many work there" }],
      ["about", { de: "Was sie machen", en: "What they do" }],
      ["number", { de: "Kundennummer", en: "Customer number" }],
      ["privateOrFirm", { de: "Privat oder Firma", en: "Private or company" }],
      ["status", { de: "Kunde, Interessent oder Lieferant", en: "Customer, prospect or supplier" }],
      ["since", { de: "Kunde seit", en: "Customer since" }],
      ["owner", { de: "Wer sich bei uns kümmert", en: "Who looks after them here" }],
      ["source", { de: "Wie sie zu uns kamen", en: "How they found us" }],
      ["vat", { de: "USt-IdNr.", en: "VAT ID" }],
      ["billingMail", { de: "Mail für Rechnungen", en: "Email for invoices" }],
    ],
  },
  {
    name: { de: "Mensch", en: "Person" },
    of: [
      ["contact", { de: "Ansprechpartner", en: "Contact person" }],
      ["name", { de: "Name", en: "Name" }],
      ["first", { de: "Vorname", en: "First name" }],
      ["middle", { de: "Weiterer Vorname", en: "Middle name" }],
      ["last", { de: "Nachname", en: "Last name" }],
      ["salutation", { de: "Anrede", en: "Salutation" }],
      ["title", { de: "Titel", en: "Title" }],
      ["role", { de: "Aufgabe", en: "Role" }],
      ["department", { de: "Abteilung", en: "Department" }],
      ["mail", { de: "Mail", en: "Email" }],
      ["phone", { de: "Telefon", en: "Phone" }],
      ["mobile", { de: "Mobil", en: "Mobile" }],
      ["language", { de: "Sprache", en: "Language" }],
      ["homePhone", { de: "Telefon privat", en: "Phone at home" }],
      ["homeMail", { de: "Mail privat", en: "Private email" }],
    ],
  },
  {
    name: { de: "Adresse", en: "Address" },
    of: [
      ["address", { de: "Ganze Adresse", en: "Full address" }],
      ["street", { de: "Straße", en: "Street" }],
      ["house", { de: "Hausnummer", en: "House number" }],
      ["zip", { de: "Postleitzahl", en: "Postal code" }],
      ["city", { de: "Ort", en: "Town" }],
      ["country", { de: "Land", en: "Country" }],
      ["homeStreet", { de: "Straße privat", en: "Street at home" }],
      ["homeZip", { de: "Postleitzahl privat", en: "Postal code at home" }],
      ["homeCity", { de: "Ort privat", en: "Town at home" }],
    ],
  },
  {
    name: { de: "Was war", en: "What happened" },
    of: [
      ["note", { de: "Notiz", en: "Note" }],
      ["noteDay", { de: "Tag der Notiz", en: "Day of the note" }],
      ["lastContact", { de: "Letzter Kontakt", en: "Last contact" }],
      ["subject", { de: "Aktivität: worum es ging", en: "Activity: what it was about" }],
      ["activity", { de: "Aktivität: Anruf, Termin oder Aufgabe", en: "Activity: call, meeting or task" }],
      ["done", { de: "Aktivität: erledigt oder offen", en: "Activity: done or open" }],
      ["aboutDeal", { de: "Zu welchem Geschäft es gehört", en: "Which deal it belongs to" }],
    ],
  },
  {
    name: { de: "Geschäft", en: "Deal" },
    of: [
      ["deal", { de: "Worum es geht", en: "What it is about" }],
      ["amount", { de: "Betrag", en: "Amount" }],
      ["per", { de: "Einmalig, monatlich oder jährlich", en: "Once, monthly or yearly" }],
      ["stage", { de: "Wie weit es ist", en: "How far it has got" }],
      ["outcome", { de: "Gewonnen oder verloren", en: "Won or lost" }],
      ["closeOn", { de: "Wann sie entscheiden", en: "When they decide" }],
      ["wonOn", { de: "Wann es entschieden wurde", en: "When it was decided" }],
      ["whyLost", { de: "Warum es nichts wurde", en: "Why it came to nothing" }],
      ["createdOn", { de: "Wann es begann", en: "When it began" }],
      ["stageSince", { de: "Seit wann es so weit ist", en: "Since when it is that far" }],
      ["runsUntil", { de: "Bis wann der Vertrag läuft", en: "Until when the contract runs" }],
      ["notice", { de: "Kündigungsfrist", en: "Notice period" }],
      ["dealNumber", { de: "Nummer im alten CRM", en: "Number in the old CRM" }],
      ["currency", { de: "Währung", en: "Currency" }],
    ],
  },
  {
    name: { de: "Werbung", en: "Advertising" },
    of: [
      ["objection", { de: "Möchte keine Werbung", en: "Wants no advertising" }],
      ["mayAd", { de: "Werbung erlaubt, ja oder nein", en: "Advertising allowed, yes or no" }],
      ["consent", { de: "Einwilligung oder Newsletter", en: "Consent or newsletter" }],
      ["consentDay", { de: "Wann sie eingewilligt haben", en: "When they agreed" }],
      ["consentHow", { de: "Wie sie eingewilligt haben", en: "How they agreed" }],
    ],
  },
];
export const rest: [Is, T][] = [
  ["keep", { de: "Merken, unter dem Namen der Spalte", en: "Keep, under the column's name" }],
  ["nothing", { de: "Weglassen", en: "Leave out" }],
];
export const word = (is: Is): T => (is === "private" ? { de: "Privat, bleibt draußen", en: "Private, stays out" } : [...kinds.flatMap((k) => k.of), ...rest].find((x) => x[0] === is)?.[1] ?? rest[0]![1]);
