<script lang="ts">
  // The first minutes: what one gets, what the company does, then a first enquiry that shows what
  // happens with it, and the mailbox. No form for a customer, ever.
  import { data, Doing, t, talk, type Me } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { api, type Settings, type Today } from "../api";
  import Mailboxes from "../parts/Mailboxes.svelte";
  import Page from "../parts/Page.svelte";
  let { me, today }: { me: Me; today: Today } = $props();
  let website = $state(""), about = $state(""), known = $state.raw<Settings>(), self = $state(false), skip = $state(false);
  const doing = new Doing();
  const step = $derived(!today.settled || known ? 1 : skip ? 3 : 2);
  // The website is most often what follows the @.
  const mine = $derived(me.person.email.split("@")[1] ?? "");
  $effect(() => {
    if (!website && mine && !/^(gmail|outlook|hotmail|gmx|web|t-online|icloud|yahoo|proton)/.test(mine)) website = mine;
  });
  const read = () => doing.do(async () => ((known = await api.learnAboutUs({ website })), (about = known.aboutUs)), true);
  const save = () => doing.do(async () => (await api.saveSettings({ aboutUs: about }), (known = undefined), (self = false)), true);
  // What became of the try: it is being read, it is a customer, or it looked like advertising.
  const tries = data(async () => (step === 2 ? (await api.listEnquiries()).enquiries[0] : undefined), ["x_enquiry", "moment"]);
  const came = $derived(tries.value);
</script>

