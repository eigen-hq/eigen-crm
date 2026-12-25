<script lang="ts">
  // What was said, newest first, each in one line. Theirs stand left, ours
  // right, like in any talk: one sees at a glance who carries it.
  import { day, Doing, say, shortDay, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, kinds, type Moment } from "../api";
  let { moments, more, company, open }: { moments: Moment[]; more: boolean; company: number; open: (id: number) => void } = $props();
  let older = $state.raw<Moment[]>([]), end = $state(false), many = $state(8);
  const doing = new Doing();
  const known = $derived([...moments, ...older.filter((o) => !moments.some((m) => m.id === o.id))]);
  const all = $derived(known.slice(0, many));
  const load = () =>
    doing.do(async () => {
      if (many < known.length || !more || end) return void (many += 20);
      const r = await api.listMoments({ companyId: company, before: known.at(-1)!.at, limit: 40 });
      older = [...older, ...r.moments];
      end = r.moments.length < 40;
      many += 20;
    });
  const who = (m: Moment) => ((m.kind === "mail" || m.kind === "enquiry") && m.dir === "them" ? m.heads.from.name || m.heads.from.address : m.dir === "us" ? t("Wir", "Us") : say(kinds[m.kind].name));
</script>

<ol>
  {#each all as m, i (m.id)}
    {#if i === 0 || shortDay(all[i - 1]!.at) !== shortDay(m.at)}<li class="d">{day(m.at)}</li>{/if}
    <li class={m.dir}>
      <button onclick={() => open(m.id)}>
        <span class="ic"><Icon name={kinds[m.kind].icon} size={14} /></span>
        <span class="tx">
          <small>{who(m)}{#if m.many}{t(", an viele", ", to many")}{/if}{#if m.state === "leaving"}{t(", geht gleich raus", ", leaves in a moment")}{/if}{#if m.back}<em>{t(", kam nicht an", ", did not arrive")}</em>{/if}{#if !m.read && m.dir === "them"}{t(", lese ich gerade", ", reading it now")}{/if}</small>
          <span>{m.gist || m.title || say(kinds[m.kind].name)}</span>
        </span>
        {#if m.files.length}<Icon name="clip" size={12} />{/if}
      </button>
    </li>
  {/each}
</ol>
{#if many < known.length || (more && !end)}<button class="b" disabled={doing.now} onclick={load}>{t("Was davor war", "What came before")}</button>{/if}

<style>
  ol {
    display: grid;
    gap: 6px;
    margin-bottom: 12px;
  }
  .d {
    margin-top: 10px;
    color: var(--mute);
    font-size: var(--t-cap);
    text-align: center;
  }
  .d:first-child {
    margin-top: 0;
  }
  li:not(.d) {
    display: flex;
  }
  .us {
    justify-content: flex-end;
  }
  .both,
  .none {
    justify-content: center;
  }
  button:not(.b) {
    display: flex;
    align-items: flex-start;
    gap: 10px;
    max-width: min(84%, 520px);
    padding: 10px 14px;
    border: 0;
    border-radius: 18px;
    background: var(--field);
    text-align: left;
    line-height: 1.4;
    transition: background var(--d1) var(--ease);
  }
  button:not(.b):hover {
    background: var(--tint2);
  }
  .us button {
    background: color-mix(in oklch, var(--accent) 16%, transparent);
  }
  .us button:hover {
    background: color-mix(in oklch, var(--accent) 24%, transparent);
  }
  .both button,
  .none button {
    background: none;
    box-shadow: inset 0 0 0 1px var(--hl3);
  }
  .ic {
    display: grid;
    place-items: center;
    height: 18px;
    color: var(--mute);
  }
  .tx {
    display: grid;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  em {
    color: var(--bad-ink);
    font-style: normal;
  }
  small {
    color: var(--mute);
    font-size: var(--t-cap);
  }
</style>
