<script lang="ts">
  // How do we stand? First the answer, then the pictures: what comes in, what
  // moved, what is open, what was won and lost. Then each open deal by its stage.
  import { ago, data, day, daysTo, Doing, money, say, t, tableURL, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, Num, open, round, some, stages, yearly, type Deal } from "../api";
  import Amount from "../parts/Amount.svelte";
  import Closed from "../parts/Closed.svelte";
  import Coming from "../parts/Coming.svelte";
  import DealSheet from "../parts/DealSheet.svelte";
  import Flow from "../parts/Flow.svelte";
  import Lately from "../parts/Lately.svelte";
  import Months from "../parts/Months.svelte";
  import Reason from "../parts/Reason.svelte";

  const all = data(() => api.listDeals(), ["deal", "moment", "proposal", "company"]);
  const outlook = data(() => api.getOutlook(), ["deal", "moment"]);
  const o = $derived(outlook.value);
  const deals = $derived(all.value?.deals ?? []);
  const live = $derived(deals.filter(open));
  const sum = $derived(live.reduce((n, d) => n + yearly(d), 0));
  const cooling = $derived(live.filter((d) => (d.warmth === "cooling" || d.warmth === "cold") && !(d.restUntil && daysTo(d.restUntil) > 0)));
  const close = $derived(live.filter((d) => d.stage === "offer").sort((a, b) => yearly(b) - yearly(a))[0]);
  const won = $derived(deals.filter((d) => d.stage === "won").sort((a, b) => b.stageAt.localeCompare(a.stageAt))), lost = $derived(deals.filter((d) => d.stage === "lost"));
  // What there is to show: amounts to reckon with, and something that was won.
  const worth = $derived(!!o?.coming.some((c) => c.sure || c.high)), past = $derived(!!o?.months.some((m) => m.wins));
  const blank = $derived(live.filter((d) => !d.amount));
  let ask = $state.raw<Deal>();
  let edit = $state.raw<Deal>(), drag = $state<Deal>(), over = $state("");
  const doing = new Doing();
  const move = (d: Deal, to: Deal["stage"]) =>
    d.stage === to
      ? undefined
      : doing.do(async () => {
          await api.updateDeal({ id: d.id, stage: to });
          if (to === "lost") ask = d;
          else tell(to === "won" ? t(`${d.company} ist gewonnen. Glückwunsch.`, `${d.company} is won. Congratulations.`) : t(`${d.company} steht jetzt bei „${say(stages.find((s) => s.id === to)!.name)}“.`, `${d.company} now stands at “${say(stages.find((s) => s.id === to)!.name)}”.`), { undo: true });
        });
  const lately = (d: Deal) =>
    d.restUntil && daysTo(d.restUntil) > 0
      ? t(`Ruht bis ${day(d.restUntil)}`, `Rests until ${day(d.restUntil)}`)
      : d.closeOn && d.stage === "offer"
        ? daysTo(d.closeOn) < 0 ? t(`Entscheidung war ${day(d.closeOn)}`, `Decision was due ${day(d.closeOn)}`) : t(`Entscheidung ${day(d.closeOn)}`, `Decision ${day(d.closeOn)}`)
        : d.lastAt ? (d.lastDir === "them" ? t(`Schrieb ${ago(d.lastAt)}`, `Wrote ${ago(d.lastAt)}`) : t(`Kontakt ${ago(d.lastAt)}`, `Contact ${ago(d.lastAt)}`)) : t("Noch kein Kontakt", "No contact yet");
</script>

