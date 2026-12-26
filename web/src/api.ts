// The operations of this app and the shapes they answer, both from the
// server's own description (npm run gen).
import { here, money, num, ops, t, time, type Asked, type T } from "@cell/app";
import type { IconName } from "@cell/ui/icons";
import type { paths } from "./schema";

export const api = ops<paths>();
type Out<K extends keyof typeof api> = Awaited<ReturnType<(typeof api)[K]>>;

export type Today = Out<"getToday">;
export type Card = Today["cards"][number];
export type Put = Out<"listProposals">["proposals"][number];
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

/** The way a deal goes. Everything open stands on the first four. A company with a won one is a customer: see standing. */
export const stages: { id: Deal["stage"]; name: T; short: T }[] = [
  { id: "found", name: { de: "Gefunden", en: "Found" }, short: { de: "Gefunden", en: "Found" } },
  { id: "contacted", name: { de: "Angesprochen", en: "Contacted" }, short: { de: "Kontakt", en: "Contacted" } },
  { id: "talking", name: { de: "Im Gespräch", en: "Talking" }, short: { de: "Gespräch", en: "Talking" } },
  { id: "offer", name: { de: "Angebot liegt vor", en: "Offer is out" }, short: { de: "Angebot", en: "Offer" } },
  { id: "won", name: { de: "Gewonnen", en: "Won" }, short: { de: "Gewonnen", en: "Won" } },
  { id: "lost", name: { de: "Abgesagt", en: "Lost" }, short: { de: "Abgesagt", en: "Lost" } },
];
export const stage = (id: string) => stages.find((s) => s.id === id);
/** What a company is to us, by its deal: whoever said yes is a customer. */
export const standing = (s: string): T => (s === "won" ? { de: "Kunde", en: "Customer" } : stage(s)!.short);
export const open = (d: { stage: string }) => d.stage !== "won" && d.stage !== "lost";

/** An amount as somebody types it, 1.188 or 21,50, in whole cents; nothing where it is no number. */
export const cents = (s: string) => {
  const n = Number(s.replace(/[^\d.,]/g, "").replace(/[.,](?=\d{3}(\D|$))/g, "").replace(",", "."));
  return s.trim() && Number.isFinite(n) ? Math.round(n * 100) : undefined;
};

/** The other way round, as it stands in a field. */
export const amount = (n?: number | null) => (n ? new Intl.NumberFormat(t("de-DE", "en-GB"), { minimumFractionDigits: n % 100 ? 2 : 0 }).format(n / 100) : "");
/** Reads a sentence into one of our forms (forms.go); about is what is changed in it. */
export const reads = (form: string, about = "") => (x: Asked) => api.readForm({ form, about, ...x });

/** How big a deal is, to draw it or put it in order: a year of it, or what it brings one time. Never to add up. */
export const yearly = (d: { amount?: number | null; per?: string }) => (d.amount ?? 0) * (d.per === "month" ? 12 : 1);

type Priced = { amount?: number | null; per?: string };
/** What comes every year and what comes once are two numbers, never one sum. */
export const worth = (d: Priced) => (d.per === "once" ? { year: 0, once: d.amount ?? 0 } : { year: yearly(d), once: 0 });
export const total = (ds: Priced[]) => ds.map(worth).reduce((a, b) => ({ year: a.year + b.year, once: a.once + b.once }), { year: 0, once: 0 });
/** A month by its name: 2026-12. */
export const monthName = (m: string, long = true) => new Intl.DateTimeFormat(t("de-DE", "en-GB"), { month: long ? "long" : "short", timeZone: "UTC" }).format(new Date(`${m}-15T12:00:00Z`)).replace(".", "");
/** From the careful number to the hopeful one. */
export const span = (r: { low: number; high: number }) => (r.low === r.high ? round(r.high) : r.low ? t(`${round(r.low)} bis ${round(r.high)}`, `${round(r.low)} to ${round(r.high)}`) : t(`bis zu ${round(r.high)}`, `up to ${round(r.high)}`));

export const kinds: Record<Moment["kind"], { icon: IconName; name: T }> = {
  mail: { icon: "mail", name: { de: "Mail", en: "Email" } },
  meeting: { icon: "team", name: { de: "Termin", en: "Meeting" } },
  call: { icon: "phone", name: { de: "Telefonat", en: "Call" } },
  note: { icon: "write", name: { de: "Notiz", en: "Note" } },
  message: { icon: "chat", name: { de: "Nachricht", en: "Message" } },
  letter: { icon: "book", name: { de: "Brief", en: "Letter" } },
  enquiry: { icon: "globe", name: { de: "Anfrage", en: "Enquiry" } },
};

export const moods: Record<string, T> = {
  good: { de: "Gute Stimmung", en: "In good spirits" },
  fine: { de: "Sachlich", en: "Neutral" },
  unsure: { de: "Unsicher", en: "Not sure yet" },
  upset: { de: "Verärgert", en: "Upset" },
};

const words = { de: ["Kein", "Ein", "Zwei", "Drei", "Vier", "Fünf", "Sechs", "Sieben", "Acht", "Neun", "Zehn", "Elf", "Zwölf"], en: ["No", "One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven", "Twelve"] };
/** About so much: 84,852 is easier to hold as 85,000. For what is expected; what is agreed or has come stands as it is. */
export const round = (cents: number) => {
  const step = 10 ** Math.max(2, Math.floor(Math.log10(Math.max(1, cents))) - 1);
  return money(Math.round(cents / step) * step);
};

/** Whether I may take a customer from whoever looks after them, or delete them for good (rights.go says the same). */
export const mayTake = (owner?: string) => !owner || !!here.me?.person.admin || owner === here.me?.person.sub;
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

export type Goal = NonNullable<Outlook["goal"]>;
/** A goal's parts, all rounded to the same step: won, likely and missing add up to it for whoever checks. */
export const toward = (g: Goal) => {
  const step = g.amount < 1_000_000 ? 100 : 10_000, near = (c: number) => Math.round(c / step) * step;
  const won = near(g.won), likely = near(g.coming.likely);
  return { won, likely, missing: g.missing ? Math.max(0, g.amount - won - likely) : 0 };
};
/** The last month of a quarter: 2027-Q1 ends with 2027-03. */
export const lastMonth = (quarter: string) => `${quarter.slice(0, 4)}-${String(Number(quarter.slice(6)) * 3).padStart(2, "0")}`;
/** The quarter that runs, or one after it. */
export const quarterOf = (add = 0) => {
  const now = new Date(), n = now.getFullYear() * 4 + Math.floor(now.getMonth() / 3) + add;
  return `${Math.floor(n / 4)}-Q${(n % 4) + 1}`;
};
