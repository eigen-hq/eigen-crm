<script lang="ts">
  // An offer as it will stand on paper: who it goes to, what they get, what
  // it comes to. A yes writes the draft in the app for offers; the mail that
  // sends it is the next card.
  import { data, money, t, type CardProps } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import Mind from "../parts/Mind.svelte";
  let { input, change, done }: CardProps = $props();
  type Line = { title: string; qty: number; unit?: string; price?: number; quote?: string };
  const lines = $derived((input.lines ?? []) as Line[]);
  const firm = data(() => api.getCompany({ id: input.companyId }), ["company"]);
  const around = data(() => api.getAround({ id: input.companyId }));
  const c = $derived(firm.value?.company);
  const address = $derived(c ? [c.street, [c.zip, c.city].filter(Boolean).join(" ")].filter(Boolean).join(", ") : "");
  const total = $derived(lines.reduce((a, l) => a + Math.round((l.qty || 0) * (l.price ?? 0)), 0));
  const open = $derived(lines.filter((l) => !l.price).length);
  const units: Record<string, [string, string]> = { piece: ["Stück", "pieces"], hour: ["Stunden", "hours"], day: ["Tage", "days"], month: ["Monate", "months"], year: ["Jahre", "years"], flat: ["pauschal", "flat"], person: ["Personen", "people"], kwh: ["kWh", "kWh"], m2: ["m²", "m²"], m3: ["m³", "m³"] };
  const unit = (u?: string) => (u && !units[u] ? u : t(...units[u ?? "piece"]!));
  const set = (i: number, x: Partial<Line>) => change({ lines: lines.map((l, k) => (k === i ? { ...l, ...x } : l)) });
  // 1.188,50 and 1188.50 mean the same.
  const number = (s: string) => {
    const n = Number(s.replace(/[^\d.,]/g, "").replace(/[.,](?=\d{3}(\D|$))/g, "").replace(",", "."));
    return Number.isFinite(n) ? n : 0;
  };
  const show = (n: number, digits = 0) => new Intl.NumberFormat(t("de-DE", "en-GB"), { minimumFractionDigits: digits, maximumFractionDigits: 2, useGrouping: false }).format(n);
</script>

