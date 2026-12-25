<script lang="ts">
  // A deal that did not come off: what decided it, with one tap. The words
  // used here so far come first, so that the same thing is called the same.
  import { data, Doing, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, type Deal } from "../api";
  import Tell from "./Tell.svelte";
  let { deal, onclose }: { deal: Deal; onclose: () => void } = $props();
  const o = data(() => api.getOutlook(), []);
  let own = $state("");
  const doing = new Doing();
  const keep = (reason: string) =>
    doing.do(async () => {
      await api.updateDeal({ id: deal.id, reason });
      onclose();
      tell(t(`Gemerkt: ${reason}.`, `Noted: ${reason}.`), { undo: true });
    }, true);
  // More than a word: the whole is kept, and the reason is read from it.
  const say = () => (own.trim().length <= 40 ? keep(own.trim()) : doing.do(async () => {
    await api.addMoment({ companyId: deal.companyId, kind: "note", title: t("Warum es nichts wurde", "Why it did not work out"), text: own.trim() });
    onclose();
    tell(t("Notiert. Den Grund lese ich heraus.", "Noted. I read the reason from it."), { undo: true });
  }, true));
</script>

<Sheet title={t(`Woran lag es bei ${deal.company}?`, `What decided it at ${deal.company}?`)} {onclose}>
  <div class="r">
    <div class="acts">{#each o.value?.usual ?? [] as r (r)}<button class="b" disabled={doing.now} onclick={() => keep(r)}>{r}</button>{/each}</div>
    <Tell label={t("Oder in deinen Worten", "Or in your own words")} value={own} set={(x) => (own = x)} hint={t("Sie nehmen den Anbieter, der auch die Maschine stellt.", "They take the supplier who also provides the machine.")} />
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </div>
  {#snippet foot()}{#if own.trim()}<button class="b p l" disabled={doing.now} onclick={say}>{t("Merken", "Keep it")}</button>{/if}<button class="b l" onclick={onclose}>{t("Weiß ich nicht", "I do not know")}</button>{/snippet}
</Sheet>

<style>
  .r {
    display: grid;
    gap: 20px;
  }
  .acts .b {
    min-height: 40px;
  }
</style>
