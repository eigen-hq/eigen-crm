<script lang="ts">
  // What is open as a stream of light: it runs from the first contact to the
  // yes, as wide at each stage as the money that stands there. Each deal
  // floats where it stands, as big as it is worth. Bright means fresh
  // contact, dim means it cools.
  import { daysTo, money, say, t } from "@cell/app";
  import { round, stages, yearly, type Deal } from "../api";
  let { deals }: { deals: Deal[] } = $props();

  let W = $state(0);
  const H = $derived(W < 560 ? 250 : 320), MID = $derived(H / 2 + 16);
  const four = stages.slice(0, 4);
  const col = $derived(W / 4);
  const sums = $derived(four.map((s) => deals.filter((d) => d.stage === s.id).reduce((n, d) => n + yearly(d), 0)));
  const top = $derived(Math.max(1, ...sums));
  const biggest = $derived(Math.max(1, ...deals.map(yearly)));
  const R = $derived(Math.min(58, col * 0.32));
  const r = (d: Deal) => Math.max(W < 560 ? 13 : 17, Math.sqrt(yearly(d) / biggest) * R);

  // Each stage's circles, the biggest in the middle, the others around it as close as they fit.
  const placed = $derived.by(() => {
    if (!W) return [];
    return four.flatMap((s, i) => {
      const done: { d: Deal; x: number; y: number; r: number }[] = [], cx = col * (i + 0.5);
      for (const d of deals.filter((d) => d.stage === s.id).sort((a, b) => yearly(b) - yearly(a))) {
        const me = r(d);
        for (let k = 0; k < 900; k++) {
          const a = k * 2.399963 + i, far = Math.sqrt(k) * 5.2, x = cx + Math.cos(a) * far, y = MID + Math.sin(a) * far * 0.9;
          if (x - me < col * i + 4 || x + me > col * (i + 1) - 4 || y - me < 52 || y + me > H - 4) continue;
          if (done.every((o) => Math.hypot(o.x - x, o.y - y) >= o.r + me + 6)) {
            done.push({ d, x, y, r: me });
            break;
          }
        }
      }
      // The group stands in the middle of its stage, whatever shape it took.
      const l = Math.min(...done.map((o) => o.x - o.r)), rr = Math.max(...done.map((o) => o.x + o.r)), tp = Math.min(...done.map((o) => o.y - o.r)), bt = Math.max(...done.map((o) => o.y + o.r));
      return done.map((o) => ({ ...o, x: o.x + cx - (l + rr) / 2, y: o.y + MID - (tp + bt) / 2 }));
    });
  });
  // The stream's edge: smooth through the width at each stage.
  const wide = (n: number) => 10 + (n / top) * (H * 0.3);
  const path = $derived.by(() => {
    if (!W) return "";
    const pts = [{ x: 0, w: wide(sums[0]!) * 0.7 }, ...sums.map((n, i) => ({ x: col * (i + 0.5), w: wide(n) })), { x: W, w: wide(sums[3]!) * 0.8 }];
    const edge = (p: typeof pts, sign: number) => p.slice(1).map((b, i) => { const a = p[i]!, m = (a.x + b.x) / 2; return `C${m} ${MID + sign * a.w} ${m} ${MID + sign * b.w} ${b.x} ${MID + sign * b.w}`; }).join("");
    const back = pts.toReversed();
    return `M0 ${MID - pts[0]!.w}${edge(pts, -1)}L${W} ${MID + back[0]!.w}${edge(back, 1)}Z`;
  });
  const letters = (n: string) => [...n][0]?.toUpperCase() ?? "";
</script>

<div class="flow play" bind:clientWidth={W} style:height="{H}px">
  <svg width={W} height={H} aria-hidden="true">
    <defs>
      <linearGradient id="stream"><stop offset="0" stop-color="var(--g1)" stop-opacity="0" /><stop offset="0.12" stop-color="var(--g1)" stop-opacity="0.2" /><stop offset="0.5" stop-color="var(--g1)" stop-opacity="0.34" /><stop offset="0.88" stop-color="var(--g2)" stop-opacity="0.44" /><stop offset="1" stop-color="var(--g2)" stop-opacity="0" /></linearGradient>
    </defs>
    <path d={path} fill="url(#stream)" />
  </svg>
  {#each four as s, i (s.id)}
    <p class="st" style:left="{col * i}px" style:width="{col}px"><b>{say(W < 560 ? s.short : s.name)}</b><span>{sums[i] ? round(sums[i]!) : "–"}</span></p>
  {/each}
  {#each placed as { d, x, y, r }, i (d.id)}
    <a
      class="ball {d.restUntil && daysTo(d.restUntil) > 0 ? 'rest' : d.warmth}"
      href="/companies/{d.companyId}"
      style:left="{x - r}px"
      style:top="{y - r}px"
      style:width="{2 * r}px"
      style:height="{2 * r}px"
      style:--i={i}
      style:--at="{Math.round((x / W) * 100)}%"
      style:font-size="{Math.min(15, Math.max(11, r * 0.3))}px"
      aria-label={`${d.company}: ${d.title}${yearly(d) ? t(`, ${money(yearly(d))} im Jahr`, `, ${money(yearly(d))} a year`) : ""}`}
      title="{d.company}, {d.title}"
    >
      {#if r > 38}<span class="nm">{d.company}</span>{:else}<span data-i={letters(d.company)}></span>{/if}
    </a>
  {/each}
</div>

<style>
  .flow {
    position: relative;
  }
  svg {
    position: absolute;
    inset: 0;
  }
  path {
    transition: d var(--d3) var(--ease);
  }
  .st {
    position: absolute;
    top: 0;
    display: grid;
    justify-items: center;
    font-size: var(--t-sm);
    text-align: center;
  }
  .st b {
    font-weight: 500;
  }
  .st span {
    color: var(--mute);
    font-variant-numeric: tabular-nums;
  }
  .ball {
    --c: color-mix(in oklab, var(--g2) var(--at), var(--g1));
    position: absolute;
    display: grid;
    place-items: center;
    padding: 6px;
    border-radius: 50%;
    background: radial-gradient(circle at 32% 12%, color-mix(in oklch, var(--c) 60%, white), var(--c) 36%);
    color: var(--bg-page);
    font-weight: 600;
    line-height: 1.15;
    text-align: center;
    box-shadow: 0 6px 24px -6px color-mix(in oklch, var(--c) 70%, transparent);
    animation: float 7s ease-in-out calc(var(--i) * -1.7s) infinite alternate, popin 0.5s var(--ease) calc(var(--i) * 50ms) backwards;
    transition: left var(--d3) var(--ease), top var(--d3) var(--ease), scale var(--d2) var(--ease);
  }
  .ball:hover {
    scale: 1.06;
    z-index: 2;
  }
  .ball.fine {
    filter: saturate(0.75) brightness(0.92);
  }
  .ball:is(.cooling, .cold, .rest) {
    background: color-mix(in oklch, var(--c) 22%, var(--surface));
    color: var(--ink);
    box-shadow: inset 0 0 0 1.5px color-mix(in oklch, var(--c) 46%, transparent);
  }
  .ball:is(.cold, .rest) {
    background: var(--surface);
    box-shadow: inset 0 0 0 1.5px var(--hl3);
    color: var(--mute);
  }
  .nm {
    overflow: hidden;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    hyphens: auto;
    overflow-wrap: anywhere;
  }
  @keyframes float {
    to {
      transform: translateY(6px);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .ball {
      animation: none;
    }
  }
  :global(:root:not([data-lv])) .ball {
    animation: none;
  }
</style>
