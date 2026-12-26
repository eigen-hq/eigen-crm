<script lang="ts">
  // Everyone who gets a message to many, as one sees them at a glance: whose mail lies open, who has it by
  // now, who wrote back and where nobody lives any more. A press opens their mail. A handful has their names.
  import { num, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import type { Getter, ManyWhole } from "../api";
  let { v, i, pick, more }: { v: ManyWhole; i: number; pick: (i: number) => void; /** Opens all their names. */ more: () => void } = $props();
  const most = matchMedia("(max-width: 30em)").matches ? 13 : 30; // two rows
  const few = $derived(v.to.length <= 6);
  const out = $derived(v.state !== "draft");
  const how = (g: Getter) =>
    g.dead ? t("kam nicht an", "did not arrive") : g.answer ? t("hat geantwortet", "answered") : g.off ? t("möchte keine Werbung mehr", "wants no more advertising") : g.state === "unsure" ? t("ungewiss", "not sure") : g.state === "sent" ? t("hat sie", "has it") : out ? t("noch nicht", "not yet") : "";
</script>

<ul>
  {#each v.to.slice(0, most) as g, n (g.companyId)}
    <li class:wait={out && !g.state} class:dead={g.dead} style:--n={n}>
      <button class:on={n === i} class:few aria-current={n === i ? "true" : undefined} aria-label={[g.company, how(g)].filter(Boolean).join(", ")} title={[g.company, how(g)].filter(Boolean).join(", ")} onclick={() => pick(n)}><Avatar name={g.company} company size={36} web={g.web} />{#if few}<span class="cut">{g.company}</span>{/if}</button>
      {#if g.dead}<i class="bad"><Icon name="x" size={9} /></i>{:else if g.answer}<i class:wants={g.answer.wants}><Icon name="chat" size={9} /></i>{/if}
    </li>
  {/each}
  {#if v.to.length > most}<li><button class="rest" aria-label={t("Alle zeigen", "Show all")} onclick={more}>+{num(v.to.length - most)}</button></li>{/if}
</ul>

<style>
  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  li {
    position: relative;
    display: flex;
    animation: popin 0.4s var(--ease) calc(min(var(--n), 20) * 30ms) backwards;
    transition: opacity var(--d3) var(--ease);
  }
  .wait {
    opacity: 0.35;
  }
  .dead button {
    filter: grayscale(1);
    opacity: 0.55;
  }
  button {
    display: flex;
    padding: 0;
    border: 0;
    border-radius: 11px;
    background: none;
    transition: transform var(--d1) var(--ease), box-shadow var(--d1) var(--ease);
  }
  button:hover {
    transform: translateY(-2px);
  }
  .few {
    align-items: center;
    gap: 10px;
    max-width: 260px;
    padding-right: 14px;
    background: var(--field);
    color: var(--ink);
    font-weight: 500;
  }
  .on {
    box-shadow: 0 0 0 2px var(--bg-page), 0 0 0 4px var(--ink);
  }
  i {
    position: absolute;
    left: 23px;
    bottom: -5px;
    display: grid;
    place-items: center;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    background: var(--ink);
    box-shadow: 0 0 0 2px var(--bg-page);
    color: var(--bg-page);
    pointer-events: none;
  }
  .wants {
    background: var(--primary);
    color: var(--on-primary);
  }
  .bad {
    background: var(--bad);
    color: var(--white);
  }
  .rest {
    align-items: center;
    justify-content: center;
    min-width: 36px;
    height: 36px;
    padding: 0 8px;
    background: var(--field);
    color: var(--t2);
    font-size: var(--t-sm);
    font-weight: 500;
  }
</style>
