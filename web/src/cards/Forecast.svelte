<script lang="ts">
  // What was expected of a month and what came, on one scale, and what is expected of the one that begins.
  import { money, t, type CardProps } from "@cell/app";
  import { monthName, span } from "../api";
  let { input }: CardProps = $props();
  type Range = { low: number; likely: number; high: number };
  const next = $derived(new Date(Date.UTC(Number(input.month.slice(0, 4)), Number(input.month.slice(5)), 15)).toISOString().slice(0, 7));
  const kinds = $derived(
    (["year", "once"] as const)
      .map((k) => ({ k, said: input.said[k] as Range, came: input.came[k] as number, next: input.next[k] as Range, unit: k === "year" ? t("Neue Geschäfte, auf ein Jahr gerechnet", "New business, counted for a year") : t("Neue Geschäfte, was einmal kommt", "New business, what comes once") }))
      .filter((x) => x.said.high || x.came || x.next.high),
  );
</script>

{#each kinds as x (x.k)}
  {@const top = Math.max(1, x.said.high, x.came, x.next.high) * 1.04}
  <dl class="paper">
    <p class="mute small">{x.unit}</p>
    <div><dt>{t(`Erwartet im ${monthName(input.month)}`, `Expected in ${monthName(input.month)}`)}</dt><dd>{span(x.said)}</dd><i aria-hidden="true"><u class="maybe" style:left="{(x.said.low / top) * 100}%" style:width="{((x.said.high - x.said.low) / top) * 100}%"></u></i></div>
    <div><dt>{t("Gekommen", "Came")}</dt><dd><b>{money(x.came)}</b></dd><i aria-hidden="true"><u class="came" style:width="{(x.came / top) * 100}%"></u></i></div>
    <div><dt>{t(`Erwartet im ${monthName(next)}`, `Expected in ${monthName(next)}`)}</dt><dd>{span(x.next)}</dd><i aria-hidden="true"><u class="maybe" style:left="{(x.next.low / top) * 100}%" style:width="{((x.next.high - x.next.low) / top) * 100}%"></u></i></div>
  </dl>
{/each}
<p><a class="lk" href="/deals/past">{t("Zum Rückblick", "Look back")}</a></p>

<style>
  .paper {
    display: grid;
    gap: 14px;
    padding: 16px 20px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  div {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 6px 12px;
  }
  dt {
    color: var(--t2);
  }
  dd {
    font-variant-numeric: tabular-nums;
  }
  b {
    font-weight: 600;
  }
  i {
    position: relative;
    grid-column: 1 / -1;
    height: 12px;
    border-radius: 6px;
    background: var(--tint-ink);
  }
  u {
    position: absolute;
    inset: 0 auto 0 0;
    min-width: 4px;
    border-radius: 6px;
  }
  .came {
    background: var(--g1);
  }
  .maybe {
    background: color-mix(in oklch, var(--g1) 24%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--g1) 70%, transparent);
  }
</style>
