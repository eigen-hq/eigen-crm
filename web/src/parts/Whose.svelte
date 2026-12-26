<script lang="ts">
  // One's own or the whole team's, and one face per colleague: a tap, and every number is that person's.
  import { here, t, team } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import { more } from "@cell/app";
  import { first } from "@cell/app/words";
  import type { Deal } from "../api";
  import { whose } from "../whose.svelte";
  let { deals }: { /** All of them: who has one gets a face. */ deals: Deal[] } = $props();
  void team();
  const me = $derived(here.me?.person.sub);
  const others = $derived((here.team ?? []).filter((p) => p.sub !== me && deals.some((d) => d.owner === p.sub)));
  // The names come a moment later. That colleagues have deals is known before, so the row stands from the start.
  const some = $derived(here.team ? others.length > 0 : deals.some((d) => d.owner && d.owner !== me));
</script>

{#if here.me?.team && (some || whose.sub)}
  <div class="who" role="radiogroup" aria-label={t("Wessen Geschäfte?", "Whose deals?")} use:more>
    <span class="seg">
      <button role="radio" aria-checked={whose.sub === me} onclick={() => (whose.sub = me!)}>{t("Meine", "Mine")}</button>
      <button role="radio" aria-checked={!whose.sub} onclick={() => (whose.sub = "")}>{t("Alle im Team", "The whole team")}</button>
    </span>
    {#each others as p (p.sub)}<button class="face" role="radio" aria-checked={whose.sub === p.sub} aria-label={p.name} title={p.name} onclick={() => (whose.sub = whose.sub === p.sub ? "" : p.sub)}><Avatar name={p.name} size={32} />{#if whose.sub === p.sub}<b>{first(p.name)}</b>{/if}</button>{/each}
  </div>
{/if}

<style>
  .who {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 46px;
    max-width: 100%;
    padding: 3px;
    margin: -3px -3px 6px;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .seg {
    flex: none;
    flex-wrap: nowrap;
  }
  .face {
    display: inline-flex;
    flex: none;
    align-items: center;
    gap: 8px;
    padding: 2px;
    border: 0;
    border-radius: var(--r-pill);
    background: none;
    opacity: 0.8;
  }
  .face:hover {
    opacity: 1;
  }
  .face[aria-checked="true"] {
    padding-right: 14px;
    background: var(--ink);
    color: var(--bg-page);
    opacity: 1;
  }
  .face b {
    font-size: var(--t-sm);
    font-weight: 500;
  }
</style>
