<script lang="ts">
  // Our own papers at hand. They gather by themselves; here one sees them, gives a new version, and finds out who
  // still has the old one.
  import { at, data, Doing, fileURL, go, sinceDay, t, talk, tell, upload, view } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Menu, { type Item } from "@cell/app/Menu.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { onMount, tick } from "svelte";
  import { api, some, type Paper } from "../api";
  import Catch from "./Catch.svelte";
  import Holders from "./Holders.svelte";

  const it = data(() => api.listPapers(), ["paper", "edition", "moment"]);
  const papers = $derived(it.value?.papers ?? []);
  const doing = new Doing();
  let over = $state(false), box = $state<HTMLElement>(), seen = $state(false), pick = $state<HTMLInputElement>(), next: Paper | undefined;
  let held = $state.raw<Paper>(), named = $state.raw<Paper>(), joins = $state.raw<Paper>(), name = $state(""), about = $state("");

  const kept = (r: Awaited<ReturnType<typeof api.keepPaper>>) => r && tell(r.replaced ? t(`Ab jetzt geht diese Fassung mit: ${r.paper.name}.`, `This version goes along from now on: ${r.paper.name}.`) : t(`Liegt jetzt bei euren Unterlagen: ${r.paper.name}.`, `Now with your papers: ${r.paper.name}.`), { undo: true });
  const keep = (files: File[], of?: Paper) =>
    doing.do(async () => {
      for (const f of files) kept(await api.keepPaper({ fileId: (await upload(f)).id, paperId: of?.id }));
    }, true);
  const choose = (of?: Paper) => ((next = of), pick?.click());
  const drop = (p: Paper) => doing.do(async () => (await api.dropPaper({ id: p.id }), tell(t(`Herausgenommen: ${p.name}.`, `Taken out: ${p.name}.`), { undo: true })), true);
  const join = (p: Paper, old: Paper) => doing.do(async () => (kept(await api.keepPaper({ fileId: p.fileId, paperId: old.id })), (joins = undefined)), true);
  const save = () => doing.do(async () => (await api.updatePaper({ id: named!.id, name, about }), (named = undefined), tell(t("Gespeichert.", "Saved."), { undo: true })), true);
  const show = (p: Paper) => view({ id: p.fileId, name: p.file, mime: p.mime }, papers.map((x) => ({ id: x.fileId, name: x.file, mime: x.mime })));
  const items = (p: Paper): Item[] => [
    { label: t("Neue Fassung geben", "Give a new version"), press: () => choose(p) },
    ...(papers.length > 1 ? [{ label: t("Ersetzt eine andere", "Takes the place of another"), press: () => (joins = p) }] : []),
    { label: t("Name und Beschreibung ändern", "Change name and description"), press: () => ((name = p.name), (about = p.about ?? ""), (named = p)) },
    ...(p.got || p.old ? [{ label: t("Wer sie hat", "Who has it"), press: () => (held = p) }] : []),
    "-",
    { label: t("Herausnehmen", "Take it out"), press: () => void drop(p) },
  ];
  const ext = (n: string) => (/\.([a-z0-9]{1,4})$/i.exec(n)?.[1] ?? "").toUpperCase();
  const look = (p: Paper) => (p.mime === "application/pdf" ? `${fileURL(p.fileId)}/pages/1?width=600` : p.mime.startsWith("image/") ? fileURL(p.fileId) : "");

  // A link that leads here from outside: the page is there before the shelf is.
  let led = location.hash === "#papers";
  $effect(() => {
    if (it.value && led) (led = false), void tick().then(() => box?.closest("section")?.scrollIntoView());
  });

  // Named in an answer: who has it opens right away.
  const asked = $derived(Number(at.query.get("paper") ?? 0));
  $effect(() => {
    if (asked && papers.length) held = papers.find((p) => p.id === asked && (p.old || p.got));
  });
  const shut = () => ((held = undefined), asked && void go("/settings#papers", true));

  onMount(() => {
    const eye = new IntersectionObserver((e) => (seen = !!e.at(-1)?.isIntersecting), { rootMargin: "-20% 0px" });
    eye.observe(box!);
    // Handed over from the line: it was given there, and is kept here.
    const id = Number(at.query.get("file"));
    if (id) void doing.do(async () => (kept(await api.keepPaper({ fileId: id })), go("/settings#papers", true)), true);
    return () => eye.disconnect();
  });
</script>

