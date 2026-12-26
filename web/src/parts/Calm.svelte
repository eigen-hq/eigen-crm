<script lang="ts">
  // Something that comes a moment later than the page: it opens calmly in
  // its place, so nothing jumps under the pointer.
  import type { Snippet } from "svelte";
  let { open, kept = false, children }: { open: boolean; /** Its place was there already: it only appears. */ kept?: boolean; children: Snippet } = $props();
</script>

{#if open}<div class="calm" class:kept><div>{@render children()}</div></div>{/if}

<style>
  .calm {
    display: grid;
    grid-template-rows: 1fr;
    min-width: 0;
  }
  .calm > div {
    min-width: 0;
    min-height: 0;
  }
  @media (prefers-reduced-motion: no-preference) {
    .calm:not(.kept) {
      animation: open 0.42s var(--ease);
    }
    .calm > div {
      overflow: hidden;
      animation:
        come 0.42s var(--ease),
        free 0s 0.42s forwards;
    }
  }
  @keyframes open {
    from {
      grid-template-rows: 0fr;
    }
  }
  @keyframes come {
    from {
      opacity: 0;
    }
  }
  @keyframes free {
    to {
      overflow: visible;
    }
  }
</style>
