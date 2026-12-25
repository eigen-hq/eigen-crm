// The operations of this app and the shapes they answer, both from the
// server's own description (npm run gen).
import { money, num, ops, t, time, type T } from "@cell/app";
import type { IconName } from "@cell/ui/icons";
import type { paths } from "./schema";

export const api = ops<paths>();
type Out<K extends keyof typeof api> = Awaited<ReturnType<(typeof api)[K]>>;

export type Today = Out<"getToday">;
export type Card = Today["cards"][number];
export type Whole = Out<"getCompany">;
export type Company = Whole["company"];
export type Person = Whole["people"][number];
export type Moment = Whole["moments"][number];
export type Fact = Whole["facts"][number];
export type Promised = Whole["promises"][number];
export type Week = Whole["weeks"][number];
export type Deals = Out<"listDeals">;
export type Deal = Deals["deals"][number];
export type Search = Out<"listSearches">["searches"][number];
export type Found = Search["found"][number];
export type Boxes = Out<"listMailboxes">;
export type Settings = Out<"getSettings">;
export type MeetingLink = Out<"getMeetingLink">;
export type Preview = Out<"readContacts">;
export type Shown = Preview["examples"][number];
export type Given = NonNullable<Preview["entries"]>[number];
export type Circle = Out<"getCircle">;
export type Around = Out<"getAround">;
export type Paper = Out<"listPapers">["papers"][number];

/** The way a deal goes. Everything open stands on the first four. */
export const stages: { id: Deal["stage"]; name: T; short: T }[] = [
  { id: "found", name: { de: "Gefunden", en: "Found" }, short: { de: "Gefunden", en: "Found" } },
  { id: "contacted", name: { de: "Angesprochen", en: "Contacted" }, short: { de: "Kontakt", en: "Contacted" } },
  { id: "talking", name: { de: "Im Gespräch", en: "Talking" }, short: { de: "Gespräch", en: "Talking" } },
  { id: "offer", name: { de: "Angebot liegt vor", en: "Offer is out" }, short: { de: "Angebot", en: "Offer" } },
  { id: "won", name: { de: "Gewonnen", en: "Won" }, short: { de: "Gewonnen", en: "Won" } },
  { id: "lost", name: { de: "Nicht geworden", en: "Not this time" }, short: { de: "Verloren", en: "Lost" } },
];
export const stage = (id: string) => stages.find((s) => s.id === id);
export const open = (d: { stage: string }) => d.stage !== "won" && d.stage !== "lost";

/** An amount as somebody types it, 1.188 or 21,50, in whole cents; nothing where it is no number. */
export const cents = (s: string) => {
  const n = Number(s.replace(/[^\d.,]/g, "").replace(/[.,](?=\d{3}(\D|$))/g, "").replace(",", "."));
  return s.trim() && Number.isFinite(n) ? Math.round(n * 100) : undefined;
};

/** What a deal is worth in a year; a one-time amount counts once. */
export const yearly = (d: { amount?: number | null; per?: string }) => (d.amount ?? 0) * (d.per === "month" ? 12 : 1);

export const kinds: Record<Moment["kind"], { icon: IconName; name: T }> = {
  mail: { icon: "mail", name: { de: "Mail", en: "Mail" } },
  meeting: { icon: "team", name: { de: "Termin", en: "Meeting" } },
  call: { icon: "phone", name: { de: "Telefonat", en: "Call" } },
  note: { icon: "write", name: { de: "Notiz", en: "Note" } },
  message: { icon: "chat", name: { de: "Nachricht", en: "Message" } },
  letter: { icon: "book", name: { de: "Brief", en: "Letter" } },
  enquiry: { icon: "globe", name: { de: "Anfrage", en: "Enquiry" } },
};

export const moods: Record<string, T> = {
  good: { de: "Gute Stimmung", en: "In good spirits" },
  fine: { de: "Sachlich", en: "Matter of fact" },
  unsure: { de: "Unsicher", en: "Not sure yet" },
  upset: { de: "Verärgert", en: "Upset" },
};

const words = { de: ["Kein", "Ein", "Zwei", "Drei", "Vier", "Fünf", "Sechs", "Sieben", "Acht", "Neun", "Zehn", "Elf", "Zwölf"], en: ["No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"] };
/** About so much: 84,852 is easier to hold as 85,000. */
export const round = (cents: number) => {
  const step = 10 ** Math.max(2, Math.floor(Math.log10(Math.max(1, cents))) - 1);
  return money(Math.round(cents / step) * step);
};

/** A number at the start of a sentence. */
export const Num = (n: number) => t(words.de[n] ?? String(n), words.en[n] ?? String(n));
export const some = (n: number, one: string, many: string) => `${num(n)} ${n === 1 ? one : many}`;

/** A meeting told with its day alone: it has no hour yet. */
export const dayOnly = (m: { at: string; endAt?: string }) => !m.endAt && m.at.endsWith("T00:00:00.000Z");
/** When it begins, in a word; and whether that is still to come. */
export const hour = (m: { at: string; endAt?: string }) => (dayOnly(m) ? t("Zeit offen", "time open") : time(m.at));
export const toCome = (m: { at: string; endAt?: string }) => Date.parse(m.at) + (dayOnly(m) ? 864e5 : 0) > Date.now();

export type Meeting = Out<"getMeeting">;
export type DayOf = Out<"getDay">;
export type Learnt = Out<"getUnderstood">["understood"][number];
export type Outlook = Out<"getOutlook">;
export type Team = Out<"getTeam">;
export type Mate = Team["people"][number];

/** One message to many customers. */
export type Many = Out<"listMany">["many"][number];
export type ManyWhole = Out<"getMany">;
export type Getter = ManyWhole["to"][number];
