<script lang="ts">
  // What is likely to come in, month by month: what customers pay already,
  // and on top the range the open deals bring. The month one presses shows both,
  // deal by deal.
  import { money, say, shortDay, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, monthName, Num, round, span, stage, type Deal, type Outlook } from "../api";
  import { whose } from "../whose.svelte";
  import Amount from "./Amount.svelte";
  import Bars from "./Bars.svelte";
  import type { Sum } from "./Behind.svelte";
  let { o, deals, open }: { o: Outlook; deals: Deal[]; open: (s: Sum) => void } = $props();
  let picked = $state(""), all = $state(false);
  const month = $derived(o.coming.find((c) => c.month === picked));
  // The list is made from the deals themselves, so none of them is missing.
  const due = $derived(month ? deals.filter((d) => d.percent && d.on?.startsWith(month.month) && d.amount).sort((a, b) => a.on!.localeCompare(b.on!)) : []);
  const usual = (d: Deal) => o.chances.find((c) => c.stage === d.stage)?.percent;
  // How it went before, once: a row says it only where it is another one.
  const most = $derived([...o.chances].filter((c) => c.stage !== "found" && deals.some((d) => d.stage === c.stage && d.percent)).sort((a, b) => deals.filter((d) => d.stage === b.stage).length - deals.filter((d) => d.stage === a.stage).length)[0]);
  const ten = $derived(most ? Math.max(1, Math.round(most.percent / 10)) : 0);
  const pays = (m: string) =>
    open({
      title: t(`Das zahlen Kunden im ${monthName(m)}`, `What customers pay in ${monthName(m)}`),
      lines: async () => (await api.listDeals({ running: true, ...(whose.sub ? { owner: whose.sub } : {}) })).deals
        .filter((d) => d.per !== "once" && d.amount && (!d.runsUntil || d.renews || d.runsUntil.slice(0, 7) >= m))
        .map((d) => ({ d, note: d.runsUntil && !d.renews ? t(`Läuft bis ${shortDay(d.runsUntil)}`, `Runs until ${shortDay(d.runsUntil)}`) : undefined, month: d.per === "month" ? d.amount! : Math.trunc(d.amount! / 12) })),
    });
</script>

