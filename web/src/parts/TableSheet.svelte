<script lang="ts">
  // What is on the page goes along as a table: for the fair, the Christmas
  // cards, the tax adviser. Whoever wants no advertising is marked in it, and
  // that is said before, not found out afterwards.
  import { data, Doing, download, num, t } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some } from "../api";
  let { part, onclose }: { /** What the page shows. */ part: { q?: string; only?: "customers" | "open" | "quiet" | "never"; owner?: string }; onclose: () => void } = $props();
  let by = $state<"company" | "person">("company");
  const input = $derived({ ...part, by });
  const v = data(() => api.exportCustomers(input), ["company", "person"]);
  const no = $derived.by(() => {
    const s = v.value, i = s?.head.findIndex((h) => h === "Keine Werbung" || h === "No advertising") ?? -1;
    return i < 0 ? 0 : s!.rows.filter((r) => r[i]).length;
  });
  const n = $derived(v.value?.rows.length ?? 0);
  const which = $derived(part.q ? t(`zu „${part.q}“`, `for “${part.q}”`) : part.owner ? (part.owner === "me" ? t("um die du dich kümmerst", "that you look after") : t("wie gerade auf der Seite", "as on the page right now")) : { "": "", never: "", customers: t("die bei euch kaufen", "that buy from you"), open: t("mit einem offenen Geschäft", "with an open deal"), quiet: t("bei denen es still ist", "that have gone quiet") }[part.only ?? ""]);
  const doing = new Doing();
  const get = (kind: "xlsx" | "csv") => doing.do(async () => (await download("exportCustomers", input, kind), onclose()), true);
</script>

<Sheet title={t("Als Tabelle mitnehmen", "Take it along as a table")} {onclose}>
  <div class="stack s">
    <div class="seg" role="radiogroup" aria-label={t("Was steht in einer Zeile?", "What does a row hold?")}>
      <button role="radio" aria-checked={by === "company"} onclick={() => (by = "company")}>{t("Je Firma eine Zeile", "One row per company")}</button>
      <button role="radio" aria-checked={by === "person"} onclick={() => (by = "person")}>{t("Je Mensch eine Zeile", "One row per person")}</button>
    </div>
    <p class="t2">{by === "company" ? t("Adresse, Telefon, Ansprechpartner, Stand, Betrag und letzter Kontakt. Gut für den Überblick und das Steuerbüro.", "Address, phone, contact, stage, amount and last contact. Good for an overview and the tax adviser.") : t("Name, Aufgabe, Mail, Telefon und die Adresse der Firma. Gut für Karten, Einladungen und Messen.", "Name, role, mail, phone and the company's address. Good for cards, invitations and fairs.")}</p>
    {#if v.fault}<Fault fault={v.fault} again={v.again} small />
    {:else if v.value}
      <p>{by === "company" ? some(n, t("Firma", "company"), t("Firmen", "companies")) : some(n, t("Zeile", "row"), t("Zeilen", "rows"))}{which ? `, ${which}` : ""}</p>
      {#if no}<p class="note"><Icon name="info" size={16} /><span>{by === "company" ? t(`Bei ${no === 1 ? "einer Firma" : num(no)} möchte jemand keine Werbung. Das steht in der Spalte „Keine Werbung“.`, `At ${no === 1 ? "one company" : num(no)} somebody wants no advertising. It stands in the column “No advertising”.`) : t(`${no === 1 ? "Ein Mensch davon möchte" : `${num(no)} davon möchten`} keine Werbung. Das steht in der Spalte „Keine Werbung“.`, `${no === 1 ? "One of them wants" : `${num(no)} of them want`} no advertising. It stands in the column “No advertising”.`)}</span></p>{/if}
    {:else}<div class="wait" style:height="48px"></div>{/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  </div>
  {#snippet foot()}<button class="b p l" disabled={doing.now || !n} onclick={() => get("xlsx")}>{t("Excel laden", "Download Excel")}</button><button class="b l" disabled={doing.now || !n} onclick={() => get("csv")}>CSV</button>{/snippet}
</Sheet>

<style>
  .s {
    gap: 16px;
  }
  .seg {
    justify-self: start;
    max-width: 100%;
  }
  .note {
    display: flex;
    gap: 10px;
    color: var(--t2);
  }
  .note > :global(svg) {
    flex: none;
    margin-top: 3px;
  }
</style>
