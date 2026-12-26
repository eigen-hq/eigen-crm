<script lang="ts">
  // Everyone we do business with. Whoever comes here mostly looks for somebody, so that comes first: a
  // name, a place, a number, or a sentence, which becomes conditions one can take off again. The list, a
  // message to them and the table are always the same ones. Counted by the server, so it is the same with
  // ten and with ten thousand of them.
  import { ago, at, data, go, here, num, say, t } from "@cell/app";
  import { untrack } from "svelte";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, Num, some, standing, type Company, type Person } from "../api";
  import Amount from "../parts/Amount.svelte";
  import LeftOut from "../parts/LeftOut.svelte";
  import Narrow from "../parts/Narrow.svelte";
  import Near from "../parts/Near.svelte";
  import NewCustomer from "../parts/NewCustomer.svelte";
  import Team from "../parts/Team.svelte";
  import TableSheet from "../parts/TableSheet.svelte";
  import type { Part } from "../parts/WriteMany.svelte";
  import WriteManySheet from "../parts/WriteManySheet.svelte";
  import { fromQuery, narrow, toQuery, without, type Which } from "../which";

  // What was picked and taken off, and what stands in the field. They are in the address too: whoever
  // opens a company and comes back finds the same ones.
  // A phone system opens /companies?phone=<number> when somebody calls. A plus in an address reads as a blank.
  let rings = at.query.get("phone")?.replace(/^ (?=\d)/, "+") ?? "";
  let f = $state.raw<Which>({ ...fromQuery(at.query), text: undefined }), q = $state(rings || (at.query.get("text") ?? ""));
  let add = $state<string>(), out = $state(false), left = $state(false), more = $state(false), most = $state(60);
  const word = $derived(q.trim());
  const part = $derived<Which>({ ...f, text: word || undefined });
  const all = data(async () => ({ of: part, ...(await api.findCompanies({ ...part, limit: most })) }), ["company", "moment", "deal", "person", "fact"]);
  const list = $derived(all.value?.companies ?? []), total = $derived(all.value?.total ?? 0);
  /** Which ones they are: a sentence is what the server read from it. */
  const now = $derived<Which>((all.value?.of === part && all.value.which) || part);
  const set = (w: Which) => ((f = { ...w, text: undefined }), (q = w.text ?? ""));
  const asked = $derived(narrow(part));

  const c = data(() => api.getCircle(), ["company", "moment", "deal"]);
  const team = data(() => api.getTeam(), ["company", "handover", "proposal"]);
  const boxes = data(() => api.listMailboxes(), ["mailbox"]);
  const outside = data(() => api.listLeftOut(), ["company", "judged"]);
  const v = $derived(c.value), heard = $derived(v ? v.total - v.never : 0);
  /** Nobody looks after anybody yet: then there is no question whose they are. */
  const faces = $derived((team.value?.people.length ?? 0) > 1 && !!team.value?.people.some((m) => m.customers || m.away));
  const whose = $derived(now.owner === "me" ? here.me?.person.sub ?? "" : now.owner ?? "");
  const face = $derived(faces && (whose === "nobody" ? !!team.value?.nobodys : !!team.value?.people.some((m) => m.sub === whose && (m.customers || m.away))));
  // What another part of the page shows already is not said twice.
  const chips = $derived((all.value?.conditions ?? []).filter((x) => !(x.field === "text" && !all.value?.which) && !(x.field === "owner" && face) && !(x.field === "only" && now.only !== "never")));

  // Somebody by their name or number: who it was matters as much as where they work.
  const called = $derived(/^[+\d(][\d\s()/.–-]{4,}$/.test(word));
  const who = data(async () => (word.length > 1 ? await api.findPeople({ text: word }) : { people: [] as Person[], near: false }), ["person"]);
  const people = $derived(word && !all.value?.which && !who.value?.near ? (who.value?.people ?? []).slice(0, called ? 5 : 3) : []);

  // Whoever calls is there at once, when it can only be one of them.
  $effect(() => {
    if (!rings || !who.value || all.value?.of !== part) return;
    rings = "";
    const at = new Set([...people.map((p) => p.companyId), ...list.map((x) => x.id)]);
    if (at.size === 1 && !who.value.near && !all.value.near) void go(`/companies/${[...at][0]}${people.length === 1 ? `?p=${people[0]!.id}` : ""}`, true);
  });
  $effect(() => {
    void part;
    untrack(() => (most = 60));
  });
  $effect(() => {
    const to = `/companies${toQuery(part)}`;
    const soon = setTimeout(() => to !== location.pathname + location.search && location.pathname === "/companies" && void go(to, true), 300);
    return () => clearTimeout(soon);
  });
  /** The field lies over the list only once that runs under it. */
  let over = $state(false);
  function top(node: HTMLElement) {
    const o = new IntersectionObserver((e) => (over = !e[0]!.isIntersecting && e[0]!.boundingClientRect.top < 0));
    o.observe(node);
    return { destroy: () => o.disconnect() };
  }
  /** The next ones come when one gets there. */
  function end(node: HTMLElement) {
    const o = new IntersectionObserver((e) => e[0]!.isIntersecting && list.length < total && (most = Math.max(most, list.length * 2)), { rootMargin: "600px" });
    o.observe(node);
    return { destroy: () => o.disconnect() };
  }
  // A sentence no rule can read is read by the model, once somebody asks for it.
  let reading = $state(false), lost = $state("");
  const sentence = $derived(!!here.me?.model && word.split(/\s+/).length > 2);
  async function read() {
    reading = true;
    try {
      const u = await api.understandSearch({ text: word });
      u.conditions.length ? set({ ...f, ...u.which }) : (lost = word);
    } catch {
      lost = word;
    } finally {
      reading = false;
    }
  }
  function enter() {
    if (all.value?.of !== part) return;
    if (all.value.which) return set(all.value.which);
    if (people.length === 1) return void go(`/companies/${people[0]!.companyId}?p=${people[0]!.id}`);
    if (list[0]) return void go(`/companies/${list[0].id}`);
    if (sentence && lost !== word && !all.value.said?.length) void read();
  }
  const nobody = $derived(
    called ? t("Diese Nummer kenne ich nicht.", "I do not know this number.")
    : all.value?.like?.length ? t(`„${word}“ kenne ich nicht. Am nächsten kommen:`, `I do not know “${word}”. These come closest:`)
    : word && !all.value?.which ? t(`Zu „${word}“ habe ich niemanden.`, `I found nobody for “${word}”.`)
    : t("Darauf passt gerade niemand.", "Nobody fits that right now."),
  );
  // One message to those one is looking at.
  let write = $state.raw<{ title: string; part: Part }>();
  const writeTo = (n: number, part: Part) => (write = { title: t(`An ${some(n, "Firma", "Firmen")} schreiben`, `Write to ${some(n, "company", "companies")}`), part });
  const quiet = $derived(v ? (v.quiet < 13 ? Num(v.quiet) : num(v.quiet)) : "");
  const leftOut = $derived((outside.value?.n ?? 0) + (outside.value?.hidden ?? 0));
</script>

{#snippet firm(x: Company)}
  <a class="row" href="/companies/{x.id}">
    <Avatar name={x.name} company={!x.sole} size={36} web={x.domain || x.website} />
    <span class="mid"><b class="cut">{x.name}</b><small class="cut">{x.hit || x.standing || x.about || [x.industry, x.city].filter(Boolean).join(", ")}</small></span>
    <span class="r">{#if x.stage}<span class="tag">{x.left ? t("War Kunde", "Was a customer") : say(standing(x.stage))}{#if x.beside}{" + "}{say(standing(x.beside))}{/if}</span>{/if}</span>
    <span class="r am"><Amount amount={x.amount} per={x.per} /></span>
    <small class="r ago">{x.lastAt ? ago(x.lastAt) : ""}</small>
  </a>
{/snippet}
{#snippet outsiders()}
  {#if leftOut}<p class="mute outs">{t(`In euren Mails habe ich ${some(leftOut, "Absender", "Absender")} nicht für Kunden gehalten.`, `In your mail I did not take ${some(leftOut, "sender", "senders")} for customers.`)} <button class="lk" onclick={() => (left = true)}>{t("Nachsehen", "Have a look")}</button></p>{/if}
{/snippet}

<div class="page">
  {#if c.fault && !v}<Fault fault={c.fault} again={c.again} />
  {:else if !v}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="420px"></div>
  {:else if !v.total}
    <section class="card"><Empty mood="hello" title={t("Noch kennt das CRM niemanden.", "There is nobody here yet.")} text={t("Verbinde ein Postfach, dann trage ich alle Firmen und Menschen von selbst ein. Oder gib mir eure Kundenliste, wie sie ist.", "Connect a mailbox and I will add all companies and people by myself. Or give me your customer list as it is.")}><a class="b p" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a><a class="b" href="/list">{t("Liste hereinholen", "Bring in a list")}</a><button class="b" onclick={() => (add = "")}>{t("Selbst eintragen", "Add one myself")}</button></Empty></section>
    {@render outsiders()}
  {:else}
    <header class="head">
      <h1 class="headline">
        {#if v.quietest}{t(`Von ${v.quietest.name} habt ihr länger nichts gehört.`, `You have not heard from ${v.quietest.name} in a while.`)}
        {:else if v.quiet}{t(`Bei ${v.quiet < 13 ? quiet.toLowerCase() : quiet} ist es still geworden.`, `${quiet} have gone quiet.`)}
        {:else if !v.never}{t("Ihr seid mit allen in Kontakt.", "You are in touch with everyone.")}
        {:else if heard}{t(`Mit ${heard === 1 ? "einer Firma" : num(heard)} seid ihr gerade in Kontakt.`, `You are in touch with ${heard === 1 ? "one company" : num(heard)} right now.`)}
        {:else}{t(`${some(v.total, "Firma ist", "Firmen sind")} hier.`, `${some(v.total, "company is", "companies are")} here.`)}{/if}
      </h1>
      <p class="lead">
        {#if heard && !v.customers}{t(`${some(v.total, "Firma", "Firmen")}, noch kauft keine davon bei euch.`, `${some(v.total, "company", "companies")}, none of them buys from you yet.`)}
        {:else if heard}{t(`${some(v.total, "Firma", "Firmen")}, ${v.customers === 1 ? "eine davon kauft" : `${num(v.customers)} davon kaufen`} bei euch.`, `${some(v.total, "company", "companies")}, ${v.customers === 1 ? "one of them buys" : `${num(v.customers)} of them buy`} from you.`)}
        {:else if v.customers}{v.customers === v.total ? t("Sie kaufen bei euch.", "They buy from you.") : t(`${v.customers === 1 ? "Eine davon kauft" : `${num(v.customers)} davon kaufen`} bei euch.`, `${v.customers === 1 ? "One of them buys" : `${num(v.customers)} of them buy`} from you.`)}{/if}
        {#if v.never && (!heard || v.never > 9)}{heard ? t(`Von ${num(v.never)} weiß ich nicht, wann ihr zuletzt gesprochen habt.`, `I do not know when you last spoke to ${num(v.never)} of them.`) : t("Wann ihr zuletzt gesprochen habt, lese ich aus euren Mails.", "I can tell when you last spoke from your mail.")}{#if !heard && boxes.value && !boxes.value.mailboxes.length}{" "}<a class="lk" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a>{/if}{/if}
        {#if v.quiet > 1}<button class="lk" onclick={() => writeTo(v.quiet, { only: "quiet" })}>{t(`An die ${v.quiet < 13 ? quiet.toLowerCase() : quiet} Stillen schreiben`, `Write to the ${num(v.quiet)} quiet ones`)}</button>{/if}
      </p>
    </header>

    <i class="top" use:top></i>
    <search class="bar" class:over>
      <label class="find"><Icon name="search" size={18} /><input type="search" bind:value={q} placeholder={t("Name, Ort, Nummer, oder: Kunden in Hamburg ab 1.000 € im Monat", "Name, place, number, or: customers in Hamburg above €1,000 a month")} aria-label={t("Firma, Mensch, Ort oder Telefonnummer finden", "Find a company, person, place or phone number")} onkeydown={(e) => e.key === "Enter" && !e.isComposing && enter()} /></label>
      {#if v.total > 7}<button class="b l round" class:p={more} aria-expanded={more} aria-label={t("Eingrenzen", "Narrow down")} title={t("Eingrenzen", "Narrow down")} onclick={() => (more = !more)}><Icon name="sliders" size={16} /></button>{/if}
      <Menu class="b l round" label={t("Dazu", "Add")} items={[{ label: t("Neuer Kunde", "New customer"), press: () => (add = "") }, { label: t("Liste hereinholen", "Bring in a list"), hint: t("Excel, Kontakte, Exporte", "Excel, contacts, exports"), press: () => void go("/list") }, { label: t("Visitenkarte oder Signatur", "Business card or signature"), hint: t("Ein Foto oder der Text", "A photo or the text"), press: () => void go("/list") }]}><Icon name="plus" size={16} /></Menu>
    </search>
    <div class="ways">
      <div class="seg" role="radiogroup" aria-label={t("Wen zeigen?", "Show which ones?")}>
        {#each [[undefined, t("Alle", "All")], ["customers", t("Kunden", "Customers")], ["open", t("Offen", "Open")], ["quiet", t("Still", "Quiet")]] as const as [k, l] (l)}<button role="radio" aria-checked={now.only === k} onclick={() => set({ ...now, only: k })}>{l}</button>{/each}
      </div>
      {#if faces}<Team team={team.value!} picked={whose} pick={(sub) => set({ ...now, owner: sub || undefined })} />{/if}
    </div>
    {#if more}<Narrow which={now} {set} />{/if}
    {#if chips.length}
      <ul class="chips" aria-label={t("Was gerade gilt", "What counts right now")}>
        {#each chips as x (x.field)}<li class="tag">{x.says}<button aria-label={t(`Weglassen: ${x.says}`, `Take off: ${x.says}`)} onclick={() => set(without(now, x.field))}><Icon name="x" size={10} /></button></li>{/each}
        {#if chips.length > 1}<li><button class="lk" onclick={() => set({})}>{t("Alle weglassen", "Take all off")}</button></li>{/if}
      </ul>
    {/if}

    {#if heard > 4 && !asked}<section class="card"><h2 class="ct"><Icon name="team" />{t("Wie nah sie gerade sind", "How close they are right now")}</h2><Near of={v.rings} /></section>{/if}

    {#if people.length}
      <section class="card">
        <h2 class="ct"><Icon name="user" />{t("Menschen", "People")}</h2>
        <div class="rows">{#each people as p (p.id)}<a class="row" href="/companies/{p.companyId}?p={p.id}"><Avatar name={p.name} size={36} /><span class="mid"><b class="cut">{p.name}</b><small class="cut">{[p.role, p.company].filter(Boolean).join(", ")}{#if p.left}{t(", nicht mehr dort", ", no longer there")}{/if}</small></span><small class="r">{p.mobile || p.phone || p.mails[0] || ""}</small></a>{/each}</div>
      </section>
    {/if}
    {#if !(called && people.length)}
      <section class="card" class:stale={all.value?.of !== part}>
        <div class="hd">
          <h2>{#if !all.value}&nbsp;{:else if !total}{nobody}{:else if !asked}{t(`Alle ${some(total, "Firma", "Firmen")}`, `All ${some(total, "company", "companies")}`)}{:else}{some(total, t("Firma", "company"), t("Firmen", "companies"))}{/if}</h2>
          {#if total}<span class="acts">
            {#if total > 1}<button class="b" onclick={() => writeTo(total, asked ? now : { all: true })}><Icon name="mail" size={14} />{t("Diesen schreiben", "Write to these")}</button>{/if}
            <Menu class="b" label={t("Excel: hereinholen oder mitnehmen", "Excel: bring in or export")} items={[{ label: t("Liste hereinholen", "Bring in a list"), hint: t("Excel, Kontakte, Exporte", "Excel, contacts, exports"), press: () => void go("/list") }, { label: total === 1 ? t("Diese Firma mitnehmen", "Export this company") : t(`Diese ${num(total)} Firmen mitnehmen`, `Export these ${num(total)} companies`), hint: t("Als Excel oder CSV", "As Excel or CSV"), press: () => (out = true) }]}><Icon name="files" size={14} />Excel<Icon name="caret" size={12} /></Menu>
          </span>{/if}
        </div>
        {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} small />{/if}
        {#if all.value?.near}<p class="t2 note">{t("Genau diese Nummer kenne ich nicht. Es ist aber ein Anschluss bei:", "I do not know this exact number, but it is an extension at:")}</p>{/if}
        <div class="rows">{#each list as x (x.id)}{@render firm(x)}{/each}<div use:end></div></div>
        {#if all.value && !total}
          {#if all.value.like?.length}<div class="rows">{#each all.value.like as x (x.id)}{@render firm(x)}{/each}</div>{/if}
          {#if word && !all.value.which}<div class="acts note">{#if sentence && lost !== word}<button class="b" disabled={reading} onclick={read}><Icon name="ai" size={14} />{reading ? t("Ich lese den Satz", "I am reading the sentence") : t("Als Satz lesen", "Read it as a sentence")}</button>{/if}{#if !sentence}<button class="b" onclick={() => (add = called ? "" : word)}><Icon name="plus" size={14} />{t("Neu eintragen", "Add them")}</button>{/if}{#if lost === word}<span class="t2">{t("Aus dem Satz werde ich nicht schlau. Sag es mit anderen Worten.", "I cannot make sense of the sentence. Say it in other words.")}</span>{/if}</div>{/if}
        {/if}
        {#if all.value?.unknown}<p class="mute note">{t(`Bei ${some(all.value.unknown, "weiteren Firma", "weiteren Firmen")} weiß ich nicht, wann ihr zuletzt gesprochen habt. Sie sind nicht dabei.`, `For ${some(all.value.unknown, "more company", "more companies")} I do not know when you last spoke. They are not in here.`)}</p>{/if}
      </section>
    {/if}
    {#if all.value?.said?.length && word}
      <section class="card">
        <h2 class="ct"><Icon name="chat" />{total || people.length ? t("Hier war auch davon die Rede", "It came up here too") : t("Hier war davon die Rede", "It came up here")}</h2>
        <div class="rows">{#each all.value.said as s (s.momentId)}<a class="row" href="/companies/{s.companyId}?m={s.momentId}"><Avatar name={s.company} company size={36} /><span class="mid"><b class="cut">{s.company}</b><small class="two">{s.text}</small></span><small class="r ago">{ago(s.at)}</small></a>{/each}</div>
      </section>
    {/if}
    {#if !asked}{@render outsiders()}{/if}
  {/if}
</div>
{#if add !== undefined}<NewCustomer name={add} onclose={() => (add = undefined)} />{/if}
{#if left}<LeftOut onclose={() => (left = false)} />{/if}
{#if write}<WriteManySheet {...write} onclose={() => (write = undefined)} />{/if}
{#if out}<TableSheet part={now} says={(all.value?.conditions ?? []).map((x) => x.says)} onclose={() => (out = false)} />{/if}

<style>
  .head {
    padding-bottom: var(--s3);
  }
  .bar {
    position: sticky;
    z-index: 5;
    top: 0;
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0 -8px;
    padding: 8px;
    border-radius: 0 0 var(--r-lg) var(--r-lg);
  }
  .bar.over {
    background: var(--bg-page);
    box-shadow: 0 10px 16px -14px color-mix(in oklch, #000 40%, transparent);
  }
  .top {
    height: 1px;
    margin-bottom: calc(-1px - var(--s3));
  }
  .find {
    display: flex;
    flex: 1;
    min-width: 0;
    align-items: center;
    gap: 12px;
    height: var(--h-l);
    padding: 0 18px;
    border-radius: var(--r-pill);
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--edge);
    color: var(--mute);
  }
  .find:focus-within {
    outline: 2px solid var(--focus);
  }
  .find input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: none;
    color: var(--ink);
    font-size: var(--t-lead);
    text-overflow: ellipsis;
  }
  .ways {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-start;
    gap: 10px 16px;
  }
  .ways > :global(.team) {
    flex: 1 1 320px;
    min-width: 0;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }
  .chips .tag {
    height: 30px;
    padding: 0 4px 0 12px;
    color: var(--ink);
    font-size: var(--t-sm);
  }
  .chips .tag button {
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    padding: 0;
    border: 0;
    border-radius: 50%;
    background: none;
    color: var(--mute);
  }
  .chips .tag button:hover {
    background: var(--tint2);
    color: var(--ink);
  }
  .chips .lk {
    margin-left: 6px;
    font-size: var(--t-sm);
  }
  .stale .rows {
    opacity: 0.6;
    transition: opacity var(--d2) var(--ease) 0.2s;
  }
  .hd {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 16px;
    min-height: var(--h-m);
    margin-bottom: var(--s2);
  }
  .hd h2 {
    font-size: var(--t-title);
    font-weight: 600;
    letter-spacing: var(--tr-t);
    overflow-wrap: anywhere;
  }
  .row {
    content-visibility: auto;
    contain-intrinsic-size: auto 56px;
  }
  .mid {
    display: grid;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .two {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    line-height: 1.45;
  }
  .r {
    flex: none;
    text-align: right;
  }
  .am {
    width: 150px;
  }
  .ago {
    width: 110px;
  }
  .note {
    padding: 8px 0;
  }
  .outs {
    padding: var(--s3) 0 0;
    font-size: var(--t-sm);
  }
  @container sheet (max-width: 900px) {
    .am {
      display: none;
    }
  }
  @media (max-width: 45em) {
    .ago {
      display: none;
    }
  }
</style>
