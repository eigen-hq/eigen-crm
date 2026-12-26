<script lang="ts">
  // Is it a good year? This one until today beside the same days of the one before, on one scale; what the rest of that
  // year still brought stands behind it, faint.
  import { money, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import type { Outlook } from "../api";
  let { y }: { y: NonNullable<Outlook["years"]> } = $props();
  const kinds = $derived((["year", "once"] as const).map((k) => ({ k, now: y.this[k], same: y.same[k], last: y.last[k], unit: k === "year" ? t("Was jedes Jahr kommt", "What comes every year") : t("Was einmal kommt", "What comes one time") })).filter((x) => x.now || x.last));
  const says = (x: (typeof kinds)[number]) =>
    x.now === x.same ? t("Genauso viel wie im Jahr davor bis zum selben Tag.", "As much as the year before by the same day.")
    : x.now > x.same ? t(`${money(x.now - x.same)} mehr als im Jahr davor bis zum selben Tag.`, `${money(x.now - x.same)} more than the year before by the same day.`)
    : t(`${money(x.same - x.now)} weniger als im Jahr davor bis zum selben Tag.`, `${money(x.same - x.now)} less than the year before by the same day.`);
</script>

<section class="card">
  <h2 class="ct"><Icon name="calendar" />{kinds.length === 1 && kinds[0]!.k === "year" ? t("Gewonnen, dieses Jahr und das davor, auf ein Jahr gerechnet", "Won, this year and the one before, counted for a year") : t("Gewonnen, dieses Jahr und das davor", "Won, this year and the one before")}</h2>
  {#each kinds as x (x.k)}
    {@const top = Math.max(1, x.now, x.last)}
    <div class="kind">
      {#if kinds.length > 1}<p class="mute small">{x.unit}</p>{/if}
      <dl>
        <div><dt>{t(`${y.this.in} bis heute`, `${y.this.in} until today`)}</dt><dd><b>{money(x.now)}</b></dd><i aria-hidden="true"><u class="now" style:width="{(x.now / top) * 100}%"></u></i></div>
        <div><dt>{t(`${y.last.in} bis zum selben Tag`, `${y.last.in} until the same day`)}</dt><dd>{money(x.same)}</dd><i aria-hidden="true"><u class="rest" style:width="{(x.last / top) * 100}%"></u><u class="then" style:width="{(x.same / top) * 100}%"></u></i></div>
      </dl>
      <p>{says(x)}{#if x.last > x.same}{" "}<span class="t2">{t(`Im ganzen Jahr ${y.last.in} waren es ${money(x.last)}.`, `The whole of ${y.last.in} brought ${money(x.last)}.`)}</span>{/if}</p>
    </div>
  {/each}
</section>

<style>
  .kind,
  dl {
    display: grid;
    gap: 14px;
  }
  .kind + .kind {
    margin-top: 24px;
  }
  dl > div {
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
  p {
    line-height: 1.5;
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
    border-radius: 6px;
  }
  .now {
    background: var(--g1);
  }
  .then {
    background: color-mix(in oklch, var(--g1) 55%, transparent);
  }
  .rest {
    background: color-mix(in oklch, var(--g1) 18%, transparent);
  }
</style>
