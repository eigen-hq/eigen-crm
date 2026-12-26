<script lang="ts">
  // What they want to win in a quarter: one amount, and one for single colleagues where they have their own.
  import { Doing, here, Said, t, team, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Mark from "@cell/app/Mark.svelte";
  import Say from "@cell/app/Say.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { amount, api, cents, lastMonth, monthName, quarterOf, reads, type Goal } from "../api";
  let { g, onclose }: { /** The one that is set, of all of them together. */ g?: Goal; onclose: () => void } = $props();
  void team();
  // What only single ones have is theirs: the sum of it is not a goal of its own.
  const begin = (g?: Goal) => ({
    quarter: g?.quarter ?? quarterOf(),
    per: g?.per ?? ("year" as Goal["per"]),
    all: g && g.amount !== (g.people ?? []).reduce((n, p) => n + p.amount, 0) ? amount(g.amount) : "",
    parts: Object.fromEntries((g?.people ?? []).map((p) => [p.owner, amount(p.amount)])) as Record<string, string>,
  });
  // svelte-ignore state_referenced_locally
  const was = begin(g), later = was.quarter === quarterOf() ? quarterOf(1) : quarterOf();
  const f = $state({ ...was, parts: { ...was.parts } });
  // svelte-ignore state_referenced_locally
  const said = new Said(f, reads("goal", g ? "goal" : ""), { fresh: !g, show: { all: amount, parts: (x: Record<string, number>) => ({ ...was.parts, ...Object.fromEntries(Object.entries(x).map(([k, n]) => [k, amount(n)])) }) } });
  const example = $derived((here.team ?? []).find((p) => p.sub !== here.me?.person.sub)?.name.split(" ")[0]);
  const same = $derived(f.quarter === was.quarter && f.per === was.per);
  const goals = $derived([{ owner: "", now: f.all, was: was.all }, ...(here.team ?? []).map((p) => ({ owner: p.sub, now: f.parts[p.sub] ?? "", was: was.parts[p.sub] ?? "" }))]
    .filter((x) => (cents(x.now) ?? 0) !== (same ? (cents(x.was) ?? 0) : 0)).map((x) => ({ ...(x.owner ? { owner: x.owner } : {}), amount: cents(x.now) ?? 0 })));
  const doing = new Doing();
  const save = (form: HTMLFormElement) => doing.do(async () => {
    if (!(await said.ready(form))) return;
    if (goals.length) await api.setGoal({ quarter: f.quarter, per: f.per, goals });
    onclose();
    if (goals.length) tell(t("Gemerkt. Ab jetzt steht hier, wie weit ihr seid.", "Noted. From now on this shows how far you are."), { undo: true });
  }, true);
</script>

<Sheet title={t("Was wollt ihr gewinnen?", "What do you want to win?")} {onclose}>
  <form id="goal" novalidate onsubmit={(e) => (e.preventDefault(), save(e.currentTarget))}>
    <Say {said} kind="company" hint={example ? t(`Bis Ende März 60.000 €, davon ${example} 20.000`, `By the end of March €60,000, ${example} 20,000 of it`) : t("Bis Ende März 60.000 €", "By the end of March €60,000")} />
    <div class="seg" role="radiogroup" aria-label={t("Bis wann?", "Until when?")}>
      {#each [...new Set([was.quarter, later, f.quarter])].sort() as q (q)}<button type="button" role="radio" aria-checked={f.quarter === q} onclick={() => (f.quarter = q)}>{t(`Bis Ende ${monthName(lastMonth(q))}`, `Until the end of ${monthName(lastMonth(q))}`)}</button>{/each}
    </div>
    <div class="fields">
      <label class="field"><span>{(here.team?.length ?? 1) > 1 ? t("Alle zusammen, in Euro", "All together, in euros") : t("Neues Geschäft in Euro", "New business in euros")}</span><input inputmode="decimal" bind:value={f.all} /></label>
      <label class="field"><span>{t("Gemeint ist", "This means")}<Mark {said} of="per" /></span><select bind:value={f.per}><option value="year">{t("was jedes Jahr hereinkommt", "what comes in every year")}</option><option value="once">{t("was einmal hereinkommt", "what comes in once")}</option></select></label>
    </div>
    {#if here.me?.team && (here.team?.length ?? 0) > 1}
      <fieldset>
        <legend>{t("Davon, wenn jemand ein eigenes Ziel hat", "Of that, if somebody has a goal of their own")}</legend>
        {#each here.team ?? [] as p (p.sub)}<label class="one"><Avatar name={p.name} size={28} /><span class="cut">{p.name}</span><input class="in" inputmode="decimal" aria-label={t(`Ziel von ${p.name} in Euro`, `Goal of ${p.name} in euros`)} bind:value={() => f.parts[p.sub] ?? "", (x) => (f.parts[p.sub] = x)} /></label>{/each}
      </fieldset>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="goal" disabled={doing.now}>{t("Merken", "Keep it")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 18px;
  }
  .seg {
    justify-self: start;
  }
  fieldset {
    display: grid;
    gap: 8px;
    width: 100%;
    padding: 0;
    margin: 0;
    border: 0;
  }
  legend {
    padding: 0 0 8px;
    color: var(--t2);
    font-size: var(--t-sm);
  }
  .one {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) 130px;
    align-items: center;
    gap: 12px;
  }
</style>
