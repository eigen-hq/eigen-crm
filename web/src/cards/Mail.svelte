<script lang="ts">
  // A mail that is ready, on paper one can write on. What leaves is seen
  // before the button that sends it, so what it answers stands below it.
  import { data, when, t, type CardProps } from "@cell/app";
  import { arrived } from "@cell/ui/keyboard";
  import Avatar from "@cell/app/Avatar.svelte";
  import Files from "@cell/app/Files.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import { holds } from "@cell/ui/holds";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Moment } from "../api";
  import { mine } from "../mine.svelte";
  import Mind from "../parts/Mind.svelte";
  import Attach from "../parts/Attach.svelte";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import NoAsk from "../parts/NoAsk.svelte";
  import Source from "../parts/Source.svelte";

  let { p, input, change, done }: CardProps = $props();
  let whole = $state(false), heads = $state(false);
  const answers = $derived(Number(input.replyTo ?? 0));
  const last = data(async (): Promise<Moment | undefined> => (answers ? await api.getMoment({ id: answers }) : undefined));
  const said = $derived(last.value);
  const theirs = $derived(said?.dir === "them");
  // Who gets it is part of the yes: people by their name, and whoever is not at this company stands out.
  const firm = data(async () => (input.companyId ? await api.getCompany({ id: input.companyId }) : undefined), ["person", "address"]);
  const named = (a: string) => firm.value?.people.find((p) => p.mails.includes(a.toLowerCase()))?.name || a;
  const names = (l?: string[]) => (l ?? []).map(named).join(", ");
  const strangers = $derived(firm.value ? [...(input.to ?? []), ...(input.cc ?? [])].filter((a: string) => named(a) === a && !(firm.value!.company.domain && a.toLowerCase().endsWith("@" + firm.value!.company.domain))) : []);
  const list = (v: string) => v.split(/[,;\s]+/).filter(Boolean);
  const boxes = $derived(mine.boxes.filter((b) => b.state !== "trouble"));
  const from = $derived(input.from || said?.heads.to?.find((w) => boxes.some((b) => b.address === w.address))?.address || boxes[0]?.address);
</script>

