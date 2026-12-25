<script lang="ts">
  // What to know before one calls, meets or writes to them: an overdue
  // invoice, a complaint. It comes from the company's other apps while
  // somebody looks, so it is always of now. Nothing there, nothing shown.
  import Icon from "@cell/ui/Icon.svelte";
  import { data } from "@cell/app";
  import { api } from "../api";
  import Calm from "./Calm.svelte";
  let { company, tip = true }: { company: number; /** What to do first, where nothing beside it says so. */ tip?: boolean } = $props();
  const around = data(async () => (company ? await api.getAround({ id: company }) : undefined), ["deal"]);
  const says = $derived((around.value?.says ?? []).slice(0, 3));
</script>

<Calm open={says.length > 0}>
  <div class="mind" role="note">
    <Icon name="info" size={18} />
    <div>
      {#each says as s (s.text)}
        <p>{#if s.url}<a href={s.url} target="_blank" rel="noreferrer">{s.text}</a>{:else}{s.text}{/if}{#if tip && s.tip}{" "}<b>{s.tip}</b>{/if}</p>
      {/each}
    </div>
  </div>
</Calm>

<style>
  .mind {
    display: flex;
    gap: 12px;
    padding: 12px 16px;
    border-radius: var(--r-md);
    box-shadow: inset 0 0 0 1.5px var(--ink);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
  .mind :global(svg) {
    flex: none;
    margin-top: 2px;
  }
  .mind > div {
    display: grid;
    gap: 4px;
    min-width: 0;
  }
  a {
    color: inherit;
    text-decoration-color: var(--edge);
    text-underline-offset: 3px;
  }
  a:hover {
    text-decoration-color: currentColor;
  }
  b {
    font-weight: 600;
  }
</style>
