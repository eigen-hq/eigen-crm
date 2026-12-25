<script lang="ts">
  // A list has come in. What one looks for now, in this order: is all of it here and right, who needs
  // somebody, and what makes more of it.
  import { list, num, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import type { api, Preview } from "../api";
  import { along, who } from "../lists";
  import Totals from "./Totals.svelte";
  let { r, p, back, other }: { r: Awaited<ReturnType<typeof api.takeInContacts>> & { act: number }; p: Preview; back: () => void; other: () => void } = $props();
  const fresh = $derived([...who(r, p.customers), ...along(r)]);
  const given = $derived(p.owners.filter((o) => o.to !== "nobody"));
</script>

<section class="over">
  <Mascot mood="happy" size={88} ring />
  <h1 class="headline">{r.companies || r.people ? t("Sie sind alle da.", "They are all here.") : fresh.length || r.moved ? t("Alles ist auf dem neuesten Stand.", "Everything is up to date.") : r.filled ? t("Die Lücken sind gefüllt.", "The gaps are filled.") : t("Es war alles schon da.", "It was all here already.")}</h1>
  <p class="lead">
    {#if fresh.length}{t(`Neu: ${list(fresh)}.`, `New: ${list(fresh)}.`)}{/if}
    {#if r.moved}{t(`${r.moved === 1 ? "Ein Geschäft, das" : `${num(r.moved)} Geschäfte, die`} schon hier ${r.moved === 1 ? "war, ist" : "waren, sind"} jetzt so weit wie in der Liste.`, `${r.moved === 1 ? "One deal that was here is" : `${num(r.moved)} deals that were here are`} as far as in the list now.`)}{/if}
    {#if r.filled && (r.companies || !r.moved)}{t(`Bei ${num(r.filled)}, die schon hier ${r.filled === 1 ? "war" : "waren"}, habe ich ergänzt, was fehlte.`, `I filled in what was missing for ${num(r.filled)} that ${r.filled === 1 ? "was" : "were"} already here.`)}{/if}
    {#if r.objections}{t(`${r.objections === 1 ? "Einer möchte" : `${num(r.objections)} möchten`} keine Werbung. Daran halte ich mich.`, `${r.objections === 1 ? "One wants" : `${num(r.objections)} want`} no advertising. I will respect that.`)}{/if}
    {#each given as o (o.name)}{" "}{t(`Um die Kunden von ${o.name} ${o.to === "all" ? "kümmert ihr euch jetzt zu gleichen Teilen" : `kümmert sich jetzt ${o.to}`}.`, `The customers of ${o.name} are now with ${o.to === "all" ? "all of you in equal parts" : o.to}.`)}{/each}
  </p>

  {#if r.sums}
    <div class="card">
      <h2 class="t-title">{r.compared}</h2>
      <Totals s={r.sums} />
      {#if r.losing}<p class="t2 why">{r.losing}</p>{/if}
    </div>
  {/if}

  {#each r.needs as n (n.title)}
    <div class="card">
      <h2 class="t-title">{n.title}</h2>
      <p class="t2 why">{n.why}</p>
      <ul class="rows">
        {#each n.of.slice(0, 3) as o (o.companyId)}<li><a class="row" href="/companies/{o.companyId}"><span class="mid"><b>{o.name}</b>{#if o.note}<small>{o.note}</small>{/if}</span><Icon name="arrow" size={14} /></a></li>{/each}
      </ul>
      {#if n.of.length > 3}
        <details>
          <summary>{t(`${num(n.of.length - 3)} weitere zeigen`, `Show ${num(n.of.length - 3)} more`)}</summary>
          <ul class="rows">{#each n.of.slice(3) as o (o.companyId)}<li><a class="row" href="/companies/{o.companyId}"><span class="mid"><b>{o.name}</b>{#if o.note}<small>{o.note}</small>{/if}</span><Icon name="arrow" size={14} /></a></li>{/each}</ul>
          {#if n.n > n.of.length}<p class="t2 why">{t("Die übrigen ", "The others are in the ")}<a class="lk" href="/deals">{t(`${num(n.n - n.of.length)} stehen in der Pipeline`, `pipeline, ${num(n.n - n.of.length)} of them`)}</a>.</p>{/if}
        </details>
      {/if}
    </div>
  {/each}

  <div class="card need next">
    {#if r.mail}
      <p><b>{t("Ich gehe jetzt eure Mails nach ihnen durch.", "I am going through your mail for them now.")}</b><span class="t2">{t("Dann steht bei jedem, wann ihr zuletzt gesprochen habt und was noch offen ist. Das passiert von selbst, du kannst weiterarbeiten.", "Then each of them shows when you last spoke and what is still open. It happens by itself, so just carry on.")}</span></p>
      <a class="b p l" href="/companies">{t("Alle ansehen", "See them all")}</a>
    {:else}
      {#if r.reading}<p><b>{t("Ich lese gerade eure Notizen.", "I am reading your notes now.")}</b><span class="t2">{t("Was darin noch offen ist, liegt gleich als Schritt bei „Heute“. Du musst dafür nichts tun.", "Anything still open in them will appear under “Today” as a step in a moment. You do not have to do anything.")}</span></p>{/if}
      <p><b>{r.reading ? t("Mit einem Postfach weiß ich noch mehr.", "With a mailbox I know even more.") : t("Jetzt hilft am meisten: ein Postfach verbinden.", "The best next step: connect a mailbox.")}</b><span class="t2">{t("Dann sehe ich, mit wem ihr zuletzt gesprochen habt und wer noch auf euch wartet, und bereite den nächsten Schritt vor.", "Then I know who you last spoke to and who is still waiting for you, and prepare the next step.")}</span></p>
      <a class="b p l" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a>
    {/if}
  </div>
  <div class="acts mid">
    {#if !r.mail}<a class="b l" href="/companies">{t("Alle ansehen", "See them all")}</a>{/if}
    <button class="b l" onclick={other}>{t("Noch eine Liste", "Another list")}</button>
    {#if r.act}<button class="b l" onclick={back}><Icon name="undo" size={14} />{t("Alles zurücknehmen", "Undo all of it")}</button>{/if}
  </div>
</section>

<style>
  .over {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: center;
    gap: 16px;
    max-width: 680px;
    margin: 0 auto;
    padding-top: clamp(0px, 6vh, 80px);
    text-align: center;
  }
  .card {
    width: 100%;
    text-align: left;
  }
  .lead {
    text-wrap: pretty;
  }
  .lead + .card {
    margin-top: 16px;
  }
  h2 {
    margin: 0 0 14px;
    text-wrap: balance;
  }
  h2:has(+ .why) {
    margin-bottom: 4px;
  }
  .why {
    line-height: 1.5;
    text-wrap: pretty;
  }
  :global(dl) + .why {
    margin-top: 16px;
  }
  .rows {
    margin-block: 8px 0;
    padding: 0;
    list-style: none;
  }
  .row :global(svg) {
    flex: none;
    color: var(--mute);
  }
  b {
    font-weight: 600;
  }
  .row b {
    font-weight: 500;
    overflow-wrap: anywhere;
  }
  small {
    display: block;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  summary {
    padding: 8px 0;
    color: var(--t2);
    cursor: pointer;
  }
  .next {
    display: grid;
    gap: 16px;
    justify-items: start;
  }
  .next p {
    display: grid;
    gap: 6px;
    line-height: 1.5;
  }
  .acts.mid {
    justify-content: center;
    margin-top: 4px;
  }
</style>