<section class="card">
  <h2 class="ct"><Icon name="card" />{t("Was im Monat wahrscheinlich hereinkommt", "What is likely to come in each month")}</h2>
  {#if most}<p class="t2 say">{t(`${most.learned ? "Erfahrung" : "Üblich"}: Etwa ${ten === 1 ? "eins" : Num(ten).toLowerCase()} von zehn ${most.stage === "offer" ? "Angeboten" : most.stage === "talking" ? "Gesprächen" : "ersten Kontakten"} ${ten === 1 ? "wird" : "werden"} ein Ja.`, `${most.learned ? "From experience" : "As a rule"} about ${Num(ten).toLowerCase()} in ten ${most.stage === "offer" ? "offers" : most.stage === "talking" ? "talks" : "first contacts"} ${ten === 1 ? "becomes" : "become"} a yes.`)}</p>{/if}
  <Bars
    label={t("Was wahrscheinlich hereinkommt, nach Monaten", "What is likely to come in, by month")}
    bars={o.coming.map((c) => ({
      key: c.month,
      label: monthName(c.month, false),
      says: `${monthName(c.month)}: ${[c.sure ? t(`${money(c.sure)} von Kunden`, `${money(c.sure)} from customers`) : "", c.high ? t(`dazu ${span(c)}`, `on top ${span(c)}`) : "", c.once.high ? t(`einmal ${span(c.once)}`, `once ${span(c.once)}`) : ""].filter(Boolean).join(", ") || t("noch nichts", "nothing yet")}`,
      parts: [{ value: c.sure, look: "base" }, { value: c.low, look: "sure" }, { value: c.high - c.low, look: "maybe" }],
    }))}
    {picked}
    pick={(m) => ((picked = picked === m ? "" : m), (all = false))}
  />
  <p class="k small">
    {#if o.coming.some((c) => c.sure)}<span><i class="base"></i>{t("zahlen Kunden schon", "customers pay already")}</span>{/if}
    {#if o.coming.some((c) => c.low)}<span><i class="sure"></i>{t("kommt fast sicher dazu", "almost certain, on top")}</span>{/if}
    {#if o.coming.some((c) => c.high)}<span><i class="maybe"></i>{t("wenn es gut läuft", "if it goes well")}</span>{/if}
  </p>
  {#if month}
    <h3>{monthName(month.month)}</h3>
    {#if month.sure}<button class="row" onclick={() => pays(month.month)}><span class="mid">{t("Zahlen Kunden schon", "Customers pay already")}</span><b>{money(month.sure)}</b><Icon name="arrow" size={14} /></button>{/if}
    {#if month.high}<p class="row"><span class="mid">{t("Dazu wahrscheinlich", "Likely on top")}</span><b>{span(month)}</b></p>{/if}
    {#if month.once.high || month.sureOnce}<p class="row"><span class="mid">{t("Und einmal", "And one time")}</span><b>{month.once.high ? span({ low: month.once.low + (month.sureOnce ?? 0), high: month.once.high + (month.sureOnce ?? 0) }) : money(month.sureOnce!)}</b></p>{/if}
    <h4>{due.length ? t("Entscheidet sich in diesem Monat", "Decided in this month") : t("In diesem Monat steht noch keine Entscheidung an.", "No decision is due in this month yet.")}</h4>
    <div class="rows">
      {#each all ? due : due.slice(0, 6) as d (d.id)}
        <a class="row" href="/companies/{d.companyId}">
          <Avatar name={d.company} company size={32} web={d.web} />
          <span class="mid"><b class="cut">{d.company}</b><small>{d.closeOn === d.on ? t(`Entscheidung ${shortDay(d.on!)}`, `Decision ${shortDay(d.on!)}`) : t(`gegen ${shortDay(d.on!)}`, `around ${shortDay(d.on!)}`)}</small></span>
          <span class="r"><Amount amount={d.amount} per={d.per} />{#if Math.abs(d.percent! - (most?.percent ?? 0)) >= 10}<small>{t(`zu ${d.percent} %`, `${d.percent}% likely`)}</small>{/if}</span>
        </a>
      {/each}
    </div>
    {#if due.length > 6 && !all}<button class="b" onclick={() => (all = true)}>{t(`Alle ${due.length} zeigen`, `Show all ${due.length}`)}</button>{/if}
  {/if}
  <details>
    <summary>{t("Wie ich rechne", "How I work this out")}</summary>
    <p>{o.chances.some((c) => c.learned) ? t(`Aus euren eigenen abgeschlossenen Geschäften der letzten zwei Jahre: wie viele von dort aus gewonnen wurden und wie lange das dauerte.`, `From your own closed deals of the last two years: how many were won from there, and how long it took.`) : t("Noch mit üblichen Werten. Sobald acht Geschäfte abgeschlossen sind, rechne ich mit euren eigenen.", "From typical figures for now. Once eight deals are closed, I will use your own.")} {t("In acht von zehn Fällen liegt das Ergebnis in der Spanne.", "Eight times out of ten the result falls within this range.")}</p>
    <dl>{#each o.chances as c (c.stage)}<div><dt>{say(stage(c.stage)!.name)}</dt><dd><i style:width="{c.percent}%"></i><b>{c.percent} %</b></dd></div>{/each}</dl>
    <p>{t("Ist es bei einem Geschäft so lange still, wie es sonst an dieser Stelle steht, halbiert sich seine Chance, und mit jedem weiteren Mal wieder. Einmal mehr, wenn der Tag der Entscheidung vorbei ist.", "When a deal has been silent for as long as deals usually stay there, its chance halves, and again each time that passes once more. Once more when the day of the decision is over.")}</p>
    {#if o.without}<p>{o.without === 1 ? t("Bei einem offenen Geschäft fehlt der Betrag, es zählt hier nicht mit.", "One open deal has no amount and does not count here.") : t(`Bei ${o.without} offenen Geschäften fehlt der Betrag, sie zählen hier nicht mit.`, `${o.without} open deals have no amount and do not count here.`)}</p>{/if}
  </details>
</section>

<style>
  .k {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 18px;
    margin-top: 14px;
    color: var(--t2);
  }
  .k span {
    display: inline-flex;
    align-items: center;
    gap: 7px;
  }
  .k i {
    width: 10px;
    height: 10px;
    border-radius: 3px;
  }
  .base {
    background: color-mix(in oklch, var(--ink) 36%, transparent);
  }
  .sure {
    background: var(--g1);
  }
  .maybe {
    background: color-mix(in oklch, var(--g1) 24%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--g1) 70%, transparent);
  }
  .say {
    margin: -8px 0 10px;
    line-height: 1.45;
    text-wrap: balance;
  }
  h3 {
    margin: 22px 0 4px;
    font-size: var(--t-body);
    font-weight: 600;
  }
  h4 {
    margin: 12px 0 4px;
    color: var(--t2);
    font-size: var(--t-sm);
    font-weight: 500;
  }
  section > .row {
    min-height: 36px;
    padding: 4px 0;
    background: none;
    text-align: left;
  }
  section > button.row:hover b {
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .row .mid,
  .r {
    display: grid;
  }
  .r {
    justify-items: end;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
    font-variant-numeric: tabular-nums;
  }
  .b {
    margin-top: 8px;
  }
  details {
    margin-top: 16px;
    color: var(--t2);
    font-size: var(--t-sm);
    line-height: 1.5;
  }
  summary {
    width: max-content;
    color: var(--mute);
    cursor: pointer;
  }
  summary:hover {
    color: var(--ink);
  }
  details p {
    max-width: 62ch;
    margin-top: 8px;
  }
  dl {
    display: grid;
    gap: 6px;
    max-width: 420px;
    margin: 12px 0;
  }
  dl div {
    display: grid;
    grid-template-columns: 130px 1fr;
    align-items: center;
    gap: 12px;
  }
  dd {
    display: flex;
    align-items: center;
    gap: 10px;
    font-variant-numeric: tabular-nums;
  }
  dd i {
    flex: none;
    height: 6px;
    border-radius: 3px;
    background: var(--g1);
    max-width: calc(100% - 56px);
  }
</style>
