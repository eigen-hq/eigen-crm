<script lang="ts">
  // What they want to win in a quarter: one amount, and one for single colleagues where they have their own.
  import { Doing, here, t, team, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, cents, lastMonth, monthName, quarterOf, type Goal } from "../api";
  let { g, onclose }: { /** The one that is set, of all of them together. */ g?: Goal; onclose: () => void } = $props();
  void team();
  const say = (n?: number) => (n ? String(n / 100) : "");
  // What only single ones have is theirs: the sum of it is not a goal of its own.
  const begin = (g?: Goal) => ({
    quarter: g?.quarter ?? quarterOf(),
    per: g?.per ?? ("year" as Goal["per"]),
    all: g && g.amount !== (g.people ?? []).reduce((n, p) => n + p.amount, 0) ? say(g.amount) : "",
    parts: Object.fromEntries((g?.people ?? []).map((p) => [p.owner, say(p.amount)])) as Record<string, string>,
  });
  // svelte-ignore state_referenced_locally
  const was = begin(g), later = was.quarter === quarterOf() ? quarterOf(1) : quarterOf();
  let f = $state({ ...was, parts: { ...was.parts } });
  const same = $derived(f.quarter === was.quarter && f.per === was.per);
  const goals = $derived([{ owner: "", now: f.all, was: was.all }, ...(here.team ?? []).map((p) => ({ owner: p.sub, now: f.parts[p.sub] ?? "", was: was.parts[p.sub] ?? "" }))]
    .filter((x) => (cents(x.now) ?? 0) !== (same ? (cents(x.was) ?? 0) : 0)).map((x) => ({ ...(x.owner ? { owner: x.owner } : {}), amount: cents(x.now) ?? 0 })));
  const doing = new Doing();
  const save = () => doing.do(async () => {
    if (goals.length) await api.setGoal({ quarter: f.quarter, per: f.per, goals });
    onclose();
    if (goals.length) tell(t("Gemerkt. Ab jetzt steht hier, wie weit ihr seid.", "Noted. From now on this shows how far you are."), { undo: true });
  }, true);
</script>

<Sheet title={t("Was wollt ihr gewinnen?", "What do you want to win?")} {onclose}>
  <form id="goal" onsubmit={(e) => (e.preventDefault(), save())}>
    <div class="seg" role="radiogroup" aria-label={t("Bis wann?", "Until when?")}>
      {#each [was.quarter, later].sort() as q (q)}<button type="button" role="radio" aria-checked={f.quarter === q} onclick={() => (f.quarter = q)}>{t(`Bis Ende ${monthName(lastMonth(q))}`, `Until the end of ${monthName(lastMonth(q))}`)}</button>{/each}
    </div>
    <!-- svelte-ignore a11y_autofocus -->
    <label class="field"><span>{(here.team?.length ?? 1) > 1 ? t("Alle zusammen, in Euro", "All together, in euros") : t("Neues Geschäft in Euro", "New business in euros")}</span><input inputmode="decimal" autofocus bind:value={f.all} placeholder="60.000" /></label>
    <label class="field"><span>{t("Gemeint ist", "This means")}</span><select bind:value={f.per}><option value="year">{t("was jedes Jahr hereinkommt", "what comes in every year")}</option><option value="once">{t("was einmal hereinkommt", "what comes in once")}</option></select></label>
    {#if here.me?.team && (here.team?.length ?? 0) > 1}
      <fieldset>
        <legend>{t("Davon, wenn jemand ein eigenes Ziel hat", "Of that, if somebody has a goal of their own")}</legend>
        {#each here.team ?? [] as p (p.sub)}<label class="one"><Avatar name={p.name} size={28} /><span class="cut">{p.name}</span><input class="in" inputmode="decimal" aria-label={t(`Ziel von ${p.name} in Euro`, `Goal of ${p.name} in euros`)} bind:value={() => f.parts[p.sub] ?? "", (x) => (f.parts[p.sub] = x)} /></label>{/each}
      </fieldset>
    {/if}
    <p class="mute small">{t("Du kannst es mir auch einfach sagen: „Im ersten Quartal wollen wir 60.000 € neu gewinnen, Ben 20.000 €“.", "You can also just tell me: “In the first quarter we want to win €60,000 of new business, Ben €20,000”.")}</p>
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="goal" disabled={doing.now}>{t("Merken", "Keep it")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 18px;
    justify-items: start;
  }
  .field {
    width: 100%;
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
