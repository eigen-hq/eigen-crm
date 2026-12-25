<script lang="ts">
  // One company of a list the way it will look here, before anything is here.
  import { list, num, say, shortDay, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { kinds, stage, type Shown } from "../api";
  import Amount from "./Amount.svelte";
  let { c }: { c: Shown } = $props();
  const town = $derived([c.zip, c.city].filter(Boolean).join(" "));
  /** A day of another year says which. */
  const on = (d: string) => shortDay(d) + (d.slice(0, 4) === String(new Date().getFullYear()) ? "" : ` ${d.slice(0, 4)}`);
  const how = (d: Shown["deals"][number]) =>
    d.stage === "won" || d.stage === "lost" ? [d.until && t(`bis ${on(d.until)}`, `until ${on(d.until)}`), d.reason].filter(Boolean) : [d.closeOn && t(`Entscheidung ${on(d.closeOn)}`, `decision ${on(d.closeOn)}`)].filter(Boolean);
  const known = $derived([c.industry, [c.street, town].filter(Boolean).join(", "), c.country && c.country !== "DE" ? c.country : ""].filter(Boolean).join(", "));
</script>

<div class="c">
  <div class="top">
    <Avatar name={c.name} company={!c.sole} size={44} />
    <div class="mid">
      <h3>{c.name}</h3>
      {#if known}<p class="t2">{known}</p>{/if}
      {#if c.website || c.phone}<p class="mute small">{[c.website?.replace(/^https?:\/\/(www\.)?/, ""), c.phone].filter(Boolean).join(", ")}</p>{/if}
    </div>
    {#if c.stage}<span class="tag">{c.stage === "won" ? t("Kunde", "Customer") : say(stage(c.stage)!.short)}</span>{/if}
  </div>
  {#if c.people.length && !(c.sole && c.people.length === 1)}
    <ul>
      {#each c.people as p, i (i)}
        <li><Avatar name={p.name} size={30} /><span class="mid"><b>{p.name}</b>{#if p.role}<span class="t2">, {p.role}</span>{/if}<small>{[p.mails[0], p.phone, p.mobile].filter(Boolean).join(", ")}</small></span>
          {#if p.objected}<span class="tag">{t("Keine Werbung", "No advertising")}</span>{:else if p.agreed}<span class="tag">{t("Hat zugestimmt", "Agreed")}</span>{/if}</li>
      {/each}
    </ul>
  {:else if c.people[0]}{@const p = c.people[0]}<p class="t2">{[p.role, p.mails[0], p.phone, p.mobile].filter(Boolean).join(", ")}{#if p.objected}{" "}<span class="tag">{t("Keine Werbung", "No advertising")}</span>{/if}</p>{/if}
  {#each c.deals as d, i (i)}<p class="ln"><Icon name="card" size={16} /><span class="mid">{d.title}<small>{[say(stage(d.stage)!.name), ...how(d)].join(", ")}</small></span><Amount amount={d.amount} per={d.per} /></p>{/each}
  {#each c.todo as n, i (i)}<p class="ln"><Icon name="todo" size={16} /><span class="mid">{n.text}<small>{n.day ? t(`noch zu tun, ${on(n.day)}`, `still to do, ${on(n.day)}`) : t("noch zu tun", "still to do")}</small></span></p>{/each}
  {#each c.notes as n, i (i)}<p class="ln"><Icon name={kinds[n.kind].icon} size={16} /><span class="mid"><span class="note">{n.text}</span>{#if n.day}<small>{on(n.day)}</small>{/if}</span></p>{/each}
  {#if c.more}<p class="mute small">{t(`und ${num(c.more)} weitere`, `and ${num(c.more)} more`)}</p>{/if}
  {#if c.facts.length || c.owner || c.lastDay}
    <dl>
      {#if c.owner}<div><dt>{t("Kümmert sich", "Looks after them")}</dt><dd>{c.owner}</dd></div>{/if}
      {#if c.lastDay}<div><dt>{t("Letzter Kontakt", "Last contact")}</dt><dd>{on(c.lastDay)}</dd></div>{/if}
      {#each c.facts as f, i (i)}<div><dt>{f.key}</dt><dd>{f.value}</dd></div>{/each}
    </dl>
  {/if}
  {#if c.known && c.fills.length}<p class="t2 small">{t(`Neu dazu: ${list(c.fills)}.`, `New: ${list(c.fills)}.`)}</p>{/if}
</div>

<style>
  .c {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  .top {
    display: flex;
    align-items: flex-start;
    gap: 14px;
  }
  .mid {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }
  h3 {
    font-size: var(--t-title);
    font-weight: 600;
    line-height: 1.25;
    letter-spacing: var(--tr-t);
  }
  ul {
    display: grid;
    gap: 10px;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li,
  .ln {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .ln {
    align-items: flex-start;
  }
  .ln > :global(svg) {
    flex: none;
    margin-top: 2px;
    color: var(--mute);
  }
  b {
    font-weight: 500;
  }
  small {
    display: block;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .note {
    display: -webkit-box;
    overflow: hidden;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 4;
    line-clamp: 4;
  }
  dl {
    display: flex;
    flex-wrap: wrap;
    gap: 8px 24px;
    margin: 0;
  }
  dt {
    color: var(--mute);
    font-size: var(--t-cap);
  }
  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }
</style>
