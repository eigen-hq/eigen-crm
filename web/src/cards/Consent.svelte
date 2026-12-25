<script lang="ts">
  // Someone agreed to offers, says an AI. The sentence is the proof, so a person reads it and puts it right.
  import { t, type CardProps } from "@cell/app";
  let { input, change, done }: CardProps = $props();
</script>

{#if done}<p class="t2">{input.how}</p>
{:else}
  <label class="field"><span>{t("Wann und wie haben sie es gesagt?", "When and how did they say so?")}</span><textarea class="in" value={input.how ?? ""} oninput={(e) => change({ how: e.currentTarget.value })}></textarea></label>
  <p class="mute small">{t("Sag nur Ja, wenn das wirklich so war. Dieser Satz ist euer Nachweis, falls jemand fragt.", "Say yes only if that is how it was. This sentence is your proof if anyone asks.")}</p>
{/if}

<style>
  textarea {
    min-height: 72px;
    padding: 10px 14px;
    line-height: 1.5;
    resize: none;
    field-sizing: content;
  }
</style>
