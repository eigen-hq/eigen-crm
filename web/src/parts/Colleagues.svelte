<script lang="ts">
  // Who takes over: one of the colleagues, the one with the most room picked already.
  import { first } from "@cell/app/words";
  import { t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import type { Mate } from "../api";
  let { people, to, set, label, room = false }: { people: Mate[]; /** They stand in the order of who has room: the first says so. */ room?: boolean; to: string; set: (sub: string) => void; label: string } = $props();
  const how = (m: Mate) => (m.away?.state === "on" ? t(`ist weg, ${first(m.away.toName)} vertritt`, `is away, ${first(m.away.toName)} stands in`) : m.customers === 1 ? t("kümmert sich um eine Firma", "looks after one company") : t(`kümmert sich um ${m.customers} Firmen`, `looks after ${m.customers} companies`));
</script>

<div class="who" role="radiogroup" aria-label={label}>
  {#each people as m, i (m.sub)}
    <button type="button" role="radio" aria-checked={to === m.sub} class:on={to === m.sub} onclick={() => set(m.sub)}><Avatar name={m.name} size={32} /><span><b>{m.name}</b><small>{how(m)}{#if room && !i && people.length > 1 && m.away?.state !== "on"}{t(", hat am meisten Platz", ", has the most room")}{/if}</small></span></button>
  {/each}
</div>

<style>
  .who {
    display: grid;
    gap: 6px;
  }
  button {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 56px;
    padding: 8px 14px;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    text-align: left;
    transition: box-shadow var(--d1) var(--ease);
  }
  button:hover {
    background: var(--tint2);
  }
  button.on {
    box-shadow: inset 0 0 0 2px var(--ink);
  }
  span {
    display: grid;
    line-height: 1.35;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
