<script lang="ts">
  // What comes every year and what comes once: two numbers, each with its own word.
  import { money, t } from "@cell/app";
  import { round } from "../api";
  let { year, once, month = 0, exact = false, bare = false }: { year: number; once: number; month?: number; /** To the euro, where one can add it up. */ exact?: boolean; /** The unit stands above already. */ bare?: boolean } = $props();
  const n = $derived(exact || bare ? money : round);
</script>

{#if month}{n(month)}{#if !bare}{" "}{t("im Monat", "a month")}{/if}{:else if year || !once}{n(year)}{#if !bare}{" "}{t("im Jahr", "a year")}{/if}{/if}{#if year && once}{" "}{t("und", "and")}{" "}{/if}{#if once}{n(once)}{" "}{t("einmal", "once")}{/if}
