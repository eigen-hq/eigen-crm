<script lang="ts">
  // One question to everything that was ever said, answered per company, and
  // kept true from then on.
  import { data, Doing, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import type { Part } from "../parts/WriteMany.svelte";
  import WriteManySheet from "../parts/WriteManySheet.svelte";
  const all = data(() => api.listQuestions(), ["question", "fact"]);
  const list = $derived(all.value?.questions ?? []);
  let ask = $state(""), moment = $state(0);
  const doing = new Doing();
  let write = $state.raw<{ title: string; part: Part }>();
  const go = () => doing.do(async () => (await api.askOfAll({ text: ask }), (ask = "")), true);
  type Q = (typeof list)[number];
  /** The same answer together, most common first. */
  const groups = (q: Q) => [...Map.groupBy(q.answers, (a) => a.value.trim())].sort((a, b) => b[1].length - a[1].length);
</script>

<div class="page">
  <header class="head">
    <h1 class="headline">{t("Frag alle auf einmal.", "Ask everyone at once.")}</h1>
    <p class="lead">{t("Ich lese dafür alles, was sie je geschrieben oder gesagt haben, und halte die Antworten von da an aktuell.", "I read everything they ever wrote or said for it, and keep the answers up to date from then on.")}</p>
  </header>
  <section class="card">
    <form onsubmit={(e) => (e.preventDefault(), go())}>
      <input class="in" bind:value={ask} placeholder={t("Was nutzen sie heute dafür?", "What do they use for it today?")} aria-label={t("Deine Frage", "Your question")} />
      <button class="b p l" disabled={doing.now || !ask.trim()}>{t("Fragen", "Ask")}</button>
    </form>
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </section>
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />{/if}
  {#each list as q (q.id)}
    <section class="card">
      <div class="qh"><h2 class="t-title">{q.text}</h2><Menu label={t("Mehr", "More")} items={[...(q.answers.length > 1 ? [{ label: t(`An alle ${q.answers.length} schreiben`, `Write to all ${q.answers.length}`), press: () => void (write = { title: t(`An ${q.answers.length} Firmen schreiben`, `Write to ${q.answers.length} companies`), part: { companyIds: q.answers.map((a) => a.companyId) } }) }] : []), { label: t("Frage löschen", "Delete the question"), press: () => void doing.do(async () => (await api.dropQuestion({ id: q.id }), tell(t("Gelöscht.", "Deleted."), { undo: true }))) }]}><Icon name="dots" size={16} /></Menu></div>
      <ul class:apart={groups(q).every(([, who]) => who.length < 2)}>
        {#each groups(q) as [value, who], i (value)}
          <li style:--i={i}>
            <span class="v"><b>{value}</b>{#if groups(q)[0]![1].length > 1}<span class="bar" style:--w="{(who.length / q.answers.length) * 100}%"><i></i></span>{/if}</span>
            <span class="who">{#each who as a (a.companyId)}<span class="tag"><a href="/companies/{a.companyId}"><Avatar name={a.company} company size={16} />{a.company}</a>{#if a.momentId}<button aria-label={t(`Wo ${a.company} das sagt`, `Where ${a.company} says so`)} title={a.quote} onclick={() => (moment = a.momentId!)}><Icon name="chat" size={12} /></button>{/if}</span>{/each}{#if who.length > 1}<button class="lk" aria-label={t(`Diesen ${who.length} schreiben: ${value}`, `Write to these ${who.length}: ${value}`)} onclick={() => (write = { title: t(`An ${who.length} Firmen schreiben`, `Write to ${who.length} companies`), part: { companyIds: who.map((a) => a.companyId) } })}>{t(`Diesen ${who.length} schreiben`, `Write to these ${who.length}`)}</button>{/if}</span>
          </li>
        {:else}<li class="mute">{q.left ? t("Ich lese gerade nach.", "I am looking it up.") : t("Dazu hat bisher niemand etwas gesagt.", "Nobody has said anything about it so far.")}</li>{/each}
      </ul>
      {#if q.left && q.answers.length}<p class="mute small">{t(`Noch ${q.left} Firmen zu lesen.`, `${q.left} companies still to read.`)}</p>{/if}
    </section>
  {/each}
</div>
{#if write}<WriteManySheet {...write} onclose={() => (write = undefined)} />{/if}
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}

<style>
  form {
    display: flex;
    gap: 8px;
  }
  form .in {
    height: var(--h-l);
  }
  .qh {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: var(--s4);
  }
  ul {
    display: grid;
    gap: 16px;
  }
  li {
    display: grid;
    grid-template-columns: minmax(140px, 260px) minmax(0, 1fr);
    gap: 8px 24px;
    align-items: start;
  }
  li.mute {
    display: block;
  }
  /* Everyone says something else: nothing to count. */
  .apart {
    gap: 10px;
  }
  .apart li {
    align-items: center;
  }
  .v {
    display: grid;
    gap: 6px;
  }
  .v b {
    font-weight: 500;
  }
  .bar {
    height: 6px;
    border-radius: 3px;
    background: var(--field);
  }
  .bar i {
    display: block;
    width: var(--w);
    min-width: 6px;
    height: 100%;
    border-radius: 3px;
    background: linear-gradient(90deg, var(--g1), var(--g2));
    animation: grow 0.8s var(--ease) calc(var(--i) * 60ms) backwards;
  }
  @keyframes grow {
    from {
      width: 0;
    }
  }
  .who {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .who .lk {
    margin-left: 6px;
    font-size: var(--t-sm);
  }
  .who a {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .who a:hover {
    color: var(--ink);
  }
  .who .tag button {
    display: grid;
    place-items: center;
    padding: 0;
    border: 0;
    background: none;
    color: var(--mute);
  }
  .who .tag button:hover {
    color: var(--ink);
  }
  @media (max-width: 720px) {
    li {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
