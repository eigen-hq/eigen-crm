<script lang="ts">
  import { at, cards, lazy, pages, t, tableURL, tell, things, type Uploaded } from "@cell/app";
  import Frame from "@cell/app/Frame.svelte";
  import type { Hit } from "@cell/app";
  import Pages from "@cell/app/Pages.svelte";
  import Start from "@cell/app/Start.svelte";
  import { api } from "./api";
  import Asked from "./cards/Asked.svelte";
  import Booked from "./cards/Booked.svelte";
  import Door from "./cards/Door.svelte";
  import Forecast from "./cards/Forecast.svelte";
  import After from "./cards/After.svelte";
  import Consent from "./cards/Consent.svelte";
  import CustomerList from "./cards/List.svelte";
  import NewData from "./cards/NewData.svelte";
  import OwnPaper from "./cards/OwnPaper.svelte";
  import Brief from "./cards/Brief.svelte";
  import HandOver from "./cards/HandOver.svelte";
  import Left from "./cards/Left.svelte";
  import Double from "./cards/Double.svelte";
  import Mail from "./cards/Mail.svelte";
  import Offer from "./cards/Offer.svelte";
  import ManyDone from "./cards/ManyDone.svelte";
  import LongAgo from "./cards/LongAgo.svelte";
  import Silent from "./cards/Silent.svelte";
  import Step from "./cards/Step.svelte";
  import ToMany from "./cards/ToMany.svelte";
  import Tomorrow from "./cards/Tomorrow.svelte";
  import { calls, small, tel } from "./calls.svelte";
  import { ideas } from "./ideas";
  import { mine } from "./mine.svelte";
  import { fromQuery } from "./which";
  import CallAsk from "./parts/CallAsk.svelte";
  import Connect from "./parts/Connect.svelte";
  import Heard from "./parts/Heard.svelte";
  import Shell from "./Shell.svelte";
  import Today from "./pages/Today.svelte";

  const Lead = lazy(() => import("./pages/Lead.svelte"));
  pages({
    "/": Today,
    "/deals": lazy(() => import("./pages/Deals.svelte")),
    "/deals/past": lazy(() => import("./pages/DealsPast.svelte")),
    "/companies": lazy(() => import("./pages/Companies.svelte")),
    "/companies/:id": lazy(() => import("./pages/Company.svelte")),
    "/promises": lazy(() => import("./pages/Promises.svelte")),
    "/questions": lazy(() => import("./pages/Questions.svelte")),
    "/many": lazy(() => import("./pages/Many.svelte")),
    "/many/:id": lazy(() => import("./pages/ManyOne.svelte")),
    "/list": lazy(() => import("./pages/Take.svelte")),
    "/find": lazy(() => import("./pages/Find.svelte")),
    "/settings*": lazy(() => import("./pages/Settings.svelte")),
    "/example/*": lazy(() => import("./pages/Elsewhere.svelte")),
    "/moments/:id": Lead,
    "/people/:id": Lead,
  });

  const heard = { de: "Notiert. Den Rest lese ich heraus.", en: "Noted. I will work out the rest from it." };
  // Told in a hall or a car park: these may wait for a network, with what was spoken.
  type Told = { momentId: number; said?: string; off?: boolean; tapes?: { id: number }[] };
  const says = (m: Told) => !!m.said?.trim() || !!m.off || !!m.tapes?.length;
  const spoken = (m: Pick<Told, "tapes">) => (m.tapes?.length ? m.tapes.map((x) => x.id) : undefined);
  const told = (all: Told[]) => api.logMeetings({ meetings: all.map((m) => ({ momentId: m.momentId, said: m.said?.trim(), off: m.off, recordings: spoken(m) })) });
  const copy = (text: string) =>
    navigator.clipboard.writeText(text).then(
      () => tell(t("Kopiert.", "Copied.")),
      () => tell(t("Dein Browser lässt mich nicht kopieren. Markier den Text und kopier ihn selbst.", "Your browser does not let me copy. Mark the text and copy it yourself.")),
    );
  const firm = (x: { companyId?: number }, p: { ref?: string }) => Number(x.companyId || p.ref?.split("/")[1]);
  cards({
    sendMail: { card: Mail, yes: { de: "Senden", en: "Send" }, did: { de: "Geht in zehn Sekunden raus.", en: "Leaves in ten seconds." }, icon: "mail", later: true, ready: (x) => !x.missing?.length,
      first: (x) =>
        mine.known && !mine.boxes.length
          ? { label: t("Postfach verbinden und senden", "Connect a mailbox and send"), press: (yes) => (mine.wants = yes), or: { label: t("Text kopieren", "Copy the text"), icon: "copy", press: () => void copy([x.text, mine.below(x.bye)].filter(Boolean).join("\n\n")) } }
          : undefined },
    keepPaper: { card: OwnPaper, yes: { de: "Ja, dazulegen", en: "Yes, keep it" }, did: { de: "Liegt bei euren Unterlagen.", en: "It is with your documents." }, icon: "files" },
    sendToMany: { card: ToMany, yes: { de: "Senden", en: "Send" }, did: { de: "Es geht los. Die erste geht in zehn Sekunden raus.", en: "Here it goes. The first one leaves in ten seconds." }, icon: "mail", later: true, ready: (x) => !x.hold },
    manyHeld: { card: ToMany, yes: { de: "Weiter senden", en: "Keep sending" }, did: { de: "Es geht weiter.", en: "Sending again." }, icon: "mail", fixed: true, later: true },
    manyDone: { card: ManyDone, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Gut.", en: "Good." }, icon: "mail", fixed: true },
    call: { card: Step, yes: { de: "Habe angerufen", en: "I called" }, did: { de: "Notiert.", en: "Noted." }, icon: "phone",
      by: (x, p) => api.logCall({ companyId: firm(x, p), who: x.who || undefined, reached: true, said: x.said?.trim() || undefined, recordings: spoken(x) }),
      // On a phone one calls right from here, and is asked afterwards what came of it.
      first: (x, p) => (small.current && x.phone && !says(x as Told) ? { label: t("Anrufen", "Call"), icon: "phone", href: tel(x.phone), press: () => calls.dial({ companyId: firm(x, p), company: x.who || "", who: x.who || "", phone: x.phone, card: p.id }) } : undefined) },
    letter: { card: Step, yes: { de: "Ist in der Post", en: "It is posted" }, did: { de: "Notiert.", en: "Noted." }, icon: "book" },
    task: { card: Step, yes: { de: "Erledigt", en: "Done" }, icon: "check" },
    enquiry: { card: Asked, yes: { de: "Ist beantwortet", en: "It is answered" }, did: { de: "Notiert.", en: "Noted." }, icon: "globe" },
    booked: { card: Booked, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Gut.", en: "Good." }, icon: "calendar" },
    changeAppointment: { card: Booked, yes: { de: "Ja, ändern", en: "Yes, change it" }, did: { de: "Die Mail dazu ist unterwegs.", en: "The email about it is on its way." }, icon: "calendar" },
    door: { card: Door, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Du findest die Seite in den Einstellungen.", en: "You will find the page in the settings." }, icon: "globe" },
    brief: { card: Brief, icon: "calendar", acts: "none" },
    tomorrow: { card: Tomorrow, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Gut. Morgen liegt zu jedem Termin alles bereit.", en: "Good. Tomorrow everything is ready for each meeting." }, icon: "calendar", fixed: true, acts: "yes" },
    leaveOut: { card: Left, yes: { de: "Ja, herausnehmen", en: "Yes, take them out" }, did: { de: "Herausgenommen. Was ihr besprochen habt, bleibt.", en: "Taken out. What you talked about stays." }, icon: "team", fixed: true },
    after: { card: After, yes: { de: "Merken", en: "Keep it" }, did: heard, icon: "calendar", fixed: true, ready: (x) => says(x as Told), by: (x) => told([x as Told]) },
    evening: { card: After, yes: { de: "Merken", en: "Keep it" }, did: heard, icon: "calendar", fixed: true, ready: (x) => (x.meets ?? []).some(says), by: (x) => told(x.meets) },
    writeOffer: { card: Offer, yes: { de: "Angebot schreiben", en: "Write the offer" }, did: { de: "Der Entwurf ist geschrieben.", en: "The draft is written." }, icon: "files", lasting: true, ready: (x) => !!x.lines?.length && x.lines.every((l: { title: string; qty: number }) => l.title.trim() && l.qty > 0), then: (r?: { url?: string; next?: unknown }) => void (r?.url && !r.next && window.open(r.url, "_blank", "noreferrer")) },
    handOver: { card: HandOver, yes: { de: "Übergeben", en: "Hand over" }, did: { de: "Übergeben.", en: "Handed over." }, icon: "team", fixed: true },
    double: { card: Double, yes: { de: "Zusammenlegen", en: "Merge" }, did: { de: "Jetzt ist es ein Eintrag.", en: "It is one entry now." }, icon: "files" },
    closeDeals: { card: Silent, yes: { de: "Ablegen", en: "Put them aside" }, did: { de: "Abgelegt. Wer sich wieder meldet, ist sofort wieder da.", en: "Put aside. Whoever writes again is back at once." }, icon: "card", fixed: true, ready: (x) => !!x.ids?.length },
    forgetCompanies: { card: LongAgo, yes: { de: "Für immer löschen", en: "Delete for good" }, did: { de: "Gelöscht.", en: "Deleted." }, icon: "files", fixed: true, lasting: true, ready: (x) => !!x.ids?.length },
    forecast: { card: Forecast, yes: { de: "Gelesen", en: "Got it" }, did: { de: "Gelesen.", en: "Read." }, icon: "card", fixed: true },
    updateCompany: { card: NewData, yes: { de: "Stimmt, übernehmen", en: "That is right, take it" }, did: { de: "Geändert.", en: "Changed." }, icon: "shop" },
    noteConsent: { card: Consent, yes: { de: "Stimmt, festhalten", en: "That is right, keep it" }, did: { de: "Festgehalten.", en: "Kept." }, icon: "check", ready: (x) => !!x.how?.trim() },
    takeInContacts: { card: CustomerList, yes: { de: "Übernehmen", en: "Take them in" }, did: { de: "Übernommen.", en: "Taken in." }, icon: "files" },
  });
  // Where the things live that an answer names.
  things((ref) => {
    if (/^companies(\?|$)/.test(ref)) return `/${ref}`;
    const [what, id] = [ref.slice(0, ref.indexOf("/")), ref.slice(ref.indexOf("/") + 1)];
    if (!what || !id) return;
    if (what === "table") {
      const [op, q] = id.split("?"), given = new URLSearchParams(q);
      return tableURL(op!, { ...Object.fromEntries([...given].filter(([k]) => k !== "details")), ...fromQuery(given), ...(given.has("history") ? { history: true } : {}) });
    }
    return { list: `/list?file=${id}`, company: `/companies/${id}`, moment: `/moments/${id}`, person: `/people/${id}`, many: `/many/${id}`, search: "/find", mailbox: "/settings#mail", paper: `/settings?paper=${id}#papers` }[what!];
  });
  const find = async (q: string): Promise<Hit[]> => {
    const [c, p] = await Promise.all([api.findCompanies({ text: q, limit: 4 }), api.findPeople({ text: q })]);
    // A number nobody has, but it is one of theirs: the office is all one can say.
    const near = t("eine andere Durchwahl dort", "a different extension there");
    // Nobody is called that: who comes closest is asked for, not taken for it.
    return [...[...c.companies, ...(c.like ?? [])].map((x) => ({ href: `/companies/${x.id}`, title: x.name, sub: c.near ? near : x.hit || x.city || x.industry, company: !x.sole, web: x.domain || x.website })), ...(p.near ? [] : p.people).slice(0, 3).map((x) => ({ href: `/companies/${x.companyId}?p=${x.id}`, title: x.name, sub: [x.role, x.company].filter(Boolean).join(", ") })),
      // Found by what was said, or by a word in a file.
      ...(c.said ?? []).slice(0, 3).map((x) => ({ href: `/companies/${x.companyId}?m=${x.momentId}`, title: x.company, sub: x.text, company: true }))];
  };
  // What a file given to the line is good for here, before anyone has to say so.
  const table = (f: Uploaded) => /\.(xlsx|xls|ods|csv|tsv|vcf)$/i.test(f.name);
  const offer = (f: Uploaded, all: Uploaded[]): Hit | undefined =>
    table(f)
      ? { href: `/list?file=${all.filter(table).map((x) => x.id)}`, title: all.filter(table).length > 1 ? t("Alle zusammen als Kundenliste ansehen", "Look at them together as a customer list") : t("Als Kundenliste ansehen", "Look at it as a customer list"), sub: t("Ich zeige dir, was daraus wird", "I will show you what comes of it"), icon: "team" }
      : f.mime.startsWith("image/")
        ? { href: `/list?file=${f.id}`, title: t("Visitenkarte eintragen", "Add the business card"), sub: t("Ich lese, wer darauf steht", "I will read who is on it"), icon: "team" }
        : /\.(pdf|docx|pptx)$/i.test(f.name)
          ? { href: `/settings?file=${f.id}#papers`, title: t("Zu euren Unterlagen legen", "Keep it with your documents"), sub: t("Wer danach fragt, bekommt es mit der Antwort", "Anyone who asks for it gets it with my reply"), icon: "files" }
          : undefined;
  const customers = $derived(["/companies", "/promises", "/questions", "/many"].includes(at.path));
</script>

<Start>
  {#snippet children(me)}
    <Shell>
      {#snippet children(count, news)}
        <Frame
          title="CRM"
          {me}
          {find}
          ideas={ideas(at.path)}
          {offer}
          areas={[
            { href: "/", label: t("Heute", "Today"), icon: "sun", count },
            { href: "/deals", label: t("Geschäfte", "Deals"), icon: "card" },
            { href: "/companies", label: t("Kunden", "Customers"), icon: "team" },
            { href: "/find", label: t("Neue Kunden", "New customers"), short: t("Neue Kunden", "New ones"), icon: "search", count: news },
          ]}
          on={(a) => (a.href === "/companies" ? /^\/(companies|promises|questions|many|list)/.test(at.path) : a.href === "/deals" ? at.path.startsWith("/deals") : a.href === at.path)}
          tabs={customers ? [{ href: "/companies", label: t("Firmen", "Companies") }, { href: "/promises", label: t("Zusagen", "Promises") }, { href: "/questions", label: t("Fragen an alle", "Ask everyone") }, { href: "/many", label: t("Mail an alle", "Mail everyone") }] : at.path.startsWith("/deals") ? [{ href: "/deals", label: t("Offen", "Open") }, { href: "/deals/past", label: t("Rückblick", "Looking back") }] : []}
        >
          <Pages {me} />
        </Frame>
        <CallAsk />
        <Heard />
        <Connect />
      {/snippet}
    </Shell>
  {/snippet}
</Start>
