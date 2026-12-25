<script lang="ts">
  // The hours somebody can be booked, as a picture of the week: light where there is time.
  import { brief, clock, inWords, type Stretch } from "./hours";
  let { days }: { days: Stretch[] } = $props();
  const mins = (s: string) => Number(s.slice(0, 2)) * 60 + Number(s.slice(3, 5));
  const from = $derived(Math.min(8 * 60, ...days.map((d) => mins(d.from)))), to = $derived(Math.max(18 * 60, ...days.map((d) => mins(d.to))));
  const week = $derived([1, 2, 3, 4, 5, 6, 7].filter((d) => d < 6 || days.some((x) => x.day >= 6)));
  const at = (s: string) => `${((mins(s) - from) / (to - from)) * 100}%`;
</script>

<div class="week" role="img" aria-label={inWords(days)} style:--n={week.length}>
  {#each week as d (d)}
    <div>
      <small>{brief(d)}</small>
      <div class="day">
        {#each days.filter((x) => x.day === d) as s (s.from)}<span style:top={at(s.from)} style:height={`calc(${at(s.to)} - ${at(s.from)})`}><i>{clock(s.from)}</i><i>{clock(s.to)}</i></span>{/each}
      </div>
    </div>
  {/each}
</div>

<style>
  .week {
    display: grid;
    grid-template-columns: repeat(var(--n), minmax(0, 1fr));
    gap: 6px;
  }
  small {
    display: block;
    margin-bottom: 6px;
    color: var(--mute);
    font-size: var(--t-cap);
    text-align: center;
  }
  .day {
    position: relative;
    height: 132px;
    border-radius: var(--r-md);
    background: var(--field);
    overflow: hidden;
  }
  span {
    position: absolute;
    inset-inline: 0;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    align-items: center;
    padding: 4px 0;
    border-radius: 8px;
    background: linear-gradient(color-mix(in oklch, var(--accent) 34%, transparent), color-mix(in oklch, var(--accent) 16%, transparent));
    transition: top var(--d2) var(--ease), height var(--d2) var(--ease);
  }
  i {
    color: var(--ink);
    font-size: var(--t-cap);
    font-style: normal;
    font-variant-numeric: tabular-nums;
    line-height: 1.2;
  }
</style>
