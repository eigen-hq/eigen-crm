<script lang="ts">
  // What is open as a stream of light: it runs from the first contact to the
  // yes, as wide at each stage as the money that stands there. Each deal
  // floats where it stands, as big as it is worth. Bright means fresh
  // contact, dim means it cools. A stage picks what stands below, and takes
  // a deal one drops on it.
  import { daysTo, money, say, t } from "@cell/app";
  import { round, stages, total, yearly, type Deal } from "../api";
  let { deals, picked, pick, lift, drop }: { deals: Deal[]; /** The stage whose deals show below. */ picked: string; pick: (stage: string) => void; /** A deal is taken up, or let go again. */ lift: (d?: Deal) => void; drop?: (stage: Deal["stage"]) => void } = $props();

  let W = $state(0), over = $state(-1);
  const four = stages.slice(0, 4);
  const small = $derived(W < 560), col = $derived(W / 4);
  const at = $derived(four.map((s) => deals.filter((d) => d.stage === s.id).sort((a, b) => yearly(b) - yearly(a))));
  const sums = $derived(at.map(total));
  const once = $derived(sums.some((s) => s.once));
  const H = $derived(small ? 270 : 280), TOP = $derived(once && !small ? 68 : 50), MID = $derived((H + TOP) / 2);
  const weigh = (i: number) => sums[i]!.year + sums[i]!.once;
  const top = $derived(Math.max(1, ...four.map((_, i) => weigh(i))));
  const biggest = $derived(Math.max(1, ...deals.map(yearly)));

  type Spot = { d?: Deal; more?: number; x: number; y: number; r: number };
  const LEAST = 12; // a finger still hits it
  // One stage's circles, the biggest in the middle, the others around it as close as they fit. Whoever finds no place is left over.
  function place(i: number, scale: number): { spots: Spot[]; left: number } {
    const spots: Spot[] = [], cx = col * (i + 0.5), all = at[i]!;
    const spot = (r: number): Spot | undefined => {
      for (let k = 0; k < 2100; k++) {
        const a = k * 2.399963 + i, far = Math.sqrt(k) * 3.4, x = cx + Math.cos(a) * far, y = MID + Math.sin(a) * far * 0.9;
        if (x - r < col * i + 4 || x + r > col * (i + 1) - 4 || y - r < TOP || y + r > H - 4) continue;
        if (spots.every((o) => (o.x - x) ** 2 + (o.y - y) ** 2 >= (o.r + r + 5) ** 2)) return { x, y, r };
      }
    };
    for (const d of all) {
      const s = spot(Math.max(LEAST, Math.sqrt(yearly(d) / biggest) * Math.min(58, col * 0.32) * scale, (small ? 13 : 17) * scale));
      if (!s) break;
      spots.push({ ...s, d });
    }
    let left = all.length - spots.length;
    // The rest is one circle that says how many.
    for (let s: Spot | undefined; left && !s && spots.length; ) if ((s = spot(small ? 15 : 18))) spots.push({ ...s, more: left }); else spots.pop(), left++;
    return { spots, left };
  }
  // All on one scale, so that twice as big stays twice as much: smaller for all until everyone has a place.
  const placed = $derived.by(() => {
    if (!W) return [];
    let scale = 1, stand = four.map((_, i) => place(i, 1));
    while (scale > 0.3 && stand.some((s) => s.left)) (scale *= 0.85), (stand = four.map((_, i) => place(i, scale)));
    return stand.flatMap(({ spots }, i) => {
      // The group stands in the middle of its stage, whatever shape it took.
      const mid = (a: number[], b: number[]) => (Math.min(...a) + Math.max(...b)) / 2;
      const dx = col * (i + 0.5) - mid(spots.map((o) => o.x - o.r), spots.map((o) => o.x + o.r)), dy = MID - mid(spots.map((o) => o.y - o.r), spots.map((o) => o.y + o.r));
      return spots.map((o) => ({ ...o, i, x: o.x + dx, y: o.y + dy }));
    });
  });
  // The stream's edge: smooth through the width at each stage.
  const wide = (n: number) => 10 + (n / top) * (H * 0.3);
  const path = $derived.by(() => {
    if (!W) return "";
    const pts = [{ x: 0, w: wide(weigh(0)) * 0.7 }, ...four.map((_, i) => ({ x: col * (i + 0.5), w: wide(weigh(i)) })), { x: W, w: wide(weigh(3)) * 0.8 }];
    const edge = (p: typeof pts, sign: number) => p.slice(1).map((b, i) => { const a = p[i]!, m = (a.x + b.x) / 2; return `C${m} ${MID + sign * a.w} ${m} ${MID + sign * b.w} ${b.x} ${MID + sign * b.w}`; }).join("");
    const back = pts.toReversed();
    return `M0 ${MID - pts[0]!.w}${edge(pts, -1)}L${W} ${MID + back[0]!.w}${edge(back, 1)}Z`;
  });
  const letters = (n: string) => [...n][0]?.toUpperCase() ?? "";
  const under = (e: DragEvent & { currentTarget: HTMLElement }) => Math.min(3, Math.max(0, Math.floor((e.clientX - e.currentTarget.getBoundingClientRect().left) / col)));
