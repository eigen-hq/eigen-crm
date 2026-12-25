<script lang="ts">
  // What somebody meets who wants something from the company: what is it about, who are you, where
  // does the answer go. Then what really happens next, and nothing nobody can keep.
  import Fault from "@cell/app/Fault.svelte";
  import { Fault as Broken } from "@cell/app/api";
  import Public from "@cell/app/Public.svelte";
  import { asFault, house, visit } from "@cell/app/visit";
  import { day, daysTo, t } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { onMount, tick } from "svelte";

  type Thanks = { to: string; phone: boolean; day?: string; meet?: string; with?: string };
  // A form of the company's own website that did not get through: nobody types it twice.
  const kept = Object.entries(house.kept ?? {}), of = (names: RegExp) => kept.filter(([k]) => names.test(k)).map(([, v]) => v).join(" ").trim();
  // A link can bring who writes along, behind the #, which no server sees.
  const brings = new URLSearchParams(location.hash.slice(1));
  let text = $state(of(/message|nachricht|text|anliegen|comment|kommentar|frage|question|enquiry|inquiry|anfrage/i)), name = $state(of(/name/i) || (brings.get("name") ?? "")), reach = $state(of(/mail|contact|kontakt|reach|tel|phone|fon|mobil/i) || (brings.get("reach") ?? "")), trap = $state("");
  let fault = $state.raw<Broken | undefined>(house.fault && new Broken(house.fault)), busy = $state(false), closed = $state(false);
  let more = $state.raw<Thanks>(), sent = $state.raw<Thanks>();
  let title = $state<HTMLElement>(), form = $state<HTMLFormElement>();
  const wrong = (code: string) => (fault?.code === code ? [fault.message, fault.detail, fault.next].filter(Boolean).join(" ") : "");
  // Sent by a form of the website: only the thanks are left to say.
  const came = new URLSearchParams(location.search).get("sent");

  onMount(async () => {
    try {
      more = await visit<Thanks>("/ask/api/thanks");
      if (came === "mail" || came === "phone") sent = { ...more, to: "", phone: came === "phone" };
    } catch (e) {
      const f = asFault(e);
      if (f.code === "closed") (closed = true), (fault = f);
    }
  });
  async function send(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    fault = undefined;
    try {
      sent = await visit<Thanks>("/ask/api/new", { text, name, reach, trap, took: Math.round(performance.now()) });
      await tick();
      scrollTo({ top: 0 });
      title?.focus({ preventScroll: true });
    } catch (e) {
      fault = asFault(e);
      await tick();
      form?.querySelector<HTMLElement>("[aria-invalid=true]")?.focus();
    } finally {
      busy = false;
    }
  }
  const again = async () => ((sent = undefined), await tick(), form?.querySelector<HTMLInputElement>("[name=reach]")?.focus());
  const later = $derived.by(() => {
    if (!sent?.day) return "";
    const d = day(sent.day), then = daysTo(sent.day) === 1 ? t("Morgen", "Tomorrow") : t(`Am ${d}`, `On ${d}`);
    return t(`Um diese Zeit arbeitet hier meist niemand. ${then} geht es weiter.`, `There is usually nobody here at this hour. ${then} we are back.`);
  });
</script>

