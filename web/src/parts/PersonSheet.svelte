<script lang="ts">
  // One person: how to reach them, what is good to know, and their own
  // rights over it.
  import { ago, Doing, sinceDay, t, talk, tell, shortDay } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Forget from "@cell/app/Forget.svelte";
  import Menu, { type Item } from "@cell/app/Menu.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { data } from "@cell/app";
  import { copyOf } from "@cell/app/person";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Person } from "../api";
  import Phone from "./Phone.svelte";
  import ToPhone from "./ToPhone.svelte";

  let { id = 0, name = "", company, onclose }: { id?: number; /** Who it is, known before the rest has loaded. */ name?: string; company: number; onclose: () => void } = $props();
  const p = data(async () => (id ? await api.getPerson({ id }) : undefined), ["person", "address", "fact"]);
  const x = $derived(p.value?.person);
  // svelte-ignore state_referenced_locally
  let edit = $state(!id), consent = $state(false), phone = $state(false), forget = $state(false), how = $state("");
  let f = $state({ name: "", role: "", mails: "", phone: "", mobile: "", about: "" });
  const doing = new Doing();
  const begin = (q: Person) => ((f = { name: q.name, role: q.role ?? "", mails: (q.mails ?? []).join(", "), phone: q.phone ?? "", mobile: q.mobile ?? "", about: q.about ?? "" }), (edit = true));
  const save = () =>
    doing.do(async () => {
      const mails = f.mails.split(/[,;\s]+/).filter(Boolean);
      await (id ? api.updatePerson({ id, name: f.name, role: f.role, mails, phone: f.phone, mobile: f.mobile, about: f.about }) : api.createPerson({ companyId: company, name: f.name, role: f.role, mails, phone: f.phone, mobile: f.mobile, about: f.about }));
      tell(t("Gespeichert.", "Saved."), { undo: true });
      if (id) edit = false;
      else onclose();
    }, true);
  const note = (yes: boolean) =>
    doing.do(async () => {
      await api.noteConsent({ id, yes, how: how.trim() });
      tell(yes ? t("Notiert. Du darfst ihnen Angebote schreiben.", "Noted. You may send them offers.") : t("Notiert. Ich spreche sie nicht mehr an.", "Noted. I will not approach them any more."), { undo: true });
      consent = false;
    }, true);
  const all = () => doing.do(async () => (await copyOf(`person/${id}`), tell(t("Es liegt bei deinen Downloads. Sieh es durch, bevor du es weitergibst: Auch andere können darin vorkommen.", "It is in your downloads. Look through it before you hand it on: others may be named in it too."))));
  const gone = (yes: boolean) =>
    doing.do(async () => {
      await (yes ? api.leaveOut({ personId: id }) : api.updatePerson({ id, left: "" }));
      tell(yes ? t(`Gemerkt. ${x!.name} bekommt keine Mails mehr. Was ihr miteinander hattet, bleibt.`, `Noted. ${x!.name} gets no more emails. What you had with each other stays.`) : t(`Gut, ${x!.name} arbeitet dort.`, `Good, ${x!.name} works there.`), { undo: true });
    });
  const items = $derived<Item[]>([
    { label: t("Ändern", "Change"), press: () => x && begin(x) },
    // A single customer works nowhere: there it is them.
    ...(x && x.name !== x.company ? [x.left ? { label: t("Arbeitet doch dort", "Works there after all"), press: () => gone(false) } : { label: t("Arbeitet nicht mehr dort", "No longer works there"), press: () => gone(true) }] : []),
    { label: t("Einwilligung oder Widerspruch notieren", "Note a consent or objection"), press: () => (consent = true) },
    { label: t("Alles über sie herunterladen", "Download everything about them"), press: all },
    "-",
    { label: t("Für immer löschen", "Delete for good"), bad: true, press: () => (forget = true) },
  ]);
</script>

