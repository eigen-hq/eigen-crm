<script lang="ts">
  // New customers: one sentence says who fits, the AI looks, and a person
  // says yes or no to each. Every no makes the next find better.
  import { data, Doing, go, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { api, Num, some, type Found, type Search } from "../api";

  const all = data(() => api.listSearches(), ["search", "prospect"]);
  const list = $derived(all.value?.searches ?? []);
  let want = $state(""), no = $state(0), why = $state(""), edit = $state(0), text = $state("");
  const doing = new Doing(), start = new Doing();
  const begin = () => start.do(async () => (await api.startSearch({ text: want }), (want = "")), true);
  const yes = (p: Found) =>
    doing.do(async () => {
      const r = await api.judgeProspect({ id: p.id, yes: true });
      tell(t(`${p.name} ist aufgenommen. Die erste Ansprache liegt gleich bei Heute.`, `${p.name} is one of yours now. The first approach will be on Today in a moment.`), { undo: true, button: r.companyId ? { label: t("Ansehen", "Open"), press: () => void go(`/companies/${r.companyId}`) } : undefined });
    });
  const decline = (p: Found) =>
    doing.do(async () => {
      await api.judgeProspect({ id: p.id, yes: false, reason: why.trim() || undefined });
      tell(why.trim() ? t("Gut, das merke ich mir für die nächsten.", "All right, I will keep that in mind for the next ones.") : t("Gut, dann nicht.", "All right, then not."), { undo: true });
      no = 0;
      why = "";
    });
  const fresh = $derived(list.reduce((n, s) => n + s.found.filter((p) => p.state === "new").length, 0));
  const fits = (n: number) => (n === 3 ? t("Passt sehr gut", "Fits very well") : n === 2 ? t("Passt gut", "Fits well") : t("Passt vielleicht", "Might fit"));
  const ideas = [
    t("Kanzleien in unserer Nähe", "Law firms near us"),
    t("Firmen, die gerade ein neues Büro beziehen", "Companies that are moving into a new office"),
    t("Betriebe, die unseren besten Kunden ähneln", "Businesses like our best customers"),
  ];
  const status = (s: Search) => (s.state === "looking" ? t("Ich suche gerade. Das dauert ein paar Minuten, du kannst weitermachen.", "I am looking right now. It takes a few minutes, just carry on.") : s.state === "paused" ? t("Pausiert.", "Paused.") : "");
</script>

<div class="page">
  <header class="head">
    <h1 class="headline">{fresh ? t(`${Num(fresh)} ${fresh === 1 ? "Firma könnte" : "Firmen könnten"} zu euch passen.`, `${Num(fresh)} ${fresh === 1 ? "company" : "companies"} might fit you.`) : t("Wer passt gut zu euch?", "Who fits you well?")}</h1>
    <p class="lead">{fresh ? t("Sag Ja oder Nein. Bei Ja bereite ich die erste Ansprache vor, so wie es erlaubt ist.", "Say yes or no. If it is a yes, I will prepare the first approach, in a way the law allows.") : t("Beschreib es in einem Satz. Ich suche passende Firmen, lese ihre Seiten und sage dir, warum sie passen.", "Describe it in one sentence. I will look for companies, read their websites and tell you why they fit.")}</p>
  </header>
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />
  {:else if !all.value}<div class="wait" style:height="320px"></div>
  {:else}
    {#each list as s (s.id)}
      {@const news = s.found.filter((p) => p.state === "new")}
      {@const said = s.found.filter((p) => p.state !== "new")}
      <section class="search">
        <div class="sh">
          <Mascot mood={s.state === "looking" ? "think" : s.state === "paused" ? "sleep" : "neutral"} size={36} ring />
          {#if edit === s.id}
            <form onsubmit={(e) => (e.preventDefault(), doing.do(async () => (await api.updateSearch({ id: s.id, text }), (edit = 0))))}>
              <!-- svelte-ignore a11y_autofocus -->
              <textarea class="in" autofocus bind:value={text} aria-label={t("Wen suchen wir?", "Who are we looking for?")}></textarea>
              <div class="acts"><button class="b p" disabled={doing.now}>{t("So suchen", "Look for these")}</button><button type="button" class="b" onclick={() => (edit = 0)}>{t("Abbrechen", "Cancel")}</button></div>
            </form>
          {:else}
            <div class="mid"><h2>{s.text}</h2><p class="mute small">{status(s) || s.note}</p></div>
            <div class="acts">
              {#if s.state !== "looking"}<button class="b" disabled={doing.now} onclick={() => doing.do(() => api.updateSearch({ id: s.id, state: "looking" }))}><Icon name="search" size={14} />{t("Mehr finden", "Find more")}</button>{/if}
              <button class="b" onclick={() => ((edit = s.id), (text = s.text))}><Icon name="write" size={14} />{t("Ändern", "Change")}</button>
              <Menu label={t("Mehr", "More")} items={[...(s.state === "looking" ? [{ label: t("Suche anhalten", "Pause the search"), press: () => void doing.do(() => api.updateSearch({ id: s.id, state: "paused" })) }, "-" as const] : []), { label: t("Suche löschen", "Delete the search"), press: () => void doing.do(async () => (await api.dropSearch({ id: s.id }), tell(t("Gelöscht.", "Deleted."), { undo: true }))) }]}><Icon name="dots" size={16} /></Menu>
            </div>
          {/if}
        </div>
        <div class="found">
          {#each news as p (p.id)}
            <article class="card">
              <header>
                <Avatar name={p.name} company size={44} web={p.domain} />
                <div><h3>{p.name}</h3><p class="mute small">{[p.city, p.person].filter(Boolean).join(", ")}{#if p.city || p.person}{" "}|{" "}{/if}<a class="lk" href={p.url} target="_blank" rel="noreferrer">{p.domain}</a></p></div>
              </header>
              <p>{p.about}</p>
              <div class="why">
                <span class="fit" role="img" aria-label={fits(p.fit)} title={fits(p.fit)}>{#each [1, 2, 3] as n (n)}<i class:on={n <= p.fit} style:--at="{n * 30}%"></i>{/each}</span>
                <p>{p.why}</p>
              </div>
              {#if p.quote}<blockquote>„{p.quote}“</blockquote>{/if}
              {#if no === p.id}
                <form class="no" onsubmit={(e) => (e.preventDefault(), decline(p))}>
                  <!-- svelte-ignore a11y_autofocus -->
                  <input class="in" autofocus bind:value={why} placeholder={t("Was stört dich daran?", "What is wrong with it?")} aria-label={t("Was stört dich daran?", "What is wrong with it?")} onkeydown={(e) => e.key === "Escape" && (no = 0)} />
                  <button class="b" disabled={doing.now}>{t("Weg damit", "Dismiss it")}</button>
                </form>
              {:else}
                <div class="acts"><button class="b p l" disabled={doing.now} onclick={() => yes(p)}>{t("Passt, vorbereiten", "Fits, prepare it")}</button><button class="b l" disabled={doing.now} onclick={() => ((no = p.id), (why = ""))}>{t("Passt nicht", "Does not fit")}</button></div>
              {/if}
            </article>
          {:else}
            {#if s.state === "looking"}{#each [0, 1] as i (i)}<div class="wait" style:height="220px"></div>{/each}{/if}
          {/each}
        </div>
        {#if said.length}<p class="said mute small">{t(`Schon entschieden: ${said.filter((p) => p.state === "yes").length} aufgenommen, ${some(said.filter((p) => p.state === "no").length, "passte", "passten")} nicht.`, `Already decided: ${said.filter((p) => p.state === "yes").length} taken in, ${said.filter((p) => p.state === "no").length} did not fit.`)}</p>{/if}
      </section>
    {/each}
    <section class="card">
      <form class="new" onsubmit={(e) => (e.preventDefault(), begin())}>
        <h2 class="t-title">{list.length ? t("Noch jemanden suchen?", "Look for someone else?") : t("Wen suchen wir?", "Who are we looking for?")}</h2>
        <textarea class="in" bind:value={want} placeholder={t("Zum Beispiel: Steuerbüros mit 10 bis 50 Leuten in Hamburg und Umland, die gerade jemanden suchen", "For example: tax offices with 10 to 50 people in and around Hamburg that are hiring")} aria-label={t("Wen suchen wir?", "Who are we looking for?")}></textarea>
        <div class="acts">{#each ideas as i (i)}<button type="button" class="tag" onclick={() => (want = i)}>{i}</button>{/each}</div>
        {#if start.fault}<Fault fault={start.fault} small />{/if}
        <div class="acts"><button class="b p l" disabled={start.now || !want.trim()}>{t("Suchen lassen", "Start looking")}</button></div>
      </form>
    </section>
  {/if}
</div>

<style>
  .search {
    display: grid;
    gap: var(--s3);
    margin-bottom: var(--s6);
  }
  .sh {
    display: flex;
    align-items: center;
    gap: 14px;
  }
  .sh .mid,
  .sh form {
    flex: 1;
    display: grid;
    gap: 4px;
    min-width: 0;
  }
  .sh form {
    gap: 10px;
  }
  h2:not(.t-title) {
    font-size: var(--t-lead);
    font-weight: 500;
    line-height: 1.4;
    text-wrap: pretty;
  }
  .found {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 400px), 1fr));
    gap: var(--s3);
  }
  article {
    display: flex;
    flex-direction: column;
    gap: 14px;
    line-height: 1.5;
  }
  article header {
    display: flex;
    align-items: center;
    gap: 14px;
  }
  article header div {
    min-width: 0;
  }
  h3 {
    font-size: var(--t-lead);
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  article > :is(.acts, .no) {
    margin-top: auto;
    padding-top: 4px;
  }
  .why {
    display: flex;
    gap: 14px;
    color: var(--t2);
  }
  .fit {
    flex: none;
    display: flex;
    align-items: flex-end;
    gap: 3px;
    height: 18px;
  }
  .fit i {
    width: 5px;
    height: 14px;
    border-radius: 3px;
    background: var(--field);
  }
  .fit i:nth-child(1) {
    height: 7px;
  }
  .fit i:nth-child(2) {
    height: 11px;
  }
  .fit i:nth-child(3) {
    height: 15px;
  }
  .fit i.on {
    background: color-mix(in oklab, var(--g2) var(--at), var(--g1));
  }
  blockquote {
    margin: 0;
    padding: 10px 14px;
    border-radius: 12px;
    background: var(--field);
    font-size: var(--t-sm);
  }
  .no {
    display: flex;
    gap: 8px;
  }
  .no .b {
    height: 40px;
  }
  .new {
    display: grid;
    gap: 14px;
  }
  textarea.in {
    min-height: 84px;
    resize: none;
    field-sizing: content;
    font-size: var(--t-lead);
    line-height: 1.5;
  }
  button.tag {
    height: 30px;
    border: 0;
    white-space: normal;
  }
  button.tag:hover {
    background: var(--tint2);
    color: var(--ink);
  }
  @media (max-width: 45em) {
    .sh {
      flex-wrap: wrap;
    }
    .sh .mid {
      flex-basis: calc(100% - 60px);
    }
    button.tag {
      height: auto;
      min-height: 32px;
      padding: 7px 12px;
      text-align: left;
    }
  }
</style>
