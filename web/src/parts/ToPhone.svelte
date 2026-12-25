<script lang="ts">
  // Someone's contact for the phone: at the desk a code to hold the camera to,
  // on the phone itself the file it opens or passes on.
  import { data, Doing, t } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { qr } from "@cell/ui/qr";
  import { api } from "../api";
  let { id }: { id: number } = $props();
  const v = data(() => api.getVCard({ id }), ["person", "address", "company"]);
  const phone = matchMedia("(pointer: coarse)").matches;
  // A code holds only so much: without the address and the website if need be.
  const code = $derived.by(() => {
    const text = v.value?.text;
    if (!text || phone) return;
    for (const less of [/$^/, /^(ADR|URL|REV|TEL;TYPE=WORK,MAIN)/]) {
      try {
        return qr(text.replace(/\r\n /g, "").split("\r\n").filter((l) => l && !less.test(l) && !l.startsWith("REV")).join("\r\n"));
      } catch {
        continue;
      }
    }
  });
  const doing = new Doing();
  const save = () =>
    doing.do(async () => {
      const { file, text } = v.value!, card = new File([text], file, { type: "text/vcard" });
      if (phone && navigator.canShare?.({ files: [card] })) return void (await navigator.share({ files: [card] }).catch(() => {}));
      const a = document.createElement("a");
      a.href = URL.createObjectURL(card);
      a.download = file;
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 60_000);
    });
</script>

<div class="box">
  {#if v.fault}<Fault fault={v.fault} again={v.again} small />
  {:else if v.value}
    {#if code}
      <svg viewBox="-3 -3 {code.length + 6} {code.length + 6}" role="img" aria-label={t("Code mit dem Kontakt für die Kamera deines Handys", "Code with the contact for your phone's camera")}><path d={code.map((r, y) => r.map((on, x) => (on ? `M${x} ${y}h1v1h-1z` : "")).join("")).join("")} /></svg>
      <p>{t("Halte die Kamera deines Handys darauf, dann kannst du den Kontakt sichern.", "Point your phone's camera at it, then you can save the contact.")}</p>
    {/if}
    <button class="b" disabled={doing.now} onclick={save}><Icon name="phone" size={14} />{phone ? t("Kontakt sichern", "Save the contact") : t("Oder als Datei laden", "Or download it as a file")}</button>
  {:else}<div class="wait" style:height="180px"></div>{/if}
</div>

<style>
  .box {
    display: grid;
    gap: 12px;
    justify-items: start;
    padding: 16px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  .wait {
    width: 100%;
  }
  svg {
    width: min(220px, 100%);
    border-radius: var(--r-sm);
    background: #fff;
    fill: #000;
  }
</style>
