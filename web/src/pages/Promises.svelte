<script lang="ts">
  // Every promise that is open, in the order it is due.
  import { data, daysTo, t } from "@cell/app";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import { api, Num } from "../api";
  import { mine } from "../mine.svelte";
  import MomentSheet from "../parts/MomentSheet.svelte";
  import Promise from "../parts/Promise.svelte";
  const all = data(() => api.listPromises(), ["promise"]);
  const list = $derived(all.value?.promises ?? []);
  // What is overdue comes first, whoever owes it: ours in the headline, theirs when we are not late ourselves.
  const late = $derived(list.filter((p) => p.ours && p.due && daysTo(p.due) < 0)), owed = $derived(list.filter((p) => !p.ours && p.due && daysTo(p.due) < 0));
  const soon = $derived(list.filter((p) => p.ours && p.due && daysTo(p.due) >= 0 && daysTo(p.due) <= 2));
  let moment = $state(0);
</script>

<div class="page">
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />
  {:else if !all.value}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="280px"></div>
  {:else}
    <header class="head">
      <h1 class="headline">{late.length ? (late.length === 1 ? t("Eine Zusage ist überfällig.", "One promise is overdue.") : t(`${Num(late.length)} Zusagen sind überfällig.`, `${Num(late.length)} promises are overdue.`)) : owed.length ? (owed.length === 1 ? t(`${owed[0]!.company} ist uns noch etwas schuldig.`, `${owed[0]!.company} still owes us something.`) : t(`${Num(owed.length)} Zusagen an uns sind überfällig.`, `${Num(owed.length)} promises to us are overdue.`)) : soon.length ? (soon.length === 1 ? t("Eine Zusage wird bald fällig.", "One promise is due soon.") : t(`${Num(soon.length)} Zusagen werden bald fällig.`, `${Num(soon.length)} promises are due soon.`)) : all.value.kept ? t("Ihr haltet Wort.", "You keep your word.") : list.length ? t("Nichts ist überfällig.", "Nothing is overdue.") : t("Noch hat niemand etwas versprochen.", "Nobody has promised anything yet.")}</h1>
      <p class="lead">{t("Ich lese sie aus Mails, Telefonaten und Terminen und hake sie ab, sobald ich sehe, dass sie erledigt sind.", "I read them from mail, calls and meetings, and tick them off as soon as I see they are done.")}</p>
    </header>
    {#if !list.length}
      <section class="card">
        {#if all.value.kept || mine.boxes.length}<Empty mood="happy" title={t("Nichts offen.", "Nothing open.")} />
        {:else}<Empty title={t("Dafür brauche ich ein Postfach.", "I need a mailbox for this.")} text={t("Oder erzähl mir unten, was ihr jemandem zugesagt habt.", "Or tell me below what you promised someone.")}><a class="b p" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a></Empty>{/if}
      </section>
    {/if}
    <div class="grid2">
      {#each [[true, t("Das haben wir versprochen", "What we promised")], [false, t("Das haben sie versprochen", "What they promised")]] as const as [ours, title] (title)}
        {@const those = list.filter((p) => p.ours === ours)}
        {#if those.length}<section class="card"><h2 class="ct">{title}</h2><div class="rows">{#each those as p (p.id)}<Promise {p} company open={(m) => (moment = m)} />{/each}</div></section>{/if}
      {/each}
    </div>
  {/if}
</div>
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}
