<script lang="ts">
  // What the frame needs from the server once someone is in: how much waits,
  // and what the mail cards go by.
  import { data } from "@cell/app";
  import type { Snippet } from "svelte";
  import { api } from "./api";
  import { keepMine, mine } from "./mine.svelte";
  let { children }: { children: Snippet<[number, number]> } = $props();
  $effect(() => void (mine.empty = today.value?.reading.companies === 0));
  keepMine();
  const today = data(() => api.getToday(), ["proposal"]);
  const found = data(() => api.listSearches(), ["search", "prospect"]);
</script>

{@render children(today.value?.cards.length ?? 0, found.value?.searches.reduce((n, s) => n + s.found.filter((p) => p.state === "new").length, 0) ?? 0)}
