<script lang="ts">
  // People nobody has been in touch with for years, to delete for good with one yes. Whoever is still needed is taken out first.
  import { ago, data, num, t, type CardProps } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  let { p, input, change, done }: CardProps = $props();
  const all = data(() => api.listLongAgo(), ["company", "moment"]);
  const ids = $derived(input.ids as number[]);
  const them = $derived((all.value?.companies ?? []).filter((x) => (p.input.ids as number[]).includes(x.id)));
  let whole = $state(false);
  const turn = (id: number) => change({ ids: ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id] });
  const people = (n: number) => (n === 1 ? t("1 Mensch", "1 person") : t(`${num(n)} Menschen`, `${num(n)} people`));
</script>

{#if done}<!-- Who they were is gone with them. -->
{:else if !all.value}<div class="wait" style:height="180px"></div>
{:else}
  <div class="rows">
    {#each whole ? them : them.slice(0, 6) as x (x.id)}
      {@const goes = ids.includes(x.id)}
      <div class="row" class:stays={!goes}>
        <a class="ln" href="/companies/{x.id}"><Avatar name={x.name} company size={32} web={x.web} /><span class="mid"><b class="cut">{x.name}</b><small>{x.lastAt ? t(`Zuletzt ${ago(x.lastAt)}`, `Last ${ago(x.lastAt)}`) : t("Nie gesprochen", "Never spoken")}{x.people ? `, ${people(x.people)}` : ""}{x.bought ? t(", hat gekauft", ", bought from us") : ""}</small></span></a>
        <button class="b" aria-pressed={!goes} onclick={() => turn(x.id)} aria-label={goes ? t(`${x.name} behalten`, `Keep ${x.name}`) : t(`${x.name} doch löschen`, `Delete ${x.name} after all`)}>{#if goes}{t("Behalten", "Keep")}{:else}<Icon name="check" size={14} />{t("Bleibt", "Stays")}{/if}</button>
      </div>
    {/each}
  </div>
  {#if them.length > 6 && !whole}<p><button class="b" onclick={() => (whole = true)}>{t(`Alle ${num(them.length)} zeigen`, `Show all ${num(them.length)}`)}</button></p>{/if}
  <p class="q">{t("Gelöscht ist gelöscht: Das lässt sich nicht zurücknehmen. Wer keine Werbung wollte, bekommt auch danach keine.", "Deleted is deleted: this cannot be undone. Whoever wanted no advertising will not get any afterwards either.")}</p>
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
  small,
  .q {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .q {
    margin-top: 12px;
  }
</style>
