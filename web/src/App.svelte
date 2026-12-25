<script lang="ts">
  import { at, cards, t, tableURL, things, type Uploaded } from "@cell/app";
  import Empty from "@cell/app/Empty.svelte";
  import Frame from "@cell/app/Frame.svelte";
  import type { Hit } from "@cell/app";
  import Start from "@cell/app/Start.svelte";
  import { api } from "./api";
  import Double from "./cards/Double.svelte";
  import Mail from "./cards/Mail.svelte";
  import Step from "./cards/Step.svelte";
  import Shell from "./Shell.svelte";
  import Companies from "./pages/Companies.svelte";
  import Company from "./pages/Company.svelte";
  import Deals from "./pages/Deals.svelte";
  import Find from "./pages/Find.svelte";
  import Lead from "./pages/Lead.svelte";
  import Promises from "./pages/Promises.svelte";
  import Questions from "./pages/Questions.svelte";
  import Settings from "./pages/Settings.svelte";
  import Take from "./pages/Take.svelte";
  import Today from "./pages/Today.svelte";

  cards({
    sendMail: { card: Mail, yes: { de: "Senden", en: "Send" }, did: { de: "Geht in zehn Sekunden raus.", en: "Leaves in ten seconds." }, icon: "mail", later: true },
    call: { card: Step, yes: { de: "Habe angerufen", en: "I called" }, did: { de: "Notiert.", en: "Noted." }, icon: "phone" },
    letter: { card: Step, yes: { de: "Ist in der Post", en: "It is posted" }, did: { de: "Notiert.", en: "Noted." }, icon: "book" },
    task: { card: Step, yes: { de: "Erledigt", en: "Done" }, icon: "check" },
    brief: { card: Step, yes: { de: "Alles klar", en: "Got it" }, did: { de: "Viel Erfolg.", en: "Good luck." }, icon: "calendar" },
    double: { card: Double, yes: { de: "Zusammenlegen", en: "Put together" }, did: { de: "Jetzt ist es ein Eintrag.", en: "It is one entry now." }, icon: "files" },
  });
  // Where the things live that an answer names.
  things((ref) => {
    const [what, id] = ref.split("/");
    if (!id) return;
    if (what === "table") {
      const [op, q] = id.split("?");
      return tableURL(op!, Object.fromEntries(new URLSearchParams(q)));
    }
    return { list: `/list?file=${id}`, company: `/companies/${id}`, moment: `/moments/${id}`, person: `/people/${id}`, search: "/find", mailbox: "/settings#mail" }[what!];
  });
  const find = async (q: string): Promise<Hit[]> => {
    const [c, p] = await Promise.all([api.findCompanies({ q, limit: 4 }), api.findPeople({ q })]);
    // A number nobody has, but it is one of theirs: the office is all one can say.
    const near = t("eine andere Durchwahl dort", "another extension there");
    return [...c.companies.map((x) => ({ href: `/companies/${x.id}`, title: x.name, sub: c.near ? near : x.city || x.industry, company: true })), ...(p.near ? [] : p.people).slice(0, 3).map((x) => ({ href: `/companies/${x.companyId}?p=${x.id}`, title: x.name, sub: [x.role, x.company].filter(Boolean).join(", ") }))];
  };
  // What a file given to the line is good for here, before anyone has to say so.
  const offer = (f: Uploaded): Hit | undefined =>
    /\.(xlsx|xls|ods|csv|tsv|vcf)$/i.test(f.name)
      ? { href: `/list?file=${f.id}`, title: t("Als Kundenliste ansehen", "Look at it as a customer list"), sub: t("Ich zeige dir, was daraus wird", "I show you what will come of it"), icon: "team" }
      : f.mime.startsWith("image/")
        ? { href: `/list?file=${f.id}`, title: t("Visitenkarte eintragen", "Add the business card"), sub: t("Ich lese, wer darauf steht", "I read who is on it"), icon: "team" }
        : undefined;
  const id = $derived(Number(/^\/companies\/(\d+)$/.exec(at.path)?.[1] ?? 0));
  const customers = $derived(["/companies", "/promises", "/questions"].includes(at.path));
</script>

<Start>
  {#snippet children(me)}
    <Shell>
      {#snippet children(count, news)}
        <Frame
          title="CRM"
          {me}
          {find}
          {offer}
          ideas={[t("Wer wartet gerade auf uns?", "Who is waiting for us right now?"), t("Ich habe gerade mit Jan telefoniert, er will …", "I just spoke with Jan, he wants …"), t("Schreib Nadine, dass wir Montag kommen", "Write Nadine that we come on Monday"), t("Was wissen wir über Hotel Astra?", "What do we know about Hotel Astra?"), t("Wem gehört die Nummer 040 5550 861?", "Whose number is 040 5550 861?"), t("Visitenkarte hierher ziehen, ich trage sie ein", "Drop a business card here, I will add it")]}
          areas={[
            { href: "/", label: t("Heute", "Today"), icon: "sun", count },
            { href: "/deals", label: "Pipeline", icon: "card" },
            { href: "/companies", label: t("Kunden", "Customers"), icon: "team" },
            { href: "/find", label: t("Neue Kunden", "New customers"), icon: "search", count: news },
          ]}
          on={(a) => (a.href === "/companies" ? /^\/(companies|promises|questions|list)/.test(at.path) : a.href === at.path)}
          tabs={customers ? [{ href: "/companies", label: t("Firmen", "Companies") }, { href: "/promises", label: t("Zusagen", "Promises") }, { href: "/questions", label: t("Fragen an alle", "Questions to all") }] : []}
        >
          {#if at.path === "/"}<Today {me} />
          {:else if at.path === "/deals"}<Deals />
          {:else if at.path === "/companies"}<Companies />
          {:else if id}{#key id}<Company {id} />{/key}
          {:else if at.path === "/promises"}<Promises />
          {:else if at.path === "/questions"}<Questions />
          {:else if at.path === "/list"}<Take {me} />
          {:else if at.path === "/find"}<Find />
          {:else if at.path.startsWith("/settings")}<Settings {me} />
          {:else if /^\/(moments|people)\/\d+$/.test(at.path)}<Lead />
          {:else}<div class="page"><Empty mood="think" title={t("Diese Seite gibt es nicht.", "There is no such page.")}><a class="b p" href="/">{t("Zu Heute", "To Today")}</a></Empty></div>{/if}
        </Frame>
      {/snippet}
    </Shell>
  {/snippet}
</Start>
