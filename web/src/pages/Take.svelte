<script lang="ts">
  // The customers a company already has, all at once: one gives the list, sees
  // what will come of it as a picture, says yes. A business card or a signature
  // goes the same way, for one person.
  import { at, data, Doing, fileURL, go, lastAct, list, num, t, tell, undo, upload, type Me } from "@cell/app";
  import Drop from "@cell/app/Drop.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { untrack } from "svelte";
  import { api, some, type Given, type Preview } from "../api";
  import Columns from "../parts/Columns.svelte";
  import Field from "../parts/Field.svelte";
  import Likeness from "../parts/Likeness.svelte";
  let { me }: { me: Me } = $props();

  type In = NonNullable<Parameters<typeof api.readContacts>[0]>;
  type Taken = Awaited<ReturnType<typeof api.takeInContacts>>;
  let given = $state.raw<In>(), p = $state.raw<Preview>(), done = $state.raw<Taken & { act: number }>();
  let nth = $state(0), columns = $state(false), fix = $state(false), one = $state<Given>({}), mails = $state("");
  const doing = new Doing(), taking = new Doing();

  /** Reads it again with what a person put right. What was shown stays until the new is there. */
  async function look(next: In) {
    const v = await api.readContacts(next);
    given = next;
    p = v;
    nth = 0;
    if (v.entries?.length === 1) (one = { ...v.entries[0]! }), (mails = (one.mails ?? []).join(", "));
  }
  const again = (change: Partial<In>) => doing.do(() => look({ ...given, ...change }), true);
  const read = async (from: { file?: File; words?: string }) => look(from.file ? { fileId: (await upload(from.file)).id } : { text: from.words });
  // A file from the line below or a link of the agent.
  const file = $derived(Number(at.query.get("file") ?? 0));
  $effect(() => {
    if (file && given?.fileId !== file) void doing.do(() => look({ fileId: file }), true);
  });
  const other = () => {
    given = p = done = undefined;
    doing.fault = taking.fault = undefined;
    fix = false;
    if (file) void go("/list", true);
  };

  const card = $derived(p?.entries?.length === 1);
  const firms = $derived(p ? p.companies - p.alone : 0);
  const news = $derived(p ? [firms ? some(firms, t("Firma", "company"), t("Firmen", "companies")) : "", p.people ? some(p.people, t("Mensch", "person"), t("Menschen", "people")) : ""].filter(Boolean) : []);
  const more = $derived(p ? [p.deals ? some(p.deals, t("Geschäft", "deal"), t("Geschäften", "deals")) : "", p.notes ? some(p.notes, t("Notiz", "note"), t("Notizen", "notes")) : ""].filter(Boolean) : []);
  const out = $derived((p?.out ?? []).reduce((n, o) => n + o.n, 0));
  const samples = $derived(p ? (p.examples.length ? p.examples : p.old) : []);
  const nothing = $derived(!!p && !p.companies && !p.filled);
  const same = (line: number) => given?.same?.find((x) => x.line === line)?.companyId ?? 0;
  const setSame = (line: number, companyId: number) => again({ same: [...(given?.same ?? []).filter((x) => x.line !== line), ...(companyId ? [{ line, companyId }] : [])] });
  // Once someone says yes to a pair it is no longer unsure and would vanish: what was asked stays to be changed.
  let asked = $state.raw<Preview["unsure"]>([]);
  $effect(() => {
    const u = p?.unsure ?? [];
    untrack(() => (asked = p ? [...asked, ...u.filter((x) => !asked.some((y) => y.line === x.line))] : []));
  });

  const take = () =>
    taking.do(async () => {
      if (card) {
        const r = await api.takeInContacts({ entries: [{ ...one, mails: mails.split(/[,;\s]+/).filter(Boolean) }], fileId: given?.fileId });
        tell(one.person ? t(`${one.person} steht jetzt bei ${r.name}.`, `${one.person} is with ${r.name} now.`) : t(`${r.name} ist eingetragen.`, `${r.name} is added.`), { undo: true });
        await go(`/companies/${r.companyId}`, !!file);
      } else {
        const r = await api.takeInContacts(given!);
        done = { ...r, act: lastAct() };
        scrollTo(0, 0);
      }
    }, true);
  const back = async () => (await undo(done!.act)) && other();
  const sample = async () => read({ words: (await import("../sample/list")).default });
  const sampleCard = async () => read({ file: new File([await (await fetch((await import("../sample/visitenkarte.jpg")).default)).blob()], "visitenkarte.jpg", { type: "image/jpeg" }) });
