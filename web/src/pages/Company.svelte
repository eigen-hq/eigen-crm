<script lang="ts">
  // Everything about one company, so whoever opens it knows in ten seconds
  // where things stand: first in words, then what comes next, then what it
  // rests on.
  import { ago, at, data, day, Doing, go, here, prose, say, t, talk, team, tell, time, titled, view } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu, { type Item } from "@cell/app/Menu.svelte";
  import type { Proposal as P } from "@cell/app";
  import Proposal from "@cell/app/Proposal.svelte";
  import Prose from "@cell/app/Prose.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { call } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { api, moods, open as isOpen, stages, stage, type Company, type Deal, type Fact } from "../api";
  import Amount from "../parts/Amount.svelte";
  import Around from "../parts/Around.svelte";
  import CompanySheet from "../parts/CompanySheet.svelte";
  import DealSheet from "../parts/DealSheet.svelte";
  import HandOver from "../parts/HandOver.svelte";
  import Mind from "../parts/Mind.svelte";
  import Moments from "../parts/Moments.svelte";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import PersonSheet from "../parts/PersonSheet.svelte";
  import Phone from "../parts/Phone.svelte";
  import Promise from "../parts/Promise.svelte";
  import Weeks from "../parts/Weeks.svelte";

  let { id }: { id: number } = $props();
  const all = data(() => api.getCompany({ id }), ["company", "person", "address", "deal", "moment", "fact", "promise", "x_read"]);
  const cards = data(() => call<{ proposals: P[] }>("listProposals", { ref: `company/${id}` }), ["proposal"]);
  const v = $derived(all.value), c = $derived(v?.company);
  const around = data(() => api.getAround({ id }), ["deal"]);
  // Their website is being read: it is done in a moment, and whoever asked for it hears what came of it.
  let looks = $state(false);
  const site = $derived(v?.site?.state);
  $effect(() => {
    if (site !== "looking") return;
    const i = setInterval(all.again, 2500);
    return () => clearInterval(i);
  });
  $effect(() => {
    if (!looks || !site || site === "looking") return;
    looks = false;
    tell(site === "closed" ? t("Ihre Webseite möchte nicht, dass Programme sie lesen. Ich lasse sie in Ruhe.", "Their website does not want programs to read it. I leave it alone.") : site === "none" ? (c?.website || c?.domain ? t("Ihre Webseite konnte ich nicht lesen. Stimmt die Adresse noch?", "I could not read their website. Is the address still right?") : t("Eine Webseite von ihnen, der ich trauen kann, habe ich nicht gefunden.", "I did not find a website of theirs I can trust.")) : t("Nachgelesen. Was noch fehlte und dort steht, ist jetzt da.", "I had a look. What was missing and stands there is here now."));
  });
  titled(() => c?.name);
  const steps = $derived((cards.value?.proposals ?? []).filter((p) => p.state === "open" || p.state === "failed"));
  const main = $derived(v?.deals.find(isOpen) ?? v?.deals[0]);
  let moment = $derived(Number(at.query.get("m") ?? 0)), person = $derived(Number(at.query.get("p") ?? 0)), addPerson = $state(false), change = $state(false), deal = $state.raw<Deal>(), newDeal = $state(false), fact = $state.raw<Fact>(), merge = $state(false), forget = $state(false);
  const doing = new Doing();
  // Who looks after them; where one person runs it all, nothing of it shows.
  let hand = $state(false);
  $effect(() => void team().catch(() => {}));
  const many = $derived((here.team?.length ?? 0) > 1), owner = $derived(here.team?.find((x) => x.sub === c?.owner)?.name ?? "");
  const lead = $derived(c?.phone && !v?.people.some((p) => p.phone === c.phone) ? c.phone : "");
  const span = (n: number) => (n >= 60 ? t(`${Math.round(n / 30)} Monate`, `${Math.round(n / 30)} months`) : n >= 11 ? t(`${Math.round(n / 7)} Wochen`, `${Math.round(n / 7)} weeks`) : t(`${n} Tage`, `${n} days`));
  const open = (m: number) => void (moment = m);
  $effect(() => {
    talk.ref = `company/${id}`;
    return () => void (talk.ref = "");
  });
  const next = (what = "") => doing.do(async () => (await api.prepareNext({ companyId: id, what: what || undefined }), tell(t("Ich bereite etwas vor. Es liegt gleich hier.", "I am preparing something. It will be here in a moment."))));
  // I told it by the name and was wrong.
  const is = (sole: boolean) => doing.do(async () => (await api.updateCompany({ id, sole }), tell(sole ? t(`${c?.name} ist jetzt ein Mensch. Wer Menschen zum ersten Mal anspricht, braucht ihre Einwilligung, darauf achte ich.`, `${c?.name} is a person now. Approaching people for the first time needs their consent, I watch that.`) : t(`${c?.name} ist jetzt eine Firma.`, `${c?.name} is a company now.`), { undo: true })));
  const items = $derived<Item[]>([
    { label: t("Daten ändern", "Change the data"), press: () => (change = true) },
    { label: t("Auf ihrer Webseite nachsehen", "Look at their website"), press: () => doing.do(async () => (await api.fillCompany({ id }), (looks = true), void all.again())) },
    { label: t("Weiteres Geschäft", "Another deal"), press: () => (newDeal = true) },
    { label: t("Mit einer anderen Firma zusammenlegen", "Merge with another company"), press: () => (merge = true) },
    c?.sole
      ? { label: t("Das ist eine Firma, kein einzelner Mensch", "This is a company, not a single person"), press: () => is(false) }
      : { label: t("Das ist ein Mensch, keine Firma", "This is a person, not a company"), press: () => is(true) },
    "-",
    { label: t("Gehört nicht ins CRM", "Does not belong in the CRM"), press: () => doing.do(async () => (await api.leaveOut({ companyId: id }), tell(t(`${c?.name} ist draußen. Neue Mails von dort lasse ich weg.`, `${c?.name} is out. I leave out new mail from there.`), { undo: true }), go("/companies"))) },
    { label: t("Für immer löschen", "Delete for good"), bad: true, press: () => (forget = true) },
  ]);
  const promises = $derived(v?.promises.filter((p) => p.state === "open") ?? []);
  const kept = $derived(v?.promises.filter((p) => p.state === "kept").length ?? 0);
  // The person's facts go by their name; what counts for the company stands first.
  const setFact = (f: Fact, value: string) =>
    doing.do(async () => {
      await api.setFact({ id: f.id, value });
      fact = undefined;
      tell(value ? t("Gespeichert.", "Saved.") : t("Weg.", "Gone."), { undo: true });
    });
  let factText = $state("");
  // Two that are one.
  let q = $state("");
  const others = data(() => (merge ? api.findCompanies({ q: q.trim() || undefined, limit: 8 }) : globalThis.Promise.resolve({ companies: [] as Company[], total: 0 })), []);
  const join = (other: Company) => doing.do(async () => (await api.mergeCompanies({ id, other: other.id }), (merge = false), tell(t(`${other.name} gehört jetzt hierher.`, `${other.name} is part of this now.`), { undo: true })));
  const line = $derived(c ? [c.industry, c.size && t(`${c.size} Leute`, `${c.size} people`), c.street, c.street ? [c.zip, c.city].filter(Boolean).join(" ") : c.city].filter(Boolean).join(", ") : "");
