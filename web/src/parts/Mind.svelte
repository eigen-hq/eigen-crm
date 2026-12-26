<script lang="ts">
  // What to know before one calls, meets or writes to them: an overdue
  // invoice, a complaint. It comes from the company's other apps while
  // somebody looks, so it is always of now. Nothing there, nothing shown.
  import { gives, holds, roomOf } from "@cell/ui/holds";
  import Icon from "@cell/ui/Icon.svelte";
  import { data, t } from "@cell/app";
  import { api } from "../api";
  import Calm from "./Calm.svelte";
  let { company, tip = true, brief = false }: { company: number; /** What to do first, where nothing beside it says so. */ tip?: boolean; /** What matters most, the rest on press: something else has to be seen with it. */ brief?: boolean } = $props();
  const around = data(async () => (company ? await api.getAround({ id: company }) : undefined), ["deal"]);
  const key = $derived(`mind/${company}${brief ? "/brief" : ""}`), read = $derived(!!around.value || !!around.fault);
  // svelte-ignore state_referenced_locally
  const kept = roomOf(key, 0) > 0;
  let every = $state(false);
  const known = $derived((around.value?.says ?? []).slice(0, 3)), says = $derived(brief && !every ? known.slice(0, 1) : known);
  $effect(() => {
    if (around.value && !says.length) gives(key);
  });
</script>

<!-- It comes from other apps, so later: where it stood last time its place is kept. -->
{#if says.length || (!read && kept)}<div {@attach holds(key, read)}><Calm open={says.length > 0} {kept}>
  <div class="mind" class:brief={brief && !every} class:one={known.length < 2} role="note">
    <Icon name="info" size={18} />
    <div>
      {#each says as s (s.text)}
        <p><span>{#if s.url}<a href={s.url} target="_blank" rel="noreferrer">{s.text}</a>{:else}{s.text}{/if}</span>{#if tip && s.tip}{" "}<b>{s.tip}</b>{/if}</p>
      {/each}
    </div>
    {#if brief}<button aria-expanded={every} aria-label={t("Alles, was du dazu wissen solltest", "All you should know about it")} onclick={() => (every = !every)}><Icon name="caret" size={12} /></button>{/if}
  </div>
</Calm></div>{/if}

<style>
  .mind {
    display: flex;
    gap: 12px;
    padding: 12px 16px;
    border-radius: var(--r-md);
    box-shadow: inset 0 0 0 1.5px var(--ink);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
  .mind :global(svg) {
    flex: none;
    margin-top: 2px;
  }
  .mind > div {
    flex: 1;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 4px;
    min-width: 0;
  }
  button {
    flex: none;
    display: grid;
    place-items: center;
    width: 44px;
    height: 44px;
    margin: -10px -14px -10px -8px;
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
  .one button {
    display: none;
  }
  /* Where little room is, the first words and what to do about it have to do. */
  @media (max-width: 45em) {
    .mind {
      position: relative;
      gap: 10px;
      padding: 8px 14px;
      font-size: var(--t-sm);
    }
    .one button {
      display: grid;
    }
    button {
      position: absolute;
      top: -2px;
      right: -2px;
      margin: 0;
    }
    p:first-child > span {
      margin-right: 24px;
    }
    .brief p > span {
      display: block;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .brief a {
      display: block;
      overflow: hidden;
      text-overflow: ellipsis;
      line-height: 24px;
    }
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
</style>
