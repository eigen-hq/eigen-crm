<script lang="ts">
  // What was understood of what one just told: a moment later, each piece one tap from being put right. It
  // stands where nothing is pressed: at a desk in the free part of the side bar, on a phone it is one line
  // among the messages. It goes by itself; the same stands with the entry for good.
  import { data, t, talk, tell } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { MediaQuery } from "svelte/reactivity";
  import { api, some } from "../api";
  import { calls } from "../calls.svelte";
  import MomentSheet from "./MomentSheet.svelte";
  import Understood from "./Understood.svelte";

  const KEY = "crm.heard", stay = 25_000;
  const all = data(() => api.getUnderstood(), ["x_taken", "fact", "promise", "moment", "deal", "person"]);
  let seen = $state(sessionStorage.getItem(KEY) ?? ""), moment = $state(0), held = $state(false);
  const v = $derived(all.value), id = $derived(String(v?.momentId ?? ""));
  const past = (id: string) => sessionStorage.setItem(KEY, (seen = id));
  const over = () => past(id);
  const show = $derived(!!v?.understood.length && id !== seen && !calls.now && !talk.open && !moment);
  const phone = new MediaQuery("(max-width: 45em)");
  let said = "";
  $effect(() => {
    if (!show || !phone.current || said === id) return;
    const n = v!.understood.length, m = v!.momentId!, now = (said = id);
    setTimeout(() => past(now), 8000); // as long as the line stands: a page that is loaded anew says it again until then
    tell(t(`Verstanden: ${some(n, "Punkt", "Punkte")}.`, `Understood: ${some(n, "point", "points")}.`), { about: v!.company, button: { label: t("Ansehen", "See it"), press: () => (moment = m) } });
  });
  $effect(() => {
    if (!show || held) return;
    const i = setTimeout(over, stay);
    return () => clearTimeout(i);
  });
</script>

{#if show && v && !phone.current}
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
    bottom: 96px; /* above the settings */
    left: 12px;
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
    width: calc(var(--nav-w) - 24px);
    max-height: calc(100dvh - 96px - 268px); /* below the areas */
    overflow-y: auto;
    padding: 12px 12px 14px 14px;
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
</style>
