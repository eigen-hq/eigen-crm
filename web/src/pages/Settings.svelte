<script lang="ts">
  // What the AI goes by, whose mail it reads, and what it may do alone: every part with how it stands in
  // one line, and one of them open. On a phone the parts are the page, and one opens in their place.
  import { ago, at, call, data, Doing, install, lang, list, signOut, t, tell, there, titled, when, type Me } from "@cell/app";
  import Calendar from "@cell/app/Calendar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Install from "@cell/app/Install.svelte";
  import Log from "@cell/app/Log.svelte";
  import Look from "@cell/app/Look.svelte";
  import Privacy from "@cell/app/Privacy.svelte";
  import Routines from "@cell/app/Routines.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import type { IconName } from "@cell/ui/icons";
  import { theme } from "@cell/ui/theme";
  import { MediaQuery } from "svelte/reactivity";
  import { api, some, type Settings } from "../api";
  import { inWords } from "../parts/hours";
  import Feeds from "../parts/Feeds.svelte";
  import Mailboxes from "../parts/Mailboxes.svelte";
  import MyTimes from "../parts/MyTimes.svelte";
  import Papers from "../parts/Papers.svelte";
  import Website from "../parts/Website.svelte";
  import { siteOf } from "../site";
  let { me }: { me: Me } = $props();
  const s = data(() => api.getSettings(), ["kit_setting"]);
  const v = $derived(s.value);
  let about = $derived(v?.aboutUs ?? ""), website = $derived(v?.website || (v ? siteOf(me.person.email) : "")), signature = $derived(v?.signature ?? "");
  const doing = new Doing(), reading = new Doing();
  const save = (x: Partial<Settings>) => doing.do(async () => (s.set((await api.saveSettings(x as Parameters<typeof api.saveSettings>[0])) as Settings), tell(t("Gespeichert.", "Saved."))));
  // What was written is kept when one leaves the field. What stood there before is one press away.
  const keep = (k: "aboutUs" | "signature", to: string) => {
    const was = v?.[k] ?? "";
    if (to.trim() === was.trim()) return;
    void doing.do(async () => (s.set(await api.saveSettings({ [k]: to })), tell(t("Gespeichert.", "Saved."), { button: { label: t("Rückgängig", "Undo"), press: () => keep(k, was) } })));
  };
  const read = () => reading.do(async () => (s.set(await api.learnAboutUs({ website })), tell(t("Gelesen. Schau, ob es stimmt.", "I have read it. See if it is right."))), true);
  const days = [4, 7, 10, 14, 21];

  // How each part stands, from where the part itself has it.
  const boxes = data(() => api.listMailboxes(), ["mailbox", "x_box"]), shelf = data(() => api.listPapers(), ["paper", "edition"]);
  const door = data(() => api.getEnquiryPage(), ["kit_setting", "x_enquiry"]), times = data(() => api.getMeetingLink(), ["hours", "x_feed"]);
  const orders = data(() => call<{ routines: { paused: boolean; next?: string }[] }>("listRoutines"), ["routine"]);
  const own = data(() => call<{ there: boolean }>("getCalendarAddress"), ["x_calendar"]);
  type Part = { id: string; icon: IconName; name: string; /** In one line. */ is: string; /** Somebody has to do something here. */ need?: boolean };
  const mail = $derived.by((): Pick<Part, "is" | "need"> => {
    const l = boxes.value?.mailboxes ?? [], bad = l.find((b) => b.state === "trouble"), last = l.map((b) => b.lookedAt ?? "").sort().at(-1);
    if (!l.length) return { is: t("Noch keins verbunden", "None connected yet"), need: true };
    if (bad) return { is: t(`In ${bad.address} komme ich nicht hinein`, `I cannot get into ${bad.address}`), need: true };
    if (l.some((b) => b.state === "first")) return { is: t("Ich lese gerade die letzten drei Monate", "Reading the last three months") };
    return { is: some(l.length, t("Postfach", "mailbox"), t("Postfächer", "mailboxes")) + (last ? t(`, zuletzt ${ago(last)}`, `, last looked ${ago(last)}`) : "") };
  });
  const calendar = $derived.by((): Pick<Part, "is" | "need"> => {
    const l = times.value?.calendars ?? [], bad = l.find((f) => f.fault);
    if (bad) return { is: t(`In ${bad.name} komme ich nicht hinein`, `I cannot get into ${bad.name}`), need: true };
    if (l.length) return { is: t(`Ich lese in ${list(l.map((f) => f.name))} mit`, `I read along in ${list(l.map((f) => f.name))}`) };
    return { is: own.value?.there ? t("Liest hier mit", "Reads along here") : t("Noch nicht verbunden", "Not connected yet") };
  });
  const runs = $derived((orders.value?.routines ?? []).filter((r) => !r.paused)), next = $derived(runs.map((r) => r.next ?? "").filter(Boolean).sort()[0]);
  const tones = { light: t("Hell", "Light"), dark: t("Dunkel", "Dark"), system: t("Wie der Computer", "Like the computer") };
  const groups = $derived<[string, Part[]][]>([
    [t("Was ich weiß", "What I know"), [
      { id: "us", icon: "bk", name: t("Über euch", "About you"), is: v?.aboutUs || t("Noch nichts. Was macht ihr?", "Nothing yet. What do you do?"), need: !!v && !v.aboutUs },
      { id: "papers", icon: "files", name: t("Unterlagen", "Documents"), is: shelf.value?.papers.map((p) => p.name).join(", ") || t("Noch keine", "None yet") },
    ]],
    [t("Woher ich es weiß", "How I know it"), [
      { id: "mail", icon: "mail", name: t("Postfächer", "Mailboxes"), ...mail },
      { id: "website", icon: "globe", name: t("Anfrageseite", "Enquiry page"), ...(!door.value?.on ? { is: t("Geschlossen", "Closed") } : door.value.privacy || door.value.looking ? { is: door.value.in ? t(`${some(door.value.in, "Anfrage", "Anfragen")} in 30 Tagen`, `${some(door.value.in, "enquiry", "enquiries")} in 30 days`) : t("Offen, noch keine Anfrage", "Open, no enquiries yet") } : { is: t("Der Link zum Datenschutz fehlt", "The privacy link is missing"), need: true }) },
      { id: "times", icon: "calendar", name: t("Dein Terminlink", "Your booking link"), is: times.value?.on ? inWords(times.value.days ?? []) || t("Keine Zeiten", "No times") : t("Aus", "Off") },
    ]],
    [t("Wie ich arbeite", "How I work"), [
      { id: "alone", icon: "ai", name: t("Was ich allein darf", "What I may do alone"), is: v?.alone === "answers" ? t("Antworten schicke ich selbst", "I send replies by myself") : t("Jede Mail wartet auf euer Ja", "Every email waits for your yes") },
      { id: "routines", icon: "clock", name: t("Feste Aufträge", "Standing orders"), is: runs.length ? some(runs.length, t("Auftrag", "order"), t("Aufträge", "orders")) + (next ? t(`, der nächste ${when(next)}`, `, next ${when(next)}`) : "") : t("Gerade keine", "None right now") },
    ]],
    [t("Du", "You"), [
      { id: "me", icon: "user", name: t("Unterschrift", "Signature"), is: v?.signature?.split("\n").filter(Boolean).join(", ") || t("Noch keine", "None yet") },
      { id: "calendar", icon: "calendar", name: t("Dein Kalender", "Your calendar"), ...calendar },
      { id: "look", icon: "palette", name: t("Aussehen und Sprache", "Look and language"), is: `${tones[theme.mode]}, ${lang === "de" ? "Deutsch" : "English"}` },
      { id: "privacy", icon: "shield", name: t("Datenschutz", "Privacy"), is: t("Was hier über dich steht, und wie lange was bleibt", "What is here about you, and how long things stay") },
      ...(!there && (install.offer || install.phone) ? [{ id: "install", icon: "phone" as IconName, name: install.phone ? t("Startbildschirm", "Home screen") : t("Eigenes Programm", "App of its own"), is: t("Noch nicht hinzugefügt", "Not added yet") }] : []),
    ]],
  ]);
  const parts = $derived(groups.flatMap(([, l]) => l)), known = $derived(!!v && !!boxes.value && !!door.value);
  // At a desk something is always open: what needs somebody comes first.
  const wide = new MediaQuery("min-width: 68.75em");
  const open = $derived(parts.find((p) => p.id === at.part) ?? (wide.current && known ? (parts.find((p) => p.need) ?? parts[0]) : undefined));
  // Where one takes the other's place, the keyboard goes along: to the way back, and back to the row.
  let box = $state<HTMLElement>(), was = at.part;
  $effect(() => {
    const to = at.part ? ".up" : `[href="/settings#${was}"]`, moved = at.part !== was;
    was = at.part;
    if (moved && !wide.current) box?.querySelector<HTMLElement>(to)?.focus({ preventScroll: true });
  });
  const alone = $derived(!wide.current && !!at.part && open);
  const history = $derived(at.path === "/settings/log");
  titled(() => (history ? t("Verlauf", "History") : at.part ? open?.name : undefined));
