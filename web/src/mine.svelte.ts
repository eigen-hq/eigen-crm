// What every mail card needs to know, read once for the whole page.
import { data } from "@cell/app";
import { api, type Boxes } from "./api";

class Mine {
  boxes = $state.raw<Boxes["mailboxes"]>([]);
  signature = $state("");
}
export const mine = new Mine();

/** In the app's root component. */
export function keepMine() {
  const boxes = data(() => api.listMailboxes(), ["mailbox"]);
  const settings = data(() => api.getSettings(), ["kit_setting"]);
  $effect(() => void (mine.boxes = boxes.value?.mailboxes ?? []));
  $effect(() => void (mine.signature = settings.value?.signature ?? ""));
}
