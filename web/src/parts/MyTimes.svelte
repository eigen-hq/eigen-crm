<script lang="ts">
  // The person's own link where a customer picks a time: ready from the start, a picture of when, and
  // one sentence that changes it.
  import { data, Doing, list, shortDay, t, talk, tell, when } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import Code from "./Code.svelte";
  import Copy from "./Copy.svelte";
  import { inWords } from "./hours";
  import Hours from "./Hours.svelte";
  import Peek from "./Peek.svelte";

  const it = data(() => api.getMeetingLink(), ["hours", "moment", "mailbox", "x_feed"]);
  const v = $derived(it.value);
  let code = $state(false), wish = $state("");
  let place = $derived(v?.place ?? "");
  const doing = new Doing();
  const save = (x: Parameters<typeof api.saveMeetingLink>[0], said: string) => doing.do(async () => (it.set(await api.saveMeetingLink(x)), tell(said, { undo: true })), true);
  const away = $derived((v?.away ?? []).filter((a) => a.to >= new Date().toISOString().slice(0, 10)).map((a) => (a.from === a.to ? shortDay(a.from) : t(`${shortDay(a.from)} bis ${shortDay(a.to)}`, `${shortDay(a.from)} to ${shortDay(a.to)}`))));
  // The preview shows what was just changed.
  const looks = $derived(v ? [v.on, v.minutes, v.place, v.next?.[0], v.days?.length].join() : "");
  const ask = (e: Event) => {
    e.preventDefault();
    if (!wish.trim()) return;
    void talk.say(t(`Mein Terminlink: ${wish.trim()}`, `My booking link: ${wish.trim()}`));
    wish = "";
  };
</script>

{#if it.fault && !v}<Fault fault={it.fault} again={it.again} small />
{:else if !v}<div class="wait" style:height="264px"></div>
{:else if !v.on}
  <p class="t2">{t("Dein Link ist aus. Wer ihn öffnet, findet dort nichts.", "Your link is off. Anyone who opens it finds nothing there.")}</p>
  <div class="acts on"><button class="b p" disabled={doing.now} onclick={() => save({ on: true }, t("Dein Link gilt wieder.", "Your link works again."))}>{t("Wieder einschalten", "Turn it on again")}</button></div>
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
{:else}
  <div class="mine">
    {#key looks}<Peek src={new URL(v.url).pathname} title={t("So sieht dein Terminlink aus", "What your link looks like")} />{/key}
    <div class="side">
      <p>{t("Statt fünf Mails wegen eines Termins: Der Kunde sucht sich hier selbst eine freie Zeit aus. Schlage ich ein Gespräch vor, setze ich den Link in die Mail.", "No more five emails to find a date: your customer picks a free time here. When I suggest a call, I put the link into the email.")}</p>
      <div class="acts">
        <Copy main text={v.url} label={t("Link kopieren", "Copy the link")} />
        <button class="b" onclick={() => (code = true)}>{t("Als Code", "As a QR code")}</button>
        <a class="b" href={v.url} target="_blank" rel="noreferrer">{t("Ansehen", "Open it")}</a>
      </div>
      <p class="mute small url">{v.url.replace(/^https?:\/\//, "")}</p>
    </div>
  </div>
  <div class="when">
    <Hours days={v.days ?? []} />
    <p class="t2">
      {inWords(v.days ?? [])}{v.days?.length ? ", " : ""}{t(`${v.minutes} Minuten.`, `${v.minutes} minutes.`)}
      {#if away.length}{t(`Weg: ${list(away)}.`, `Away: ${list(away)}.`)}{/if}
      {v.next?.[0] ? t(`Als Nächstes frei: ${when(v.next[0])}.`, `Next free: ${when(v.next[0])}.`) : t("Gerade ist nichts frei.", "Nothing is free right now.")}
    </p>
    {#if !v.calendars?.length}<p class="t2 small">{t("Ich kenne nur Termine von hier. Stehen andere bei Google, Outlook oder Apple, kann jemand eine Zeit buchen, die vergeben ist.", "I only know dates from here. If others are at Google, Outlook or Apple, somebody can book a time that is taken.")} <a class="lk" href="/settings#calendar">{t("Kalender verbinden", "Connect your calendar")}</a></p>
    {:else}<p class="t2 small">{t(`Was in ${list(v.calendars.map((f) => f.name))} steht, halte ich frei.`, `I keep free what is in ${list(v.calendars.map((f) => f.name))}.`)}{#if v.calendars.some((f) => f.fault)} {t("Gerade komme ich dort nicht hinein.", "Right now I cannot get in there.")} <a class="lk" href="/settings#calendar">{t("Nachsehen", "Have a look")}</a>{/if}</p>{/if}
    <form class="ask" onsubmit={ask}>
      <input class="in" bind:value={wish} placeholder={t("Nur dienstags und donnerstags nachmittags", "Only Tuesdays and Thursdays in the afternoon")} aria-label={t("Was soll an deinen Zeiten anders sein?", "What should be different about your times?")} />
      <button class="b l" disabled={!wish.trim() || talk.busy}><Icon name="ai" size={14} />{t("Ändern", "Change it")}</button>
    </form>
  </div>
  <form class="place" onsubmit={(e) => (e.preventDefault(), save({ place }, place.trim() ? t("Steht jetzt in jeder Einladung.", "It goes into every invitation from now on.") : t("Du rufst an.", "You will call them.")))}>
    <label class="field"><span>{t("Wo? Leer heißt: Du rufst an.", "Where? Leave it empty and you will call them.")}</span><input bind:value={place} maxlength="300" placeholder={t("Link zu deinem Videoraum, oder: bei uns, Hafenstraße 12", "Link to your video room, or: at our place, 12 Harbour Street")} /></label>
    <button class="b l" disabled={doing.now || place.trim() === (v.place ?? "")}>{t("Speichern", "Save")}</button>
  </form>
  {#if !v.mail}<p class="t2 small">{t("Bestätigungen kann ich erst schicken, wenn ein Postfach verbunden ist. Gebucht werden kann schon jetzt.", "I can send confirmations only once a mailbox is connected. Booking works already.")}</p>{/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  <div class="acts off"><button class="b q" disabled={doing.now} onclick={() => save({ on: false }, t("Dein Link ist aus.", "Your link is off."))}>{t("Link abschalten", "Turn the link off")}</button></div>
  {#if code}<Code url={v.url} title={t("Code zu deinem Terminlink", "Code for your link")} file={t("termin-code", "meeting-code")} onclose={() => (code = false)} />{/if}
{/if}

<style>
  .mine {
    display: flex;
    flex-wrap: wrap;
    gap: var(--s5) var(--s6);
    align-items: center;
  }
  .side {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    min-width: 0;
    flex: 1 1 300px;
    gap: 12px;
    line-height: 1.5;
  }
  p {
    max-width: 62ch;
    text-wrap: pretty;
  }
  .url {
    overflow-wrap: anywhere;
  }
  .when {
    display: grid;
    gap: 12px;
    margin: var(--s6) 0 var(--s4);
  }
  .ask,
  .place {
    display: flex;
    align-items: end;
    gap: 8px;
  }
  .ask .in,
  .place .field {
    flex: 1;
  }
  .place {
    margin-bottom: var(--s3);
  }
  .on {
    margin-top: 12px;
  }
  .off {
    margin-top: var(--s3);
  }
  @media (max-width: 45em) {
    .ask,
    .place {
      flex-wrap: wrap;
    }
    .ask .in,
    .place .field {
      flex: 1 1 100%;
    }
  }
</style>
