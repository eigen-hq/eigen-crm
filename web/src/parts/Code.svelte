<script lang="ts">
  // A link as a code for a camera: for the stand at a fair, the van, the shop window.
  import { t } from "@cell/app";
  import Sheet from "@cell/app/Sheet.svelte";
  import { qr } from "@cell/ui/qr";

  let { url, title, file, onclose }: { url: string; title: string; file: string; onclose: () => void } = $props();
  const code = $derived(qr(url) ?? []), n = $derived(code.length + 8);
  const path = $derived(code.map((r, y) => r.map((on, x) => (on ? `M${x} ${y}h1v1h-1z` : "")).join("")).join(""));
  const view = $derived(`-4 -4 ${n} ${n}`);
  function give(b: Blob, ending: string) {
    const a = Object.assign(document.createElement("a"), { href: URL.createObjectURL(b), download: `${file}.${ending}` });
    a.click();
    setTimeout(() => URL.revokeObjectURL(a.href), 5000);
  }
  // Large enough for a poster, in whole pixels so that every edge stays sharp.
  function picture() {
    const u = Math.ceil(2000 / n), c = Object.assign(document.createElement("canvas"), { width: n * u, height: n * u }), g = c.getContext("2d")!;
    g.fillStyle = "#fff";
    g.fillRect(0, 0, c.width, c.height);
    g.fillStyle = "#000";
    code.forEach((r, y) => r.forEach((on, x) => on && g.fillRect((x + 4) * u, (y + 4) * u, u, u)));
    c.toBlob((b) => b && give(b, "png"));
  }
  const print = () => give(new Blob([`<svg xmlns="http://www.w3.org/2000/svg" viewBox="${view}" shape-rendering="crispEdges"><path fill="#fff" d="M-4-4h${n}v${n}h-${n}z"/><path d="${path}"/></svg>`], { type: "image/svg+xml" }), "svg");
</script>

<Sheet {title} {onclose}>
  <div class="code">
    <svg viewBox={view} role="img" aria-label={t("Code für die Kamera eines Telefons", "Code for a phone's camera")}><path d={path} /></svg>
    <p class="mute small">{url.replace(/^https?:\/\//, "")}</p>
    <p class="t2">{t("Kamera drauf halten, und die Seite geht auf. Probier es einmal mit deinem Telefon, bevor du ihn drucken lässt.", "Point a camera at it and the page opens. Try it once with your phone before you have it printed.")}</p>
  </div>
  {#snippet foot()}
    <button class="b p" onclick={picture}>{t("Als Bild laden", "Save it as a picture")}</button>
    <button class="b" onclick={print}>{t("Für die Druckerei", "For the print shop")}</button>
  {/snippet}
</Sheet>

<style>
  .code {
    display: grid;
    justify-items: center;
    gap: 12px;
    text-align: center;
  }
  svg {
    width: min(280px, 100%);
    border-radius: var(--r-md);
    background: #fff;
    fill: #000;
    shape-rendering: crispEdges;
  }
  .small {
    overflow-wrap: anywhere;
  }
  .t2 {
    max-width: 44ch;
    text-wrap: pretty;
  }
</style>
