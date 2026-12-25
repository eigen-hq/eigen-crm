<script lang="ts">
  // Won or lost: what decided it, in the words people gave, and the deals
  // behind each reason with the sentence that says so.
  import { ago, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import type { Snippet } from "svelte";
  import type { Deal, Outlook } from "../api";
  import MomentSheet from "./MomentSheet.svelte";
  let { deals, won, o, menu, reason }: { deals: Deal[]; won: boolean; o?: Outlook; menu: Snippet<[Deal]>; /** Asks what decided a deal. */ reason: (d: Deal) => void } = $props();
  const why = $derived((o?.why ?? []).filter((w) => w.won === won));
  const most = $derived(Math.max(1, ...why.map((w) => w.count)));
  let picked = $state(""), all = $state(false), moment = $state(0);
  // The page's list goes back a few months, the reasons a year.
  const shown = $derived(why.find((w) => w.reason === picked)?.deals ?? [...deals, ...why.flatMap((w) => w.deals).filter((d) => !deals.some((x) => x.id === d.id))].sort((a, b) => b.stageAt.localeCompare(a.stageAt)));
</script>

<section class="card">
  <h2 class="ct"><Icon name={won ? "check" : "past"} />{won ? t("Gewonnen, und warum", "Won, and why") : t("Diesmal nicht, und warum", "Not this time, and why")}</h2>
  {#if why.length}
    <div class="why" role="group" aria-label={t("Gründe", "Reasons")}>
      {#each why.slice(0, 5) as w (w.reason)}
        <button aria-pressed={picked === w.reason} onclick={() => ((picked = picked === w.reason ? "" : w.reason), (all = false))}>
          <span>{w.reason}</span><i class:won aria-hidden="true" style:width="{(w.count / most) * 100}%"></i><b>{w.count}</b>
        </button>
      {/each}
    </div>
  {/if}
  <div class="rows">
    {#each all || picked ? shown : shown.slice(0, 4) as d (d.id)}
      <div class="row">
        <a class="ln" href="/companies/{d.companyId}"><Avatar name={d.company} company size={32} web={d.web} /><span class="mid"><b class="cut">{d.company}</b><small class="cut">{picked || !d.reason ? d.title : d.reason}, {ago(d.stageAt)}</small></span></a>
        {#if !won && !d.reason}<button class="b" onclick={() => reason(d)}>{t("Woran lag es?", "What decided it?")}</button>{/if}
        {@render menu(d)}
      </div>
      {#if picked && d.quote}<blockquote>„{d.quote}“{#if d.momentId}{" "}<button class="lk" onclick={() => (moment = d.momentId!)}>{t("Ganz lesen", "Read it all")}</button>{/if}</blockquote>{/if}
    {/each}
  </div>
  {#if shown.length > 4 && !all && !picked}<button class="b" onclick={() => (all = true)}>{t(`Alle ${shown.length} zeigen`, `Show all ${shown.length}`)}</button>{/if}
</section>
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}

<style>
  .why {
    display: grid;
    gap: 2px;
    margin: 0 -10px 14px;
  }
  .why button {
    display: grid;
    grid-template-columns: minmax(110px, 34%) minmax(0, 1fr) 24px;
    align-items: center;
    gap: 12px;
    min-height: 34px;
    padding: 4px 10px;
    border: 0;
    border-radius: 10px;
    background: none;
    text-align: left;
  }
  .why button:hover,
  .why button[aria-pressed="true"] {
    background: var(--tint-ink);
  }
  .why span {
    overflow-wrap: anywhere;
    line-height: 1.3;
  }
  .why i {
    height: 10px;
    border-radius: 0 4px 4px 0;
    background: color-mix(in oklch, var(--ink) 36%, transparent);
  }
  .why i.won {
    background: var(--g1);
  }
  .why b {
    color: var(--t2);
    font-variant-numeric: tabular-nums;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .ln {
    display: flex;
    flex: 1;
    min-width: 0;
    align-items: center;
    gap: 12px;
  }
  .row .mid {
    display: grid;
    min-width: 0;
  }
  blockquote {
    margin: 0 12px 10px 56px;
    color: var(--t2);
    line-height: 1.5;
  }
  .lk {
    padding: 0;
    border: 0;
    background: none;
  }
  section > .b {
    margin-top: 8px;
  }
</style>
