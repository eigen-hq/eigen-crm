<script lang="ts">
  // Someone's customers need someone else: the one with the most room is
  // proposed, another is one tap away.
  import { data, t, type CardProps } from "@cell/app";
  import { api } from "../api";
  import Colleagues from "../parts/Colleagues.svelte";
  let { input, change, done }: CardProps = $props();
  const team = data(() => api.getTeam(), []);
  const people = $derived((team.value?.people ?? []).filter((m) => m.sub !== input.from && !m.gone && (!done || m.sub === input.to)));
</script>

{#if team.value}<Colleagues {people} to={input.to ?? ""} set={(to) => !done && change({ to })} label={t("Wer übernimmt?", "Who takes over?")} />{/if}
