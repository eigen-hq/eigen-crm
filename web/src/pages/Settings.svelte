<script lang="ts">
  // What the AI goes by, whose mail it reads, and what it may do alone.
  import { at, data, Doing, signOut, t, tell, titled, type Me } from "@cell/app";
  import Calendar from "@cell/app/Calendar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Install from "@cell/app/Install.svelte";
  import Log from "@cell/app/Log.svelte";
  import Look from "@cell/app/Look.svelte";
  import Routines from "@cell/app/Routines.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Settings } from "../api";
  import Mailboxes from "../parts/Mailboxes.svelte";
  import MyTimes from "../parts/MyTimes.svelte";
  import Papers from "../parts/Papers.svelte";
  import Website from "../parts/Website.svelte";
  let { me }: { me: Me } = $props();
  const s = data(() => api.getSettings(), ["kit_setting"]);
  const v = $derived(s.value);
  let about = $derived(v?.aboutUs ?? ""), website = $derived(v?.website ?? ""), signature = $derived(v?.signature ?? "");
  const doing = new Doing(), reading = new Doing();
  const save = (x: Partial<Settings>, said = t("Gespeichert.", "Saved.")) => doing.do(async () => (s.set((await api.saveSettings(x as Parameters<typeof api.saveSettings>[0])) as Settings), tell(said)));
  const read = () => reading.do(async () => (s.set(await api.learnAboutUs({ website })), tell(t("Gelesen. Schau, ob es stimmt.", "Read it. See if it is right."))), true);
  const days = [4, 7, 10, 14, 21];
  titled(() => (at.path === "/settings/log" ? t("Verlauf", "History") : undefined));
</script>

