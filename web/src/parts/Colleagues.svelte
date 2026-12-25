<script lang="ts">
  // Colleagues to choose from: one of them, or several who share.
  import { first } from "@cell/app/words";
  import { t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import type { Mate } from "../api";
  let { people, picked, pick, label, many = false, fixed = false, says = how }: { people: Mate[]; picked: string[]; pick: (sub: string) => void; label: string; /** Several of them. */ many?: boolean; /** Only to look at. */ fixed?: boolean; says?: (m: Mate) => string } = $props();
</script>

<script lang="ts" module>
  /** What there is to say of a colleague, for whoever chooses one. */
  export const how = (m: Mate): string =>
    m.away?.state === "on" ? t(`ist weg, ${first(m.away.toName)} vertritt`, `is away, ${first(m.away.toName)} stands in`)
    : !m.customers ? t("kümmert sich noch um keine Firma", "looks after no company yet")
    : m.customers === 1 ? t("kümmert sich um eine Firma", "looks after one company")
    : t(`kümmert sich um ${m.customers} Firmen`, `looks after ${m.customers} companies`);
</script>

<div class="who" role={many ? "group" : "radiogroup"} aria-label={label}>
  {#each people as m (m.sub)}
    {@const on = picked.includes(m.sub)}
    <button type="button" role={many ? "checkbox" : "radio"} aria-checked={on} disabled={fixed} class:on class:many onclick={() => pick(m.sub)}><Avatar name={m.name} size={32} /><span class="mid"><b>{m.name}</b><small>{says(m)}</small></span>{#if many}<span class="tick" aria-hidden="true">{#if on}<Icon name="check" size={12} />{/if}</span>{/if}</button>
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
    color: inherit;
    text-align: left;
    transition: box-shadow var(--d1) var(--ease), opacity var(--d1) var(--ease);
  }
  button:not(:disabled):hover {
    background: var(--tint2);
  }
  button.on:not(.many) {
    box-shadow: inset 0 0 0 2px var(--ink);
  }
  button.many:not(.on) > :not(.tick) {
    opacity: 0.6;
  }
  .mid {
    display: grid;
    flex: 1;
    min-width: 0;
    line-height: 1.35;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .tick {
    display: grid;
    flex: none;
    place-items: center;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--edge);
  }
  .on .tick {
    background: var(--ink);
    box-shadow: none;
    color: var(--bg-page);
  }
</style>
