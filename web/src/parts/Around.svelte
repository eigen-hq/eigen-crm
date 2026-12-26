<script lang="ts">
  // What the company's other apps know of a customer, as one: open invoices,
  // the last offers, open requests. A click leads there, to the very thing.
  // Whoever may not open those apps, or has none, never learns of a gap.
  import { list, money, t } from "@cell/app";
  import { gives, holds, roomOf } from "@cell/ui/holds";
  import Icon from "@cell/ui/Icon.svelte";
  import type { IconName } from "@cell/ui/icons";
  import type { Around } from "../api";
  import Calm from "./Calm.svelte";
  let { v, of, read }: { v?: Around; /** Whose it is, for its place next time. */ of: number; read: boolean } = $props();
  const key = $derived(`around/${of}`);
  // svelte-ignore state_referenced_locally
  const kept = roomOf(key, 0) > 0;
  const icon: Record<string, IconName> = { invoice: "card", offer: "files", request: "chat" };
  const things = $derived(v?.things ?? []);
  $effect(() => {
    if (v && !things.length) gives(key);
  });
  const kinds = $derived(new Set(things.map((x) => x.kind)));
  const words: [string, string][] = [["invoice", t("Rechnungen", "Invoices")], ["offer", t("Angebote", "Offers")], ["request", t("Anfragen", "Requests")]];
  const title = $derived(list(words.filter(([k]) => kinds.has(k)).map(([, w], i) => (i ? t(w, w.toLowerCase()) : w))));
</script>

{#snippet row(x: Around["things"][number])}
  <span class="ic" class:care={x.care}><Icon name={icon[x.kind] ?? "files"} size={16} /></span>
  <span class="mid"><b>{x.title}</b><small class:care={x.care}>{x.state}</small></span>
  {#if x.amount}<span class="am">{money(x.amount)}</span>{/if}
{/snippet}

{#if things.length || (!read && kept)}<div {@attach holds(key, read)}><Calm open={things.length > 0} {kept}>
  <section class="card">
    <h2 class="ct"><Icon name={kinds.size === 1 && kinds.has("request") ? "chat" : "files"} />{title}</h2>
    {#if v?.owes}
      <p class="sum"><b>{money(v.late || v.owes)}</b><span class="t2">{v.late ? (v.owes > v.late ? t(`überfällig, ${money(v.owes)} offen`, `overdue, ${money(v.owes)} open`) : t("überfällig", "overdue")) : t("offen, nichts überfällig", "open, nothing overdue")}</span></p>
    {/if}
    <ul class="rows">
      {#each things as x (x.kind + x.url + x.title)}
        <li>{#if x.url}<a class="row" href={x.url} target="_blank" rel="noreferrer">{@render row(x)}</a>{:else}<div class="row still">{@render row(x)}</div>{/if}</li>
      {/each}
    </ul>
    {#if v?.more}<p class="small more">{#if v.url}<a class="lk" href={v.url} target="_blank" rel="noreferrer">{t(`Und ${v.more} weitere`, `And ${v.more} more`)}</a>{:else}<span class="mute">{t(`Und ${v.more} weitere`, `And ${v.more} more`)}</span>{/if}</p>{/if}
  </section>
</Calm></div>{/if}

<style>
  .sum {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 2px 10px;
    margin-bottom: 10px;
  }
  .sum b {
    font-size: var(--t-title);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    letter-spacing: var(--tr-t);
  }
  .row {
    align-items: flex-start;
    line-height: 1.4;
  }
  .still:hover {
    background: none;
  }
  .mid {
    display: grid;
    gap: 2px;
    overflow-wrap: anywhere;
  }
  .mid b {
    font-weight: 500;
  }
  .ic {
    flex: none;
    display: grid;
    place-items: center;
    width: 32px;
    height: 32px;
    border-radius: 10px;
    background: var(--field);
    color: var(--t2);
  }
  .ic.care {
    background: var(--ink);
    color: var(--surface);
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  small.care {
    color: var(--ink);
  }
  .am {
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  .more {
    margin-top: 6px;
  }
</style>
