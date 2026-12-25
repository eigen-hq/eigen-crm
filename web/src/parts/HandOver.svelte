<script lang="ts">
  // One company, or everything a colleague looks after, goes to someone else:
  // for a while, and then it comes back by itself, or for good.
  import { data, day, Doing, here, t, tell } from "@cell/app";
  import { first } from "@cell/app/words";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, mayTake, some, type Company, type Mate } from "../api";
  import Colleagues from "./Colleagues.svelte";

  let { company, from, onclose }: { company?: Company; from?: Mate; onclose: () => void } = $props();
  const team = data(() => api.getTeam(), []);
  const whose = $derived(company?.owner ?? from?.sub ?? "");
  const people = $derived((team.value?.people ?? []).filter((m) => m.sub !== whose && !m.gone).sort((a, b) => Number(a.away?.state === "on") - Number(b.away?.state === "on") || a.customers - b.customers));
  const me = $derived(from?.sub === here.me?.person.sub);
  let picked = $state(""), start = $state(""), until = $state("");
  // svelte-ignore state_referenced_locally
  let good = $state(!!company || !!from?.gone);
  const to = $derived(picked || people[0]?.sub || "");
  const keeper = $derived(here.team?.find((x) => x.sub === whose)?.name ?? "");
  const today = new Date().toLocaleDateString("sv");
  const doing = new Doing();
  const go = () =>
    doing.do(async () => {
      const h = await api.handOver({ companyId: company?.id, from: company ? undefined : from!.sub, to, start: good ? undefined : start || undefined, until: good ? undefined : until });
      const who = first(h.toName);
      tell(
        h.state === "planned" ? t(`Abgemacht. Ab ${day(h.start)} kümmert sich ${who}, und nach dem ${day(h.until ?? "")} kommt alles zurück.`, `Agreed. From ${day(h.start)} on ${who} looks after them, and after ${day(h.until ?? "")} everything comes back.`)
        : company ? t(`${who} kümmert sich jetzt um ${company.name}.`, `${who} looks after ${company.name} now.`)
        : t(`${who} kümmert sich jetzt um ${some(h.customers, "Firma", "Firmen")}${h.steps ? ` und hat ${some(h.steps, "Schritt", "Schritte")} dazu auf dem Tisch` : ""}.`, `${who} now looks after ${some(h.customers, "company", "companies")}${h.steps ? ` and has ${some(h.steps, "step", "steps")} for them on the desk` : ""}.`),
        { undo: true },
      );
      onclose();
    }, true);
</script>

<Sheet title={company ? t(`Wer kümmert sich um ${company.name}?`, `Who looks after ${company.name}?`) : me ? t("Wer vertritt dich?", "Who stands in for you?") : from?.gone ? t(`Wer übernimmt von ${first(from.name)}?`, `Who takes over from ${first(from.name)}?`) : t(`Wer vertritt ${first(from?.name ?? "")}?`, `Who stands in for ${first(from?.name ?? "")}?`)} {onclose}>
  <form id="hand" onsubmit={(e) => (e.preventDefault(), go())}>
    {#if team.fault}<Fault fault={team.fault} again={team.again} />
    {:else if !team.value}<div class="wait" style:height="180px"></div>
    {:else if !mayTake(whose)}<p class="t2">{t(`Das macht ${keeper}. Weitergeben kann nur ${first(keeper)} oder jemand aus der Verwaltung.`, `${keeper} does. Only ${first(keeper)} or an admin can hand them over.`)}</p>
    {:else}
      <Colleagues room {people} {to} set={(s) => (picked = s)} label={t("Wer übernimmt?", "Who takes over?")} />
      {#if !from?.gone}
        <div class="seg" role="radiogroup" aria-label={t("Wie lange?", "For how long?")}>
          <button type="button" role="radio" aria-checked={!good} onclick={() => (good = false)}>{t("Für eine Weile", "For a while")}</button>
          <button type="button" role="radio" aria-checked={good} onclick={() => (good = true)}>{t("Für immer", "For good")}</button>
        </div>
      {/if}
      {#if !good}
        <div class="two">
          <label class="field"><span>{t("Erster Tag", "First day")}</span><input type="date" min={today} value={start || today} onchange={(e) => (start = e.currentTarget.value)} /></label>
          <label class="field"><span>{t("Letzter Tag", "Last day")}</span><input type="date" required min={start || today} bind:value={until} /></label>
        </div>
      {/if}
      <p class="mute small">{t("Was dazu auf dem Tisch liegt, offene Zusagen und Termine gehen mit.", "What is on the desk for them, open promises and meetings go along.")}{#if !good}{" "}{t("Am Tag danach kommt alles von selbst zurück.", "On the day after, everything comes back by itself.")}{/if}</p>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}{#if mayTake(whose)}<button class="b p l" form="hand" disabled={doing.now || !to}>{t("Übergeben", "Hand over")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{:else}<button class="b l" type="button" onclick={onclose}>{t("Schließen", "Close")}</button>{/if}{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 18px;
    justify-items: start;
  }
  form > :global(.who) {
    width: 100%;
  }
  .two {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 9.5rem), 1fr));
    gap: 14px;
    width: 100%;
  }
</style>
