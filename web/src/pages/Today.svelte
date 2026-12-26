<script lang="ts">
  // The one page of the day: what matters most, ready to go. One step is
  // open, the others wait beside it; after a yes the next one comes.
  import { data, day, Doing, later, letters, list, money, say, t, talk, tell, time } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import type { Me } from "@cell/app";
  import Proposal from "@cell/app/Proposal.svelte";
  import { daysTo, first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import type { IconName } from "@cell/ui/icons";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { tick, untrack } from "svelte";
  import { MediaQuery } from "svelte/reactivity";
  import { bringList } from "../bring";
  import { api, dayOnly, hour, Num, some, standing, type Card, type Today } from "../api";
  import Brief from "../cards/Brief.svelte";
  import { greeting } from "../greeting";
  import First from "../parts/First.svelte";
  import ManyGoing from "../parts/ManyGoing.svelte";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import NewCustomer from "../parts/NewCustomer.svelte";
  import Promise from "../parts/Promise.svelte";
  import PutOff from "../parts/PutOff.svelte";
  import Welcome from "./Welcome.svelte";

  let { me }: { me: Me } = $props();
  const phone = new MediaQuery("(max-width: 45em)");
  let every = $state(false); // everybody's desk, not only one's own
  const today = data(() => api.getToday({ team: every || undefined }), ["proposal", "moment", "promise", "deal", "company", "mailbox", "handover", "kit_setting", "x_box"]);
  const v = $derived(today.value);
  /** The first day: nothing is here yet. A step that somebody's own assistant laid down already comes first, and once there are customers nobody is asked who they are: that would stand where "all done" belongs. What comes of the first try does not cut short what one reads there. */
  const empty = $derived(!!v && !v.cards.length && !v.reading.companies && (!v.settled || !v.boxes));
  let lingers = $state(false);
  const early = $derived(empty || (lingers && !v?.boxes));
  $effect(() => {
    if (empty) return void (lingers = true);
    const w = setTimeout(() => (lingers = false), 3500);
    return () => clearTimeout(w);
  });
  const many = data(() => api.listMany(), ["many", "many_to"]);
  let picked = $state(0), moment = $state(0), add = $state(false);
  // One that has its yes and only waits for a network is off the desk already.
  const cards = $derived((v?.cards ?? []).filter((c) => !later.settled(c.proposal.id)));
  const at = $derived(Math.max(0, cards.findIndex((c) => c.proposal.id === picked)));
  const now = $derived(cards[at]);
  /** Which of them come first, in groups one takes in at a glance. They stand in this order already; a handful needs none. */
  const groups = $derived.by(() => {
    const out: { name: string; cards: Card[] }[] = [t("Zuerst", "First"), t("Heute", "Today"), t("Wenn Zeit ist", "When there is time")].map((name) => ({ name, cards: [] }));
    // The clock comes before the rank: a meeting about to begin, one that is just over.
    const pressing = (c: Card) => c === cards[0] || c.proposal.rank > 4 || ["after", "evening"].includes(c.proposal.kind) || (c.proposal.kind === "brief" && !!c.meeting && Date.parse(c.meeting.at) - Date.now() < 100 * 60_000);
    let g = 0;
    for (const c of cards) out[(g = Math.max(g, pressing(c) ? 0 : c.proposal.rank > 3 ? 1 : 2))]!.cards.push(c);
    return cards.length > 5 ? out.filter((x) => x.cards.length) : [{ name: "", cards }];
  });
  // What a step on the desk keeps is said there, not a second time below.
  const ours = $derived.by(() => {
    const held = new Set(cards.map((c) => Number(c.proposal.input.promiseId) || (c.proposal.ref?.startsWith("promise/") ? Number(c.proposal.ref.slice(8)) : 0)));
    return (v?.ours ?? []).filter((p) => !held.has(p.id));
  });
  /** Nothing waits, and somebody is expected today: that meeting is what the page is about. */
  const next = $derived(!cards.length && v?.ahead[0]?.companyId && daysTo(v.ahead[0].at) === 0 ? v.ahead[0] : undefined);
  const ahead = $derived((v?.ahead ?? []).filter((m) => m !== next));
  /** The meeting that comes first, with the minutes until then when it begins soon. */
  const meet = $derived(cards[0] ? (cards[0].proposal.kind === "brief" ? cards[0].meeting : undefined) : next);
  const mins = $derived.by(() => {
    const n = meet && !dayOnly(meet) ? Math.round((Date.parse(meet.at) - Date.now()) / 60_000) : NaN;
    return n < 100 ? n : undefined;
  });
  // What stood open keeps its place in the row: a newer step about the same company takes it over.
  // After a yes, the one behind it comes up, or the meeting that is about to begin, once. One that
  // comes back by undo opens again.
  let place = 0, about = 0, before: number[] = [];
  const gone = new Set<number>(), led = new Set<number>();
  $effect.pre(() => {
    const ids = cards.map((c) => c.proposal.id);
    for (const id of before) if (!ids.includes(id)) gone.add(id);
    before = ids;
    const back = ids.find((id) => gone.delete(id));
    const next = back || ids.includes(picked) ? undefined : cards.find((c) => about && c.company?.id === about && c.proposal.id > picked);
    if (back) picked = back;
    else if (next) picked = next.proposal.id;
    else if (ids.includes(picked)) (place = at), (about = now?.company?.id ?? 0);
    else if (cards.length) {
      const soon = mins !== undefined && !led.has(ids[0]!);
      if (soon && picked) led.add(ids[0]!);
      picked = cards[soon ? 0 : Math.min(place, cards.length - 1)]!.proposal.id;
    }
  });

  const headline = $derived.by(() => {
    const top = cards[0];
    // The clock comes first: a meeting about to begin, one that is just over.
    if (mins !== undefined && !(every && v!.others)) return mins > 0 ? t(`In ${mins} Minuten bist du bei ${meet!.company}.`, `In ${mins} minutes you meet ${meet!.company}.`) : t(`Du bist gerade bei ${meet!.company}.`, `You are with ${meet!.company} right now.`);
    if (!top && !v?.boxes) return t("Eure Kunden sind da.", "Your customers are here.");
    if (!top && !v?.reading.companies) return t("Noch habe ich keinen Kunden gefunden.", "I have not found a customer yet.");
    if (!top) return v?.ahead.length ? t("Alles erledigt. Als Nächstes kommt ein Termin.", "All done. Your meeting is next.") : t("Alles erledigt.", "All done.");
    const p = top.proposal;
    if (every && v!.others) return t(`${Num(cards.length)} Schritte liegen im Team bereit.`, `${Num(cards.length)} steps are ready for the team.`);
    if (["after", "evening", "enquiry"].includes(p.kind)) return p.title.replace(/[^.!?]$/, "$&.");
    if (top.proposal.kind === "sendMail" && top.company?.lastDir === "them") return t(`${top.company.name} wartet auf deine Antwort.`, `${top.company.name} is waiting for your answer.`);
    return cards.length === 1 ? t("Ein Schritt liegt bereit.", "One step is ready.") : t(`${Num(cards.length)} Schritte liegen bereit.`, `${Num(cards.length)} steps are ready.`);
  });
  const did = $derived.by(() => {
    const l = v?.lately;
    if (!l) return "";
    const made = cards.filter((c) => daysTo(c.proposal.at) > -2).length;
    const parts = [
      l.mails && t(`${some(l.mails, "Mail", "Mails")} gelesen`, `read ${some(l.mails, "email", "emails")}`),
      l.promises && t(`${some(l.promises, "Zusage", "Zusagen")} notiert`, `noted ${some(l.promises, "promise", "promises")}`),
      l.kept && t(`${some(l.kept, "Zusage", "Zusagen")} abgehakt`, `ticked off ${some(l.kept, "promise", "promises")}`),
      made && t(`${some(made, "Schritt", "Schritte")} vorbereitet`, `prepared ${some(made, "step", "steps")}`),
    ].filter((x): x is string => !!x);
    return parts.length ? t(`Seit gestern habe ich ${list(parts)}.`, `Since yesterday I have ${list(parts)}.`) : "";
  });
  // What stands in the row: the company, or what the step is about when it is not about one.
  const row = (c: Card): { name: string; sub: string; icon?: IconName; web?: string } => {
    const p = c.proposal;
    if (p.kind === "report") return { name: p.title, sub: t("Dein fester Auftrag", "Your standing order"), icon: "clock" };
    if (p.kind === "double") return { name: p.title, sub: t("Zusammenlegen?", "Merge these?"), icon: "files" };
    if (["sendToMany", "manyHeld", "manyDone"].includes(p.kind)) return { name: p.title.replace(/^[^:]*: /, ""), sub: p.kind === "manyDone" ? t("Was daraus wurde", "What came of it") : p.title.split(":")[0]!, icon: "mail" };
    if (p.kind === "tomorrow") return { name: t("Morgen", "Tomorrow"), sub: p.why || p.title, icon: "calendar" };
    if (p.kind === "evening") return { name: t("Dein Tag", "Your day"), sub: p.title, icon: "calendar" };
    if (p.kind === "forecast") return { name: t("Der Monat", "The month"), sub: p.title, icon: "card" };
    if (p.kind === "closeDeals") return { name: t("Geschäfte", "Deals"), sub: p.title, icon: "card" };
    if (p.kind === "handOver") return { name: t("Euer Team", "Your team"), sub: p.title, icon: "team" };
    return { name: c.company?.name ?? p.title, web: c.company?.domain, sub: c.meeting && p.kind === "brief" ? `${time(c.meeting.at)}, ${day(c.meeting.at)}` : c.company ? p.title : p.why || p.title };
  };
  const won = $derived(v?.lately.moved.filter((d) => d.stage === "won") ?? []);
  // Ill, or simply too much: the whole day moves in one go, and comes back in one go.
  const doing = new Doing();
  let putoff = $state(false);
  const mine = $derived(cards.filter((c) => (!v?.team || c.proposal.for === me.person.sub) && !["brief", "tomorrow"].includes(c.proposal.kind)));
  const days = $derived.by(() => {
    const on = (n: number) => new Date(Date.now() + n * 86_400_000), monday = [1, 2, 3, 4, 5, 6, 7].find((n) => on(n).getDay() === 1)!;
    return [...new Set([1, monday, 7])].map((n) => ({
      label: n === 1 ? t("Alles auf morgen", "Everything to tomorrow") : n === 7 && monday !== 7 ? t("Alles um eine Woche", "Everything by a week") : t(`Alles auf ${day(on(n).toISOString())}`, `Everything to ${day(on(n).toISOString())}`),
      press: () =>
        void doing.do(async () => {
          const d = on(n), r = await api.postponeDay({ to: `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}` });
          tell(r.note, { undo: true });
          today.again();
        }),
    }));
  });
  // The list is one stop for the keyboard: j and k move in it from anywhere, the arrows while one is in it.
  let rows = $state<HTMLElement>(), card = $state<HTMLElement>();
  const keys = (e: KeyboardEvent) => {
    const el = e.target as HTMLElement, inside = !!rows?.contains(el);
    if (e.metaKey || e.ctrlKey || e.altKey || /INPUT|TEXTAREA|SELECT/.test(el.tagName) || el.closest('[role="dialog"], [role="menu"]') || !cards.length) return;
    if (!inside && !letters.on) return;
    if (inside && e.key === "Enter") return e.preventDefault(), card?.focus();
    const to = { j: at + 1, k: at - 1, ...(inside ? { ArrowDown: at + 1, ArrowRight: at + 1, ArrowUp: at - 1, ArrowLeft: at - 1, Home: 0, End: cards.length - 1 } : {}) }[e.key];
    if (to === undefined) return;
    if (inside) e.preventDefault();
    if (!cards[to]) return;
    picked = cards[to]!.proposal.id;
    if (inside) void tick().then(() => rows?.querySelector<HTMLElement>('[tabindex="0"]')?.focus());
  };
  // The next card opens at its top, wherever the last one was left; the keyboard goes on in it.
  let last = 0, held = false;
  $effect.pre(() => {
    void now?.proposal.id;
    held = !!untrack(() => card)?.contains(document.activeElement);
  });
  $effect(() => {
    const id = now?.proposal.id ?? 0;
    if (last && id && id !== last && card) {
      if (card.getBoundingClientRect().top < parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop)) card.scrollIntoView({ block: "start", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
      if (held) card.focus({ preventScroll: true });
      // On a phone the list is a strip: the open one stays in sight.
      const row = rows?.querySelector<HTMLElement>(".on");
      if (row && rows) {
        const a = row.getBoundingClientRect(), b = rows.getBoundingClientRect();
        rows.scrollLeft += Math.min(a.left - b.left - 16, Math.max(0, a.right - b.right + 16));
      }
    }
    last = id;
  });
  $effect(() => {
    talk.ref = now ? `proposal/${now.proposal.id}` : "";
    return () => void (talk.ref = "");
  });
</script>

<svelte:window onkeydown={keys} />

<!-- What was done meanwhile. While something waits for a yes it stands below: that is what one came for. -->
{#snippet summary(v: Today)}
  <div class="did">
    <Mascot mood={v.reading.now ? "think" : won.length ? "happy" : "neutral"} size={32} ring />
    <p class="lead">
      {#if v.reading.list}{t(`Ich lese gerade, was in eurer Liste steht: noch ${some(v.reading.list, "Kunde", "Kunden")}. Du kannst zumachen, ich mache allein weiter.`, `I am reading what your list says: ${some(v.reading.list, "customer", "customers")} to go. You can close this, I will carry on by myself.`)}
      {:else if v.reading.now}{t("Ich lese gerade, was neu ist.", "I am reading what is new.")} {did}
      {:else}{did}{/if}
      {#each won as d (d.id)}{" "}<a class="lk" href="/companies/{d.companyId}">{d.company}</a> {t("ist gewonnen, Glückwunsch.", "is won. Congratulations.")}{/each}
      <a class="lk" href="/settings/log">{t("Was ich gemacht habe", "What I did")}</a>
    </p>
  </div>
{/snippet}

<!-- What one came for by oneself. On a phone below what waits, which needs the room. -->
{#snippet wishes()}
  <div class="acts wish">
    <button class="b" onclick={() => ((talk.draft = t("Gerade gesprochen mit ", "Just spoke to ")), talk.focus++)}><Icon name="phone" size={14} />{t("Anruf notieren", "Note a call")}</button>
    <button class="b" onclick={() => (add = true)}><Icon name="plus" size={14} />{t("Neuer Kunde", "New customer")}</button>
    <a class="b" href="/many"><Icon name="mail" size={14} />{t("Mail an alle", "Mail everyone")}</a>
  </div>
{/snippet}

{#if today.fault && !v}<div class="page"><Fault fault={today.fault} again={today.again} /></div>
{:else if !v}<div class="page"><div class="head"><div class="wait" style:height="52px" style:width="min(560px, 80%)"></div></div><div class="wait" style:height="420px"></div></div>
{:else if early}<Welcome {me} today={v} />
{:else}
  <div class="page day">
    {#if v.reading.first}<First f={v.reading.first} name={first(me.person.name)} again={today.again} />
    {:else}<header class="head">
      <div class="hi">
        <p class="eyebrow">{greeting(first(me.person.name))}</p>
        {#if v.team && (v.others || every)}
          <div class="seg" role="radiogroup" aria-label={t("Wessen Schritte?", "Whose steps?")}>
            <button role="radio" aria-checked={!every} onclick={() => (every = false)}>{t("Meine", "Mine")}</button>
            <button role="radio" aria-checked={every} onclick={() => (every = true)}>{t("Alle im Team", "The whole team")}</button>
          </div>
        {/if}
      </div>
      <h1 class="headline">{headline}</h1>
      {#if !phone.current}{@render wishes()}{/if}
      {#if !now}{#if phone.current}{@render wishes()}{/if}{@render summary(v)}{/if}
    </header>{/if}

    {#each v.troubles as b (b.id)}
      <section class="card need">
        <Fault fault={{ message: t(`Ich komme nicht mehr in ${b.address}.`, `I cannot get into ${b.address} any more.`), code: "mailbox", detail: b.fault || t("Neue Mails sehe ich deshalb gerade nicht. Was schon da ist, bleibt.", "So I cannot see new mail right now. What is already here stays."), next: "", raw: "" }}><a class="b p" href="/settings#mail">{t("Neu verbinden", "Connect again")}</a></Fault>
      </section>
    {/each}

    {#each many.value?.many.filter((m) => m.state === "going") ?? [] as m (m.id)}<section class="card"><ManyGoing {m} link again={many.again} /></section>{/each}

    {#if now}
      <div class="desk">
        <div class="side">
          <div class="pile" role="toolbar" bind:this={rows} aria-label={t("Was bereitliegt", "What is ready")}>
          {#each groups as g (g.name)}
          {#if g.name}<p class="group">{g.name}</p>{/if}
          {#each g.cards as c (c.proposal.id)}
            {@const x = row(c)}
            <button class="row" class:on={c === now} aria-current={c === now ? "true" : undefined} tabindex={c === now ? 0 : -1} onclick={() => (picked = c.proposal.id)}>
              {#if x.icon}<span class="found"><Icon name={x.icon} size={18} /></span>{:else}<Avatar name={x.name} company size={36} web={x.web} />{/if}
              <span class="mid"><b class="cut">{x.name}</b><small class="cut">{#if every}{c.whose ? t(`Bei ${first(c.whose)}: `, `With ${first(c.whose)}: `) : t("Bei dir: ", "With you: ")}{/if}{x.sub}</small></span>
            </button>
          {/each}
          {/each}
          {#if cards.length > 1 && letters.on}<p class="keys" aria-hidden="true"><kbd class="kbd">J</kbd><kbd class="kbd">K</kbd>{t("blättert", "moves")}</p>{/if}
          </div>
          <div class="more">
            {@render waits(v.later, "b q")}
            {#if mine.length > 1 && !every}<Menu label={t("Heute nicht: den ganzen Tag verschieben", "Not today: put off the whole day")} class="b q" items={days}>{t("Heute nicht", "Not today")}<Icon name="caret" size={12} /></Menu>{/if}
          </div>
          {#if doing.fault}<Fault fault={doing.fault} small />{/if}
        </div>
        {#key now.proposal.id}
          <section class="card ready" bind:this={card} tabindex="-1" aria-label={now.proposal.title}>
            {#if now.company}
              <p class="ct">
                <a class="co" href="/companies/{now.company.id}"><Avatar name={now.company.name} company size={24} web={now.company.domain} /><b class="cut">{now.company.name}</b></a>
                {#if now.company.stage}<span class="tag stg">{say(standing(now.company.stage))}</span>{/if}
                {#if now.company.amount}<span class="end mute">{money(now.company.amount)}{now.company.per === "month" ? t(" im Monat", " a month") : now.company.per === "year" ? t(" im Jahr", " a year") : t(" einmal", " once")}</span>{/if}
              </p>
            {/if}
            <Proposal p={now.proposal} again={today.again} />
          </section>
        {/key}
      </div>
      {#if phone.current}{@render wishes()}{/if}
      {@render summary(v)}
    {:else if next}
      <section class="card ready" aria-label={next.title}>
        <p class="ct"><a class="co" href="/companies/{next.companyId}"><Avatar name={next.company} company size={24} /><b class="cut">{next.company}</b></a></p>
        <h2>{next.title}</h2>
        {#key next.id}<Brief input={{ momentId: next.id }} changed={today.again} />{/key}
      </section>
    {:else if !v.reading.first}
      {#if v.boxes && !v.reading.companies}<section class="card"><Empty mood="hello" title={t("In den Mails der letzten drei Monate war niemand dabei, dem ihr etwas verkauft.", "Nobody you sell to has written in the last three months.")} text={t("Vielleicht schreibt ihr mit Kunden von einem anderen Postfach, oder ihr habt sie schon in einer Liste.", "Maybe you write to customers from another mailbox, or you already have them in a list.")}><button class="b p" onclick={bringList}>{t("Liste hereinholen", "Bring in a list")}</button><a class="b" href="/settings#mail">{t("Anderes Postfach verbinden", "Connect another mailbox")}</a></Empty></section>
      {:else if v.boxes}<section class="card"><Empty mood="happy" title={t("Dein Tisch ist leer.", "Your desk is clear.")} text={t("Sobald jemand schreibt oder etwas fällig wird, bereite ich den nächsten Schritt vor und lege ihn hierher.", "As soon as someone writes or something is due, I prepare the next step and put it here.")}><a class="b p" href="/find">{t("Neue Kunden finden", "Find new customers")}</a>{@render waits(v.later, "b")}{#if v.team && v.others}<button class="b" onclick={() => (every = true)}>{t("Was bei den anderen liegt", "What the others have")}</button>{/if}</Empty></section>{/if}
    {/if}

    {#if !v.settled && !v.reading.companies}<section class="card"><Empty mood="hello" title={t("Was macht ihr eigentlich?", "What does your company do?")} text={t("Nenn mir eure Webseite, dann lese ich es selbst nach. Danach passen meine Mails und Vorschläge zu euch.", "Tell me your website and I will look it up myself. Then my emails and suggestions suit you.")}><a class="b p" href="/settings#us">{t("Webseite nennen", "Tell you our website")}</a></Empty></section>
    {:else if !v.boxes}<section class="card"><Empty mood="hello" title={t("Jetzt fehlt mir noch ein Postfach.", "Now all I need is a mailbox.")} text={t("Dann sehe ich, wer auf euch wartet und was ihr versprochen habt, und lege dir jeden Tag die nächsten Schritte hierher.", "Then I can see who is waiting for you and what you promised, and lay out the next steps here every day.")}><a class="b p" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a></Empty></section>{/if}

    <div class="grid2 rest">
      {#if ahead.length}
        <section class="card">
          <h2 class="ct"><Icon name="calendar" />{t("Nächste Termine", "Next meetings")}</h2>
          <div class="rows">
            {#each ahead as m (m.id)}
              <button class="row" onclick={() => (moment = m.id)}>
                <span class="when">{#if dayOnly(m)}<b>{day(m.at)}</b><small>{hour(m)}</small>{:else}<b>{time(m.at)}</b><small>{day(m.at)}</small>{/if}</span>
                <span class="mid"><b class="cut">{m.title}</b><small class="cut">{m.company}{#if m.place}, {m.place}{/if}</small></span>
              </button>
            {/each}
          </div>
        </section>
      {/if}
      {#if ours.length}
        <section class="card">
          <h2 class="ct"><Icon name="check" />{t("Das haben wir versprochen", "What we promised")}</h2>
          <div class="rows">{#each ours as p (p.id)}<Promise {p} company open={(id) => (moment = id)} />{/each}</div>
        </section>
      {/if}
      {#if v.theirs.length}
        <section class="card">
          <h2 class="ct"><Icon name="clock" />{t("Darauf warten wir", "What we are waiting for")}</h2>
          <div class="rows">{#each v.theirs as p (p.id)}<Promise {p} company open={(id) => (moment = id)} />{/each}</div>
        </section>
      {/if}
    </div>
    {#if !v.settled && v.reading.companies}<p class="mute small">{t("Wenn ich weiß, was ihr macht, passen meine Mails noch besser zu euch.", "Once I know what you do, my emails will suit you even better.")} <a class="lk" href="/settings#us">{t("Webseite nennen", "Tell you our website")}</a></p>{/if}
  </div>
{/if}
{#snippet waits(n: number | undefined, look: string)}
  {#if n}<button class={look} onclick={() => (putoff = true)}><Icon name="clock" size={14} />{t(`${n} für später`, `${n} for later`)}</button>{/if}
{/snippet}
{#if add}<NewCustomer onclose={() => (add = false)} />{/if}
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}
{#if putoff}<PutOff onclose={() => (putoff = false)} />{/if}

<style>
  .hi {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 16px;
  }
  .head .wish {
    padding-top: var(--s2);
  }
  .group {
    padding: 14px 12px 4px;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .group:first-child {
    padding-top: 0;
  }
  .did {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    margin-top: 6px;
  }
  .desk ~ .did {
    margin: var(--s4) 0;
  }
  .did .lead {
    padding-top: 4px;
  }
  .desk {
    display: grid;
    grid-template-columns: 300px minmax(0, 1fr);
    gap: var(--s4);
    align-items: start;
  }
  .side {
    position: sticky;
    top: 20px;
  }
  .desk .pile {
    display: grid;
    gap: 2px;
  }
  .pile .row {
    min-height: 60px;
  }
  .pile .mid,
  .rows .mid {
    display: grid;
  }
  .pile b,
  .rows b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .found {
    flex: none;
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: var(--field);
  }
  .keys {
    display: none;
    align-items: center;
    gap: 4px;
    padding: 10px 12px 0;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .keys kbd:last-of-type {
    margin-right: 4px;
  }
  @media (pointer: fine) {
    .keys {
      display: flex;
    }
  }
  .more {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    padding-top: 4px;
  }
  .ready {
    outline: 0;
  }
  .ready h2:not(.ct) {
    font-size: var(--t-title);
    font-weight: 600;
    letter-spacing: var(--tr-t);
    line-height: 1.25;
  }
  /* The keyboard stands on the card as a whole, before its first button. */
  .ready:focus-visible {
    box-shadow: 0 0 0 2px var(--ink);
  }
  .co {
    display: flex;
    min-width: 0;
    align-items: center;
    gap: 10px;
    color: var(--ink);
  }
  .ct .co {
    min-height: 44px;
    margin-block: -10px;
  }
  .stg,
  .ct .end {
    flex: none;
    white-space: nowrap;
  }
  .co:hover b {
    text-decoration: underline;
    text-decoration-color: var(--hl3);
    text-underline-offset: 3px;
  }
  .when {
    display: grid;
    width: 76px;
  }
  .when b {
    font-variant-numeric: tabular-nums;
  }
  /* On a low screen the thing itself needs the room. */
  @media (max-height: 820px) and (min-width: 45.01em) {
    .day {
      padding-top: var(--s5);
    }
  }
  @container sheet (max-width: 900px) {
    .desk {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--s3);
    }
    .side {
      display: contents;
    }
    .desk .pile {
      display: flex;
      gap: 6px;
      margin: 0 calc(var(--pad) * -1);
      padding: 0 var(--pad);
      overflow-x: auto;
      scrollbar-width: none;
    }
    .group {
      display: none;
    }
    .pile .row {
      flex: none;
      width: auto;
      max-width: 220px;
      padding-right: 16px;
      background: var(--field);
    }
    .pile .row.on {
      background: var(--ink);
      color: var(--bg-page);
    }
    .pile .row.on small {
      color: inherit;
      opacity: 0.7;
    }
    .keys {
      display: none;
    }
    .more {
      order: 1;
      padding: 0;
    }
  }
  @media (max-width: 45em) {
    .day {
      padding-top: var(--s4);
    }
    .head {
      padding-block: 0 var(--s2);
    }
    .stg {
      display: none;
    }
    .desk .pile {
      margin: 0 calc(var(--s4) * -1);
      padding: 0 var(--s4);
    }
    .pile .row {
      min-height: 52px;
    }
    .pile .row small {
      display: none;
    }
  }
</style>
