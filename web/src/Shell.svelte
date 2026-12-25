<script lang="ts">
  // What the frame needs from the server once someone is in: how much waits,
  // and what the mail cards go by.
  import { data, daysTo, keep, later, net, type Wanted } from "@cell/app";
  import type { Snippet } from "svelte";
  import { api } from "./api";
  import { calls } from "./calls.svelte";
  import { keepMine, mine } from "./mine.svelte";
  let { children }: { children: Snippet<[number, number]> } = $props();
  $effect(() => void (mine.empty = today.value?.reading.companies === 0));
  keepMine();
  calls.wake();
  const today = data(() => api.getToday(), ["proposal", "moment"]);
  const found = data(() => api.listSearches(), ["search", "prospect"]);
  // Read on the way, also where there is no network: the day itself, its meetings and the companies they are
  // with. What their other apps say about them is not among it: that is of now or not at all.
  $effect(() => {
    const v = today.value;
    if (!v || net.away) return;
    const all: Wanted[] = [["getToday", {}, v], ["listMailboxes", {}], ["getSettings", {}], ["listMany", {}], ["listLog", { via: "auto", limit: 5 }]];
    const near = v.ahead.filter((m) => daysTo(m.at) <= 1), just = v.cards.filter((c) => ["after", "brief"].includes(c.proposal.kind));
    for (const id of new Set([...near.map((m) => m.id), ...just.map((c) => Number(c.proposal.input.momentId))])) all.push(["getMeeting", { id }], ["getMoment", { id }]);
    for (const id of new Set([...near.map((m) => m.companyId), ...just.map((c) => c.company?.id)])) if (id) all.push(["getCompany", { id }]);
    for (const c of v.cards) if (c.proposal.input.replyTo) all.push(["getMoment", { id: Number(c.proposal.input.replyTo) }]);
    void keep(all);
  });
</script>

{@render children(today.value?.cards.filter((c) => !later.settled(c.proposal.id)).length ?? 0, found.value?.searches.reduce((n, s) => n + s.found.filter((p) => p.state === "new").length, 0) ?? 0)}
