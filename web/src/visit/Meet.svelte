<script lang="ts">
  // Picking a time with somebody from the company, and later the time that was picked: see it, move
  // it, call it off. One thing at a time.
  import Fault from "@cell/app/Fault.svelte";
  import type { Fault as Broken } from "@cell/app/api";
  import Public from "@cell/app/Public.svelte";
  import { asFault, house, visit } from "@cell/app/visit";
  import { t } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { onMount, tick } from "svelte";
  import Times from "./Times.svelte";

  type Page = { name: string; minutes: number; place?: string; zone: string; times: string[]; token?: string; start?: string; off?: boolean; past?: boolean; mail?: boolean };
  const [, , slug = "", first = ""] = location.pathname.split("/");
  let token = $state(first), v = $state.raw<Page>();
  let fault = $state.raw<Broken>(), lost = $state.raw<Broken>(), busy = $state(false);
  let start = $state(""), moving = $state(false), sure = $state(false), news = $state<"" | "booked" | "moved" | "off">("");
  let name = $state(""), mail = $state(""), phone = $state(""), text = $state(""), trap = $state("");
  let title = $state<HTMLElement>(), form = $state<HTMLFormElement>();
  const api = $derived(`/meet/api/${slug}${token ? `/${token}` : ""}`);
  const wrong = (code: string) => (fault?.code === code ? [fault.message, fault.detail, fault.next].filter(Boolean).join(" ") : "");
  const beside = $derived(!!fault && !["name", "mail", "phone", "text"].includes(fault.code));

  const locale = t("de-DE", "en-GB");
  const at = (iso: string, o: Intl.DateTimeFormatOptions, plus = 0) => new Intl.DateTimeFormat(locale, o).format(new Date(Date.parse(iso) + plus * 6e4));
  const date = (iso: string) => at(iso, { weekday: "long", day: "numeric", month: "long" });
  const hour = (iso: string, plus = 0) => at(iso, { hour: "2-digit", minute: "2-digit" }, plus);
  const link = (place = "") => /^https:\/\/\S+$/.test(place);
  const how = $derived(!v ? "" : !v.place ? news === "booked" ? t(`${v.name} ruft Sie unter ${phone.trim()} an.`, `${v.name} calls you at ${phone.trim()}.`) : t(`${v.name} ruft Sie an.`, `${v.name} calls you.`) : link(v.place) ? t("Per Video. Den Link bekommen Sie mit der Bestätigung.", "By video. The link comes with the confirmation.") : v.place);

  const load = async () => (v = await visit<Page>(api));
  onMount(() => void load().catch((e) => (lost = asFault(e))));
  const see = async () => (await tick(), scrollTo({ top: 0 }), title?.focus({ preventScroll: true }));
  async function go(f: () => Promise<unknown>) {
    if (busy) return;
    busy = true;
    fault = undefined;
    try {
      await f();
      await see();
    } catch (e) {
      const broken = asFault(e);
      if (broken.code === "taken") {
        start = "";
        await load().catch(() => {});
      }
      fault = broken;
      await tick();
      form?.querySelector<HTMLElement>("[aria-invalid=true]")?.focus();
    } finally {
      busy = false;
    }
  }
  const choose = (x: string) => (moving ? void go(async () => ((v = await visit<Page>(`${api}/move`, { start: x })), (moving = false), (news = "moved"))) : ((fault = undefined), (start = x), void see()));
  const book = (e: Event) => {
    e.preventDefault();
    void go(async () => {
      const got = await visit<Page>(`${api}/book`, { start, name, mail, phone, text, trap, zone: Intl.DateTimeFormat().resolvedOptions().timeZone, took: Math.round(performance.now()) });
      v = got;
      news = "booked";
      token = got.token ?? "";
      // Opened again, this address shows the appointment and not a page to book one more.
      history.replaceState(null, "", `/meet/${slug}/${token}${location.search}`);
    });
  };
  const off = () => go(async () => ((v = await visit<Page>(`${api}/cancel`, {})), (sure = false), (news = "off")));
  const move = () => go(async () => ((sure = false), await load(), (moving = true)));
  const ask = async (x: boolean) => ((sure = x), await tick(), document.getElementById(x ? "sure" : "off")?.focus());
</script>

