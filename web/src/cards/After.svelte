<script lang="ts">
  // How was it? One field to speak or type for a meeting that is over, or
  // one for each meeting of the day. Everything else is read from it.
  import { t, time, type CardProps } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import type { Tape } from "@cell/app/voice";
  import Tell from "@cell/app/Tell.svelte";

  type Meets = { companyId: number; company?: string; momentId: number; at?: string; said?: string; off?: boolean; tapes?: Tape[] };
  let { p, input, change, done }: CardProps = $props();
  const day = $derived(p.kind === "evening");
  const meets = $derived((day ? (input.meets ?? []) : [input]) as Meets[]);
  const set = (i: number, x: Partial<Meets>) => change(day ? { meets: meets.map((m, k) => (k === i ? { ...m, ...x } : m)) } : x);
  const hint = t("Er nimmt 20 kg im Monat, ich schicke bis Freitag ein Angebot …", "He takes 20 kg a month, I will send an offer by Friday …");
</script>

{#each meets as m, i (m.momentId)}
  <div class="m" class:many={day && meets.length > 1}>
    {#if day}<p class="co"><Avatar name={m.company ?? ""} company size={28} /><b>{m.company}</b>{#if m.at}<small>{time(m.at)}</small>{/if}</p>{/if}
    {#if m.off}<p class="off">{t("Fand nicht statt. Ich bereite einen neuen Termin vor.", "It did not take place. I will suggest a new date.")}</p>
    {:else if done}{#if m.said}<p class="t2">{m.said}</p>{/if}
    {:else}<Tell kind="company" label={t(`Wie war es bei ${m.company}?`, `How did it go with ${m.company}?`)} quiet value={m.said ?? ""} set={(said) => set(i, { said })} tapes={m.tapes} keep={(tapes) => set(i, { tapes })} hint={i ? "" : hint} />{/if}
    {#if !done}<button class="lk" aria-pressed={!!m.off} onclick={() => set(i, { off: !m.off })}>{m.off ? t("Doch, er war", "It did take place") : t("Der Termin fand nicht statt", "The meeting did not take place")}</button>{/if}
  </div>
{/each}
{#if !done && !day}<p class="mute small">{t("Zusagen, Termine und den nächsten Schritt lese ich heraus.", "I will find the promises, dates and the next step in it.")}</p>{/if}

<style>
  .m {
    display: grid;
    justify-items: start;
    gap: 8px;
  }
  .m > :global(.field) {
    width: 100%;
  }
  .many + .many {
    padding-top: 6px;
  }
  .co {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  .co b {
    font-weight: 500;
  }
  .co small {
    color: var(--mute);
    font-size: var(--t-sm);
    font-variant-numeric: tabular-nums;
  }
  .off {
    padding: 12px 16px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  .lk {
    padding: 0;
    border: 0;
    background: none;
    color: var(--t2);
    font-size: var(--t-sm);
  }
</style>
