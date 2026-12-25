<script lang="ts">
  // What an AI would change about a company, where it matters who says so: what stood there, what would
  // stand there. The new value can be put right before the yes.
  import { data, t, type CardProps } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, type Company } from "../api";
  let { input, change, done }: CardProps = $props();
  const labels: Partial<Record<keyof Company, string>> = {
    billingMail: t("Rechnungen an", "Invoices to"), name: t("Name", "Name"), website: t("Webseite", "Website"), domain: t("Mailadressen enden auf", "Mail addresses end in"), about: t("Was sie machen", "What they do"),
    industry: t("Branche", "Industry"), size: t("Leute", "People"), street: t("Straße", "Street"), zip: t("Postleitzahl", "Postal code"), city: t("Ort", "City"), country: t("Land", "Country"), phone: t("Telefon", "Phone"), vat: t("USt-IdNr.", "VAT id"), source: t("Woher ihr euch kennt", "How you know each other"),
  };
  const was = data(async () => (done ? undefined : (await api.getCompany({ id: input.id })).company), ["company"]);
  const rows = $derived((Object.keys(labels) as (keyof Company)[]).filter((k) => typeof input[k] === "string"));
</script>

<div class="paper">
  {#each rows as k (k)}
    {@const old = was.value?.[k]}
    <div class="one">
      <label for="new-{k}">{labels[k]}</label>
      {#if done}<b>{input[k]}</b>
      {:else}
        {#if old && old !== input[k]}<span class="old"><span class="off">{t("Bisher:", "Until now:")}</span>{old}</span><Icon name="arrow" size={14} />{/if}
        <input id="new-{k}" class="in" value={input[k]} oninput={(e) => change({ [k]: e.currentTarget.value })} />
      {/if}
    </div>
  {/each}
</div>
{#if rows.includes("billingMail") && !done}<p class="mute small">{t("Frag kurz nach, wenn die neue Adresse per Mail kam. Mit solchen Mails leiten Betrüger Rechnungen um.", "Ask them in person if the new address came by mail. Such mails are how fraudsters redirect invoices.")}</p>{/if}

<style>
  .paper {
    display: grid;
    gap: 14px;
    padding: 16px 20px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  .one {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px 12px;
  }
  label {
    flex: 1 1 100%;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .old {
    color: var(--mute);
    text-decoration: line-through;
    overflow-wrap: anywhere;
  }
  .off {
    position: absolute;
    clip-path: inset(50%);
  }
  input {
    flex: 1 1 220px;
    min-width: 0;
    box-shadow: inset 0 0 0 1px var(--edge);
  }
  b {
    font-weight: 500;
    overflow-wrap: anywhere;
  }
</style>
