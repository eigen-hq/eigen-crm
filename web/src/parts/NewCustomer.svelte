<script lang="ts">
  // Somebody new: a name is enough. Whether that is a person or a company is told by the name and the
  // address, and who is here already shows while one types it.
  import { data, Doing, go, Said, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Mark from "@cell/app/Mark.svelte";
  import Say from "@cell/app/Say.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, reads } from "../api";
  let { name = "", onclose }: { /** What was looked for and not found. */ name?: string; onclose: () => void } = $props();
  // svelte-ignore state_referenced_locally
  const f = $state({ name, person: "", phone: "", mail: "", city: "" });
  const said = new Said(f, reads("customer"));
  const doing = new Doing();
  const word = $derived(f.name.trim());
  const here = data(async () => (word.length > 2 ? await api.findCompanies({ text: word, limit: 3 }) : undefined), []);
  const same = $derived(here.value ? [...here.value.companies.filter((x) => !x.hit), ...(here.value.like ?? [])].slice(0, 2) : []);
  const save = (form: HTMLFormElement) =>
    doing.do(async () => {
      if (!(await said.ready(form))) return;
      const c = await api.createCompany(Object.fromEntries(Object.entries(f).filter(([, v]) => v.trim())) as typeof f);
      onclose();
      await go(`/companies/${c.id}`);
      tell(t(`${c.name} ist eingetragen.`, `${c.name} is added.`), { undo: true });
    }, true);
</script>

<Sheet title={t("Neuer Kunde", "New customer")} {onclose}>
  <form id="new" novalidate onsubmit={(e) => (e.preventDefault(), save(e.currentTarget))}>
    <Say {said} kind="company" hint={t("Hotel Astra in Hamburg, Frau Kessler, 040 1234567", "Hotel Astra in Hamburg, Ms Kessler, 040 1234567")} />
    <div class="fields">
      <label class="field"><span>{t("Name oder Webseite", "Name or website")}<Mark {said} of="name" /></span><input required autocomplete="off" bind:value={f.name} /></label>
      <label class="field"><span>{t("Mit wem sprecht ihr dort?", "Who do you talk to there?")}<Mark {said} of="person" /></span><input autocomplete="off" bind:value={f.person} /></label>
      <label class="field"><span>{t("Telefon", "Phone")}</span><input type="tel" autocomplete="off" bind:value={f.phone} /></label>
      <label class="field"><span>{t("Mail", "Email")}</span><input type="email" autocomplete="off" bind:value={f.mail} /></label>
      <label class="field all"><span>{t("Ort oder Anschrift", "Town or address")}</span><input autocomplete="off" bind:value={f.city} /></label>
    </div>
    <!-- Always as high as two of them: whoever is found while one types moves nothing. -->
    <div class="same" aria-live="polite">
      {#if doing.fault}<Fault fault={doing.fault} small />
      {:else if same.length}
        <p class="t2 small">{same.length > 1 ? t("Ähnliche gibt es schon. Sind es die?", "Similar ones are here already. Is it one of them?") : t("Das gibt es schon. Sind sie es?", "This one is here already. Is it them?")}</p>
        <div class="rows">{#each same as x (x.id)}<a class="row" href="/companies/{x.id}"><Avatar name={x.name} company={!x.sole} size={32} web={x.domain || x.website} /><span class="mid"><b class="cut">{x.name}</b><small class="cut">{x.hit || [x.industry, x.city].filter(Boolean).join(", ")}</small></span></a>{/each}</div>
      {:else}<p class="mute small">{t("Der Name genügt. Ob das ein Mensch oder eine Firma ist, erkenne ich selbst, und was fehlt, suche ich in euren Mails und auf ihrer Webseite.", "The name is enough. Whether it is a person or a company I can tell, and what is missing I look for in your mail and on their website.")}{" "}<a class="lk" href="/list">{t("Lieber eine Visitenkarte fotografieren", "Take a photo of a business card instead")}</a></p>{/if}
    </div>
  </form>
  {#snippet foot()}<button class="b p l" form="new" disabled={doing.now || !(word || said.words.trim())}>{t("Eintragen", "Add")}</button><button class="b l" type="button" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>

<style>
  form {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
  .same {
    display: grid;
    align-content: start;
    gap: 4px;
    min-height: 136px;
  }
  .mid {
    display: grid;
    line-height: 1.35;
  }
  b {
    font-weight: 500;
  }
  .row small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
</style>