<div class="page">
  {#if at.path === "/settings/log"}
    <header class="head"><h1 class="headline">{t("Alles, was hier passiert ist.", "Everything that happened here.")}</h1><p class="lead">{t("Was ihr getan habt und was die KI getan hat. Fast alles lässt sich zurücknehmen.", "What you did and what the AI did. Almost everything can be taken back.")}</p></header>
    <section class="card"><Log tables={["company", "moment", "deal", "fact", "promise", "person", "paper", "edition"]} /></section>
  {:else}
    <header class="head"><h1 class="headline">{t("So arbeite ich für euch.", "How I work for you.")}</h1></header>
    {#if s.fault && !v}<Fault fault={s.fault} again={s.again} />
    {:else if v}
      <section class="card" id="us">
        <h2 class="ct"><Icon name="bk" />{t("Was ich über euch weiß", "What I know about you")}</h2>
        <p class="t2 intro">{t("Danach schreibe ich Mails, erkenne passende Kunden und nenne Preise. Je genauer, desto besser.", "I go by this when I write mail, recognize good customers and name prices. The more exact, the better.")}</p>
        <form onsubmit={(e) => (e.preventDefault(), save({ aboutUs: about }))}>
          <textarea class="in" bind:value={about} aria-label={t("Über euch", "About you")} placeholder={t("Was macht ihr, für wen, und was kostet es?", "What do you do, for whom, and what does it cost?")}></textarea>
          <div class="acts">
            <button class="b p" disabled={doing.now || about === v.aboutUs}>{t("Speichern", "Save")}</button>
            <span class="web"><input class="in" bind:value={website} placeholder="example.com" aria-label={t("Eure Webseite", "Your website")} /><button type="button" class="b" disabled={reading.now || !website.trim()} onclick={read}>{reading.now ? t("Ich lese …", "Reading …") : t("Neu von der Webseite lesen", "Read it anew from the website")}</button></span>
          </div>
          {#if reading.fault}<Fault fault={reading.fault} small />{/if}
        </form>
      </section>
      <section class="card" id="papers"><h2 class="ct"><Icon name="files" />{t("Unterlagen", "Papers")}</h2><p class="t2 intro">{t("Was ihr Kunden immer wieder schickt. Fragt jemand danach, hängt es an meiner Antwort.", "What you send customers again and again. When somebody asks for it, my answer has it attached.")}</p><Papers /></section>
      <section class="card" id="mail"><h2 class="ct"><Icon name="mail" />{t("Postfächer", "Mailboxes")}</h2><p class="t2 intro">{t("Aus ihnen erfahre ich, was mit euren Kunden passiert. Privates, Werbung und Rundschreiben lasse ich liegen.", "From them I learn what happens with your customers. I leave private mail, advertising and newsletters alone.")}</p><Mailboxes /></section>
      <section class="card" id="website"><h2 class="ct"><Icon name="globe" />{t("Für eure Webseite", "For your website")}</h2><Website /></section>
      <section class="card" id="times"><h2 class="ct"><Icon name="calendar" />{t("Dein Terminlink", "Your link for picking a time")}</h2><MyTimes /></section>
      <section class="card" id="alone">
        <h2 class="ct"><Icon name="ai" />{t("Was ich allein darf", "What I may do alone")}</h2>
        <div class="ways" role="radiogroup" aria-label={t("Was ich allein darf", "What I may do alone")}>
          {#each [["ask", t("Jede Mail wartet auf euer Ja", "Every mail waits for your yes"), t("Ich schreibe alles fertig, ihr schaut kurz drauf.", "I write everything, you have a quick look.")], ["answers", t("Antworten schicke ich selbst", "I send answers myself"), t("Wer euch schreibt, bekommt nach einer halben Stunde meine Antwort. Bis dahin könnt ihr sie aufhalten. Neue Kontakte warten weiter auf euer Ja.", "Whoever writes to you gets my answer after half an hour. Until then you can stop it. New contacts still wait for your yes.")]] as const as [k, l, d] (k)}
            <button role="radio" aria-checked={v.alone === k} disabled={doing.now} onclick={() => v.alone !== k && save({ alone: k })}><i></i><span><b>{l}</b><small>{d}</small></span></button>
          {/each}
        </div>
        <label class="line"><span>{t("Wenn jemand nicht antwortet, bereite ich eine freundliche Nachfrage vor nach", "When someone does not answer, I prepare a friendly nudge after")}</span><select value={v.quietDays} onchange={(e) => save({ quietDays: Number(e.currentTarget.value) })}>{#each days.includes(v.quietDays) ? days : [...days, v.quietDays].sort((a, b) => a - b) as d (d)}<option value={d}>{d} {t("Tagen", "days")}</option>{/each}</select></label>
        <label class="line"><span>{t("Ich schreibe im CRM auf", "In the CRM I write in")}</span><select value={v.lang} onchange={(e) => save({ lang: e.currentTarget.value })}><option value="de">Deutsch</option><option value="en">English</option></select></label>
        <p class="mute small">{t("Mails schreibe ich immer in der Sprache, in der man euch schreibt.", "I always write mail in the language people write to you.")}</p>
      </section>
      <section class="card" id="routines">
        <h2 class="ct"><Icon name="clock" />{t("Feste Aufträge", "Standing orders")}</h2>
        <p class="t2 intro">{t("Das mache ich für dich von selbst, immer wieder. Was ich finde, liegt dann auf Heute.", "I do this for you by myself, again and again. What I find is then on Today.")}</p>
        <Routines ideas={[t("Sag mir jeden Montag um 8, wer sich seit zwei Wochen nicht gemeldet hat", "Tell me every Monday at 8 who has not been in touch for two weeks"), t("Jeden Freitag um 15 Uhr: Was ist diese Woche reingekommen und was ist offen?", "Every Friday at 3 pm: what came in this week, and what is open?"), t("Am 1. jedes Monats: Welche Angebote liegen schon länger als vier Wochen?", "On the 1st of every month: which offers have been out for more than four weeks?")]} />
      </section>
      <section class="card" id="me">
        <h2 class="ct"><Icon name="user" />{me.person.name}</h2>
        <form onsubmit={(e) => (e.preventDefault(), save({ signature }))}>
          <label class="field"><span>{t("Unter deinen Mails steht", "Below your mail stands")}</span><textarea bind:value={signature}></textarea></label>
          <div class="acts"><button class="b" disabled={doing.now || signature === v.signature}>{t("Speichern", "Save")}</button>{#if !me.demo}<button type="button" class="b" onclick={signOut}>{t("Abmelden", "Sign out")}</button>{/if}</div>
        </form>
      </section>
      <Calendar about={t("Eure Treffen mit Kunden und eure Zusagen mit Datum.", "Your meetings with customers and your promises with a date.")} />
      <section class="card"><h2 class="ct"><Icon name="palette" />{t("Aussehen", "Look")}</h2><Look /></section>
      <Install />
      <a class="card go" href="/settings/log"><Icon name="log" size={18} /><span class="mid"><b>{t("Verlauf", "History")}</b><small>{t("Wer was getan hat, und der Weg zurück", "Who did what, and the way back")}</small></span><Icon name="arrow" size={16} /></a>
      <p class="mute small">CRM {me.version}</p>
    {/if}
  {/if}
</div>

<style>
  .page {
    max-width: 860px;
  }
  .intro {
    max-width: 60ch;
    margin-bottom: 14px;
  }
  form {
    display: grid;
    gap: 14px;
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
    gap: 8px;
    margin-left: auto;
  }
  .web .in {
    width: 200px;
    min-height: 32px;
    padding-block: 5px;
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
  .go {
    display: flex;
    align-items: center;
    gap: 14px;
  }
  .go .mid {
    flex: 1;
  }
  @media (max-width: 720px) {
    .web {
      margin: 0;
      width: 100%;
    }
    .web .in {
      flex: 1;
    }
  }
</style>
