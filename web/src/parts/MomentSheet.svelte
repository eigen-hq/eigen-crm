<script lang="ts">
  // One thing that was said, in full.
  import { at, day, daysTo, Doing, talk, t, tell, view, when } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Menu from "@cell/app/Menu.svelte";
  import Prose from "@cell/app/Prose.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { data, local, say } from "@cell/app";
  import Tell from "@cell/app/Tell.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { arrived } from "@cell/ui/keyboard";
  import { api, dayOnly, kinds, toCome } from "../api";
  import Brief from "../cards/Brief.svelte";
  import Understood from "./Understood.svelte";

  let { id, onclose }: { id: number; onclose: () => void } = $props();
  const m = data(() => api.getMoment({ id }), ["moment", "x_taken", "fact", "promise", "deal", "person"]);
  const doing = new Doing();
  const x = $derived(m.value);
  /** A meeting to come: what was prepared for it stands here until it begins. */
  const ahead = $derived(x?.kind === "meeting" && x.state !== "off" && !!x.companyId && toCome(x));
  const mail = $derived(x?.kind === "mail" || x?.kind === "enquiry"); // somebody else's words: never drawn as anything but text
  const from = $derived(x?.heads.from.name || x?.heads.from.address || "");
  const people = (l: { name?: string; address: string }[] | null | undefined) => (l ?? []).map((w) => w.name || w.address).join(", ");
  const why = (b: { to: string[] | null; why: string }) => {
    const to = (b.to ?? []).join(", ");
    return b.why === "gone" ? t(`Die Adresse ${to} gibt es nicht oder nicht mehr.`, `The address ${to} does not exist, or not any more.`) : b.why === "full" ? t(`Das Postfach ${to} ist voll.`, `The mailbox ${to} is full.`) : t(`Der Mailserver von ${to} hat sie nicht angenommen.`, `The mail server of ${to} did not accept it.`);
  };
  const unread: Record<string, { de: string; en: string }> = {
    locked: { de: "Sie will ein Passwort, deshalb weiß ich nicht, was darin steht.", en: "It needs a password, so I do not know what is in it." },
    broken: { de: "Die Datei ist beschädigt, ich konnte sie nicht lesen.", en: "The file is damaged, I could not read it." },
    big: { de: "Die Datei ist sehr groß, ich habe sie nicht gelesen.", en: "The file is very big, I did not read it." },
    strange: { de: "Dieses Format kann ich nicht lesen.", en: "I cannot read this format." },
    blind: { de: "Auf dem Bild konnte ich nichts erkennen.", en: "I could not make out anything in the picture." },
    many: { de: "Es kamen viele Dateien auf einmal, diese habe ich nicht gelesen.", en: "Many files came at once, I did not read this one." },
  };
  /** A call, a visit, a note: put right here. A mail stays as it was written, and a meeting to come moves above. */
  const mine = $derived(!!x && !mail);
  let edit = $state<{ title: string; at: string; place: string; text: string }>(), was = "";
  const change = () => ((edit = { title: x!.title ?? "", at: dayOnly(x!) ? x!.at.slice(0, 10) : local(x!.at), place: x!.place ?? "", text: x!.text ?? "" }), (was = JSON.stringify(edit)));
  const save = () =>
    doing.do(async () => {
      const old = JSON.parse(was), y = Object.fromEntries(Object.entries(edit!).filter(([k, v]) => v !== old[k] && (k !== "at" || v)));
      if (Object.keys(y).length) (await api.updateMoment({ id, ...y, ...(y.at && { at: y.at.replace("T", " ") }) }), tell(t("Gespeichert.", "Saved."), { undo: true }));
      edit = undefined;
      m.again();
    }, true);
  const out = () =>
    doing.do(async () => {
      await api.leaveOut({ momentId: id });
      onclose();
      tell(t("Gehört nicht mehr dazu.", "Taken out."), { undo: true });
    });
</script>

