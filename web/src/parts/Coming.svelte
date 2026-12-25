<script lang="ts">
  // What is likely to come in, month by month: what customers pay already,
  // and on top the range the open deals bring. The month one picks shows the
  // deals behind it.
  import { say, shortDay, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { round, stage, type Outlook } from "../api";
  import Amount from "./Amount.svelte";
  import Bars from "./Bars.svelte";
  let { o }: { o: Outlook } = $props();
  const name = (m: string, long = true) => new Intl.DateTimeFormat(t("de-DE", "en-GB"), { month: long ? "long" : "short", timeZone: "UTC" }).format(new Date(`${m}-15T12:00:00Z`)).replace(".", "");
  const range = (low: number, high: number) => (low ? t(`${round(low)} bis ${round(high)}`, `${round(low)} to ${round(high)}`) : t(`bis zu ${round(high)}`, `up to ${round(high)}`));
  let picked = $state(""), all = $state(false);
  // The month with the most to decide is open at first.
  const month = $derived(o.coming.find((c) => c.month === picked) ?? [...o.coming].sort((a, b) => b.deals.length - a.deals.length)[0]!);
  const deals = $derived([...month.deals].sort((a, b) => a.on.localeCompare(b.on)));
  // Closed, the ones that weigh most show.
  const few = $derived(deals.length > 4 ? month.deals.slice(0, 4).sort((a, b) => a.on.localeCompare(b.on)) : deals);
  const learned = $derived(o.chances.some((c) => c.learned));
</script>

<section class="card">
  <h2 class="ct"><Icon name="card" />{t("Was wahrscheinlich hereinkommt", "What is likely to come in")}</h2>
  <Bars
    label={t("Was wahrscheinlich hereinkommt, nach Monaten", "What is likely to come in, by month")}
    bars={o.coming.map((c) => ({
      key: c.month,
      label: name(c.month, false),
      says: `${name(c.month)}: ${[c.sure ? t(`${round(c.sure)} von Kunden`, `${round(c.sure)} from customers`) : "", c.high ? t(`dazu ${range(c.low, c.high)}`, `on top ${range(c.low, c.high)}`) : ""].filter(Boolean).join(", ") || t("noch nichts", "nothing yet")}`,
      parts: [{ value: c.sure, look: "base" }, { value: c.low, look: "sure" }, { value: c.high - c.low, look: "maybe" }],
    }))}
    picked={month.month}
    pick={(m) => ((picked = m), (all = false))}
  />
  <p class="k small">
    {#if o.coming.some((c) => c.sure)}<span><i class="base"></i>{t("zahlen Kunden schon", "customers pay already")}</span>{/if}
    {#if o.coming.some((c) => c.low)}<span><i class="sure"></i>{t("kommt fast sicher dazu", "almost surely on top")}</span>{/if}
    {#if o.coming.some((c) => c.high)}<span><i class="maybe"></i>{t("wenn es gut läuft", "if it goes well")}</span>{/if}
  </p>
  <h3>{deals.length ? t(`Was sich im ${name(month.month)} entscheidet`, `What is decided in ${name(month.month)}`) : t(`Im ${name(month.month)} steht noch keine Entscheidung an.`, `No decision is due in ${name(month.month)} yet.`)}</h3>
  <div class="rows">
    {#each all ? deals : few as d (d.id)}
      <a class="row" href="/companies/{d.companyId}">
        <Avatar name={d.company} company size={32} web={d.web} />
        <span class="mid"><b class="cut">{d.company}</b><small>{d.said ? t(`Entscheidung ${shortDay(d.on)}`, `Decision ${shortDay(d.on)}`) : t(`gegen ${shortDay(d.on)}`, `around ${shortDay(d.on)}`)}</small></span>
        <span class="r"><Amount amount={d.amount} per={d.per} /><small>{t(`zu ${d.percent} %`, `${d.percent}% likely`)}</small></span>
      </a>
    {/each}
  </div>
  {#if month.more && (all || deals.length <= 4)}<p class="mute small">{t(`Und ${month.more} kleinere.`, `And ${month.more} smaller ones.`)}</p>{/if}
  {#if deals.length > 4 && !all}<button class="b" onclick={() => (all = true)}>{t(`Alle ${deals.length} zeigen`, `Show all ${deals.length}`)}</button>{/if}
  <details>
    <summary>{t("Wie ich rechne", "How I reckon")}</summary>
    <p>{learned ? t(`Aus euren eigenen abgeschlossenen Geschäften der letzten zwei Jahre: wie viele von dort aus gewonnen wurden und wie lange das dauerte.`, `From your own closed deals of the last two years: how many were won from there, and how long it took.`) : t("Noch mit üblichen Werten. Sobald acht Geschäfte abgeschlossen sind, rechne ich mit euren eigenen.", "With usual values for now. Once eight deals are closed, I reckon with your own.")} {t("In acht von zehn Fällen liegt das Ergebnis in der Spanne.", "In eight of ten cases the result lies within the range.")}</p>
    <dl>{#each o.chances as c (c.stage)}<div><dt>{say(stage(c.stage)!.name)}</dt><dd><i style:width="{c.percent}%"></i><b>{c.percent} %</b></dd></div>{/each}</dl>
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
  h3 {
    margin: 22px 0 6px;
    font-size: var(--t-body);
    font-weight: 500;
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
