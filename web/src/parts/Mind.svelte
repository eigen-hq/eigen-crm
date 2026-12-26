<script lang="ts">
  // What to know before one calls, meets or writes to them: an overdue
  // invoice, a complaint. It comes from the company's other apps while
  // somebody looks, so it is always of now. One line, there from the start:
  // it looks, then it says what stands in the way, or that nothing does.
  import Icon from "@cell/ui/Icon.svelte";
  import { data, t } from "@cell/app";
  import { api } from "../api";
  import { asked, note } from "../elsewhere";
  let { company, tip = true }: { company: number; /** What to do first, where nothing beside it says so. */ tip?: boolean } = $props();
  const around = data(async () => (company ? await api.getAround({ id: company }) : undefined), ["deal"]);
  const v = $derived(around.value), says = $derived((v?.says ?? []).slice(0, 3)), asks = $derived(company ? asked(v) : []);
  $effect(() => note(v));
  let every = $state(false), width = $state(0), line = $state<HTMLElement>(), cut = $state(false);
  $effect(() => {
    void [width, says];
    const e = line?.firstElementChild ?? line; // a link is cut by itself
    if (!every && e) cut = e.scrollWidth > e.clientWidth;
  });
  const more = $derived(cut || says.length > 1 || (tip && !!says[0]?.tip));
  const calm = $derived.by(() => {
    if (around.fault?.code === "away") return t("Ohne Netz sehe ich nicht, ob dort etwas offen ist.", "Without a connection I cannot see what is open there.");
    if (around.fault || v?.missed) return t("Eure anderen Apps antworten gerade nicht.", "Your other apps do not answer right now.");
    if (!v) return t("Ich sehe in euren anderen Apps nach.", "I am looking in your other apps.");
    if (!asks.includes("request")) return t("Keine Rechnung ist überfällig.", "No invoice is overdue.");
    if (!asks.includes("invoice")) return t("Keine Anfrage wartet auf euch.", "No request is waiting for you.");
    return t("Nichts überfällig, keine Anfrage wartet.", "Nothing overdue, no request waiting.");
  });
</script>

{#if says.length}
  <div class="mind" class:every role="note">
    <Icon name="info" size={18} />
    <div bind:clientWidth={width}>
      {#each every ? says : says.slice(0, 1) as s, i (s.text)}
        <p>{#if i}<span>{@render what(s)}</span>{:else}<span bind:this={line}>{@render what(s)}</span>{/if}{#if every && tip && s.tip}{" "}<b>{s.tip}</b>{/if}</p>
      {/each}
    </div>
    {#if more}<button aria-expanded={every} aria-label={t("Alles, was du dazu wissen solltest", "All you should know about it")} onclick={() => (every = !every)}><Icon name="caret" size={12} /></button>{/if}
  </div>
{:else if asks.length}<p class="calm"><Icon name={v && !v.missed ? "check" : around.fault || v ? "info" : "search"} size={16} /><span>{calm}</span></p>{/if}

{#snippet what(s: { text: string; url?: string })}{#if s.url}<a href={s.url} target="_blank" rel="noreferrer">{s.text}</a>{:else}{s.text}{/if}{/snippet}

<style>
  .mind,
  .calm {
    display: flex;
    gap: 12px;
    min-height: 44px;
    margin: 0;
    padding: 10px 16px;
    line-height: 24px;
  }
  .calm {
    align-items: center;
    padding-inline: 0;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .calm span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .mind {
    border-radius: var(--r-md);
    box-shadow: inset 0 0 0 1.5px var(--ink);
    overflow-wrap: anywhere;
  }
  .mind :global(svg) {
    flex: none;
    margin-top: 3px;
  }
  .mind > div {
    flex: 1;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 4px;
    min-width: 0;
  }
  .mind:not(.every) p > span {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  button {
    flex: none;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    margin: -10px -16px -10px -8px;
    padding: 0;
    border: 0;
    background: none;
  }
  .mind button :global(svg) {
    margin: 0;
  }
  button[aria-expanded="true"] {
    rotate: 180deg;
  }
  .mind:not(.every) a {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  a {
    color: inherit;
    text-decoration-color: var(--edge);
    text-underline-offset: 3px;
  }
  a:hover {
    text-decoration-color: currentColor;
  }
  b {
    font-weight: 600;
  }
  @media (max-width: 45em) {
    .mind {
      gap: 10px;
      padding-inline: 14px;
      font-size: var(--t-sm);
    }
    button {
      margin-right: -14px;
    }
  }
</style>