<Sheet wide title={x?.title || (x ? say(kinds[x.kind].name) : t("Einen Moment", "One moment"))} {onclose}>
  {#if m.fault}<Fault fault={m.fault} again={m.again} />
  {:else if !x}<div class="wait" style:height="240px"></div>
  {:else if edit}
    <form id="moment" onsubmit={(e) => (e.preventDefault(), save())}>
      <div class="fields">
        <label class="field all"><span>{ahead ? t("Worum geht es?", "What is it about?") : t("Worum ging es?", "What was it about?")}</span><input use:arrived bind:value={edit.title} /></label>
        {#if !ahead}<label class="field"><span>{t("Wann?", "When?")}</span><input type={dayOnly(x) ? "date" : "datetime-local"} required bind:value={edit.at} /></label>{/if}
        {#if x.kind === "meeting"}<label class="field"><span>{t("Wo?", "Where?")}</span><input bind:value={edit.place} /></label>{/if}
      </div>
      <Tell kind="company" label={ahead ? t("Was ist dazu wichtig?", "What matters for it?") : t("Was wurde gesagt?", "What was said?")} value={edit.text} set={(v) => (edit!.text = v)} hint={t("Sie nehmen ab März 40 Kilo im Monat.", "From March on they take 40 kilos a month.")} />
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    </form>
  {:else}
    <div class="m">
      {#if ahead}{#if at.path !== `/companies/${x.companyId}`}<p class="co"><Avatar name={x.company ?? ""} company size={24} /><a class="lk" href="/companies/{x.companyId}" onclick={onclose}>{x.company}</a></p>{/if}<Brief input={{ momentId: id }} changed={onclose} />{:else}<div class="top">
        {#if mail && from}<Avatar name={from} size={36} />{:else}<span class="ic"><Icon name={kinds[x.kind].icon} size={18} /></span>{/if}
        <div>
          <b>{mail ? from : say(kinds[x.kind].name)}</b>
          <small>{dayOnly(x) ? day(x.at) : when(x.at)}{#if mail && x.heads.to?.length}{t(", an ", ", to ")}{people(x.heads.to)}{/if}{#if x.heads.cc?.length}{t(", Kopie an ", ", copy to ")}{people(x.heads.cc)}{/if}{#if x.place}, {x.place}{/if}</small>
        </div>
      </div>{/if}
      {#if x.back}
        <div class="back">
          <b>{t("Diese Mail kam nicht an", "This email did not arrive")}</b>
          <p>{why(x.back)} {t("Dort hat sie also niemand gelesen.", "So nobody there has read it.")}{#if daysTo(x.at) > -14}{" "}{t("Den nächsten Schritt dazu lege ich dir auf Heute.", "I have put the next step for it on Today.")}{/if}</p>
        </div>
      {/if}
      {#if x.many}<p class="t2">{t("Das ging an viele auf einmal.", "This went to many at once.")} <a class="lk" href="/many/{x.many}" onclick={onclose}>{t("Die ganze Rundmail", "The whole message")}</a></p>{/if}
      {#if x.text}<div class="text">{#if mail}{x.text}{:else}<Prose text={x.text} />{/if}</div>
        {#if x.foot}<div class="text below">{x.foot}</div>{/if}
      {:else if !ahead}<p class="mute">{x.kind === "meeting" && x.state === "off" ? t("Der Termin fand nicht statt.", "The meeting did not take place.") : x.kind === "meeting" ? t("Dazu steht noch nichts hier. Erzähl mir nach dem Termin, wie es war.", "Nothing here yet. Tell me how it went after the meeting.") : x.dir === "none" ? t("Niemand ging ran.", "Nobody picked up.") : t("Hier steht kein Text.", "There is no text here.")}</p>{/if}
      {#if x.understood?.length}<section><h3>{t("Was ich herausgelesen habe", "What I took from it")}</h3><Understood list={x.understood} /></section>{/if}
      {#if x.files.length}
        <div class="acts">
          {#each x.files as f, i (i)}
            {#if f.id}<button class="tag" onclick={() => view({ id: f.id!, name: f.name, mime: f.mime }, x.files.flatMap((y) => (y.id ? [{ id: y.id, name: y.name, mime: y.mime }] : [])))}><Icon name="clip" size={12} /><span class="cut">{f.name}</span></button>{:else}<span class="tag" title={t("Liegt im Postfach", "Still in the mailbox")}><Icon name="clip" size={12} />{f.name}</span>{/if}
          {/each}
        </div>
        {#each x.files.filter((f) => f.unread) as f, i (i)}<p class="mute small unread">{f.name}: {unread[f.unread!] ? say(unread[f.unread!]!) : ""}</p>{/each}
      {/if}
    </div>
  {/if}
  {#snippet foot()}
    {#if edit}<button class="b p l" form="moment" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" type="button" onclick={() => (edit = undefined)}>{t("Abbrechen", "Cancel")}</button>
    {:else if x}
      <button class="b" onclick={() => (onclose(), talk.begin({ ref: `moment/${id}`, label: x.title || say(kinds[x.kind].name), ask: t("Was ist damit?", "What about it?") }))}><Icon name="ai" size={14} />{t("Dazu etwas sagen", "Say something about it")}</button>
      {#if mine}<button class="b" onclick={change}><Icon name="write" size={14} />{t("Ändern", "Change")}</button>{/if}
      <Menu up label={t("Mehr", "More")} items={[{ label: t("Gehört nicht hierher", "Does not belong here"), press: out }]}><Icon name="dots" size={16} /></Menu>
    {/if}
  {/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 18px;
  }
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
  .co {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  section {
    display: grid;
    gap: 10px;
  }
  h3 {
    color: var(--mute);
    font-size: var(--t-sm);
    font-weight: 500;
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
