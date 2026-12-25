// What comes of a list, in the words people have for it: the page of the list, its card and what it says
// afterwards count the same things the same way.
import { list, t, type T } from "@cell/app";
import type { IconName } from "@cell/ui/icons";
import { some, type Preview } from "./api";

type About = NonNullable<Preview["files"][number]["about"]>;
/** What a file of an export tells of, in the order they are read. */
export const abouts: Record<About, { icon: IconName; name: T; more: T }> = {
  companies: { icon: "home", name: { de: "Firmen", en: "Companies" }, more: { de: "Firmen", en: "companies" } },
  people: { icon: "user", name: { de: "Menschen", en: "People" }, more: { de: "Personen", en: "people" } },
  deals: { icon: "card", name: { de: "Geschäfte", en: "Deals" }, more: { de: "Deals", en: "deals" } },
  activities: { icon: "calendar", name: { de: "Aktivitäten", en: "Activities" }, more: { de: "Aktivitäten", en: "activities" } },
  notes: { icon: "write", name: { de: "Notizen", en: "Notes" }, more: { de: "Notizen", en: "notes" } },
};

type Counts = Pick<Preview, "companies" | "alone" | "people" | "deals" | "notes" | "past" | "todo">;
const said = (xs: (string | 0 | false)[]) => xs.filter((x): x is string => !!x);
const staff = (v: Counts) => v.people - v.alone;
/** The new customers. A person without a company is one of their own, and is counted as that. */
export const who = (v: Counts, customers = true) =>
  said([
    v.companies > v.alone && some(v.companies - v.alone, t("Firma", "company"), t("Firmen", "companies")),
    v.alone && (customers ? some(v.alone, t("Privatkunde", "private customer"), t("Privatkunden", "private customers")) : some(v.alone, t("Mensch ohne Firma", "person without a company"), t("Menschen ohne Firma", "people without a company"))),
  ]);
/** What comes with them. to: after "mit". */
export const along = (v: Counts, to = false) =>
  said([
    staff(v) > 0 && some(staff(v), t("Ansprechpartner", "contact"), t(to ? "Ansprechpartnern" : "Ansprechpartner", "contacts")),
    v.deals && some(v.deals, t("Geschäft", "deal"), t(to ? "Geschäften" : "Geschäfte", "deals")),
    v.notes && some(v.notes, t("Notiz", "note"), t("Notizen", "notes")),
    v.past && some(v.past, t("Aktivität", "activity"), t("Aktivitäten", "activities")),
    v.todo && some(v.todo, t(to ? "offenen Aufgabe" : "offene Aufgabe", "open task"), t(to ? "offenen Aufgaben" : "offene Aufgaben", "open tasks")),
  ]);
/** "8 Firmen kommen dazu", with the verb that fits. */
export const come = (xs: string[]) => {
  const one = xs.length === 1 && xs[0]!.startsWith("1 ");
  return t(`${list(xs)} ${one ? "kommt" : "kommen"} dazu.`, `${list(xs)} ${one ? "is" : "are"} new.`);
};

