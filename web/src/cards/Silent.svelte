<script lang="ts">
  // Deals that have been silent for long, to put aside with one yes. One that still has a chance is taken out first.
  import { ago, data, num, t, type CardProps } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import Amount from "../parts/Amount.svelte";
  let { p, input, change, done }: CardProps = $props();
  const all = data(() => api.listDeals(), ["deal"]);
  const ids = $derived(input.ids as number[]);
  const deals = $derived((all.value?.deals ?? []).filter((d) => (p.input.ids as number[]).includes(d.id)).sort((a, b) => (a.lastAt ?? "").localeCompare(b.lastAt ?? "")));
  let whole = $state(false);
  const turn = (id: number) => change({ ids: ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id] });
</script>

{#if !all.value}<div class="wait" style:height="180px"></div>
{:else}
  <div class="rows">
    {#each whole ? deals : deals.slice(0, 6) as d (d.id)}
      {@const goes = ids.includes(d.id)}
      <div class="row" class:stays={!goes}>
        <a class="ln" href="/companies/{d.companyId}"><Avatar name={d.company} company size={32} web={d.web} /><span class="mid"><b class="cut">{d.company}</b><small class="cut">{d.lastAt ? t(`Zuletzt ${ago(d.lastAt)}`, `Last ${ago(d.lastAt)}`) : t("Nie gesprochen", "Never spoken")}</small></span><Amount amount={d.amount} per={d.per} /></a>
        {#if !done}<button class="b" aria-pressed={!goes} onclick={() => turn(d.id)} aria-label={goes ? t(`${d.company} offen lassen`, `Keep ${d.company} open`) : t(`${d.company} doch ablegen`, `Put ${d.company} aside after all`)}>{#if goes}{t("Offen lassen", "Keep open")}{:else}<Icon name="check" size={14} />{t("Bleibt offen", "Stays open")}{/if}</button>{/if}
      </div>
    {/each}
  </div>
  {#if deals.length > 6 && !whole}<p><button class="b" onclick={() => (whole = true)}>{t(`Alle ${num(deals.length)} zeigen`, `Show all ${num(deals.length)}`)}</button></p>{/if}
{/if}

<style>
  .ln {
    display: flex;
    flex: 1;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  .stays .ln {
    opacity: 0.55;
  }
  .mid {
    display: grid;
    flex: 1;
    min-width: 0;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
