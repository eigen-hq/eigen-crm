<script lang="ts">
  // What tells customers apart, to pick from: towns, industries, amounts, the last contact, and what this
  // company notes of its own.
  import { data, money, num, shortDay, t } from "@cell/app";
  import { api } from "../api";
  import type { Which } from "../which";
  let { which, set }: { which: Which; set: (w: Which) => void } = $props();
  const has = data(() => api.getFilters(), ["company", "fact"]);
  type Choice = { value: string; label: string };
  const day = (back: number) => new Date(Date.now() - back * 864e5).toLocaleDateString("sv");
  /** What is set and stands in no list is there too, so that no field says something else than what counts. */
  const all = (now: string, says: string, choices: Choice[]) => (now && !choices.some((c) => c.value === now) ? [{ value: now, label: says }, ...choices] : choices);
  const counted = (xs: { name: string; n: number }[]) => xs.map((x) => ({ value: x.name, label: `${x.name} (${num(x.n)})` }));
  const sums = [1000, 5000, 10000, 25000, 50000, 100000].map((n) => ({ value: String(n * 100), label: t(`ab ${num(n)} € im Jahr`, `from €${num(n)} a year`) }));
  const lasts = [
    { value: `after ${day(7)}`, label: t("in den letzten 7 Tagen", "in the last 7 days") },
    { value: `after ${day(30)}`, label: t("in den letzten 30 Tagen", "in the last 30 days") },
    ...[[1, 30], [3, 91], [6, 182], [12, 365]].map(([m, d]) => ({ value: `before ${day(d!)}`, label: m === 1 ? t("länger als einen Monat her", "more than a month ago") : m === 12 ? t("länger als ein Jahr her", "more than a year ago") : t(`länger als ${m} Monate her`, `more than ${m} months ago`) })),
  ];
  const last = $derived(which.lastBefore ? `before ${which.lastBefore}` : which.lastAfter ? `after ${which.lastAfter}` : "");
  const euros = (n: number | string) => money(Number(n)).replace(/[.,]00(?=\D*$)/, "");
  const sum = $derived(which.amountFrom && which.amountTo ? t(`${euros(which.amountFrom)} bis ${euros(which.amountTo)} im Jahr`, `${euros(which.amountFrom)} to ${euros(which.amountTo)} a year`) : which.amountTo ? t(`bis ${euros(which.amountTo)} im Jahr`, `up to ${euros(which.amountTo)} a year`) : t(`ab ${euros(which.amountFrom ?? 0)} im Jahr`, `from ${euros(which.amountFrom ?? 0)} a year`));
  const own = $derived((has.value?.details ?? []).filter((d) => d.values.length).slice(0, 8));
  const at = (key: string) => which.details?.find((d) => d.key === key)?.value ?? "";
  const detail = (key: string, value: string) => set({ ...which, details: [...(which.details ?? []).filter((d) => d.key !== key), ...(value ? [{ key, value }] : [])] });
</script>

{#snippet field(label: string, none: string, now: string, choices: Choice[], put: (v: string) => void, says = now)}
  {#if choices.length > 1 || now}<label class="field"><span>{label}</span><select value={now} onchange={(e) => put(e.currentTarget.value)}><option value="">{none}</option>{#each all(now, says, choices) as c (c.value)}<option value={c.value}>{c.label}</option>{/each}</select></label>{/if}
{/snippet}

{#if has.value}
  <div class="more">
    {@render field(t("Ort", "Town"), t("alle", "all"), which.city ?? "", counted(has.value.cities), (v) => set({ ...which, city: v || undefined }))}
    {@render field(t("Branche", "Industry"), t("alle", "all"), which.industry ?? "", counted(has.value.industries), (v) => set({ ...which, industry: v || undefined }))}
    {@render field(t("Betrag", "Amount"), t("egal", "any"), which.amountFrom || which.amountTo ? `${which.amountFrom ?? 0}${which.amountTo ? ` ${which.amountTo}` : ""}` : "", sums, (v) => set({ ...which, amountFrom: Number(v) || undefined, amountTo: undefined }), sum)}
    {@render field(t("Letzter Kontakt", "Last contact"), t("egal", "any"), last, lasts, (v) => set({ ...which, lastBefore: v.startsWith("before") ? v.slice(7) : undefined, lastAfter: v.startsWith("after") ? v.slice(6) : undefined }), which.lastBefore ? t(`vor dem ${shortDay(which.lastBefore)}`, `before ${shortDay(which.lastBefore)}`) : t(`seit dem ${shortDay(which.lastAfter ?? "")}`, `since ${shortDay(which.lastAfter ?? "")}`))}
    {#each own as d (d.key)}{@render field(d.key, t("egal", "any"), at(d.key), counted(d.values), (v) => detail(d.key, v))}{/each}
  </div>
{:else}<div class="wait" style:height="64px"></div>{/if}

<style>
  .more {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 168px), 1fr));
    gap: 12px 10px;
  }
  select {
    text-overflow: ellipsis;
  }
  @media (max-width: 45em) {
    .more {
      grid-template-columns: 1fr 1fr;
    }
  }
</style>
