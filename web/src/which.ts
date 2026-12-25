// Which companies are meant: one filter for the list, a message to them and
// the table. It stands in the page's address, so the way back leads to the
// same ones and an answer of the agent can lead there too.
import type { api } from "./api";

export type Which = Omit<NonNullable<Parameters<typeof api.findCompanies>[0]>, "limit">;

const words = ["text", "only", "stage", "owner", "city", "industry", "lastBefore", "lastAfter"] as const, sums = ["amountFrom", "amountTo"] as const;

export function toQuery(w: Which): string {
  const q = new URLSearchParams();
  for (const k of [...words, ...sums]) if (w[k]) q.set(k, String(w[k]));
  for (const d of w.details ?? []) q.append("details", d.value ? `${d.key}: ${d.value}` : d.key);
  return q.size ? `?${q}` : "";
}

export function fromQuery(q: URLSearchParams): Which {
  const w: Record<string, unknown> = {};
  for (const k of words) if (q.get(k)) w[k] = q.get(k);
  for (const k of sums) if (Number(q.get(k))) w[k] = Number(q.get(k));
  const details = q.getAll("details").map((s) => {
    const [, key, value] = /^(.*?)(?:: ?(.*))?$/.exec(s)!;
    return { key: key!, ...(value ? { value } : {}) };
  });
  return { ...w, ...(details.length ? { details } : {}) };
}

/** The same without one of its conditions, by the field the server names. */
export function without(w: Which, field: string): Which {
  const n = Number(/^details\/(\d+)$/.exec(field)?.[1] ?? 0);
  if (n) return { ...w, details: w.details?.filter((_, i) => i !== n - 1) };
  return { ...w, ...(field === "amount" ? { amountFrom: undefined, amountTo: undefined } : { [field]: undefined }) };
}
/** Whether anything narrows them down. */
export const narrow = (w: Which) => toQuery(w) !== "";
