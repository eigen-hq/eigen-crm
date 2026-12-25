<script lang="ts">
  // This month beside the ones before and beside what was expected of each when it began, and who it was in the month one
  // picks.
  import { list, money, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { monthName, round, span, type Outlook } from "../api";
  import Bars from "./Bars.svelte";
  import Money from "./Money.svelte";
  let { o }: { o: Outlook } = $props();
  const now = $derived(o.months.at(-1)!);
  let picked = $state("");
  const m = $derived(o.months.find((x) => x.month === picked) ?? now);
  const won = $derived(m.deals.filter((d) => d.won));
  const lost = $derived(m.deals.filter((d) => !d.won));
  const first = $derived(o.months.findIndex((x) => x.wins + x.lost > 0));
  // Bars stand on one scale, so they show one kind: what comes every year, or what comes once where that is all there is.
  const once = $derived(o.months.every((x) => !x.won) && o.months.some((x) => x.once));
  const of = (x: Outlook["months"][number]) => (once ? (x.once ?? 0) : x.won);
  const was = (x: Outlook["months"][number]) => (x.before ? (once ? x.before.once : x.before.year) : undefined);
  const mean = $derived(once ? o.before.once : o.before.year);
</script>

<section class="card">
  <h2 class="ct"><Icon name="check" />{once ? t("Gewonnen, Monat für Monat", "Won, month by month") : t("Gewonnen, Monat für Monat, auf ein Jahr gerechnet", "Won, month by month, counted for a year")}</h2>
  <Bars
    label={t("Gewonnen nach Monaten", "Won by month")}
    bars={o.months.slice(Math.min(first, 3)).map((x) => ({
      key: x.month,
      label: monthName(x.month, false),
      says: `${monthName(x.month)}: ${of(x) ? money(of(x)) : t("nichts gewonnen", "nothing won")}${x.wins ? t(`, ${x.wins} gewonnen`, `, ${x.wins} won`) : ""}${x.lost ? t(`, ${x.lost} nicht`, `, ${x.lost} not`) : ""}${was(x)?.high ? t(`. Erwartet waren ${span(was(x)!)}`, `. Expected were ${span(was(x)!)}`) : ""}`,
      parts: [{ value: of(x), look: x === now ? "now" : "then" }],
      frame: was(x),
    }))}
    line={mean ? { value: mean, label: t(`im Schnitt ${round(mean)}`, `${round(mean)} on average`) } : undefined}
    picked={m.month}
    pick={(x) => (picked = x)}
  />
  {#if o.months.some((x) => was(x)?.high)}<p class="k small"><i></i>{t("was am Monatsanfang zu erwarten war", "what was to be expected when the month began")}</p>{/if}
  <p class="says">
    <b>{m === now ? t("Diesen Monat", "This month") : monthName(m.month)}:</b>
    {#if won.length}<Money year={m.won} once={m.once ?? 0} exact />{" "}{t("mit", "with")}{" "}{#each won as d, i (i)}{i ? (i === won.length - 1 && m.wins === won.length ? t(" und ", " and ") : ", ") : ""}<a class="lk" href="/companies/{d.companyId}">{d.company}</a>{/each}{m.wins > won.length ? t(" und weiteren", " and others") : ""}.{:else}{t("noch nichts gewonnen.", "nothing won.")}{/if}
    {#if was(m)?.high}<span class="t2">{t(`Erwartet waren ${span(was(m)!)}.`, `Expected were ${span(was(m)!)}.`)}</span>{/if}
    {#if lost.length}<span class="t2">{t(`Nicht geworden: ${list(lost.map((d) => d.company))}.`, `Not this time: ${list(lost.map((d) => d.company))}.`)}</span>{/if}
  </p>
</section>

<style>
  .says {
    margin-top: 14px;
    line-height: 1.5;
  }
  b {
    font-weight: 600;
  }
  .k {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 12px;
    color: var(--t2);
  }
  .k i {
    width: 12px;
    height: 12px;
    border: 1.5px dashed var(--hl3);
    border-radius: 3px;
  }
</style>
