<script lang="ts">
  // The first minutes: two things to tell, then the CRM fills itself while
  // one watches. No form for a customer, ever.
  import { Doing, t, talk, type Me } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { api, some, type Settings, type Today } from "../api";
  import Mailboxes from "../parts/Mailboxes.svelte";
  let { me, today }: { me: Me; today: Today } = $props();
  let website = $state(""), about = $state(""), known = $state.raw<Settings>(), self = $state(false);
  const doing = new Doing();
  const step = $derived(!today.settled || known ? 1 : 2);
  // The website is most often what follows the @.
  const mine = $derived(me.person.email.split("@")[1] ?? "");
  $effect(() => {
    if (!website && mine && !/^(gmail|outlook|gmx|web|icloud|yahoo|proton)/.test(mine)) website = mine;
  });
  const read = () => doing.do(async () => ((known = await api.learnAboutUs({ website })), (about = known.aboutUs)), true);
  const save = () => doing.do(async () => (await api.saveSettings({ aboutUs: about }), (known = undefined), (self = false)), true);
</script>

<div class="w">
  <Mascot mood={doing.now ? "think" : step === 1 ? "hello" : "happy"} size={88} ring look />
  {#if step === 1}
    <h1 class="headline">{known ? t("Habe ich euch richtig verstanden?", "Did I get you right?") : t(`Hallo ${first(me.person.name)}. Was macht ihr?`, `Hello ${first(me.person.name)}. What do you do?`)}</h1>
    {#if known || self}
      <p class="lead">{known ? t("Das habe ich auf eurer Seite gelesen. Danach schreibe ich Mails und erkenne, wer zu euch passt. Ändere, was nicht stimmt.", "This is what I read on your site. I go by it when I write mail and see who fits you. Change what is not right.") : t("Zwei Sätze reichen: was ihr anbietet, für wen, und was es kostet.", "Two sentences will do: what you offer, for whom, and what it costs.")}</p>
      <form onsubmit={(e) => (e.preventDefault(), save())}>
        <!-- svelte-ignore a11y_autofocus -->
        <textarea class="in" autofocus={self} bind:value={about} aria-label={t("Über euch", "About you")}></textarea>
        <button class="b p l" disabled={doing.now || !about.trim()}>{known ? t("Stimmt so", "That is right") : t("Weiter", "Go on")}</button>
      </form>
    {:else}
      <p class="lead">{t("Nenn mir eure Webseite, dann lese ich es selbst nach.", "Tell me your website and I will look it up myself.")}</p>
      <form class="one" onsubmit={(e) => (e.preventDefault(), read())}>
        <input class="in" bind:value={website} placeholder="example.com" aria-label={t("Eure Webseite", "Your website")} />
        <button class="b p l" disabled={doing.now || !website.trim()}>{doing.now ? t("Ich lese …", "Reading …") : t("Nachlesen", "Look it up")}</button>
      </form>
      <button class="lk" onclick={() => (self = true)}>{t("Wir haben keine, ich erzähle es dir", "We have none, I will tell you")}</button>
    {/if}
  {:else}
    <h1 class="headline">{t("Wo schreibt ihr mit euren Kunden?", "Where do you write with your customers?")}</h1>
    <p class="lead">{t("Verbinde ein Postfach. Ich lese die letzten drei Monate und trage Firmen, Menschen und offene Zusagen von selbst ein. Privates, Werbung und Rundschreiben lasse ich liegen.", "Connect a mailbox. I read the last three months and add companies, people and open promises by myself. I leave private mail, advertising and newsletters alone.")}</p>
    <section class="card box"><Mailboxes first /></section>
    <a class="card way" href="/list"><Icon name="files" size={20} /><span><b>{t("Ihr habt schon eine Kundenliste?", "You have a customer list already?")}</b><small>{t("Excel, Kontakte vom Handy oder ein Export: Gib sie mir, wie sie ist.", "Excel, contacts from a phone or an export: give it to me as it is.")}</small></span><Icon name="arrow" size={16} /></a>
    <p class="mute">{t("Lieber ohne beides? ", "Rather without either? ")}<button class="lk" onclick={() => talk.begin(undefined)}>{t("Erzähl mir von eurem ersten Kunden.", "Tell me about your first customer.")}</button></p>
  {/if}
  {#if doing.fault}<Fault fault={doing.fault} small><button class="b" onclick={() => (self = true)}>{t("Ich erzähle es dir", "I will tell you")}</button></Fault>{/if}
  {#if today.reading.now && today.reading.mails}<p class="mute">{t(`${some(today.reading.mails, "Mail", "Mails")} angesehen`, `${some(today.reading.mails, "mail", "mails")} looked at`)}</p>{/if}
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
    max-width: 440px;
  }
  .one .in {
    flex: 1;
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
