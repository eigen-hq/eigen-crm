<script lang="ts">
  // What moving a deal asks for: why it did not come off, why they stop, or the deal itself to put right.
  import type { Moving } from "../moving.svelte";
  import DealSheet from "./DealSheet.svelte";
  import Reason from "./Reason.svelte";
  let { moving }: { moving: Moving } = $props();
</script>

{#if moving.edit}<DealSheet deal={moving.edit} company={moving.edit.companyId} onclose={() => (moving.edit = undefined)} />{/if}
{#if moving.ask}<Reason deal={moving.ask} onclose={() => (moving.ask = undefined)} />{/if}
{#if moving.leave}<Reason deal={moving.leave} leaves onclose={() => (moving.leave = undefined)} />{/if}
