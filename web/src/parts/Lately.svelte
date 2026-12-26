<script lang="ts">
  // What moved since last week, the weightiest first, each with the way it went.
  import { money, num, say, shortDay, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { stage, stages, type Outlook } from "../api";
  let { o, onclose }: { o: Outlook; onclose: () => void } = $props();
  type Moved = Outlook["moved"][number];
  const place = (s: string) => stages.findIndex((x) => x.id === s);
  const heads: Record<Moved["what"], string> = { won: t("Gewonnen", "Won"), lost: t("Abgesagt", "Lost"), on: t("Einen Schritt weiter", "A step on"), slipped: t("Später als gedacht", "Later than thought"), amount: t("Anderer Betrag", "Another amount"), new: t("Neu dazu", "New") };
  const groups = $derived((Object.keys(heads) as Moved["what"][]).map((what) => ({ what, of: o.moved.filter((m) => m.what === what) })).filter((g) => g.of.length));
  const per = (p?: string) => (p === "month" ? t(" im Monat", " a month") : p === "year" ? t(" im Jahr", " a year") : p === "once" ? t(" einmal", " once") : "");
  const how = (m: Moved) => {
    const d = m.deal, now = say(stage(d.stage)!.name);
    if (m.what === "slipped") return t(`Entscheidung ${shortDay(d.closeOn!)} statt ${shortDay(m.wasOn!)}`, `Decision ${shortDay(d.closeOn!)} instead of ${shortDay(m.wasOn!)}`);
    if (m.what === "amount") return t(`${money(d.amount ?? 0)}${per(d.per)} statt ${money(m.wasAmount ?? 0)}`, `${money(d.amount ?? 0)}${per(d.per)} instead of ${money(m.wasAmount ?? 0)}`);
    if ((m.what === "won" || m.what === "lost") && d.reason) return d.reason;
    return m.from ? `${say(stage(m.from)!.name)}, ${t("jetzt", "now")} ${now}` : d.title;
  };
</script>

<Sheet title={t("Seit letzter Woche", "Since last week")} {onclose}>
  {#each groups as g (g.what)}
    <h3>{heads[g.what]} <span class="mute">{g.of.length + (g.what === "new" ? (o.fresh ?? 0) : 0)}</span></h3>
    <div class="rows">
      {#each g.of as m (m.deal.id)}
        {@const to = place(m.deal.stage)}
        {@const from = m.from ? place(m.from) : -1}
        <a class="row" href="/companies/{m.deal.companyId}">
          <Avatar name={m.deal.company} company size={32} web={m.deal.web} />
          <span class="mid"><b class="cut">{m.deal.company}</b><small class="cut">{how(m)}</small></span>
          <span class="way" aria-hidden="true">{#each stages.slice(0, 5) as s, k (s.id)}<i class:was={m.what !== "lost" && k <= from} class:new={m.what !== "lost" && k > from && k <= to}></i>{/each}</span>
        </a>
      {/each}
    </div>
  {/each}
  {#if o.fresh}<p class="mute">{t(`Und ${num(o.fresh)} weitere neue.`, `And ${num(o.fresh)} more new ones.`)}</p>{/if}
</Sheet>

<style>
  h3 {
    margin: 18px 0 4px;
    font-size: var(--t-body);
    font-weight: 600;
  }
  h3:first-child {
    margin-top: 0;
  }
  h3 span {
    font-weight: 400;
  }
  .row .mid {
    display: grid;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .way {
    display: grid;
    grid-template-columns: repeat(5, 9px);
    gap: 3px;
  }
  .way i {
    height: 6px;
    border-radius: 3px;
    background: var(--field);
  }
  .way .was {
    background: color-mix(in oklch, var(--ink) 36%, transparent);
  }
  .way .new {
    background: var(--g1);
  }
</style>
