<script lang="ts">
  // One open deal as a row: who, what it is worth, how it stands, and the prepared step to go straight on from. What is
  // stuck says since when, and what that does to its chance.
  import { ago, day, daysTo, onDay, say, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { stage, type Deal, type Outlook } from "../api";
  import type { Moving } from "../moving.svelte";
  import Amount from "./Amount.svelte";
  import Dots from "./Dots.svelte";
  let { d, usual, most, owner, twin = false, moving, lift }: { d: Deal; /** What holds for deals at its stage. */ usual?: Outlook["chances"][number]; /** The longest any stands, for the bar. */ most: number; owner?: string; /** The company has another one open: then it says which. */ twin?: boolean; moving: Moving; lift: (d?: Deal) => void } = $props();
  const late = $derived(d.less?.includes("late")), quiet = $derived(d.less?.includes("quiet"));
  const rests = $derived(!!d.restUntil && daysTo(d.restUntil) > 0);
  const hot = $derived(d.lastDir === "them" && !rests && !d.less);
  const how = $derived(
    rests ? t(`Ruht bis ${day(d.restUntil!)}`, `Paused until ${day(d.restUntil!)}`)
    : d.closeOn && !late && daysTo(d.closeOn) < 15 ? t(`Entscheidung ${day(d.closeOn)}`, `Decision ${day(d.closeOn)}`)
    : d.ahead && daysTo(d.ahead) < 8 ? t(`Termin ${day(d.ahead)}`, `Meeting ${day(d.ahead)}`)
    : d.lastAt ? (d.lastDir === "them" ? t(`Schrieb ${ago(d.lastAt)}`, `Wrote ${ago(d.lastAt)}`) : t(`Kontakt ${ago(d.lastAt)}`, `Contact ${ago(d.lastAt)}`))
    : t("Noch kein Kontakt", "No contact yet"));
  // Why it does not go on, and what that means, in one line.
  const why = $derived([
    late ? t(`Die Entscheidung war ${onDay(d.closeOn!)} fällig.`, `The decision was due ${onDay(d.closeOn!)}.`)
    : d.stuck ? t(`Seit ${d.stuck} Tagen bei „${say(stage(d.stage)!.name)}“, ${usual?.paced ? "sonst sind es" : "üblich sind etwa"} ${usual?.days}.`, `For ${d.stuck} days at “${say(stage(d.stage)!.name)}”, ${usual?.paced ? "usually it is" : "about"} ${usual?.days}${usual?.paced ? "" : " are common"}.`)
    : quiet ? t("Länger still als üblich.", "Silent for longer than usual.") : "",
    d.less?.length && usual && d.percent ? t(`Chance deshalb ${d.percent} statt ${usual.percent} %.`, `So the chance is ${d.percent} instead of ${usual.percent}%.`) : "",
  ].filter(Boolean).join(" "));
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="due" draggable="true" ondragstart={(e) => (e.dataTransfer?.setData("text/plain", d.company), lift(d))} ondragend={() => lift()}>
  <a class="ln" href="/companies/{d.companyId}" draggable="false" title={d.title}>
    <Avatar name={d.company} company size={36} web={d.web} />
    <b class="cut">{d.company}</b><small class={["cut", hot && "hot"]}>{twin ? `${d.title}, ${how[0]!.toLowerCase()}${how.slice(1)}` : how}</small>
    <span class="am"><Amount amount={d.amount} per={d.per} /></span>
  </a>
  {#if d.next}<a class="b" href={d.nextId ? `/proposals/${d.nextId}` : `/companies/${d.companyId}`}><Icon name="ai" size={14} /><span class="cut">{d.next}</span></a>{/if}
  {#if owner}<span class="own" title={owner}><Avatar name={owner} size={24} /><span class="vh">{owner}</span></span>{/if}
  <Dots {d} {moving} />
  {#if why}
    <p>{#if d.stuck && usual && !late}<span class="bar" aria-hidden="true"><i style:width="{Math.min(1, d.stuck / most) * 100}%"></i><u style:left="{(usual.days / most) * 100}%"></u></span>{/if}<small>{why}</small></p>
  {/if}
</div>

<style>
  .due {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 200px 24px 58px;
    align-items: center;
    gap: 0 10px;
    padding: 4px 6px 4px 12px;
    border-radius: var(--r-md);
  }
  .due:hover {
    background: var(--tint-ink);
  }
  .ln {
    display: grid;
    grid-template: "face name amount" "face how amount" / 36px minmax(0, 1fr) auto;
    grid-column: 1;
    align-items: center;
    gap: 0 12px;
    min-height: 48px;
    line-height: 1.4;
  }
  .ln > :global(:first-child) {
    grid-area: face;
  }
  .ln b {
    grid-area: name;
  }
  .ln small {
    grid-area: how;
  }
  .am {
    grid-area: amount;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .hot {
    color: var(--ink);
  }
  .due > .b {
    grid-column: 2;
    justify-content: start;
    min-width: 0;
  }
  .own {
    display: grid;
    grid-column: 3;
  }
  .due > :global(.w) {
    grid-column: 4;
    grid-row: 1;
  }
  p {
    display: grid;
    grid-column: 1 / -1;
    gap: 7px;
    padding: 2px 0 8px 48px;
    line-height: 1.4;
  }
  p small {
    color: var(--t2);
  }
  .bar {
    position: relative;
    max-width: 320px;
    height: 6px;
    margin-top: 3px;
    border-radius: 0 4px 4px 0;
    background: var(--field);
  }
  .bar i {
    display: block;
    height: 100%;
    border-radius: 0 4px 4px 0;
    background: color-mix(in oklch, var(--ink) 46%, transparent);
  }
  .bar u {
    position: absolute;
    top: -3px;
    bottom: -3px;
    width: 2px;
    border-radius: 1px;
    background: var(--ink);
    box-shadow: 0 0 0 1.5px var(--surface);
  }
  /* Little room: the step gets a line of its own. */
  @container deals (max-width: 640px) {
    .due {
      grid-template-columns: minmax(0, 1fr) auto 28px;
    }
    .due > .b {
      grid-column: 1 / -1;
      grid-row: 3;
      width: max-content;
      max-width: calc(100% - 48px);
      margin: 0 0 8px 48px;
    }
    .ln {
      grid-template: "face name name" "face how amount" / 36px minmax(0, 1fr) auto;
    }
    .due {
      column-gap: 8px;
      padding-right: 2px;
    }
    .ln {
      grid-area: 1 / 1 / 2 / 3;
    }
    .ln b {
      padding-right: 32px;
    }
    .own {
      grid-area: 1 / 2;
      align-self: start;
      margin-top: 2px;
    }
    .due > :global(.w) {
      grid-column: 3;
      flex-direction: column;
    }
  }
</style>
