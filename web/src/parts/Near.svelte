<script lang="ts">
  // Who is close right now: we stand in the middle, and the longer the last
  // contact lies back, the further out a company stands. Bigger means worth
  // more. Whoever has gone quiet has a ring and always a name: they are who
  // the page is about. Those who said no are not among them.
  import { ago, num, t } from "@cell/app";
  import Mark from "@cell/ui/Mark.svelte";
  import { yearly, type Circle, type Company } from "../api";
  /** of: everyone by how long ago the last contact was. With many, only those that matter most stand here, and the arc says how many there are. */
  let { of }: { of: Circle["rings"] } = $props();
  let W = $state(0);
  /** How large the browser's letters are, now and after someone makes them larger: names need the room they take. */
  let ten = $state(0);
  const em = $derived((ten || 10 * parseFloat(getComputedStyle(document.documentElement).fontSize)) / 160);
  const pen = document.createElement("canvas").getContext("2d")!;
  pen.font = `12px ${getComputedStyle(document.body).fontFamily}`;
  /** Half the room a name takes. */
  const half = (name: string) => (Math.min(176, pen.measureText(name).width + 6) * em) / 2;
  /** Where the middle of a name stands: over or under its company, as far as the card's edge lets it. */
  const middle = (left: number, name: string) => Math.min(Math.max(left, half(name) - 12), W + 12 - half(name));
  const small = $derived(W < 620);
  const H = $derived(small ? Math.round(W * 0.66) : Math.min(300, Math.round(W * 0.42)));
  const since = (c: Company) => (c.lastAt ? (Date.now() - new Date(c.lastAt).getTime()) / 864e5 : Infinity);
  const heard = $derived(of.flatMap((r) => r.companies).filter((c) => c.stage !== "lost"));
  /** Nobody spoke with them for a month: what the headline counts. */
  const quiet = (c: Company) => since(c) > 31;
  const rings = $derived.by(() => {
    const all = [
      { days: 7, name: t("diese Woche", "this week") },
      { days: 31, name: t("diesen Monat", "this month") },
      { days: 92, name: t("drei Monate", "three months") },
      { days: Infinity, name: t("länger her", "longer ago") },
    ];
    // An arc nobody stands on only takes room.
    const last = all.findIndex((r) => heard.every((c) => since(c) < r.days));
    return all.slice(0, Math.max(3, last + 1));
  });
  const reach = $derived(small ? W * 0.46 : W * 0.45);
  const rad = (i: number) => {
    const k = 0.42 + (i * 0.58) / (rings.length - 1);
    return { x: reach * k, y: (H - 40) * k };
  };
  /** How far the arcs are apart, so that nobody hides behind somebody of the next one. */
  const gap = $derived(((H - 40) * 0.58) / (rings.length - 1));
  const most = $derived(Math.max(1, ...heard.map(yearly)));
  type Spot = { c: Company; size: number; left: number; top: number; i: number; k: number; /** Its name stands there: below it, or above. */ named: "" | "below" | "above"; /** As much of it as has room. */ name: string };
  const placed = $derived.by(() => {
    const out: Spot[] = [], taken: { l: number; r: number; t: number; b: number }[] = [];
    rings.forEach((ring, i) => {
      const from = i ? rings[i - 1]!.days : -Infinity;
      const here = heard.filter((c) => since(c) >= from && since(c) < ring.days).slice(0, small ? 4 + i : 6 + i * 2);
      const { x, y } = rad(i), n = here.length, wide = Math.PI * (small ? 0.8 : 0.84);
      here.forEach((c, k) => {
        // Spread over the arc, each arc a little turned, so nobody hides behind another.
        const a = Math.PI + (Math.PI - wide) / 2 + (wide * (k + 0.5 + (n > 1 ? (i % 2 ? 0.16 : -0.16) : (i % 2 ? 0.2 : -0.22)))) / n;
        const least = small ? 24 : 30, size = least + Math.sqrt(yearly(c) / most) * Math.max(4, Math.min(small ? 40 : 56, gap * 0.86) - least);
        out.push({ c, size, left: W / 2 + Math.cos(a) * x, top: H - 22 + Math.sin(a) * y, i, k, named: "", name: c.name });
      });
    });
    // A name shows where it has room, first of those who have gone quiet, then of those worth most; the others say it when pointed at.
    for (const s of out) taken.push({ l: s.left - s.size / 2, r: s.left + s.size / 2, t: s.top - s.size / 2, b: s.top + s.size / 2 });
    taken.push({ l: W / 2 - 18, r: W / 2 + 18, t: H - 54, b: H - 18 }); // that is us
    const first = [...out].sort((a, b) => Number(quiet(b.c)) - Number(quiet(a.c)) || yearly(b.c) - yearly(a.c)), still = out.filter((s) => quiet(s.c)).length;
    first.forEach((s, n) => {
      if (small && n >= Math.min(still, 5) + 3) return;
      const h = 18 * em;
      const at = (named: "below" | "above", name: string) => {
        const w = half(name), mid = middle(s.left, name);
        const top = named === "below" ? s.top + s.size / 2 + 5 : s.top - s.size / 2 - 5 - h;
        return { l: mid - w, r: mid + w, t: top, b: top + h };
      };
      // Few have gone quiet: then each of them is called by name, by the beginning of it where the whole has no room.
      const must = quiet(s.c) && still <= 3, parts = s.c.name.split(" ");
      const free = (must ? parts.map((_, n) => parts.slice(0, parts.length - n).join(" ")) : [s.c.name])
        .flatMap((name) => (["below", "above"] as const).map((named) => ({ name, named })))
        .find(({ name, named }) => {
          const box = at(named, name);
          return box.t > -6 && box.b < H - 20 && taken.every((o) => box.r < o.l || box.l > o.r || box.b < o.t || box.t > o.b);
        });
      Object.assign(s, free ?? { named: "" });
      if (s.named) taken.push(at(s.named, s.name));
    });
    return out;
  });
  /** With many, nearly everyone further out has gone quiet: then the arcs say it, and a ring each would only be noise. */
  const marks = $derived(((n) => n > 0 && n < 9)(placed.filter((s) => quiet(s.c)).length));
  /** How many stand on an arc, where not all of them have room. */
  const more = $derived(rings.map((_, i) => ((of[i]?.n ?? 0) > placed.filter((s) => s.i === i).length ? num(of[i]!.n) : "")));
  // The arcs' names, those that have room: the closest and the furthest first, the ones between where they fit.
  const names = $derived.by(() => {
    const last = rings.length - 1, out: { name: string; more: string; x: number; w: number }[] = [];
    for (const i of new Set([0, last, ...rings.keys()])) {
      const name = rings[i]!.name, w = name.length * 6.2 * em + 8, x = Math.min(W / 2 + rad(i).x, W + 14 - w / 2);
      if (out.every((o) => Math.abs(o.x - x) > (o.w + w) / 2)) out.push({ name, more: more[i] ?? "", x, w });
    }
    return out;
  });
