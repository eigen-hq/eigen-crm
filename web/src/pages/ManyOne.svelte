<script lang="ts">
  // One message to many: ready for a yes, on its way, or what came of it.
  import { data, day, num, t } from "@cell/app";
  import Empty from "@cell/app/Empty.svelte";
  import Proposal from "@cell/app/Proposal.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, Num, some } from "../api";
  import ManyBack from "../parts/ManyBack.svelte";
  import ManyFaces from "../parts/ManyFaces.svelte";
  import ManyGoing from "../parts/ManyGoing.svelte";
  import ManyMail from "../parts/ManyMail.svelte";
  import ManyWho from "../parts/ManyWho.svelte";
  let { id }: { id: number } = $props();
  const many = data(() => api.getMany({ id }), ["many", "many_to", "moment", "proposal", "person"]);
  const v = $derived(many.value);
  const card = data(async () => (v?.proposal ? await api.getProposal({ id: v.proposal }) : undefined), ["proposal"]);
  let i = $state(0), names = $state(false);
  const c = $derived(v?.count);
  // After a yes at the lower end of the card, what happens now stands at the top.
  let was = "";
  $effect(() => {
    const now = v?.state ?? "";
    if (was === "draft" && now === "going") scrollTo({ top: 0 });
    was = now;
  });
  const waits = $derived(v?.to.filter((g) => g.answer?.card).length ?? 0);
  const back = $derived(!!c && (c.answered || c.dead || c.off || c.unsure));
  const headline = $derived.by(() => {
    if (!v || !c) return "";
    if (v.state === "draft") return v.proposal ? t("Einmal lesen, dann geht sie hinaus.", "Read it once, then it goes out.") : t("Diese Rundmail liegt noch hier.", "This message is still here.");
    if (v.state === "off") return t("Diese Rundmail hast du verworfen.", "You dropped this message.");
    if (v.state === "going") return c.to === c.left ? t("Es geht los.", "Here it goes.") : t(`${num(c.to - c.left)} von ${num(c.to)} sind raus.`, `${num(c.to - c.left)} of ${num(c.to)} are out.`);
    if (v.state === "held") return t("Gerade geht es nicht weiter.", "It is stuck right now.");
    if (v.state === "stopped") return c.sent ? t(`Angehalten. ${Num(c.sent)} ${c.sent === 1 ? "hat" : "haben"} sie bekommen.`, `Stopped. ${Num(c.sent)} received it.`) : t("Angehalten, bevor die erste hinausging.", "Stopped before the first one went out.");
    const got = c.sent - c.dead, know = t(`${Num(got)} ${got === 1 ? "Firma weiß" : "Firmen wissen"} Bescheid`, `${Num(got)} ${got === 1 ? "company knows" : "companies know"}`);
    if (!c.answered) return `${know}.`;
    return `${know}, ${t(c.answered === 1 ? "eine hat geantwortet" : `${c.answered < 13 ? Num(c.answered).toLowerCase() : num(c.answered)} haben geantwortet`, `${c.answered < 13 ? Num(c.answered).toLowerCase() : num(c.answered)} answered`)}.`;
  });
</script>

<div class="page">
  {#if many.fault && !v}<Empty mood="think" title={many.fault.message} text={many.fault.detail}><a class="b p" href="/many">{t("Zu den Rundmails", "To the messages")}</a></Empty>
  {:else if !v || !c}<div class="head"><div class="wait" style:height="52px" style:width="min(560px, 80%)"></div></div><div class="wait" style:height="420px"></div>
  {:else}
    <header class="head">
      {#if v.state !== "draft"}<p class="eyebrow">{v.title}</p>{/if}
      <h1 class="headline">{headline}</h1>
      {#if v.state === "draft"}<p class="lead">{v.proposal ? t("Blättere ruhig durch: Jede redet so mit ihnen, wie ihr es sonst auch tut.", "Have a look through them: each one talks to them the way you always do.") : t("Sie wartet auf niemanden mehr. Schreib eine neue, wenn du sie doch brauchst.", "Nothing will come of it any more. Write a new one if you need it after all.")}</p>
      {:else if v.startedAt}<p class="lead">{t(`${v.whom}, ${day(v.startedAt)}.`, `${v.whom}, ${day(v.startedAt)}.`)}{#if waits}{" "}{waits === 1 ? t("Eine davon wartet auf dich.", "One of them is waiting for you.") : t(`${Num(waits)} davon warten auf dich.`, `${Num(waits)} of them are waiting for you.`)}{/if}</p>{/if}
    </header>
    {#if v.state === "draft" && card.value}
      {#key card.value.id}<section class="card ready"><Proposal p={card.value} again={() => (void many.again(), void card.again())} /></section>{/key}
    {:else}
      {#if ["going", "held"].includes(v.state) || (v.state === "stopped" && c.left)}<section class="card" class:need={v.state === "held"}><ManyGoing m={v} minutes={v.minutes} again={many.again} /></section>{/if}
      {#if back}<section class="card"><h2 class="ct"><Icon name="chat" />{t("Was zurückkam", "What came back")}</h2><div class="stack"><ManyBack {v} /></div></section>
      {:else if v.state === "done"}<section class="card"><p class="t2">{t("Noch hat niemand geantwortet. Schreibt jemand zurück, steht es hier und bei der Firma, und was sie möchten, lege ich dir auf Heute.", "Nobody has replied yet. When somebody writes back, you will see it here and at the company, and I will put what they want on Today.")}</p></section>{/if}
      {#if v.to.length}
        <section class="card">
          <h2 class="ct"><Icon name="mail" />{!c.left ? t("Was jede Firma bekam", "What each company got") : v.state === "going" ? t("Was jede Firma bekommt", "What each company gets") : t("Die einzelnen Mails", "The emails one by one")}</h2>
          <div class="stack mails"><ManyFaces {v} {i} pick={(n) => (i = n)} more={() => (names = !names)} />{#if names}<ManyWho {v} pick={(n) => ((i = n), (names = false))} again={many.again} />{/if}<ManyMail {v} bind:i again={many.again} /></div>
        </section>
      {/if}
      {#if v.not.length}<section class="card"><h2 class="ct"><Icon name="info" />{t(`${some(v.not.length, "Firma", "Firmen")} nicht`, `Not to ${some(v.not.length, "company", "companies")}`)}</h2><ManyWho {v} not again={many.again} /></section>{/if}
    {/if}
    <div class="acts"><a class="b" href="/many">{t("Alle Rundmails", "All messages")}</a></div>
  {/if}
</div>

<style>
  .mails {
    gap: 18px;
  }
</style>
