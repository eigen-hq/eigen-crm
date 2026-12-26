<script lang="ts">
  // One deal, to put right. The AI moves it along by itself; what a person
  // changes here stays as they said, and only that is sent: the rest keeps being read.
  import { data, Doing, onDay, Said, say, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Mark from "@cell/app/Mark.svelte";
  import Say from "@cell/app/Say.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { amount, api, cents, reads, stages, type Deal } from "../api";
  import Reason from "./Reason.svelte";
  let { deal, company, onclose }: { deal?: Deal; company: number; onclose: () => void } = $props();
  // svelte-ignore state_referenced_locally
  const was = { title: deal?.title ?? "", stage: deal?.stage ?? ("talking" as Deal["stage"]), amount: amount(deal?.amount), per: deal?.per ?? ("once" as Deal["per"]), closeOn: deal?.closeOn ?? "", restUntil: deal?.restUntil ?? "", why: deal?.why ?? "", reason: deal?.reason ?? "", runsUntil: deal?.runsUntil ?? "", notice: deal?.notice ?? "", renews: deal?.renews ?? 0 };
  const f = $state({ ...was });
  // svelte-ignore state_referenced_locally
  const said = new Said(f, reads("deal", deal ? `deal/${deal.id}` : `company/${company}`), { fresh: !deal, show: { amount } });
  const terms = $derived(f.stage === "won");
  let leaves = $state(false);
  // What decided the others: to pick from once this one is lost.
  const usual = data(async () => (f.stage === "lost" ? (await api.getOutlook()).usual : []), []);
  const sum = (s: string) => (s.trim() ? cents(s) : 0); // emptied is no amount; what is no number changes nothing
  const doing = new Doing();
  const save = (form: HTMLFormElement) =>
    doing.do(async () => {
      if (!(await said.ready(form))) return;
      const all = { ...f, amount: sum(f.amount) }, old = { ...was, amount: sum(was.amount) };
      const x = Object.fromEntries(Object.entries(all).filter(([k, v]) => v !== old[k as keyof typeof old] && (!["runsUntil", "notice", "renews"].includes(k) || terms)));
      if (deal && Object.keys(x).length) await api.updateDeal({ id: deal.id, ...x });
      else if (!deal) await api.createDeal({ companyId: company, ...x, title: f.title, stage: f.stage });
      onclose();
      if (!deal || Object.keys(x).length) tell(t("Gespeichert.", "Saved."), { undo: true });
    }, true);
  const unit: Record<string, [string, string]> = { day: [t("Tag", "day"), t("Tage", "days")], week: [t("Woche", "week"), t("Wochen", "weeks")], month: [t("Monat", "month"), t("Monate", "months")] };
  const spell = (p: string) => (([n, u]) => (n && u ? `${n} ${unit[u]?.[Number(n) === 1 ? 0 : 1] ?? u}` : t("keine", "none")))(p.replace(/s$/, "").split(" "));
  // The one that was read is always among them, whatever it is.
  const periods = [...new Set([was.notice, "", "14 days", "4 weeks", "6 weeks", "1 month", "2 months", "3 months", "6 months"])];
</script>

{#if deal && leaves}<Reason {deal} leaves {onclose} />
{:else}
<Sheet title={deal ? t("Geschäft", "Deal") : t("Neues Geschäft", "New deal")} {onclose}>
  <form id="deal" novalidate onsubmit={(e) => (e.preventDefault(), save(e.currentTarget))}>
    <Say {said} kind="company" label={deal ? t("Was hat sich geändert?", "What has changed?") : undefined} hint={deal ? t("Jetzt 600 € im Monat, sie entscheiden bis Freitag", "Now €600 a month, they decide by Friday") : t("20 kg im Monat für 480 €, sie entscheiden bis Freitag", "20 kg a month for €480, they decide by Friday")} />
    <div class="fields">
      <label class="field all"><span>{t("Worum geht es?", "What is it about?")}</span><input required bind:value={f.title} /></label>
      <div class="field all"><span>{t("Wo steht es?", "Where is it at?")}</span>
        <div class="chips" role="radiogroup" aria-label={t("Wo steht es?", "Where is it at?")}>{#each stages as s (s.id)}<button type="button" class="b" class:p={f.stage === s.id} role="radio" aria-checked={f.stage === s.id} onclick={() => (f.stage = s.id)}>{say(s.name)}</button>{/each}</div>
      </div>
      <label class="field"><span>{t("Wert in Euro", "Worth in euros")}</span><input inputmode="decimal" bind:value={f.amount} /></label>
      <label class="field"><span>{t("Wie oft?", "How often?")}<Mark {said} of="per" /></span><select bind:value={f.per}><option value="once">{t("Einmal", "Once")}</option><option value="month">{t("Im Monat", "A month")}</option><option value="year">{t("Im Jahr", "A year")}</option></select></label>
      <!-- Two places, whatever the stage asks for: changing it moves nothing. -->
      {#if terms}
        <label class="field"><span>{t("Läuft bis", "Runs until")}</span><input type="date" bind:value={f.runsUntil} /></label>
        <label class="field"><span>{t("Kündigungsfrist", "Notice period")}</span><select disabled={!f.runsUntil} bind:value={f.notice}>{#each periods as p (p)}<option value={p}>{spell(p)}</option>{/each}</select></label>
      {:else if f.stage === "lost"}
        <div class="field all why"><span>{t("Woran lag es?", "What decided it?")}</span>
          <div class="chips" role="radiogroup" aria-label={t("Woran lag es?", "What decided it?")}>{#each [...new Set([f.reason, ...(usual.value ?? [])].filter(Boolean))] as r (r)}<button type="button" class="b" class:p={f.reason === r} role="radio" aria-checked={f.reason === r} onclick={() => (f.reason = f.reason === r ? "" : r)}>{r}</button>{/each}</div>
        </div>
      {:else}
        <label class="field"><span>{t("Entscheidung bis", "Decision due")}</span><input type="date" bind:value={f.closeOn} /></label>
        <label class="field"><span>{t("Ruht bis", "Paused until")}</span><input type="date" bind:value={f.restUntil} /></label>
      {/if}
      <label class="field all"><span>{f.stage === "lost" ? t("Mehr dazu", "More about it") : t("Warum steht es dort?", "Why is it there?")}</span><textarea bind:value={f.why}></textarea></label>
      {#if terms && f.runsUntil}
        <label class="field all"><span>{t("Und danach?", "And after that?")}</span><select bind:value={f.renews}><option value={0}>{t("endet es", "it ends")}</option>{#each [...new Set([1, 3, 6, 12, was.renews])].filter(Boolean).sort((a, b) => a - b) as n (n)}<option value={n}>{n === 12 ? t("geht es ein Jahr weiter", "it goes on for a year") : n === 1 ? t("geht es einen Monat weiter", "it goes on for a month") : t(`geht es ${n} Monate weiter`, `it goes on for ${n} months`)}</option>{/each}</select></label>
      {/if}
    </div>
    {#if terms && deal?.termsQuote}<p class="t2 q">„{deal.termsQuote}“{#if deal.noticeBy}{" "}{t(`Kündigen kann man bis ${onDay(deal.noticeBy).replace(/^am /, "zum ")}.`, `Notice can be given until ${onDay(deal.noticeBy).replace(/^on /, "")}.`)}{/if}</p>{/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="deal" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{#if deal?.runs && terms}<button class="b q l" type="button" onclick={() => (leaves = true)}>{t("Sie hören auf", "They stop")}</button>{/if}{/snippet}
</Sheet>
{/if}

<style>
  form {
    display: grid;
    gap: 18px;
  }
  .q {
    line-height: 1.5;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
</style>
