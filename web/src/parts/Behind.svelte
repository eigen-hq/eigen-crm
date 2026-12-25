<script lang="ts" module>
  /** What is behind a number: a deal and what of it counts. */
  export type Line = { d: { id: number; companyId: number; company: string; web?: string; title?: string; amount?: number | null; per?: string }; /** What it adds, when that is not its amount. */ year?: number; once?: number; month?: number; note?: string };
  /** A number one wants to see through. */
  export type Sum = { title: string; lines: () => Promise<Line[]> | Line[]; /** One sentence on how it is counted. */ how?: string };
</script>

<script lang="ts">
  // Every number can be opened: the deals it is the sum of, and below them that sum.
  import { data, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { worth } from "../api";
  import Amount from "./Amount.svelte";
  import Money from "./Money.svelte";
  let { sum, onclose }: { sum: Sum; onclose: () => void } = $props();
  const all = data(async () => (await sum.lines()).map((l) => {
    const part = l.year !== undefined || l.once !== undefined || l.month !== undefined;
    return { ...l, part, counts: { month: l.month ?? 0, ...(part ? { year: l.year ?? 0, once: l.once ?? 0 } : worth(l.d)) } };
  }), ["deal"]);
  const size = (l: { counts: { month: number; year: number; once: number } }) => l.counts.month + l.counts.year + l.counts.once;
  const lines = $derived([...(all.value ?? [])].sort((a, b) => size(b) - size(a)));
  const total = $derived(lines.reduce((n, l) => ({ month: n.month + l.counts.month, year: n.year + l.counts.year, once: n.once + l.counts.once }), { month: 0, year: 0, once: 0 }));
</script>

<Sheet title={sum.title} {onclose}>
  {#if sum.how}<p class="t2 how">{sum.how}</p>{/if}
  {#if all.fault}<Fault fault={all.fault} again={all.again} small />
  {:else if !all.value}<div class="wait" style:height="200px"></div>
  {:else}
    <div class="rows">
      {#each lines as l (l.d.id)}
        <a class="row" href="/companies/{l.d.companyId}">
          <Avatar name={l.d.company} company size={32} web={l.d.web} />
          <span class="mid"><b class="cut">{l.d.company}</b>{#if l.note ?? l.d.title}<small class="cut">{l.note ?? l.d.title}</small>{/if}</span>
          <span class="r">{#if l.part}<Money {...l.counts} bare />{:else}<Amount amount={l.d.amount} per={l.d.per} />{#if l.d.per === "month"}<small><Money {...l.counts} bare /></small>{/if}{/if}</span>
        </a>
      {:else}<p class="mute">{t("Noch nichts.", "Nothing yet.")}</p>{/each}
    </div>
    {#if lines.length}<p class="sum"><span>{t("Zusammen", "Together")}</span><b><Money {...total} exact /></b></p>{/if}
  {/if}
</Sheet>

<style>
  .how {
    margin-bottom: 14px;
    line-height: 1.5;
  }
  .mid,
  .r {
    display: grid;
  }
  .r {
    flex: none;
    justify-items: end;
    font-variant-numeric: tabular-nums;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .sum {
    display: flex;
    justify-content: space-between;
    gap: 16px;
    padding: 14px 0 4px;
    margin-top: 8px;
    border-top: 1px solid var(--hl3);
  }
  .sum b {
    font-weight: 600;
    text-align: right;
  }
</style>
