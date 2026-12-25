<script lang="ts">
  // A company's own data, to add or put right. Most of it fills itself.
  import { Doing, go, list, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, type Company, type Whole } from "../api";
  let { company, site, onclose }: { company?: Company; site?: Whole["site"]; onclose: () => void } = $props();
  const text = ["name", "website", "about", "industry", "size", "street", "zip", "city", "country", "phone", "vat", "billingMail", "came"] as const;
  // svelte-ignore state_referenced_locally
  let f = $state(Object.fromEntries(text.map((k) => [k, company?.[k] ?? ""])) as Record<(typeof text)[number], string>);
  // svelte-ignore state_referenced_locally
  let sole = $state(company?.sole ?? false);
  const doing = new Doing();
  // Which page of their website says what of this, as long as it stands as it came.
  const said: Record<string, string> = { name: t("Name", "name"), about: t("was sie machen", "what they do"), industry: t("Branche", "industry"), size: t("Größe", "size"), street: t("Anschrift", "address"), phone: t("Telefon", "phone"), vat: t("USt-IdNr.", "VAT id") };
  const pages = $derived([...new Set(site?.from.map((x) => x.url))].map((url) => ({ url, what: site!.from.filter((x) => x.url === url && said[x.field]).map((x) => said[x.field]!) })).filter((x) => x.what.length));
  const save = () =>
    doing.do(async () => {
      if (company) {
        // Only what was changed: that stays as said, the rest goes on filling itself.
        const x = Object.fromEntries(text.filter((k) => f[k] !== (company[k] ?? "")).map((k) => [k, f[k]]));
        await api.updateCompany({ id: company.id, ...x, ...(sole !== !!company.sole ? { sole } : {}) });
        tell(t("Gespeichert.", "Saved."), { undo: true });
        onclose();
      } else {
        const c = await api.createCompany({ ...Object.fromEntries(text.filter((k) => f[k]).map((k) => [k, f[k]])), sole });
        onclose();
        void go(`/companies/${c.id}`);
      }
    }, true);
</script>

{#snippet field(k: (typeof text)[number], label: string, o: { wide?: boolean; hint?: string; type?: string } = {})}
  <label class="field" class:wide={o.wide}><span>{label}</span><input bind:value={f[k]} type={o.type ?? "text"} placeholder={o.hint ?? ""} required={k === "name" && (!!company || !f.website.trim())} /></label>
{/snippet}

<Sheet title={company ? company.name : t("Neue Firma", "New company")} {onclose}>
  <form id="company" onsubmit={(e) => (e.preventDefault(), save())}>
    {@render field("name", company ? t("Name", "Name") : t("Name oder Webadresse", "Name or web address"), { wide: true })}
    {@render field("website", t("Webseite", "Website"), { wide: true, hint: "example.com" })}
    {#if company}
      <label class="field wide"><span>{t("Was machen sie?", "What do they do?")}</span><textarea bind:value={f.about}></textarea></label>
      {@render field("industry", t("Branche", "Industry"))}
      {@render field("size", t("Wie viele Leute?", "How many people?"))}
      {@render field("street", t("Straße", "Street"), { wide: true })}
      {@render field("zip", t("Postleitzahl", "Postal code"))}
      {@render field("city", t("Ort", "City"))}
      {@render field("phone", t("Telefon", "Phone"))}
      {@render field("country", t("Land (zwei Buchstaben)", "Country (two letters)"), { hint: "DE" })}
      {@render field("vat", t("USt-IdNr.", "VAT id"))}
      {@render field("billingMail", t("Rechnungen an", "Invoices to"), { type: "email" })}
      {@render field("came", t("Wie kamen sie zu euch?", "How did they come to you?"), { hint: t("Empfehlung, Messe, Webseite", "Recommended, fair, website") })}
    {:else}<p class="wide mute small">{t("Eins von beiden genügt. Den Rest finde ich auf ihrer Webseite und in euren Mails.", "One of the two is enough. I find the rest on their website and in your mail.")}</p>{/if}
    <label class="wide sole"><button type="button" class="sw" role="switch" aria-checked={sole} aria-label={t("Ein einzelner Mensch", "One person")} onclick={() => (sole = !sole)}></button><span>{t("Ein einzelner Mensch, keine Firma", "One person, not a company")}<small>{t("Für sie gelten strengere Regeln, wenn man sie zum ersten Mal anspricht.", "Stricter rules apply when approaching them for the first time.")}</small></span></label>
    {#if pages.length}
      <div class="wide from">
        <p>{t("Das habe ich auf ihrer Webseite gelesen:", "This I read on their website:")}</p>
        <ul>{#each pages as x (x.url)}<li><a class="lk" href={x.url} target="_blank" rel="noreferrer">{x.url.replace(/^https?:\/\/(www\.)?|\/$/g, "")}</a>{" "}{list(x.what)}</li>{/each}</ul>
      </div>
    {/if}
    {#if doing.fault}<div class="wide"><Fault fault={doing.fault} small /></div>{/if}
  </form>
  {#snippet foot()}<button class="b p l" form="company" disabled={doing.now}>{company ? t("Speichern", "Save") : t("Eintragen", "Add")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px 14px;
  }
  .wide {
    grid-column: 1 / -1;
  }
  .sole {
    display: flex;
    gap: 14px;
    align-items: flex-start;
    line-height: 1.5;
  }
  .sole span {
    display: grid;
  }
  .from {
    color: var(--t2);
    font-size: var(--t-sm);
    line-height: 1.5;
    overflow-wrap: anywhere;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
