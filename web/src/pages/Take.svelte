<script lang="ts">
  // The customers a company already has, all at once: one gives the list, or all files of an old CRM, sees
  // what will come of it as a picture, says yes. A business card or a signature goes the same way, for one
  // person.
  import { at, data, Doing, fileOf, fileURL, go, lastAct, list, net, num, t, tell, undo, upload, type Me } from "@cell/app";
  import Drop from "@cell/app/Drop.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { untrack } from "svelte";
  import { api, some, type Given, type Preview } from "../api";
  import { lists, taken } from "../bring";
  import { along, come, who } from "../lists";
  import AddressBook from "../parts/AddressBook.svelte";
  import Assumed from "../parts/Assumed.svelte";
  import Columns from "../parts/Columns.svelte";
  import Field from "../parts/Field.svelte";
  import Likeness from "../parts/Likeness.svelte";
  import ListFiles from "../parts/ListFiles.svelte";
  import Taken from "../parts/Taken.svelte";
  import Totals from "../parts/Totals.svelte";
  let { me }: { me: Me } = $props();

  type In = NonNullable<Parameters<typeof api.readContacts>[0]>;
  /** What a person put right in one file. */
  type One = NonNullable<In["files"]>[number];
  let given = $state.raw<In>(), p = $state.raw<Preview>(), done = $state.raw<Awaited<ReturnType<typeof api.takeInContacts>> & { act: number }>();
  let nth = $state(0), columns = $state<number>(), fix = $state(false), one = $state<Given>({}), mails = $state("");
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
  const of = (ids: number[]): In => (ids.length > 1 ? { files: ids.map((fileId) => ({ fileId })) } : { fileId: ids[0] });
  /** The same, in one of the files. Rows that were pasted are none. */
  const inFile = (id: number | undefined, change: (was: One) => Partial<One>): Partial<In> => (given?.files ? { files: given.files.map((f) => (f.fileId === id ? { ...f, ...change(f) } : f)) } : change(given ?? {}));
  const put = async (files: File[]) => {
    const ids: number[] = [];
    for (const f of files) ids.push((await upload(f)).id);
    return ids;
  };
  const read = async (from: { file?: File; files?: File[]; words?: string }) => look(from.file ? of(await put(from.files ?? [from.file])) : { text: from.words });
  const add = (files: File[]) => doing.do(async () => look({ ...given, fileId: undefined, columns: undefined, sheet: undefined, same: undefined, files: [...(given?.files ?? [{ fileId: given?.fileId, columns: given?.columns, sheet: given?.sheet, same: given?.same }]), ...(await put(files)).map((fileId) => ({ fileId }))] }), true);

  // Files from the line below or a link of the agent: each once, and once more when the network is back.
  let handed = $state.raw(taken()); // picked where they came from, before this page was there
  const first = () => void doing.do(() => read({ file: handed[0], files: handed }), true);
  untrack(() => handed.length && first());
  const file = $derived(at.query.get("file") ?? "");
  const reads = $derived((!!file || handed.length > 0) && !doing.fault);
  const ids = $derived(file.split(",").map(Number).filter(Boolean));
  const photo = data(async () => (ids.length === 1 ? /^image\//.test((await fileOf(ids[0]!)).mime) : false), []);
  const start = () => void doing.do(() => look(of(ids)), true);
  $effect(() => {
    if (file) untrack(() => given || start());
  });
  $effect(() => {
    if (!net.away) untrack(() => file && !given && doing.fault?.code === "away" && start());
  });
  /** Whether the same once more can end differently. */
  const twice = $derived(!!doing.fault && (!doing.fault.status || doing.fault.status === 429 || doing.fault.status >= 500));
  const other = () => {
    given = p = done = undefined;
    handed = [];
    doing.fault = taking.fault = undefined;
    fix = false;
    if (file) void go("/list", true);
  };

  const card = $derived(p?.entries?.length === 1);
  const fresh = $derived(p ? who(p, p.customers) : []);
  const more = $derived(p ? along(p, true) : []);
  const nothing = $derived(!!p && !fresh.length && !more.length && !p.filled && !p.moved);
  // One light is one customer: rows of an export that are none do not count among them.
  const out = $derived((p?.files.length ?? 0) > 1 ? 0 : (p?.out ?? []).reduce((n, o) => n + o.n, 0));
  const samples = $derived(p ? (p.examples.length ? p.examples : p.old) : []);
  const why = $derived(p ? p.out.filter((o) => o.code !== "alone" || !p!.private.length) : []);
  const whole = $derived((p?.files.length ?? 0) > 1 || !!p?.from);
  type Pair = Preview["unsure"][number];
  const where = (x: { fileId?: number; line: number }) => `${x.fileId ?? 0}/${x.line}`;
  const same = (u: Pair) => (given?.files?.find((f) => f.fileId === u.fileId) ?? given)?.same?.find((x) => x.line === u.line)?.companyId ?? 0;
  const setSame = (u: Pair, companyId: number) => again(inFile(u.fileId, (f) => ({ same: [...(f.same ?? []).filter((x) => x.line !== u.line), ...(companyId ? [{ line: u.line, companyId }] : [])] })));
  // Once someone says yes to a pair it is no longer unsure and would vanish: what was asked stays to be changed.
  let asked = $state.raw<Pair[]>([]);
  $effect(() => {
    const u = p?.unsure ?? [];
    untrack(() => (asked = p ? [...asked, ...u.filter((x) => !asked.some((y) => where(y) === where(x)))] : []));
  });
  const row = (x: { fileId?: number; line: number }) => t(`Zeile ${x.line}`, `Row ${x.line}`) + (p!.files.length > 1 ? `, ${p!.files.find((f) => f.fileId === x.fileId)?.name}` : "");

  const take = () =>
    taking.do(async () => {
      if (card) {
        const r = await api.takeInContacts({ entries: [{ ...one, mails: mails.split(/[,;\s]+/).filter(Boolean) }], fileId: given?.fileId });
        tell(one.person ? t(`${one.person} steht jetzt bei ${r.name}.`, `${one.person} is at ${r.name} now.`) : t(`${r.name} ist eingetragen.`, `${r.name} is added.`), { undo: true });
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
  {#if done && p}
    <Taken r={done} {p} {back} {other} />
  {:else if !p}
    <header class="head">
      <h1 class="headline">{photo.value ? (!doing.fault ? t("Ich lese die Karte.", "I am reading the card.") : doing.fault.code === "away" ? t("Die Karte wartet hier.", "The card waits here.") : t("Die Visitenkarte.", "The business card.")) : reads ? t("Ich lese eure Liste.", "I am reading your list.") : t("Gib mir eure Kundenliste.", "Give me your customer list.")}</h1>
      {#if !reads && !(file && photo.value)}<p class="lead">{t("So, wie sie ist. Ich finde heraus, was in welcher Spalte steht, erkenne, wen ihr schon habt, und zeige dir, was daraus wird. Erst wenn du Ja sagst, kommt etwas dazu.", "Just as it is. I will work out what each column holds, see who is here already and show you what comes of it. Nothing is added until you say yes.")}</p>{/if}
    </header>
    {#if reads}
      <section class="card reading" aria-busy="true"><Mascot mood="think" size={64} ring /><p class="t-title" role="status">{t("Ich lese …", "Reading …")}</p></section>
    {:else if file && photo.value}
      <div class="grid2">
        <section class="card">
          <Fault fault={doing.fault!} again={twice ? start : undefined}><button class="b" class:p={!twice} onclick={other}>{t("Etwas anderes nehmen", "Try something else")}</button></Fault>
          {#if doing.fault?.code === "away"}<p class="hint">{t("Das Foto bleibt auf diesem Gerät. Sobald das Netz zurück ist, lese ich es von selbst.", "The photo stays on this device. I will read it as soon as you are back online.")}</p>{/if}
        </section>
        <section class="card flat"><img src={fileURL(ids[0]!)} alt={t("Was du mir gegeben hast", "What you gave me")} /></section>
      </div>
    {:else}
      {#if doing.fault}<Fault fault={doing.fault} small again={!twice ? undefined : file ? start : handed.length ? first : undefined} />{/if}
      <section class="card">
        <Drop
          many
          title={t("Liste, Kontakte oder Visitenkarte hierher", "A list, contacts or a business card, right here")}
          says={t("Excel, CSV, Kontakte vom Handy, Outlook, Google oder Lexware, oder das Foto einer Visitenkarte. Aus Pipedrive, HubSpot oder einem anderen CRM: alle Dateien auf einmal, ich lese sie zusammen.", "Excel, CSV, contacts from a phone, Outlook, Google or Lexware, or the photo of a business card. From Pipedrive, HubSpot or another CRM: all files at once, I read them together.")}
          accept={lists}
          busy={t("Ich lese", "Reading")}
          rows={t("Oder Zeilen aus einer Tabelle, oder eine Signatur aus einer Mail, hier einfügen", "Or paste rows from a table here, or a signature from an email")}
          sample={t("Firma\tAnsprechpartner\tE-Mail\tTelefon", "Company\tContact\tEmail\tPhone")}
          {read}
        >
          {#if me.demo}<p>{t("Keine zur Hand? ", "Nothing to hand? ")}<button class="lk" onclick={() => doing.do(sample, true)}>{t("Nimm unsere Beispielliste", "Take our sample list")}</button> {t("oder", "or")} <button class="lk" onclick={() => doing.do(sampleCard, true)}>{t("unsere Visitenkarte", "our business card")}</button>.</p>{/if}
          <details>
            <summary>{t("Wie komme ich an die Liste?", "How do I get the list?")}</summary>
            <dl>
              <div><dt>iPhone</dt><dd>{t("Kontakte öffnen, Listen, eine Liste gedrückt halten, Exportieren", "Open Contacts, Lists, press and hold a list, Export")}</dd></div>
              <div><dt>Android, Google</dt><dd>{t("contacts.google.com, Exportieren, als CSV", "contacts.google.com, Export, as CSV")}</dd></div>
              <div><dt>Outlook</dt><dd>{t("Personen, Kontakte verwalten, Kontakte exportieren", "People, Manage contacts, Export contacts")}</dd></div>
              <div><dt>HubSpot, Pipedrive</dt><dd>{t("Firmen, Personen, Deals, Aktivitäten und Notizen je für sich exportieren, dann alle Dateien zusammen hierher", "Export companies, people, deals, activities and notes one by one, then bring all files here together")}</dd></div>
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
        {#if c?.known}{#if p.people}{t(`${c.known} kennt ihr schon. ${one.person} kommt dort dazu.`, `You already know ${c.known}. ${one.person} is added there.`)}{:else if c.fills.length}{t(`Steht schon hier. Neu ist: ${list(c.fills)}.`, `Already here. New: ${list(c.fills)}.`)}{:else}{t("Steht schon genau so hier.", "Already here, exactly like this.")}{/if}
        {:else}{one.person && one.company ? t("Beide sind neu hier.", "Both are new here.") : t("Noch nicht hier.", "Not here yet.")}{/if}
      </p>
      <div class="acts"><button class="b p l" disabled={taking.now} onclick={take}>{taking.now ? t("Ich trage ein …", "Adding …") : t("Eintragen", "Add")}</button><button class="b l" onclick={other}>{t("Etwas anderes nehmen", "Try something else")}</button></div>
      {#if taking.fault}<Fault fault={taking.fault} small />{/if}
    </header>
    <div class="grid2">
      <section class="card stack">
        {#if fix}
          <label class="field"><span>{t("Name", "Name")}</span><input bind:value={one.person} /></label>
          <label class="field"><span>{t("Aufgabe", "Role")}</span><input bind:value={one.role} /></label>
          <label class="field"><span>{t("Firma", "Company")}</span><input bind:value={one.company} /></label>
          <label class="field"><span>{t("Mail", "Email")}</span><input inputmode="email" bind:value={mails} /></label>
          <div class="two"><label class="field"><span>{t("Telefon", "Phone")}</span><input inputmode="tel" bind:value={one.phone} /></label><label class="field"><span>{t("Mobil", "Mobile")}</span><input inputmode="tel" bind:value={one.mobile} /></label></div>
          <label class="field"><span>{t("Webseite", "Website")}</span><input bind:value={one.website} /></label>
          <label class="field"><span>{t("Straße", "Street")}</span><input bind:value={one.street} /></label>
          <div class="two"><label class="field"><span>{t("PLZ", "Postal code")}</span><input bind:value={one.zip} /></label><label class="field"><span>{t("Ort", "Town")}</span><input bind:value={one.city} /></label></div>
        {:else if c}
          <h2 class="vh">{t("So steht es dann hier", "This is how it will be here")}</h2>
          <Likeness {c} />
          <button class="lk left" onclick={() => (fix = true)}>{t("Etwas stimmt nicht", "Something is not right")}</button>
        {/if}
        <label class="field"><span>{t("Worüber habt ihr gesprochen? Wenn du magst.", "What did you talk about? If you like.")}</span><textarea class="low" bind:value={one.note} placeholder={t("Auf der Messe, sie suchen einen neuen Lieferanten", "At the trade fair, they are looking for a new supplier")}></textarea></label>
      </section>
      {#if p.picture && given?.fileId}<section class="card flat"><img src={fileURL(given.fileId)} alt={t("Was du mir gegeben hast", "What you gave me")} /></section>{/if}
    </div>
  {:else}
    <header class="head">
      {#if given?.fileId || given?.files}<p class="eyebrow">{p.files.length > 1 && p.from ? t(`Aus ${p.from}`, `From ${p.from}`) : p.name}</p>{/if}
      <h1 class="headline">
        {#if fresh.length}{come(fresh)}
        {:else if more.length || p.moved || p.filled}{t("Ihr kennt sie alle.", "You know them all.")}
        {:else if p.known}{t("Hier steht nichts Neues.", "There is nothing new in here.")}
        {:else}{t("Darin finde ich niemanden.", "I cannot find anybody in this.")}{/if}
      </h1>
      <p class="lead">
        {#if more.length}{fresh.length ? t(`Mit ${list(more)}.`, `With ${list(more)}.`) : t(`Neu dabei: ${list(along(p))}.`, `New: ${list(along(p))}.`)}{/if}
        {#if p.moved}{t(p.moved === 1 ? "Ein Geschäft ist weiter als hier." : `${num(p.moved)} Geschäfte sind weiter als hier.`, p.moved === 1 ? "One deal has gone further than here." : `${num(p.moved)} deals have gone further than here.`)}{/if}
        {#if p.known && fresh.length}{t(`${p.known === 1 ? "Einer aus der Liste ist" : `${num(p.known)} aus der Liste sind`} schon hier${p.filled ? `, ${p.filled === p.known ? "dort" : `bei ${num(p.filled)}`} fülle ich Lücken. Überschrieben wird nichts.` : "."}`, `${p.known === 1 ? "One from the list is" : `${num(p.known)} from the list are`} already here${p.filled ? `, and I fill gaps ${p.filled === p.known ? "there" : `for ${num(p.filled)}`}. Nothing is overwritten.` : "."}`)}
        {:else if p.filled && !more.length && !p.moved}{t(`Bei ${num(p.filled)} ergänze ich etwas. Überschrieben wird nichts.`, `I will add something to ${num(p.filled)}. Nothing is overwritten.`)}{:else if !nothing && !fresh.length}{t("Was ihr hier geändert habt, bleibt.", "What you changed here stays.")}{/if}
        {#if p.objections}{t(`${p.objections === 1 ? "Einer möchte" : `${num(p.objections)} möchten`} keine Werbung, das bleibt so.`, `${p.objections === 1 ? "One wants" : `${num(p.objections)} want`} no advertising, and it stays that way.`)}{/if}
        {#if nothing && !p.known}{t("Ich brauche eine Spalte mit Namen von Firmen oder Menschen. Zeig mir, welche es ist.", "I need a column with the names of companies or people. Show me which one it is.")}{/if}
      </p>
      <div class="acts">
        {#if nothing && !p.known}<button class="b p l" onclick={() => (columns = 0)}>{t("Spalten ansehen", "See the columns")}</button>
        {:else if !nothing}<button class="b p l" disabled={taking.now || doing.now} onclick={take}>{taking.now ? t("Ich trage alles ein …", "Adding it all …") : t("Übernehmen", "Take them in")}</button>{/if}
        <button class="b l" disabled={taking.now} onclick={other}>{t("Andere Liste nehmen", "Take another list")}</button>
      </div>
      {#if taking.fault ?? doing.fault}<Fault fault={(taking.fault ?? doing.fault)!} small />{/if}
    </header>

    {#if (p.companies || p.known) && p.companies + p.known + out > 3}
      <section class="card">
        <Field fresh={p.companies} known={p.known} {out} />
        <ul class="key">
          {#if p.companies}<li><i class="f"></i>{t(`${list(fresh)} neu`, `${list(fresh)} new`)}</li>{/if}
          {#if p.known}<li><i class="k"></i>{num(p.known)} {t("schon hier", "here already")}</li>{/if}
          {#if out}<li><i class="o"></i>{num(out)} {out === 1 ? t("bleibt draußen", "stays out") : t("bleiben draußen", "stay out")}</li>{/if}
        </ul>
      </section>
    {/if}

    <div class="grid2">
      {#if samples.length}
        {@const c = samples[Math.min(nth, samples.length - 1)]!}
        <section class="card">
          <h2 class="ct"><Icon name="eye" />{nothing ? t("So steht es in der Liste", "This is what the list says") : t("So sieht das dann aus", "This is how it will look")}
            {#if samples.length > 1}<span class="end acts"><button class="b round sm" aria-label={t("Voriges Beispiel", "Previous example")} disabled={!nth} onclick={() => nth--}><Icon name="back" size={14} /></button><button class="b round sm" aria-label={t("Nächstes Beispiel", "Next example")} disabled={nth >= samples.length - 1} onclick={() => nth++}><Icon name="arrow" size={14} /></button></span>{/if}
          </h2>
          <div aria-live="polite"><Likeness {c} /></div>
          {#if p.files.some((f) => f.columns.length)}<p class="wrong"><button class="lk" onclick={() => (columns = Math.max(0, p!.files.findIndex((f) => f.fileId === c.fileId)))}>{t("Etwas steht an der falschen Stelle", "Something is in the wrong place")}</button></p>{/if}
        </section>
      {/if}
      <div class="stack">
        {#if p.sums}
          <section class="card">
            <h2 class="ct"><Icon name="card" />{p.from ? t(`Eure Geschäfte, zum Vergleichen mit ${p.from}`, `Your deals, to compare with ${p.from}`) : t("Eure Geschäfte in der Liste", "Your deals in the list")}</h2>
            <Totals s={p.sums} />
          </section>
        {/if}
        {#if (p.askCustomers && !nothing) || p.owners.length || p.per}<Assumed {p} {nothing} busy={doing.now} set={again} />{/if}
        {#if p.private.length}
          <AddressBook {p} all={(alone) => void again({ alone, ...(given?.files ? { files: given.files.map((f) => ({ ...f, take: undefined, skip: undefined })) } : { take: undefined, skip: undefined }) })}
            set={(xs) => {
              const lines = (id: number | undefined, on: boolean) => xs.filter((x) => x.in === on && (x.fileId ?? 0) === (id ?? 0)).map((x) => x.line);
              void again(given?.files ? { files: given.files.map((f) => ({ ...f, take: lines(f.fileId, true), skip: lines(f.fileId, false) })) } : { take: lines(given?.fileId, true), skip: lines(given?.fileId, false) });
            }} />
        {/if}
        {#if whole}<ListFiles {p} busy={doing.now} open={(n) => (columns = n)} add={(files) => void add(files)} />{/if}
        {#if asked.length}
          <section class="card">
            <h2 class="ct"><Icon name="files" />{t("Sind das dieselben?", "Are these the same?")}</h2>
            <div class="stack">
              {#each asked as u (where(u))}
                <div class="pair">
                  <p><b>{u.name}</b> {t("aus der Liste und", "from the list and")} <b>{u.known}</b> {t("hier", "here")}<small>{u.why}{u.city ? `, ${u.city}` : ""}</small></p>
                  <div class="seg" role="radiogroup" aria-label={t(`${u.name} und ${u.known}`, `${u.name} and ${u.known}`)}>
                    <button role="radio" aria-checked={!same(u)} disabled={doing.now} onclick={() => setSame(u, 0)}>{t("Zwei", "Two")}</button>
                    <button role="radio" aria-checked={!!same(u)} disabled={doing.now} onclick={() => setSame(u, u.companyId!)}>{t("Dieselbe", "The same")}</button>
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
                  <summary>{i ? t(`${num(part.length)} bleiben, wie sie sind`, `${num(part.length)} stay as they are`) : t(`${num(p.filled)} bekommen etwas dazu`, `${num(p.filled)} get something new`)}</summary>
                  <ul class="old">{#each part as x (where(x))}<li><a class="lk" href="/companies/{x.companyId}">{x.known}</a>{#if x.fills.length}<small>{list(x.fills)}</small>{/if}</li>{/each}</ul>
                </details>
              {/if}
            {/each}
          </section>
        {/if}
        {#if why.length || p.unreadN || p.hints.length || p.unproven}
          <section class="card">
            <h2 class="ct"><Icon name="info" />{t("Was du wissen solltest", "What you should know")}</h2>
            {#each why as o (o.code)}
              <details>
                <summary><b>{num(o.n)}</b> {o.why}</summary>
                <ul class="old">{#each o.rows as r, i (i)}<li>{r.name || row(r)}{#if r.name}<small>{row(r)}</small>{/if}</li>{/each}{#if o.n > o.rows.length}<li class="mute">{t(`und ${num(o.n - o.rows.length)} weitere`, `and ${num(o.n - o.rows.length)} more`)}</li>{/if}</ul>
              </details>
            {/each}
            {#if p.unreadN}
              <details>
                <summary><b>{num(p.unreadN)}</b> {p.unreadN === 1 ? t("Angabe konnte ich nicht lesen", "detail I could not read") : t("Angaben konnte ich nicht lesen", "details I could not read")}</summary>
                <p class="t2 small">{t("Nur sie fehlen dann, alles andere aus der Zeile kommt mit.", "Only those are left out. Everything else in the row is taken in.")}</p>
                <ul class="old">{#each p.unread as u, i (i)}<li>{t(`„${u.said}“`, `“${u.said}”`)}{u.name ? t(` bei ${u.name}`, ` for ${u.name}`) : ""}<small>{t(`Zeile ${u.line}, ${u.column}`, `Row ${u.line}, ${u.column}`)}</small></li>{/each}</ul>
              </details>
            {/if}
            {#if p.unproven}<p class="hint">{t(`Bei ${num(p.unproven)} steht ein Ja zu Werbung, aber nicht, wann und wie sie es gegeben haben. Ich merke es mir, als Erlaubnis zählt es nicht.`, `For ${num(p.unproven)} the list says yes to advertising, but not when and how they agreed. I will keep that in mind, but it does not count as consent.`)}</p>{/if}
            {#each p.hints as h, i (i)}<p class="hint">{h}</p>{/each}
          </section>
        {/if}
      </div>
    </div>
  {/if}
</div>
{#if columns !== undefined && p}<Columns files={p.files} nth={columns} busy={doing.now} pick={(n) => (columns = n)} set={(id, n, is) => void again(inFile(id, (f) => ({ columns: [...(f.columns ?? []).filter((c) => c.n !== n), { n, is }] })))} sheet={(id, sheet) => void again(inFile(id, () => ({ sheet, columns: undefined, same: undefined })))} onclose={() => (columns = undefined)} />{/if}

<style>
  .reading {
    display: grid;
    justify-items: center;
    gap: 16px;
    padding: 64px var(--s5);
    text-align: center;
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
