<script lang="ts">
  // A list an AI read and would take in: what comes of it in numbers, and the way to look at it in full.
  import { data, list, num, t, type CardProps } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some } from "../api";
  import { along, who } from "../lists";
  let { input, done }: CardProps = $props();
  const seen = data(async () => (done ? undefined : await api.readContacts(input as Parameters<typeof api.readContacts>[0])));
  const v = $derived(seen.value);
  const fresh = $derived(v ? [...who(v, v.customers), ...along(v), ...(v.moved ? [t(`${some(v.moved, "Geschäft, das", "Geschäfte, die")} weiter ${v.moved === 1 ? "ist" : "sind"}`, `${some(v.moved, "deal", "deals")} that went further`)] : []), ...(v.filled ? [t(`Ergänzungen bei ${num(v.filled)}`, `additions to ${num(v.filled)}`)] : [])] : []);
  /** All files it is about, for the page that shows them in full. */
  const files = $derived([input.fileId, ...((input.files ?? []) as { fileId?: number }[]).map((f) => f.fileId)].filter(Boolean).join(","));
</script>

{#if seen.fault}<Fault fault={seen.fault} small />
{:else if v}
  <div class="paper">
    <p class="lead">{fresh.length ? list(fresh) : t("Nichts Neues", "Nothing new")}</p>
    {#each v.owners.filter((o) => o.to !== "nobody") as o (o.name)}<p class="t2">{o.to === "all" ? t(`${some(o.companies, "Kunde", "Kunden")} von ${o.name} verteile ich gleichmäßig auf ${list(o.over)}.`, `I spread ${some(o.companies, "customer", "customers")} from ${o.name} evenly across ${list(o.over)}.`) : t(`${some(o.companies, "Kunde", "Kunden")} von ${o.name} übernimmt ${o.to}.`, `${o.to} takes over ${some(o.companies, "customer", "customers")} from ${o.name}.`)}</p>{/each}
    {#if v.consents}<p><Icon name="check" size={14} />{t(`${some(v.consents, "Mensch hat", "Menschen haben")} laut Liste zugestimmt, Angebote zu bekommen. Sag nur Ja, wenn das stimmt.`, `The list says ${some(v.consents, "person", "people")} agreed to receive offers. Say yes only if that is true.`)}</p>{/if}
    {#if files}<a class="b" href={`/list?file=${files}`}><Icon name="eye" size={14} />{t("Liste ansehen", "Look at the list")}</a>{/if}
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
