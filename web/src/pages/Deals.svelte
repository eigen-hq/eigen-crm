<script lang="ts">
  // How do we stand, and what do I do about it? The answer first, then all that is open as a stream, and below it the deals
  // that need somebody, those that are stuck first. A stage pressed in the stream shows its own.
  import { data, daysTo, here, list, money, num, say, t, tableURL } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import { first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, lastMonth, monthName, Num, open, round, span, stage, total, toward, yearly, type Deal, type Goal } from "../api";
  import { Moving } from "../moving.svelte";
  import Aside from "../parts/Aside.svelte";
  import Behind, { type Sum } from "../parts/Behind.svelte";
  import Coming from "../parts/Coming.svelte";
  import Due from "../parts/Due.svelte";
  import Flow from "../parts/Flow.svelte";
  import GoalSheet from "../parts/GoalSheet.svelte";
  import Lately from "../parts/Lately.svelte";
  import Money from "../parts/Money.svelte";
  import Sheets from "../parts/Sheets.svelte";
  import Target from "../parts/Target.svelte";
  import Whose from "../parts/Whose.svelte";
  import { whose } from "../whose.svelte";

  const all = data(() => api.listDeals(), ["deal", "moment", "proposal", "company"]);
  const outlook = data(() => api.getOutlook(whose.sub ? { owner: whose.sub } : {}), ["deal", "moment", "goal", "company"]);
  const o = $derived(outlook.value);
  const deals = $derived((all.value?.deals ?? []).filter((d) => !whose.sub || d.owner === whose.sub));
  const live = $derived(deals.filter(open)), sum = $derived(total(live)), blank = $derived(live.filter((d) => !d.amount));
  const who = $derived(whose.sub && whose.sub !== here.me?.person.sub ? first(here.team?.find((p) => p.sub === whose.sub)?.name ?? "") : "");
  const moving = new Moving();
  let behind = $state.raw<Sum>(), week = $state(false), aside = $state(false), goal = $state.raw<{ g?: Goal }>();
  let stand = $state(""), q = $state(""), whole = $state(false), taken = $state.raw<Deal>(), more = $state(12);
  const lift = (d?: Deal) => (taken = d);

  // What needs somebody: it is stuck, a step lies ready, or a day comes up. Everything else goes its way, and what has been
  // silent for months is no longer a matter of this week.
  const usual = (d: Deal) => o?.chances.find((c) => c.stage === d.stage);
  const most = $derived(Math.max(1, ...live.map((d) => (d.stuck && !d.silent ? Math.max(d.stuck, (usual(d)?.days ?? 0) * 1.2) : 0))));
  const rests = (d: Deal) => !!d.restUntil && daysTo(d.restUntil) > 0;
  // Money by its chance: where it is worth going first.
  const stake = (d: Deal) => yearly(d) * (d.percent ?? 0);
  const held = (d: Deal) => !rests(d) && !d.silent && (!!d.stuck || !!d.less?.length);
  // The heaviest that are stuck stand first; a long row of them does not hide who waits for an answer.
  const heavy = $derived(new Set(live.filter(held).sort((a, b) => stake(b) - stake(a)).slice(0, 5).map((d) => d.id)));
  const urge = (d: Deal) => (rests(d) ? 8 : d.silent ? 9 : heavy.has(d.id) ? 0 : d.nextId ? 1 : d.closeOn && daysTo(d.closeOn) >= 0 && daysTo(d.closeOn) < 8 ? 2 : d.ahead && daysTo(d.ahead) < 8 ? 3 : held(d) ? 4 : 8);
  const silent = $derived(live.filter((d) => d.silent && !rests(d)));
  const shown = $derived(
    live
      .filter((d) => (!stand || d.stage === stand) && (!q.trim() || `${d.company} ${d.title}`.toLowerCase().includes(q.trim().toLowerCase())))
      .sort((a, b) => urge(a) - urge(b) || stake(b) - stake(a)),
  );
  const now = $derived(shown.filter((d) => urge(d) < 8)), calm = $derived(shown.filter((d) => urge(d) >= 8));
  // A few more are no reason to fold them away, and whoever searches wants them all.
  const fold = $derived(!whole && !q.trim() && calm.length > 3 && now.length > 0);
  const rows = $derived((fold ? now : shown).slice(0, more));
  const pick = (s: string) => ((stand = s), (whole = false), (more = 12));
  const name = (sub?: string) => (here.team && here.team.length > 1 && !whose.sub ? here.team.find((p) => p.sub === sub)?.name : undefined);

  const g = $derived(o?.goal);
  const headline = $derived.by(() => {
    if (g) {
      const end = monthName(lastMonth(g.quarter)), aim = who ? t(`das Ziel von ${who}`, `${who}’s goal`) : whose.sub ? t("dein Ziel", "your goal") : t("das Ziel", "the goal");
      const to = who ? `zum Ziel von ${who}` : whose.sub ? "zu deinem Ziel" : "zum Ziel";
      if (g.won >= g.amount) return t(`${aim[0]!.toUpperCase()}${aim.slice(1)} bis Ende ${end} ist erreicht.`, `${aim[0]!.toUpperCase()}${aim.slice(1)} for the end of ${end} is reached.`);
      const { missing } = toward(g);
      if (!missing) return t(`Bis Ende ${end} ist ${aim} gut zu schaffen.`, `${aim[0]!.toUpperCase()}${aim.slice(1)} for the end of ${end} is well within reach.`);
      return t(`Bis Ende ${end} fehlen wahrscheinlich ${money(missing)} ${to}.`, `By the end of ${end}, ${who || "you"} will likely be ${money(missing)} short of ${whose.sub && !who ? "your" : "the"} goal.`);
    }
    if (o?.high) return o.low ? t(`${span(o)} im Jahr kommen wahrscheinlich dazu.`, `${span(o)} a year is likely to come on top.`) : t(`Bis zu ${round(o.high)} im Jahr können dazukommen.`, `Up to ${round(o.high)} a year could come on top.`);
    if (o?.once.high) return t(`Einmalig können bis zu ${round(o.once.high)} dazukommen.`, `Up to ${round(o.once.high)} may come in one time.`);
    return live.length ? (live.length === 1 ? t("Ein Geschäft ist offen.", "One deal is open.") : t(`${Num(live.length)} Geschäfte sind offen.`, `${Num(live.length)} deals are open.`)) : t("Gerade ist nichts offen.", "Nothing is open right now.");
  });
  // The last week in one line: how many of each.
  const lately = $derived.by(() => {
    const n = (what: string) => (o?.moved ?? []).filter((m) => m.what === what).length, fresh = n("new") + (o?.fresh ?? 0);
    return list([
      [n("won"), t("gewonnen", "won")], [n("lost"), t("abgesagt", "lost")], [n("on"), t("weiter", "moved on")], [n("slipped"), t("verschoben", "put off")], [n("amount"), t("mit anderem Betrag", "with another amount")], [fresh, t("neu", "new")],
    ].filter(([k]) => k).map(([k, w]) => `${num(k as number)} ${w}`));
  });
  const opened = () => (behind = { title: t("Alles, was offen ist", "All that is open"), lines: () => live.filter((d) => d.amount).map((d) => ({ d })) });
  // The goal of all is what one changes, whoever's the page shows.
  const aim = async () => (goal = { g: whose.sub ? (await api.getOutlook()).goal : g });
