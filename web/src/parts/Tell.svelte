<script lang="ts">
  // One field to tell something in: typed, or spoken on the way to the car.
  import { here, t, wrong } from "@cell/app";
  import { canSpeak, listen, type Listening } from "@cell/app/voice";
  import Icon from "@cell/ui/Icon.svelte";
  import { untrack } from "svelte";

  let { label, value, set, hint = "", focus = false, quiet = false }: { label: string; value: string; set: (said: string) => void; hint?: string; focus?: boolean; /** The label is only for those who hear it: what is asked stands right above. */ quiet?: boolean } = $props();
  let ear = $state.raw<Listening>(), writing = $state(false), level = $state(0), field = $state<HTMLTextAreaElement>();
  const speech = $derived(canSpeak && !!here.me?.speech);
  $effect(() => {
    if (focus) field?.focus();
  });
  $effect(() => {
    if (!ear) return;
    const now = ear;
    let raf = requestAnimationFrame(function step() {
      level = now.level();
      raf = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(raf);
  });
  async function speak() {
    try {
      if (!ear) return void (ear = await listen("company"));
      const now = ear;
      ear = undefined;
      writing = true;
      set([value.trim(), (await now.stop()).trim()].filter(Boolean).join(" "));
      field?.focus();
    } catch (e) {
      wrong(e);
    } finally {
      writing = false;
    }
  }
  $effect(() => () => untrack(() => ear)?.cancel());
</script>

<div class="field">
  {#if !quiet}<span aria-hidden="true">{label}</span>{/if}
  <div class="tell" class:ear>
    <textarea bind:this={field} aria-label={label} {value} rows="2" placeholder={ear ? t("Ich höre zu …", "I am listening …") : writing ? t("Ich schreibe es auf …", "I am writing it down …") : hint} oninput={(e) => set(e.currentTarget.value)}></textarea>
    {#if speech}<button type="button" class="b round" class:p={ear} disabled={writing} aria-pressed={!!ear} aria-label={ear ? t("Fertig gesprochen", "Done speaking") : t(`Sprechen: ${label}`, `Speak: ${label}`)} title={ear ? t("Fertig gesprochen", "Done speaking") : t("Sprechen", "Speak")} style:--v={level} onclick={speak}><Icon name={ear ? "check" : "mic"} size={18} /></button>{/if}
  </div>
</div>

<style>
  .tell {
    position: relative;
  }
  .tell textarea {
    display: block;
    min-height: 76px;
    padding-right: 60px;
  }
  .tell button {
    position: absolute;
    right: 8px;
    bottom: 8px;
    width: 44px;
    height: 44px;
  }
  .ear button {
    box-shadow: 0 0 0 calc(2px + var(--v) * 14px) color-mix(in oklch, var(--g1) 45%, transparent);
  }
</style>
