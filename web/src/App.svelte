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
  import After from "./cards/After.svelte";
  import Consent from "./cards/Consent.svelte";
  import CustomerList from "./cards/List.svelte";
  import NewData from "./cards/NewData.svelte";
  import OwnPaper from "./cards/OwnPaper.svelte";
  import Brief from "./cards/Brief.svelte";
  import HandOver from "./cards/HandOver.svelte";
  import Double from "./cards/Double.svelte";
  import Mail from "./cards/Mail.svelte";
  import Offer from "./cards/Offer.svelte";
  import ManyDone from "./cards/ManyDone.svelte";
  import Step from "./cards/Step.svelte";
  import ToMany from "./cards/ToMany.svelte";
  import { calls, small, tel } from "./calls.svelte";
  import { ideas } from "./ideas";
  import { mine } from "./mine.svelte";
  import CallAsk from "./parts/CallAsk.svelte";
  import Connect from "./parts/Connect.svelte";
  import Shell from "./Shell.svelte";
  import Today from "./pages/Today.svelte";

  const Lead = lazy(() => import("./pages/Lead.svelte"));
  pages({
    "/": Today,
    "/deals": lazy(() => import("./pages/Deals.svelte")),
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

  const heard = { de: "Notiert. Den Rest lese ich heraus.", en: "Noted. I read the rest from it." };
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
          ? { label: t("Postfach verbinden und senden", "Connect a mailbox and send"), press: (yes) => (mine.wants = yes), or: { label: t("Text kopieren", "Copy the text"), icon: "copy", press: () => void copy([x.text, mine.signature].filter(Boolean).join("\n\n")) } }
          : undefined },
    keepPaper: { card: OwnPaper, yes: { de: "Ja, dazulegen", en: "Yes, keep it" }, did: { de: "Liegt bei euren Unterlagen.", en: "It is with your papers." }, icon: "files" },
    sendToMany: { card: ToMany, yes: { de: "Senden", en: "Send" }, did: { de: "Es geht los. Die erste geht in zehn Sekunden raus.", en: "Here it goes. The first one leaves in ten seconds." }, icon: "mail", later: true, ready: (x) => !x.hold },
    manyHeld: { card: ToMany, yes: { de: "Weiter senden", en: "Go on sending" }, did: { de: "Es geht weiter.", en: "It goes on." }, icon: "mail", fixed: true, later: true },
    manyDone: { card: ManyDone, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Gut.", en: "Good." }, icon: "mail", fixed: true },
    call: { card: Step, yes: { de: "Habe angerufen", en: "I called" }, did: { de: "Notiert.", en: "Noted." }, icon: "phone",
      by: (x, p) => api.logCall({ companyId: firm(x, p), who: x.who || undefined, reached: true, said: x.said?.trim() || undefined, recordings: spoken(x) }),
      // On a phone one calls right from here, and is asked afterwards what came of it.
      first: (x, p) => (small.current && x.phone && !says(x as Told) ? { label: t("Anrufen", "Call"), icon: "phone", href: tel(x.phone), press: () => calls.dial({ companyId: firm(x, p), company: x.who || "", who: x.who || "", phone: x.phone, card: p.id }) } : undefined) },
    letter: { card: Step, yes: { de: "Ist in der Post", en: "It is posted" }, did: { de: "Notiert.", en: "Noted." }, icon: "book" },
    task: { card: Step, yes: { de: "Erledigt", en: "Done" }, icon: "check" },
    enquiry: { card: Asked, yes: { de: "Ist beantwortet", en: "It is answered" }, did: { de: "Notiert.", en: "Noted." }, icon: "globe" },
    booked: { card: Booked, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Gut.", en: "Good." }, icon: "calendar" },
    changeAppointment: { card: Booked, yes: { de: "Ja, ändern", en: "Yes, change it" }, did: { de: "Die Mail dazu ist unterwegs.", en: "The mail about it is on its way." }, icon: "calendar" },
    door: { card: Door, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Du findest die Seite in den Einstellungen.", en: "You find the page in the settings." }, icon: "globe" },
    brief: { card: Brief, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Viel Erfolg.", en: "Good luck." }, icon: "calendar", fixed: true },
    after: { card: After, yes: { de: "Merken", en: "Keep it" }, did: heard, icon: "calendar", fixed: true, ready: (x) => says(x as Told), by: (x) => told([x as Told]) },
    evening: { card: After, yes: { de: "Merken", en: "Keep it" }, did: heard, icon: "calendar", fixed: true, ready: (x) => (x.meets ?? []).some(says), by: (x) => told(x.meets) },
    writeOffer: { card: Offer, yes: { de: "Angebot schreiben", en: "Write the offer" }, did: { de: "Der Entwurf ist geschrieben.", en: "The draft is written." }, icon: "files", lasting: true, ready: (x) => !!x.lines?.length && x.lines.every((l: { title: string; qty: number }) => l.title.trim() && l.qty > 0), then: (r?: { url?: string }) => void (r?.url && (window.open(r.url, "_blank", "noreferrer"))) },
    handOver: { card: HandOver, yes: { de: "Übergeben", en: "Hand over" }, did: { de: "Übergeben.", en: "Handed over." }, icon: "team", fixed: true },
    double: { card: Double, yes: { de: "Zusammenlegen", en: "Put together" }, did: { de: "Jetzt ist es ein Eintrag.", en: "It is one entry now." }, icon: "files" },
    updateCompany: { card: NewData, yes: { de: "Stimmt, übernehmen", en: "That is right, take it" }, did: { de: "Geändert.", en: "Changed." }, icon: "shop" },
    noteConsent: { card: Consent, yes: { de: "Stimmt, festhalten", en: "That is right, keep it" }, did: { de: "Festgehalten.", en: "Kept." }, icon: "check", ready: (x) => !!x.how?.trim() },
    takeInContacts: { card: CustomerList, yes: { de: "Übernehmen", en: "Take them in" }, did: { de: "Übernommen.", en: "Taken in." }, icon: "files" },
  });
  // Where the things live that an answer names.
  things((ref) => {
    const [what, id] = ref.split("/");
    if (!id) return;
    if (what === "table") {
      const [op, q] = id.split("?");
      return tableURL(op!, Object.fromEntries(new URLSearchParams(q)));
    }
    return { list: `/list?file=${id}`, company: `/companies/${id}`, moment: `/moments/${id}`, person: `/people/${id}`, many: `/many/${id}`, search: "/find", mailbox: "/settings#mail", paper: `/settings?paper=${id}#papers` }[what!];
  });
  const find = async (q: string): Promise<Hit[]> => {
    const [c, p] = await Promise.all([api.findCompanies({ q, limit: 4 }), api.findPeople({ q })]);
    // A number nobody has, but it is one of theirs: the office is all one can say.
    const near = t("eine andere Durchwahl dort", "another extension there");
    return [...c.companies.map((x) => ({ href: `/companies/${x.id}`, title: x.name, sub: c.near ? near : x.city || x.industry, company: true, web: x.domain || x.website })), ...(p.near ? [] : p.people).slice(0, 3).map((x) => ({ href: `/companies/${x.companyId}?p=${x.id}`, title: x.name, sub: [x.role, x.company].filter(Boolean).join(", ") })),
      // Found by what was said, or by a word in a file.
      ...(c.said ?? []).slice(0, 3).map((x) => ({ href: `/companies/${x.companyId}?m=${x.momentId}`, title: x.company, sub: x.text, company: true }))];
  };
  // What a file given to the line is good for here, before anyone has to say so.
  const offer = (f: Uploaded): Hit | undefined =>
    /\.(xlsx|xls|ods|csv|tsv|vcf)$/i.test(f.name)
      ? { href: `/list?file=${f.id}`, title: t("Als Kundenliste ansehen", "Look at it as a customer list"), sub: t("Ich zeige dir, was daraus wird", "I show you what will come of it"), icon: "team" }
      : f.mime.startsWith("image/")
        ? { href: `/list?file=${f.id}`, title: t("Visitenkarte eintragen", "Add the business card"), sub: t("Ich lese, wer darauf steht", "I read who is on it"), icon: "team" }
        : /\.(pdf|docx|pptx)$/i.test(f.name)
          ? { href: `/settings?file=${f.id}#papers`, title: t("Zu euren Unterlagen legen", "Put it with your papers"), sub: t("Wer danach fragt, bekommt es mit der Antwort", "Whoever asks for it gets it with the answer"), icon: "files" }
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
            { href: "/deals", label: "Pipeline", icon: "card" },
            { href: "/companies", label: t("Kunden", "Customers"), icon: "team" },
            { href: "/find", label: t("Neue Kunden", "New customers"), short: t("Neue Kunden", "New ones"), icon: "search", count: news },
          ]}
          on={(a) => (a.href === "/companies" ? /^\/(companies|promises|questions|many|list)/.test(at.path) : a.href === at.path)}
          tabs={customers ? [{ href: "/companies", label: t("Firmen", "Companies") }, { href: "/promises", label: t("Zusagen", "Promises") }, { href: "/questions", label: t("Fragen an alle", "Questions to all") }, { href: "/many", label: t("Mail an alle", "Mail to all") }] : []}
        >
          <Pages {me} />
        </Frame>
        <CallAsk />
        <Connect />
      {/snippet}
    </Shell>
  {/snippet}
</Start>
