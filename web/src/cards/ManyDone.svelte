<script lang="ts">
  // What came of a message to many, once: who wrote back and wants something, and whom it did not reach.
  import { data, t, type CardProps } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { api } from "../api";
  import ManyBack from "../parts/ManyBack.svelte";
  let { input }: CardProps = $props();
  const many = data(() => api.getMany({ id: input.id }), ["many_to", "moment", "proposal"]);
</script>

{#if many.fault && !many.value}<Fault fault={many.fault} small />
{:else if !many.value}<div class="wait" style:height="180px"></div>
{:else}<ManyBack v={many.value} most={4} /><p><a class="lk" href="/many/{input.id}">{t("Die ganze Rundmail", "The whole message")}</a></p>{/if}
