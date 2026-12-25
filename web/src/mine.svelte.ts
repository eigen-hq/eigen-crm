// What every mail card needs to know, read once for the whole page.
import { data, here } from "@cell/app";
import { api, type Boxes } from "./api";

class Mine {
  /** Nobody is in here yet, so what one can say to the line is something else (ideas.ts). */
  empty = $state(false);
  boxes = $state.raw<Boxes["mailboxes"]>([]);
  /** Only then does an empty list say that there is none. */
  known = $state(false);
  signature = $state("");
  /** The closing line the signature begins with. */
  bye = $state("");
  /** What stands below a mail: a closing line of its own takes the place of the usual one. */
  below = (bye?: string) => (bye ? `${bye}\n${this.signature.slice(this.bye.length).replace(/^[,!.\s]+/, "")}`.trim() : this.signature);
  /** Somebody wants to send and has no mailbox: what to do once there is one (parts/Connect.svelte). */
  wants = $state.raw<() => void>();
}
export const mine = new Mine();

/** In the app's root component. */
export function keepMine() {
  const boxes = data(() => api.listMailboxes(), ["mailbox"]);
  const settings = data(() => api.getSettings(), ["kit_setting"]);
  // A colleague's own mailbox is not mine to write from; my own comes before the shared ones.
  $effect(() => {
    const me = here.me?.person.sub, own = (b: Boxes["mailboxes"][number]) => b.kind !== "shared" && b.sub === me;
    mine.boxes = (boxes.value?.mailboxes ?? []).filter((b) => b.kind === "shared" || b.sub === me).sort((a, b) => Number(own(b)) - Number(own(a)));
    mine.known = !!boxes.value;
  });
  $effect(() => {
    mine.signature = settings.value?.signature ?? "";
    mine.bye = settings.value?.bye ?? "";
  });
}