{#snippet menu(d: Deal)}
  <Menu class="dots" label={t(`Mehr zu ${d.company}`, `More about ${d.company}`)} items={[...stages.filter((s) => s.id !== d.stage).map((s) => ({ label: say(s.name), press: () => void move(d, s.id) })), "-", { label: t("Ändern", "Change"), press: () => (edit = d) }]}><Icon name="dots" size={16} /></Menu>
{/snippet}

{#snippet soon()}
  <section class="card">
    <h2 class="ct"><Icon name="card" />{t("Was wahrscheinlich hereinkommt", "What is likely to come in")}</h2>
    <p class="t2">{t("Hier steht Monat für Monat, womit ihr rechnen könnt. Dafür brauche ich von einem offenen Geschäft, was es wert ist.", "This shows month by month what you can count on. For that I need to know what one open deal is worth.")}</p>
    <div class="rows">{#each blank.slice(0, 4) as d (d.id)}<button class="row" onclick={() => (edit = d)}><Avatar name={d.company} company size={32} web={d.web} /><span class="mid"><b class="cut">{d.company}</b><small class="cut">{d.title}</small></span><small>{t("Wert eintragen", "Add its worth")}</small></button>{/each}</div>
  </section>
{/snippet}

<div class="page">
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />
  {:else if !all.value}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="360px"></div>
  {:else}
    <header class="head">
      <h1 class="headline">{o?.high ? (o.low ? t(`${round(o.low)} bis ${round(o.high)} im Jahr kommen wahrscheinlich dazu.`, `${round(o.low)} to ${round(o.high)} a year are likely to come on top.`) : t(`Bis zu ${round(o.high)} im Jahr können dazukommen.`, `Up to ${round(o.high)} a year may come on top.`)) : live.length && !sum ? (live.length === 1 ? t("Ein Geschäft ist offen.", "One deal is open.") : t(`${Num(live.length)} Geschäfte sind offen.`, `${Num(live.length)} deals are open.`)) : live.length ? t(`Rund ${round(sum)} im Jahr sind offen.`, `About ${round(sum)} a year is open.`) : t("Gerade ist nichts offen.", "Nothing is open right now.")}</h1>
      {#if live.length}
        <p class="lead">
          {#if o?.high}{t(`Offen sind rund ${round(sum)}.`, `About ${round(sum)} is open.`)}{" "}{/if}{#if close}{t("Am nächsten dran ist ", "Closest to a yes is ")}<a class="lk" href="/companies/{close.companyId}">{close.company}</a>{t(".", ".")}{/if}
          {#if cooling.length}{" "}{cooling.length === 1 ? t(`${cooling[0]!.company} kühlt ab.`, `${cooling[0]!.company} is cooling down.`) : t(`${Num(cooling.length)} kühlen ab.`, `${Num(cooling.length)} are cooling down.`)}{/if}
        </p>
      {/if}
    </header>
    {#if o && (worth || live.length)}
      <div class="stand">
        {#if worth}<Coming {o} />{:else}{@render soon()}{/if}
        <Lately {o} />
      </div>
    {/if}
    {#if live.length}<section class="card"><Flow deals={live} /></section>{/if}
    {#if won.length || lost.length}
      <div class="past">
        {#if o && past}<Months {o} />{/if}
        {#if won.length}<Closed deals={won} won {o} {menu} reason={(d) => (ask = d)} />{/if}
        {#if lost.length}<Closed deals={lost} won={false} {o} {menu} reason={(d) => (ask = d)} />{/if}
      </div>
    {:else if live.length}
      <p class="mute later">{t("Sobald die ersten Geschäfte entschieden sind, steht hier, was ihr Monat für Monat gewinnt und woran es lag.", "Once the first deals are decided, this shows what you win month by month, and what decided it.")}</p>
    {/if}
    {#if live.length}
      <div class="board">
        {#each stages.slice(0, 4) as s (s.id)}
          {@const here = live.filter((d) => d.stage === s.id)}
          <section class="lane" class:over={over === s.id} class:none={!here.length} aria-label={say(s.name)} role="group"
            ondragover={(e) => drag && (e.preventDefault(), (over = s.id))} ondragleave={() => (over = "")} ondrop={(e) => (e.preventDefault(), (over = ""), drag && move(drag, s.id), (drag = undefined))}>
            <h2>{say(s.name)} <span class="mute">{here.length || ""}</span></h2>
            {#each here as d (d.id)}
              <article class="deal" draggable="true" ondragstart={(e) => ((drag = d), e.dataTransfer?.setData("text/plain", d.company))} ondragend={() => ((drag = undefined), (over = ""))} class:lift={drag?.id === d.id}>
                <a href="/companies/{d.companyId}" draggable="false">
                  <span class="hd"><Avatar name={d.company} company size={28} web={d.web} /><b class="cut">{d.company}</b></span>
                  <span class="t2">{d.title}</span>
                  <span class="ft"><Amount amount={d.amount} per={d.per} /><small class:hot={d.lastDir === "them" || (d.closeOn && daysTo(d.closeOn) < 0)}>{lately(d)}</small></span>
                </a>
                {@render menu(d)}
                {#if d.next}<a class="next" href="/"><Icon name="ai" size={14} /><span class="cut">{d.next}</span></a>{/if}
              </article>
            {/each}
          </section>
        {/each}
      </div>
    {:else}
      <section class="card"><Empty mood="think" title={t("Wen möchtest du gewinnen?", "Whom do you want to win?")} text={t("Sag mir, wer gut zu euch passt. Ich suche passende Firmen und bereite die erste Ansprache vor.", "Tell me who fits you well. I look for companies and prepare the first approach.")}><a class="b p" href="/find">{t("Neue Kunden finden", "Find new customers")}</a></Empty></section>
    {/if}
    {#if deals.length}<p class="along"><a class="lk" href={tableURL("exportDeals", {})}>{t("Alle Geschäfte als Excel mitnehmen", "Take all deals along as Excel")}</a></p>{/if}
  {/if}
</div>
{#if edit}<DealSheet deal={edit} company={edit.companyId} onclose={() => (edit = undefined)} />{/if}
{#if ask}<Reason deal={ask} onclose={() => (ask = undefined)} />{/if}

<style>
  .along {
    padding: 24px 8px 0;
  }
  .stand {
    display: grid;
    grid-template-columns: minmax(0, 1.5fr) minmax(0, 1fr);
    gap: var(--s3);
    align-items: start;
  }
  .past {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr));
    gap: var(--s3);
    align-items: start;
  }
  .later {
    padding: 0 8px;
  }
  .board {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: var(--s3);
    margin-top: var(--s3);
  }
  .lane {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    align-content: start;
    gap: 8px;
    min-height: 160px;
    padding: 4px;
    margin: -4px;
    border-radius: calc(var(--r-md) + 4px);
    transition: background var(--d1) var(--ease);
  }
  .lane.over {
    background: var(--tint2);
  }
  h2:not(.ct) {
    padding: 4px 8px;
    font-size: var(--t-sm);
    font-weight: 500;
    color: var(--t2);
  }
  .deal {
    position: relative;
    border-radius: var(--r-md);
    background: var(--surface);
    transition: opacity var(--d1) var(--ease), transform var(--d2) var(--ease);
  }
  :global(:root[data-lv]) .deal {
    background: var(--shade);
  }
  .lift {
    opacity: 0.4;
  }
  .deal > a:first-child {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 8px;
    padding: 14px;
    line-height: 1.4;
  }
  .deal:hover {
    background: var(--tint2) !important;
  }
  .hd {
    display: flex;
    align-items: center;
    gap: 10px;
    padding-right: 24px;
  }
  .hd b,
  .row b {
    font-weight: 500;
  }
  .ft {
    display: grid;
    gap: 2px;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .hot {
    color: var(--ink);
  }
  .deal :global(.m) {
    position: absolute;
    top: 14px;
    right: 8px;
  }
  .page :global(.dots) {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: var(--mute);
  }
  .page :global(.dots:hover) {
    background: var(--field);
    color: var(--ink);
  }
  .next {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 14px;
    border-top: 1px solid var(--hl);
    font-size: var(--t-sm);
  }
  .next:hover {
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .row .mid {
    display: grid;
    min-width: 0;
  }
  @container sheet (max-width: 900px) {
    .stand {
      grid-template-columns: minmax(0, 1fr);
    }
    .board {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--s5);
    }
    .lane {
      min-height: 0;
    }
    .lane.none {
      display: none;
    }
  }
</style>
