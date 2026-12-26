<script lang="ts">
  // What the company's other apps know of a customer, as one: open invoices,
  // the last offers, open requests. A click leads there, to the very thing.
  // Two lines are there from the start and stay as high as they are: what is
  // open, and what needs care first. All the rest opens on a press.
  // Whoever may not open those apps, or has none, never learns of a gap.
  import { list, money, t } from "@cell/app";
  import type { Fault } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import type { IconName } from "@cell/ui/icons";
  import type { Around } from "../api";
  import { asked, note } from "../elsewhere";
  let { v, fault }: { v?: Around; fault?: Fault } = $props();
  const icon: Record<string, IconName> = { invoice: "card", offer: "files", request: "chat" };
  const things = $derived(v?.things ?? []), asks = $derived(asked(v)), all = $derived(things.length + (v?.more ?? 0));
  $effect(() => note(v));
  let every = $state(false);
  const kinds = $derived(new Set(things.length ? [...(asks.includes("invoice") ? ["invoice"] : []), ...things.map((x) => x.kind)] : asks.flatMap((k) => (k === "invoice" ? ["invoice", "offer"] : [k]))));
  const words: [string, string][] = [["invoice", t("Rechnungen", "Invoices")], ["offer", t("Angebote", "Offers")], ["request", t("Anfragen", "Requests")]];
  const title = $derived(list(words.filter(([k]) => kinds.has(k)).map(([, w], i) => (i ? t(w, w.toLowerCase()) : w))));
  const requests = $derived(things.filter((x) => x.kind === "request").length);
  /** What is open, where it is no sum. */
  const open = $derived.by(() => {
    if (fault?.code === "away") return t("Das sehe ich erst wieder mit Netz.", "I can only see this with a connection.");
    if (fault || v?.missed) return t("Eure anderen Apps antworten gerade nicht.", "Your other apps do not answer right now.");
    if (asks.includes("invoice")) return t("Keine Rechnung offen.", "No open invoice.");
    return requests ? t(requests === 1 ? "Eine Anfrage offen." : `${requests} Anfragen offen.`, requests === 1 ? "One open request." : `${requests} open requests.`) : t("Keine Anfrage offen.", "No open request.");
  });
  const none = $derived(fault || v?.missed ? t("Ich sehe wieder nach, wenn du die Seite öffnest.", "I look again when you open the page.") : asks.length > 1 ? t("Auch kein Angebot und keine Anfrage.", "No offer and no request either.") : asks.includes("invoice") ? t("Auch kein Angebot.", "No offer either.") : t("Niemand von dort wartet auf euch.", "Nobody there is waiting for you."));
</script>

{#snippet row(x: Around["things"][number])}
  <span class="ic" class:care={x.care}><Icon name={icon[x.kind] ?? "files"} size={16} /></span>
  <span class="mid"><b>{x.title}</b><small class:care={x.care}>{x.state}</small></span>
  {#if x.amount}<span class="am">{money(x.amount)}</span>{/if}
{/snippet}

{#if asks.length}
  <section class="card" class:every aria-busy={!v && !fault}>
    <h2 class="ct"><Icon name={kinds.size === 1 && kinds.has("request") ? "chat" : "files"} /><span class="ti">{title}</span>{#if all > 1}<button class="b sm end" aria-expanded={every} onclick={() => (every = !every)}>{every ? t("Weniger", "Less") : t(`Alle ${all}`, `All ${all}`)}</button>{/if}</h2>
    {#if !v && !fault}<div class="sum"><i class="wait"></i></div><div class="rows"><div class="row still"><i class="wait"></i></div></div>
    {:else}
      <p class="sum">{#if v?.owes}<b>{money(v.late || v.owes)}</b><span class="t2">{v.late ? (v.owes > v.late ? t(`überfällig, ${money(v.owes)} offen`, `overdue, ${money(v.owes)} open`) : t("überfällig", "overdue")) : t("offen, nichts überfällig", "open, nothing overdue")}</span>{:else}<span class="t2">{open}</span>{/if}</p>
      <ul class="rows">
        {#each every ? things : things.slice(0, 1) as x (x.kind + x.url + x.title)}
          <li>{#if x.url}<a class="row" href={x.url} target="_blank" rel="noreferrer">{@render row(x)}</a>{:else}<div class="row still">{@render row(x)}</div>{/if}</li>
        {:else}<li class="row still mute"><span class="mid">{none}</span></li>{/each}
      </ul>
      {#if every && v?.more}<p class="small more">{#if v.url}<a class="lk" href={v.url} target="_blank" rel="noreferrer">{t(`Und ${v.more} weitere`, `And ${v.more} more`)}</a>{:else}<span class="mute">{t(`Und ${v.more} weitere`, `And ${v.more} more`)}</span>{/if}</p>{/if}
    {/if}
  </section>
{/if}

<style>
  .sum {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    gap: 2px 10px;
    min-height: 30px;
    margin-bottom: 6px;
    line-height: 1.3;
  }
  .card:not(.every) .sum {
    flex-wrap: nowrap;
    white-space: nowrap;
  }
  .sum span {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sum b {
    font-size: var(--t-title);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    letter-spacing: var(--tr-t);
  }
  .row {
    align-items: flex-start;
    min-height: 60px;
    line-height: 1.4;
  }
  /* Folded, it is two lines whatever they say. */
  .card:not(.every) .mid > * {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sum .wait {
    align-self: center;
    width: 55%;
    height: 20px;
  }
  .row .wait {
    flex: 1;
    height: 36px;
  }
  .ti {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .sm {
    flex: none;
    min-height: 28px;
    margin-block: -5px;
    padding-inline: 12px;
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