</script>

{#snippet track(d: Deal)}
  {@const i = stages.findIndex((s) => s.id === d.stage)}
  <button class="deal" onclick={() => (deal = d)}>
    <span class="dt"><b>{d.title}</b><Amount amount={d.amount} per={d.per} /></span>
    <span class="tr" class:lost={d.stage === "lost"} aria-hidden="true">{#each stages.slice(0, 5) as s, k (s.id)}<i class:on={d.stage !== "lost" && k <= i} style:--at="{k * 25}%"></i>{/each}</span>
    <span class="dt"><small>{say(stage(d.stage)!.name)}{#if d.stageAt}{" "}{t("seit", "since")} {day(d.stageAt)}{/if}</small>{#if d.closeOn && isOpen(d)}<small>{t("Entscheidung", "Decision")} {day(d.closeOn)}</small>{/if}</span>
    {#if d.why}<span class="t2 small">{d.why}</span>{/if}
  </button>
{/snippet}

<div class="page">
  {#if all.fault && !v}<Fault fault={all.fault} again={all.again}><a class="b" href="/companies">{t("Zu allen Firmen", "To all companies")}</a></Fault>
  {:else if !v || !c}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="420px"></div>
  {:else}
    <header class="head">
      <div class="id">
        <Avatar name={c.name} company={!c.sole} size={56} web={c.domain || c.website} />
        <div>
          <h1 class="t-num">{c.name}</h1>
          <p class="t2">{line}{#if c.website}{#if line}{" "}<span class="mute">|</span>{" "}{/if}<a class="lk" href={/^https?:/.test(c.website) ? c.website : `https://${c.website}`} target="_blank" rel="noreferrer">{c.domain || c.website.replace(/^https?:\/\//, "")}</a>{/if}</p>{#if many || v.site?.from.length}<p class="small by">{#if many}<button class="lk" onclick={() => (hand = true)}>{!owner ? t("Noch kümmert sich niemand", "Nobody looks after them yet") : c.owner === here.me?.person.sub ? t("Du kümmerst dich", "You look after them") : t(`${owner} kümmert sich`, `${owner} looks after them`)}</button>{/if}{#if v.site?.from.length}<button class="lk" onclick={() => (change = true)}>{t("Von ihrer Webseite ergänzt", "Filled in from their website")}</button>{/if}</p>{/if}
        </div>
        <span class="do">
          <button class="b" onclick={() => talk.begin({ ref: `company/${id}`, label: c.name, ask: t("Was gab es?", "What happened?") })}><Icon name="write" size={14} />{t("Etwas erzählen", "Tell something")}</button>
          {#if lead}<Phone class="b" phone={lead} companyId={id} company={c.name} label={t(`${c.name} anrufen`, `Call ${c.name}`)}><Icon name="phone" size={14} />{t("Anrufen", "Call")}</Phone>{/if}
          <Menu label={t("Mehr", "More")} {items}><Icon name="dots" size={16} /></Menu>
        </span>
      </div>
      {#if c.standing}
        <div class="standing"><Mascot mood={v.reading ? "think" : c.mood === "upset" ? "worry" : c.mood === "good" ? "happy" : "neutral"} size={32} ring /><div class="lead ink"><Prose text={c.standing} /></div></div>
      {:else if site === "looking"}<div class="standing"><Mascot mood="think" size={32} ring /><p class="lead">{t("Ich lese gerade auf ihrer Webseite nach, wer sie sind.", "I am reading on their website who they are.")}</p></div>
      {:else if c.about && !v.reading}<div class="standing"><Mascot mood="neutral" size={32} ring /><div class="lead ink"><p>{c.about}</p></div></div>
      {:else if v.reading}<div class="standing"><Mascot mood="think" size={32} ring /><p class="lead">{t("Ich lese gerade, was ihr miteinander geschrieben habt.", "I am reading what you wrote to each other.")}</p></div>{/if}
      {#if c.mood && c.mood !== "fine"}<p class="mood small"><span class="tag">{say(moods[c.mood]!)}</span>{#if c.moodWhy}<span class="mute">{c.moodWhy}</span>{/if}</p>{/if}
    </header>

    <div class="cols">
      <div class="stack">
        {#each steps as p (p.id)}<section class="card ready"><Proposal {p} again={cards.again} /></section>
        {:else}
          <section class="card none"><div class="say"><Mind company={id} /></div><p class="t2">{main?.restUntil ? t(`Ruht bis ${day(main.restUntil)}. Ich melde mich dann von selbst.`, `Rests until ${day(main.restUntil)}. I will come back to it by myself.`) : around.value?.says.length ? t("Sonst ist gerade nichts zu tun. Sobald sich etwas bewegt, bereite ich den nächsten Schritt vor.", "Nothing else to do right now. As soon as something moves, I prepare the next step.") : t("Gerade ist nichts zu tun. Sobald sich etwas bewegt, bereite ich den nächsten Schritt vor.", "Nothing to do right now. As soon as something moves, I prepare the next step.")}</p><button class="b" disabled={doing.now} onclick={() => next()}><Icon name="ai" size={14} />{t("Trotzdem etwas vorbereiten", "Prepare something anyway")}</button></section>
        {/each}
        <section class="card">
          <h2 class="ct"><Icon name="chat" />{t("Kontakt im letzten halben Jahr", "Contact in the last half year")}</h2>
          <Weeks weeks={v.weeks} />
          {#if v.rhythm.every}<p class="beat small" class:mute={!v.rhythm.quiet}>{t(`Meist sprecht ihr alle ${span(v.rhythm.every)}`, `You usually talk every ${span(v.rhythm.every)}`)}{v.rhythm.quiet ? t(`, jetzt sind es ${span(v.rhythm.since)}.`, `, now it has been ${span(v.rhythm.since)}.`) : "."}</p>{/if}
        </section>
        <section class="card">
          <h2 class="ct"><Icon name="past" />{t("Was war", "What happened")}</h2>
          {#if v.moments.length}<Moments moments={v.moments} more={v.more} company={id} {open} />
          {:else}<p class="mute">{t("Noch hattet ihr keinen Kontakt.", "You have not been in contact yet.")}</p>{/if}
        </section>
      </div>
      <div class="stack">
        <Around v={around.value} />
        {#if v.ahead.length}
          <section class="card">
            <h2 class="ct"><Icon name="calendar" />{t("Kommt noch", "Coming up")}</h2>
            <div class="rows">{#each v.ahead as m (m.id)}<button class="row" onclick={() => open(m.id)}><span class="mid"><b>{m.title}</b><small>{day(m.at)}, {time(m.at)}{#if m.place}, {m.place}{/if}</small></span></button>{/each}</div>
          </section>
        {/if}
        {#if v.deals.length}
          <section class="card"><h2 class="ct"><Icon name="card" />{v.deals.length > 1 ? t("Geschäfte", "Deals") : t("Geschäft", "Deal")}</h2><div class="deals">{#each v.deals as d (d.id)}{@render track(d)}{/each}</div></section>
        {/if}
        {#if promises.length || kept}
          <section class="card">
            <h2 class="ct"><Icon name="check" />{t("Versprochen", "Promised")}{#if kept}<span class="end mute">{t(`${kept} gehalten`, `${kept} kept`)}</span>{/if}</h2>
            {#each [[true, t("Von uns", "By us")], [false, t("Von ihnen", "By them")]] as const as [ours, l] (l)}
              {@const list = promises.filter((p) => p.ours === ours)}
              {#if list.length}<h3>{l}</h3><div class="rows">{#each list as p (p.id)}<Promise {p} {open} />{/each}</div>{/if}
            {/each}
            {#if !promises.length}<p class="mute">{t("Nichts mehr offen.", "Nothing open any more.")}</p>{/if}
          </section>
        {/if}
        <section class="card">
          <h2 class="ct"><Icon name="team" />{t("Menschen", "People")}<button class="b round sm end" aria-label={t("Menschen eintragen", "Add a person")} onclick={() => (addPerson = true)}><Icon name="plus" size={14} /></button></h2>
          <div class="rows">
            {#each v.people as p (p.id)}<div class="man" class:left={p.left}><button class="row" onclick={() => (person = p.id)}><Avatar name={p.name} size={36} /><span class="mid"><b class="cut">{p.name}</b><small class="cut">{#if p.left}{t("arbeitet nicht mehr dort", "no longer works there")}{:else}{p.role || p.mails[0] || ""}{/if}{#if p.objectedAt}{t(", möchte nicht angesprochen werden", ", does not want to be approached")}{/if}</small></span>{#if p.lastAt}<small>{ago(p.lastAt)}</small>{/if}</button>{#if p.phone && !p.left}<Phone class="b round" phone={p.phone} companyId={id} company={c.name} who={p.name} label={t(`${p.name} anrufen`, `Call ${p.name}`)}><Icon name="phone" size={16} /></Phone>{/if}</div>
            {:else}<p class="mute pad">{t("Noch niemand.", "Nobody yet.")}</p>{/each}
          </div>
        </section>
        {#if v.facts.length}
          <section class="card">
            <h2 class="ct"><Icon name="know" />{t("Was wir wissen", "What we know")}</h2>
            {#each [v.facts.filter((f) => f.own), v.facts.filter((f) => !f.own)] as some, i (i)}{#if some.length}<ul class="facts" class:own={!i}>
              {#each some as f (f.id)}
                <li>
                  <button onclick={() => ((fact = f), (factText = f.value))}><small>{f.key}{#if f.person}, {f.person}{/if}</small><span>{f.value}</span></button>
                </li>
              {/each}
            </ul>{/if}{/each}
          </section>
        {/if}
        <section class="card">
          <h2 class="ct"><Icon name="shield" />{t("So dürft ihr sie ansprechen", "How you may approach them")}</h2>
          {#if v.contact.ways.every((w) => w.may === "yes" && w.why === v.contact.ways[0]!.why)}<p class="t2">{t("Mail, Anruf und Brief sind in Ordnung.", "Mail, calls and letters are fine.")} {v.contact.ways[0]?.why}</p>
          {:else}<ul class="ways">
            {#each v.contact.ways as w (w.kind)}<li class={w.may}><Icon name={w.may === "yes" ? "check" : w.may === "no" ? "x" : "info"} size={14} /><span><b>{w.kind === "mail" ? t("Mail", "Mail") : w.kind === "call" ? t("Anruf", "Call") : t("Brief", "Letter")}</b>{" "}<span class="t2">{w.why}</span></span></li>{/each}
          </ul>{/if}
          {#if v.contact.note}<p class="mute small">{v.contact.note}</p>{/if}
        </section>
      </div>
    </div>
  {/if}
</div>

{#if moment}<MomentSheet id={moment} onclose={() => (at.query.has("m") ? void go(`/companies/${id}`, true) : (moment = 0))} />{/if}
{#if person || addPerson}<PersonSheet id={person} company={id} onclose={() => ((addPerson = false), at.query.has("p") ? void go(`/companies/${id}`, true) : (person = 0))} />{/if}
{#if change && c}<CompanySheet company={c} site={v?.site} onclose={() => (change = false)} />{/if}
{#if deal || newDeal}<DealSheet {deal} company={id} onclose={() => ((deal = undefined), (newDeal = false))} />{/if}
{#if fact}
  <Sheet title={fact.key} onclose={() => (fact = undefined)}>
    <form id="fact" onsubmit={(e) => (e.preventDefault(), setFact(fact!, factText))}>
      <label class="field"><span>{t("Was stimmt?", "What is right?")}</span><textarea bind:value={factText}></textarea></label>
      {#if fact.quote}<blockquote>„{fact.quote}“{#if fact.fileId}<button type="button" class="lk" onclick={() => view({ id: fact!.fileId!, name: fact!.file ?? "" })}>{t(`Steht in ${fact.file}`, `Stands in ${fact.file}`)}</button>{:else if fact.momentId}<button type="button" class="lk" onclick={() => ((moment = fact!.momentId!), (fact = undefined))}>{t("Ganz lesen", "Read it all")}</button>{:else if fact.url}<a class="lk" href={fact.url} target="_blank" rel="noreferrer">{t("Zur Seite", "To the page")}</a>{/if}</blockquote>
      {:else}<p class="mute small">{t("Das hat jemand von euch eingetragen.", "One of you added this.")}</p>{/if}
    </form>
    {#snippet foot()}<button class="b p l" form="fact" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" onclick={() => setFact(fact!, "")}>{t("Stimmt nicht, weg damit", "Not true, drop it")}</button>{/snippet}
  </Sheet>
{/if}
{#if hand && c}<HandOver company={c} onclose={() => (hand = false)} />{/if}
{#if merge}
  <Sheet title={t("Wer gehört noch dazu?", "Who else belongs to them?")} onclose={() => (merge = false)}>
    <div class="m">
      <!-- svelte-ignore a11y_autofocus -->
      <input class="in" autofocus bind:value={q} placeholder={t("Name der anderen Firma", "Name of the other company")} aria-label={t("Name der anderen Firma", "Name of the other company")} />
      <div class="rows">{#each (others.value?.companies ?? []).filter((x) => x.id !== id) as x (x.id)}<button class="row" disabled={doing.now} onclick={() => join(x)}><Avatar name={x.name} company size={32} web={x.domain || x.website} /><span class="mid"><b>{x.name}</b><small>{x.domain || x.city || ""}</small></span></button>{/each}</div>
      <p class="mute small">{t(`Alles von dort kommt zu ${c?.name}. Das lässt sich zurücknehmen.`, `Everything from there moves to ${c?.name}. You can take that back.`)}</p>
    </div>
  </Sheet>
{/if}
{#if forget}
  <Sheet title={t(`${c?.name} für immer löschen?`, `Delete ${c?.name} for good?`)} onclose={() => (forget = false)}>
    <p class="t2">{t("Die Firma, ihre Menschen und alles, was hier dazu steht, verschwinden für immer. Eure Mails im Postfach bleiben.", "The company, its people and everything here about them disappear for good. Your mail in the mailbox stays.")}</p>
    {#snippet foot()}<button class="b p l" disabled={doing.now} onclick={() => doing.do(async () => (await api.forgetCompany({ id }), go("/companies"), tell(t("Gelöscht.", "Deleted."))))}>{t("Für immer löschen", "Delete for good")}</button><button class="b l" onclick={() => (forget = false)}>{t("Behalten", "Keep")}</button>{/snippet}
  </Sheet>
{/if}

<style>
  .id {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 16px;
  }
  .id > div {
    flex: 1 1 320px;
    min-width: 0;
  }
  h1 {
    overflow-wrap: anywhere;
  }
  .by {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 16px;
  }
  .do {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    margin-left: auto;
  }
  .standing {
    display: flex;
    gap: 14px;
    margin-top: 20px;
  }
  .ink {
    max-width: 66ch;
    padding-top: 2px;
    color: var(--ink);
    font-size: var(--t-title);
    line-height: 1.45;
    letter-spacing: var(--tr-s);
  }
  .mood {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-left: 46px;
  }
  .cols {
    display: grid;
    grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr);
    gap: var(--s3);
    align-items: start;
  }
  .none {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
  }
  .say {
    flex: 1 0 100%;
  }
  .say:empty {
    display: none;
  }
  .none p {
    max-width: 48ch;
  }
  .row .mid {
    display: grid;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  h3 {
    margin-top: 8px;
    color: var(--mute);
    font-size: var(--t-cap);
    font-weight: 500;
  }
  .man {
    display: flex;
    align-items: center;
    gap: 6px;
    padding-right: 12px;
  }
  .man .row {
    flex: 1;
    min-width: 0;
  }
  .left .row {
    opacity: 0.6;
  }
  .beat {
    margin-top: 14px;
  }
  .id .lk {
    min-height: 24px;
    padding: 0;
    border: 0;
    background: none;
  }
  .pad {
    padding: 0 12px;
  }
  .sm {
    width: 28px;
    height: 28px;
  }
  .deals {
    display: grid;
    gap: 20px;
  }
  .deal {
    display: grid;
    gap: 10px;
    margin: -8px -12px;
    padding: 8px 12px;
    border: 0;
    border-radius: var(--r-md);
    background: none;
    text-align: left;
    line-height: 1.4;
  }
  .deal:hover {
    background: var(--tint-ink);
  }
  .dt {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 2px 14px;
  }
  .tr {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    gap: 4px;
  }
  .tr i {
    height: 6px;
    border-radius: 3px;
    background: var(--field);
  }
  .tr i.on {
    background: color-mix(in oklab, var(--g2) var(--at), var(--g1));
  }
  .facts {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 170px), 1fr));
    gap: 4px;
    margin: 0 -10px;
  }
  .facts.own {
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 120px), 1fr));
  }
  .facts.own span {
    font-weight: 500;
  }
  .own + .facts {
    margin-top: 8px;
    padding-top: 8px;
    border-top: 1px solid var(--hl);
  }
  .facts button {
    display: grid;
    gap: 2px;
    align-content: start;
    width: 100%;
    height: 100%;
    padding: 8px 10px;
    border: 0;
    border-radius: 12px;
    background: none;
    text-align: left;
    line-height: 1.4;
  }
  .facts button:hover {
    background: var(--tint-ink);
  }
  .ways {
    display: grid;
    gap: 8px;
  }
  .ways li {
    display: flex;
    gap: 10px;
    line-height: 1.45;
  }
  .ways :global(svg) {
    margin-top: 3px;
  }
  .ways .no :global(svg) {
    color: var(--mute);
  }
  .ways + p {
    margin-top: 12px;
  }
  blockquote {
    display: grid;
    gap: 6px;
    justify-items: start;
    margin: 16px 0 0;
    padding: 14px 16px;
    border-radius: var(--r-md);
    background: var(--field);
    line-height: 1.5;
  }
  blockquote button {
    padding: 0;
    border: 0;
    background: none;
  }
  .m {
    display: grid;
    gap: 12px;
  }
  @container sheet (max-width: 900px) {
    .cols {
      grid-template-columns: minmax(0, 1fr);
    }
  }
  @media (max-width: 720px) {
    .id {
      gap: 12px;
    }
    .id {
      flex-wrap: wrap;
    }
    .id > div {
      flex: 1 1 60%;
    }
    .do {
      margin-left: 0;
    }
    .ink {
      font-size: var(--t-lead);
    }
    .mood {
      flex-wrap: wrap;
    }
  }
</style>
