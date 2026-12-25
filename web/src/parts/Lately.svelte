<script lang="ts">
  // What moved since last week, each with the way it went, and what stands
  // still for longer than usual.
  import { ago, day, daysTo, say, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { stage, stages, type Outlook } from "../api";
  let { o }: { o: Outlook } = $props();
  const most = $derived(Math.max(1, ...o.stuck.map((s) => Math.max(s.days, s.usual * 1.2))));
  const place = (s: string) => stages.findIndex((x) => x.id === s);
</script>

<div class="stack">
  <section class="card">
    <h2 class="ct"><Icon name="past" />{t("Seit letzter Woche", "Since last week")}</h2>
    {#if o.moved.length}
      <div class="rows">
        {#each o.moved.slice(0, 6) as m (m.deal.id)}
          {@const to = place(m.deal.stage)}
          {@const from = m.from ? place(m.from) : -1}
          <a class="row" href="/companies/{m.deal.companyId}">
            <Avatar name={m.deal.company} company size={32} web={m.deal.web} />
            <span class="mid"><b class="cut">{m.deal.company}</b><small>{m.from ? `${say(stage(m.from)!.name)}, ${t("jetzt", "now")} ${say(stage(m.deal.stage)!.name)}` : t(`Neu: ${say(stage(m.deal.stage)!.name)}`, `New: ${say(stage(m.deal.stage)!.name)}`)}</small></span>
            <span class="way" class:lost={m.deal.stage === "lost"} aria-hidden="true">{#each stages.slice(0, 5) as s, k (s.id)}<i class:was={m.deal.stage !== "lost" && k <= from} class:new={m.deal.stage !== "lost" && k > from && k <= to}></i>{/each}</span>
          </a>
        {/each}
      </div>
    {:else}<p class="t2">{t("In den letzten sieben Tagen hat sich nichts bewegt.", "Nothing has moved in the last seven days.")}</p>{/if}
  </section>
  <section class="card">
    <h2 class="ct"><Icon name="clock" />{t("Was feststeckt", "What is stuck")}</h2>
    {#if o.stuck.length}
      <ul>
        {#each o.stuck.slice(0, 6) as s (s.deal.id)}
          {@const due = s.deal.closeOn && daysTo(s.deal.closeOn) < 0}
          <li>
            <a href="/companies/{s.deal.companyId}">
              <span class="hd"><b class="cut">{s.deal.company}</b><small>{due ? t(`Entscheidung war ${day(s.deal.closeOn!)}`, `Decision was due ${day(s.deal.closeOn!)}`) : t(`seit ${s.days} Tagen`, `for ${s.days} days`)}</small></span>
              <span class="bar" aria-hidden="true"><i style:width="{(s.days / most) * 100}%"></i><u style:left="{(s.usual / most) * 100}%"></u></span>
              <small>{say(stage(s.deal.stage)!.name)}{t(`, sonst sind es ${s.usual} Tage.`, `, usually ${s.usual} days.`)}{#if s.deal.next}{" "}{t("Bereit:", "Ready:")} {s.deal.next}{:else if s.deal.lastAt}{" "}{t(`Letzter Kontakt ${ago(s.deal.lastAt)}.`, `Last contact ${ago(s.deal.lastAt)}.`)}{/if}</small>
            </a>
          </li>
        {/each}
      </ul>
    {:else}<p class="t2">{t("Nichts. Alles ist so schnell unterwegs wie sonst.", "Nothing. Everything moves as fast as usual.")}</p>{/if}
  </section>
</div>

<style>
  .row .mid {
    display: grid;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .way {
    display: grid;
    grid-template-columns: repeat(5, 9px);
    gap: 3px;
  }
  .way i {
    height: 6px;
    border-radius: 3px;
    background: var(--field);
  }
  .way .was {
    background: color-mix(in oklch, var(--ink) 36%, transparent);
  }
  .way .new {
    background: var(--g1);
  }
  ul {
    display: grid;
    gap: 6px;
    margin: 0 -12px;
  }
  li a {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 6px;
    padding: 8px 12px;
    border-radius: var(--r-md);
    line-height: 1.4;
  }
  li a:hover {
    background: var(--tint-ink);
  }
  .hd {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 0 12px;
  }
  .hd small {
    color: var(--t2);
  }
  .bar {
    position: relative;
    height: 8px;
    border-radius: 0 4px 4px 0;
    background: var(--field);
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: 0 4px 4px 0;
    background: color-mix(in oklch, var(--ink) 46%, transparent);
  }
  .bar u {
    position: absolute;
    top: -3px;
    bottom: -3px;
    width: 2px;
    border-radius: 1px;
    background: var(--ink);
    box-shadow: 0 0 0 1.5px var(--surface);
  }
</style>
