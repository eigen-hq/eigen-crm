<script lang="ts">
  // A company's own data, to put right. Most of it fills itself.
  import { Doing, list, Said, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Say from "@cell/app/Say.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, reads, type Company, type Whole } from "../api";
  let { company, site, onclose }: { company: Company; site?: Whole["site"]; onclose: () => void } = $props();
  const text = ["name", "website", "about", "industry", "size", "street", "zip", "city", "country", "phone", "vat", "billingMail", "came"] as const;
  // svelte-ignore state_referenced_locally
  const f = $state(Object.fromEntries(text.map((k) => [k, company[k] ?? ""])) as Record<(typeof text)[number], string>);
  // svelte-ignore state_referenced_locally
  const heard = new Said(f, reads("company", `company/${company.id}`), { fresh: false });
  const doing = new Doing();
  // Which page of their website says what of this, as long as it stands as it came.
  const said: Record<string, string> = { name: t("Name", "name"), about: t("was sie machen", "what they do"), industry: t("Branche", "industry"), size: t("Größe", "size"), street: t("Anschrift", "address"), phone: t("Telefon", "phone"), vat: t("USt-IdNr.", "VAT ID") };
  const pages = $derived([...new Set(site?.from.map((x) => x.url))].map((url) => ({ url, what: site!.from.filter((x) => x.url === url && said[x.field]).map((x) => said[x.field]!) })).filter((x) => x.what.length));
  const save = (form: HTMLFormElement) =>
    doing.do(async () => {
      if (!(await heard.ready(form))) return;
      // Only what was changed: that stays as said, the rest goes on filling itself.
      const x = Object.fromEntries(text.filter((k) => f[k] !== (company[k] ?? "")).map((k) => [k, f[k]]));
      await api.updateCompany({ id: company.id, ...x });
      tell(t("Gespeichert.", "Saved."), { undo: true });
      onclose();
    }, true);
</script>

{#snippet field(k: (typeof text)[number], label: string, o: { wide?: boolean; hint?: string; type?: string } = {})}
  <label class="field" class:all={o.wide}><span>{label}</span><input bind:value={f[k]} type={o.type ?? "text"} placeholder={o.hint ?? ""} required={k === "name"} /></label>
{/snippet}

<Sheet title={company.name} {onclose}>
  <form id="company" novalidate onsubmit={(e) => (e.preventDefault(), save(e.currentTarget))}>
    <Say said={heard} kind="company" label={t("Was hat sich geändert?", "What has changed?")} hint={t("Umgezogen, Hafenstraße 4, 20457 Hamburg. Rechnungen an buchhaltung@example.com", "Moved to Hafenstraße 4, 20457 Hamburg. Invoices to accounts@example.com")} />
    <div class="fields">
      {@render field("name", t("Name", "Name"), { wide: true })}
      {@render field("website", t("Webseite", "Website"), { wide: true, hint: "example.com" })}
      <label class="field all"><span>{t("Was machen sie?", "What do they do?")}</span><textarea bind:value={f.about}></textarea></label>
      {@render field("industry", t("Branche", "Industry"))}
      {@render field("size", t("Wie viele Leute?", "How many people?"))}
      {@render field("street", t("Straße", "Street"), { wide: true })}
      {@render field("zip", t("Postleitzahl", "Postal code"))}
      {@render field("city", t("Ort", "City"))}
      {@render field("phone", t("Telefon", "Phone"))}
      {@render field("country", t("Land", "Country"))}
      {@render field("vat", t("USt-IdNr.", "VAT ID"))}
      {@render field("billingMail", t("Rechnungen an", "Invoices to"), { type: "email" })}
      {@render field("came", t("Wie kamen sie zu euch?", "How did they come to you?"), { wide: true, hint: t("Empfehlung, Messe, Webseite", "Recommended, fair, website") })}
    </div>
    {#if pages.length}
      <div class="from">
        <p>{t("Das habe ich auf ihrer Webseite gelesen:", "I read this on their website:")}</p>
        <ul>{#each pages as x (x.url)}<li><a class="lk" href={x.url} target="_blank" rel="noreferrer">{x.url.replace(/^https?:\/\/(www\.)?|\/$/g, "")}</a>{" "}{list(x.what)}</li>{/each}</ul>
      </div>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="company" disabled={doing.now}>{t("Speichern", "Save")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    gap: 16px;
  }
  .from {
    color: var(--t2);
    font-size: var(--t-sm);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
</style>
