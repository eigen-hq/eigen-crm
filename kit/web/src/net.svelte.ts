// Whether the server can be reached. Every answer says yes and every call
// that gets none says no: what the browser knows of the network is only a hint.
export const net = $state({ away: false });

const back = new Set<() => void>();
/** Called each time the server is there again. */
export const onBack = (f: () => void) => void back.add(f);

let next: ReturnType<typeof setTimeout> | undefined;
export function reached() {
  if (!net.away) return;
  net.away = false;
  clearTimeout(next);
  back.forEach((f) => f());
}
export function lost() {
  if (net.away) return;
  net.away = true;
  next = setTimeout(look, 5000);
}
async function look() {
  clearTimeout(next);
  const there = await fetch("/healthz", { cache: "no-store", signal: AbortSignal.timeout(5000) }).then((r) => r.ok, () => false);
  if (there) return reached();
  lost();
  clearTimeout(next);
  next = setTimeout(look, document.hidden ? 60_000 : 5000);
}
addEventListener("online", look);
addEventListener("offline", look);
document.addEventListener("visibilitychange", () => net.away && !document.hidden && void look());
