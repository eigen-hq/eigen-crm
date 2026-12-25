<script lang="ts">
  // A list an AI read and would take in: what comes of it in numbers, and the way to look at it in full.
  import { data, list, num, t, type CardProps } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some } from "../api";
  let { input, done }: CardProps = $props();
  const seen = data(async () => (done ? undefined : await api.readContacts(input as Parameters<typeof api.readContacts>[0])));
  const v = $derived(seen.value);
  const fresh = $derived(v ? [v.companies && some(v.companies, t("neue Firma", "new company"), t("neue Firmen", "new companies")), v.people && some(v.people, t("neuer Mensch", "new person"), t("neue Menschen", "new people")), v.filled && t(`Ergänzungen bei ${num(v.filled)}`, `additions to ${num(v.filled)}`)].filter((x): x is string => !!x) : []);
</script>

{#if seen.fault}<Fault fault={seen.fault} small />
{:else if v}
  <div class="paper">
    <p class="lead">{fresh.length ? list(fresh) : t("Nichts Neues", "Nothing new")}</p>
    {#if v.consents}<p><Icon name="check" size={14} />{t(`${some(v.consents, "Mensch hat", "Menschen haben")} laut Liste zugestimmt, Angebote zu bekommen. Sag nur Ja, wenn das stimmt.`, `The list says ${some(v.consents, "person", "people")} agreed to receive offers. Say yes only if that is true.`)}</p>{/if}
    {#if input.fileId}<a class="b" href={`/list?file=${input.fileId}`}><Icon name="eye" size={14} />{t("Liste ansehen", "Look at the list")}</a>{/if}
  </div>
{/if}

<style>
  .paper {
    display: grid;
    justify-items: start;
    gap: 12px;
    padding: 16px 20px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  p {
    line-height: 1.5;
  }
  p :global(svg) {
    margin-right: 8px;
    vertical-align: -2px;
  }
</style>
