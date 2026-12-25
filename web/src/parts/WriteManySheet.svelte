<script lang="ts">
  // Write to those one is looking at.
  import Sheet from "@cell/app/Sheet.svelte";
  import WriteMany, { type Part } from "./WriteMany.svelte";
  let { title, part, onclose }: { title: string; part: Part; onclose: () => void } = $props();
</script>

<Sheet {title} {onclose}><WriteMany {part} {onclose} focus /></Sheet>
