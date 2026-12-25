// When somebody can be booked, in words: Dienstag und Donnerstag 13 bis 17 Uhr.
import { list, t } from "@cell/app";
import type { MeetingLink } from "../api";

export type Stretch = NonNullable<MeetingLink["days"]>[number];
const weekday = (o: "long" | "short") => (d: number) => new Intl.DateTimeFormat(t("de-DE", "en-GB"), { weekday: o, timeZone: "UTC" }).format(new Date(Date.UTC(2024, 0, d))); // the 1st was a Monday
export const long = weekday("long"), brief = weekday("short");
export const clock = (s: string) => s.replace(/^0/, "").replace(/:00$/, "");

export function inWords(days: Stretch[]): string {
  const of = new Map<number, string[]>();
  for (const s of [...days].sort((a, b) => a.day - b.day || a.from.localeCompare(b.from))) of.set(s.day, [...(of.get(s.day) ?? []), t(`${clock(s.from)} bis ${clock(s.to)}`, `${clock(s.from)} to ${clock(s.to)}`)]);
  const same = new Map<string, number[]>();
  for (const [d, l] of of) same.set(list(l), [...(same.get(list(l)) ?? []), d]);
  const names = (l: number[]) => (l.length > 2 && l.at(-1)! - l[0]! === l.length - 1 ? t(`${long(l[0]!)} bis ${long(l.at(-1)!)}`, `${long(l[0]!)} to ${long(l.at(-1)!)}`) : list(l.map(long)));
  return [...same].map(([h, l]) => t(`${names(l)} ${h} Uhr`, `${names(l)} ${h}`)).join(", ");
}
