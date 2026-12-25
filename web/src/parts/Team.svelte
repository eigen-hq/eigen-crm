<script lang="ts">
  // Who looks after whom, as wide as it is much, and who is away. Only there
  // when there is more than one.
  import { data, day, Doing, here, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import { first } from "@cell/app/words";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, mayTake, some, type Mate } from "../api";
  import HandOver from "./HandOver.svelte";

  let { picked, pick }: { /** Whose customers the list shows. */ picked: string; pick: (sub: string) => void } = $props();
  const team = data(() => api.getTeam(), ["company", "handover", "proposal"]);
  const people = $derived(team.value?.people ?? []);
  const most = $derived(Math.max(1, ...people.map((m) => m.customers)));
  let hand = $state.raw<Mate>();
  const doing = new Doing();
  const back = (m: Mate) =>
    doing.do(async () => {
      await api.endHandover({ id: m.away!.id });
      tell(m.away!.state === "planned" ? t("Dann bleibt alles, wie es ist.", "Then everything stays as it is.") : t(`${first(m.name)} kümmert sich wieder selbst.`, `${first(m.name)} looks after them again.`), { undo: true });
    });
  const me = $derived(here.me?.person.sub);
</script>

{#if people.length > 1}
  <section class="card">
    <h2 class="ct"><Icon name="team" />{t("Wer sich kümmert", "Who looks after whom")}{#if team.value?.nobodys}<button class="lk end" onclick={() => pick(picked === "nobody" ? "" : "nobody")}>{t(`${some(team.value.nobodys, "Firma", "Firmen")} ohne jemanden`, `${some(team.value.nobodys, "company", "companies")} without anyone`)}</button>{/if}</h2>
    <ul>
      {#each people as m, i (m.sub)}
        <li>
          <button class="row" class:on={picked === m.sub} aria-pressed={picked === m.sub} onclick={() => pick(picked === m.sub ? "" : m.sub)}>
            <Avatar name={m.name} size={32} />
            <span class="mid"><span class="nm"><b class="cut">{m.sub === me ? t(`${first(m.name)} (du)`, `${first(m.name)} (you)`) : m.gone ? m.name : first(m.name)}</b><small>{m.gone ? t("nicht mehr da", "no longer here") : m.customers ? some(m.customers, t("Firma", "company"), t("Firmen", "companies")) : t("gerade keine Firma", "no company right now")}{#if m.steps}{t(`, ${some(m.steps, "Schritt", "Schritte")}`, `, ${some(m.steps, "step", "steps")}`)}{/if}</small></span>
              <i class="bar" aria-hidden="true"><i class:none={!m.customers} class:gone={m.gone} style:width="{(m.customers / most) * 100}%" style:--i={i}></i></i>
              {#if m.away}<small>{m.away.state === "on" ? t(`${first(m.away.toName)} vertritt bis ${day(m.away.until ?? "")}`, `${first(m.away.toName)} stands in until ${day(m.away.until ?? "")}`) : t(`${first(m.away.toName)} vertritt ab ${day(m.away.start)}`, `${first(m.away.toName)} stands in from ${day(m.away.start)}`)}</small>{/if}
            </span>
          </button>
          {#if m.away && (m.away.to === me || mayTake(m.sub))}<button class="b" disabled={doing.now} onclick={() => back(m)}>{m.away.state === "on" ? t("Wieder da", "Back again") : t("Doch nicht", "Not after all")}</button>
          {:else if !m.away && mayTake(m.sub)}<button class="b" aria-label={m.gone ? t(`Übergeben: Kunden von ${m.name}`, `Hand over: customers of ${m.name}`) : t(`Vertretung für ${m.name}`, `Stand-in for ${m.name}`)} onclick={() => (hand = m)}>{m.gone ? t("Übergeben", "Hand over") : t("Vertretung", "Stand-in")}</button>{/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}
{#if hand}<HandOver from={hand} onclose={() => (hand = undefined)} />{/if}

<style>
  ul {
    display: grid;
    gap: 2px;
    margin: 0 -12px;
  }
  li {
    display: flex;
    align-items: center;
    gap: 8px;
    padding-right: 12px;
  }
  .row {
    flex: 1;
    min-width: 0;
    text-align: left;
  }
  .mid {
    display: grid;
    gap: 5px;
  }
  .nm {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 0 12px;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .bar {
    display: block;
    height: 6px;
    border-radius: 3px;
    background: var(--field);
  }
  .bar i {
    display: block;
    min-width: 6px;
    height: 100%;
    border-radius: 3px;
    background: linear-gradient(90deg, var(--g1), var(--g2));
    animation: grow 0.7s var(--ease) calc(var(--i) * 60ms) backwards;
  }
  .bar i.gone {
    background: var(--hl3);
  }
  .bar i.none {
    display: none;
  }
  @keyframes grow {
    from {
      width: 0;
    }
  }
</style>
