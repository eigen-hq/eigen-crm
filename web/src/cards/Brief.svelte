<script lang="ts">
  // Two minutes before a meeting, on a phone, on the way there: when and
  // where, who comes, what was said last, what is owed on either side, and
  // what to come away with.
  import { ago, data, day, daysTo, say, t, time } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, dayOnly, hour, kinds, toCome } from "../api";
  import Change from "../parts/Change.svelte";
  import Mind from "../parts/Mind.svelte";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import Phone from "../parts/Phone.svelte";
  import Promise from "../parts/Promise.svelte";
  import { way } from "../way";

  let { input, done = false, changed }: { input: Record<string, any>; done?: boolean; /** Once it was moved or called off. */ changed?: () => void } = $props();
  // svelte-ignore state_referenced_locally
  const all = data(() => api.getMeeting({ id: input.momentId }), ["moment", "person", "promise", "fact"]);
  const v = $derived(all.value), m = $derived(v?.meeting);
  const points = $derived((input.points ?? v?.points ?? []) as string[]);
  let moment = $state(0), now = $state(Date.now());
  $effect(() => {
    const i = setInterval(() => (now = Date.now()), 30_000);
    return () => clearInterval(i);
  });
  const mins = $derived(m ? Math.round((new Date(m.at).getTime() - now) / 60_000) : 0);
  const soon = $derived(mins > 0 && mins < 100 ? t(`in ${mins} Minuten`, `in ${mins} minutes`) : mins <= 0 && mins > -60 ? t("läuft gerade", "going on now") : daysTo(m?.at ?? "") === 0 ? t("heute", "today") : day(m?.at ?? ""));
  /** The last talk is the one something was agreed in: said once. */
  const same = $derived(!!v?.agreed && v.agreed.momentId === v.last?.id);
  const join = $derived(!!v?.way?.includes("://"));
  const there = $derived(v?.way && !join ? way(v.way) : (v?.way ?? ""));
</script>

