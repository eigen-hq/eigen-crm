<script lang="ts">
  // Something promised. One press says it is done; the sentence it was read
  // from is one click away.
  import { ago, day, daysTo, Doing, t, tell, view } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Promised } from "../api";
  let { p, company = false, open }: { p: Promised; /** Name the company too. */ company?: boolean; open?: (moment: number) => void } = $props();
  const doing = new Doing();
  const kept = $derived(p.state === "kept"), late = $derived(p.state === "open" && !!p.due && daysTo(p.due) < 0);
  const set = (state: "kept" | "open" | "dropped") =>
    doing.do(async () => {
      await api.updatePromise({ id: p.id, state });
      if (state !== "open") tell(state === "dropped" ? t("Weggelassen.", "Left out.") : p.ours ? t("Gehalten. Schön.", "Kept. Nice.") : t("Gut, ist da.", "Good, it is here."), { undo: true });
    });
</script>

<div class="row">
  <button class="tick" class:kept disabled={doing.now} aria-pressed={kept} aria-label={kept ? t(`${p.text}: doch noch offen`, `${p.text}: still open after all`) : t(`${p.text}: erledigt`, `${p.text}: done`)} onclick={() => set(kept ? "open" : "kept")}><Icon name="check" size={12} /></button>
  <div class="mid">
    <span class:kept>{p.text}</span>
    <small>
      {#if company}<a href="/companies/{p.companyId}">{p.company}</a>{:else if !p.ours && p.person}{p.person}{/if}{#if p.quote && p.momentId && open}{#if company || (!p.ours && p.person)},{" "}{/if}<button class="q" title={p.quote} onclick={() => (p.fileId ? view({ id: p.fileId, name: p.file ?? "" }) : open(p.momentId!))}>{p.fileId ? t(`steht in ${p.file}`, `stands in ${p.file}`) : t("wo das steht", "where it says so")}</button>{/if}
    </small>
  </div>
  {#if p.due && !kept}<span class="due" class:late title={ago(p.due)}>{late ? t("war fällig ", "was due ") : ""}{day(p.due)}</span>{/if}
</div>

<style>
  .row {
    align-items: flex-start;
    padding-block: 10px;
  }
  .tick {
    flex: none;
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    margin-top: 1px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    box-shadow: inset 0 0 0 1.5px var(--hl3);
    color: transparent;
    transition: background var(--d1) var(--ease), color var(--d1) var(--ease), box-shadow var(--d1) var(--ease);
  }
  .tick:hover {
    box-shadow: inset 0 0 0 1.5px var(--ink);
    color: var(--ink);
  }
  .tick.kept {
    background: var(--ink);
    box-shadow: none;
    color: var(--bg-page);
  }
  .mid {
    display: grid;
    gap: 2px;
    line-height: 1.4;
  }
  span.kept {
    color: var(--mute);
    text-decoration: line-through;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  small a:hover,
  .q:hover {
    color: var(--ink);
  }
  .q {
    padding: 0;
    border: 0;
    background: none;
    color: inherit;
    font-size: inherit;
    text-decoration: underline;
    text-decoration-color: var(--hl3);
    text-underline-offset: 3px;
  }
  .due {
    color: var(--mute);
    font-size: var(--t-sm);
    white-space: nowrap;
  }
  .late {
    color: var(--ink);
    font-weight: 500;
  }
</style>
