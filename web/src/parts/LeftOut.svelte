<script lang="ts">
  // Whom I left out of their mail, and why. One tap takes somebody in who belongs here after all.
  import { ago, data, Doing, num, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  let { onclose }: { onclose: () => void } = $props();
  let q = $state("");
  const all = data(() => api.listLeftOut({ text: q.trim() || undefined }), ["company", "judged"]);
  const v = $derived(all.value);
  const doing = new Doing();
  const kinds: Record<string, string> = { other: t("Kein Kunde", "Not a customer"), private: t("Privat", "Private"), bulk: t("Werbung oder Rundschreiben", "Advertising or a newsletter"), "taken-out": t("Hast du oder jemand von euch herausgenommen", "You or a colleague took them out") };
  const take = (address: string, name: string) =>
    doing.do(async () => {
      const c = await api.takeInSender({ address });
      tell(t(`${c.name || name} ist dabei. Eure Mails mit ihnen lese ich gerade nach.`, `${c.name || name} is in. I am reading your mail with them now.`), { undo: true });
    });
</script>

<Sheet wide title={t("Nicht aufgenommen", "Left out")} {onclose}>
  <div class="stack">
    <p class="t2">{t("Diese Absender standen in euren Mails, und ich hielt sie nicht für Kunden. Liege ich falsch, hol sie herein: Dann lese ich eure Mails mit ihnen von Anfang an.", "These senders were in your mail, and I did not take them for customers. If I am wrong, take them in: then I read your mail with them from the start.")}</p>
    {#if (v?.n ?? 0) > 8 || q}<label class="field"><span class="vh">{t("Absender suchen", "Find a sender")}</span><input type="search" bind:value={q} placeholder={t("Name oder Adresse", "Name or address")} /></label>{/if}
    {#if all.fault}<Fault fault={all.fault} again={all.again} small />
    {:else if !v}<div class="wait" style:height="200px"></div>
    {:else}
      <ul>
        {#each v.senders as s (s.address)}
          <li>
            <span class="mid"><b>{s.name || s.address}</b>{#if s.name}<small>{s.address}</small>{/if}<small class="why">{s.why || kinds[s.is] || ""}{#if s.at}<span class="mute">, {ago(s.at)}</span>{/if}</small></span>
            <button class="b" disabled={doing.now} aria-label={t(`${s.name || s.address} gehört dazu`, `${s.name || s.address} belongs here`)} onclick={() => take(s.address, s.name ?? s.address)}>{t("Gehört dazu", "Belongs here")}</button>
          </li>
        {:else}<li class="mute">{q ? t("So jemanden habe ich nicht weggelassen.", "I left out nobody like that.") : t("Gerade niemand.", "Nobody right now.")}</li>{/each}
      </ul>
      {#if v.hidden}<p class="mute small"><Icon name="lock" size={12} /> {t(`${num(v.hidden)} weitere aus den eigenen Postfächern anderer. Die sieht nur, wem das Postfach gehört.`, `${num(v.hidden)} more from colleagues' own mailboxes. Only whoever owns the mailbox sees them.`)}</p>{/if}
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </div>
</Sheet>

<style>
  .stack {
    gap: 16px;
  }
  ul {
    display: grid;
    gap: 14px;
  }
  li {
    display: flex;
    align-items: center;
    gap: 14px;
    content-visibility: auto;
    contain-intrinsic-size: auto 58px;
  }
  .mid {
    display: grid;
    flex: 1;
    min-width: 0;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .why {
    color: var(--t2);
  }
  .b {
    flex: none;
  }
</style>
