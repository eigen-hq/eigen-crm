<script lang="ts">
  // After a call: reached or not. Two quiet buttons above the line, and for
  // the one who got through one field for what was said.
  import { Doing, t, talk, tell, when } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { tick } from "svelte";
  import { api } from "../api";
  import { calls } from "../calls.svelte";
  import Tell from "./Tell.svelte";

  let reached = $state(false), said = $state(""), box = $state<HTMLElement>();
  const d = $derived(calls.now), whom = $derived(d?.who || d?.company || "");
  const doing = new Doing();
  // Another call: the question begins anew.
  $effect(() => {
    void d?.at;
    reached = false;
    said = "";
  });
  const done = (yes: boolean) =>
    doing.do(async () => {
      const c = d!;
      const r = await api.logCall({ companyId: c.companyId, who: c.who || undefined, reached: yes, said: said.trim() || undefined });
      calls.over();
      if (!r) return; // it waits for the network, and that was said
      if (yes) tell(said.trim() ? t("Notiert. Zusagen und den nächsten Schritt lese ich heraus.", "Noted. I read the promises and the next step from it.") : t("Notiert.", "Noted."), { undo: true });
      else if (r.mail) tell(t(`${r.missed} Mal niemand da. Ich bereite lieber eine kurze Mail vor.`, `Nobody there ${r.missed} times. I prepare a short mail instead.`), { undo: true });
      else tell(r.again ? t(`Notiert. ${when(r.again).replace(/^./, (x) => x.toUpperCase())} liegt der Anruf wieder bereit.`, `Noted. The call is back ${when(r.again)}.`) : t("Notiert.", "Noted."), { undo: true });
    }, true);
</script>

{#if d && !talk.open}
  <section class="ask" bind:this={box} aria-label={t(`Anruf bei ${whom}`, `Call to ${whom}`)}>
    <p><Icon name="phone" size={16} /><span>{reached ? t(`Was habt ihr besprochen, du und ${whom}?`, `What did you and ${whom} talk about?`) : t(`${whom} erreicht?`, `Did you reach ${whom}?`)}</span><button class="b q round sm" aria-label={t("Kein Anruf, nichts notieren", "No call, note nothing")} title={t("Kein Anruf, nichts notieren", "No call, note nothing")} onclick={calls.over}><Icon name="x" size={12} /></button></p>
    {#if reached}
      <Tell label={t("Was wurde besprochen?", "What was said?")} quiet focus value={said} set={(x) => (said = x)} hint={t("Ein Satz reicht. Den Rest mache ich.", "One sentence is enough. I do the rest.")} />
      <div class="acts"><button class="b p" disabled={doing.now} onclick={() => done(true)}>{said.trim() ? t("Merken", "Keep it") : t("Nur notieren", "Just note it")}</button><button class="b q" onclick={() => (reached = false)}>{t("Zurück", "Back")}</button></div>
    {:else}
      <div class="acts"><button class="b" disabled={doing.now} onclick={() => ((reached = true), void tick().then(() => box?.querySelector("textarea")?.focus()))}>{t("Ja, erreicht", "Yes, reached")}</button><button class="b" disabled={doing.now} onclick={() => done(false)}>{t("Niemand da", "Nobody there")}</button></div>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </section>
{/if}

<style>
  .ask {
    position: fixed;
    z-index: 47;
    bottom: 92px;
    left: calc(var(--nav-w) + (100vw - var(--nav-w)) / 2);
    translate: -50% 0;
    display: grid;
    gap: 12px;
    width: min(420px, calc(100vw - 24px));
    padding: 14px 14px 14px 18px;
    border-radius: var(--r-lg);
    background: var(--surface);
    box-shadow: var(--shadow-lg), inset 0 0 0 1px var(--edge);
    animation: popin 0.3s var(--ease) both;
  }
  p {
    display: flex;
    align-items: center;
    gap: 10px;
    font-weight: 500;
  }
  p span {
    flex: 1;
    min-width: 0;
  }
  .sm {
    width: 28px;
    height: 28px;
  }
  .acts .b {
    flex: 1;
    justify-content: center;
    min-height: 44px;
  }
  @media (max-width: 720px) {
    .ask {
      left: 50%;
      bottom: calc(84px + env(safe-area-inset-bottom));
    }
  }
</style>
