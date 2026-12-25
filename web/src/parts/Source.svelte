<script lang="ts">
  // Where something is written, always the same sign: the proof is one press away.
  import { t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  let { press, href, quote, of = "" }: { /** Left out: it is part of something one can press. */ press?: () => void; href?: string; quote?: string; /** Whose word it is, or the file it stands in: for those who hear the page. */ of?: string } = $props();
  const label = $derived(of ? t(`Nachlesen: ${of}`, `Read it: ${of}`) : undefined);
</script>

{#snippet sign()}<Icon name="chat" size={12} />{t("Nachlesen", "Read it")}{/snippet}
{#if href}<a class="lk src" {href} target="_blank" rel="noreferrer" title={quote} aria-label={label}>{@render sign()}</a>
{:else if press}<button type="button" class="lk src" title={quote} aria-label={label} onclick={press}>{@render sign()}</button>
{:else}<span class="lk src">{@render sign()}</span>{/if}

<style>
  .src {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 0;
    border: 0;
    background: none;
    font-size: min(var(--t-sm), 1em);
    white-space: nowrap;
  }
  /* The thumb gets more room than the eye sees. */
  :is(a, button).src::after {
    content: "";
    position: absolute;
    inset: -12px -8px;
  }
</style>
