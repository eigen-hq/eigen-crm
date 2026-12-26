<script lang="ts">
  // What was won and what was not, month by month and beside what was expected, what decided it, where customers come from
  // and who has left again.
  import { data, day, here, money, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import { first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, monthName, span, type Outlook } from "../api";
  import { Moving } from "../moving.svelte";
  import Amount from "../parts/Amount.svelte";
  import Behind, { type Sum } from "../parts/Behind.svelte";
  import Closed from "../parts/Closed.svelte";
  import Dots from "../parts/Dots.svelte";
  import Money from "../parts/Money.svelte";
  import Months from "../parts/Months.svelte";
  import Sheets from "../parts/Sheets.svelte";
  import Whose from "../parts/Whose.svelte";
  import Years from "../parts/Years.svelte";
  import { whose } from "../whose.svelte";

  const all = data(() => api.listDeals(), ["deal", "moment", "company"]);
  const outlook = data(() => api.getOutlook(whose.sub ? { owner: whose.sub } : {}), ["deal", "moment", "company"]);
  const o = $derived(outlook.value);
  const deals = $derived((all.value?.deals ?? []).filter((d) => !whose.sub || d.owner === whose.sub));
  const late = (stage: string) => deals.filter((d) => d.stage === stage).sort((a, b) => b.stageAt.localeCompare(a.stageAt));
  const won = $derived(late("won")), lost = $derived(late("lost"));
  const moving = new Moving();
  let behind = $state.raw<Sum>();
  const m = $derived(o?.months.at(-1)), said = $derived(m?.before?.year.high ? m.before.year : undefined);
  const who = $derived(whose.sub && whose.sub !== here.me?.person.sub ? first(here.team?.find((p) => p.sub === whose.sub)?.name ?? "") : "");
  const headline = $derived.by(() => {
    if (!m) return "";
    const name = monthName(m.month), habt = who ? t(`hat ${who}`, `${who} has`) : whose.sub ? t("hast du", "you have") : t("habt ihr", "you have");
    if (m.won) return t(`Im ${name} ${habt} ${money(m.won)} im Jahr gewonnen.`, `In ${name} ${habt} won ${money(m.won)} a year.`);
    if (m.once) return t(`Im ${name} ${habt} einmalig ${money(m.once)} gewonnen.`, `In ${name} ${habt} won ${money(m.once)} one time.`);
    return t(`Im ${name} ist noch nichts gewonnen.`, `Nothing is won in ${name} yet.`);
  });
  // The deals that run, all or those that came one way.
  const running = (title: string, came?: string) =>
    (behind = { title, lines: async () => (await api.listDeals({ running: true, ...(whose.sub ? { owner: whose.sub } : {}) })).deals.filter((d) => d.amount && d.per !== "once" && (came === undefined || (d.came ?? "") === came)).map((d) => ({ d })) });
  const most = $derived(Math.max(1, ...(o?.sources ?? []).map((s) => s.won)));
  const way = (s: Outlook["sources"][number]) => s.came || t("Weiß noch niemand", "Nobody knows yet");
  const some = $derived(!!o && (won.length || lost.length || o.gone.length || o.sources.length || o.months.some((x) => x.wins || x.lost)));
</script>

<div class="page">
  {#if (all.fault && !all.value) || (outlook.fault && !o)}<Fault fault={(all.fault ?? outlook.fault)!} again={() => (all.again(), outlook.again())} />
  {:else if !all.value || !o}
    <div class="head"><div class="wait" style:height="52px" style:width="min(640px, 90%)"></div><div class="wait" style:height="24px" style:width="min(480px, 70%)"></div></div>
    <div class="past"><div class="wait" style:height="420px"></div><div class="wait" style:height="420px"></div></div>
  {:else}
    <header class="head">
      <Whose deals={all.value.deals} />
      <h1 class="headline">{some ? headline : t("Hier steht bald, was ihr gewinnt.", "What you win will soon stand here.")}</h1>
      {#if some}
        <p class="lead">
          {#if said}{t(`Erwartet waren ${span(said)}.`, `Expected were ${span(said)}.`)}{" "}{/if}{#if o.pays.year}{who ? t(`Die Kunden von ${who} zahlen heute`, `${who}’s customers pay`) : whose.sub ? t("Deine Kunden zahlen heute", "Your customers pay") : t("Eure Kunden zahlen heute", "Your customers pay")}{" "}<button class="lk" onclick={() => running(t("Das zahlen Kunden heute", "What customers pay today"))}><Money year={o.pays.year} once={0} exact /></button>{t(".", " now.")}{/if}
        </p>
      {/if}
    </header>
    {#if !some}
      <section class="card"><Empty mood="think" title={t("Noch ist nichts entschieden.", "Nothing is decided yet.")} text={t("Sobald die ersten Geschäfte entschieden sind, steht hier, was ihr Monat für Monat gewinnt und woran es lag.", "Once the first deals are decided, this shows what you win month by month, and what decided it.")}><a class="b p" href="/deals">{t("Zu den offenen Geschäften", "To the open deals")}</a></Empty></section>
    {:else}
      <div class="past">
        <div class="stack">
          {#if o.years?.last.wins}<Years y={o.years} />{/if}
          {#if o.months.some((x) => x.wins || x.before)}<Months {o} />{/if}
          {#if won.length || o.why.some((w) => w.won)}<Closed deals={won} won {o} {moving} />{/if}
          {#if o.gone.length}
            <section class="card">
              <h2 class="ct"><Icon name="past" />{t("Waren Kunden, und warum nicht mehr", "Were customers, and why no longer")}</h2>
              <div class="rows">
                {#each o.gone as d (d.id)}
                  <div class="row">
                    <a class="ln" href="/companies/{d.companyId}"><Avatar name={d.company} company size={32} web={d.web} /><span class="mid"><b class="cut">{d.company}</b><small>{d.leftWhy || t("Grund unbekannt", "Reason unknown")}, {t(`bis ${day(d.runsUntil!)}`, `until ${day(d.runsUntil!)}`)}</small></span><Amount amount={d.amount} per={d.per} /></a>
                    <Dots {d} {moving} />
                  </div>
                {/each}
              </div>
            </section>
          {/if}
        </div>
        <div class="stack">
          {#if o.sources.some((s) => s.came)}
            <section class="card">
              <h2 class="ct"><Icon name="globe" />{t("Wie Kunden zu euch kommen", "How customers come to you")}</h2>
              <div class="from">
                {#each o.sources as s (s.came)}
                  <button class:none={!s.came} disabled={!s.pays.year} onclick={() => running(s.came ? t(`Gekommen über: ${s.came}`, `Came by: ${s.came}`) : way(s), s.came)}>
                    <span class="nm">{way(s)}</span>
                    <i aria-hidden="true"><u style:width="{(s.won / most) * 100}%"></u><u class="still" style:width="{(s.still / most) * 100}%"></u></i>
                    <small>{s.still === s.won ? t(`${s.won} gewonnen, alle noch da`, `${s.won} won, all still here`) : t(`${s.won} gewonnen, ${s.still} noch da`, `${s.won} won, ${s.still} still here`)}</small>
                    <b><Money {...s.pays} exact /></b>
                  </button>
                {/each}
              </div>
            </section>
          {/if}
          {#if lost.length || o.why.some((w) => !w.won)}<Closed deals={lost} won={false} {o} {moving} />{/if}
        </div>
      </div>
    {/if}
  {/if}
</div>
{#if behind}<Behind sum={behind} onclose={() => (behind = undefined)} />{/if}
<Sheets {moving} />

<style>
  .past {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--s3);
    align-items: start;
  }
  .lead .lk {
    display: inline;
    padding: 0;
    border: 0;
    background: none;
    font: inherit;
  }
  .from {
    display: grid;
    gap: 2px;
    margin: 0 -10px;
  }
  .from button {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    gap: 4px 12px;
    padding: 8px 10px;
    border: 0;
    border-radius: 10px;
    background: none;
    color: inherit;
    text-align: left;
  }
  .from button:hover:enabled {
    background: var(--tint-ink);
  }
  .from i {
    position: relative;
    grid-column: 1 / -1;
    grid-row: 2;
    height: 10px;
  }
  .from u {
    position: absolute;
    inset: 0 auto 0 0;
    border-radius: 0 4px 4px 0;
    background: color-mix(in oklch, var(--g1) 24%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--g1) 70%, transparent);
  }
  .from .still {
    background: var(--g1);
    box-shadow: none;
  }
  .from .none u {
    background: color-mix(in oklch, var(--ink) 22%, transparent);
    box-shadow: none;
  }
  .from .none .nm {
    color: var(--t2);
  }
  .from b {
    grid-row: 1;
    grid-column: 2;
    font-variant-numeric: tabular-nums;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .ln {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  .mid {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  @container sheet (max-width: 900px) {
    .past {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
