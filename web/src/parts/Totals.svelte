<script lang="ts">
  // All deals of a list as one bar, with the sums their old program shows too: whoever changes looks there first.
  import { money, num, t } from "@cell/app";
  import type { Preview } from "../api";
  let { s }: { s: NonNullable<Preview["sums"]> } = $props();
  const parts = $derived([
    { look: "won", name: t("gewonnen", "won"), ...s.won },
    { look: "open", name: t("offen", "open"), ...s.open },
    { look: "lost", name: t("verloren", "lost"), ...s.lost },
  ].filter((p) => p.n));
  const priced = $derived(parts.some((p) => p.amount));
</script>

<div class="bar" aria-hidden="true">{#each parts as p (p.look)}<i class={p.look} style:flex-grow={priced ? p.amount : p.n}></i>{/each}</div>
<dl>
  {#each parts as p (p.look)}
    <div>
      <dt><i class={p.look}></i>{num(p.n)} {p.name}</dt>
      <dd>{money(p.amount)}</dd>
    </div>
  {/each}
</dl>

<style>
  .bar {
    display: flex;
    gap: 3px;
    height: 14px;
  }
  .bar i {
    flex: 0 1 0;
    min-width: 6px;
    border-radius: 4px;
    transform-origin: left;
    animation: wide 0.7s var(--ease) backwards;
  }
  @keyframes wide {
    from {
      opacity: 0;
      transform: scaleX(0.2);
    }
  }
  .bar i:first-child {
    border-radius: var(--r-pill) 4px 4px var(--r-pill);
  }
  .bar i:last-child {
    border-radius: 4px var(--r-pill) var(--r-pill) 4px;
  }
  .bar i:only-child {
    border-radius: var(--r-pill);
  }
  .won {
    background: linear-gradient(90deg, var(--g1), var(--g2));
  }
  .open {
    box-shadow: inset 0 0 0 1.5px var(--ink);
  }
  .lost {
    background: var(--edge);
  }
  dl {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 9.5rem), 1fr));
    gap: 12px 24px;
    margin: 16px 0 0;
  }
  dt {
    color: var(--t2);
    font-size: var(--t-sm);
  }
  dt i {
    display: inline-block;
    width: 10px;
    height: 10px;
    margin-right: 8px;
    border-radius: 50%;
  }
  dd {
    margin: 2px 0 0;
    font-size: var(--t-title);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    letter-spacing: var(--tr-t);
  }
</style>