{#snippet slot(iso: string)}
  <div class="slot">
    <span class="leaf" aria-hidden="true"><small>{at(iso, { month: "short" })}</small><b>{at(iso, { day: "numeric" })}</b></span>
    <p><b>{date(iso)}</b><span>{t(`${hour(iso)} bis ${hour(iso, v!.minutes)}\u00a0Uhr`, `${hour(iso)} to ${hour(iso, v!.minutes)}`)}</span></p>
  </div>
{/snippet}

<Public>
  {#if lost}<Fault fault={lost} />
  {:else if !v}<div class="wait line"></div><div class="wait big"></div>
  {:else if token && !moving}
    <div class="top">
      <h1 class="headline" tabindex="-1" bind:this={title}>
        {#if v.off}{t("Der Termin ist abgesagt.", "The appointment is cancelled.")}
        {:else if v.past}{t("Dieser Termin ist vorbei.", "This appointment is over.")}
        {:else if news === "booked"}{t("Der Termin steht.", "You are booked in.")}
        {:else if news === "moved"}{t("Der Termin ist verschoben.", "The appointment has moved.")}
        {:else}{t(`Ihr Termin mit ${v.name}.`, `Your appointment with ${v.name}.`)}{/if}
      </h1>
      {#if news}
        <p class="lead">
          {#if news === "off"}{v.mail ? t(`${v.name} weiß Bescheid. Eine Mail nimmt den Termin auch aus Ihrem Kalender.`, `${v.name} has been told. An email will take it out of your calendar too.`) : t(`${v.name} weiß Bescheid.`, `${v.name} has been told.`)}
          {:else if v.mail}{t("Die Bestätigung kommt gleich per Mail, mit dem Eintrag für Ihren Kalender.", "The confirmation will be in your inbox in a moment, with the entry for your calendar.")}
          {:else}{t("Eine Mail kommt dazu nicht. Am besten gleich in den Kalender damit.", "There will be no email about it, so it is best to add it to your calendar now.")}{/if}
        </p>
      {/if}
    </div>
    <section class="card" class:gone={v.off || v.past}>
      {@render slot(v.start!)}
      {#if !v.off && !v.past}
        <p class="how"><Icon name={v.place ? (link(v.place) ? "desktop" : "home") : "phone"} size={16} />{#if link(v.place)}<a class="lk" href={v.place} target="_blank" rel="noreferrer">{t("Zum Videogespräch", "To the video call")}</a>{:else}{how}{/if}</p>
        {#if fault}<Fault {fault} small />{/if}
        {#if sure}
          <div class="ask">
            <p role="alert">{t(`Den Termin wirklich absagen? ${v.name} erfährt es sofort.`, `Really cancel it? ${v.name} will be told right away.`)}</p>
            <div class="acts"><button class="b p l" id="sure" disabled={busy} onclick={off}>{t("Ja, absagen", "Yes, cancel it")}</button><button class="b l" onclick={() => ask(false)}>{t("Doch nicht", "Keep it")}</button></div>
          </div>
        {:else}
          <div class="acts">
            <a class="b l" class:p={news === "booked" && !v.mail} href="{api}/termin.ics" download="termin.ics"><Icon name="calendar" />{t("In den Kalender", "Add to my calendar")}</a>
            <button class="b l" disabled={busy} onclick={move}>{t("Verschieben", "Move it")}</button>
            <button class="b l" id="off" onclick={() => ask(true)}>{t("Absagen", "Cancel it")}</button>
          </div>
        {/if}
      {:else}<div class="acts"><a class="b p l" href="/meet/{slug}">{t("Neue Zeit aussuchen", "Pick a new time")}</a></div>{/if}
    </section>
  {:else if start}
    <div class="top">
      <h1 class="headline" tabindex="-1" bind:this={title}>{v.place ? t("Wer ist dabei?", "Who is joining?") : t("Wen dürfen wir anrufen?", "Who may we call?")}</h1>
    </div>
    <form class="card" novalidate onsubmit={book} bind:this={form}>
      <div class="picked">{@render slot(start)}<button type="button" class="b" onclick={() => ((start = ""), (fault = undefined), void see())}>{t("Andere Zeit", "Another time")}</button></div>
      <label class="field"><span>{t("Ihr Name", "Your name")}</span><input name="name" bind:value={name} autocomplete="name" required maxlength="120" aria-invalid={!!wrong("name")} aria-describedby={wrong("name") ? "w-name" : undefined} /></label>
      {#if wrong("name")}<p class="wrong" id="w-name">{wrong("name")}</p>{/if}
      <label class="field"><span>{t("Mailadresse", "Email address")}</span><input name="mail" type="email" bind:value={mail} autocomplete="email" required maxlength="254" aria-invalid={!!wrong("mail")} aria-describedby={wrong("mail") ? "w-mail" : undefined} /></label>
      {#if wrong("mail")}<p class="wrong" id="w-mail">{wrong("mail")}</p>{/if}
      {#if !v.place}
        <label class="field"><span>{t("Telefonnummer für den Anruf", "Phone number for the call")}</span><input name="phone" type="tel" bind:value={phone} autocomplete="tel" required maxlength="40" aria-invalid={!!wrong("phone")} aria-describedby={wrong("phone") ? "w-phone" : undefined} /></label>
        {#if wrong("phone")}<p class="wrong" id="w-phone">{wrong("phone")}</p>{/if}
      {/if}
      <label class="field"><span>{t("Worum geht es? (wenn Sie mögen)", "What is it about? (if you like)")}</span><textarea name="text" bind:value={text} maxlength="1500" aria-invalid={!!wrong("text")} aria-describedby={wrong("text") ? "w-what" : undefined}></textarea></label>
      {#if wrong("text")}<p class="wrong" id="w-what">{wrong("text")}</p>{/if}
      <input class="trap" name="your_website" bind:value={trap} tabindex="-1" autocomplete="off" aria-hidden="true" />
      {#if beside && fault}<Fault {fault} small />{/if}
      <div class="end"><button class="b p l" disabled={busy}>{busy ? t("Einen Moment", "One moment") : t("Termin buchen", "Book it")}</button><p class="mute small">{t("Wir nutzen Ihre Angaben nur für diesen Termin.", "We use this only for this appointment.")}</p></div>
    </form>
  {:else}
    <div class="top">
      <h1 class="headline" tabindex="-1" bind:this={title}>{moving ? t("Wann passt es besser?", "When suits you better?") : t("Wann passt es Ihnen?", "When does it suit you?")}</h1>
      <p class="lead">
        {#if moving}{t(`Bisher: ${date(v.start!)}, ${hour(v.start!)}\u00a0Uhr.`, `So far: ${date(v.start!)}, ${hour(v.start!)}.`)} <button class="lk" onclick={() => ((moving = false), (fault = undefined), void see())}>{t("Doch so lassen", "Leave it as it is")}</button>
        {:else if v.place}{t(`${v.minutes} Minuten mit ${v.name}.`, `${v.minutes} minutes with ${v.name}.`)} {how}
        {:else}{t(`${v.name} ruft Sie an und hat ${v.minutes} Minuten Zeit für Sie.`, `${v.name} will call you and has ${v.minutes} minutes for you.`)}{/if}
      </p>
    </div>
    {#if fault}<Fault {fault} small />{/if}
    {#if v.times?.length}<section class="card"><Times times={v.times} zone={v.zone} pick={choose} {busy} /></section>
    {:else}
      <section class="card none">
        <p class="t-title">{t("Gerade ist nichts frei.", "Nothing is free right now.")}</p>
        <p class="t2">{moving ? t("Der bisherige Termin bleibt, wie er ist.", "The appointment stays as it is.") : t("Schreiben Sie uns kurz, dann finden wir eine Zeit.", "Drop us a line and we will find a time.")}</p>
        {#if !moving}<div class="acts"><a class="b p l" href="/ask">{t("Kurz schreiben", "Drop us a line")}</a></div>{/if}
      </section>
    {/if}
  {/if}
</Public>

<style>
  .top,
  form,
  section:not(.none) {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s4);
  }
  .top {
    gap: var(--s3);
  }
  h1 {
    outline: 0;
  }
  .none {
    display: grid;
    gap: var(--s2);
  }
  .line {
    width: min(420px, 80%);
    height: 46px;
  }
  .big {
    height: 340px;
  }
  .slot {
    display: flex;
    align-items: center;
    gap: var(--s4);
  }
  .leaf {
    display: grid;
    flex: none;
    justify-items: center;
    width: 60px;
    overflow: hidden;
    padding-bottom: 7px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  .leaf small {
    width: 100%;
    margin-bottom: 5px;
    padding: 3px 0;
    background: var(--ink);
    color: var(--bg-page);
    font-size: var(--t-cap);
    text-align: center;
  }
  .leaf b {
    font-size: 1.5rem;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }
  .slot p {
    display: grid;
    font-size: var(--t-lead);
    line-height: 1.4;
  }
  .slot p b {
    font-size: var(--t-title);
    font-weight: 600;
    letter-spacing: var(--tr-t);
  }
  .gone .slot {
    opacity: 0.72;
  }
  .gone .slot p {
    text-decoration: line-through;
  }
  .picked {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding-bottom: var(--s4);
    border-bottom: 1px solid var(--hl);
  }
  .how {
    display: flex;
    align-items: center;
    gap: 10px;
    overflow-wrap: anywhere;
  }
  .ask {
    display: grid;
    gap: 12px;
  }
  .field :is(textarea, input) {
    min-height: 46px;
    font-size: var(--t-lead);
  }
  .field textarea {
    min-height: 76px;
    line-height: 1.5;
    resize: none;
    field-sizing: content;
  }
  [aria-invalid="true"] {
    box-shadow: inset 0 0 0 1.5px var(--bad) !important;
  }
  .wrong {
    margin-top: -8px;
    color: var(--bad-ink);
    line-height: 1.45;
  }
  .trap {
    position: absolute;
    left: -9999px;
  }
  .end {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px var(--s4);
  }
  .end p {
    flex: 1 1 220px;
  }
  button.lk {
    padding: 0;
    border: 0;
    background: none;
    font: inherit;
  }
  @media (max-width: 720px) {
    .end .b {
      justify-content: center;
      width: 100%;
    }
  }
</style>