<Mind company={input.companyId} tip={false} />
<div class="paper">
  <div class="to">
    <p><b>{c?.name ?? ""}</b>{#if input.who}<span>{input.who}</span>{/if}{#if address}<span>{address}</span>{/if}</p>
    {#if c && !address && !done}<p class="mute small">{t("Die Anschrift kenne ich noch nicht, sie fehlt dann im Entwurf.", "I do not know the address yet, so it will be missing from the draft.")}</p>{/if}
  </div>
  <ul>
    {#each lines as l, i (i)}
      <li>
        <div class="what">
          {#if done}<b>{l.title}</b>{:else}<input class="ti" aria-label={t("Was sie bekommen", "What they get")} value={l.title} oninput={(e) => set(i, { title: e.currentTarget.value })} />{/if}
          {#if l.quote}<small>„{l.quote}“</small>{/if}
        </div>
        <div class="sums">
          <label><span class="vh">{t(`Menge von ${l.title}`, `Quantity of ${l.title}`)}</span><input class="n" readonly={done} inputmode="decimal" value={l.qty ? show(l.qty) : ""} placeholder="?" onchange={(e) => set(i, { qty: number(e.currentTarget.value) })} /><span class="u">{unit(l.unit)}</span></label>
          <span class="mute" aria-hidden="true">×</span>
          <label><span class="vh">{t(`Preis für eins von ${l.title}, in Euro`, `Price for one of ${l.title}, in euros`)}</span><input class="n" readonly={done} inputmode="decimal" value={l.price ? show(l.price / 100, 2) : ""} placeholder="?" onchange={(e) => set(i, { price: Math.round(number(e.currentTarget.value) * 100) })} /><span class="u">€</span></label>
          <b class="am">{l.price && l.qty ? money(Math.round(l.qty * l.price)) : ""}</b>
          {#if lines.length > 1 && !done}<button class="b round q" aria-label={t(`${l.title} weglassen`, `Leave out ${l.title}`)} onclick={() => change({ lines: lines.filter((_, k) => k !== i) })}><Icon name="x" size={14} /></button>{/if}
        </div>
      </li>
    {/each}
  </ul>
  {#if !done}<button class="b add" onclick={() => change({ lines: [...lines, { title: "", qty: 0, unit: "piece" }] })}><Icon name="plus" size={14} />{t("Noch etwas anbieten", "Offer something else")}</button>{/if}
  {#if total}<p class="total"><span>{t("Zusammen, ohne Steuer", "Together, without tax")}</span><b>{money(total)}{#if input.per === "month"}<small>{t(" im Monat", " a month")}</small>{:else if input.per === "year"}<small>{t(" im Jahr", " a year")}</small>{/if}</b></p>{/if}
  {#if input.text || !done}<textarea aria-label={t("Satz unter dem Angebot", "Sentence below the offer")} readonly={done} value={input.text ?? ""} placeholder={t("Ein Satz dazu, wenn du magst", "Add a sentence, if you like")} oninput={(e) => change({ text: e.currentTarget.value })}></textarea>{/if}
</div>
{#if !done && around.value}
  <p class="t2 small">
    {#if !around.value.writes}{t("Dein Konto darf in der App für Angebote nichts schreiben. Gib den Schritt an jemanden weiter, der es darf.", "Your account may not write offers in that app. Hand this step to somebody who can.")}
    {:else}{open ? (lines.length === 1 ? t("Den Preis kenne ich nicht. Trag ihn hier ein, oder gleich im Entwurf. ", "I do not know the price. Fill it in here, or in the draft. ") : t("Nicht jeden Preis kenne ich. Trag sie hier ein, oder gleich im Entwurf. ", "I do not know every price. Fill them in here, or in the draft. ")) : ""}{around.value.sends && !open ? t(`Es wird ein Entwurf in ${around.value.writes}. Danach liegt hier die Mail dazu, und mit deinem Ja geht sie raus.`, `It becomes a draft in ${around.value.writes}. Then the mail for it lies here, and goes out with your yes.`) : t(`Es wird ein Entwurf in ${around.value.writes}. Dort prüfst du ihn und schickst ihn ab.`, `It becomes a draft in ${around.value.writes}. You check and send it there.`)}{/if}
  </p>
{/if}

<style>
  .paper {
    display: grid;
    gap: 18px;
    padding: 24px;
    border-radius: var(--r-md);
    background: var(--bg-page);
    box-shadow: inset 0 0 0 1px var(--hl);
  }
  .to p:first-child {
    display: grid;
    gap: 2px;
    line-height: 1.45;
  }
  .to b,
  .what b {
    font-weight: 600;
  }
  .to span {
    color: var(--t2);
  }
  ul {
    display: grid;
    gap: 16px;
  }
  li {
    display: grid;
    gap: 8px;
    padding-top: 16px;
    border-top: 1px solid var(--hl);
  }
  .what {
    display: grid;
    gap: 2px;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
    line-height: 1.45;
    overflow-wrap: anywhere;
  }
  input {
    min-height: 32px;
    border: 0;
    border-radius: var(--r-xs);
    outline-offset: 2px;
    background: none;
  }
  input:not(:read-only) {
    box-shadow: inset 0 0 0 1px var(--edge);
  }
  .ti {
    width: 100%;
    padding: 0 10px;
    font-weight: 600;
  }
  .sums {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px 10px;
  }
  .sums label {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }
  .n {
    width: 76px;
    padding: 0 10px;
    font-variant-numeric: tabular-nums;
    text-align: right;
  }
  .u {
    color: var(--t2);
  }
  .am {
    margin-left: auto;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
  }
  .add {
    justify-self: start;
  }
  .total {
    display: flex;
    flex-wrap: wrap;
    align-items: baseline;
    justify-content: space-between;
    gap: 4px 14px;
    padding-top: 16px;
    border-top: 1px solid var(--hl);
  }
  .total > b {
    font-size: var(--t-title);
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    letter-spacing: var(--tr-t);
  }
  .total small {
    font-weight: 400;
  }
  textarea {
    width: 100%;
    padding: 0;
    border: 0;
    outline: 0;
    background: none;
    line-height: 1.5;
    resize: none;
    field-sizing: content;
  }
  textarea:not(:read-only) {
    padding-bottom: 10px;
    border-bottom: 1px solid var(--edge);
  }
  @media (max-width: 45em) {
    .paper {
      padding: 16px;
    }
    .n {
      min-height: 44px;
    }
  }
</style>
