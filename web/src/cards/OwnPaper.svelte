<script lang="ts">
  // A file a customer sent is to become one of our own papers: one looks at it first.
  import { t, type CardProps } from "@cell/app";
  import Files from "@cell/app/Files.svelte";
  let { input, change, done }: CardProps = $props();
</script>

<Files ids={[input.fileId]} />
<label class="field"><span>{t("So heißt sie bei euren Unterlagen", "Its name among your documents")}</span><input readonly={done} value={input.name ?? ""} oninput={(e) => change({ name: e.currentTarget.value })} /></label>
<p class="mute small">{t("Die Datei kam von einem Kunden. Sagst du ja, bekommt sie jeder, der danach fragt.", "The file came from a customer. If you say yes, I will send it to anyone who asks for it.")}</p>