</script>

<div class="page">
  {#if done}
    <section class="over">
      <Mascot mood="happy" size={88} ring />
      <h1 class="headline">{done.companies || done.people ? t("Sie sind alle da.", "They are all here.") : done.filled ? t("Die Lücken sind gefüllt.", "The gaps are filled.") : t("Es war alles schon da.", "It was all here already.")}</h1>
      <p class="lead">
        {#if done.companies || done.people}{t(`Neu: ${list([done.companies && some(done.companies, "Eintrag", "Einträge"), done.people && some(done.people, "Mensch", "Menschen"), done.deals && some(done.deals, "Geschäft", "Geschäfte"), done.notes && some(done.notes, "Notiz", "Notizen")].filter(Boolean) as string[])}.`, `New: ${list([done.companies && some(done.companies, "entry", "entries"), done.people && some(done.people, "person", "people"), done.deals && some(done.deals, "deal", "deals"), done.notes && some(done.notes, "note", "notes")].filter(Boolean) as string[])}.`)}{/if}
        {#if done.filled}{t(`Bei ${done.filled}, die schon hier waren, habe ich ergänzt, was fehlte.`, `For ${done.filled} that were here already I filled in what was missing.`)}{/if}
        {#if done.objections}{t(`${done.objections === 1 ? "Einer möchte" : `${num(done.objections)} möchten`} keine Werbung. Daran halte ich mich.`, `${done.objections === 1 ? "One wants" : `${num(done.objections)} want`} no advertising. I keep to that.`)}{/if}
      </p>
      <div class="card need next">
        {#if done.mail}
          <p><b>{t("Ich gehe jetzt eure Mails nach ihnen durch.", "I am going through your mail for them now.")}</b><span class="t2">{t("Dann steht bei jedem, wann ihr zuletzt gesprochen habt und was noch offen ist. Das passiert von selbst, du kannst weiterarbeiten.", "Then each of them shows when you last spoke and what is still open. It happens by itself, you can go on.")}</span></p>
          <a class="b p l" href="/companies">{t("Alle ansehen", "See them all")}</a>
        {:else}
          <p><b>{t("Jetzt hilft am meisten: ein Postfach verbinden.", "What helps most now: connect a mailbox.")}</b><span class="t2">{t("Dann weiß ich, mit wem ihr zuletzt gesprochen habt und wer noch auf euch wartet, und bereite den nächsten Schritt vor. Ohne bleibt es eine Liste mit Adressen.", "Then I know whom you last spoke with and who still waits for you, and prepare the next step. Without it this stays a list of addresses.")}</span></p>
          <a class="b p l" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a>
        {/if}
      </div>
      <div class="acts mid">
        {#if !done.mail}<a class="b l" href="/companies">{t("Alle ansehen", "See them all")}</a>{/if}
        <button class="b l" onclick={other}>{t("Noch eine Liste", "Another list")}</button>
        {#if done.act}<button class="b l" onclick={back}><Icon name="undo" size={14} />{t("Alles zurücknehmen", "Take it all back")}</button>{/if}
      </div>
    </section>
  {:else if !p}
    <header class="head">
      <h1 class="headline">{t("Gib mir eure Kundenliste.", "Give me your customer list.")}</h1>
      <p class="lead">{t("So, wie sie ist. Ich finde heraus, was in welcher Spalte steht, erkenne, wen ihr schon habt, und zeige dir, was daraus wird. Erst wenn du Ja sagst, kommt etwas dazu.", "Just as it is. I work out what each column holds, see whom you have already and show you what will come of it. Nothing is added until you say yes.")}</p>
    </header>
    {#if file && !doing.fault}
      <section class="card reading" aria-busy="true"><Mascot mood="think" size={64} ring /><p class="t-title" role="status">{t("Ich lese …", "Reading …")}</p></section>
    {:else}
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
      <section class="card">
        <Drop
          title={t("Liste, Kontakte oder Visitenkarte hierher", "A list, contacts or a business card, right here")}
          says={t("Excel, CSV, Kontakte vom Handy, ein Export aus Outlook, Google, HubSpot, Pipedrive oder Lexware, oder das Foto einer Visitenkarte.", "Excel, CSV, contacts from a phone, an export of Outlook, Google, HubSpot, Pipedrive or Lexware, or the photo of a business card.")}
          accept=".xlsx,.xls,.ods,.csv,.tsv,.txt,.vcf,.pdf,image/*"
          busy={t("Ich lese", "Reading")}
          rows={t("Oder Zeilen aus einer Tabelle, oder eine Signatur aus einer Mail, hier einfügen", "Or paste rows from a table, or a signature from a mail, here")}
          sample={t("Firma\tAnsprechpartner\tE-Mail\tTelefon", "Company\tContact\tEmail\tPhone")}
          {read}
        >
          {#if me.demo}<p>{t("Keine zur Hand? ", "None at hand? ")}<button class="lk" onclick={() => doing.do(sample, true)}>{t("Nimm unsere Beispielliste", "Take our sample list")}</button> {t("oder", "or")} <button class="lk" onclick={() => doing.do(sampleCard, true)}>{t("unsere Visitenkarte", "our business card")}</button>.</p>{/if}
          <details>
            <summary>{t("Wie komme ich an die Liste?", "How do I get the list?")}</summary>
            <dl>
              <div><dt>iPhone</dt><dd>{t("Kontakte öffnen, Listen, eine Liste gedrückt halten, Exportieren", "Open Contacts, Lists, press and hold a list, Export")}</dd></div>
              <div><dt>Android, Google</dt><dd>{t("contacts.google.com, Exportieren, als CSV", "contacts.google.com, Export, as CSV")}</dd></div>
              <div><dt>Outlook</dt><dd>{t("Personen, Kontakte verwalten, Kontakte exportieren", "People, Manage contacts, Export contacts")}</dd></div>
              <div><dt>HubSpot, Pipedrive</dt><dd>{t("In der Übersicht der Kontakte oder Deals: Exportieren", "In the overview of contacts or deals: Export")}</dd></div>
              <div><dt>Lexware, sevdesk</dt><dd>{t("Kontakte oder Kunden, Exportieren, als CSV oder Excel", "Contacts or customers, Export, as CSV or Excel")}</dd></div>
            </dl>
          </details>
        </Drop>
      </section>
    {/if}
  {:else if card}
    {@const c = samples[0]}
    <header class="head">
      <h1 class="headline">{one.person && one.company ? t(`${one.person} von ${one.company}.`, `${one.person} of ${one.company}.`) : `${one.person || one.company}.`}</h1>
      <p class="lead">
        {#if c?.known}{#if p.people}{t(`${c.known} kennt ihr schon. ${one.person} kommt dort dazu.`, `You know ${c.known} already. ${one.person} is added there.`)}{:else if c.fills.length}{t(`Steht schon hier. Neu ist: ${list(c.fills)}.`, `Is here already. New: ${list(c.fills)}.`)}{:else}{t("Steht schon genau so hier.", "Is here already, just like this.")}{/if}
        {:else}{one.person && one.company ? t("Beide sind neu hier.", "Both are new here.") : t("Noch nicht hier.", "Not here yet.")}{/if}
      </p>
      <div class="acts"><button class="b p l" disabled={taking.now} onclick={take}>{taking.now ? t("Ich trage ein …", "Adding …") : t("Eintragen", "Add")}</button><button class="b l" onclick={other}>{t("Etwas anderes nehmen", "Take something else")}</button></div>
      {#if taking.fault}<Fault fault={taking.fault} small />{/if}
    </header>
    <div class="grid2">
      <section class="card stack">
        {#if fix}
          <label class="field"><span>{t("Name", "Name")}</span><input bind:value={one.person} /></label>
          <label class="field"><span>{t("Aufgabe", "Role")}</span><input bind:value={one.role} /></label>
          <label class="field"><span>{t("Firma", "Company")}</span><input bind:value={one.company} /></label>
          <label class="field"><span>{t("Mail", "Mail")}</span><input inputmode="email" bind:value={mails} /></label>
          <div class="two"><label class="field"><span>{t("Telefon", "Phone")}</span><input inputmode="tel" bind:value={one.phone} /></label><label class="field"><span>{t("Mobil", "Mobile")}</span><input inputmode="tel" bind:value={one.mobile} /></label></div>
          <label class="field"><span>{t("Webseite", "Website")}</span><input bind:value={one.website} /></label>
          <label class="field"><span>{t("Straße", "Street")}</span><input bind:value={one.street} /></label>
          <div class="two"><label class="field"><span>{t("PLZ", "Postal code")}</span><input bind:value={one.zip} /></label><label class="field"><span>{t("Ort", "Town")}</span><input bind:value={one.city} /></label></div>
        {:else if c}
          <h2 class="vh">{t("So steht es dann hier", "This is how it will be here")}</h2>
          <Likeness {c} />
          <button class="lk left" onclick={() => (fix = true)}>{t("Etwas stimmt nicht", "Something is not right")}</button>
        {/if}
        <label class="field"><span>{t("Worüber habt ihr gesprochen? Wenn du magst.", "What did you talk about? If you like.")}</span><textarea class="low" bind:value={one.note} placeholder={t("Auf der Messe, sie suchen einen neuen Lieferanten", "At the fair, they look for a new supplier")}></textarea></label>
      </section>
      {#if p.picture && p.fileId}<section class="card flat"><img src={fileURL(p.fileId)} alt={t("Was du mir gegeben hast", "What you gave me")} /></section>{/if}
    </div>
  {:else}
    <header class="head">
      {#if p.fileId}<p class="eyebrow">{p.name}</p>{/if}
      <h1 class="headline">
        {#if news.length}{t(`${list(news)} ${news.length === 1 && (firms === 1 || p.people === 1) ? "kommt" : "kommen"} dazu.`, `${list(news)} ${news.length === 1 && (firms === 1 || p.people === 1) ? "is" : "are"} new.`)}
        {:else if p.filled}{t(`Ihr kennt sie alle. Bei ${num(p.filled)} ergänze ich etwas.`, `You know them all. For ${num(p.filled)} I add something.`)}
        {:else if p.known}{t("Hier steht nichts Neues.", "There is nothing new in here.")}
        {:else}{t("Darin finde ich niemanden.", "I find nobody in this.")}{/if}
      </h1>
      <p class="lead">
        {#if more.length}{t(`Mit ${list(more)}.`, `With ${list(more)}.`)}{/if}
        {#if p.known && news.length}{t(`${p.known === 1 ? "Einer aus der Liste ist" : `${num(p.known)} aus der Liste sind`} schon hier${p.filled ? `, bei ${num(p.filled)} fülle ich Lücken. Überschrieben wird nichts.` : "."}`, `${p.known === 1 ? "One of the list is" : `${num(p.known)} of the list are`} here already${p.filled ? `, for ${num(p.filled)} I fill gaps. Nothing is written over.` : "."}`)}{/if}
        {#if p.objections}{t(`${p.objections === 1 ? "Einer möchte" : `${num(p.objections)} möchten`} keine Werbung, das bleibt so.`, `${p.objections === 1 ? "One wants" : `${num(p.objections)} want`} no advertising, and it stays that way.`)}{/if}
        {#if !news.length && !p.filled && !p.known}{t("Ich brauche eine Spalte mit Namen von Firmen oder Menschen. Zeig mir, welche es ist.", "I need a column with names of companies or people. Show me which one it is.")}{/if}
      </p>
      <div class="acts">
        {#if nothing && !p.known}<button class="b p l" onclick={() => (columns = true)}>{t("Spalten ansehen", "See the columns")}</button>
        {:else if !nothing}<button class="b p l" disabled={taking.now || doing.now} onclick={take}>{taking.now ? t("Ich trage sie ein …", "Adding them …") : t("Übernehmen", "Take them in")}</button>{/if}
        <button class="b l" disabled={taking.now} onclick={other}>{t("Andere Liste nehmen", "Take another list")}</button>
      </div>
      {#if taking.fault ?? doing.fault}<Fault fault={(taking.fault ?? doing.fault)!} small />{/if}
    </header>

    {#if (p.companies || p.known) && p.companies + p.known + out > 3}
      <section class="card">
        <Field fresh={p.companies} known={p.known} {out} />
        <ul class="key">
          {#if p.companies}<li><i class="f"></i><b>{num(p.companies)}</b> {p.companies === 1 ? t("neuer Eintrag", "new entry") : t("neue Einträge", "new entries")}</li>{/if}
          {#if p.known}<li><i class="k"></i><b>{num(p.known)}</b> {t("schon hier", "here already")}</li>{/if}
          {#if out}<li><i class="o"></i><b>{num(out)}</b> {out === 1 ? t("Zeile bleibt draußen", "row stays out") : t("Zeilen bleiben draußen", "rows stay out")}</li>{/if}
        </ul>
      </section>
    {/if}

    <div class="grid2">
      {#if samples.length}
        {@const c = samples[Math.min(nth, samples.length - 1)]!}
        <section class="card">
          <h2 class="ct"><Icon name="eye" />{t("So sieht das dann aus", "This is how it will look")}
            {#if samples.length > 1}<span class="end acts"><button class="b round sm" aria-label={t("Voriges Beispiel", "Previous example")} disabled={!nth} onclick={() => nth--}><Icon name="back" size={14} /></button><button class="b round sm" aria-label={t("Nächstes Beispiel", "Next example")} disabled={nth >= samples.length - 1} onclick={() => nth++}><Icon name="arrow" size={14} /></button></span>{/if}
          </h2>
          <div aria-live="polite"><Likeness {c} /></div>
          {#if p.columns.length}<p class="wrong"><button class="lk" onclick={() => (columns = true)}>{t("Etwas steht an der falschen Stelle", "Something is in the wrong place")}</button></p>{/if}
        </section>
      {/if}
      <div class="stack">
        {#if (p.askCustomers && !nothing) || p.askAlone}
          <section class="card stack ask">
            <h2 class="vh">{t("Was ich angenommen habe", "What I assumed")}</h2>
            {#if p.askCustomers && !nothing}
              <div class="q"><span><b id="cust">{t("Das sind eure Kunden", "These are your customers")}</b><small>{p.said || t("Die Liste sagt nichts dazu.", "The list does not say.")} {p.customers ? t("Wer gekauft hat, darf auch per Mail von ähnlichen Angeboten hören.", "Whoever has bought may hear of similar offers by mail.") : t("Solange das aus ist, schreibe ich ihnen keine Werbung per Mail.", "While this is off, I write them no advertising by mail.")}</small></span><button class="sw" role="switch" aria-checked={p.customers} aria-labelledby="cust" disabled={doing.now} onclick={() => again({ customers: !p!.customers })}></button></div>
            {/if}
            {#if p.askAlone}
              <div class="q"><span><b id="alone">{t("Auch Menschen ohne Firma", "People without a company too")}</b><small>{p.withAlone ? t("Jeder von ihnen wird ein eigener Kunde.", "Each of them becomes a customer of their own.") : t("In einem Adressbuch sind das meist Freunde und Familie. Sie bleiben draußen.", "In an address book these are mostly friends and family. They stay out.")}</small></span><button class="sw" role="switch" aria-checked={!!p.withAlone} aria-labelledby="alone" disabled={doing.now} onclick={() => again({ alone: !p!.withAlone })}></button></div>
            {/if}
          </section>
        {/if}
        {#if asked.length}
          <section class="card">
            <h2 class="ct"><Icon name="files" />{t("Sind das dieselben?", "Are these the same?")}</h2>
            <div class="stack">
              {#each asked as u (u.line)}
                <div class="pair">
                  <p><b>{u.name}</b> {t("aus der Liste und", "from the list and")} <b>{u.known}</b> {t("hier", "here")}<small>{u.why}{u.city ? `, ${u.city}` : ""}</small></p>
                  <div class="seg" role="radiogroup" aria-label={t(`${u.name} und ${u.known}`, `${u.name} and ${u.known}`)}>
                    <button role="radio" aria-checked={!same(u.line)} disabled={doing.now} onclick={() => setSame(u.line, 0)}>{t("Zwei", "Two")}</button>
                    <button role="radio" aria-checked={!!same(u.line)} disabled={doing.now} onclick={() => setSame(u.line, u.companyId!)}>{t("Dieselbe", "The same")}</button>
                  </div>
                </div>
              {/each}
            </div>
          </section>
        {/if}
        {#if p.examples.length && p.old.length}
          <section class="card">
            <h2 class="ct"><Icon name="check" />{t("Schon hier", "Here already")}</h2>
            {#each [p.old.filter((x) => x.fills.length), p.old.filter((x) => !x.fills.length)] as part, i (i)}
              {#if part.length}
                <details open={!i && part.length < 5}>
                  <summary>{i ? t(`${num(part.length)} bleiben, wie sie sind`, `${num(part.length)} stay as they are`) : t(`${num(p.filled)} bekommen etwas dazu`, `${num(p.filled)} get something`)}</summary>
                  <ul class="old">{#each part as x (x.line)}<li><a class="lk" href="/companies/{x.companyId}">{x.known}</a>{#if x.fills.length}<small>{list(x.fills)}</small>{/if}</li>{/each}</ul>
                </details>
              {/if}
            {/each}
          </section>
        {/if}
        {#if p.out.length || p.unreadN || p.hints.length || p.unproven}
          <section class="card">
            <h2 class="ct"><Icon name="info" />{t("Was du wissen solltest", "What you should know")}</h2>
            {#each p.out as o (o.code)}
              <details>
                <summary><b>{num(o.n)}</b> {o.why}</summary>
                <ul class="old">{#each o.names as n, i (i)}<li>{n || "–"}<small>{t(`Zeile ${o.lines[i]}`, `Row ${o.lines[i]}`)}</small></li>{/each}{#if o.n > o.names.length}<li class="mute">{t(`und ${num(o.n - o.names.length)} weitere`, `and ${num(o.n - o.names.length)} more`)}</li>{/if}</ul>
              </details>
            {/each}
            {#if p.unreadN}
              <details>
                <summary><b>{num(p.unreadN)}</b> {p.unreadN === 1 ? t("Angabe konnte ich nicht lesen", "detail I could not read") : t("Angaben konnte ich nicht lesen", "details I could not read")}</summary>
                <p class="t2 small">{t("Nur sie fehlen dann, alles andere aus der Zeile kommt mit.", "Only they are missing then, everything else of the row comes along.")}</p>
                <ul class="old">{#each p.unread as u, i (i)}<li>„{u.said}“<small>{t(`Zeile ${u.line}, ${u.column}`, `Row ${u.line}, ${u.column}`)}</small></li>{/each}</ul>
              </details>
            {/if}
            {#if p.unproven}<p class="hint">{t(`Bei ${num(p.unproven)} steht ein Ja zu Werbung, aber nicht, wann und wie sie es gegeben haben. Ich merke es mir, als Erlaubnis zählt es nicht.`, `For ${num(p.unproven)} there is a yes to advertising, but not when and how they gave it. I keep it in mind, it does not count as permission.`)}</p>{/if}
            {#each p.hints as h, i (i)}<p class="hint">{h}</p>{/each}
          </section>
        {/if}
      </div>
    </div>
  {/if}
</div>
{#if columns && p}<Columns {p} busy={doing.now} set={(n, is) => void again({ columns: [...(given?.columns ?? []).filter((c) => c.n !== n), { n, is }] })} sheet={(s) => void again({ sheet: s, columns: [], same: [] })} onclose={() => (columns = false)} />{/if}

<style>
  .reading,
  .over {
    display: grid;
    justify-items: center;
    gap: 16px;
    text-align: center;
  }
  .reading {
    padding: 64px var(--s5);
  }
  .over {
    max-width: 680px;
    margin: 0 auto;
    padding-top: clamp(0px, 6vh, 80px);
  }
  .next {
    display: grid;
    gap: 16px;
    justify-items: start;
    width: 100%;
    margin-top: 16px;
    text-align: left;
  }
  .next p {
    display: grid;
    gap: 6px;
    line-height: 1.5;
  }
  .mid {
    justify-content: center;
  }
  .head .acts {
    margin-top: 12px;
  }
  .key {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 24px;
    margin: 16px 0 0;
    padding: 0;
    list-style: none;
  }
  .key i {
    display: inline-block;
    width: 10px;
    height: 10px;
    margin-right: 8px;
    border-radius: 50%;
    background: linear-gradient(135deg, var(--g1), var(--g2));
  }
  .key .k {
    background: none;
    box-shadow: inset 0 0 0 1.5px var(--ink);
  }
  .key .o {
    background: var(--edge);
    opacity: 0.6;
    scale: 0.7;
  }
  .q {
    display: flex;
    align-items: center;
    gap: 20px;
  }
  .q > span {
    flex: 1;
    min-width: 0;
  }
  .ask {
    gap: 20px;
  }
  b {
    font-weight: 600;
  }
  small {
    display: block;
    margin-top: 2px;
    color: var(--mute);
    font-size: var(--t-sm);
    line-height: 1.45;
  }
  .pair {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 10px 20px;
  }
  .pair p {
    flex: 1 1 220px;
    min-width: 0;
  }
  summary {
    padding: 8px 0;
    cursor: pointer;
  }
  .old {
    display: grid;
    gap: 8px;
    margin: 4px 0 12px;
    padding: 0 0 0 18px;
    list-style: none;
  }
  .old li {
    overflow-wrap: anywhere;
  }
  .hint {
    padding: 8px 0;
    color: var(--t2);
    line-height: 1.5;
  }
  .wrong {
    margin-top: 18px;
  }
  .page button.lk {
    padding: 0;
    border: 0;
    background: none;
    text-align: left;
  }
  .left {
    justify-self: start;
  }
  .two {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--s3);
  }
  /* On a card whose light may lie right behind a field, its edge needs a little more. */
  .field :is(input, textarea) {
    box-shadow: inset 0 0 0 1px color-mix(in oklch, var(--edge) 80%, var(--ink));
  }
  .field .low {
    min-height: 64px;
  }
  img {
    width: 100%;
    max-height: 480px;
    border-radius: var(--r-card);
    object-fit: contain;
    object-position: top;
  }
  dl {
    display: grid;
    gap: 10px;
    margin: 8px 0 0;
  }
  dl div {
    display: grid;
    gap: 2px;
  }
  dt {
    color: var(--ink);
    font-weight: 500;
  }
  dd {
    margin: 0;
  }
</style>
