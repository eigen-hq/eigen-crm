<script lang="ts" module>
  /** One month: what stands on top of each other, from the ground up. */
  export type Bar = { key: string; label: string; /** All of it in words, for whoever points at it or cannot see it. */ says: string; parts: { value: number; look: "base" | "sure" | "maybe" | "then" | "now" }[]; /** What was expected: a frame behind it, from the careful number to the hopeful one. */ frame?: { low: number; high: number } };
</script>

<script lang="ts">
  // Money by month, as columns on one scale. A column is a button: what is
  // behind it shows below.
  import { money } from "@cell/app";
  let { bars, line, picked, pick, label }: { bars: Bar[]; line?: { value: number; label: string }; picked: string; pick: (key: string) => void; label: string } = $props();
  const top = $derived(Math.max(1, line?.value ?? 0, ...bars.map((b) => Math.max(b.frame?.high ?? 0, b.parts.reduce((n, p) => n + p.value, 0)))));
  // A scale in round steps, two or three of them.
  const step = $derived.by(() => {
    const raw = top / 2.4, ten = 10 ** Math.floor(Math.log10(raw));
    return [1, 2, 2.5, 5, 10].map((n) => n * ten).find((n) => n >= raw) ?? raw;
  });
  const marks = $derived([0, 1, 2, 3].map((n) => n * step).filter((n) => n < top + step));
  const max = $derived(marks.at(-1)!);
  const at = (n: number) => `${(n / max) * 100}%`;
</script>

<div class="bars" role="group" aria-label={label}>
  <div class="grid" aria-hidden="true">
    {#each marks as m (m)}<span style:bottom={at(m)}><small>{m ? money(m) : ""}</small></span>{/each}
    {#if line}<span class="line" style:bottom={at(line.value)}><small>{line.label}</small></span>{/if}
  </div>
  <div class="cols">
    {#each bars as b, i (b.key)}
      {@const all = b.parts.filter((p) => p.value > 0)}
      <button aria-pressed={picked === b.key} onclick={() => pick(b.key)}>
        {#if b.frame?.high}<span class="frame" aria-hidden="true"><i style:bottom={at(b.frame.low)} style:height={at(b.frame.high - b.frame.low)}></i></span>{/if}
        <span class="col" style:--i={i}>
          {#each all.toReversed() as p (p.look)}<i class={p.look} style:height={at(p.value)}></i>{/each}
        </span>
        <span class="tip" class:left={i < 2} class:right={i > bars.length - 3}>{b.says}</span>
        <span class="lb" aria-hidden="true">{b.label}</span>
      </button>
    {/each}
  </div>
</div>

<style>
  .bars {
    --y: 4rem; /* the room for the amounts and the months grows with the letters */
    position: relative;
    height: 240px;
    padding: 14px 0 1.75rem var(--y);
  }
  .grid {
    position: absolute;
    inset: 14px 0 1.75rem;
  }
  .grid span {
    position: absolute;
    right: 0;
    left: var(--y);
    height: 1px;
    background: var(--hl);
  }
  .grid small {
    position: absolute;
    right: calc(100% + 10px);
    bottom: -0.7em;
    color: var(--mute);
    font-size: var(--t-cap);
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .grid .line {
    z-index: 1;
    height: 0;
    background: none;
    border-top: 1.5px dashed var(--hl3);
  }
  .grid .line small {
    right: 0;
    bottom: 5px;
    padding: 0 4px;
    border-radius: 4px;
    background: var(--surface);
    color: var(--t2);
  }
  .cols {
    position: relative;
    z-index: 1;
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    height: 100%;
  }
  button {
    position: relative;
    display: grid;
    justify-items: center;
    padding: 0;
    border: 0;
    border-radius: 10px;
    background: none;
  }
  button:hover {
    background: var(--tint-ink);
  }
  .col {
    position: relative;
    display: flex;
    flex-direction: column;
    justify-content: flex-end;
    gap: 2px;
    width: min(24px, 56%);
    height: 100%;
    transform-origin: bottom;
    animation: up 0.6s var(--ease) calc(var(--i) * 45ms) backwards;
  }
  .frame {
    position: absolute;
    inset: 0;
  }
  .frame i {
    position: absolute;
    left: 50%;
    width: min(38px, 84%);
    border: 1.5px dashed var(--hl3);
    border-radius: 6px;
    translate: -50% 0;
  }
  i {
    display: block;
    flex: none;
    min-height: 2px;
  }
  i:first-child {
    border-radius: 4px 4px 0 0;
  }
  .base,
  .then {
    background: color-mix(in oklch, var(--ink) 36%, transparent);
  }
  .sure,
  .now {
    background: var(--g1);
  }
  .maybe {
    background: color-mix(in oklch, var(--g1) 24%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--g1) 70%, transparent);
  }
  .lb {
    position: absolute;
    top: calc(100% + 6px);
    color: var(--mute);
    font-size: var(--t-cap);
    white-space: nowrap;
  }
  button[aria-pressed="true"] .lb {
    color: var(--ink);
    font-weight: 600;
  }
  button[aria-pressed="true"] {
    background: var(--tint-ink);
  }
  .tip {
    position: absolute;
    z-index: 3;
    bottom: calc(100% - 8px);
    width: max-content;
    max-width: 240px;
    padding: 8px 12px;
    border-radius: 12px;
    background: var(--ink);
    color: var(--bg-page);
    font-size: var(--t-sm);
    line-height: 1.4;
    text-align: left;
    opacity: 0;
    pointer-events: none;
    transition: opacity var(--d1) var(--ease);
  }
  .tip.left {
    left: 0;
  }
  .tip.right {
    right: 0;
  }
  @media (hover: hover) {
    button:hover .tip {
      opacity: 1;
    }
  }
  button:focus-visible .tip {
    opacity: 1;
  }
  @keyframes up {
    from {
      transform: scaleY(0);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .col {
      animation: none;
    }
  }
  @media (max-width: 720px) {
    .bars {
      --y: 3.5rem;
      height: 200px;
    }
  }
</style>
