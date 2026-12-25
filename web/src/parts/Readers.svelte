<script lang="ts">
  // Who gets to see the mail: said where one connects a mailbox, and the same when one asks the line.
  import { data } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  const all = data(() => api.getReaders(), ["kit_person", "kit_setting"]);
</script>

{#if all.value}
  <ul>
    <li><Icon name="ai" size={16} /><span>{all.value.ai}</span></li>
    <li><Icon name="shield" size={16} /><span>{all.value.kept}</span></li>
    <li><Icon name="team" size={16} /><span>{all.value.seen}</span></li>
  </ul>
{/if}

<style>
  ul {
    display: grid;
    gap: 8px;
    margin: 0;
    padding: 8px 0 0;
    list-style: none;
    color: var(--t2);
    font-size: var(--t-sm);
    line-height: 1.5;
  }
  li {
    display: flex;
    gap: 10px;
  }
  li :global(svg) {
    flex: none;
    margin-top: 2px;
    color: var(--mute);
  }
</style>
