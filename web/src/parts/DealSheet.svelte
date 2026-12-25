<script lang="ts">
  // One deal, to put right. The AI moves it along by itself; what a person
  // sets here stays as they said.
  import { data, Doing, say, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, stages, type Deal } from "../api";
  let { deal, company, onclose }: { deal?: Deal; company: number; onclose: () => void } = $props();
  // svelte-ignore state_referenced_locally
  let f = $state({ title: deal?.title ?? "", stage: deal?.stage ?? ("talking" as Deal["stage"]), amount: deal?.amount ? String(deal.amount / 100) : "", per: deal?.per ?? ("once" as Deal["per"]), closeOn: deal?.closeOn ?? "", restUntil: deal?.restUntil ?? "", why: deal?.why ?? "", reason: deal?.reason ?? "" });
  // What decided the others: to pick from once this one is lost.
  const usual = data(async () => (f.stage === "lost" ? (await api.getOutlook()).usual : []), []);
  const doing = new Doing();
  const cents = (s: string) => {
    // 1.188,50 and 1188.50 mean the same.
    const n = Number(s.replace(/[^\d.,]/g, "").replace(/[.,](?=\d{3}(\D|$))/g, "").replace(",", "."));
    return Number.isFinite(n) ? Math.round(n * 100) : 0;
  };
  const save = () =>
    doing.do(async () => {
      const x = { title: f.title, stage: f.stage, amount: cents(f.amount), per: f.per, closeOn: f.closeOn, restUntil: f.restUntil, why: f.why, ...(f.stage === "lost" || f.stage === "won" ? { reason: f.reason } : {}) };
      await (deal ? api.updateDeal({ id: deal.id, ...x }) : api.createDeal({ companyId: company, ...x }));
      onclose();
      tell(t("Gespeichert.", "Saved."), { undo: true });
    }, true);
</script>

<Sheet title={deal ? t("Geschäft", "Deal") : t("Neues Geschäft", "New deal")} {onclose}>
  <form id="deal" onsubmit={(e) => (e.preventDefault(), save())}>
    <label class="field"><span>{t("Worum geht es?", "What is it about?")}</span><input required bind:value={f.title} placeholder={t("Büro am Hafen, 20 kg im Monat", "Office at the harbour, 20 kg a month")} /></label>
    <div class="field"><span>{t("Wo steht es?", "Where does it stand?")}</span>
      <div class="chips" role="radiogroup" aria-label={t("Wo steht es?", "Where does it stand?")}>{#each stages as s (s.id)}<button type="button" class="b" class:p={f.stage === s.id} role="radio" aria-checked={f.stage === s.id} onclick={() => (f.stage = s.id)}>{say(s.name)}</button>{/each}</div>
    </div>
    <div class="two">
      <label class="field"><span>{t("Wert in Euro", "Worth in euros")}</span><input inputmode="decimal" bind:value={f.amount} /></label>
      <label class="field"><span>{t("Wie oft?", "How often?")}</span><select bind:value={f.per}><option value="once">{t("Einmal", "Once")}</option><option value="month">{t("Im Monat", "A month")}</option><option value="year">{t("Im Jahr", "A year")}</option></select></label>
      <label class="field"><span>{t("Entscheidung bis", "Decision by")}</span><input type="date" bind:value={f.closeOn} /></label>
      <label class="field"><span>{t("Ruht bis", "Rests until")}</span><input type="date" bind:value={f.restUntil} /></label>
    </div>
    {#if f.stage === "lost"}
      <div class="field"><span>{t("Woran lag es?", "What decided it?")}</span>
        <div class="chips" role="radiogroup" aria-label={t("Woran lag es?", "What decided it?")}>{#each [...new Set([f.reason, ...(usual.value ?? [])].filter(Boolean))] as r (r)}<button type="button" class="b" class:p={f.reason === r} role="radio" aria-checked={f.reason === r} onclick={() => (f.reason = f.reason === r ? "" : r)}>{r}</button>{/each}</div>
      </div>
    {/if}
    <label class="field"><span>{f.stage === "lost" ? t("Mehr dazu", "More about it") : t("Warum steht es dort?", "Why does it stand there?")}</span><textarea bind:value={f.why}></textarea></label>
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="deal" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 18px;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .two {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 9.5rem), 1fr));
    gap: 14px;
  }
</style>
