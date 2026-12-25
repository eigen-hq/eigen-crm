<script lang="ts">
  // This month beside the ones before, and who it was in the month one picks.
  import { list, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { round, type Outlook } from "../api";
  import Bars from "./Bars.svelte";
  let { o }: { o: Outlook } = $props();
  const name = (m: string, long = true) => new Intl.DateTimeFormat(t("de-DE", "en-GB"), { month: long ? "long" : "short", timeZone: "UTC" }).format(new Date(`${m}-15T12:00:00Z`)).replace(".", "");
  const now = $derived(o.months.at(-1)!);
  let picked = $state("");
  const m = $derived(o.months.find((x) => x.month === picked) ?? now);
  const won = $derived(m.deals.filter((d) => d.won));
  const lost = $derived(m.deals.filter((d) => !d.won));
  const first = $derived(o.months.findIndex((x) => x.wins + x.lost > 0));
</script>

<section class="card">
  <h2 class="ct"><Icon name="check" />{t("Gewonnen, Monat für Monat", "Won, month by month")}</h2>
  <Bars
    label={t("Gewonnen nach Monaten, auf ein Jahr gerechnet", "Won by month, counted for a year")}
    bars={o.months.slice(Math.min(first, 3)).map((x) => ({
      key: x.month,
      label: name(x.month, false),
      says: `${name(x.month)}: ${x.won ? t(`${round(x.won)} im Jahr`, `${round(x.won)} a year`) : t("nichts gewonnen", "nothing won")}${x.wins ? t(`, ${x.wins} gewonnen`, `, ${x.wins} won`) : ""}${x.lost ? t(`, ${x.lost} nicht`, `, ${x.lost} not`) : ""}`,
      parts: [{ value: x.won, look: x === now ? "now" : "then" }],
    }))}
    line={o.before ? { value: o.before, label: t(`im Schnitt ${round(o.before)}`, `${round(o.before)} on average`) } : undefined}
    picked={m.month}
    pick={(x) => (picked = x)}
  />
  <p class="says">
    <b>{m === now ? t("Diesen Monat", "This month") : name(m.month)}:</b>
    {#if won.length}{t(`${round(m.won)} im Jahr mit `, `${round(m.won)} a year with `)}{#each won as d, i (i)}{i ? (i === won.length - 1 && m.wins === won.length ? t(" und ", " and ") : ", ") : ""}<a class="lk" href="/companies/{d.companyId}">{d.company}</a>{/each}{m.wins > won.length ? t(" und weiteren", " and others") : ""}.{:else}{t("noch nichts gewonnen.", "nothing won.")}{/if}
    {#if lost.length}<span class="t2">{t(`Nicht geworden: ${list(lost.map((d) => d.company))}.`, `Not this time: ${list(lost.map((d) => d.company))}.`)}</span>{/if}
  </p>
  <p class="mute small">{t("Was jeden Monat kommt, zählt hier für ein Jahr.", "What comes every month is counted for a year.")}</p>
</section>

<style>
  .says {
    margin-top: 18px;
    line-height: 1.5;
  }
  b {
    font-weight: 600;
  }
  .small {
    margin-top: 6px;
  }
</style>
