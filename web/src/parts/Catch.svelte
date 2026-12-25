<script lang="ts">
  // While this is on, a file dropped anywhere on the page is for whatever asked for one, and not for the talk.
  let { on = true, over = $bindable(false), take }: { on?: boolean; over?: boolean; take: (files: File[]) => void } = $props();
  const mine = (e: DragEvent) => on && !!e.dataTransfer?.types.includes("Files") && (e.stopImmediatePropagation(), true);
</script>

<svelte:window
  ondragentercapture={(e) => mine(e) && (over = true)}
  ondragovercapture={(e) => mine(e) && e.preventDefault()}
  ondragleavecapture={(e) => mine(e) && !e.relatedTarget && (over = false)}
  ondropcapture={(e) => mine(e) && (e.preventDefault(), (over = false), take([...e.dataTransfer!.files]))}
/>