</script>

<div class="flow play" class:small role="group" aria-label={t("Der Weg zum Ja", "The way to a yes")} bind:clientWidth={W} style:height="{H}px"
  ondragover={(e) => drop && (e.preventDefault(), (over = under(e)))} ondragleave={(e) => !e.currentTarget.contains(e.relatedTarget as Node) && (over = -1)} ondrop={(e) => (e.preventDefault(), drop?.(four[under(e)]!.id), (over = -1))}>
  <svg width={W} height={H} aria-hidden="true">
    <defs>
      <linearGradient id="stream"><stop offset="0" stop-color="var(--g1)" stop-opacity="0" /><stop offset="0.12" stop-color="var(--g1)" stop-opacity="0.2" /><stop offset="0.5" stop-color="var(--g1)" stop-opacity="0.34" /><stop offset="0.88" stop-color="var(--g2)" stop-opacity="0.44" /><stop offset="1" stop-color="var(--g2)" stop-opacity="0" /></linearGradient>
    </defs>
    <path d={path} fill="url(#stream)" />
  </svg>
  {#each four as s, i (s.id)}
    <button class="st" class:over={over === i} aria-pressed={picked === s.id} style:left="{col * i}px" style:width="{col}px" onclick={() => pick(picked === s.id ? "" : s.id)}>
      <b>{say(small ? s.short : s.name)}{" "}<i>{at[i]!.length || ""}</i></b>{#if sums[i]!.year || !sums[i]!.once}<span>{sums[i]!.year ? round(sums[i]!.year) : at[i]!.length ? "–" : ""}</span>{/if}{#if sums[i]!.once && !(small && sums[i]!.year)}<span>{round(sums[i]!.once)}{" "}{t("einmal", "once")}</span>{/if}
    </button>
  {/each}
  {#each placed as { d, more, x, y, r, i }, n (d?.id ?? `more${i}`)}
    {@const css = `left:${x - r}px;top:${y - r}px;width:${2 * r}px;height:${2 * r}px;--n:${n};--in:${Math.min(50, 600 / placed.length)}ms;--at:${Math.round((x / W) * 100)}%;font-size:${Math.min(15, Math.max(11, r * 0.3), r > 38 && d ? Math.max(10, (1.72 * r) / (0.58 * Math.max(...d.company.split(/[\s-]/).map((w) => w.length)))) : 15)}px`}
    {#if d}
      <a
        class="ball {d.restUntil && daysTo(d.restUntil) > 0 ? 'rest' : d.warmth}"
        class:dim={picked && picked !== d.stage}
        href="/companies/{d.companyId}"
        style={css}
        ondragstart={(e) => (e.dataTransfer?.setData("text/plain", d.company), lift(d))}
        ondragend={() => lift()}
        aria-label={`${d.company}: ${d.title}${d.amount ? (d.per === "once" ? t(`, ${money(d.amount)} einmal`, `, ${money(d.amount)} once`) : t(`, ${money(yearly(d))} im Jahr`, `, ${money(yearly(d))} a year`)) : ""}`}
        title="{d.company}, {d.title}"
      >
        {#if r > 38}<span class="nm">{d.company}</span>{:else}<span data-i={letters(d.company)}></span>{/if}
      </a>
    {:else}<button class="ball more" class:dim={picked && picked !== four[i]!.id} style={css} aria-label={t(`${more} weitere, alle zeigen`, `${more} more, show all`)} onclick={() => pick(four[i]!.id)}>+{more}</button>{/if}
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
  /* The whole height of a stage can be pressed, and takes what is dropped. */
  .st {
    position: absolute;
    inset: 0 auto 0 0;
    display: grid;
    align-content: start;
    justify-items: center;
    padding: 6px 2px;
    border: 0;
    border-radius: var(--r-md);
    background: none;
    font-size: var(--t-sm);
    line-height: 1.35;
    text-align: center;
    transition: background var(--d1) var(--ease);
  }
  .st:hover,
  .st[aria-pressed="true"] {
    background: var(--tint-ink);
  }
  .st.over {
    background: var(--tint2);
  }
  .small .st {
    padding-inline: 0;
    font-size: var(--t-cap);
    letter-spacing: -0.01em;
    white-space: nowrap;
  }
  .st b {
    font-weight: 500;
  }
  .st i {
    color: var(--mute);
    font-style: normal;
    font-weight: 400;
  }
  .st span {
    color: var(--t2);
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
    animation: float 7s ease-in-out calc(var(--n) * -1.7s) infinite alternate, popin 0.5s var(--ease) calc(var(--n) * var(--in)) backwards;
    transition: left var(--d3) var(--ease), top var(--d3) var(--ease), scale var(--d2) var(--ease), opacity var(--d2) var(--ease);
  }
  .ball:hover {
    scale: 1.06;
    z-index: 2;
  }
  .ball.dim {
    opacity: 0.3;
  }
  .ball.more {
    padding: 0;
    border: 0;
    background: var(--ink);
    box-shadow: none;
    font-variant-numeric: tabular-nums;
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
