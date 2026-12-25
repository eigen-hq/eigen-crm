<script lang="ts">
  // What goes along with a mail: files to look at and to take off, our own papers at hand to add, and what they
  // asked for that is not here yet. Given once, it is there the next time, if one wants that.
  import { data, Doing, t, talk, tell, upload, type Uploaded } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Files from "@cell/app/Files.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { untrack } from "svelte";
  import { api } from "../api";
  import Catch from "./Catch.svelte";

  let { input, change, done, written = "" }: { input: Record<string, any>; change: (patch: Record<string, any>) => void; done: boolean; /** The text as it was prepared. */ written?: string } = $props();
  const ids = $derived((input.fileIds ?? []) as number[]), missing = $derived((input.missing ?? []) as string[]);
  const shelf = data(() => api.listPapers(), ["paper", "edition"]);
  const rest = $derived((shelf.value?.papers ?? []).filter((p) => !ids.includes(p.fileId)));
  const doing = new Doing();
  let over = $state(false), pick = $state<HTMLInputElement>(), asked = "";
  // What was just given, and what they call it: worth keeping?
  let given = $state.raw<{ file: Uploaded; name: string }[]>([]);
  const open = $derived(given.filter((g) => ids.includes(g.file.id)));

  const add = (files: File[], what = missing[0] ?? "") =>
    doing.do(async () => {
      for (const f of files) {
        const file = await upload(f);
        change({ fileIds: [...ids, file.id], missing: missing.filter((x) => x !== what) });
        if (what) given = [...given, { file, name: what }]; // what one adds by hand for this one customer is theirs
        what = missing[0] ?? "";
      }
    }, true);
  // The text says it is attached. Where it does not come after all, the one written for that takes its place, but never over what somebody typed.
  // The hint stays until the text is changed.
  let stale = $state<string>();
  const came = untrack(() => ids);
  const off = (id: number) => {
    if (came.includes(id)) stale = input.text;
    change({ fileIds: ids.filter((x) => x !== id) });
  };
  const without = (what: string) => {
    const swap = !!input.later && !given.length && input.text === written && missing.length === 1;
    if (!swap) stale = input.text;
    change({ missing: missing.filter((x) => x !== what), ...(swap ? { text: input.later } : {}) });
  };
  const choose = (what: string) => ((asked = what), pick?.click());
  const keep = (g: (typeof given)[number]) =>
    doing.do(async () => {
      const r = await api.keepPaper({ fileId: g.file.id, name: g.name });
      given = given.filter((x) => x !== g);
      if (r) tell(t(`Liegt jetzt bei euren Unterlagen: ${r.paper.name}.`, `Now with your documents: ${r.paper.name}.`), { undo: true });
    }, true);
</script>

{#if !done}
  <Catch on={!!missing.length && !talk.open && !doing.now} bind:over take={(f) => void add(f)} />
  <input bind:this={pick} type="file" hidden onchange={() => (pick!.files?.length && void add([...pick!.files], asked), (pick!.value = ""))} />
{/if}
{#if ids.length}<Files {ids} drop={done ? undefined : off} />{/if}
{#if !done}
  {#each missing as what, i (what)}
    <div class="gap" class:over={over && !i}>
      <p>{#if over && !i}{t("Einfach loslassen, ich hänge es an.", "Just let go, I will attach it.")}{:else}<b>{what}</b> {t("habe ich nicht.", "is not here.")} <span class="far">{t("Zieh die Datei hierher oder such sie aus.", "Drop the file or choose it.")}</span><span class="near">{t("Gib sie mir von deinem Handy, oder schick die Mail ohne.", "Send it to me from your phone, or send the email without it.")}</span>{/if}</p>
      <div class="acts">
        <button type="button" class="b p" disabled={doing.now} aria-label={t(`Datei auswählen: ${what}`, `Choose a file: ${what}`)} onclick={() => choose(what)}>{doing.now ? t("Kommt …", "Coming …") : t("Datei auswählen", "Choose a file")}</button>
        <button type="button" class="b" disabled={doing.now} aria-label={t(`Geht auch ohne: ${what}`, `Fine without: ${what}`)} onclick={() => without(what)}>{t("Geht auch ohne", "Fine without it")}</button>
      </div>
    </div>
  {/each}
  {#if stale !== undefined && stale === input.text}<p class="mute small">{t("Schau kurz in den Text, ob dort noch steht, dass es anhängt.", "Check the text, it may still say that it is attached.")}</p>{/if}
  {#each open as g (g.file.id)}
    <div class="ask">
      <span>{t(`${g.name} fürs nächste Mal behalten?`, `Keep ${g.name} for the next time?`)}</span>
      <button type="button" class="b" disabled={doing.now} onclick={() => keep(g)}>{t("Zu den Unterlagen", "Kept with our documents")}</button>
      <button type="button" class="b" disabled={doing.now} onclick={() => (given = given.filter((x) => x !== g))}>{t("Nur dieses Mal", "Only this time")}</button>
    </div>
  {/each}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  <div class="more">
    {#if rest.length}
      <Menu class="add" label={t("Etwas anhängen", "Attach something")} items={[...rest.map((p) => ({ label: p.name, press: () => change({ fileIds: [...ids, p.fileId] }) })), "-", { label: t("Andere Datei auswählen", "Choose another file"), press: () => choose("") }]}><Icon name="clip" size={14} />{t("Etwas anhängen", "Attach something")}</Menu>
    {:else}
      <button type="button" class="add" disabled={doing.now} onclick={() => choose("")}><Icon name="clip" size={14} />{t("Etwas anhängen", "Attach something")}</button>
    {/if}
  </div>
{/if}

<style>
  .gap {
    display: grid;
    gap: 12px;
    padding: 14px 16px;
    border-radius: var(--r-md);
    background: var(--field);
    line-height: 1.5;
    transition: box-shadow var(--d1) var(--ease);
  }
  .gap.over {
    box-shadow: inset 0 0 0 2px var(--focus);
  }
  b {
    font-weight: 500;
  }
  .near {
    display: none;
  }
  @media (pointer: coarse) {
    .far {
      display: none;
    }
    .near {
      display: inline;
    }
  }
  .ask {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    color: var(--t2);
    font-size: var(--t-sm);
  }
  .ask span {
    flex: 1 1 200px;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  .more {
    display: flex;
  }
  /* The menu grows to the right from here. */
  .more :global(.list) {
    right: auto !important;
    left: 0;
    max-width: min(340px, calc(100vw - 72px));
    max-height: min(340px, 50dvh);
    overflow-y: auto;
  }
  .more :global(.add) {
    display: flex;
    align-items: center;
    gap: 8px;
    min-height: 32px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .more :global(.add:hover) {
    color: var(--ink);
  }
</style>