<Public>
  {#if sent}
    <div class="done">
      <span class="ok"><Icon name="check" size={26} /></span>
      <h1 class="headline" tabindex="-1" bind:this={title}>{t("Danke, Ihre Nachricht ist da.", "Thank you, your message is here.")}</h1>
      <p class="lead">
        {#if !sent.to}{sent.phone ? t("Wir lesen es und rufen Sie an.", "We will read it and call you.") : t("Wir lesen es und antworten Ihnen per Mail.", "We will read it and reply by email.")}
        {:else if sent.phone}{t("Wir lesen es und rufen Sie an unter", "We will read it and call you on")} <b>{sent.to}</b>.
        {:else}{t("Wir lesen es und schreiben Ihnen an", "We will read it and write to you at")} <b>{sent.to}</b>.{/if}
        {later}
      </p>
      {#if sent.to}<p class="t2">{sent.phone ? t("Stimmt die Nummer nicht?", "Is the number wrong?") : t("Stimmt die Adresse nicht?", "Is the address wrong?")} <button class="lk" onclick={again}>{t("Noch einmal schreiben", "Write again")}</button></p>{/if}
    </div>
    {#if sent.meet}
      <a class="card go" href={sent.meet}><Icon name="calendar" size={20} /><span><b>{t("Lieber gleich sprechen?", "Would you rather talk?")}</b><small>{t(`Suchen Sie sich eine Zeit mit ${sent.with} aus.`, `Pick a time with ${sent.with}.`)}</small></span><Icon name="arrow" size={16} /></a>
    {/if}
  {:else if closed && fault}<Fault {fault} />
  {:else}
    <h1 class="headline">{t("Was können wir für Sie tun?", "What can we do for you?")}</h1>
    <form class="card" novalidate onsubmit={send} bind:this={form}>
      <label class="field">
        <span>{t("Worum geht es?", "What is it about?")}</span>
        <textarea name="text" bind:value={text} required maxlength="4000" aria-invalid={!!wrong("text")} aria-describedby={wrong("text") ? "w-text" : undefined}></textarea>
      </label>
      {#if wrong("text")}<p class="wrong" id="w-text">{wrong("text")}</p>{/if}
      <div class="two">
        <label class="field"><span>{t("Ihr Name", "Your name")}</span><input name="name" bind:value={name} autocomplete="name" maxlength="120" /></label>
        <label class="field">
          <span>{t("Mailadresse oder Telefonnummer", "Email address or phone number")}</span>
          <input name="reach" bind:value={reach} autocomplete="email" autocapitalize="none" spellcheck="false" required maxlength="254" aria-invalid={!!wrong("reach")} aria-describedby={wrong("reach") ? "w-reach" : undefined} />
        </label>
      </div>
      {#if wrong("reach")}<p class="wrong" id="w-reach">{wrong("reach")}</p>{/if}
      <!-- No person sees it, so whoever fills it in is a program. -->
      <input class="trap" name="your_website" bind:value={trap} tabindex="-1" autocomplete="off" aria-hidden="true" />
      {#if fault && !wrong("text") && !wrong("reach")}<Fault {fault} small />{/if}
      <div class="end">
        <button class="b p l" disabled={busy}>{busy ? t("Einen Moment", "One moment") : t("Abschicken", "Send")}</button>
        <p class="mute small">{t("Wir nutzen Ihre Angaben nur, um Ihnen zu antworten.", "We use this only to answer you.")}</p>
      </div>
    </form>
    {#if more?.meet}<p class="t2 talk">{t("Lieber gleich sprechen?", "Would you rather talk?")} <a class="lk" href={more.meet}>{t(`Eine Zeit mit ${more.with} aussuchen`, `Pick a time with ${more.with}`)}</a></p>{/if}
  {/if}
</Public>

<style>
  form,
  .done {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--s4);
  }
  .field span {
    font-size: var(--t-sm);
  }
  .field :is(textarea, input) {
    min-height: 46px;
    font-size: var(--t-lead);
  }
  .field textarea {
    min-height: 132px;
    line-height: 1.5;
    resize: none;
    field-sizing: content;
  }
  .two {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 260px), 1fr));
    gap: var(--s4);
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
    text-wrap: pretty;
  }
  .talk {
    padding: 0 var(--s5);
  }
  .ok {
    display: grid;
    place-items: center;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    background: color-mix(in oklch, var(--ok) 18%, transparent);
    color: var(--ink);
  }
  h1 {
    outline: 0;
  }
  b {
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  button.lk {
    padding: 0;
    border: 0;
    background: none;
    font: inherit;
  }
  .go {
    display: flex;
    align-items: center;
    gap: var(--s4);
    color: var(--ink);
  }
  .go span {
    display: grid;
    flex: 1;
    gap: 2px;
  }
  small {
    color: var(--t2);
    font-size: var(--t-sm);
  }
  @media (max-width: 720px) {
    .talk {
      padding: 0 var(--s4);
    }
    .end .b {
      justify-content: center;
      width: 100%;
    }
  }
</style>
