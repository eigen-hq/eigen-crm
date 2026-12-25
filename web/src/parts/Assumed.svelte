<script lang="ts">
  // What a list does not say and somebody has to know: each is decided already, with its reason, and is
  // changed here in one step. Nothing waits for an answer.
  import { data, list, num, t } from "@cell/app";
  import { first } from "@cell/app/words";
  import { api, some, type Preview } from "../api";
  type In = NonNullable<Parameters<typeof api.readContacts>[0]>;
  let { p, nothing, busy, set }: { p: Preview; nothing: boolean; busy: boolean; set: (change: Partial<In>) => void } = $props();
  const team = data(() => (p.owners.length ? api.getTeam() : Promise.resolve(undefined)), []);
  const here = $derived((team.value?.people ?? []).filter((m) => !m.gone).map((m) => m.name));
  const hand = (name: string, to: string) => set({ owners: p.owners.map((o) => ({ name: o.name, to: o.name === name ? to : o.to })) });
  const per = $derived(p.per);
  // Whom letters such as JK fit, as it was before anybody chose.
  const codes: Record<string, string> = $state({});
  $effect(() => {
    for (const o of p.owners) if (o.guess) codes[o.name] ??= o.to;
  });
</script>

<section class="card stack">
  <h2 class="vh">{t("Was ich angenommen habe", "What I assumed")}</h2>
  {#if p.askCustomers && !nothing}
    <div class="q"><span><b id="cust">{t("Das sind eure Kunden", "These are your customers")}</b><small>{p.said || t("Die Liste sagt nichts dazu.", "The list does not say.")} {p.customers ? t("Wer gekauft hat, darf auch per Mail von ähnlichen Angeboten hören.", "Anyone who has bought from you may get similar offers by email.") : t("Solange das aus ist, schreibe ich ihnen keine Werbung per Mail.", "While this is off, I will not email them any advertising.")}</small></span><button class="sw" role="switch" aria-checked={p.customers} aria-labelledby="cust" disabled={busy} onclick={() => set({ customers: !p.customers })}></button></div>
  {/if}
  {#each p.owners as o, i (o.name)}
    <div class="q wide">
      <span><b id="own{i}">{t(`${some(o.companies, "Kunde", "Kunden")} von ${o.name}`, `${some(o.companies, "customer", "customers")} of ${o.name}`)}</b>
        <small>{o.guess ? t(`Das Kürzel passt zu ${codes[o.name] ?? o.to}. Falls jemand anderes gemeint ist, wähl hier.`, `The letters fit ${codes[o.name] ?? o.to}. If somebody else is meant, choose here.`) : t(`${first(o.name)} ist hier nicht dabei.`, `${first(o.name)} is not here.`)} {o.guess && o.to === codes[o.name] ? "" : o.to === "all" ? t(`Ich verteile sie gleichmäßig auf ${list(o.over.map(first))}.`, `I spread them evenly across ${list(o.over.map(first))}.`) : o.to === "nobody" ? t("Sie bleiben erst einmal ohne jemanden, der sich kümmert.", "For now, nobody looks after them.") : t(`${first(o.to)} übernimmt sie.`, `${first(o.to)} takes them over.`)}</small></span>
      <select aria-labelledby="own{i}" class="in" disabled={busy} value={o.to} onchange={(e) => hand(o.name, e.currentTarget.value)}>
        {#if o.over.length > 1 || o.to === "all"}<option value="all">{t("Gleichmäßig verteilen", "Spread evenly")}</option>{/if}
        {#each [...new Set([...here, ...(["all", "nobody"].includes(o.to) ? [] : [o.to])])] as m (m)}<option value={m}>{m}</option>{/each}
        <option value="nobody">{t("Erst einmal niemand", "Nobody for now")}</option>
      </select>
    </div>
  {/each}
  {#if per}
    <div class="q wide">
      <span><b id="per">{t("Zählen die Beträge einmal oder jedes Jahr?", "Are the amounts one-off or yearly?")}</b>
        <small>{t("Die Liste sagt es nicht.", "The list does not say.")} {per.per === "name" ? t(`${num(per.yearly)} mit ${list(per.words.map((w) => `„${w}“`))} im Namen nehme ich jedes Jahr, die anderen ${num(per.once)} einmal.`, `${num(per.yearly)} with ${list(per.words.map((w) => `“${w}”`))} in their name I take as yearly, the other ${num(per.once)} as once.`) : per.per === "once" ? t("Ich nehme sie einmal.", "I count them as one-off.") : per.per === "year" ? t("Ich nehme sie jedes Jahr.", "I count them as yearly.") : t("Ich nehme sie jeden Monat.", "I count them as monthly.")}</small></span>
      <select aria-labelledby="per" class="in" disabled={busy} value={per.per} onchange={(e) => set({ per: e.currentTarget.value as typeof per.per })}>
        {#if per.yearly && per.once}<option value="name">{t("Je nach Name", "By their name")}</option>{/if}
        <option value="once">{t("Alle einmal", "All one-off")}</option>
        <option value="year">{t("Alle jedes Jahr", "All yearly")}</option>
        <option value="month">{t("Alle jeden Monat", "All monthly")}</option>
      </select>
    </div>
  {/if}
</section>

<style>
  .stack {
    gap: 20px;
  }
  .q {
    display: flex;
    align-items: center;
    gap: 12px 20px;
  }
  .wide {
    flex-wrap: wrap;
  }
  .q > span {
    flex: 1;
    min-width: 0;
  }
  .wide > span {
    flex-basis: 15rem;
  }
  select {
    flex: 0 1 13rem;
    width: auto;
  }
  b {
    font-weight: 600;
  }
  small {
    display: block;
    margin-top: 2px;
    color: var(--mute);
    font-size: var(--t-sm);
    line-height: 1.45;
    text-wrap: pretty;
  }
</style>
