<script lang="ts">
  // Somebody wants no more advertising. One press and it is done, without a reason and without "are you
  // sure". What it does not end is said as well, so that nobody misses their invoice.
  import Fault from "@cell/app/Fault.svelte";
  import type { Fault as Broken } from "@cell/app/api";
  import Public from "@cell/app/Public.svelte";
  import { asFault, house, visit } from "@cell/app/visit";
  import { t } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { onMount, tick } from "svelte";

  type Whose = { mail: string; done: boolean; probe?: boolean };
  const at = `/stop/api/${location.pathname.split("/")[2] ?? ""}`;
  let v = $state.raw<Whose>(), fault = $state.raw<Broken>(), busy = $state(false), title = $state<HTMLElement>();
  const see = async () => {
    fault = undefined;
    try {
      v = await visit<Whose>(at);
    } catch (e) {
      fault = asFault(e);
    }
  };
  onMount(see);
  async function stop() {
    if (busy) return;
    busy = true;
    fault = undefined;
    try {
      v = await visit<Whose>(at, {});
      await tick();
      title?.focus({ preventScroll: true });
    } catch (e) {
      fault = asFault(e);
    } finally {
      busy = false;
    }
  }
  const us = $derived(house.company || t("uns", "us"));
</script>

<Public>
  {#if v?.done}
    <div class="one">
      <span class="ok"><Icon name="check" size={26} /></span>
      <h1 class="headline" tabindex="-1" bind:this={title}>{t("Erledigt. Werbung bekommen Sie keine mehr.", "Done. You will get no more advertising.")}</h1>
      <p class="lead">{v.probe ? t("Das war eine Probe, deshalb ist nichts eingetragen.", "This was a sample, so nothing has been noted.") : t("Was Sie bei uns bestellt haben, läuft weiter wie bisher, und wir melden uns nur noch dazu.", "Whatever you have ordered from us carries on as before, and we will only get in touch about that.")}</p>
      {#if !v.probe}<p class="t2">{t("Aus Versehen gedrückt? Antworten Sie einfach auf eine unserer Mails.", "Pressed by mistake? Just answer one of our emails.")}</p>{/if}
    </div>
  {:else if v}
    <div class="one">
      <h1 class="headline">{t(`Keine Werbung mehr von ${us}?`, `No more advertising from ${us}?`)}</h1>
      <p class="lead">{v.probe ? t("So sieht es für eure Kunden aus. Ein Druck genügt ihnen, ohne Konto und ohne Begründung.", "This is what your customers see. One click is all it takes: no account, no reason to give.") : t(`Ein Druck genügt, dann schreiben wir ${v.mail} keine Werbung mehr.`, `One click is all it takes, and we will send ${v.mail} no more advertising.`)}</p>
      <div class="acts"><button class="b p l" disabled={busy} onclick={stop}>{busy ? t("Einen Moment", "One moment") : t("Keine Werbung mehr", "No more advertising")}</button></div>
      <p class="t2">{t("Mails zu Ihren Bestellungen, etwa Rechnungen, kommen weiter an.", "Emails about your orders, such as invoices, will still reach you.")}</p>
    </div>
  {:else if !fault}<div class="wait"></div>{/if}
  {#if fault}
    {#if fault.status === 404}
      <div class="one"><h1 class="headline">{t("Dieser Link gilt nicht mehr.", "This link is no longer valid.")}</h1><p class="lead">{t("Antworten Sie auf die Mail einfach mit „Abmelden“. Das genügt, und es gilt genauso.", "Just answer the email with “unsubscribe”. That is all it takes and counts just the same.")}</p></div>
    {:else}{#if !v}<h1 class="vh">{t("Keine Werbung mehr", "No more advertising")}</h1>{/if}<Fault {fault} again={v ? undefined : see} />{/if}
  {/if}
</Public>

<style>
  .one {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s4);
  }
  h1 {
    outline: 0;
  }
  .ok {
    display: grid;
    place-items: center;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    background: color-mix(in oklch, var(--ok) 18%, transparent);
    color: var(--ink);
    animation: pop 0.4s var(--ease) both;
  }
  .wait {
    height: 220px;
  }
</style>
