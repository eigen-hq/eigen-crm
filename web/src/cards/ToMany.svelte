<script lang="ts">
  // One message to many, ready for a yes: who gets it as a picture and by name, each mail as they will read
  // it, and what is unusual in it. The yes counts for what stands here, not for a later version.
  import { data, Doing, list, num, t, tell, type CardProps } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some, type Getter } from "../api";
  import ManyFaces from "../parts/ManyFaces.svelte";
  import ManyGoing from "../parts/ManyGoing.svelte";
  import ManyMail from "../parts/ManyMail.svelte";
  import ManyWho, { byReason } from "../parts/ManyWho.svelte";
  let { input, change, done }: CardProps = $props();
  const many = data(() => api.getMany({ id: input.id }), ["many", "many_to", "person", "address", "mailbox", "kit_setting"]);
  const v = $derived(many.value);
  const sentences = $derived(v?.to.filter((g) => g.more).length ?? 0);
  // What stands still is about those who have not got it yet.
  const n = $derived(v?.state === "held" ? v.count.left : (v?.to.length ?? 0));
  let i = $state(0), names = $state<"" | "to" | "not">(""), writes = $state(false);
  $effect(() => {
    if (!v || done) return;
    const hold = writes || !!v.writing || !v.from || !v.count.left || undefined;
    if (input.seen !== v.version || input.hold !== hold) change({ seen: v.version, hold });
  });
  // Of one that stands still, the next in line is the one to see.
  let seen = false;
  $effect(() => {
    if (!v || seen) return;
    seen = true;
    if (v.state === "held") i = Math.max(0, v.to.findIndex((g) => !g.state));
  });
  // The sentences that are only for one of them come in one by one.
  $effect(() => {
    if (!v?.writing) return;
    const later = setInterval(many.again, 1500);
    return () => clearInterval(later);
  });
  const pick = (n: number) => ((i = n), (names = ""));
  // Who is missing and why is said before anybody has to look for it: the two reasons that matter most.
  const missing = $derived(v?.state === "draft" && !done ? byReason(v.not).slice(0, 2) : []);
  const called = (gs: Getter[]) => list([...gs.slice(0, 3).map((g) => g.company), ...(gs.length > 3 ? [t(`${num(gs.length - 3)} weitere`, `${num(gs.length - 3)} more`)] : [])]);
  const adding = new Doing();
  const add = (gs: Getter[]) =>
    adding.do(async () => {
      await api.changeMany({ id: v!.id, addCompanyIds: gs.map((g) => g.companyId) });
      many.again();
      tell(t(`${called(gs)} ${gs.length === 1 ? "bekommt" : "bekommen"} sie auch.`, `${called(gs)} will get it too.`), { undo: true });
    });
</script>