{#if input.companyId && !done}<Mind company={input.companyId} brief tip={false} />{/if}
<div class="paper">
  {#if heads && !done}
    <div class="heads">
      <label class="field"><span>{t("An", "To")}</span><input use:arrived value={(input.to ?? []).join(", ")} onchange={(e) => change({ to: list(e.currentTarget.value) })} /></label>
      <label class="field"><span>{t("Kopie an", "Copy to")}</span><input value={(input.cc ?? []).join(", ")} onchange={(e) => change({ cc: list(e.currentTarget.value) })} /></label>
      <label class="field wide"><span>{t("Betreff", "Subject")}</span><input value={input.subject ?? ""} oninput={(e) => change({ subject: e.currentTarget.value })} /></label>
    </div>
  {:else}
    <div class="top" class:two={boxes.length > 1 && !done}>
      <button class="to" disabled={done} onclick={() => (heads = true)} title={t("Empfänger und Betreff ändern", "Change recipient and subject")}>
        <b class="cut">{input.subject}</b>
        <small class="cut" title={(input.to ?? []).join(", ")}>{t("an", "to")} {names(input.to)}</small>
        {#if input.cc?.length}<small class="cut" title={input.cc.join(", ")}>{t("Kopie an", "copy to")} {names(input.cc)}</small>{/if}
      </button>
      {#if boxes.length > 1 && !done}
        <Menu class="from" label={`${t("von", "from")} ${from}, ${t("anderen Absender wählen", "choose another sender")}`} items={boxes.map((b) => ({ label: b.address, press: () => change({ from: b.address }) }))}><span class="cut">{t("von", "from")} {from}</span><Icon name="caret" size={10} /></Menu>
      {/if}
    </div>
  {/if}
  {#if strangers.length && !done}<p class="note"><Icon name="eye" size={14} />{strangers.length === 1 ? t(`${strangers[0]} gehört nicht zu ${firm.value?.company.name}.`, `${strangers[0]} does not belong to ${firm.value?.company.name}.`) : t(`${strangers.join(" und ")} gehören nicht zu ${firm.value?.company.name}.`, `${strangers.join(" and ")} do not belong to ${firm.value?.company.name}.`)}</p>{/if}
  <textarea aria-label={t("Text der Mail", "The email")} readonly={done} value={input.text ?? ""} oninput={(e) => change({ text: e.currentTarget.value })}></textarea>
  {#if mine.signature}<p class="sig">{mine.below(input.bye)}</p>{/if}
  <Attach {input} {change} {done} written={p.input.text} />
  {#if input.meeting}
    <p class="meet"><Icon name="calendar" size={14} />{t("Einladung liegt bei", "The invitation goes with it")}: {when(input.meeting.start)}{#if input.meeting.place}, {input.meeting.place}{/if}</p>
  {/if}
</div>
{#if input.basis === "no-ad" && !answers && !done && firm.value && !firm.value.contact.basis}<p class="mute small">{t("Sie haben euch noch nie geschrieben. So eine erste Mail darf nichts anbieten und nichts verkaufen.", "They have never written to you. A first email like this must not offer or sell anything.")}</p>{/if}
{#if answers}<div class="was" {@attach holds(`mail/${answers}`, !!said || !!last.fault, 120)}>{#if said}
  <button class="said" class:ours={!theirs} onclick={() => (whole = true)}>
    <Avatar name={said.heads.from.name || said.heads.from.address} size={28} />
    <span>
      <small>{theirs ? said.heads.from.name || said.heads.from.address : t("Deine letzte Mail", "Your last email")}, {when(said.at)}{said.enquiryId ? t(", über eure Webseite", ", through your website") : ""}</small>
      <span class="tx">{said.text?.replace(/\n{2,}/g, "\n")}</span>
      <Source />
    </span>
  </button>
  {#if theirs && said.files.some((f) => f.id)}<div class="with"><Files ids={said.files.flatMap((f) => f.id || [])} /></div>{/if}
  {#if said.enquiryId && !done}<div class="acts noad"><NoAsk id={said.enquiryId} from={said.heads.from.address} /></div>{/if}
{/if}</div>{/if}
{#if whole && said}<MomentSheet id={said.id} onclose={() => (whole = false)} />{/if}

<style>
  .was {
    display: grid;
    align-content: start;
    grid-template-columns: minmax(0, 1fr);
    gap: inherit;
  }
  .said {
    display: flex;
    gap: 12px;
    width: 100%;
    padding: 0;
    border: 0;
    background: none;
    text-align: left;
  }
  .said > span:last-child {
    display: grid;
    justify-items: start;
    gap: 4px;
    padding: 12px 16px;
    border-radius: 4px 18px 18px 18px;
    background: var(--field);
    transition: background var(--d1) var(--ease);
  }
  .said:hover > span:last-child {
    background: var(--tint2);
  }
  .noad {
    margin: -8px 0 0 36px;
  }
  .with {
    margin: -6px 0 0 40px;
  }
  .ours {
    opacity: 0.72;
  }
  .tx {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 4;
    line-clamp: 4;
    line-height: 1.5;
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
  .ours .tx {
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  small {
    color: var(--mute);
    font-size: var(--t-cap);
  }
  .paper {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
    padding: 18px 20px 20px;
    border-radius: var(--r-md);
    background: var(--bg-page);
    box-shadow: inset 0 0 0 1px var(--hl);
    transition: box-shadow var(--d1) var(--ease);
  }
  .paper:focus-within {
    box-shadow: inset 0 0 0 1.5px var(--hl3);
  }
  .top {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--hl);
  }
  .to {
    display: grid;
    min-width: 0;
    padding: 0;
    border: 0;
    background: none;
    text-align: left;
    opacity: 1;
  }
  .to b {
    font-weight: 500;
  }
  .to:not(:disabled):hover b {
    text-decoration: underline;
    text-decoration-color: var(--hl3);
    text-underline-offset: 3px;
  }
  .paper :global(.from) {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 24px;
    margin-block: -4px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--mute);
    font-size: var(--t-cap);
  }
  .heads {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 10px;
  }
  .wide {
    grid-column: 1 / -1;
  }
  textarea {
    display: block;
    width: 100%;
    min-height: 120px;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
    font-size: var(--t-lead);
    line-height: 1.6;
    resize: none;
    field-sizing: content;
  }
  textarea:not(:read-only) {
    padding-bottom: 12px;
    border-bottom: 1px solid var(--edge);
  }
  .sig {
    color: var(--mute);
    white-space: pre-line;
  }
  .note {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--t2);
    font-size: var(--t-sm);
    overflow-wrap: anywhere;
  }
  .meet {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-top: 12px;
    border-top: 1px solid var(--hl);
    color: var(--t2);
  }
  @media (max-width: 45em) {
    .said {
      gap: 8px;
    }
    .with {
      margin-left: 36px;
    }
    /* To whom and from where share a line. */
    .top {
      display: grid;
      grid-template-columns: minmax(0, 1fr);
    }
    .top > :global(*) {
      grid-area: 1 / 1;
    }
    .top > :global(.m) {
      align-self: end;
      justify-self: end;
      max-width: 56%;
    }
    .two .to small {
      max-width: 42%;
    }
    .paper :global(.from) {
      max-width: 100%;
    }
    .paper {
      padding: 16px;
    }
    .heads {
      grid-template-columns: 1fr;
    }
  }
</style>
