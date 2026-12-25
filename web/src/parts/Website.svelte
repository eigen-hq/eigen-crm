<script lang="ts">
  // The company's page for enquiries, ready to be used: a message for whoever makes the website, the
  // link, the code. In the settings also who gets them and what was thrown out.
  import { data, Doing, first, here, t, team, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { api, some } from "../api";
  import Code from "./Code.svelte";
  import Copy from "./Copy.svelte";
  import Out from "./Out.svelte";
  import Peek from "./Peek.svelte";

  let { brief = false }: { /** Only what one needs to use it, as on a card. */ brief?: boolean } = $props();
  const it = data(() => api.getEnquiryPage(), ["kit_setting", "x_enquiry", "kit_job"]);
  const v = $derived(it.value);
  let code = $state(false), out = $state(false), privacy = $state("");
  const doing = new Doing();
  const save = (x: Parameters<typeof api.saveEnquiryPage>[0], said: string) => doing.do(async () => (it.set(await api.saveEnquiryPage(x)), tell(said)), true);
  $effect(() => void (brief || team().catch(() => {})));
  const letter = $derived(
    v &&
      t(
        `Hallo,\n\nbitte bau unsere Anfrageseite in die Webseite ein. Was dort jemand schreibt, ist sofort bei uns.\n\nAm besten direkt in die Seite, dort wo heute das Kontaktformular steht:\n\n${v.frame}\n\nAußerdem als Link oder Knopf „Anfrage“, zum Beispiel im Menü:\n\n${v.url}\n\nSoll das jetzige Formular bleiben, kann es hierhin schicken (POST, ohne Schlüssel). So sieht ein passendes aus:\n\n${v.html}\n\nDanke dir`,
        `Hello,\n\nplease put our page for enquiries into the website. Whatever somebody writes there is with us at once.\n\nBest right inside the page, where the contact form is today:\n\n${v.frame}\n\nAlso as a link or a button “Enquiry”, in the menu for example:\n\n${v.url}\n\nIf the form you have now should stay, it can send to us (POST, no key needed). This one would do:\n\n${v.html}\n\nThank you`,
      ),
  );
</script>

{#if it.fault && !v}<Fault fault={it.fault} again={it.again} small />
{:else if !v}<div class="wait" style:height="264px"></div>
{:else}
  <div class="door">
    {#if v.on}<Peek src="/ask" title={t("So sieht eure Anfrageseite aus", "What your page for enquiries looks like")} />{/if}
    <div class="side">
      {#if v.on}
        {#if !brief}<p>{t("Wer dort etwas schreibt, steht Sekunden später auf Heute: wer das ist, was gewünscht wird, und eine Antwort zum Abschicken.", "Whoever writes there is on Today seconds later: who it is, what they want, and an answer ready to send.")}</p>{/if}
        <div class="acts">
          <Copy main text={letter ?? ""} label={t("Nachricht für eure Webseite kopieren", "Copy the message for your website")} />
        </div>
        <p class="mute small">{t("Schick sie an, wer eure Webseite macht. Alles, was man dafür braucht, steht drin.", "Send it to whoever makes your website. Everything they need is in it.")}</p>
        <div class="acts">
          <Copy text={v.url} label={t("Link kopieren", "Copy the link")} />
          <button class="b" onclick={() => (code = true)}>{t("Code für Messe und Auto", "Code for the fair and the van")}</button>
          <a class="b" href={v.url} target="_blank" rel="noreferrer">{t("Ansehen", "Open it")}</a>
        </div>
      {:else}
        <p>{t("Die Anfrageseite ist zu. Wer sie öffnet, liest, dass hier gerade keine Anfragen ankommen.", "The page for enquiries is closed. Whoever opens it reads that enquiries do not arrive here right now.")}</p>
        <div class="acts"><button class="b p" disabled={doing.now} onclick={() => save({ on: true }, t("Die Anfrageseite ist wieder offen.", "The page for enquiries is open again."))}>{t("Wieder öffnen", "Open it again")}</button></div>
      {/if}
      {#if v.on && !v.website}<p class="t2 small">{t("Damit sie im Rahmen auf eurer Webseite stehen darf, brauche ich noch deren Adresse.", "For it to stand inside your website, I still need its address.")} <a class="lk" href="/settings#us">{t("Oben eintragen", "Enter it above")}</a></p>{/if}
    </div>
  </div>
  {#if v.on && !v.privacy && !v.looking}
    <form class="legal" onsubmit={(e) => (e.preventDefault(), save({ privacy }, t("Steht jetzt auf beiden Seiten.", "Both pages link it now.")))}>
      <p>{t("Unter die Seite gehört ein Link auf eure Datenschutzerklärung. Ich habe keine gefunden.", "The page needs a link to your privacy notice. I have not found one.")}</p>
      <div class="acts"><input class="in" bind:value={privacy} placeholder="example.com/datenschutz" aria-label={t("Adresse eurer Datenschutzerklärung", "Address of your privacy notice")} /><button class="b" disabled={doing.now || !privacy.trim()}>{t("Speichern", "Save")}</button></div>
    </form>
  {/if}
  {#if !brief && v.on}
    <div class="rest">
      {#if (here.team?.length ?? 0) > 1}
        <label class="line"><span>{t("Neue Anfragen bekommt", "New enquiries go to")}</span><select value={v.for} disabled={doing.now} onchange={(e) => save({ for: e.currentTarget.value }, e.currentTarget.value ? t(`Neue Anfragen liegen jetzt bei ${first(e.currentTarget.selectedOptions[0]!.text)}.`, `New enquiries are with ${first(e.currentTarget.selectedOptions[0]!.text)} now.`) : t("Neue Anfragen nimmt jetzt, wer zuerst kommt.", "Whoever comes first takes new enquiries now."))}><option value="">{t("Wer zuerst kommt", "Whoever comes first")}</option>{#each here.team ?? [] as c (c.sub)}<option value={c.sub}>{c.name}</option>{/each}</select></label>
      {/if}
      <div class="line">
        <span class="t2">{v.in ? t(`${some(v.in, "Anfrage", "Anfragen")} in den letzten 30 Tagen.`, `${some(v.in, "enquiry", "enquiries")} in the last 30 days.`) : t("In den letzten 30 Tagen kam noch keine Anfrage.", "No enquiry in the last 30 days yet.")}</span>
        <span class="acts">
          {#if v.out}<button class="b" onclick={() => (out = true)}>{t(`${v.out} aussortiert`, `${v.out} thrown out`)}</button>{/if}
          <button class="b q" disabled={doing.now} onclick={() => save({ on: false }, t("Die Anfrageseite ist zu.", "The page for enquiries is closed."))}>{t("Seite schließen", "Close the page")}</button>
        </span>
      </div>
    </div>
  {/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  {#if code}<Code url={v.url} title={t("Code zur Anfrageseite", "Code for your page")} file={t("anfrage-code", "enquiry-code")} onclose={() => (code = false)} />{/if}
  {#if out}<Out onclose={() => (out = false)} />{/if}
{/if}

<style>
  .door {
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
    max-width: 58ch;
    text-wrap: pretty;
  }
  .legal {
    display: grid;
    gap: 10px;
    margin-top: var(--s5);
    padding: var(--s4);
    border-radius: var(--r-md);
    background: var(--field);
  }
  .legal .in {
    width: min(320px, 100%);
  }
  .rest {
    margin-top: var(--s5);
  }
  .line {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 16px;
    padding: 8px 0;
  }
  select {
    min-height: 36px;
    padding: 6px 12px;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--edge);
  }
</style>