</script>

<div class="page">
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />
  {:else if !all.value || (!o && !outlook.fault)}
    <div class="head"><div class="wait" style:height="52px" style:width="min(640px, 90%)"></div><div class="wait" style:height="24px" style:width="min(480px, 70%)"></div></div>
    <div class="wait" style:height="330px"></div>
    <div class="two"><div class="wait" style:height="420px"></div><div class="wait" style:height="380px"></div></div>
  {:else}
    <header class="head">
      <Whose deals={all.value.deals} />
      <h1 class="headline" class:long={headline.length > 60}>{headline}</h1>
      {#if live.length || lately}
        <p class="lead">
          {#if live.length}{#if sum.year || sum.once}{t("Offen sind rund", "About")}{" "}<button class="lk" onclick={opened}><Money {...sum} />{t(".", "")}</button>{t("", " is open.")}{/if}{/if}
          {#if lately}{" "}<button class="lk" onclick={() => (week = true)}>{t("Seit letzter Woche", "Since last week")}</button>: {lately}.{/if}
          {#if !g && live.length}{" "}<button class="lk quiet" onclick={aim}>{t("Ein Ziel setzen", "Set a goal")}</button>{/if}
        </p>
      {/if}
      {#if g}<Target {g} {deals} open={(s) => (behind = s)} edit={aim} />{/if}
    </header>
    {#if live.length}
      <section class="card">
        <h2 class="ct"><Icon name="card" />{sum.year ? t("Was offen ist, auf ein Jahr gerechnet", "What is open, counted for a year") : t("Was offen ist", "What is open")}</h2>
        <Flow deals={live} picked={stand} {pick} {lift} drop={taken ? (s) => (void moving.to(taken!, s), lift()) : undefined} />
      </section>
      <div class="two">
        <section class="card">
          <div class="what"><h2 class="ct"><Icon name="ai" />{stand ? say(stage(stand)!.name) : now.length ? t("Was jetzt dran ist", "What is up now") : t("Offene Geschäfte", "Open deals")}{#if stand}<button class="b" onclick={() => pick("")}>{t("Alle zeigen", "Show all")}</button>{/if}</h2>
          {#if live.length > 15}<input class="in find" type="search" bind:value={q} placeholder={t("Firma oder Geschäft", "Company or deal")} aria-label={t("In den offenen Geschäften suchen", "Search the open deals")} />{/if}</div>
          <div class="list">
            {#each rows as d (d.id)}<Due {d} usual={usual(d)} {most} owner={name(d.owner)} twin={live.some((x) => x !== d && x.companyId === d.companyId)} {moving} {lift} />
            {:else}<p class="mute none">{q.trim() ? t("Dazu ist nichts offen.", "Nothing open for that.") : t("Hier steht gerade nichts.", "Nothing stands here right now.")}</p>{/each}
          </div>
          <div class="acts">
            {#if (fold ? now : shown).length > more}<button class="b" onclick={() => (more += 24)}>{t(`${(fold ? now : shown).length - more} weitere zeigen`, `Show ${(fold ? now : shown).length - more} more`)}</button>
            {:else if fold}<button class="b" onclick={() => ((whole = true), (more = Math.max(12, now.length + 12)))}>{t(`Und ${num(calm.length)}, bei denen gerade nichts ansteht`, `And ${num(calm.length)} with nothing to do right now`)}</button>{/if}
          </div>
          {#if silent.length > 2 && !stand && !q.trim()}<p class="aside t2">{t(`${num(silent.length)} sind seit Monaten still. Sie zählen kaum noch und stehen nur im Weg.`, `${num(silent.length)} have been silent for months. They hardly count any more and are only in the way.`)}{" "}<button class="lk" onclick={() => (aside = true)}>{t("Ansehen und ablegen", "Look at them and put them aside")}</button></p>{/if}
          {#if stand && shown.some((d) => d.amount)}<p class="sum"><span>{t("Zusammen", "Together")}</span><b><Money {...total(shown)} exact /></b></p>{/if}
        </section>
        {#if o?.coming.some((c) => c.sure || c.high || c.once.high)}<Coming {o} {deals} open={(s) => (behind = s)} />
        {:else if blank.length}
          <section class="card">
            <h2 class="ct"><Icon name="card" />{t("Was im Monat wahrscheinlich hereinkommt", "What is likely to come in each month")}</h2>
            <p class="t2">{t("Hier steht Monat für Monat, womit ihr rechnen könnt. Dafür brauche ich von einem offenen Geschäft, was es wert ist.", "This shows month by month what you can count on. For that I need to know what one open deal is worth.")}</p>
            <div class="rows">{#each blank.slice(0, 4) as d (d.id)}<button class="row" onclick={() => (moving.edit = d)}><Avatar name={d.company} company size={32} web={d.web} /><span class="mid"><b class="cut">{d.company}</b><small class="cut">{d.title}</small></span><small>{t("Wert eintragen", "Add its worth")}</small></button>{/each}</div>
          </section>
        {/if}
      </div>
    {:else if whose.sub}
      <section class="card"><Empty mood="neutral" title={who ? t(`Bei ${who} ist gerade nichts offen.`, `Nothing is open with ${who} right now.`) : t("Bei dir ist gerade nichts offen.", "Nothing is open with you right now.")} text={t("Was gewonnen wurde und was nicht, steht im Rückblick.", "What was won and what was not is in the look back.")}><button class="b p" onclick={() => (whose.sub = "")}>{t("Alle im Team ansehen", "See all of the team")}</button></Empty></section>
    {:else}
      <section class="card"><Empty mood="think" title={t("Wen möchtest du gewinnen?", "Who do you want to win?")} text={t("Sag mir, wer gut zu euch passt. Ich suche passende Firmen und bereite die erste Ansprache vor.", "Tell me who fits you well. I will look for companies and prepare the first approach.")}><a class="b p" href="/find">{t("Neue Kunden finden", "Find new customers")}</a></Empty></section>
      {#if o?.coming.some((c) => c.sure)}<Coming {o} {deals} open={(s) => (behind = s)} />{/if}
    {/if}
    {#if all.value.deals.length}<p class="along"><a class="lk" href={tableURL("exportDeals", {})}>{t("Alle Geschäfte als Excel mitnehmen", "Export all deals to Excel")}</a></p>{/if}
  {/if}
</div>
{#if behind}<Behind sum={behind} onclose={() => (behind = undefined)} />{/if}
{#if week && o}<Lately {o} onclose={() => (week = false)} />{/if}
{#if goal}<GoalSheet g={goal.g} onclose={() => (goal = undefined)} />{/if}
{#if aside}<Aside deals={silent} onclose={() => (aside = false)} />{/if}
<Sheets {moving} />

<style>
  .along {
    padding: 24px 8px 0;
  }
  .two {
    display: grid;
    grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr);
    gap: var(--s3);
    align-items: start;
  }
  .aside {
    margin-top: 14px;
    line-height: 1.5;
  }
  :is(.lead, .aside) .lk {
    display: inline;
    padding: 0;
    border: 0;
    background: none;
    font: inherit;
    text-align: start;
  }
  .lead .quiet {
    color: var(--mute);
    text-decoration: underline var(--hl3);
    text-underline-offset: 4px;
  }
  .what {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 16px;
    margin-bottom: 10px;
  }
  .what h2 {
    margin: 0;
  }
  .find {
    flex: 0 1 240px;
    height: 34px;
    min-height: 0;
  }
  .list {
    container: deals / inline-size;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 2px;
    margin: 0 -12px;
  }
  .none {
    padding: 4px 12px;
  }
  .acts:not(:empty) {
    margin-top: 10px;
  }
  .sum {
    display: flex;
    justify-content: space-between;
    gap: 16px;
    padding-top: 14px;
    margin-top: 12px;
    border-top: 1px solid var(--hl3);
  }
  .sum b {
    font-weight: 600;
  }
  .row b {
    font-weight: 500;
  }
  .row .mid {
    display: grid;
    min-width: 0;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .ct .b {
    height: 28px;
    margin-block: -2px;
  }
  @container sheet (max-width: 900px) {
    .two {
      grid-template-columns: minmax(0, 1fr);
    }
    .find {
      flex: 1 1 100%;
      height: 40px;
    }
  }
</style>
