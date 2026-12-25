<script lang="ts">
  // One press, and it is in the clipboard. Where the browser does not let us, it stands there to be taken by hand.
  import { t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  let { text, label, main = false }: { text: string; label: string; main?: boolean } = $props();
  let copied = $state(false), byHand = $state(false), field = $state<HTMLTextAreaElement>();
  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      copied = true;
      setTimeout(() => (copied = false), 2400);
    } catch {
      byHand = true;
      setTimeout(() => field?.select());
    }
  }
</script>

<button class="b" class:p={main} onclick={copy}><Icon name={copied ? "check" : "copy"} size={14} />{copied ? t("Kopiert", "Copied") : label}</button>
<span class="off" role="status">{copied ? t("Kopiert.", "Copied.") : ""}</span>
{#if byHand}<textarea class="in" bind:this={field} readonly value={text} aria-label={label} onfocus={(e) => e.currentTarget.select()}></textarea>{/if}

<style>
  .off {
    position: absolute;
    clip-path: inset(50%);
  }
  textarea {
    flex: 1 1 100%;
    min-height: 88px;
    font: var(--t-sm) var(--font-mono);
  }
</style>
