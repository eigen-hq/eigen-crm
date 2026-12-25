<script lang="ts">
  // Who looks after whom: a face each with how many, to see only theirs. Below stands what there is to say
  // about whoever is picked, and what one can do about it.
  import { day, Doing, here, list, num, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import { first } from "@cell/app/words";
  import { api, mayTake, some, type Mate, type Team } from "../api";
  import HandOver from "./HandOver.svelte";

  let { team, picked, pick }: { team: Team; /** Whose customers the list shows. */ picked: string; pick: (sub: string) => void } = $props();
  const me = $derived(here.me?.person.sub ?? "");
  // Whoever has no customers is no filter; that they are here is said where one asks for them.
  const people = $derived(team.people.filter((m) => m.customers || m.away).sort((a, b) => Number(b.sub === me) - Number(a.sub === me)));
  const idle = $derived(team.people.filter((m) => !people.includes(m) && m.sub !== me && !m.gone));
  const one = $derived(team.people.find((m) => m.sub === picked));
  const name = (m: Mate) => (m.sub === me ? t("Du", "You") : people.some((o) => o !== m && first(o.name) === first(m.name)) ? m.name : first(m.name));
  let hand = $state.raw<Mate | "nobody">(), missing = $state(false);
  const doing = new Doing();
  const back = (m: Mate) =>
    doing.do(async () => {
      await api.endHandover({ id: m.away!.id });
      tell(m.away!.state === "planned" ? t("Dann bleibt alles, wie es ist.", "Everything stays as it is, then.") : m.sub === me ? t("Willkommen zurück. Deine Kunden sind wieder bei dir.", "Welcome back. Your customers are with you again.") : t(`${first(m.name)} kümmert sich wieder selbst.`, `${first(m.name)} looks after them again.`), { undo: true });
    });
  function says(m: Mate): string {
    const by = m.away?.toName ? m.away.among?.length ? m.away.toName : first(m.away.toName) : "";
    if (m.away?.state === "on") return m.away.until ? t(`${name(m)} ${m.sub === me ? "bist" : "ist"} weg, ${by} vertritt bis ${day(m.away.until)}.`, `${name(m)} ${m.sub === me ? "are" : "is"} away, ${by} covers until ${day(m.away.until)}.`) : t(`${name(m)} ${m.sub === me ? "bist" : "ist"} weg, ${by} vertritt solange.`, `${name(m)} ${m.sub === me ? "are" : "is"} away, ${by} covers until then.`);
    if (m.away) return m.away.away ? t(`Ab ${day(m.away.start)} vertritt ${by}.`, `From ${day(m.away.start)} on ${by} covers for them.`) : t(`Ab ${day(m.away.start)} übernimmt ${by}.`, `From ${day(m.away.start)} on ${by} takes over.`);
    if (m.gone) return t(`${m.name} ist nicht mehr da. ${m.customers === 1 ? "Eine Firma braucht" : `${num(m.customers)} Firmen brauchen`} jemand anderen.`, `${m.name} is no longer here. ${m.customers === 1 ? "One company needs" : `${num(m.customers)} companies need`} someone else.`);
    const firms = m.customers === 1 ? t("eine Firma", "one company") : m.customers ? some(m.customers, "", t("Firmen", "companies")) : t("gerade keine Firma", "no company right now");
    const steps = m.steps ? t(`, ${some(m.steps, "Schritt wartet", "Schritte warten")}`, `, ${some(m.steps, "step is", "steps are")} waiting`) : "";
    return m.sub === me ? t(`Du kümmerst dich um ${firms}${steps}.`, `You look after ${firms}${steps}.`) : t(`${name(m)} kümmert sich um ${firms}${steps}.`, `${name(m)} looks after ${firms}${steps}.`);
  }
</script>

<div class="team">
  <div class="faces" role="group" aria-label={t("Wer kümmert sich?", "Who looks after them?")}>
    {#each people as m (m.sub)}
      <button class="face" class:out={m.away?.state === "on" || m.gone} aria-pressed={picked === m.sub} onclick={() => pick(picked === m.sub ? "" : m.sub)}><Avatar name={m.name} size={28} /><b>{name(m)}</b><small>{m.away?.state === "on" && !m.customers ? t("weg", "away") : num(m.customers)}</small></button>
    {/each}
    {#if team.nobodys}<button class="face nobody" aria-pressed={picked === "nobody"} onclick={() => pick(picked === "nobody" ? "" : "nobody")}><b>{t("Ohne jemanden", "Without anyone")}</b><small>{num(team.nobodys)}</small></button>{/if}
    <button class="lk" aria-expanded={missing} onclick={() => (missing = !missing)}>{t("Jemand fehlt?", "Someone missing?")}</button>
  </div>
  {#if missing}<p class="t2">{#if idle.length}{t(`${list(idle.map((m) => first(m.name)))} ${idle.length > 1 ? "sind" : "ist"} da und ${idle.length > 1 ? "haben" : "hat"} noch keine Kunden. `, `${list(idle.map((m) => first(m.name)))} ${idle.length > 1 ? "are" : "is"} here and ${idle.length > 1 ? "have" : "has"} no customers yet. `)}{/if}{t("Wer in eurer Zelle diese App öffnen darf, ist automatisch dabei. Leute dazuholen kann jemand aus der Verwaltung, in der Console unter Team.", "Whoever may open this app in your cell is here automatically. An admin can add people, in the console under Team.")}</p>{/if}
  {#if one}
    <p class="says"><span>{says(one)}</span>
      {#if one.away && (one.away.to === me || mayTake(one.sub))}<button class="b" disabled={doing.now} onclick={() => back(one)}>{one.away.state === "on" ? t("Wieder da", "Take them back") : t("Doch nicht", "Cancel this")}</button>
      {:else if !one.away && (one.gone || one.customers) && mayTake(one.sub)}<button class="b" class:p={one.gone} aria-label={one.gone ? t(`Übergeben: Kunden von ${one.name}`, `Hand over: customers of ${one.name}`) : t(`Vertretung für ${one.name}`, `Find cover for ${one.name}`)} onclick={() => (hand = one)}>{one.gone ? t("Übergeben", "Hand over") : one.sub === me ? t("Ich bin eine Weile weg", "I am away for a while") : t("Vertretung", "Find cover")}</button>{/if}
    </p>
  {:else if picked === "nobody" && team.nobodys}
    <p class="says"><span>{team.nobodys === 1 ? t("Um diese Firma kümmert sich niemand.", "Nobody looks after this company.") : t(`Um diese ${num(team.nobodys)} Firmen kümmert sich niemand.`, `Nobody looks after these ${num(team.nobodys)} companies.`)}</span><button class="b p" onclick={() => (hand = "nobody")}>{t("Verteilen", "Give them to someone")}</button></p>
  {/if}
</div>
{#if hand}<HandOver from={hand} onclose={() => (hand = undefined)} />{/if}

<style>
  .team {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
  }
  .faces {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }
  .face {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 36px;
    padding: 0 14px 0 4px;
    border: 0;
    border-radius: var(--r-pill);
    background: var(--field);
    color: var(--t2);
    font-size: var(--t-sm);
    white-space: nowrap;
    transition: background var(--d1) var(--ease), color var(--d1) var(--ease);
  }
  .nobody {
    padding-left: 14px;
  }
  .face:hover {
    color: var(--ink);
    background: var(--tint2);
  }
  .face[aria-pressed="true"] {
    background: var(--ink);
    color: var(--bg-page);
  }
  .out > :global(:first-child) {
    opacity: 0.5;
  }
  b {
    font-weight: 500;
  }
  small {
    font-size: var(--t-sm);
    font-variant-numeric: tabular-nums;
  }
  .faces .lk {
    margin-left: 8px;
    font-size: var(--t-sm);
  }
  p {
    max-width: 76ch;
    line-height: 1.5;
  }
  .says {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 14px;
    min-height: var(--h-m);
  }
  @media (max-width: 720px) {
    .faces {
      flex-wrap: nowrap;
      margin: 0 calc(var(--s4) * -1);
      padding: 2px var(--s4);
      overflow-x: auto;
      scrollbar-width: none;
    }
    .face,
    .faces .lk {
      flex: none;
    }
  }
</style>
