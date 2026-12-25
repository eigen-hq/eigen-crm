<script lang="ts">
  // Someone's customers need someone else: how they are best shared is
  // proposed, and a colleague more or less is one tap away.
  import { data, type CardProps } from "@cell/app";
  import { api } from "../api";
  import Split from "../parts/Split.svelte";
  let { input, change, done }: CardProps = $props();
  const team = data(() => api.getTeam(), []);
  const people = $derived((team.value?.people ?? []).filter((m) => m.sub !== input.from && !m.gone));
</script>

{#if team.value}<Split from={input.from} {people} among={input.among?.length ? input.among : input.to ? [input.to] : []} set={(among) => change({ among, to: "" })} fixed={!!done} />{/if}
