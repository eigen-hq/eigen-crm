<script lang="ts">
  // One thing that was said, in full.
  import { daysTo, Doing, fileURL, talk, t, tell, when } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Prose from "@cell/app/Prose.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { data, say } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, kinds } from "../api";
  import Change from "./Change.svelte";

  let { id, onclose }: { id: number; onclose: () => void } = $props();
  const m = data(() => api.getMoment({ id }), ["moment"]);
  const doing = new Doing();
  const x = $derived(m.value);
  const mail = $derived(x?.kind === "mail" || x?.kind === "enquiry"); // somebody else's words: never drawn as anything but text
  const from = $derived(x?.heads.from.name || x?.heads.from.address || "");
  const people = (l: { name?: string; address: string }[] | null | undefined) => (l ?? []).map((w) => w.name || w.address).join(", ");
  const why = (b: { to: string[] | null; why: string }) => {
    const to = (b.to ?? []).join(", ");
    return b.why === "gone" ? t(`Die Adresse ${to} gibt es nicht oder nicht mehr.`, `The address ${to} does not exist, or no longer.`) : b.why === "full" ? t(`Das Postfach ${to} ist voll.`, `The mailbox ${to} is full.`) : t(`Der Mailserver von ${to} hat sie nicht angenommen.`, `The mail server of ${to} did not take it.`);
  };
  const out = () =>
    doing.do(async () => {
      await api.leaveOut({ momentId: id });
      onclose();
      tell(t("Gehört nicht mehr dazu.", "No longer part of it."), { undo: true });
    });
</script>

<Sheet wide title={x?.title || (x ? say(kinds[x.kind].name) : t("Einen Moment", "One moment"))} {onclose}>
  {#if m.fault}<Fault fault={m.fault} again={m.again} />
  {:else if !x}<div class="wait" style:height="240px"></div>
  {:else}
    <div class="m">
      <div class="top">
        {#if mail && from}<Avatar name={from} size={36} />{:else}<span class="ic"><Icon name={kinds[x.kind].icon} size={18} /></span>{/if}
        <div>
          <b>{mail ? from : say(kinds[x.kind].name)}</b>
          <small>{when(x.at)}{#if mail && x.heads.to?.length}{t(", an ", ", to ")}{people(x.heads.to)}{/if}{#if x.heads.cc?.length}{t(", Kopie an ", ", copy to ")}{people(x.heads.cc)}{/if}{#if x.place}, {x.place}{/if}</small>
        </div>
      </div>
      {#if x.back}
        <div class="back">
          <b>{t("Diese Mail kam nicht an", "This mail did not arrive")}</b>
          <p>{why(x.back)} {t("Dort hat sie also niemand gelesen.", "So nobody there has read it.")}{#if daysTo(x.at) > -14}{" "}{t("Den nächsten Schritt dazu lege ich dir auf Heute.", "I put the next step for it on Today.")}{/if}</p>
        </div>
      {/if}
      {#if x.many}<p class="t2">{t("Das ging an viele auf einmal.", "This went to many at once.")} <a class="lk" href="/many/{x.many}" onclick={onclose}>{t("Die ganze Rundmail", "The whole message")}</a></p>{/if}
      {#if x.text}<div class="text">{#if mail}{x.text}{:else}<Prose text={x.text} />{/if}</div>
        {#if x.foot}<div class="text below">{x.foot}</div>{/if}
      {:else}<p class="mute">{x.kind === "meeting" && x.state === "off" ? t("Der Termin fand nicht statt.", "The meeting did not take place.") : x.kind === "meeting" ? t("Dazu steht noch nichts hier. Erzähl mir nach dem Termin, wie es war.", "Nothing here yet. Tell me how it went after the meeting.") : x.dir === "none" ? t("Niemand ging ran.", "Nobody picked up.") : t("Hier steht kein Text.", "There is no text here.")}</p>{/if}
      {#if x.booked && x.state !== "off" && Date.parse(x.at) > Date.now()}<Change m={x} changed={onclose} />{/if}
      {#if x.files.length}
        <div class="acts">
          {#each x.files as f, i (i)}
            {#if f.id}<a class="tag" href={fileURL(f.id)} target="_blank"><Icon name="clip" size={12} />{f.name}</a>{:else}<span class="tag" title={t("Liegt im Postfach", "Lies in the mailbox")}><Icon name="clip" size={12} />{f.name}</span>{/if}
          {/each}
        </div>
      {/if}
    </div>
  {/if}
  {#snippet foot()}
    {#if x}
      <button class="b" onclick={() => (onclose(), talk.begin({ ref: `moment/${id}`, label: x.title || say(kinds[x.kind].name), ask: t("Was ist damit?", "What about it?") }))}><Icon name="ai" size={14} />{t("Dazu etwas sagen", "Say something about it")}</button>
      <Menu up label={t("Mehr", "More")} items={[{ label: t("Gehört nicht hierher", "Does not belong here"), press: out }]}><Icon name="dots" size={16} /></Menu>
    {/if}
  {/snippet}
</Sheet>

<style>
  .m {
    display: grid;
    gap: 20px;
  }
  .top {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .top div {
    display: grid;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .ic {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: var(--field);
  }
  .text {
    font-size: var(--t-lead);
    line-height: 1.6;
    white-space: pre-line;
    overflow-wrap: anywhere;
    user-select: text;
  }
  .back {
    display: grid;
    gap: 4px;
    padding: 14px 16px;
    border-radius: var(--r-md);
    background: var(--field);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
  .below {
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
