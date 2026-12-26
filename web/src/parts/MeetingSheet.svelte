<script lang="ts">
  // A meeting, entered in a sentence. Nobody hears of it by that, and it says so: whoever wants them invited has
  // the invitation written, and that one makes the entry once it leaves.
  import { Doing, here, list, onDay, Said, t, talk, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Mark from "@cell/app/Mark.svelte";
  import Say from "@cell/app/Say.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, reads, type Company, type Person } from "../api";
  let { company, people, onclose }: { company: Company; people: Person[]; onclose: () => void } = $props();
  const f = $state({ title: "", day: "", from: "", to: "", place: "", personIds: [] as number[] });
  // svelte-ignore state_referenced_locally
  const said = new Said(f, reads("meeting", `company/${company.id}`));
  const there = $derived(people.filter((p) => !p.left));
  const doing = new Doing();
  const at = (hour: string) => (hour ? `${f.day} ${hour}` : "");
  const save = (form: HTMLFormElement) =>
    doing.do(async () => {
      if (!(await said.ready(form))) return;
      const m = await api.addMoment({ companyId: company.id, kind: "meeting", at: at(f.from) || f.day, endAt: at(f.to) || undefined, title: f.title, place: f.place || undefined, personIds: f.personIds });
      onclose();
      tell(`${t(`Eingetragen: ${f.title}, ${onDay(m.at)}.`, `Entered: ${f.title}, ${onDay(m.at)}.`)} ${m.note ?? ""}`.trim(), { undo: true });
    }, true);
  const names = $derived(there.filter((p) => f.personIds.includes(p.id)).map((p) => p.name));
  const invite = (form: HTMLFormElement) =>
    doing.do(async () => {
      if (!(await said.ready(form))) return;
      const when = `${onDay(f.day)}${f.from ? t(` um ${f.from} Uhr`, ` at ${f.from}`) : ""}${f.from && f.to ? t(` bis ${f.to} Uhr`, ` until ${f.to}`) : ""}`;
      onclose();
      talk.begin({ ref: `company/${company.id}`, label: company.name }, t(`Lade ${list(names) || "sie"} ein: ${f.title}, ${when}${f.place ? `, ${f.place}` : ""}`, `Invite ${list(names) || "them"}: ${f.title}, ${when}${f.place ? `, ${f.place}` : ""}`));
    }, true);
  const toggle = (id: number) => (f.personIds = f.personIds.includes(id) ? f.personIds.filter((x) => x !== id) : [...f.personIds, id]);
</script>

<Sheet title={t("Termin eintragen", "Add a meeting")} {onclose}>
  <form id="meeting" novalidate onsubmit={(e) => (e.preventDefault(), save(e.currentTarget))}>
    <Say {said} kind="company" hint={t("Donnerstag um 10 bei ihnen, Verkostung", "Thursday at 10 at their place, tasting")} />
    <div class="fields">
      <label class="field all"><span>{t("Worum geht es?", "What is it about?")}<Mark {said} of="title" /></span><input required bind:value={f.title} /></label>
      <label class="field all"><span>{t("Tag", "Day")}</span><input type="date" required bind:value={f.day} /></label>
      <label class="field"><span>{t("Von", "From")}</span><input type="time" required={!!f.to} bind:value={f.from} /></label>
      <label class="field"><span>{t("Bis", "Until")}</span><input type="time" min={f.from || undefined} bind:value={f.to} /></label>
      <label class="field all"><span>{t("Wo?", "Where?")}</span><input bind:value={f.place} /></label>
      {#if there.length}
        <div class="field all"><span>{t("Wer ist dabei?", "Who is there?")}<Mark {said} of="personIds" /></span>
          <div class="chips" role="group" aria-label={t("Wer ist dabei?", "Who is there?")}>{#each there as p (p.id)}<button type="button" class="b" class:p={f.personIds.includes(p.id)} aria-pressed={f.personIds.includes(p.id)} onclick={() => toggle(p.id)}>{p.name}</button>{/each}</div>
        </div>
      {/if}
    </div>
    <p class="mute small">{t(`Der Termin steht dann hier. ${company.name} erfährt davon nichts.`, `The meeting is then entered here. ${company.name} does not hear of it.`)}</p>
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="meeting" disabled={doing.now}>{t("Eintragen", "Add it")}</button>{#if here.me?.model && there.some((p) => p.mails.length)}<button class="b l" type="button" disabled={doing.now} onclick={() => invite(document.getElementById("meeting") as HTMLFormElement)}>{t("Einladung schreiben lassen", "Have an invitation written")}</button>{:else}<button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/if}{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 18px;
  }
  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
</style>
