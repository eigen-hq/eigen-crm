<script lang="ts">
  // Half a year of contact as light: what came from them rises, what went
  // from us hangs below, a call or meeting is a point on the line. A gap is
  // something one sees, not something one computes.
  import { shortDay, t } from "@cell/app";
  import type { Week } from "../api";
  let { weeks }: { weeks: Week[] } = $props();
  const most = $derived(Math.max(3, ...weeks.map((w) => Math.max(w.them, w.us))));
  const h = (n: number) => `${n ? 8 + (n / most) * 40 : 0}px`;
  const quiet = $derived(weeks.toReversed().findIndex((w) => w.them || w.us || w.both));
  const total = $derived(weeks.reduce((a, w) => ({ them: a.them + w.them, us: a.us + w.us, both: a.both + w.both }), { them: 0, us: 0, both: 0 }));
  const label = $derived(t(`In 26 Wochen ${total.them} von ihnen, ${total.us} von uns, ${total.both} Gespräche`, `In 26 weeks ${total.them} from them, ${total.us} from us, ${total.both} talks`));
</script>

<figure class="play" role="img" aria-label={label}>
  <div class="w">
    {#each weeks as w, i (w.from)}
      <span style:--i={i} style:--at="{(i / weeks.length) * 100}%" title="{shortDay(w.from)}: {t(`${w.them} von ihnen, ${w.us} von uns`, `${w.them} from them, ${w.us} from us`)}{w.both ? t(`, ${w.both} Gespräche`, `, ${w.both} talks`) : ''}">
        <i class="up" style:height={h(w.them)}></i>
        <b class:both={w.both}></b>
        <i class="down" style:height={h(w.us)}></i>
      </span>
    {/each}
  </div>
  <figcaption>
    <span>{shortDay(weeks[0]?.from ?? "")}</span>
    <span class="k"><i class="up"></i>{t("von ihnen", "from them")}<i class="down"></i>{t("von uns", "from us")}<b class="both"></b>{t("Gespräch", "talk")}</span>
    <span>{quiet > 2 ? t(`${quiet} Wochen still`, `${quiet} quiet weeks`) : t("heute", "today")}</span>
  </figcaption>
</figure>

<style>
  .w {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    height: 104px;
  }
  .w span {
    display: grid;
    grid-template-rows: 1fr 8px 1fr;
    justify-items: center;
    align-items: center;
  }
  .w i {
    width: min(8px, 60%);
    border-radius: 4px;
    animation: growup 0.7s var(--ease) calc(var(--i) * 14ms) backwards;
  }
  .w .up {
    align-self: end;
  }
  .w .down {
    align-self: start;
  }
  .up {
    background: color-mix(in oklab, var(--g2) var(--at, 60%), var(--g1));
  }
  .down {
    background: color-mix(in oklch, var(--ink) 34%, transparent);
  }
  .w b {
    width: 3px;
    height: 3px;
    border-radius: 50%;
    background: var(--hl3);
  }
  b.both {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--ink);
  }
  @keyframes growup {
    from {
      height: 0;
      opacity: 0;
    }
  }
  figcaption {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    margin-top: 10px;
    color: var(--mute);
    font-size: var(--t-cap);
  }
  .k {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .k i {
    width: 8px;
    height: 8px;
    border-radius: 3px;
  }
  .k i:not(:first-child),
  .k b {
    margin-left: 8px;
  }
  @media (max-width: 480px) {
    figcaption {
      flex-wrap: wrap;
    }
    .k {
      order: 3;
      flex-basis: 100%;
      justify-content: center;
    }
  }
</style>
