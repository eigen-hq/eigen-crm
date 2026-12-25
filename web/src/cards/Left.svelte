<script lang="ts">
  // Somebody who no longer works there, to be taken out: who it is, so that nobody is mistaken for them.
  import { ago, data, t, type CardProps } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import { api } from "../api";
  let { input }: CardProps = $props();
  const p = data(async () => (input.personId ? (await api.getPerson({ id: Number(input.personId) })).person : undefined), ["person"]);
</script>

{#if p.value}
  <div class="who"><Avatar name={p.value.name} size={36} /><p><b>{p.value.name}</b><small>{[p.value.role, p.value.lastAt && t(`letzter Kontakt ${ago(p.value.lastAt)}`, `last contact ${ago(p.value.lastAt)}`)].filter(Boolean).join(", ")}</small></p></div>
{/if}

<style>
  .who {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  p {
    display: grid;
    line-height: 1.4;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
