/** Svelte action: what just went wrong comes into sight and has the keyboard, wherever the button for it was. */
export function shown(el: HTMLElement) {
  el.scrollIntoView({ block: "nearest" });
  el.focus({ preventScroll: true });
}