{#if many.fault && !v}<Fault fault={many.fault} small />
{:else if !v}<div class="wait" style:height="360px"></div>
{:else}
  {#if done && v.state !== "draft"}<ManyGoing m={v} minutes={v.minutes} again={many.again} />{/if}
  {#if !done && v.state === "draft"}<p class="t2 law">{v.law}{#if v.about !== "news" && v.why}{" "}{v.why}{/if}</p>{/if}
  <div class="who">
    <p class="n">
      <button aria-expanded={names === "to"} onclick={() => (names = names === "to" ? "" : "to")}><b>{num(n)}</b><span>{v.state === "held" ? t(n === 1 ? "fehlt noch" : "fehlen noch", "still to come") : n === 1 ? t("Firma bekommt sie", "company will get it") : t("Firmen bekommen sie", "companies will get it")}<Icon name="caret" size={10} /></span></button>
      {#if v.not.length}<button class="no" aria-expanded={names === "not"} onclick={() => (names = names === "not" ? "" : "not")}><b>{num(v.not.length)}</b><span>{t("nicht", "will not")}<Icon name="caret" size={10} /></span></button>{/if}
    </p>
    {#if names}<ManyWho {v} not={names === "not"} {pick} again={many.again} />{:else}<ManyFaces {v} {i} {pick} more={() => (names = "to")} />{/if}
    {#if names !== "not"}
      {#each missing as [why, gs] (why)}
        <p class="gone">
          <span class="t2">{t("Nicht dabei: ", "Not in it: ")}<b>{called(gs)}</b>. {why}.</span>
          {#if gs[0]!.no === "asked" && gs[0]!.free}<button class="b" disabled={adding.now} onclick={() => add(gs)}><Icon name="plus" size={12} />{gs.length === 1 ? t("Auch dorthin", "Send it there too") : t("Auch an sie", "Send it to them too")}</button>{/if}
        </p>
      {/each}
      {#if adding.fault}<Fault fault={adding.fault} small />{/if}
    {/if}
  </div>
  {#if v.look.length && !done}<ul class="look">{#each v.look as l (l)}<li><Icon name="eye" size={14} />{l}</li>{/each}</ul>{/if}
  <ManyMail {v} bind:i again={many.again} onwrite={(o) => (writes = o)} />
  {#if !done}
    {#if v.writing}<p class="agentv">{t(`Ich schreibe noch ${some(v.writing, "Satz, der", "Sätze, die")} nur für einzelne ${v.writing === 1 ? "ist" : "sind"}.`, `I am still writing ${some(v.writing, "sentence that is", "sentences that are")} only for some of them.`)}</p>
    {:else if v.varies}<p class="t2">{sentences === v.to.length ? t("Bei jeder steht ein Satz, der nur für sie ist.", "Each has a sentence only for them.") : sentences ? t(`Bei ${num(sentences)} von ${num(v.to.length)} steht ein Satz, der nur für sie ist. Bei den anderen habe ich nichts gefunden, was sich belegen lässt.`, `${num(sentences)} of ${num(v.to.length)} have a sentence only for them. For the others I found nothing I can prove.`) : t("Einen eigenen Satz für einzelne gibt es nicht: Ich habe nichts gefunden, was sich belegen lässt.", "Nobody has a sentence of their own: I found nothing I can prove.")}</p>{/if}
    {#if !v.from}<Fault small fault={{ message: t("Mir fehlt noch dein Postfach.", "I still need your mailbox."), code: "no-mailbox", detail: t("Die Mails gehen von deiner eigenen Adresse aus, damit Antworten bei dir landen.", "The emails go out from your own address, so that replies come to you."), next: "", raw: "" }}><a class="b p" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a></Fault>
    {:else}
      <p class="mute small">
        {t(`Jede geht einzeln hinaus, von ${v.from}.`, `Each goes out on its own, from ${v.from}.`)}
        {#if v.days > 1}{t(`Damit dein Anbieter mitmacht, verteile ich sie auf ${num(v.days)} Tage.`, `To keep your provider happy, I will spread them over ${num(v.days)} days.`)}
        {:else if v.minutes > 1}{t(`Eine nach der anderen, das dauert etwa ${v.minutes > 90 ? `${num(Math.round(v.minutes / 60))} Stunden` : `${num(v.minutes)} Minuten`}.`, `One after another, which takes about ${v.minutes > 90 ? `${num(Math.round(v.minutes / 60))} hours` : `${num(v.minutes)} minutes`}.`)}{/if}
        {t("Niemand sieht, wer sie noch bekommt.", "Nobody sees who else gets it.")}
      </p>
    {/if}
  {/if}
{/if}

<style>
  .who {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  .gone {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 14px;
    line-height: 1.5;
  }
  .gone b {
    color: var(--ink);
    font-weight: 500;
  }
  .law {
    max-width: 76ch;
    line-height: 1.5;
  }
  .n {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 28px;
  }
  .n button {
    display: flex;
    align-items: baseline;
    gap: 8px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--t2);
  }
  .n button:hover span {
    color: var(--ink);
  }
  .n b {
    color: var(--ink);
    font-size: var(--t-num);
    letter-spacing: var(--tr-d);
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }
  .n .no b {
    color: var(--mute);
  }
  .n span {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .n [aria-expanded="true"] :global(svg) {
    rotate: 180deg;
  }
  .look {
    display: grid;
    gap: 6px;
  }
  .look li {
    display: flex;
    gap: 10px;
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
  .look :global(svg) {
    margin-top: 4px;
  }
</style>
