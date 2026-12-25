<script lang="ts">
  // Everyone we do business with: first who is close and who drifts away,
  // then the names. Counted by the server, so it is the same with ten and with
  // ten thousand of them.
  import { ago, data, go, here, num, say, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, Num, some, stage, type Person } from "../api";
  import Amount from "../parts/Amount.svelte";
  import CompanySheet from "../parts/CompanySheet.svelte";
  import Near from "../parts/Near.svelte";
  import Team from "../parts/Team.svelte";
  import TableSheet from "../parts/TableSheet.svelte";
  import type { Part } from "../parts/WriteMany.svelte";
  import WriteManySheet from "../parts/WriteManySheet.svelte";

  let q = $state(""), only = $state<"" | "mine" | "customers" | "open" | "quiet">(""), whose = $state(""), add = $state(false), out = $state(false), most = $state(60);
  const word = $derived(q.trim());
  /** What the list shows, and what goes along as a table. */
  const part = $derived(word ? { q: word } : whose ? { owner: whose } : only === "mine" ? { owner: "me" } : { only: only || undefined });
  const show = (sub: string) => ((whose = sub), (only = ""), (q = ""));
  const c = data(() => api.getCircle(), ["company", "moment", "deal"]);
  const all = data(() => api.findCompanies({ ...part, limit: most }), ["company", "moment", "deal"]);
  // Somebody called: who it was matters more than where they work.
  const called = $derived(/^[+\d(][\d\s()/.–-]{4,}$/.test(word));
  const who = data(async () => (called ? await api.findPeople({ q: word }) : { people: [] as Person[] }), ["person"]);
  const boxes = data(() => api.listMailboxes(), ["mailbox"]);
  const list = $derived(all.value?.companies ?? []);
  $effect(() => {
    void part;
    most = 60;
  });
  /** The next ones come when one gets there. */
  function end(node: HTMLElement) {
    const o = new IntersectionObserver((e) => e[0]!.isIntersecting && list.length < (all.value?.total ?? 0) && (most = Math.max(most, list.length * 2)), { rootMargin: "600px" });
    o.observe(node);
    return { destroy: () => o.disconnect() };
  }
  // What one looks for stands below the picture: it comes up as one types.
  let box = $state<HTMLElement>();
  const up = () => box?.scrollIntoView({ block: "start", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
  // One message to those one is looking at.
  let write = $state.raw<{ title: string; part: Part }>();
  const theirs = $derived(all.value?.total ?? 0);
  const toThese = () => (write = { title: t(`An ${some(theirs, "Firma", "Firmen")} schreiben`, `Write to ${some(theirs, "company", "companies")}`), part: word || only || whose ? { ...part } : { all: true } });
  const v = $derived(c.value), heard = $derived(v ? v.total - v.never : 0);
</script>

<div class="page">
  {#if c.fault && !v}<Fault fault={c.fault} again={c.again} />
  {:else if !v}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="420px"></div>
  {:else if !v.total}
    <section class="card"><Empty mood="hello" title={t("Noch kennt das CRM niemanden.", "The CRM does not know anyone yet.")} text={t("Verbinde ein Postfach, dann trage ich alle Firmen und Menschen von selbst ein. Oder gib mir eure Kundenliste, wie sie ist.", "Connect a mailbox and I add all companies and people by myself. Or give me your customer list as it is.")}><a class="b p" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a><a class="b" href="/list">{t("Liste hereinholen", "Bring in a list")}</a><button class="b" onclick={() => (add = true)}>{t("Selbst eintragen", "Add one myself")}</button></Empty></section>
  {:else}
    <header class="head">
      <h1 class="headline">
        {#if v.quietest}{t(`Von ${v.quietest.name} habt ihr länger nichts gehört.`, `You have not heard from ${v.quietest.name} in a while.`)}
        {:else if v.quiet}{t(`Bei ${v.quiet < 13 ? Num(v.quiet).toLowerCase() : num(v.quiet)} ist es still geworden.`, `${v.quiet < 13 ? Num(v.quiet) : num(v.quiet)} have gone quiet.`)}
        {:else if !v.never}{t("Ihr seid mit allen in Kontakt.", "You are in touch with everyone.")}
        {:else if heard}{t(`Mit ${heard === 1 ? "einer Firma" : num(heard)} seid ihr gerade in Kontakt.`, `You are in touch with ${heard === 1 ? "one company" : num(heard)} right now.`)}
        {:else}{t(`${some(v.total, "Firma ist", "Firmen sind")} hier.`, `${some(v.total, "company is", "companies are")} here.`)}{/if}
      </h1>
      <p class="lead">
        {#if heard}{t(`${some(v.total, "Firma", "Firmen")}, ${num(v.customers)} davon kaufen bei euch.`, `${some(v.total, "company", "companies")}, ${num(v.customers)} of them buy from you.`)}
        {:else if v.customers}{v.customers === v.total ? t("Sie kaufen bei euch.", "They buy from you.") : t(`${num(v.customers)} davon kaufen bei euch.`, `${num(v.customers)} of them buy from you.`)}{/if}
        {#if v.never && (!heard || v.never > 9)}{heard ? t(`Von ${num(v.never)} weiß ich nicht, wann ihr zuletzt gesprochen habt.`, `For ${num(v.never)} I do not know when you last spoke.`) : t("Wann ihr zuletzt gesprochen habt, lese ich aus euren Mails.", "When you last spoke I read from your mail.")}{#if !heard && boxes.value && !boxes.value.mailboxes.length}{" "}<a class="lk" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a>{/if}{/if}
        {#if v.quiet > 1}<button class="lk" onclick={() => (write = { title: t(`An ${num(v.quiet)} Firmen schreiben`, `Write to ${num(v.quiet)} companies`), part: { only: "quiet" } })}>{t(`An die ${v.quiet < 13 ? Num(v.quiet).toLowerCase() : num(v.quiet)} Stillen schreiben`, `Write to the ${num(v.quiet)} quiet ones`)}</button>{/if}
      </p>
    </header>
    {#if heard}<section class="card"><h2 class="ct"><Icon name="team" />{t("Wie nah sie gerade sind", "How close they are right now")}</h2><Near of={v.rings} /></section>{/if}
    {#if here.me?.team}<Team picked={whose} pick={show} />{/if}
    <div class="all" class:tall={!!word} bind:this={box}><section class="card">
      <h2 class="vh">{t("Alle Firmen", "All companies")}</h2>
      <div class="bar">
        <label class="find"><Icon name="search" size={16} /><input type="search" bind:value={q} oninput={up} placeholder={t("Name, Ort oder Nummer", "Name, place or number")} aria-label={t("Firma, Mensch, Ort oder Telefonnummer finden", "Find a company, person, place or phone number")} onkeydown={(e) => e.key === "Enter" && (who.value?.people.length === 1 && !who.value.near ? go(`/companies/${who.value.people[0]!.companyId}?p=${who.value.people[0]!.id}`) : list[0] && go(`/companies/${list[0].id}`))} /></label>
        <div class="seg" role="radiogroup" aria-label={t("Wen zeigen?", "Whom to show?")}>
          {#each [["", t("Alle", "All")], ...(here.me?.team ? [["mine", t("Meine", "Mine")] as const] : []), ["customers", t("Kunden", "Customers")], ["open", t("Offen", "Open")], ["quiet", t("Still", "Quiet")]] as const as [k, l] (k)}<button role="radio" aria-checked={only === k && !word && !whose} onclick={() => ((only = k), (whose = ""), (q = ""))}>{l}</button>{/each}
        </div>
        <span class="end acts">
          {#if theirs > 1 && !called}<button class="b" onclick={toThese}><Icon name="mail" size={14} />{t("Diesen schreiben", "Write to these")}</button>{/if}
          <button class="b round" aria-label={t("Als Tabelle mitnehmen", "Take it along as a table")} title={t("Als Tabelle mitnehmen", "Take it along as a table")} onclick={() => (out = true)}><span class="down"><Icon name="up" size={16} /></span></button>
          <Menu label={t("Dazu", "Add")} items={[{ label: t("Liste hereinholen", "Bring in a list"), hint: t("Excel, Kontakte, Exporte", "Excel, contacts, exports"), press: () => void go("/list") }, { label: t("Visitenkarte oder Signatur", "Business card or signature"), hint: t("Ein Foto oder der Text", "A photo or the text"), press: () => void go("/list") }, { label: t("Firma eintragen", "Add a company"), press: () => (add = true) }]}><Icon name="plus" size={16} /></Menu>
        </span>
      </div>
      <div class="rows">
        {#if called && who.value?.people.length && !who.value.near}
          {#each who.value.people as p (p.id)}<a class="row" href="/companies/{p.companyId}?p={p.id}"><Avatar name={p.name} size={36} /><span class="mid"><b class="cut">{p.name}</b><small class="cut">{[p.role, p.company].filter(Boolean).join(", ")}</small></span></a>{/each}
        {:else}
          {#if all.value?.near}<p class="t2 none">{t("Genau diese Nummer kenne ich nicht. Es ist aber ein Anschluss bei:", "I do not know this very number. But it is an extension at:")}</p>{/if}
          {#each list as x (x.id)}
            <a class="row" href="/companies/{x.id}">
              <Avatar name={x.name} company size={36} web={x.domain || x.website} />
              <span class="mid"><b class="cut">{x.name}</b><small class="cut">{x.standing || x.about || [x.industry, x.city].filter(Boolean).join(", ")}</small></span>
              <span class="r">{#if x.stage}<span class="tag">{x.left ? t("War Kunde", "Was a customer") : say(stage(x.stage)!.short)}{#if x.beside}{" + "}{say(stage(x.beside)!.short)}{/if}</span>{/if}</span>
              <span class="r am"><Amount amount={x.amount} per={x.per} /></span>
              <small class="r ago">{x.lastAt ? ago(x.lastAt) : ""}</small>
            </a>
          {:else}{#if all.value}<p class="mute none">{called ? t("Diese Nummer kenne ich nicht.", "I do not know this number.") : word ? t(`Zu „${word}“ habe ich niemanden.`, `I have nobody for “${word}”.`) : t("Hier ist gerade niemand.", "Nobody here right now.")}</p>{/if}{/each}
        {/if}
        <div use:end></div>
      </div>
    </section></div>
  {/if}
</div>
{#if add}<CompanySheet onclose={() => (add = false)} />{/if}
{#if write}<WriteManySheet {...write} onclose={() => (write = undefined)} />{/if}
{#if out}<TableSheet {part} onclose={() => (out = false)} />{/if}

<style>
  .all {
    scroll-margin-top: 72px;
  }
  .tall {
    min-height: calc(100vh - 96px);
  }
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
    margin-bottom: var(--s3);
  }
  .find {
    display: flex;
    flex: 1 1 220px;
    max-width: 320px;
    align-items: center;
    gap: 10px;
    height: 36px;
    padding: 0 14px;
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
  }
  .end {
    margin-left: auto;
  }
  .down {
    display: flex;
    rotate: 180deg;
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
  .none {
    padding: 24px 12px;
  }
  @container sheet (max-width: 900px) {
    .am {
      display: none;
    }
  }
  @media (max-width: 720px) {
    .find {
      max-width: none;
    }
    .bar .end {
      order: 1;
    }
    .bar .seg {
      order: 2;
    }
    .ago {
      display: none;
    }
    .find {
      min-width: 0;
      flex-basis: 180px;
    }
    .bar .seg {
      order: 1;
    }
  }
</style>
