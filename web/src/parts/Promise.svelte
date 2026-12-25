<script lang="ts">
  // Something promised. One press on its left says it is done, one on what
  // was promised opens the sentence it was read from.
  import { ago, day, daysTo, Doing, t, tell, view } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Promised } from "../api";
  import Source from "./Source.svelte";
  let { p, company = false, open }: { p: Promised; /** Name the company too. */ company?: boolean; open?: (moment: number) => void } = $props();
  const doing = new Doing();
  const kept = $derived(p.state === "kept"), late = $derived(p.state === "open" && !!p.due && daysTo(p.due) < 0);
  const set = (state: "kept" | "open" | "dropped") =>
    doing.do(async () => {
      await api.updatePromise({ id: p.id, state });
      if (state !== "open") tell(state === "dropped" ? t("Weggelassen.", "Left out.") : p.ours ? t("Gehalten. Schön.", "Promise kept. Nice.") : t("Gut, ist da.", "Good, it has arrived."), { undo: true });
    });
</script>

<div class="row">
  <button class="tick" class:kept disabled={doing.now} aria-pressed={kept} aria-label={kept ? t(`${p.text}: doch noch offen`, `${p.text}: still open after all`) : t(`${p.text}: erledigt`, `${p.text}: done`)} onclick={() => set(kept ? "open" : "kept")}><i><Icon name="check" size={12} /></i></button>
  <div class="mid">
    {#if p.quote && p.momentId && open}<button class="says" title={p.quote} onclick={() => (p.fileId ? view({ id: p.fileId, name: p.file ?? "" }) : open(p.momentId!))}><span class:kept>{p.text}</span>{" "}<Source /></button>
    {:else}<span class:kept>{p.text}</span>{/if}
    {#if company}<small><a class="cut" href="/companies/{p.companyId}">{p.company}</a></small>{:else if !p.ours && p.person}<small>{p.person}</small>{/if}
  </div>
  {#if p.due && !kept}<span class="due" class:late title={ago(p.due)}>{late ? t("war fällig ", "was due ") : ""}{day(p.due)}</span>{/if}
</div>

<style>
  .row {
    align-items: flex-start;
    gap: 1px;
    padding: 2px 12px 2px 0;
  }
  /* For a thumb that walks: larger than what one sees. */
  .tick {
    flex: none;
    display: grid;
    place-items: center;
    width: 45px;
    height: 44px;
    padding: 0;
    border: 0;
    background: none;
    color: transparent;
  }
  .tick i {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--hl3);
    transition: background var(--d1) var(--ease), color var(--d1) var(--ease), box-shadow var(--d1) var(--ease);
  }
  .tick:hover {
    color: var(--ink);
  }
  .tick:hover i {
    box-shadow: inset 0 0 0 1.5px var(--ink);
  }
  .tick.kept {
    color: var(--bg-page);
  }
  .tick.kept i {
    background: var(--ink);
    box-shadow: none;
  }
  .mid {
    display: grid;
    justify-items: start;
    align-content: center;
    min-height: 44px;
    padding-block: 10px;
    line-height: 1.4;
  }
  .says {
    min-height: 24px;
    padding: 0;
    border: 0;
    background: none;
    text-align: left;
    line-height: inherit;
  }
  .says :global(.src) {
    margin-left: 4px;
    vertical-align: baseline;
  }
  span.kept {
    color: var(--mute);
    text-decoration: line-through;
  }
  small {
    display: grid;
    max-width: 100%;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  small a {
    min-height: 24px;
    line-height: 24px;
  }
  small a:hover {
    color: var(--ink);
  }
  .due {
    padding-top: 12px;
    color: var(--mute);
    font-size: var(--t-sm);
    white-space: nowrap;
  }
  .late {
    color: var(--ink);
    font-weight: 500;
  }
</style>
