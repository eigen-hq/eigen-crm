<script lang="ts">
  // The page for enquiries is there: once shown, with all one needs to use it.
  import type { CardProps } from "@cell/app";
  import Website from "../parts/Website.svelte";
  let { done }: CardProps = $props();
</script>

{#if !done}<Website brief />{/if}