<Catch on={seen && !talk.open && !doing.now} bind:over take={(f) => void keep(f)} />
<input bind:this={pick} type="file" multiple hidden onchange={() => (pick!.files?.length && void keep([...pick!.files].slice(0, next ? 1 : undefined), next), (pick!.value = ""))} />
<div bind:this={box} class="shelf" class:over>
  {#if it.fault && !it.value}<Fault fault={it.fault} again={it.again} small />
  {:else if !it.value}<div class="wait" style:height="220px"></div>
  {:else}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    {#if papers.length}
      <ul>
        {#each papers as p (p.id)}
          <li>
            <button type="button" class="leaf" aria-label={t(`${p.name} ansehen`, `Look at ${p.name}`)} onclick={() => show(p)}>
              {#if look(p)}<img src={look(p)} alt="" loading="lazy" />{:else}<span>{ext(p.file)}</span>{/if}
            </button>
            <div class="top"><h3>{p.name}</h3><Menu class="dots" label={t(`Mehr zu ${p.name}`, `More about ${p.name}`)} items={items(p)}><Icon name="dots" size={16} /></Menu></div>
            {#if p.about}<p>{p.about}</p>{/if}
            <small>{sinceDay(p.since).replace(/^./, (x) => x.toUpperCase())}{#if p.got}{t(`, bei ${some(p.got, "Kunden", "Kunden")}`, `, with ${some(p.got, "customer", "customers")}`)}{/if}</small>
            {#if p.twin}
              {@const old = papers.find((x) => x.id === p.twin)}
              {#if old}<button type="button" class="b" disabled={doing.now} onclick={() => join(p, old)}>{t("Ersetzt die ältere", "Takes the place of the older one")}</button>{/if}
            {/if}
            {#if p.old}<button type="button" class="lk" onclick={() => (held = p)}>{t(`${some(p.old, "Kunde hat", "Kunden haben")} noch eine ältere`, `${some(p.old, "customer still has", "customers still have")} an older one`)}</button>{/if}
          </li>
        {/each}
      </ul>
    {/if}
    <div class="give">
      <p class="t2">{#if over}{t("Einfach loslassen, ich lege es dazu.", "Just let go, I will put it here.")}{:else if doing.now}{t("Ich lege es dazu …", "Putting it here …")}{:else if papers.length}{t("Zieh eine Datei hierher. Heißt sie wie eine von oben, ersetzt sie diese.", "Drop a file here. If it is called like one above, it takes its place.")}{:else}{t("Noch liegt hier nichts. Sobald eine Preisliste oder ein Zertifikat an drei Kunden ging, liegt es von selbst hier. Du kannst mir auch gleich eine Datei geben.", "Nothing here yet. As soon as a price list or a certificate went to three customers, it is here by itself. You can also give me a file right away.")}{/if}</p>
      <button type="button" class="b" class:p={!papers.length} disabled={doing.now} onclick={() => choose()}>{t("Datei auswählen", "Choose a file")}</button>
    </div>
  {/if}
</div>

{#if held}<Holders paper={held} onclose={shut} />{/if}
{#if named}
  <Sheet title={named.name} onclose={() => (named = undefined)}>
    <form id="paper" onsubmit={(e) => (e.preventDefault(), save())}>
      <label class="field"><span>{t("Wie heißt sie?", "What is it called?")}</span><input required maxlength="80" bind:value={name} /></label>
      <label class="field"><span>{t("Was ist es, und wofür?", "What is it, and what for?")}</span><textarea bind:value={about}></textarea></label>
      <p class="mute small">{t("Danach finde ich die richtige, wenn jemand fragt.", "By this I find the right one when somebody asks.")}{#if named.self}{" "}{t("Sie kam von selbst hierher, weil sie an mehrere Kunden ging.", "It came here by itself, because it went to several customers.")}{/if}</p>
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    </form>
    {#snippet foot()}<button class="b p l" form="paper" disabled={doing.now || !name.trim()}>{t("Speichern", "Save")}</button>{/snippet}
  </Sheet>
{/if}
{#if joins}
  <Sheet title={t("Welche ersetzt sie?", "Which one does it take the place of?")} onclose={() => (joins = undefined)}>
    <p class="t2">{t(`${joins.name} wird deren neue Fassung. Wer die alte hat, weiß ich weiterhin.`, `${joins.name} becomes its new version. I still know who has the old one.`)}</p>
    <div class="rows">{#each papers.filter((x) => x.id !== joins!.id) as x (x.id)}<button class="row" disabled={doing.now} onclick={() => join(joins!, x)}><Icon name="files" size={18} /><span class="mid">{x.name}</span></button>{/each}</div>
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </Sheet>
{/if}

<style>
  .shelf {
    display: grid;
    gap: 20px;
  }
  ul {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 170px), 1fr));
    gap: 24px 18px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    align-content: start;
    justify-items: start;
    gap: 6px;
    min-width: 0;
    line-height: 1.45;
  }
  .leaf {
    display: grid;
    place-items: center;
    width: 100%;
    aspect-ratio: 210 / 190;
    margin-bottom: 6px;
    padding: 0;
    overflow: hidden;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--hl);
    color: var(--mute);
    font-weight: 600;
    transition: box-shadow var(--d1) var(--ease);
  }
  .leaf:hover {
    box-shadow: inset 0 0 0 1px var(--hl3);
  }
  /* The upper half of the page, lying in its shape: enough to know it by. */
  .leaf img {
    align-self: start;
    width: 82%;
    margin-top: 9%;
    border-radius: 4px 4px 0 0;
    box-shadow: var(--shadow-lg);
  }
  .top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
  }
  h3 {
    min-width: 0;
    font-size: var(--t-body);
    font-weight: 500;
    overflow-wrap: anywhere;
    hyphens: auto;
  }
  .top :global(.dots) {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    margin: -4px -6px 0 0;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: var(--mute);
  }
  .top :global(.dots:hover) {
    background: var(--tint-ink);
    color: var(--ink);
  }
  li p {
    color: var(--t2);
    font-size: var(--t-sm);
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .lk {
    padding: 0;
    border: 0;
    background: none;
    font-size: var(--t-sm);
    text-align: left;
  }
  .give {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 14px 16px;
    border-radius: var(--r-md);
    background: var(--field);
    transition: box-shadow var(--d1) var(--ease);
  }
  .give p {
    flex: 1 1 260px;
    line-height: 1.5;
  }
  .over .give {
    box-shadow: inset 0 0 0 2px var(--focus);
  }
  form {
    display: grid;
    gap: 14px;
  }
  @media (max-width: 720px) {
    ul {
      grid-template-columns: minmax(0, 1fr);
    }
    li {
      grid-template-columns: 92px minmax(0, 1fr);
      column-gap: 14px;
    }
    li > :global(*) {
      grid-column: 2;
    }
    .leaf {
      grid-area: 1 / 1 / span 6 / 2;
      aspect-ratio: 210 / 230;
      margin: 0;
    }
  }
  .rows {
    margin-top: 10px;
  }
</style>
