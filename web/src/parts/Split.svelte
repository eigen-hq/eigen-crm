<script lang="ts">
  // Somebody's customers go to several: everybody gets those they know already, and whoever has the most
  // room the rest. A tap takes a colleague out or in, and the numbers follow.
  import { data, list, num, t } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { api, some, type Mate, type Team } from "../api";
  import Colleagues, { how } from "./Colleagues.svelte";
  let { from, people, among, set, fixed = false }: { /** Whose they are; nobody: those without anyone. */ from: string; people: Team["people"]; /** Only these; nobody named: whoever fits best. */ among: string[]; set: (among: string[]) => void; fixed?: boolean } = $props();
  const split = data(() => api.getSplit({ from, among: among.length ? among : undefined }), ["company"]);
  const got = $derived(new Map(split.value?.shares.map((s) => [s.to, s])));
  const picked = $derived(among.length ? among : [...got.keys()]);
  function says(m: Mate) {
    const s = got.get(m.sub);
    if (!s) return picked.includes(m.sub) ? t("bekommt dabei keine", "gets none of them") : how(m);
    const more = s.customers - s.names.length;
    return `${t(`bekommt ${some(s.customers, "Firma", "Firmen")}`, `gets ${some(s.customers, "company", "companies")}`)}${s.known ? (s.known === s.customers ? t(", alle schon in Kontakt", ", in touch with all of them already") : t(`, mit ${num(s.known)} schon in Kontakt`, `, in touch with ${num(s.known)} already`)) : ""}: ${more > 0 ? t(`${s.names.slice(0, 3).join(", ")} und ${num(s.customers - Math.min(3, s.names.length))} weitere`, `${s.names.slice(0, 3).join(", ")} and ${num(s.customers - Math.min(3, s.names.length))} more`) : list(s.names)}`;
  }
  const pick = (sub: string) => {
    const next = picked.includes(sub) ? picked.filter((x) => x !== sub) : [...picked, sub];
    if (next.length) set(next);
  };
</script>

{#if split.fault}<Fault fault={split.fault} again={split.again} small />
{:else if !split.value}<div class="wait" style:height="180px"></div>
{:else}<Colleagues many {fixed} people={fixed ? people.filter((m) => picked.includes(m.sub)) : people} {picked} {pick} {says} label={t("Wer übernimmt?", "Who takes over?")} />{/if}
