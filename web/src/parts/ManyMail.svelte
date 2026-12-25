<script lang="ts">
  // The mails of one message, to flip through: exactly what each of them gets. Before it goes out one writes
  // on it, for all at once or for this one alone.
  import { day, Doing, num, ofDay, onDay, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import Files from "@cell/app/Files.svelte";
  import { api, type ManyWhole } from "../api";
  import Attach from "./Attach.svelte";
  let { v, i = $bindable(0), again, onwrite }: { v: ManyWhole; i?: number; again: () => void; /** Somebody typed and has not said yet for whom. */ onwrite?: (open: boolean) => void } = $props();
  const doing = new Doing();
  const at = $derived(Math.min(i, Math.max(0, v.to.length - 1)));
  const g = $derived(v.to[at]);
  const edit = $derived(v.state === "draft");
  const common = $derived(v.texts[g?.way || "sie"] ?? { subject: "", text: "" });
  const own = $derived(!!g?.ownText);
  const stands = $derived({ subject: g?.ownSubject || common.subject, text: g?.ownText || common.text });
  let typed = $state.raw<{ subject: string; text: string }>();
  const now = $derived(typed ?? stands);
  const open = $derived(!!typed && (typed.subject.trim() !== stands.subject || typed.text.trim() !== stands.text));
  $effect(() => onwrite?.(open));
  const hint = $derived(v.hints?.[g?.way || "sie"]);

  const save = (f: () => Promise<unknown>, said = "") =>
    doing.do(async () => {
      await f();
      typed = undefined;
      again();
      if (said) tell(said, { undo: true });
    }, true);
  const all = () => save(() => api.changeMany({ id: v.id, way: g!.way, subject: now.subject, text: now.text }));
  const alone = () => save(() => api.changeOneOfMany({ id: v.id, companyId: g!.companyId, subject: now.subject === common.subject ? "" : now.subject, text: own ? now.text : [g!.hello, now.text.trim(), g!.more].filter(Boolean).join("\n\n") }));
  const one = (x: Partial<Parameters<typeof api.changeOneOfMany>[0]>, said = "") => save(() => api.changeOneOfMany({ id: v.id, companyId: g!.companyId, ...x }), said);
  const probe = () =>
    doing.do(async () => {
      const { to } = await api.tryMany({ id: v.id, companyId: g!.companyId });
      tell(t(`Ist unterwegs an ${to}.`, `On its way to ${to}.`));
    }, true);

  const ways = [["du", t("Per Du schreiben", "Write in German, with “du”")], ["sie", t("Per Sie schreiben", "Write in German, with “Sie”")], ["en", t("Auf Englisch schreiben", "Write in English")]] as const;
  const voice = $derived.by(() => {
    if (!g?.way || own) return "";
    const like = g.fixed ? t("wie du gesagt hast", "as you said") : g.learned ? t(`wie in der Mail ${ofDay(g.learned)}`, `as in the email ${ofDay(g.learned)}`) : g.way === "sie" ? t("weil ich es nicht besser weiß", "my best guess") : "";
    const how = { du: t("Per Du", "With “du”"), sie: t("Per Sie", "With “Sie”"), en: t("Auf Englisch", "In English") }[g.way as "du" | "sie" | "en"];
    return like ? `${how}, ${like}.` : `${how}.`;
  });
  const items = $derived([
    ...(g?.others ?? []).filter((o) => !o.no).map((o) => ({ label: t(`Lieber an ${o.name}`, `To ${o.name} instead`), hint: o.role || (o.lastAt ? t(`Zuletzt ${day(o.lastAt)}`, `Last ${day(o.lastAt)}`) : ""), press: () => void one({ personId: o.personId }) })),
    ...((g?.others ?? []).some((o) => !o.no) ? ["-" as const] : []),
    ...ways.filter(([w]) => w !== g?.way && !own).map(([w, label]) => ({ label, press: () => void one({ way: w }) })),
    ...(g?.more && !own ? [{ label: t("Den Satz nur für sie weglassen", "Leave out the sentence only for them"), press: () => void one({ text: [g!.hello, common.text].join("\n\n") }) }] : []),
  ]);
</script>

{#if g}
  <div class="paper" class:edit>
    <div class="top">
      <Avatar name={g.name || g.company} size={36} />
      <p class="to"><b class="cut">{g.name || g.mail}</b><small class="cut" title={g.mail}>{g.company}, {g.mail}</small></p>
      {#if v.to.length > 1}
        <div class="flip">
          <button class="b round" aria-label={t("Die davor", "Previous")} disabled={!at || open} onclick={() => (i = at - 1)}><Icon name="back" size={14} /></button>
          <small aria-live="polite">{t(`${num(at + 1)} von ${num(v.to.length)}`, `${num(at + 1)} of ${num(v.to.length)}`)}</small>
          <button class="b round" aria-label={t("Die nächste", "Next")} disabled={at === v.to.length - 1 || open} onclick={() => (i = at + 1)}><Icon name="arrow" size={14} /></button>
        </div>
      {/if}
    </div>
    {#if edit}<input class="subject" aria-label={t("Betreff", "Subject")} value={now.subject} oninput={(e) => (typed = { ...now, subject: e.currentTarget.value })} />{:else}<p class="subject">{now.subject}</p>{/if}
    {#key g.companyId}
      <div class="text">
        {#if !own}<p>{g.hello}</p>{/if}
        {#if edit}<textarea aria-label={t(`Text der Mail an ${g.company}`, `The email to ${g.company}`)} value={now.text} oninput={(e) => (typed = { ...now, text: e.currentTarget.value })}></textarea>{:else}<p>{now.text}</p>{/if}
        {#if g.more && !own}<p class="more" title={g.quote ? t(`Weil es dort heißt: „${g.quote}“`, `Because it says: “${g.quote}”`) : undefined}>{g.more}</p>{/if}
        <p class="sig">{v.signature[g.way || "sie"]}</p>
        {#if hint}<p class="hint">{hint}</p>{/if}
      </div>
    {/key}
    {#if open || (doing.now && typed)}
      <div class="acts keep">
        {#if doing.now}<p class="agentv">{t("Ich übertrage es und schaue noch einmal, wer sie bekommen darf.", "I will apply it to the others and check again who may get it.")}</p>
        {:else}
          {#if own}<button class="b p" onclick={alone}>{t("Übernehmen", "Keep it")}</button>
          {:else}<button class="b p" onclick={all}>{t("Bei allen ändern", "Change it for all")}</button><button class="b" onclick={alone}>{t(`Nur bei ${g.company}`, `Only for ${g.company}`)}</button>{/if}
          <button class="b q" onclick={() => (typed = undefined)}>{t("Verwerfen", "Discard")}</button>
        {/if}
      </div>
    {/if}
  </div>
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  {#if edit}<Attach input={{ fileIds: v.files?.map((f) => f.id) ?? [], text: common.text }} change={(x) => x.fileIds && void save(() => api.changeMany({ id: v.id, fileIds: x.fileIds }))} done={false} />
  {:else if v.files?.length}<Files ids={v.files.map((f) => f.id!)} />{/if}
  {#if edit}
    <div class="about">
      <p>
        {#if own}{t("Eine eigene Mail, nur für sie.", "An email of their own.")} <button class="lk" onclick={() => one({ text: "" })}>{t("Doch die gemeinsame", "Back to the shared text")}</button>
        {:else}{#if g.others?.length && g.lastAt}{t(`${g.name}, weil ihr dort zuletzt miteinander zu tun hattet, ${onDay(g.lastAt)}.`, `${g.name}, because that is who you last dealt with there, ${onDay(g.lastAt)}.`)}{/if} {voice}{/if}
      </p>
      <div class="acts">
        <button class="b" disabled={doing.now || open} onclick={() => one({ out: true }, t(`${g.company} bekommt sie nicht.`, `${g.company} will not get it.`))}>{t("Herausnehmen", "Take out")}</button>
        <button class="b" disabled={doing.now || open || !v.from} onclick={probe}>{t("Probe an mich", "Send me a sample")}</button>
        {#if items.length}<Menu label={t(`Mehr zu ${g.company}`, `More on ${g.company}`)} {items}><Icon name="dots" size={16} /></Menu>{/if}
      </div>
    </div>
  {/if}
{/if}

<style>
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
  .edit:focus-within {
    box-shadow: inset 0 0 0 1.5px var(--hl3);
  }
  .top {
    display: flex;
    align-items: center;
    gap: 12px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--hl);
  }
  .to {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-cap);
  }
  .flip {
    display: flex;
    flex: none;
    align-items: center;
    gap: 8px;
  }
  .flip small {
    min-width: 58px;
    text-align: center;
    font-variant-numeric: tabular-nums;
  }
  .subject {
    width: 100%;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
    font-size: var(--t-lead);
    font-weight: 600;
  }
  .text {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 1.6em;
    font-size: var(--t-lead);
    line-height: 1.6;
    animation: fadein 0.25s var(--ease) both;
  }
  .text p {
    white-space: pre-line;
    overflow-wrap: anywhere;
  }
  textarea {
    display: block;
    width: 100%;
    min-height: 3.2em;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
    line-height: inherit;
    resize: none;
    field-sizing: content;
  }
  :is(input.subject, textarea) {
    border-bottom: 1px solid var(--edge);
    padding-bottom: 8px;
  }
  .more {
    padding-left: 12px;
    border-left: 2px solid var(--accent);
  }
  .sig {
    color: var(--mute);
  }
  .hint {
    padding-top: 12px;
    border-top: 1px solid var(--hl);
    color: var(--t2);
    font-size: var(--t-sm);
  }
  .about {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 10px 20px;
  }
  .about p {
    flex: 1 1 260px;
    color: var(--mute);
    font-size: var(--t-sm);
    line-height: 1.5;
  }
  @media (max-width: 45em) {
    .paper {
      padding: 16px;
    }
    .top {
      flex-wrap: wrap;
    }
    .flip {
      width: 100%;
      justify-content: space-between;
    }
  }
</style>