</script>

<div class="near play" bind:clientWidth={W} style:height="{H}px">
  <i class="ten" bind:clientWidth={ten}></i>
  <svg width={W} height={H} aria-hidden="true">
    {#each rings as _, i (i)}
      {@const q = rad(i)}
      <path d="M{W / 2 - q.x} {H - 22}A{q.x} {q.y} 0 0 1 {W / 2 + q.x} {H - 22}" style:--o={0.6 - i * 0.13} />
    {/each}
  </svg>
  {#each names as g, i (g.name)}<span class="lb" style:--i={i} style:left="{g.x}px" style:top="{H - 16}px">{g.name}{#if g.more && !small}<br />{g.more}{/if}</span>{/each}
  <span class="us" style:left="{W / 2}px" style:top="{H - 22}px"><Mark size={small ? 22 : 28} /></span>
  {#each placed as { c, size, left, top, i, k, named, name } (c.id)}
    <a href="/companies/{c.id}" class="r{i}" class:won={c.stage === "won"} class:quiet={marks && quiet(c)} style:left="{left}px" style:top="{top}px" style:width="{size}px" style:height="{size}px" style:--i={i * 3 + k} style:font-size="{size * 0.36}px" title="{c.name}, {ago(c.lastAt!)}" aria-label="{c.name}, {ago(c.lastAt!)}">
      <span data-i={[...c.name][0]}></span><small class:named={!!named} class:above={named === "above"} style:--by="{middle(left, name) - left}px">{name}</small>
    </a>
  {/each}
</div>
{#if small && more.some(Boolean)}<p class="key">{t("Von innen nach außen:", "From the inside out:")} {rings.map((g, i) => [g.name, more[i]].filter(Boolean).join(" ")).join(", ")}</p>{/if}
<p class="key">{#if heard.some((c) => c.stage === "won")}<span><i class="won"></i>{t("kauft bei euch", "buys from you")}</span>{/if}{#if marks}<span><i class="quiet"></i>{t("seit über einem Monat still", "quiet for more than a month")}</span>{/if}</p>

<style>
  .near {
    position: relative;
    margin-bottom: calc(1.4rem - 22px); /* two lines under the rings, however large the letters are */
  }
  .ten {
    position: absolute;
    width: 10rem;
    visibility: hidden;
  }
  svg {
    position: absolute;
    inset: 0;
    overflow: visible;
  }
  path {
    fill: none;
    stroke: color-mix(in oklab, var(--g1), var(--g2) 50%);
    stroke-width: 1.5;
    opacity: var(--o);
  }
  .lb {
    position: absolute;
    translate: -50% 0;
    color: var(--mute);
    font-size: var(--t-cap);
    line-height: 1.4;
    text-align: center;
    white-space: nowrap;
  }
  .key {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 4px 18px;
    margin-top: 12px;
    color: var(--t2);
    font-size: var(--t-cap);
    line-height: 1.5;
  }
  .key span {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .key i {
    width: 10px;
    height: 10px;
    border-radius: 50%;
  }
  .key .won {
    background: linear-gradient(135deg, var(--g1), var(--g2));
  }
  .key .quiet {
    box-shadow: inset 0 0 0 2px var(--warn);
  }
  /* Large letters on a phone: the names of the rings stand below each other, each ending at its ring. */
  @media (max-width: 20rem) {
    .near {
      margin-bottom: 3em;
    }
    .lb {
      translate: calc(-100% + 0.6em) calc(var(--i) * 1.3em);
    }
  }
  .us {
    position: absolute;
    translate: -50% -100%;
  }
  a {
    position: absolute;
    display: grid;
    place-items: center;
    translate: -50% -50%;
    border-radius: 50%;
    background: var(--ink);
    color: var(--bg-page);
    font-weight: 600;
    box-shadow: 0 0 0 4px var(--bg-page);
    animation: popin 0.5s var(--ease) calc(var(--i) * 40ms) backwards;
    transition: scale var(--d2) var(--ease);
  }
  a.won {
    background: linear-gradient(135deg, var(--g1), var(--g2));
    color: #fff;
  }
  a.r2,
  a.r3 {
    background: color-mix(in oklch, var(--ink) 22%, var(--bg-page));
    color: var(--ink);
  }
  a.won:is(.r2, .r3) {
    background: color-mix(in oklch, var(--g1) 34%, var(--bg-page));
  }
  a.quiet {
    box-shadow: 0 0 0 2px var(--bg-page), 0 0 0 4px var(--warn);
  }
  a:hover {
    scale: 1.1;
    z-index: 2;
  }
  small {
    position: absolute;
    top: calc(100% + 6px);
    left: calc(50% + var(--by));
    width: max-content;
    max-width: 11rem;
    translate: -50% 0;
    overflow: hidden;
    color: var(--t2);
    font-size: var(--t-cap);
    font-weight: 400;
    line-height: 1.2;
    text-overflow: ellipsis;
    white-space: nowrap;
    opacity: 0;
    transition: opacity var(--d1) var(--ease);
  }
  small.above {
    top: auto;
    bottom: calc(100% + 6px);
  }
  small.named,
  a:is(:hover, :focus-visible) small {
    opacity: 1;
  }
</style>
