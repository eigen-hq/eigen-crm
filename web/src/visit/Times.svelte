<script lang="ts">
  // The free times as a page of a calendar: the days on it, and the hours of the one that is open.
  // Everything stands in the time of whoever looks.
  import { t } from "@cell/app/words";
  import { tick } from "svelte";

  let { times, zone, pick, busy = false }: { times: string[]; zone: string; pick: (start: string) => void; busy?: boolean } = $props();
  const locale = t("de-DE", "en-GB"), here = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const fmt = (o: Intl.DateTimeFormatOptions) => (d: Date) => new Intl.DateTimeFormat(locale, o).format(d);
  const long = fmt({ weekday: "long", day: "numeric", month: "long" }), hour = fmt({ hour: "2-digit", minute: "2-digit" }), brief = fmt({ month: "short" }), weekday = fmt({ weekday: "short" });
  const key = (d: Date) => `${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;

  const days = $derived.by(() => {
    const by = new Map<string, Date[]>();
    for (const x of times) {
      const d = new Date(x), k = key(d);
      by.set(k, [...(by.get(k) ?? []), d]);
    }
    return by;
  });
  const most = $derived(Math.max(1, ...[...days.values()].map((l) => l.length)));
  // Whole weeks from the first free day to the last; a weekend only where one has times.
  const cells = $derived.by(() => {
    if (!times.length) return [];
    const last = new Date(times.at(-1)!), d = new Date(times[0]!);
    d.setHours(12, 0, 0, 0);
    d.setDate(d.getDate() - ((d.getDay() + 6) % 7));
    const all: Date[] = [];
    while (d <= last || d.getDay() !== 1) all.push(new Date(d)), d.setDate(d.getDate() + 1);
    const used = new Set(times.map((x) => new Date(x).getDay()));
    return all.filter((x) => (x.getDay() !== 6 && x.getDay() !== 0) || used.has(6) || used.has(0)).filter((x) => x.getDay() !== 0 || used.has(0));
  });
  const wide = $derived(new Set(cells.map((d) => d.getDay())).size);
  let chosen = $state("");
  const open = $derived(days.has(chosen) ? chosen : ([...days.keys()][0] ?? ""));
  const free = $derived(days.get(open) ?? []);
  const parts = $derived([
    { name: t("Vormittag", "Morning"), times: free.filter((d) => d.getHours() < 12) },
    { name: t("Nachmittag", "Afternoon"), times: free.filter((d) => d.getHours() >= 12) },
  ]);
  // Their clock shows another time than the one there.
  const elsewhere = $derived(!!times[0] && new Intl.DateTimeFormat("de", { timeZone: zone, timeStyle: "short", dateStyle: "short" }).format(new Date(times[0])) !== new Intl.DateTimeFormat("de", { timeStyle: "short", dateStyle: "short" }).format(new Date(times[0])));
  let grid = $state<HTMLElement>();
  // On a phone the hours stand below the days: they come into sight.
  const show = async (k: string) => ((chosen = k), await tick(), grid?.scrollIntoView({ block: "nearest" }));
</script>

<div class="cal">
  <div class="days" role="group" aria-label={t("Tag", "Day")} style:--n={wide}>
    {#each cells.slice(0, wide) as d (d.getDay())}<span class="wd" aria-hidden="true">{weekday(d)}</span>{/each}
    {#each cells as d, i (key(d))}
      {@const n = days.get(key(d))?.length ?? 0}
      <button class="d" disabled={!n} aria-pressed={key(d) === open} onclick={() => show(key(d))}>
        <span class="off">{long(d)}, {n ? (n === 1 ? t("eine freie Zeit", "one free time") : t(`${n} freie Zeiten`, `${n} free times`)) : t("nichts frei", "nothing free")}</span>
        <span aria-hidden="true">{d.getDate()}</span>
        {#if i === 0 || d.getDate() === 1 || cells[i - 1]!.getMonth() !== d.getMonth()}<small aria-hidden="true">{brief(d)}</small>{:else}<i style:--w={n / most}></i>{/if}
      </button>
    {/each}
  </div>
  <div class="hours" bind:this={grid}>
    <h2>{free[0] ? long(free[0]) : ""}</h2>
    {#each parts as p (p.name)}
      {#if p.times.length}
        <div role="group" aria-label={p.name}>
          <p class="mute small">{p.name}</p>
          <div class="ts">{#each p.times as d (+d)}<button class="b" disabled={busy} aria-label="{long(d)}, {hour(d)}" onclick={() => pick(d.toISOString())}>{hour(d)}</button>{/each}</div>
        </div>
      {/if}
    {/each}
    {#if elsewhere}<p class="mute small">{t(`Das ist die Zeit bei Ihnen (${here}).`, `This is your own time (${here}).`)}</p>{/if}
  </div>
</div>

<style>
  .cal {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    gap: var(--s5) var(--s6);
    align-items: start;
  }
  .days {
    display: grid;
    grid-template-columns: repeat(var(--n), minmax(0, 1fr));
    gap: 6px;
  }
  .wd {
    padding-bottom: 2px;
    color: var(--mute);
    font-size: var(--t-cap);
    text-align: center;
  }
  .off {
    position: absolute;
    clip-path: inset(50%);
  }
  .d {
    position: relative;
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 3px;
    height: 54px;
    padding: 0;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    font-size: var(--t-lead);
    font-variant-numeric: tabular-nums;
    transition: background var(--d1) var(--ease);
  }
  .d:not(:disabled):hover {
    background: var(--tint2);
  }
  .d:disabled {
    background: none;
    color: var(--mute);
    opacity: 1;
    cursor: default;
  }
  .d[aria-pressed="true"] {
    background: var(--ink);
    color: var(--bg-page);
  }
  .d small {
    height: 12px;
    color: inherit;
    font-size: 0.6875rem;
    line-height: 12px;
  }
  /* How much is free that day, as a line of light. */
  .d i {
    width: calc(8px + 16px * var(--w));
    height: 3px;
    margin: 4px 0 5px;
    border-radius: 3px;
    background: var(--accent);
  }
  .d:disabled i {
    background: none;
  }
  .hours {
    display: grid;
    gap: var(--s4);
    scroll-margin: var(--s5);
  }
  h2 {
    font-size: var(--t-title);
    font-weight: 600;
    letter-spacing: var(--tr-t);
    line-height: 1.25;
  }
  .hours > div > p {
    margin-bottom: 6px;
  }
  .ts {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(72px, 1fr));
    gap: 6px;
  }
  .ts .b {
    justify-content: center;
    height: 44px;
    padding: 0;
    font-size: var(--t-body);
    font-variant-numeric: tabular-nums;
  }
  @container sheet (max-width: 560px) {
    .cal {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
