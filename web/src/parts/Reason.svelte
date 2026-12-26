<script lang="ts">
  // A deal that did not come off, or a customer who stops: what decided it, with one tap. The words
  // used here so far come first, so that the same thing is called the same.
  import { data, day, Doing, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import Tell from "@cell/app/Tell.svelte";
  import { api, type Deal } from "../api";
  let { deal, leaves = false, onclose }: { deal: Deal; /** They were a customer and stop. */ leaves?: boolean; onclose: () => void } = $props();
  const o = data(() => api.getOutlook(), []);
  let own = $state("");
  // svelte-ignore state_referenced_locally
  let last = $state(deal.runsUntil || new Date().toLocaleDateString("sv"));
  /** For a customer who stops nothing is done before the button that says so: a reason is picked first. */
  const pick = (r: string) => (leaves ? (own = own === r ? "" : r) : void keep(r));
  const usual = $derived([...new Set([...(leaves ? (o.value?.gone ?? []).map((d) => d.leftWhy).filter((r): r is string => !!r) : []), ...(o.value?.usual ?? [])])].slice(0, 8));
  const doing = new Doing();
  const keep = (reason: string) =>
    doing.do(async () => {
      await api.updateDeal({ id: deal.id, ...(leaves ? { left: last, leftWhy: reason } : { reason }) });
      const did = leaves ? t(`${deal.company} ist noch bis ${day(last)} Kunde, danach zählt das Geschäft nicht mehr.`, `${deal.company} is a customer until ${day(last)}, after that the deal no longer counts.`) : t(`Gemerkt: ${reason}.`, `Noted: ${reason}.`);
      onclose();
      tell(did, { undo: true });
    }, true);
  // More than a word: the whole is kept, and the reason is read from it.
  const say = () => (own.trim().length <= 40 ? keep(own.trim()) : doing.do(async () => {
    await api.addMoment({ companyId: deal.companyId, kind: "note", title: t("Warum es nichts wurde", "Why it did not work out"), text: own.trim() });
    onclose();
    tell(t("Notiert. Den Grund lese ich heraus.", "Noted. I read the reason from it."), { undo: true });
  }, true));
</script>

<Sheet title={leaves ? t(`${deal.company} hört auf`, `${deal.company} stops`) : t(`Woran lag es bei ${deal.company}?`, `What decided it at ${deal.company}?`)} {onclose}>
  <div class="r">
    {#if leaves}<label class="field"><span>{t("Der letzte Tag", "The last day")}</span><input type="date" bind:value={last} /></label>{/if}
    <div class="acts" role="group" aria-label={t("Woran lag es?", "What decided it?")}>{#each usual as r (r)}<button class="b" class:p={leaves && own === r} aria-pressed={leaves ? own === r : undefined} disabled={doing.now} onclick={() => pick(r)}>{r}</button>{/each}</div>
    <Tell kind="company" label={t("Oder in deinen Worten", "Or in your own words")} value={own} set={(x) => (own = x)} hint={leaves ? t("Sie schließen das Café.", "They close the café.") : t("Sie nehmen den Anbieter, der auch die Maschine stellt.", "They take the supplier who also provides the machine.")} />
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </div>
  {#snippet foot()}
    {#if leaves}<button class="b p l" disabled={doing.now} onclick={() => keep(own.trim())}>{t("Eintragen, dass sie aufhören", "Enter that they stop")}</button><button class="b l" disabled={doing.now} onclick={onclose}>{t("Sie bleiben Kunde", "They stay a customer")}</button>
    {:else}<button class="b p l" disabled={doing.now || !own.trim()} onclick={say}>{t("Merken", "Keep it")}</button><button class="b l" disabled={doing.now} onclick={onclose}>{t("Weiß ich nicht", "I do not know")}</button>{/if}
  {/snippet}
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
