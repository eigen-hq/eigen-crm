<script lang="ts">
  // A step a person does away from here: a call with what to say, a letter
  // to post, something to do, a meeting to be ready for. What came of it is
  // told in one field, and the rest follows from that.
  import { say, t, tell, when, type CardProps } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Moment } from "../api";
  import NoAsk from "../parts/NoAsk.svelte";
  import Said from "../parts/Said.svelte";

  let { p, input, change, done }: CardProps = $props();
  let ticked = $state<Record<number, boolean>>({});
  let meeting = $state.raw<Moment>(), asked = $state.raw<Moment>();
  $effect(() => {
    if (p.kind === "brief" && input.momentId) void api.getMoment({ id: input.momentId }).then((m) => (meeting = m), () => {});
    if (p.kind === "call" && input.momentId) void api.getMoment({ id: input.momentId }).then((m) => (asked = m), () => {});
  });
  const points = $derived((input.points ?? []) as string[]);
  const copy = async (text: string) => {
    await navigator.clipboard.writeText(text);
    tell(t("Kopiert.", "Copied."));
  };
  const today = new Date().toISOString();
  function print() {
    document.documentElement.classList.add("letter");
    addEventListener("afterprint", () => document.documentElement.classList.remove("letter"), { once: true });
    window.print();
  }
</script>

{#if asked}
  <Said name={asked.heads.from.name ?? ""} at={asked.at} text={asked.text ?? ""} />
  {#if asked.enquiryId && !done}<div class="acts noad"><NoAsk id={asked.enquiryId} /></div>{/if}
{/if}
{#if p.kind === "call" && input.phone}
  <a class="phone" href="tel:{input.phone.replace(/[^+\d]/g, '')}"><Icon name="phone" size={18} /><span><b>{input.phone}</b>{#if input.who}<small>{input.who}</small>{/if}</span></a>
{/if}
{#if meeting}
  <p class="phone"><Icon name="calendar" size={18} /><span><b>{when(meeting.at)}</b>{#if meeting.place}<small>{meeting.place}</small>{/if}</span></p>
{/if}
{#if points.length}
  <ol class:steps={p.kind === "call"}>
    {#each points as x, i (i)}
      <li>
        {#if p.kind === "task" && !done}
          <button class="tick" class:on={ticked[i]} aria-pressed={!!ticked[i]} aria-label={x} onclick={() => (ticked[i] = !ticked[i])}><Icon name="check" size={12} /></button>
        {:else}<span class="nr">{i + 1}</span>{/if}
        <span class:off={ticked[i]}>{x}</span>
      </li>
    {/each}
  </ol>
{/if}
{#if p.kind === "letter"}
  <div class="paper" id="letter">
    <address>{input.address}</address>
    <time>{new Intl.DateTimeFormat(undefined, { dateStyle: "long" }).format(new Date(today))}</time>
    <textarea aria-label={t("Text des Briefs", "Text of the letter")} readonly={done} value={input.text ?? ""} oninput={(e) => change({ text: e.currentTarget.value })}></textarea>
  </div>
  <div class="acts">
    <button class="b" onclick={print}><Icon name="book" size={14} />{t("Drucken", "Print")}</button>
    <button class="b" onclick={() => copy(`${input.address}\n\n${input.text}`)}><Icon name="copy" size={14} />{t("Kopieren", "Copy")}</button>
  </div>
{:else if input.address && p.kind !== "call" && p.kind !== "brief"}
  <button class="addr" onclick={() => copy(input.address)} title={t("Adresse kopieren", "Copy the address")}><span>{input.address}</span><Icon name="copy" size={14} /></button>
{/if}
{#if p.kind === "call" && !done}
  <label class="field">
    <span>{t("Was kam dabei heraus?", "What came of it?")}</span>
    <textarea value={input.said ?? ""} placeholder={t("Ein paar Worte reichen. Zusagen und den nächsten Schritt lese ich heraus.", "A few words are enough. I will find the promises and the next step in it.")} oninput={(e) => change({ said: e.currentTarget.value })}></textarea>
  </label>
{:else if input.said}<p class="t2">{input.said}</p>{/if}

<style>
  .noad {
    margin: -8px 0 0 36px;
  }
  .phone {
    display: inline-flex;
    align-items: center;
    gap: 14px;
    justify-self: start;
    min-height: 56px;
    padding: 8px 22px 8px 18px;
    border-radius: var(--r-pill);
    background: var(--field);
  }
  a.phone:hover {
    background: var(--tint2);
  }
  .phone span {
    display: grid;
  }
  .phone b {
    font-size: var(--t-lead);
    font-variant-numeric: tabular-nums;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  ol {
    display: grid;
    gap: 10px;
    max-width: 62ch;
  }
  li {
    display: flex;
    gap: 12px;
    line-height: 1.5;
  }
  .nr,
  .tick {
    flex: none;
    display: grid;
    place-items: center;
    width: 22px;
    height: 22px;
    border-radius: 50%;
    font-size: var(--t-cap);
    font-variant-numeric: tabular-nums;
  }
  .nr {
    background: var(--field);
    color: var(--t2);
  }
  .tick {
    padding: 0;
    border: 0;
    background: none;
    box-shadow: inset 0 0 0 1.5px var(--hl3);
    color: transparent;
  }
  .tick:hover {
    color: var(--ink);
  }
  .tick.on {
    background: var(--ink);
    box-shadow: none;
    color: var(--bg-page);
  }
  .off {
    color: var(--mute);
    text-decoration: line-through;
  }
  .paper {
    display: grid;
    gap: 20px;
    padding: 24px;
    border-radius: var(--r-md);
    background: var(--bg-page);
    box-shadow: inset 0 0 0 1px var(--hl);
  }
  address {
    font-style: normal;
    white-space: pre-line;
  }
  time {
    justify-self: end;
    color: var(--mute);
  }
  .paper textarea {
    width: 100%;
    min-height: 200px;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
    font-size: var(--t-lead);
    line-height: 1.6;
    resize: none;
    field-sizing: content;
  }
  .addr {
    display: flex;
    justify-content: space-between;
    gap: 24px;
    justify-self: start;
    padding: 14px 16px;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    text-align: left;
    line-height: 1.5;
    white-space: pre-line;
  }
  .field textarea {
    min-height: 76px;
  }
</style>
