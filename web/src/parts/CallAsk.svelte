<script lang="ts">
  // After a call: reached or not. Two quiet buttons above the line, and for
  // the one who got through one field for what was said.
  import { Doing, forCard, t, talk, tell, when } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { typed } from "@cell/app/voice";
  import Tell from "@cell/app/Tell.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import { calls } from "../calls.svelte";

  const d = $derived(calls.now), whom = $derived(d?.who || d?.company || "");
  const reached = $derived(!!d?.reached), said = $derived(d?.said ?? ""), tapes = $derived(d?.tapes ?? []);
  const doing = new Doing();
  const done = (yes: boolean) =>
    doing.do(async () => {
      const c = d!;
      const r = await forCard(c.card ?? 0, () => api.logCall({ companyId: c.companyId, who: c.who || undefined, reached: yes, said: said.trim() || undefined, recordings: tapes.length ? tapes.map((x) => x.id) : undefined }));
      calls.over();
      if (!r) return; // it waits for the network, and that was said
      if (yes) tell(said.trim() ? t("Notiert. Zusagen und den nächsten Schritt lese ich heraus.", "Noted. I will find the promises and the next step in it.") : t("Notiert.", "Noted."), { undo: true });
      else if (r.mail) tell(t(`${r.missed} Mal niemand da. Ich bereite lieber eine kurze Mail vor.`, `Nobody there ${r.missed} times. I will write a short email instead.`), { undo: true });
      else tell(r.again ? t(`Notiert. ${when(r.again).replace(/^./, (x) => x.toUpperCase())} liegt der Anruf wieder bereit.`, `Noted. I will bring the call back ${when(r.again)}.`) : t("Notiert.", "Noted."), { undo: true });
    }, true);
  const drop = () => {
    const c = d!;
    calls.over();
    if (c.said?.trim() || c.tapes?.length) tell(t("Nichts notiert.", "Nothing noted."), { button: { label: t("Zurückholen", "Bring it back"), press: () => calls.back(c) } });
  };
</script>

{#if d && !talk.open}
  <section class="ask" aria-label={t(`Anruf bei ${whom}`, `Call to ${whom}`)}>
    <p><Icon name="phone" size={16} /><span>{reached ? t(`Was habt ihr besprochen, du und ${whom}?`, `What did you and ${whom} talk about?`) : t(`${whom} erreicht?`, `Did you reach ${whom}?`)}</span><button class="b q round sm" aria-label={t("Kein Anruf, nichts notieren", "No call, do not note anything")} title={t("Kein Anruf, nichts notieren", "No call, do not note anything")} onclick={drop}><Icon name="x" size={12} /></button></p>
    {#if reached}
      <Tell kind="company" label={t("Was wurde besprochen?", "What was said?")} quiet focus={typed()} value={said} set={(said) => calls.tell({ said })} {tapes} keep={(tapes) => calls.tell({ tapes })} hint={t("Ein Satz reicht. Den Rest mache ich.", "One sentence is enough. I will do the rest.")} />
      <div class="acts"><button class="b p" disabled={doing.now} onclick={() => done(true)}>{said.trim() || tapes.length ? t("Merken", "Keep it") : t("Nur notieren", "Just note it")}</button><button class="b q" onclick={() => calls.tell({ reached: false })}>{t("Zurück", "Back")}</button></div>
    {:else}
      <div class="acts"><button class="b" disabled={doing.now} onclick={() => calls.tell({ reached: true })}>{t("Ja, erreicht", "Yes, we spoke")}</button><button class="b" disabled={doing.now} onclick={() => done(false)}>{t("Niemand da", "Nobody there")}</button></div>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </section>
{/if}

<style>
  .ask {
    position: fixed;
    z-index: 47;
    bottom: var(--dock, 92px);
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
  @media (max-width: 45em) {
    .ask {
      left: 50%;
    }
  }
</style>
