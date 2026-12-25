<script lang="ts">
  // One of our pages for visitors, live and as high as it is: here one can write in it like a visitor.
  let { src, title }: { src: string; title: string } = $props();
  let high = $state(560);
  function fit(e: Event) {
    const inside = (e.currentTarget as HTMLIFrameElement).contentDocument?.querySelector("#app > *, body > *");
    if (!inside) return;
    const see = new ResizeObserver(() => (high = Math.ceil(inside.scrollHeight)));
    see.observe(inside);
  }
</script>

<iframe {src} {title} style:height="{high}px" onload={fit}></iframe>

<style>
  iframe {
    width: 100%;
    border: 0;
    border-radius: var(--r-lg);
    background: var(--bg-page);
    box-shadow: 0 0 0 1px var(--hl), var(--shadow-lg);
    transition: height var(--d2) var(--ease);
  }
</style>