{#if v && m}
  <div class="top">
    <p class="at"><b>{dayOnly(m) ? day(m.at) : time(m.at)}</b><span>{#if input.companyId && m.title}<strong>{m.title}</strong>{/if}{dayOnly(m) ? hour(m) : soon}{#if m.place && !join}<small>{m.place}</small>{/if}</span></p>
    {#if there && !done}<a class="b" href={there} target="_blank" rel="noreferrer"><Icon name={join ? "out" : "map"} size={14} />{join ? t("Dazukommen", "Join") : t("Weg dorthin", "Directions")}</a>{/if}
    {#if v.phone && !done && mins < 180 && !dayOnly(m)}<Phone class="b" phone={v.phone} companyId={m.companyId!} company={m.company ?? ""} who={v.guests.find((g) => g.phone === v.phone)?.name}><Icon name="phone" size={14} />{t("Anrufen, wenn es später wird", "Call if you are late")}</Phone>{/if}
  </div>
  {#if m.companyId && !done}<Mind company={m.companyId} />{/if}
  {#if v.aim && !input.points}<p>{v.aim}</p>{/if}
  {#if points.length}
    <section>
      <h3>{t("Was du mitnehmen solltest", "What to get out of it")}</h3>
      <ol>{#each points as x, i (i)}<li><span class="nr" aria-hidden="true">{i + 1}</span><span>{x}</span></li>{/each}</ol>
    </section>
  {/if}
  {#if v.agreed}
    {@const a = v.agreed}
    <section>
      <h3>{t("Zuletzt vereinbart", "Agreed last")}</h3>
      <button class="last" onclick={() => (moment = a.momentId)}><Icon name={kinds[a.kind].icon} size={16} /><span>{a.text}<small><u class="lk">{say(kinds[a.kind].name)}, {ago(a.at)}</u>{#if same && v.last?.gist}: {v.last.gist}{/if}</small></span></button>
    </section>
  {/if}
  {#if v.guests.length}
    <section>
      <h3>{v.sure ? t("Wer kommt", "Who is coming") : t("Wen du dort kennst", "Who you know there")}</h3>
      <div class="who">
        {#each v.guests as g (g.id)}
          <div class="g">
            <Avatar name={g.name} size={36} />
            <p><b>{g.name}</b>{#if g.role}<small>{g.role}</small>{/if}{#if g.know}<span class="t2">{g.know}</span>{:else if g.new}<span class="t2">{t("Ihr kennt euch noch nicht.", "You have not met yet.")}</span>{/if}</p>
            {#if g.phone}<Phone class="b round" phone={g.phone} companyId={m.companyId!} company={m.company ?? ""} who={g.name} label={t(`${g.name} anrufen`, `Call ${g.name}`)}><Icon name="phone" size={16} /></Phone>{/if}
          </div>
        {/each}
      </div>
    </section>
  {/if}
  {#if v.last && !same}
    {@const l = v.last}
    <section>
      <h3>{t("Zuletzt", "Last time")}</h3>
      <button class="last" onclick={() => (moment = l.id)}><Icon name={kinds[l.kind].icon} size={16} /><span>{l.gist || l.title}<small><u class="lk">{say(kinds[l.kind].name)}, {ago(l.at)}</u></small></span></button>
    </section>
  {/if}
  {#if v.ours.length || v.theirs.length}
    <div class="owe">
      {#each [[v.ours, t("Das schulden wir ihnen", "What we owe them")], [v.theirs, t("Das schulden sie uns", "What they owe us")]] as const as [list, title] (title)}
        {#if list.length}<section><h3>{title}</h3><div class="rows">{#each list as x (x.id)}<Promise p={x} open={(id) => (moment = id)} />{/each}</div></section>{/if}
      {/each}
    </div>
  {/if}
  {#if !done && toCome(m)}<Change {m} {changed} />{/if}
{:else if !all.fault}<div class="wait" style:height="180px"></div>
{:else if points.length}<ol>{#each points as x, i (i)}<li><span class="nr">{i + 1}</span><span>{x}</span></li>{/each}</ol>{/if}
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}

<style>
  .top {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
  }
  .at {
    display: flex;
    flex: 1 1 200px;
    align-items: center;
    gap: 14px;
  }
  .at b {
    font-size: var(--t-num, 2rem);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    letter-spacing: var(--tr-t);
    line-height: 1.1;
  }
  .at span {
    display: grid;
    line-height: 1.35;
  }
  /* The card on the desk is named after the company: what it is about stands here. */
  .at strong {
    font-weight: 600;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  section {
    display: grid;
    gap: 10px;
  }
  h3 {
    color: var(--mute);
    font-size: var(--t-sm);
    font-weight: 500;
  }
  ol {
    display: grid;
    gap: 8px;
    max-width: 62ch;
  }
  li {
    display: flex;
    gap: 12px;
    line-height: 1.5;
  }
  .nr {
    flex: none;
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: var(--field);
    color: var(--t2);
    font-size: var(--t-cap);
    font-variant-numeric: tabular-nums;
  }
  .who {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
    gap: 14px;
  }
  .g {
    display: flex;
    align-items: flex-start;
    gap: 12px;
  }
  .g p {
    flex: 1;
    display: grid;
    min-width: 0;
    line-height: 1.4;
  }
  .g b {
    font-weight: 500;
  }
  .g :global(.b.round) {
    width: 44px;
    height: 44px;
  }
  .last {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    max-width: 66ch;
    margin: -6px -10px;
    padding: 6px 10px;
    border: 0;
    border-radius: 12px;
    background: none;
    text-align: left;
    line-height: 1.5;
  }
  .last:hover {
    background: var(--tint-ink);
  }
  .last :global(svg) {
    margin-top: 4px;
    color: var(--mute);
  }
  .last small {
    display: block;
  }
  .last u {
    text-decoration: none;
  }
  .owe {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
    gap: 14px 24px;
  }
</style>
