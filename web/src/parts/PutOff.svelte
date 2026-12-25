<script lang="ts">
  // What was put off or agreed for later: when it comes back, and back now with a press.
  import { data, day, Doing, plain, t, tell, time } from "@cell/app";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, type Put } from "../api";
  let { onclose }: { onclose: () => void } = $props();
  const later = data(() => Promise.all([api.listProposals({ state: "later" }), api.listProposals({ state: "timed" })]).then((l) => l.flatMap((x) => x.proposals).sort((a, b) => (a.until ?? "").localeCompare(b.until ?? ""))), ["proposal"]);
  const doing = new Doing();
  // A day is a heading, and under it what comes then.
  const days = $derived.by(() => {
    const by = new Map<string, Put[]>();
    for (const p of later.value ?? []) {
      const d = day(p.until ?? "");
      by.set(d, [...(by.get(d) ?? []), p]);
    }
    return [...by];
  });
  const back = (p: Put) =>
    doing.do(async () => {
      await api.postponeProposal({ id: p.id, until: new Date().toISOString() });
      tell(t("Liegt wieder auf Heute.", "It is on Today again."), { undo: true, about: p.title });
      later.again();
      if (later.value?.length === 1) onclose();
    });
</script>

<Sheet title={t("Für später zurückgelegt", "Put off for later")} {onclose}>
  {#if later.fault}<Fault fault={later.fault} again={later.again} />{/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  {#if !later.value}{#if !later.fault}<div class="wait" style:height="180px"></div>{/if}
  {:else if !days.length}<Empty mood="happy" title={t("Nichts liegt für später.", "Nothing is put off.")} text={t("Alles, was offen ist, siehst du auf Heute.", "Everything open is on Today.")} />{/if}
  {#each days as [name, ps] (name)}
    <h3>{name.replace(/^./, (c) => c.toUpperCase())}</h3>
    <ul>
      {#each ps as p (p.id)}
        <li>
          <span class="mid"><b>{p.title}</b><small>{p.state === "timed" ? t(`Zugesagt, geht um ${time(p.until ?? "")} los`, `Agreed, starts at ${time(p.until ?? "")}`) : plain(p.why ?? "")}</small></span>
          <button class="b" disabled={doing.now} onclick={() => back(p)}>{p.state === "timed" ? t("Doch noch nicht", "Not yet after all") : t("Jetzt zeigen", "Show now")}</button>
        </li>
      {/each}
    </ul>
  {/each}
</Sheet>

<style>
  h3 {
    margin: 18px 0 4px;
    color: var(--mute);
    font-size: var(--t-sm);
    font-weight: 500;
  }
  h3:first-of-type {
    margin-top: 4px;
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 12px 0;
  }
  li + li {
    border-top: 1px solid var(--hl);
  }
  .mid {
    display: grid;
    flex: 1;
    gap: 2px;
    min-width: 0;
    line-height: 1.4;
    overflow-wrap: anywhere;
  }
  b {
    font-weight: 500;
  }
  small {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .b {
    flex: none;
  }
</style>
