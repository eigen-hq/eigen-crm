<script lang="ts">
  // What else one can do with a deal, behind three dots.
  import { t } from "@cell/app";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import type { Deal } from "../api";
  import type { Moving } from "../moving.svelte";
  let { d, moving }: { d: Deal; moving: Moving } = $props();
</script>

<span class="w"><Menu class="dots" label={t(`Mehr zu ${d.company}`, `More about ${d.company}`)} items={moving.ways(d)}><Icon name="dots" size={16} /></Menu></span>

<style>
  .w {
    flex: none;
  }
  .w :global(.dots) {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: var(--mute);
  }
  .w :global(.dots:hover) {
    background: var(--field);
    color: var(--ink);
  }
</style>
