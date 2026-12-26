// What the company's other apps say of a customer comes a second or two after the page. Its place is
// there from the start and stays as high as it is, so nothing slides away under somebody's finger.
import { here } from "@cell/app";
import type { Around } from "./api";

const KEY = "crm.asks";
const last = () => {
  try {
    return localStorage.getItem(KEY) ?? undefined;
  } catch {
    return undefined; // the browser keeps nothing here
  }
};

/** What there is an app for: invoice, request. Until the first answer it is as it was last time on this device. */
export function asked(v: Around | undefined): string[] {
  if (v && (v.asks.length || !v.missed)) return v.asks;
  const was = last();
  return was === undefined ? (here.me?.tools || here.me?.demo ? ["invoice", "request"] : []) : was.split(" ").filter(Boolean);
}

/** Notes it for next time. An app that is silent just now is still there. */
export function note(v: Around | undefined) {
  if (!v || (v.missed && !v.asks.length)) return;
  try {
    localStorage.setItem(KEY, v.asks.join(" "));
  } catch {
    // then the guess stands in next time too
  }
}
