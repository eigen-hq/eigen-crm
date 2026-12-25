<script lang="ts">
  // The people of an address book without a company: whose entry speaks of work comes in, the others are
  // friends and family and stay out. One tick changes it, for as many as one likes.
  import { num, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { untrack } from "svelte";
  import type { Preview } from "../api";
  type Tick = Preview["private"][number];
  let { p, set, all }: { p: Preview; /** Every change so far, once somebody stops for a moment. */ set: (ticks: Tick[]) => void; /** All of them, or as it was. */ all: (alone?: boolean) => void } = $props();
  const key = (x: Tick) => `${x.fileId ?? 0}/${x.line}`;
  // Ticks answer at once; what comes of them is worked out when no more follow.
  let put = $state<Record<string, boolean>>({}), wait: ReturnType<typeof setTimeout> | undefined;
  const on = (x: Tick) => put[key(x)] ?? x.in;
  // Those who came in stand first, and nobody jumps when ticked.
  let order = $state.raw<string[]>([]);
  $effect(() => {
    const now = p.private.map(key);
    untrack(() => (order.length !== now.length || now.some((k) => !order.includes(k))) && ((order = now), (put = {})));
  });
  const rows = $derived(order.map((k) => p.private.find((x) => key(x) === k)).filter((x): x is Tick => !!x));
  const come = $derived(rows.filter(on).length);
  let most = $state(8);
  function tick(x: Tick) {
    put[key(x)] = !on(x);
    clearTimeout(wait);
    wait = setTimeout(() => set(rows.map((r) => ({ ...r, in: on(r) }))), 500);
  }
  const whole = (alone: boolean) => (clearTimeout(wait), (put = {}), all(alone));
</script>

<section class="card">
  <h2 class="ct"><Icon name="team" />{t(`${num(rows.length)} ohne Firma, ${!come ? "alle bleiben draußen" : come === rows.length ? "alle kommen mit" : come === 1 ? "davon kommt einer mit" : `davon kommen ${num(come)} mit`}`, `${num(rows.length)} without a company, ${!come ? "all stay out" : come === rows.length ? "all come in" : come === 1 ? "one of them comes in" : `${num(come)} of them come in`}`)}</h2>
  <p class="t2 small">{t("In einem Adressbuch sind das meist Freunde und Familie. Wessen Eintrag nach Arbeit klingt, habe ich angehakt.", "In an address book these are mostly friends and family. I ticked those whose entry sounds like work.")}</p>
  <ul>
    {#each rows.slice(0, most) as x (key(x))}
      <li><label class="row"><input type="checkbox" checked={on(x)} onchange={() => tick(x)} /><span class="mid"><b>{x.name}</b>{#if x.note}<small>{x.note}</small>{/if}</span></label></li>
    {/each}
  </ul>
  <div class="acts">
    {#if rows.length > most}<button class="b sm" onclick={() => (most = rows.length)}>{t(`Noch ${num(rows.length - most)} zeigen`, `Show ${num(rows.length - most)} more`)}</button>{/if}
    {#if rows.length > 2}
      {#if come < rows.length}<button class="b sm" onclick={() => whole(true)}>{t("Alle mitnehmen", "Take all of them")}</button>{/if}
      {#if come}<button class="b sm" onclick={() => whole(false)}>{t("Keinen davon", "None of them")}</button>{/if}
    {/if}
  </div>
</section>

<style>
  p {
    line-height: 1.5;
    text-wrap: pretty;
  }
  ul {
    margin: 10px -12px;
    padding: 0;
    list-style: none;
  }
  .row {
    min-height: 44px;
    cursor: pointer;
  }
  .row:hover {
    background: var(--tint-ink);
  }
  input {
    flex: none;
    width: 18px;
    height: 18px;
    margin: 0;
    accent-color: var(--ink);
  }
  b {
    font-weight: 500;
  }
  small {
    display: block;
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
