<script lang="ts">
  // One company, or everything a colleague looks after, goes to someone else:
  // for as long as somebody is away, and then it comes back, or for good, then
  // also to several. What nobody looks after goes for good.
  import { data, day, Doing, here, list, num, t, tell } from "@cell/app";
  import { first } from "@cell/app/words";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, mayTake, some, type Company, type Mate } from "../api";
  import Colleagues from "./Colleagues.svelte";
  import Split from "./Split.svelte";

  let { company, from, onclose }: { company?: Company; from?: Mate | "nobody"; onclose: () => void } = $props();
  const team = data(() => api.getTeam(), []);
  const mate = $derived(from === "nobody" ? undefined : from);
  const whose = $derived(company?.owner ?? mate?.sub ?? "");
  const people = $derived((team.value?.people ?? []).filter((m) => m.sub !== whose && !m.gone).sort((a, b) => Number(a.away?.state === "on") - Number(b.away?.state === "on") || a.customers - b.customers));
  const mine = $derived(!!mate && mate.sub === here.me?.person.sub);
  type Long = "away" | "until" | "good";
  let picked = $state(""), start = $state(""), until = $state(""), among = $state.raw<string[]>([]);
  // svelte-ignore state_referenced_locally
  let long = $state<Long>(company || !mate || mate.gone ? "good" : "away");
  const ways = $derived<[Long, string][]>([...(company ? [] : [["away", mine ? t("Bis ich wieder da bin", "Until I am back") : t(`Bis ${first(mate?.name ?? "")} wieder da ist`, `Until ${first(mate?.name ?? "")} is back`)] as [Long, string]]), ["until", t("Bis zu einem Tag", "Until a day")], ["good", t("Für immer", "For good")]]);
  /** For good they are shared by who knows whom, and one yes is enough. */
  const shared = $derived(!company && long === "good");
  const to = $derived(picked || people[0]?.sub || "");
  const keeper = $derived(here.team?.find((x) => x.sub === whose)?.name ?? "");
  const today = new Date().toLocaleDateString("sv");
  const doing = new Doing();
  const go = () =>
    doing.do(async () => {
      const h = await api.handOver({ companyId: company?.id, from: company ? undefined : (mate?.sub ?? "nobody"), ...(shared ? { among } : { to }), ...(long === "until" ? { start: start || undefined, until } : {}), away: long === "away" || undefined });
      const who = first(h.toName), along = h.steps ? t(` ${some(h.steps, "Schritt liegt", "Schritte liegen")} jetzt dort.`, ` ${some(h.steps, "step is", "steps are")} with them now.`) : "";
      tell(
        h.state === "planned" ? t(`Abgemacht. Ab ${day(h.start)} kümmert sich ${who}, und nach dem ${day(h.until ?? "")} kommt alles zurück.`, `Agreed. From ${day(h.start)} on ${who} looks after them, and after ${day(h.until ?? "")} everything comes back.`)
        : company ? t(`${who} kümmert sich jetzt um ${company.name}.`, `${who} looks after ${company.name} now.`)
        : h.shares && h.shares.length > 1 ? t(`Verteilt: ${list(h.shares.map((s) => `${first(s.toName)} ${num(s.customers)}`))}.${along}`, `Shared: ${list(h.shares.map((s) => `${first(s.toName)} ${num(s.customers)}`))}.${along}`)
        : t(`${who} kümmert sich jetzt um ${some(h.customers, "Firma", "Firmen")}.${along}`, `${who} now looks after ${some(h.customers, "company", "companies")}.${along}`),
        { undo: true },
      );
      onclose();
    }, true);
  const title = $derived(company ? t(`Wer kümmert sich um ${company.name}?`, `Who looks after ${company.name}?`) : !mate ? t("Wer kümmert sich um sie?", "Who looks after them?") : long === "good" ? t(`Wer übernimmt von ${mine ? "dir" : first(mate.name)}?`, `Who takes over from ${mine ? "you" : first(mate.name)}?`) : mine ? t("Wer vertritt dich?", "Who stands in for you?") : t(`Wer vertritt ${first(mate.name)}?`, `Who stands in for ${first(mate.name)}?`));
</script>

<Sheet {title} {onclose}>
  <form id="hand" onsubmit={(e) => (e.preventDefault(), go())}>
    {#if team.fault}<Fault fault={team.fault} again={team.again} />
    {:else if !team.value}<div class="wait" style:height="180px"></div>
    {:else if !mayTake(whose)}<p class="t2">{t(`Das macht ${keeper}. Weitergeben kann nur ${first(keeper)} oder jemand aus der Verwaltung.`, `${keeper} does. Only ${first(keeper)} or an admin can hand them over.`)}</p>
    {:else}
      {#if mate && !mate.gone || company}
        <div class="seg" role="radiogroup" aria-label={t("Wie lange?", "For how long?")}>
          {#each ways as [k, l] (k)}<button type="button" role="radio" aria-checked={long === k} onclick={() => (long = k)}>{l}</button>{/each}
        </div>
      {/if}
      {#if long === "until"}
        <div class="two">
          <label class="field"><span>{t("Erster Tag", "First day")}</span><input type="date" min={today} value={start || today} onchange={(e) => (start = e.currentTarget.value)} /></label>
          <label class="field"><span>{t("Letzter Tag", "Last day")}</span><input type="date" required min={start || today} bind:value={until} /></label>
        </div>
      {/if}
      {#if shared}
        {#if people.length > 1}<p class="t2">{t("So passt es am besten: Zuerst zählt, wer wen schon kennt, dann, wer am meisten Platz hat.", "This fits best: who knows whom counts first, then who has the most room.")}</p>{/if}
        <Split from={mate?.sub ?? "nobody"} {people} {among} set={(a) => (among = a)} />
      {:else}<Colleagues {people} picked={[to]} pick={(s) => (picked = s)} label={t("Wer übernimmt?", "Who takes over?")} />{/if}
      <p class="mute small">{t("Was dazu auf dem Tisch liegt, offene Zusagen und Termine gehen mit.", "What is on the desk for them, open promises and meetings go along.")}{" "}{#if long === "until"}{t("Am Tag danach kommt alles von selbst zurück.", "On the day after, everything comes back by itself.")}{:else if long === "away"}{t("Mit „Wieder da“ kommt alles zurück.", "“Back again” brings everything back.")}{/if}</p>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}{#if mayTake(whose)}<button class="b p l" form="hand" disabled={doing.now || !people.length}>{t("Übergeben", "Hand over")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{:else}<button class="b l" type="button" onclick={onclose}>{t("Schließen", "Close")}</button>{/if}{/snippet}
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