</script>

{#snippet row(id: string, href: string, icon: IconName, name: string, is: string, need = false)}
  <a class="row" class:on={open?.id === id} class:need aria-current={open?.id === id ? "true" : undefined} {href}><Icon name={icon} size={18} /><span class="mid"><b>{name}</b><small class="cut">{is}</small></span>{#if need}<i class="dot" title={t("Braucht dich", "Needs you")}></i>{/if}<Icon name="arrow" size={14} /></a>
{/snippet}

<div class="page" class:one={!!alone} bind:this={box}>
  {#if history}
    <a class="lk up" href="/settings"><Icon name="back" size={14} />{t("Einstellungen", "Settings")}</a>
    <header class="head"><h1 class="headline">{t("Alles, was hier passiert ist.", "Everything that happened here.")}</h1><p class="lead">{t("Was ihr getan habt und was die KI getan hat. Fast alles lässt sich zurücknehmen.", "What you did and what the AI did. Almost everything can be undone.")}</p></header>
    <section class="card log"><Log tables={["company", "moment", "deal", "fact", "promise", "person", "paper", "edition"]} /></section>
  {:else}
    {#if alone}<a class="lk up" href="/settings"><Icon name="back" size={14} />{t("Einstellungen", "Settings")}</a>{/if}
    <header class="head"><h1 class="headline">{alone ? alone.name : t("So arbeite ich für euch.", "How I work for you.")}</h1></header>
    {#if s.fault && !v}<Fault fault={s.fault} again={s.again} />
    {:else if v}
      <div class="both">
        <nav aria-label={t("Einstellungen", "Settings")}>
          {#each groups as [name, l] (name)}
            <h2>{name}</h2>
            <div class="list">{#each l as p (p.id)}{@render row(p.id, `/settings#${p.id}`, p.icon, p.name, p.is, p.need)}{/each}{#if l === groups.at(-1)![1]}{@render row("log", "/settings/log", "log", t("Verlauf", "History"), t("Wer was getan hat, und der Weg zurück", "Who did what, and the way back"))}{/if}</div>
          {/each}
          <p class="mute small foot">CRM {me.version}{#if !me.demo}<button class="lk" onclick={signOut}>{t("Abmelden", "Sign out")}</button>{/if}</p>
        </nav>
        <div class="open">
          {#if !open}<div class="wait" style:height="320px"></div>
          {:else if open.id === "calendar"}<Calendar about={t("Eure Treffen mit Kunden und eure Zusagen mit Datum.", "Your meetings with customers and your promises with a date.")} />
            <Feeds />
          {:else if open.id === "privacy"}<Privacy alone={!!alone} />
          {:else if open.id === "install"}<Install alone={!!alone} />
          {:else}
            <section class="card" id={open.id}>
              <h2 class={alone ? "vh" : "ct"}><Icon name={open.icon} />{open.id === "us" ? t("Was ich über euch weiß", "What I know about you") : open.name}</h2>
              {#if open.id === "us"}
                <p class="t2 intro">{t("Danach schreibe ich Mails, erkenne passende Kunden und nenne Preise. Je genauer, desto besser.", "I go by this when I write emails, spot good customers and quote prices. The more precise, the better.")}</p>
                <textarea class="in" bind:value={about} onchange={() => keep("aboutUs", about)} aria-label={t("Über euch", "About you")} placeholder={t("Was macht ihr, für wen, und was kostet es?", "What do you do, for whom, and what does it cost?")}></textarea>
                <form class="web" onsubmit={(e) => (e.preventDefault(), read())}>
                  <label class="field"><span>{t("Eure Webseite", "Your website")}</span><input bind:value={website} placeholder="example.com" autocapitalize="none" spellcheck="false" /></label>
                  <button class="b l" disabled={reading.now || !website.trim()}>{reading.now ? t("Ich lese …", "Reading …") : about ? t("Neu nachlesen", "Read it again") : t("Nachlesen", "Look it up")}</button>
                </form>
                {#if reading.fault}<Fault fault={reading.fault} small />{/if}
              {:else if open.id === "papers"}
                <p class="t2 intro">{t("Was ihr Kunden immer wieder schickt. Fragt jemand danach, hängt es an meiner Antwort.", "What you send customers again and again. When someone asks for it, I attach it to my reply.")}</p>
                <Papers />
              {:else if open.id === "mail"}<Mailboxes />
              {:else if open.id === "website"}<Website />
              {:else if open.id === "times"}<MyTimes />
              {:else if open.id === "alone"}
                <div class="ways" role="radiogroup" aria-label={t("Was ich allein darf", "What I may do alone")}>
                  {#each [["ask", t("Jede Mail wartet auf euer Ja", "Every email waits for your yes"), t("Ich schreibe alles fertig, ihr schaut kurz drauf.", "I write everything, you take a quick look.")], ["answers", t("Antworten schicke ich selbst", "I send replies by myself"), t("Wer euch schreibt, bekommt nach einer halben Stunde meine Antwort. Bis dahin könnt ihr sie aufhalten. Neue Kontakte warten weiter auf euer Ja.", "Anyone who writes to you gets my reply after half an hour. Until then you can stop it. New contacts still wait for your yes.")]] as const as [k, l, d] (k)}
                    <button role="radio" aria-checked={v.alone === k} disabled={doing.now} onclick={() => v.alone !== k && save({ alone: k })}><i></i><span><b>{l}</b><small>{d}</small></span></button>
                  {/each}
                </div>
                <label class="line"><span>{t("Wenn jemand nicht antwortet, bereite ich eine freundliche Nachfrage vor nach", "When someone does not reply, I prepare a friendly follow-up after")}</span><select value={v.quietDays} onchange={(e) => save({ quietDays: Number(e.currentTarget.value) })}>{#each days.includes(v.quietDays) ? days : [...days, v.quietDays].sort((a, b) => a - b) as d (d)}<option value={d}>{d} {t("Tagen", "days")}</option>{/each}</select></label>
                <label class="line"><span>{t("Ich schreibe im CRM auf", "In the CRM I write in")}</span><select value={v.lang} onchange={(e) => save({ lang: e.currentTarget.value })}><option value="de">Deutsch</option><option value="en">English</option></select></label>
                <p class="mute small">{t("Mails schreibe ich immer in der Sprache, in der man euch schreibt.", "I always write emails in the language people write to you in.")}</p>
              {:else if open.id === "routines"}
                <p class="t2 intro">{t("Das mache ich für dich von selbst, immer wieder. Was ich finde, liegt dann auf Heute.", "I do these for you by myself, again and again. What I find then waits on Today.")}</p>
                <Routines ideas={[t("Sag mir jeden Montag um 8, wer sich seit zwei Wochen nicht gemeldet hat", "Tell me every Monday at 8 who has not been in touch for two weeks"), t("Jeden Freitag um 15 Uhr: Was ist diese Woche reingekommen und was ist offen?", "Every Friday at 3 pm: what came in this week, and what is still open?"), t("Am 1. jedes Monats: Welche Angebote liegen schon länger als vier Wochen?", "On the 1st of every month: which offers have been out for more than four weeks?")]} />
              {:else if open.id === "me"}
                <label class="field"><span>{t("Unter deinen Mails steht", "At the end of your emails")}</span><textarea bind:value={signature} onchange={() => keep("signature", signature)}></textarea></label>
              {:else if open.id === "look"}<Look keys={t("/ führt in die Zeile für Fragen, J und K blättern auf Heute", "/ leads to the line for questions, J and K move on Today")} />{/if}
              {#if doing.fault}<Fault fault={doing.fault} small />{/if}
            </section>
          {/if}
        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .page:has(.log) {
    max-width: 860px;
  }
  /* The parts on the left, the one that is open on the right. */
  .both {
    display: grid;
    grid-template-columns: clamp(240px, 26vw, 340px) minmax(0, 760px);
    align-items: start;
    gap: var(--s6);
  }
  nav {
    display: grid;
    min-width: 0;
  }
  nav h2 {
    margin: var(--s5) 0 4px;
    color: var(--mute);
    font-size: var(--t-sm);
    font-weight: 500;
  }
  nav h2:first-child {
    margin-top: 0;
  }
  .list {
    margin: 0 -12px;
  }
  .row {
    min-height: 56px;
    color: inherit;
  }
  .row > :global(svg) {
    flex: none;
  }
  .row > :global(svg:last-child) {
    display: none;
    color: var(--mute);
  }
  .row.on > .mid b {
    font-weight: 600;
  }
  .row.need small {
    color: var(--ink);
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--warn);
  }
  .foot {
    display: flex;
    justify-content: space-between;
    margin-top: var(--s5);
  }
  .open {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s4);
  }
  /* A link to one part leaves the headline where it is. */
  .open :global(.card) {
    scroll-margin-top: 140px;
  }
  .up {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    justify-self: start;
    min-height: 32px;
  }
  .up + :global(.head) {
    padding-top: 0;
  }
  /* Where there is room for one of the two: the parts, or the one that was opened. */
  @media (max-width: 68.74em) {
    .both {
      grid-template-columns: minmax(0, 1fr);
      max-width: 760px;
    }
    .page:not(.one) .open,
    .page.one nav {
      display: none;
    }
    .row > :global(svg:last-child) {
      display: block;
    }
  }
  .intro {
    text-wrap: pretty;
    margin-bottom: 14px;
  }
  textarea.in {
    min-height: 180px;
    line-height: 1.6;
    resize: none;
    field-sizing: content;
  }
  .web {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    gap: 8px;
    margin-top: 18px;
  }
  .web .field {
    flex: 1 1 200px;
    max-width: 320px;
  }
  .ways {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 280px), 1fr));
    gap: 8px;
    margin-bottom: 18px;
  }
  .ways button {
    display: flex;
    gap: 12px;
    padding: 16px;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    text-align: left;
    line-height: 1.45;
    opacity: 1;
  }
  .ways button[aria-checked="true"] {
    box-shadow: inset 0 0 0 1.5px var(--ink);
  }
  .ways i {
    flex: none;
    width: 18px;
    height: 18px;
    margin-top: 1px;
    border-radius: 50%;
    box-shadow: inset 0 0 0 1.5px var(--hl3);
  }
  [aria-checked="true"] i {
    box-shadow: inset 0 0 0 5.5px var(--ink);
  }
  .ways span,
  .mid {
    display: grid;
    align-content: start;
    gap: 2px;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .line {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    padding: 10px 0;
  }
  .line select {
    flex: none;
    min-height: 36px;
    padding: 6px 12px;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--edge);
  }
</style>
