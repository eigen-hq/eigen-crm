<script lang="ts">
  // What was understood of what one just told: a moment later, above the line, each piece one tap from
  // being put right. It goes by itself; the same stands with the entry for good.
  import { data, t, talk } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import { calls } from "../calls.svelte";
  import MomentSheet from "./MomentSheet.svelte";
  import Understood from "./Understood.svelte";

  const KEY = "crm.heard", stay = 25_000;
  const all = data(() => api.getUnderstood(), ["x_taken", "fact", "promise", "moment", "deal", "person"]);
  let seen = $state(sessionStorage.getItem(KEY) ?? ""), moment = $state(0), held = $state(false);
  const v = $derived(all.value), id = $derived(String(v?.momentId ?? ""));
  const over = () => sessionStorage.setItem(KEY, (seen = id));
  const show = $derived(!!v?.understood.length && id !== seen && !calls.now && !talk.open && !moment);
  $effect(() => {
    if (!show || held) return;
    const i = setTimeout(over, stay);
    return () => clearTimeout(i);
  });
</script>

{#if show && v}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <section class="ask" aria-label={t("Was ich verstanden habe", "What I understood")} aria-live="polite" onpointerenter={() => (held = true)} onpointerleave={(e) => (held = e.currentTarget.contains(document.activeElement))} onfocusin={() => (held = true)} onfocusout={(e) => (held = e.currentTarget.contains(e.relatedTarget as Node))}>
    <p><button class="co" onclick={() => (moment = v.momentId!)}>{t(`Verstanden zu ${v.company}`, `Understood about ${v.company}`)}</button><button class="b q round sm" aria-label={t("Schließen", "Close")} onclick={over}><Icon name="x" size={12} /></button></p>
    <Understood list={v.understood} few={5} />
  </section>
{/if}
{#if moment}<MomentSheet id={moment} onclose={() => (over(), (moment = 0))} />{/if}

<style>
  .ask {
    position: fixed;
    z-index: 46;
    bottom: 92px;
    left: calc(var(--nav-w) + (100vw - var(--nav-w)) / 2);
    translate: -50% 0;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
    width: min(460px, calc(100vw - 24px));
    max-height: 60dvh;
    overflow-y: auto;
    padding: 12px 14px 14px 18px;
    border-radius: var(--r-lg);
    background: var(--surface);
    box-shadow: var(--shadow-lg), inset 0 0 0 1px var(--edge);
    animation: popin 0.3s var(--ease) both;
  }
  p {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
  }
  .co {
    min-width: 0;
    padding: 0;
    border: 0;
    background: none;
    font-weight: 500;
    text-align: left;
  }
  .co:hover {
    text-decoration: underline;
    text-decoration-color: var(--hl3);
    text-underline-offset: 3px;
  }
  .sm {
    flex: none;
    width: 28px;
    height: 28px;
  }
  @media (max-width: 720px) {
    .ask {
      left: 50%;
      bottom: calc(84px + env(safe-area-inset-bottom));
    }
  }
</style>
