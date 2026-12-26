<script lang="ts">
  // What was promised: put right, moved to another day, or no longer needed. And a new one, in a sentence.
  import { Doing, first, here, Said, t, team, tell, view } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Say from "@cell/app/Say.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, reads, type Promised } from "../api";
  import Source from "./Source.svelte";
  let { p, company, read, onclose }: { /** Left out: a new one. */ p?: Promised; company: number; /** Opens the conversation it was said in. */ read?: (moment: number) => void; onclose: () => void } = $props();
  void team().catch(() => {});
  // svelte-ignore state_referenced_locally
  const was = { text: p?.text ?? "", due: p?.due ?? "", ours: p?.ours ?? true, owner: p?.owner ?? "" };
  const f = $state({ ...was });
  // svelte-ignore state_referenced_locally
  const said = new Said(f, reads("promise", p ? `promise/${p.id}` : `company/${company}`), { fresh: !p });
  const doing = new Doing();
  const save = (form: HTMLFormElement) =>
    doing.do(async () => {
      if (!(await said.ready(form))) return;
      const x = Object.fromEntries(Object.entries(f).filter(([k, v]) => v !== was[k as keyof typeof was]));
      if (!p) await api.addPromise({ companyId: company, ...f });
      else if (Object.keys(x).length) await api.updatePromise({ id: p.id, ...x });
      onclose();
      if (!p || Object.keys(x).length) tell(t("Gespeichert.", "Saved."), { undo: true });
    }, true);
  const drop = () => doing.do(async () => (await api.updatePromise({ id: p!.id, state: "dropped" }), onclose(), tell(t("Gestrichen. Ich erinnere nicht mehr daran.", "Struck off. I will not remind you of it any more."), { undo: true })));
</script>

<Sheet title={p ? (p.ours ? t("Das haben wir versprochen", "What we promised") : t("Das haben sie versprochen", "What they promised")) : t("Was ist versprochen?", "What was promised?")} {onclose}>
  <form id="promise" novalidate onsubmit={(e) => (e.preventDefault(), save(e.currentTarget))}>
    <Say {said} kind="company" label={p ? t("Was hat sich geändert?", "What has changed?") : undefined} hint={p ? t("Erst nächsten Mittwoch", "Not before next Wednesday") : t("Muster schicken bis Freitag", "Send the sample by Friday")} />
    <div class="fields">
      <label class="field all"><span>{t("Was?", "What?")}</span><input required bind:value={f.text} /></label>
      <label class="field"><span>{t("Bis wann?", "By when?")}</span><input type="date" bind:value={f.due} /></label>
      {#if !p}<label class="field"><span>{t("Von wem?", "By whom?")}</span><select bind:value={f.ours}><option value={true}>{t("Von uns", "By us")}</option><option value={false}>{t("Von ihnen", "By them")}</option></select></label>
      {:else if f.ours && (here.team?.length ?? 0) > 1}<label class="field"><span>{t("Wer macht es?", "Who does it?")}</span><select bind:value={f.owner}><option value="">{t("Noch niemand", "Nobody yet")}</option>{#each here.team ?? [] as x (x.sub)}<option value={x.sub}>{x.sub === here.me?.person.sub ? t("Ich", "Me") : first(x.name)}</option>{/each}</select></label>{/if}
    </div>
    {#if p?.quote}<blockquote>„{p.quote}“{#if p.fileId}<Source of={p.file} quote={p.quote} press={() => view({ id: p.fileId!, name: p.file ?? "" })} />{:else if p.momentId && read}<Source press={() => (onclose(), read(p.momentId!))} />{/if}</blockquote>{/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="promise" disabled={doing.now}>{t("Speichern", "Save")}</button>{#if p}<button class="b l" type="button" disabled={doing.now} onclick={drop}>{t("Nicht mehr nötig", "No longer needed")}</button>{:else}<button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/if}{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 16px;
  }
  blockquote {
    display: grid;
    gap: 6px;
    justify-items: start;
    margin: 0;
    padding: 14px 16px;
    border-radius: var(--r-md);
    background: var(--field);
    line-height: 1.5;
  }
</style>
