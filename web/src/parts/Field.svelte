<script lang="ts">
  // A list as a field of lights: one for each company, new ones bright, known
  // ones with a ring, what stays out as a shadow. One sees at once how much of
  // it is what.
  import { t } from "@cell/app";
  let { fresh, known, out }: { fresh: number; known: number; out: number } = $props();
  let W = $state(0);
  const total = $derived(fresh + known + out);
  // Each light stands for as many as it takes to have at most a few rows of them.
  const each = $derived(Math.max(1, Math.ceil(total / (W < 500 ? 220 : 480))));
  const n = (x: number) => (x ? Math.max(1, Math.round(x / each)) : 0);
  const lights = $derived([...Array(n(fresh)).fill("f"), ...Array(n(known)).fill("k"), ...Array(n(out)).fill("o")] as ("f" | "k" | "o")[]);
  const step = $derived(lights.length < 24 ? 36 : lights.length < 48 ? 28 : lights.length < 160 ? 20 : 15);
  const cols = $derived(Math.max(1, Math.floor(W / step)));
  const rows = $derived(Math.ceil(lights.length / cols));
  const r = $derived(step * 0.31);
</script>

<div bind:clientWidth={W} class="play">
  {#if W}
    <svg width={cols * step} height={rows * step} aria-hidden="true">
      {#each lights as l, i (i)}<circle class={l} cx={(i % cols) * step + step / 2} cy={Math.floor(i / cols) * step + step / 2} r={l === "o" ? r * 0.55 : r} style:--i={(i % cols) + Math.floor(i / cols) * 2} />{/each}
    </svg>
  {/if}
  {#if each > 1}<p class="mute small">{t(`Ein Punkt steht für ${each}.`, `One light stands for ${each}.`)}</p>{/if}
</div>

<style>
  div {
    display: grid;
    gap: 6px;
  }
  svg {
    display: block;
    overflow: visible;
  }
  circle {
    transform-box: fill-box;
    transform-origin: center;
    animation: popin 0.5s var(--ease) calc(var(--i) * 12ms) backwards;
  }
  .f {
    fill: color-mix(in oklab, var(--g1), var(--g2) calc(var(--i) * 1.6%));
  }
  .k {
    fill: none;
    stroke: var(--ink);
    stroke-width: 1.5;
  }
  .o {
    fill: var(--edge);
    opacity: 0.6;
  }
</style>
