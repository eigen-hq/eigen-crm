<script lang="ts">
  // Tell them all at once: one sentence at the top, and below what went out before and what came of it.
  import { ago, data, num, t } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some, type Many } from "../api";
  import ManyGoing from "../parts/ManyGoing.svelte";
  import WriteMany from "../parts/WriteMany.svelte";
  const all = data(() => api.listMany(), ["many", "many_to", "moment", "proposal"]);
  const list = $derived(all.value?.many ?? []);
  const going = $derived(list.filter((m) => m.state === "going"));
  const rest = $derived(list.filter((m) => m.state !== "going"));
  const what = (m: Many) => {
    const c = m.count;
    if (m.state === "draft") return t(`Wartet auf dein Ja. ${some(c.to, "Firma bekommt", "Firmen bekommen")} sie dann.`, `Waiting for your yes. Then ${some(c.to, "company will get", "companies will get")} it.`);
    if (m.state === "held") return t(`Steht still: ${num(c.left)} haben sie noch nicht.`, `On hold: ${num(c.left)} have not received it yet.`);
    return [t(`An ${some(c.sent, "Firma", "Firmen")}`, `To ${some(c.sent, "company", "companies")}`), c.answered && t(`${num(c.answered)} ${c.answered === 1 ? "hat" : "haben"} geantwortet`, `${num(c.answered)} answered`), c.dead && (c.dead === 1 ? t("eine Adresse gibt es nicht mehr", "one address does not exist") : t(`${num(c.dead)} Adressen gibt es nicht mehr`, `${num(c.dead)} addresses do not exist`)), m.state === "stopped" && t("angehalten", "stopped")].filter(Boolean).join(", ");
  };
</script>

<div class="page">
  <header class="head">
    <h1 class="headline">{t("Sag es allen auf einmal.", "Tell them all at once.")}</h1>
    <p class="lead">{t("Ein Satz genügt. Jeder Kunde bekommt eine eigene Mail, so wie ihr ihm sonst auch schreibt, und niemand sieht die anderen.", "One sentence is enough. Each customer gets an email of their own, the way you always write to them, and nobody sees the others.")}</p>
  </header>
  <section class="card"><h2 class="ct"><Icon name="mail" />{t("An alle, die bei euch kaufen", "To everyone who buys from you")}<a class="lk end" href="/companies">{t("Andere aussuchen", "Pick others")}</a></h2><WriteMany /></section>
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />{/if}
  {#each going as m (m.id)}<section class="card"><ManyGoing {m} link again={all.again} /></section>{/each}
  {#if rest.length}
    <section class="card">
      <h2 class="ct"><Icon name="clock" />{t("Bisher", "So far")}</h2>
      <div class="rows">
        {#each rest as m (m.id)}
          <a class="row" href="/many/{m.id}">
            <span class="mid"><b class="cut">{m.title}</b><small>{what(m)}</small></span>
            <small class="r">{ago(m.startedAt || m.at)}</small>
          </a>
        {/each}
      </div>
    </section>
  {/if}
  {#if all.value}<p class="mute small end">{t("Ob jemand eine Mail öffnet oder etwas darin anklickt, messen wir nicht. Das geht niemanden etwas an, und eine Antwort sagt mehr.", "We do not track who opens an email or clicks a link in it. That is nobody's business, and a reply says more.")}</p>{/if}
</div>

<style>
  .mid {
    display: grid;
    gap: 2px;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
    line-height: 1.45;
  }
  .r {
    flex: none;
    text-align: right;
  }
  .row {
    min-height: 60px;
  }
  p.end {
    max-width: 62ch;
    padding: var(--s4) var(--s5);
    line-height: 1.5;
  }
  @media (max-width: 720px) {
    p.end {
      padding: var(--s3) var(--s4);
    }
  }
</style>
