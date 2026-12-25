// A call goes out through the phone, and the page does not hear how it went.
// So it keeps in mind whom one just called and asks afterwards, also when
// the phone closed the page meanwhile, with what was already told about it.
import { draft } from "@cell/app";
import type { Tape } from "@cell/app/voice";
import { MediaQuery } from "svelte/reactivity";

export type Dialed = { companyId: number; company: string; who: string; phone: string; at: number; reached?: boolean; said?: string; tapes?: Tape[]; /** The prepared step it settles. */ card?: number };
const KEY = "call", stale = 4 * 3_600_000;
/** Where the thumb does it: one calls right from here. */
export const small = new MediaQuery("(max-width: 720px)");

class Calls {
  now = $state.raw<Dialed>();
  #keep = (d?: Dialed) => draft.set(KEY, (this.now = d));
  /** Once it is known who is here. */
  wake() {
    const d = draft.get<Dialed>(KEY);
    if (d && Date.now() - d.at < stale) this.now = d;
  }
  dial = (d: Omit<Dialed, "at">) => this.#keep({ ...d, at: Date.now() });
  tell = (x: Pick<Dialed, "reached" | "said" | "tapes">) => this.now && this.#keep({ ...this.now, ...x });
  over = () => this.#keep();
  back = (d: Dialed) => this.#keep(d);
}
export const calls = new Calls();
/** What a phone dials: the digits, and the plus in front. */
export const tel = (phone: string) => `tel:${phone.replace(/\(0\)/, "").replace(/(?!^\+)[^\d]/g, "")}`;
