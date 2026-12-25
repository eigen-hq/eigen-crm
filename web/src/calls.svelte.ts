// A call goes out through the phone, and the page does not hear how it went.
// So it keeps in mind whom one just called and asks afterwards, also when
// the phone closed the page meanwhile.
export type Dialed = { companyId: number; company: string; who: string; phone: string; at: number };
const KEY = "crm.dialed";
const stale = 4 * 3_600_000;

function kept(): Dialed | undefined {
  try {
    const d = JSON.parse(localStorage.getItem(KEY) ?? "null") as Dialed | null;
    return d && Date.now() - d.at < stale ? d : undefined;
  } catch {
    return undefined;
  }
}
class Calls {
  now = $state.raw<Dialed | undefined>(kept());
  #keep(d?: Dialed) {
    this.now = d;
    try {
      if (d) localStorage.setItem(KEY, JSON.stringify(d));
      else localStorage.removeItem(KEY);
    } catch {
      // A browser that keeps nothing asks as long as the page is open.
    }
  }
  dial = (d: Omit<Dialed, "at">) => this.#keep({ ...d, at: Date.now() });
  over = () => this.#keep();
}
export const calls = new Calls();
/** What a phone dials: the digits, and the plus in front. */
export const tel = (phone: string) => `tel:${phone.replace(/\(0\)/, "").replace(/(?!^\+)[^\d]/g, "")}`;
