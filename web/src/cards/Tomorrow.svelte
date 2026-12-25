<script lang="ts">
  // The day ahead at a glance: the visits in order, what overlaps, and between two of them somebody close
  // by who should hear from us, with the call one tap away. Always of now, not of when the card was made.
  import { data, t, time, type CardProps } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type DayOf } from "../api";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import Phone from "../parts/Phone.svelte";

  let { input, done }: CardProps = $props();
  // svelte-ignore state_referenced_locally
  const all = data(() => api.getDay({ day: input.day }), ["moment", "deal", "company"]);
  const v = $derived(all.value);
  let moment = $state(0);
  const free = (n: NonNullable<DayOf["nearby"]>) => {
    const h = Math.floor((Date.parse(n.to) - Date.parse(n.from)) / 1_800_000) / 2;
    return t(`${String(h).replace(".5", "½").replace(/^0½/, "½")} Stunden Zeit`, `${String(h).replace(".5", "½")} hours to spare`);
  };
</script>

{#if v}
  <ol>
    {#each v.stops as s (s.momentId)}
      {#if v.nearby && v.nearby.to === s.at}
        {@const n = v.nearby}
        <li class="gap">
          <span class="when"><small>{free(n)}</small></span>
          <div class="near">
            <Avatar name={n.name} company size={36} />
            <p><a class="lk" href="/companies/{n.id}"><b>{n.name}</b></a> {t(`ist in der Nähe von ${n.near}.`, `is close to ${n.near}.`)} {n.why}{#if n.last}<small>{t("Zuletzt: ", "Last time: ")}{n.last}</small>{/if}<small>{n.address}</small></p>
            {#if !done}<Phone class="b" phone={n.phone} companyId={n.id} company={n.name} who={n.who}><Icon name="phone" size={14} />{n.who ? t(`${n.who} anrufen`, `Call ${n.who}`) : t("Anrufen", "Call")}</Phone>{/if}
          </div>
        </li>
      {/if}
      <li>
        <button class="row" onclick={() => (moment = s.momentId)}>
          <span class="when">{#if s.wholeDay}<small>{t("Zeit offen", "time open")}</small>{:else}<b>{time(s.at)}</b><small>{t("bis", "to")} {time(s.endAt)}</small>{/if}</span>
          <span class="mid"><b>{s.company}</b><small>{[s.title, s.way?.includes("://") ? t("am Bildschirm", "on screen") : s.way].filter(Boolean).join(", ")}</small>{#if s.over}<em>{t(`Überschneidet sich mit ${s.over}`, `Overlaps with ${s.over}`)}</em>{/if}</span>
        </button>
      </li>
    {:else}<li class="mute">{t("Für morgen steht kein Termin mehr an.", "There is no meeting left for tomorrow.")}</li>{/each}
  </ol>
{:else if !all.fault}<div class="wait" style:height="160px"></div>{/if}
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}

<style>
  ol {
    display: grid;
    gap: 4px;
    margin: 0 -12px;
  }
  .row {
    align-items: flex-start;
    width: 100%;
  }
  .when {
    display: grid;
    flex: none;
    width: 76px;
    font-variant-numeric: tabular-nums;
    line-height: 1.35;
  }
  .mid,
  .near p {
    display: grid;
    min-width: 0;
    line-height: 1.45;
    overflow-wrap: anywhere;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  em {
    color: var(--bad-ink);
    font-size: var(--t-sm);
    font-style: normal;
  }
  .gap {
    display: flex;
    gap: 12px;
    padding: 4px 12px;
  }
  .gap .when {
    padding-top: 12px;
  }
  .near {
    display: flex;
    flex: 1;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 12px;
    padding: 12px 14px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  .near p {
    display: block;
    flex: 1 1 200px;
  }
  .near small {
    display: block;
  }
  @media (max-width: 720px) {
    .gap {
      flex-direction: column;
      gap: 0;
    }
    .gap .when {
      width: auto;
      padding: 6px 0;
    }
  }
</style>
