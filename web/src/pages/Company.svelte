<script lang="ts">
  // Everything about one company, so whoever opens it knows in ten seconds
  // where things stand: first in words, then what comes next, then what it
  // rests on.
  import { ago, at, data, day, daysTo, Doing, go, here, prose, say, shortDay, t, talk, team, tell, time, titled, view } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu, { type Item } from "@cell/app/Menu.svelte";
  import Proposal from "@cell/app/Proposal.svelte";
  import Prose from "@cell/app/Prose.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { api, hour, mayTake, moods, open as isOpen, stages, stage, total, type Company, type Deal, type Fact } from "../api";
  import Amount from "../parts/Amount.svelte";
  import Money from "../parts/Money.svelte";
  import Around from "../parts/Around.svelte";
  import CompanySheet from "../parts/CompanySheet.svelte";
  import DealSheet from "../parts/DealSheet.svelte";
  import HandOver from "../parts/HandOver.svelte";
  import MeetingSheet from "../parts/MeetingSheet.svelte";
  import Moments from "../parts/Moments.svelte";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import NoStep from "../parts/NoStep.svelte";
  import PersonSheet from "../parts/PersonSheet.svelte";
  import Phone from "../parts/Phone.svelte";
  import Promise from "../parts/Promise.svelte";
  import PromiseSheet from "../parts/PromiseSheet.svelte";
  import Source from "../parts/Source.svelte";
  import Weeks from "../parts/Weeks.svelte";
  import { way } from "../way";

  let { id }: { id: number } = $props();
  const all = data(() => api.getCompany({ id }), ["company", "person", "address", "deal", "moment", "fact", "promise", "x_read", "proposal", "x_looked"]);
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
    tell(site === "closed" ? t("Ihre Webseite möchte nicht, dass Programme sie lesen. Ich lasse sie in Ruhe.", "Their website does not want programs to read it, so I leave it alone.") : site === "none" ? (c?.website || c?.domain ? t("Ihre Webseite konnte ich nicht lesen. Stimmt die Adresse noch?", "I could not read their website. Is the address still right?") : t("Eine Webseite von ihnen, der ich trauen kann, habe ich nicht gefunden.", "I did not find a website that is surely theirs.")) : t("Nachgelesen. Was noch fehlte und dort steht, ist jetzt da.", "I had a look and filled in what was missing."));
  });
  titled(() => c?.name);
  let moment = $derived(Number(at.query.get("m") ?? 0)), person = $derived(Number(at.query.get("p") ?? 0)), addPerson = $state(false), addPromise = $state(false), addMeeting = $state(false), change = $state(false), deal = $state.raw<Deal>(), newDeal = $state(false), fact = $state.raw<Fact>(), merge = $state(false), forget = $state(false);
  const doing = new Doing();
  // Who looks after them; where one person runs it all, nothing of it shows.
  let hand = $state(false);
  $effect(() => void team().catch(() => {}));
  const many = $derived((here.team?.length ?? 0) > 1), owner = $derived(here.team?.find((x) => x.sub === c?.owner)?.name ?? "");
  // The names of the team come a moment later: their line stands from the start.
  const coming = $derived(!!here.me?.team && !here.team);
  const lead = $derived(c?.phone && !v?.people.some((p) => p.call === c.phone) ? c.phone : "");
  /** Who a mail goes to when nobody says so: the one they last spoke to. Nobody where the law says no. */
  const writeTo = $derived(v?.contact.ways.find((w) => w.kind === "mail")?.may === "no" ? undefined : v?.people.find((p) => !p.left && p.mails.length)?.name);
  const span = (n: number) => (n >= 60 ? t(`${Math.round(n / 30)} Monate`, `${Math.round(n / 30)} months`) : n >= 11 ? t(`${Math.round(n / 7)} Wochen`, `${Math.round(n / 7)} weeks`) : t(`${n} Tage`, `${n} days`));
  const open = (m: number) => void (moment = m);
  $effect(() => {
    talk.ref = `company/${id}`;
    return () => void (talk.ref = "");
  });
  // I told it by the name and was wrong.
  const is = (sole: boolean) => doing.do(async () => (await api.updateCompany({ id, sole }), tell(sole ? t(`${c?.name} ist jetzt ein Mensch. Wer Menschen zum ersten Mal anspricht, braucht ihre Einwilligung, darauf achte ich.`, `${c?.name} is a person now. Approaching people for the first time needs their consent, I watch that.`) : t(`${c?.name} ist jetzt eine Firma.`, `${c?.name} is a company now.`), { undo: true })));
  const items = $derived<Item[]>([
    { label: t("Auf ihrer Webseite nachsehen", "Read their website"), press: () => doing.do(async () => (await api.fillCompany({ id }), (looks = true), void all.again())) },
    { label: t("Mit einer anderen Firma zusammenlegen", "Merge with another company"), press: () => (merge = true) },
    c?.sole
      ? { label: t("Das ist eine Firma, kein einzelner Mensch", "This is a company, not a single person"), press: () => is(false) }
      : { label: t("Das ist ein Mensch, keine Firma", "This is a person, not a company"), press: () => is(true) },
    "-",
    { label: t("Gehört nicht ins CRM", "Does not belong in the CRM"), press: () => doing.do(async () => (await api.leaveOut({ companyId: id }), tell(t(`${c?.name} ist draußen. Neue Mails von dort lasse ich weg.`, `${c?.name} is out. I will ignore new mail from them.`), { undo: true }), go("/companies"))) },
    ...(mayTake(c?.owner) ? [{ label: t("Für immer löschen", "Delete for good"), bad: true, press: () => (forget = true) }] : []),
  ]);
  const promises = $derived(v?.promises.filter((p) => p.state === "open") ?? []);
  const kept = $derived(v?.promises.filter((p) => p.state === "kept").length ?? 0);
  // The person's facts go by their name; what counts for the company stands first.
  const setFact = (f: Fact, value: string) =>
    doing.do(async () => {
      await api.setFact({ id: f.id, value });
      fact = undefined;
      tell(value ? t("Gespeichert.", "Saved.") : t("Weg.", "Deleted."), { undo: true });
    });
  let factText = $state("");
  // Two that are one.
  let q = $state("");
  const others = data(() => (merge ? api.findCompanies({ text: q.trim() || undefined, limit: 8 }) : globalThis.Promise.resolve({ companies: [] as Company[], total: 0 })), []);
  const join = (other: Company) => doing.do(async () => (await api.mergeCompanies({ id, other: other.id }), (merge = false), tell(t(`${other.name} gehört jetzt hierher.`, `${other.name} is part of this now.`), { undo: true })));
  const line = $derived(c ? [c.industry, c.size && t(`${c.size} Leute`, `${c.size} people`)].filter(Boolean).join(", ") : "");
  const address = $derived(c?.street ? [c.street, [c.zip, c.city].filter(Boolean).join(" ")].filter(Boolean).join(", ") : (c?.city ?? ""));
