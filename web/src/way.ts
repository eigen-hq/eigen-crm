/** Where the way to an address opens: each phone has its own map, a desk gets the free one. */
export function way(address: string): string {
  const q = encodeURIComponent(address), on = navigator.userAgent;
  return /iPhone|iPad|Macintosh/.test(on) ? `https://maps.apple.com/?daddr=${q}` : /Android/.test(on) ? `geo:0,0?q=${q}` : `https://www.openstreetmap.org/search?query=${q}`;
}
