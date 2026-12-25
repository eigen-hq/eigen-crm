<script lang="ts">
  // One of our pages for visitors as they see it, small. It is there to be looked at, not used.
  let { src, title }: { src: string; title: string } = $props();
</script>

<div class="peek"><iframe {src} {title} loading="lazy" tabindex="-1" inert></iframe></div>

<style>
  .peek {
    flex: none;
    width: 188px;
    height: 264px;
    overflow: hidden;
    border-radius: var(--r-md);
    background: var(--field);
    box-shadow: 0 0 0 1px var(--hl), var(--shadow-lg);
  }
  iframe {
    width: 376px;
    height: 528px;
    border: 0;
    transform: scale(0.5);
    transform-origin: 0 0;
    pointer-events: none;
  }
</style>