{#if forget && x}<Forget ref="person/{id}" name={x.name} onclose={() => (forget = false)} ongone={onclose} />
{:else}<Sheet title={x?.name ?? (name || t("Neuer Mensch", "New person"))} {onclose}>
  {#snippet lead()}{#if x}<Avatar name={x.name} size={36} />{/if}{/snippet}
  {#if p.fault}<Fault fault={p.fault} again={p.again} />
  {:else if edit}
    <form id="person" onsubmit={(e) => (e.preventDefault(), save())}>
      <label class="field"><span>{t("Name", "Name")}</span><input required bind:value={f.name} /></label>
      <label class="field"><span>{t("Aufgabe", "Role")}</span><input bind:value={f.role} placeholder={t("Leitung Einkauf", "Head of purchasing")} /></label>
      <label class="field"><span>{t("Mail", "Email")}</span><input bind:value={f.mails} inputmode="email" /></label>
      <label class="field"><span>{t("Telefon", "Phone")}</span><input bind:value={f.phone} inputmode="tel" /></label>
      <label class="field"><span>{t("Mobil", "Mobile")}</span><input bind:value={f.mobile} inputmode="tel" /></label>
      <label class="field"><span>{t("Gut zu wissen", "Good to know")}</span><textarea bind:value={f.about}></textarea></label>
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    </form>
  {:else if x}
    <div class="p">
      {#if x.role}<p class="lead">{x.role}</p>{/if}
      {#if x.left}<p class="t2">{t(`Arbeitet ${sinceDay(x.left)} nicht mehr dort.`, `Has not worked there ${sinceDay(x.left)}.`)}{#if x.mails.length}{" "}{t("Mails gehen nicht mehr an diese Adresse.", "No more emails go to this address.")}{/if} <button class="lk" disabled={doing.now} onclick={() => gone(false)}>{t("Stimmt nicht", "Not true")}</button></p>{/if}
      <div class="rows">
        {#each x.mails as m (m)}{#if x.left}<span class="row"><Icon name="mail" size={16} /><span class="mid">{m}</span></span>{:else}<button class="row" onclick={() => (onclose(), talk.begin({ ref: `person/${id}`, label: x.name, ask: t("Was soll in der Mail stehen?", "What should the email say?") }, t(`Schreib ${x.name}: `, `Write to ${x.name}: `)))}><Icon name="mail" size={16} /><span class="mid">{m}</span><small>{t("Schreiben lassen", "Let me write")}</small></button>{/if}{/each}
        {#each [x.mobile, x.phone].filter((n) => !!n) as n (n)}<Phone class="row" phone={n!} companyId={company} company={x.name} who={x.name} after={onclose}><Icon name="phone" size={16} /><span class="mid">{n}</span><small>{t("Anrufen", "Call")}</small></Phone>{/each}
      </div>
      {#if x.about}<p>{x.about}</p>{/if}
      {#if p.value?.facts.length}<dl>{#each p.value.facts as q (q.id)}<dt>{q.key}</dt><dd title={q.quote}>{q.value}</dd>{/each}</dl>{/if}
      <p class="mute small">
        {#if x.objectedAt}{t(`Möchte seit ${shortDay(x.objectedAt)} nicht angesprochen werden${x.consentHow ? ": " + x.consentHow : "."}`, `Has not wanted to be approached since ${shortDay(x.objectedAt)}${x.consentHow ? ": " + x.consentHow : "."}`)}
        {:else if x.consentAt}{t(`Hat am ${shortDay(x.consentAt)} zugestimmt, Angebote zu bekommen: ${x.consentHow}`, `Agreed to receive offers on ${shortDay(x.consentAt)}: ${x.consentHow}`)}
        {:else if x.lastAt}{t(`Letzter Kontakt ${ago(x.lastAt)}.`, `Last contact ${ago(x.lastAt)}.`)}{/if}
      </p>
      {#if phone}<ToPhone {id} />{/if}
      {#if consent}
        <form class="box" onsubmit={(e) => (e.preventDefault(), note(true))}>
          <label class="field"><span>{t("Wann und wie haben sie es gesagt?", "When and how did they say so?")}</span><input required bind:value={how} placeholder={t("Am 3. März auf der Messe, mündlich", "On 3 March at the fair, in person")} /></label>
          <p class="mute small">{t("Das ist euer Nachweis, falls jemand fragt.", "This is your proof if anyone asks.")}</p>
          {#if doing.fault}<Fault fault={doing.fault} small />{/if}
          <div class="acts"><button class="b p" disabled={doing.now}>{t("Darf Angebote bekommen", "May receive offers")}</button><button class="b" type="button" disabled={doing.now || !how.trim()} onclick={() => note(false)}>{t("Möchte das nicht", "Does not want that")}</button></div>
        </form>
      {/if}
    </div>
  {:else}<div class="wait" style:height="200px"></div>{/if}
  {#snippet foot()}
    {#if edit}<button class="b p l" form="person" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" onclick={() => (id ? (edit = false) : onclose())}>{t("Abbrechen", "Cancel")}</button>
    {:else if x}<button class="b" aria-expanded={phone} onclick={() => (phone = !phone)}><Icon name="phone" size={14} />{t("Aufs Handy", "To the phone")}</button><Menu up class="b" label={t("Mehr", "More")} {items}>{t("Mehr", "More")}<Icon name="caret" size={10} /></Menu>{/if}
  {/snippet}
</Sheet>{/if}

<style>
  form,
  .p {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
  .mid {
    overflow-wrap: anywhere;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  dl {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 6px 16px;
  }
  dt {
    color: var(--mute);
  }
  .box {
    display: grid;
    gap: 12px;
    padding: 16px;
    border-radius: var(--r-md);
    background: var(--field);
  }
</style>