<div class="w">
  <Mascot mood={doing.now || came?.state === "new" ? "think" : step === 1 && !known ? "hello" : "happy"} size={step === 1 ? 88 : 64} ring look />
  {#if step === 1}
    {#if known || self}
      <h1 class="headline">{known ? t("Habe ich euch richtig verstanden?", "Did I get you right?") : t("Was macht ihr?", "What do you do?")}</h1>
      <p class="lead">{known ? t("Das habe ich auf eurer Seite gelesen. Danach schreibe ich Mails und erkenne, wer zu euch passt. Ändere, was nicht stimmt.", "This is what I read on your site. I go by it when I write emails and look for people who suit you. Change whatever is wrong.") : t("Zwei Sätze reichen: was ihr anbietet, für wen, und was es kostet.", "Two sentences will do: what you offer, who it is for, and what it costs.")}</p>
      <form onsubmit={(e) => (e.preventDefault(), save())}>
        <!-- svelte-ignore a11y_autofocus -->
        <textarea class="in" autofocus={self} bind:value={about} aria-label={t("Über euch", "About you")}></textarea>
        <button class="b p l" disabled={doing.now || !about.trim()}>{known ? t("Stimmt so", "That is right") : t("Weiter", "Continue")}</button>
      </form>
    {:else}
      <h1 class="headline">{t(`Hallo ${first(me.person.name)}. Ich behalte eure Kunden im Blick.`, `Hello ${first(me.person.name)}. I keep track of your customers.`)}</h1>
      <p class="lead">{t("Ich lese eure Mails und Listen, merke mir, wer was will und was ihr versprochen habt, und lege dir jeden Tag bereit, was zu tun ist. Raus geht nur, was du freigibst.", "I read your mail and lists, remember who wants what and what you promised, and have the day's next steps ready for you. Nothing goes out unless you approve it.")}</p>
      <form class="one" onsubmit={(e) => (e.preventDefault(), read())}>
        <label for="site">{t("Was macht ihr? Nenn mir eure Webseite, dann lese ich es selbst nach.", "What do you do? Tell me your website and I will look it up myself.")}</label>
        <input class="in" id="site" bind:value={website} placeholder="example.com" autocapitalize="none" spellcheck="false" />
        <button class="b p l" disabled={doing.now || !website.trim()}>{doing.now ? t("Ich lese …", "Reading …") : t("Nachlesen", "Look it up")}</button>
      </form>
      <button class="lk" onclick={() => (self = true)}>{t("Wir haben keine, ich erzähle es dir", "We have no website, let me tell you")}</button>
    {/if}
  {:else if step === 2}
    <h1 class="headline">{came?.state === "new" || came?.state === "in" ? t("Sie ist schon da.", "It is here already.") : t("Schick dir selbst eine Anfrage.", "Send yourself an enquiry.")}</h1>
    <p class="lead" role="status">
      {#if came?.state === "new" || came?.state === "in"}{t("Ich lese, wer da schreibt und was gewünscht wird, und bereite die Antwort vor.", "I am reading who wrote and what they want, and getting the answer ready.")}
      {:else if came?.state === "out"}{t("Das hielt ich für Werbung, die lasse ich nicht zu euch durch. Schreib es noch einmal so, wie ein Kunde fragen würde.", "I took that for advertising, which I keep away from you. Write it again the way a customer would ask.")}
      {:else}{t("Das ist eure Anfrageseite, sie ist schon fertig. Schreib hinein, was ein Kunde euch fragen würde, und sieh zu, was ich daraus mache.", "This is your enquiry page, and it is ready to use. Write what a customer would ask you, and watch what I make of it.")}{/if}
    </p>
    <Page src="/ask#{new URLSearchParams({ name: me.person.name, reach: me.person.email })}" title={t("Eure Anfrageseite", "Your enquiry page")} />
    <button class="lk" onclick={() => (skip = true)}>{t("Lieber gleich ein Postfach verbinden", "Connect a mailbox right away instead")}</button>
  {:else}
    <h1 class="headline">{t("Wo schreibt ihr mit euren Kunden?", "Which mailbox do you use with customers?")}</h1>
    <p class="lead">{t("Verbinde ein Postfach. Ich lese die letzten drei Monate und trage Firmen, Menschen und offene Zusagen von selbst ein.", "Connect a mailbox. I read the last three months and add companies, people and open promises by myself.")}</p>
    <section class="card box"><Mailboxes first /></section>
    <a class="card way" href="/list"><Icon name="files" size={20} /><span><b>{t("Ihr habt schon eine Kundenliste?", "Do you already have a customer list?")}</b><small>{t("Excel, Kontakte vom Handy oder ein Export: Gib sie mir, wie sie ist.", "Excel, contacts from a phone or an export: give it to me just as it is.")}</small></span><Icon name="arrow" size={16} /></a>
    <p class="mute">{t("Lieber ohne beides? ", "Would you rather start without either? ")}<button class="lk" onclick={() => talk.begin(undefined)}>{t("Erzähl mir von eurem ersten Kunden.", "Tell me about your first customer.")}</button></p>
  {/if}
  {#if doing.fault}<Fault fault={doing.fault} small><button class="b" onclick={() => (self = true)}>{t("Ich erzähle es dir", "Let me tell you")}</button></Fault>{/if}
</div>

<style>
  .w {
    display: grid;
    justify-items: center;
    gap: 16px;
    max-width: 680px;
    margin: 0 auto;
    padding: clamp(40px, 12vh, 140px) var(--s4) 200px;
    text-align: center;
  }
  .lead {
    text-wrap: balance;
  }
  form {
    display: grid;
    gap: 14px;
    justify-items: center;
    width: 100%;
    margin-top: 12px;
  }
  .one {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    max-width: 480px;
  }
  .one label {
    flex: 1 0 100%;
    color: var(--ink);
    text-wrap: balance;
  }
  .one .in {
    flex: 1 1 200px;
    height: var(--h-l);
  }
  textarea.in {
    min-height: 180px;
    padding: 18px 20px;
    font-size: var(--t-lead);
    line-height: 1.6;
    text-align: left;
    resize: none;
    field-sizing: content;
  }
  .lk {
    padding: 0;
    border: 0;
    background: none;
  }
  .box {
    width: 100%;
    margin-top: 12px;
    text-align: left;
  }
  .way {
    display: flex;
    align-items: center;
    gap: 16px;
    width: 100%;
    text-align: left;
  }
  .way > span {
    flex: 1;
    min-width: 0;
  }
  .way b {
    font-weight: 600;
  }
  .way small {
    display: block;
    margin-top: 2px;
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
