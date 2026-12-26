<script lang="ts">
  // A step a person does away from here: a call with what to say, a letter
  // to post, something to do. What came of it is told in one field, and the
  // rest follows from that.
  import { day, Doing, forCard, list, t, tell, time, when, type CardProps } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Tell from "@cell/app/Tell.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { untrack } from "svelte";
  import { api, type Moment } from "../api";
  import { calls, small } from "../calls.svelte";
  import NoAsk from "../parts/NoAsk.svelte";
  import Mind from "../parts/Mind.svelte";
  import Phone from "../parts/Phone.svelte";
  import Said from "../parts/Said.svelte";

  let { p, input, change, done }: CardProps = $props();
  let ticked = $state<Record<number, boolean>>({});
  let asked = $state.raw<Moment>();
  $effect(() => {
    if (p.kind === "call" && input.momentId) void api.getMoment({ id: input.momentId }).then((m) => (asked = m), () => {});
  });
  const points = $derived((input.points ?? []) as string[]);
  const copy = async (text: string) => {
    await navigator.clipboard.writeText(text);
    tell(t("Kopiert.", "Copied."));
  };
  // Nobody picked up: kept, and the call comes back at another time of day.
  const company = $derived(Number(input.companyId || /^company\/(\d+)$/.exec(p.ref ?? "")?.[1]) || 0);
  const missed = $derived((input.missed ?? []) as string[]);
  const doing = new Doing();
  const nobody = () =>
    doing.do(async () => {
      const r = await forCard(p.id, () => api.logCall({ companyId: company, who: input.who || undefined, reached: false }));
      if (!r) return;
      tell(r.mail ? t(`${r.missed} Mal niemand da. Ich bereite lieber eine kurze Mail vor.`, `Nobody there ${r.missed} times. I will write a short email instead.`) : r.again ? t(`Notiert. ${when(r.again).replace(/^./, (x) => x.toUpperCase())} liegt der Anruf wieder bereit.`, `Noted. I will bring the call back ${when(r.again)}.`) : t("Notiert.", "Noted."), { undo: true, about: p.title });
    });
  // Just called from here: what came of it is asked at the bottom (CallAsk.svelte).
  const asking = $derived(!done && !!company && calls.now?.companyId === company);
  $effect(() => {
    if (!asking || !(input.said?.trim() || input.tapes?.length)) return;
    // What was told here before goes along.
    const { said, tapes } = input;
    untrack(() => (calls.tell({ said, tapes }), change({ said: undefined, tapes: undefined })));
  });
  const today = new Date().toISOString();
  function print() {
    document.documentElement.classList.add("letter");
    addEventListener("afterprint", () => document.documentElement.classList.remove("letter"), { once: true });
    window.print();
  }
</script>

{#if company && !done}<Mind {company} brief tip={false} />{/if}
{#if asked}
  <Said name={asked.heads.from.name ?? ""} at={asked.at} text={asked.text ?? ""} />
  {#if asked.enquiryId && !done}<div class="acts noad"><NoAsk id={asked.enquiryId} /></div>{/if}
{/if}
{#if p.kind === "call" && input.phone}
  <div class="ring">
    <Phone class="phone" phone={input.phone} companyId={company} company={input.who || ""} who={input.who} card={p.id}><Icon name="phone" size={18} /><span><b>{input.phone}</b>{#if input.who}<small>{input.who}</small>{/if}</span></Phone>
    {#if !done && !asking && !small.current}<button class="b l" disabled={doing.now} onclick={nobody}>{t("Niemand da", "Nobody there")}</button>{/if}
  </div>
  {#if missed.length && !done}<p class="mute small">{t(`Schon versucht: ${list(missed.map((x) => `${day(x)} um ${time(x)}`))}.`, `Tried already: ${list(missed.map((x) => `${day(x)} at ${time(x)}`))}.`)}</p>{/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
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
    <textarea aria-label={t("Text des Briefs", "The letter")} readonly={done} value={input.text ?? ""} oninput={(e) => change({ text: e.currentTarget.value })}></textarea>
  </div>
  <div class="acts">
    <button class="b" onclick={print}><Icon name="book" size={14} />{t("Drucken", "Print")}</button>
    <button class="b" onclick={() => copy(`${input.address}\n\n${input.text}`)}><Icon name="copy" size={14} />{t("Kopieren", "Copy")}</button>
  </div>
{:else if input.address && p.kind !== "call"}
  <button class="addr" onclick={() => copy(input.address)} title={t("Adresse kopieren", "Copy the address")}><span>{input.address}</span><Icon name="copy" size={14} /></button>
{/if}
{#if p.kind === "call" && !done && !asking}
  <Tell kind="company" label={t("Was kam dabei heraus?", "What came of it?")} value={input.said ?? ""} set={(said) => change({ said })} tapes={input.tapes} keep={(tapes) => change({ tapes })} hint={t("Ein paar Worte reichen. Zusagen und den nächsten Schritt lese ich heraus.", "A few words are enough. I will find the promises and the next step in it.")} />
{:else if input.said}<p class="t2">{input.said}</p>{/if}

<style>
  .noad {
    margin: -8px 0 0 36px;
  }
  .ring {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
  }
  .ring :global(.phone) {
    display: inline-flex;
    align-items: center;
    gap: 14px;
    justify-self: start;
    min-height: 56px;
    padding: 8px 22px 8px 18px;
    border-radius: var(--r-pill);
    background: var(--field);
  }
  .ring :global(.phone:hover) {
    background: var(--tint2);
  }
  .ring :global(.phone span) {
    display: grid;
  }
  .ring :global(.phone b) {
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
</style>
