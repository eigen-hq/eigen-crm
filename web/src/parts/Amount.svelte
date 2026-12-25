<script lang="ts">
  // What it is worth, and per what.
  import { money, t } from "@cell/app";
  let { amount, per }: { amount?: number | null; per?: string } = $props();
</script>

{#if amount}<span class="a">{money(amount)}{#if per === "month"}<small>{t(" im Monat", " a month")}</small>{:else if per === "year"}<small>{t(" im Jahr", " a year")}</small>{:else if per === "once"}<small>{t(" einmal", " once")}</small>{/if}</span>{/if}

<style>
  .a {
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }
  small {
    color: var(--mute);
    font-size: 0.86em;
  }
</style>