</script>

{#snippet track(d: Deal)}
  {@const i = stages.findIndex((s) => s.id === d.stage)}
  <button class="deal" onclick={() => (deal = d)}>
    <span class="dt"><b>{d.title}</b><Amount amount={d.amount} per={d.per} /></span>
    <span class="tr" class:lost={d.stage === "lost"} aria-hidden="true">{#each stages.slice(0, 5) as s, k (s.id)}<i class:on={d.stage !== "lost" && k <= i} style:--at="{k * 25}%"></i>{/each}</span>
    <span class="dt"><small>{say(stage(d.stage)!.name)}{#if d.stageAt}{" "}{t("seit", "since")} {day(d.stageAt)}{/if}</small>{#if d.closeOn && isOpen(d)}<small>{t("Entscheidung", "Decision")} {day(d.closeOn)}</small>{:else if d.runsUntil}<small>{d.runs ? (d.renews ? t(`Verlängert sich nach dem ${shortDay(d.runsUntil)}`, `Renews after ${shortDay(d.runsUntil)}`) : t(`Läuft bis ${day(d.runsUntil)}`, `Runs until ${day(d.runsUntil)}`)) : t(`War Kunde bis ${day(d.runsUntil)}`, `Was a customer until ${day(d.runsUntil)}`)}</small>{/if}</span>
    {#if d.runs && d.noticeBy && daysTo(d.noticeBy) >= 0}<span class="t2 small">{t(`Kündigen kann man bis ${day(d.noticeBy)}.`, `Notice can be given until ${day(d.noticeBy)}.`)}</span>{/if}
    {#if d.leftWhy}<span class="t2 small">{d.leftWhy}</span>{/if}
    {#if d.why}<span class="t2 small">{d.why}</span>{/if}
  </button>
{/snippet}

{#snippet plus(label: string, press: () => void)}<button class="b round sm end" aria-label={label} title={label} onclick={press}><Icon name="plus" size={14} /></button>{/snippet}

<div class="page">
  {#if all.fault && !v}<Fault fault={all.fault} again={all.again}><a class="b" class:p={all.fault.code === "gone"} href="/companies">{t("Zu allen Firmen", "To all companies")}</a></Fault>
  {:else if !v || !c}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="420px"></div>
  {:else}
    <header class="head">
      <div class="id">
        <Avatar name={c.name} company={!c.sole} size={56} web={c.domain || c.website} />
        <div>
          <h1 class="headline long">{c.name}</h1>
          <p class="t2">{line}{#if address}{#if line},{" "}{/if}<a class="lk way" href={way(address)} target="_blank" rel="noreferrer" title={t("Auf der Karte", "On the map")}>{address}</a>{/if}{#if c.website}{#if line || address}{" "}<span class="mute">|</span>{" "}{/if}<a class="lk" href={/^https?:/.test(c.website) ? c.website : `https://${c.website}`} target="_blank" rel="noreferrer">{c.domain || c.website.replace(/^https?:\/\//, "")}</a>{/if}</p><p class="small by"><button class="lk" onclick={() => (change = true)}>{t("Daten ändern", "Change the details")}</button>{#if coming}<span class="lk" aria-hidden="true">&nbsp;</span>{:else if many}<button class="lk" onclick={() => (hand = true)}>{!owner ? t("Noch kümmert sich niemand", "Nobody looks after them yet") : c.owner === here.me?.person.sub ? t("Du kümmerst dich", "You look after them") : t(`${owner} kümmert sich`, `${owner} looks after them`)}</button>{/if}{#if v.site?.from.length}<button class="lk" onclick={() => (change = true)}>{t("Von ihrer Webseite ergänzt", "Filled in from their website")}</button>{/if}</p>
        </div>
        <span class="do">
          <button class="b" onclick={() => talk.begin({ ref: `company/${id}`, label: c.name, ask: t("Was gab es?", "What happened?") })}><Icon name="write" size={14} />{t("Etwas erzählen", "Tell me something")}</button>
          {#if writeTo && here.me?.model}<button class="b" onclick={() => talk.begin({ ref: `company/${id}`, label: c.name, ask: t("Was soll drinstehen?", "What should it say?") }, t(`Schreib ${writeTo}: `, `Write to ${writeTo}: `))}><Icon name="mail" size={14} />{t("Mail schreiben", "Write an email")}</button>{/if}
          {#if lead}<Phone class="b" phone={lead} companyId={id} company={c.name} label={t(`${c.name} anrufen`, `Call ${c.name}`)}><Icon name="phone" size={14} />{t("Anrufen", "Call")}</Phone>{/if}
          <Menu label={t("Mehr", "More")} {items}><Icon name="dots" size={16} /></Menu>
        </span>
      </div>
      {#if c.standing}
        <div class="standing"><Mascot mood={v.reading ? "think" : c.mood === "upset" ? "worry" : c.mood === "good" ? "happy" : "neutral"} size={32} ring /><div class="lead ink"><Prose text={c.standing} /></div></div>
      {:else if site === "looking"}<div class="standing"><Mascot mood="think" size={32} ring /><p class="lead">{t("Ich lese gerade auf ihrer Webseite nach, wer sie sind.", "I am reading their website to see who they are.")}</p></div>
      {:else if c.about && !v.reading}<div class="standing"><Mascot mood="neutral" size={32} ring /><div class="lead ink"><p>{c.about}</p></div></div>
      {:else if v.reading}<div class="standing"><Mascot mood="think" size={32} ring /><p class="lead">{t("Ich lese gerade, was ihr miteinander geschrieben habt.", "I am reading what you wrote to each other.")}</p></div>{/if}
      {#if c.mood && c.mood !== "fine"}<p class="mood small"><span class="tag">{say(moods[c.mood]!)}</span>{#if c.moodWhy}<span class="mute">{c.moodWhy}</span>{/if}</p>{/if}
    </header>

    <!-- Side by side on a desk. On a phone it is one row in the order of the way there: classes n1 to n9. -->
    <div class="cols">
      <div class="stack">
        {#each v.steps as p (p.id)}<section class="card ready"><Proposal {p} again={all.again} /></section>
        {:else}
          <div class="n3"><NoStep {v} says={!!around.value?.says.length} fill={() => (v.people.length === 1 ? (person = v.people[0]!.id) : (change = true))} moment={open} /></div>
        {/each}
        <section class="card n7">
          <h2 class="ct"><Icon name="chat" />{t("Kontakt im letzten halben Jahr", "Contact in the last half year")}</h2>
          <Weeks weeks={v.weeks} />
          {#if v.rhythm.every}<p class="beat small" class:mute={!v.rhythm.quiet}>{t(`Meist sprecht ihr alle ${span(v.rhythm.every)}`, `You usually talk every ${span(v.rhythm.every)}`)}{v.rhythm.quiet ? t(`, jetzt sind es ${span(v.rhythm.since)}.`, `, now it has been ${span(v.rhythm.since)}.`) : "."}</p>{/if}
        </section>
        <section class="card n8">
          <h2 class="ct"><Icon name="past" />{t("Was war", "What happened")}</h2>
          {#if v.moments.length}<Moments moments={v.moments} more={v.more} company={id} {open} />
          {:else}<p class="mute">{t("Noch hattet ihr keinen Kontakt.", "You have not been in contact yet.")}</p>{/if}
        </section>
      </div>
      <div class="stack">
        <div class="n2 more">{#key id}<Around v={around.value} of={id} read={!!around.value || !!around.fault} />{/key}{#if here.me?.tools && around.fault?.code === "away"}<p class="mute small">{t("Was eure anderen Apps über sie wissen, sehe ich erst wieder mit Netz.", "What your other apps know about them I can only see with a connection.")}</p>{/if}</div>
        <section class="card {!v.ahead.length ? "n4" : daysTo(v.ahead[0]!.at) <= 0 ? "n0" : "n1"}">
          <h2 class="ct"><Icon name="calendar" />{v.ahead.length ? t("Kommt noch", "Coming up") : t("Termine", "Meetings")}{@render plus(t("Termin eintragen", "Add a meeting"), () => (addMeeting = true))}</h2>
          {#if v.ahead.length}<div class="rows">{#each v.ahead as m (m.id)}<button class="row" onclick={() => open(m.id)}><span class="mid"><b>{m.title}</b><small>{day(m.at)}, {hour(m)}{#if m.place}, {m.place}{/if}</small></span></button>{/each}</div>{/if}
        </section>
        <section class="card n5"><h2 class="ct"><Icon name="card" />{v.deals.length === 1 ? t("Geschäft", "Deal") : t("Geschäfte", "Deals")}{@render plus(t("Geschäft eintragen", "Add a deal"), () => (newDeal = true))}</h2>{#if v.deals.length}<div class="deals">{#each v.deals as d (d.id)}{@render track(d)}{/each}</div>{/if}{#if v.deals.filter((d) => d.runs).length > 1}<p class="t2 small all">{t("Zusammen zahlen sie", "Together they pay")}{" "}<Money {...total(v.deals.filter((d) => d.runs))} exact />.</p>{/if}</section>
        <section class="card n4">
          <h2 class="ct"><Icon name="check" />{t("Versprochen", "Promised")}{#if kept}<span class="mute">{t(`${kept} gehalten`, `${kept} kept`)}</span>{/if}{@render plus(t("Zusage eintragen", "Add a promise"), () => (addPromise = true))}</h2>
          {#each [[true, t("Von uns", "By us")], [false, t("Von ihnen", "By them")]] as const as [ours, l] (l)}
            {@const list = promises.filter((p) => p.ours === ours)}
            {#if list.length}<h3>{l}</h3><div class="rows">{#each list as p (p.id)}<Promise {p} {open} />{/each}</div>{/if}
          {/each}
        </section>
        <section class="card n1">
          <h2 class="ct"><Icon name="team" />{t("Menschen", "People")}{@render plus(t("Menschen eintragen", "Add a person"), () => (addPerson = true))}</h2>
          <div class="rows">
            {#each v.people as p (p.id)}<div class="man" class:left={p.left}><button class="row" onclick={() => (person = p.id)}><Avatar name={p.name} size={36} /><span class="mid"><b class="cut">{p.name}</b><small class="cut">{#if p.left}{t("arbeitet nicht mehr dort", "no longer works there")}{:else}{p.role || p.mails[0] || ""}{/if}{#if p.objectedAt}{t(", möchte nicht angesprochen werden", ", does not want to be approached")}{/if}</small></span>{#if p.lastAt}<small>{ago(p.lastAt)}</small>{/if}</button>{#if p.call && !p.left}<Phone class="b round" phone={p.call} companyId={id} company={c.name} who={p.name} label={t(`${p.name} anrufen`, `Call ${p.name}`)}><Icon name="phone" size={16} /></Phone>{/if}</div>
            {:else}<p class="mute pad">{t("Noch niemand.", "Nobody yet.")}</p>{/each}
          </div>
        </section>
        {#if v.facts.length}
          <section class="card n6">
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
        <section class="card n9">
          <h2 class="ct"><Icon name="shield" />{t("So dürft ihr sie ansprechen", "How you may approach them")}</h2>
          {#if v.contact.ways.every((w) => w.may === "yes" && w.why === v.contact.ways[0]!.why)}<p class="t2">{t("Mail, Anruf und Brief sind in Ordnung.", "Emails, calls and letters are fine.")} {v.contact.ways[0]?.why}</p>
          {:else}<ul class="ways">
            {#each v.contact.ways as w (w.kind)}<li class={w.may}><Icon name={w.may === "yes" ? "check" : w.may === "no" ? "x" : "info"} size={14} /><span><b>{w.kind === "mail" ? t("Mail", "Email") : w.kind === "call" ? t("Anruf", "Call") : t("Brief", "Letter")}</b>{" "}<span class="t2">{w.why}</span></span></li>{/each}
          </ul>{/if}
          {#if v.contact.note}<p class="mute small">{v.contact.note}</p>{/if}
        </section>
      </div>
    </div>
  {/if}
</div>

{#if moment}<MomentSheet id={moment} onclose={() => (at.query.has("m") ? void go(`/companies/${id}`, true) : (moment = 0))} />{/if}
{#if person || addPerson}<PersonSheet id={person} name={v?.people.find((p) => p.id === person)?.name} company={id} onclose={() => ((addPerson = false), at.query.has("p") ? void go(`/companies/${id}`, true) : (person = 0))} />{/if}
{#if addMeeting && v && c}<MeetingSheet company={c} people={v.people} onclose={() => (addMeeting = false)} />{/if}
{#if addPromise}<PromiseSheet company={id} onclose={() => (addPromise = false)} />{/if}
{#if change && c}<CompanySheet company={c} site={v?.site} onclose={() => (change = false)} />{/if}
{#if deal || newDeal}<DealSheet {deal} company={id} onclose={() => ((deal = undefined), (newDeal = false))} />{/if}
{#if fact}
  <Sheet title={fact.key} onclose={() => (fact = undefined)}>
    <form id="fact" onsubmit={(e) => (e.preventDefault(), setFact(fact!, factText))}>
      <label class="field"><span>{t("Was stimmt?", "What is right?")}</span><textarea bind:value={factText}></textarea></label>
      {#if fact.quote}<blockquote>„{fact.quote}“{#if fact.fileId}<Source of={fact.file} quote={fact.file} press={() => view({ id: fact!.fileId!, name: fact!.file ?? "" })} />{:else if fact.momentId}<Source press={() => ((moment = fact!.momentId!), (fact = undefined))} />{:else if fact.url}<Source href={fact.url} of={t("ihre Webseite", "their website")} />{/if}</blockquote>
      {:else}<p class="mute small">{t("Das hat jemand von euch eingetragen.", "One of you added this.")}</p>{/if}
    </form>
    {#snippet foot()}<button class="b p l" form="fact" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" onclick={() => setFact(fact!, "")}>{t("Stimmt nicht, weg damit", "Not true, remove it")}</button>{/snippet}
  </Sheet>
{/if}
{#if hand && c}<HandOver company={c} onclose={() => (hand = false)} />{/if}
{#if merge}
  <Sheet title={t("Wer gehört noch dazu?", "Who else belongs to them?")} onclose={() => (merge = false)}>
    <div class="m">
      <!-- svelte-ignore a11y_autofocus -->
      <input class="in" autofocus bind:value={q} placeholder={t("Name der anderen Firma", "Name of the other company")} aria-label={t("Name der anderen Firma", "Name of the other company")} />
      <div class="rows">{#each (others.value?.companies ?? []).filter((x) => x.id !== id) as x (x.id)}<button class="row" disabled={doing.now} onclick={() => join(x)}><Avatar name={x.name} company size={32} web={x.domain || x.website} /><span class="mid"><b>{x.name}</b><small>{x.domain || x.city || ""}</small></span></button>{/each}</div>
      <p class="mute small">{t(`Alles von dort kommt zu ${c?.name}. Das lässt sich zurücknehmen.`, `Everything from there moves to ${c?.name}. You can undo that.`)}</p>
    </div>
  </Sheet>
{/if}
{#if forget}
  <Sheet title={t(`${c?.name} für immer löschen?`, `Delete ${c?.name} for good?`)} onclose={() => (forget = false)}>
    <p class="t2">{t("Die Firma, ihre Menschen und alles, was hier dazu steht, verschwinden für immer. Eure Mails im Postfach bleiben.", "The company, its people and everything here about them disappear for good. Your mail in the mailbox stays.")}</p>
    {#snippet foot()}<button class="b p l" disabled={doing.now} onclick={() => doing.do(async () => (await api.forgetCompany({ id }), go("/companies"), tell(t("Gelöscht.", "Deleted."))))}>{t("Für immer löschen", "Delete for good")}</button><button class="b l" onclick={() => (forget = false)}>{t("Nichts löschen", "Delete nothing")}</button>{/snippet}
  </Sheet>
{/if}

<style>
  .id {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 16px;
  }
  .id > div {
    flex: 1 1 320px;
    min-width: 0;
  }
  h1 {
    margin-bottom: 4px;
  }
  .way {
    color: inherit;
    text-decoration: underline;
    text-decoration-color: var(--hl3);
    text-underline-offset: 3px;
  }
  .more {
    display: contents;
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
  .card > h2:only-child {
    margin-bottom: 0;
  }
  /* On a phone all of them stand in one row. */
  @media (max-width: 45em) {
    .do {
      gap: 6px;
    }
    .do > :global(.b:not(.round)) {
      padding-inline: 10px;
    }
    .do > :global(.b:not(.round) svg) {
      display: none;
    }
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
  .all {
    margin-top: 12px;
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
  .m {
    display: grid;
    gap: 12px;
  }
  @container sheet (max-width: 900px) {
    .cols {
      display: flex;
      flex-direction: column;
      align-items: stretch;
      reading-flow: flex-visual;
    }
    .stack {
      display: contents;
    }
    .more {
      display: grid;
      gap: var(--s3);
    }
    .more:empty {
      display: none;
    }
    /* What is to do stays first, unless they meet today. */
    .n0 {
      order: -1;
    }
    .n1 {
      order: 1;
    }
    .n2 {
      order: 2;
    }
    .n3 {
      order: 3;
    }
    .n4 {
      order: 4;
    }
    .n5 {
      order: 5;
    }
    .n6 {
      order: 6;
    }
    .n7 {
      order: 7;
    }
    .n8 {
      order: 8;
    }
    .n9 {
      order: 9;
    }
  }
  @media (max-width: 45em) {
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
