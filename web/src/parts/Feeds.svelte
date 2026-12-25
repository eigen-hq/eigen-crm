<script lang="ts">
  // The calendar somebody keeps elsewhere: pasted once, then read again and again. The way to its address
  // stands right there, for the one calendar they have.
  import { ago, data, Doing, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some } from "../api";

  const it = data(() => api.getMeetingLink(), ["x_feed", "moment"]);
  const all = $derived(it.value?.calendars ?? []);
  let address = $state(""), other = $state(false);
  const doing = new Doing();
  const device = navigator.userAgent;
  let way = $state(/iPhone|iPad|Macintosh/.test(device) ? "apple" : /Windows/.test(device) ? "outlook" : "google");
  const ways = [["google", "Google"], ["outlook", "Outlook"], ["apple", "iPhone, Mac"]];
  const connect = () =>
    doing.do(async () => {
      const f = await api.connectCalendar({ address });
      address = "";
      other = false;
      await it.again();
      tell(f.ahead ? t(`Verbunden. ${some(f.ahead, "Termin", "Termine")} mit Kunden ${f.ahead === 1 ? "steht" : "stehen"} jetzt auch hier.`, `Connected. ${some(f.ahead, "meeting", "meetings")} with customers ${f.ahead === 1 ? "is" : "are"} here now too.`) : t("Verbunden. Vergebene Zeiten bietet dein Terminlink nicht mehr an.", "Connected. Your booking link no longer offers times that are taken."));
    }, true);
  const drop = (f: (typeof all)[number]) => doing.do(async () => (await api.disconnectCalendar({ id: f.id }), await it.again(), tell(f.ahead ? t(`${f.name} ist getrennt. Die Termine mit Kunden bleiben hier stehen.`, `${f.name} is disconnected. The meetings with customers stay here.`) : t(`${f.name} ist getrennt.`, `${f.name} is disconnected.`))));
  const says = (f: (typeof all)[number]) =>
    f.fault
      ? t(`Zuletzt gelesen ${ago(f.readAt)}. Bis es wieder geht, halte ich die Zeiten frei, die ich kenne.`, `Last read ${ago(f.readAt)}. Until it works again I keep the times free that I know of.`)
      : `${f.host}${t(`, gelesen ${ago(f.readAt)}`, `, read ${ago(f.readAt)}`)}${f.ahead ? t(`, ${some(f.ahead, "Termin", "Termine")} mit Kunden`, `, ${some(f.ahead, "meeting", "meetings")} with customers`) : ""}`;
</script>

<section class="card" id="feeds">
  <h2 class="ct"><Icon name="calendar" />{t("Was sonst in deinem Kalender steht", "What else is in your calendar")}</h2>
  <p class="t2 intro">{t("Stehen deine übrigen Termine bei Google, Outlook oder Apple, lese ich dort mit. Dann bucht niemand über deinen Link eine Zeit, die schon vergeben ist, und Termine mit Kunden bereite ich dir vor. Von allem anderen merke ich mir nur, wann du keine Zeit hast.", "If your other dates are at Google, Outlook or Apple, I read along there. Then nobody books a time through your link that is already taken, and I prepare your meetings with customers. Of everything else I only remember when you have no time.")}</p>
  {#if it.fault && !it.value}<Fault fault={it.fault} again={it.again} small />
  {:else if !it.value}<div class="wait" style:height="80px"></div>
  {:else}
    {#each all as f (f.id)}
      <div class="box">
        <Icon name={f.fault ? "info" : "calendar"} size={18} />
        <div><b>{f.name}</b>{#if f.fault}<small class="t2">{f.fault}</small>{/if}<small>{says(f)}</small></div>
        <button class="b" disabled={doing.now} onclick={() => drop(f)}>{t("Trennen", "Disconnect")}</button>
      </div>
    {/each}
    {#if other || !all.length || all.some((f) => f.fault)}
      <form onsubmit={(e) => (e.preventDefault(), connect())}>
        <label class="field"><span>{t("Geheime Adresse deines Kalenders", "Secret address of your calendar")}</span><input required bind:value={address} inputmode="url" autocomplete="off" autocapitalize="none" spellcheck="false" placeholder="https://…/basic.ics" /></label>
        <button class="b p l" disabled={doing.now || !address.trim()}>{doing.now ? t("Ich lese ihn …", "Reading it …") : t("Verbinden", "Connect")}</button>
      </form>
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
      <div class="how">
        <div class="seg" role="radiogroup" aria-label={t("Wo du deinen Kalender führst", "Where you keep your calendar")}>{#each ways as [w, l] (w)}<button role="radio" aria-checked={way === w} onclick={() => (way = w!)}>{l}</button>{/each}</div>
        {#if way === "google"}
          <p>{t("Am Computer: das Zahnrad, „Einstellungen“, links dein Kalender, dann „Kalender integrieren“. Kopier dort die „Privatadresse im iCal-Format“.", "On a computer: the gear, “Settings”, your calendar on the left, then “Integrate calendar”. Copy the “Secret address in iCal format” there.")}</p>
          <a class="lk" href="https://calendar.google.com/calendar/u/0/r/settings" target="_blank" rel="noreferrer">{t("Bei Google öffnen", "Open at Google")}</a>
        {:else if way === "outlook"}
          <p>{t("In Outlook im Browser: „Einstellungen“, „Kalender“, „Freigegebene Kalender“. Wähl unter „Kalender veröffentlichen“ deinen Kalender mit allen Details und kopier den ICS-Link.", "In Outlook in your browser: “Settings”, “Calendar”, “Shared calendars”. Under “Publish a calendar” choose your calendar with all details and copy the ICS link.")}</p>
          <p class="mute">{t("Fehlt der Punkt, hat eure Firma ihn gesperrt. Freischalten kann ihn, wer eure Microsoft-Konten verwaltet.", "If it is not there, your company has blocked it. Whoever manages your Microsoft accounts can allow it.")}</p>
        {:else}
          <p>{t("In der App Kalender: unten „Kalender“, das i neben deinem Kalender, „Öffentlicher Kalender“ einschalten. Dann „Link teilen“ und kopieren.", "In the Calendar app: “Calendars” at the bottom, the i beside your calendar, turn on “Public Calendar”. Then “Share Link” and copy it.")}</p>
        {/if}
        <p class="mute">{t("Diese Adresse öffnet deinen Kalender wie ein Passwort. Sie liegt hier verschlüsselt, und keine KI bekommt sie zu sehen.", "This address opens your calendar like a password. It is kept encrypted here, and no AI ever sees it.")}</p>
      </div>
    {:else}
      <button class="b add" onclick={() => (other = true)}><Icon name="plus" size={14} />{t("Noch ein Kalender", "Another calendar")}</button>
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    {/if}
  {/if}
</section>

<style>
  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  .ct {
    margin-bottom: 0;
  }
  p {
    max-width: 62ch;
    text-wrap: pretty;
  }
  .box {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 14px;
  }
  .box div {
    flex: 1;
    display: grid;
    min-width: 200px;
  }
  .box b {
    font-weight: 500;
    overflow-wrap: anywhere;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  form {
    display: flex;
    flex-wrap: wrap;
    align-items: end;
    gap: 8px;
  }
  form .field {
    flex: 1 1 260px;
  }
  .how {
    display: grid;
    justify-items: start;
    gap: 10px;
  }
  .add {
    justify-self: start;
  }
</style>
