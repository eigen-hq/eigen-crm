<script lang="ts">
  // The quarter's goal as one bar: won, likely on top, missing. Each number opens the deals behind it, and below stands
  // what would close the gap.
  import { here, money, shortDay, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import { first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { lastMonth, monthName, round, toward, worth, yearly, type Deal, type Goal } from "../api";
  import { whose } from "../whose.svelte";
  import Amount from "./Amount.svelte";
  import type { Sum } from "./Behind.svelte";
  let { g, deals, open, edit }: { g: Goal; deals: Deal[]; open: (s: Sum) => void; edit: () => void } = $props();
  const { won: got, likely, missing } = $derived(toward(g)), full = $derived(Math.max(1, g.amount, got + likely));
  const w = (n: number) => `${(n / full) * 100}%`;
  const until = $derived(lastMonth(g.quarter)), end = $derived(monthName(until));
  const starts = $derived(`${g.quarter.slice(0, 4)}-${String(Number(g.quarter.slice(6)) * 3 - 2).padStart(2, "0")}`);
  const from = $derived(`${starts > new Date().toISOString().slice(0, 7) ? t("ab", "from") : t("seit", "since")} ${monthName(starts)}`);
  const of = (d: Deal) => (g.per === "once" ? worth(d).once : worth(d).year);
  const part = (d: Deal, n: number) => (g.per === "once" ? { once: n } : { year: n });
  const won = () => open({ title: t("Gewonnen in diesem Quartal", "Won in this quarter"), lines: () => deals.filter((d) => d.stage === "won" && d.stageAt >= starts && of(d)).map((d) => ({ d, ...part(d, of(d)) })) });
  const chance = () =>
    open({
      title: t(`Wahrscheinlich bis Ende ${end}`, `Likely until the end of ${end}`),
      how: t("Von jedem Geschäft, das sich bis dahin entscheiden dürfte, zählt so viel, wie seine Chance groß ist.", "Of each deal that should be decided by then, as much counts as its chance is big."),
      lines: () => deals.filter((d) => d.percent && d.on && d.on.slice(0, 7) <= until && of(d)).map((d) => ({ d, note: t(`${d.percent} % Chance, gegen ${shortDay(d.on!)}`, `${d.percent}% likely, around ${shortDay(d.on!)}`), ...part(d, Math.round((of(d) * d.percent!) / 10_000) * 100) })),
    });
  const who = (sub: string) => here.team?.find((p) => p.sub === sub)?.name ?? sub;
</script>

<section class="goal" aria-label={t("Das Ziel", "The goal")}>
  <p class="mute small">{g.per === "once" ? t(`Neue Geschäfte ${from}, was einmal kommt`, `New business ${from}, what comes once`) : t(`Neue Geschäfte ${from}, auf ein Jahr gerechnet`, `New business ${from}, counted for a year`)}</p>
  <div class="bar" aria-hidden="true"><i class="won" style:width={w(got)}></i><i class="maybe" style:width={w(likely)}></i>{#if got + likely > g.amount}<u style:left={w(g.amount)}></u>{/if}</div>
  <div class="k">
    <button onclick={won}><i class="won"></i><b>{money(got)}</b>{t("gewonnen", "won")}</button>
    {#if likely}<button onclick={chance}><i class="maybe"></i><b>{money(likely)}</b>{t("wahrscheinlich", "likely")}</button>{/if}
    {#if missing}<span><i class="gap"></i><b>{money(missing)}</b>{t("fehlen", "missing")}</span>{/if}
    <button class="end" onclick={edit}>{t("Ziel", "Goal")}<b>{money(g.amount)}</b>{g.per === "once" ? t("einmalig", "one time") : t("im Jahr", "a year")}<Icon name="write" size={14} /><span class="vh">{t("ändern", "change")}</span></button>
  </div>
  {#if g.close.length}
    <p class="close">
      <span>{g.short ? t("Das bringt am nächsten heran:", "This brings you closest:") : g.close.some((s) => s.on.slice(0, 7) > until) ? t(`Zu schaffen, wenn sie bis Ende ${end} zusagen:`, `Within reach if they say yes by the end of ${end}:`) : t("Damit wäre es geschafft:", "This would do it:")}</span>
      {#each g.close as s (s.id)}<a class="tag" href="/companies/{s.companyId}"><Avatar name={s.company} company size={20} web={s.web} />{s.company}<Amount amount={s.per === "month" ? yearly(s) : s.amount} per={s.per === "once" ? "once" : "year"} /></a>{/each}
      {#if g.short}<span>{t(`Auch dann fehlen ${round(g.short)}.`, `Even then ${round(g.short)} is missing.`)}{" "}<a class="lk" href="/find">{t("Neue Kunden finden", "Find new customers")}</a></span>{/if}
    </p>
  {/if}
  {#if g.people?.length && !whose.sub}
    <div class="ps">
      {#each g.people as p (p.owner)}
        <button onclick={() => (whose.sub = p.owner)}>
          <Avatar name={who(p.owner)} size={24} />
          <span class="one"><small>{p.owner === here.me?.person.sub ? t("Du", "You") : first(who(p.owner))}: {t(`${money(p.won)} von ${money(p.amount)}`, `${money(p.won)} of ${money(p.amount)}`)}</small>
            <span class="bar" aria-hidden="true"><i class="won" style:width="{Math.min(100, (p.won / p.amount) * 100)}%"></i><i class="maybe" style:width="{Math.max(0, Math.min(100 - (p.won / p.amount) * 100, (p.likely / p.amount) * 100))}%"></i></span></span>
        </button>
      {/each}
    </div>
  {/if}
</section>

<style>
  .goal {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
    margin-top: 14px;
  }
  .bar {
    position: relative;
    display: flex;
    gap: 2px;
    height: 18px;
    border-radius: 9px;
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--hl);
  }
  .bar i:first-child {
    border-radius: 9px 0 0 9px;
  }
  .bar i {
    animation: grow 0.8s var(--ease) backwards;
    transform-origin: left;
  }
  .bar u {
    position: absolute;
    top: -4px;
    bottom: -4px;
    width: 2px;
    background: var(--ink);
    box-shadow: 0 0 0 1.5px var(--bg-page);
  }
  .won {
    background: var(--g1);
  }
  .maybe {
    background: color-mix(in oklch, var(--g1) 24%, transparent);
    box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--g1) 70%, transparent);
  }
  .k {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px 20px;
    color: var(--t2);
  }
  .k > * {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    min-height: 28px;
    padding: 0;
    border: 0;
    background: none;
    color: inherit;
  }
  .k > button:hover b {
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .k i {
    width: 10px;
    height: 10px;
    margin-right: 3px;
    border-radius: 3px;
  }
  .gap {
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--hl3);
  }
  .k b {
    color: var(--ink);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  .end {
    margin-left: auto;
  }
  .close {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 10px;
    color: var(--t2);
  }
  .close .tag {
    height: 30px;
    padding: 0 12px 0 6px;
    color: var(--ink);
  }
  .close .tag:hover {
    background: var(--tint2);
  }
  .ps {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 24px;
  }
  .ps button {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 4px 0;
    border: 0;
    background: none;
    text-align: left;
  }
  .ps button:hover small {
    color: var(--ink);
  }
  .one {
    display: grid;
    gap: 5px;
    min-width: 150px;
  }
  .one .bar {
    height: 6px;
    border-radius: 3px;
  }
  .one .bar i:first-child {
    border-radius: 3px 0 0 3px;
  }
  small {
    color: var(--t2);
    font-size: var(--t-sm);
    font-variant-numeric: tabular-nums;
  }
  @keyframes grow {
    from {
      transform: scaleX(0);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .bar i {
      animation: none;
    }
  }
</style>
