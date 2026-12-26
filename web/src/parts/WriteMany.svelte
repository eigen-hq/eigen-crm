<script lang="ts" module>
  import type { api as all } from "../api";
  export type Part = Omit<Parameters<typeof all.prepareToMany>[0], "say">;
</script>

<script lang="ts">
  // What should they know? One sentence is enough: the text, who gets it and who may not come out of it, to
  // look at. Nothing goes out from here.
  import { Doing, go, t } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { bringList } from "../bring";
  import { api } from "../api";
  let { part = {}, onclose, focus = false }: { /** Whom it goes to; nothing: all customers. */ part?: Part; onclose?: () => void; focus?: boolean } = $props();
  let say = $state("");
  const doing = new Doing();
  const ready = $derived(say.trim().split(/\s+/).length > 2);
  const write = () =>
    doing.do(async () => {
      const m = await api.prepareToMany({ say, ...part });
      onclose?.();
      await go(`/many/${m.id}`);
    }, true);
</script>

<form onsubmit={(e) => (e.preventDefault(), ready && void write())}>
  <!-- svelte-ignore a11y_autofocus -->
  <textarea class="in" autofocus={focus} bind:value={say} readonly={doing.now} rows="2" placeholder={t("Wir haben vom 24. Dezember bis 2. Januar zu. Bestellungen bitte bis zum 18.", "We are closed from 24 December to 2 January. Please order by the 18th.")} aria-label={t("Was sollen sie erfahren?", "What should they know?")} onkeydown={(e) => e.key === "Enter" && !e.shiftKey && !e.isComposing && (e.preventDefault(), ready && void write())}></textarea>
  {#if doing.now}<p class="on"><Mascot mood="think" size={28} /><span class="agentv">{t("Ich schreibe sie und schaue bei jedem nach, wie ihr sonst miteinander redet.", "I will write it and look up how you usually talk to each of them.")}</span></p>
  {:else}<div class="acts"><button class="b p l" disabled={!ready}>{t("Vorbereiten", "Prepare it")}</button><span class="mute small">{t("Hinaus geht erst etwas, wenn du es gelesen hast und Ja sagst.", "Nothing goes out until you have read it and said yes.")}</span></div>{/if}
  {#if doing.fault}<Fault fault={doing.fault} small>{#if doing.fault.code === "no-customers"}<button class="b p" onclick={bringList}>{t("Liste hereinholen", "Bring in a list")}</button><a class="b" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a>{/if}</Fault>{/if}
</form>

<style>
  form {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  textarea {
    min-height: 76px;
    padding: 14px 16px;
    font-size: var(--t-lead);
    line-height: 1.5;
    resize: none;
    field-sizing: content;
  }
  .on {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: var(--h-l);
  }
  .acts {
    gap: 10px 16px;
  }
  .acts .small {
    flex: 1 1 240px;
    line-height: 1.45;
  }
</style>
