<script lang="ts">
  // Another time for a meeting, or none. Whoever picked theirs through our link hears of it by mail at
  // once, so that is said before. For everybody else the mail is written and waits for a yes.
  import { Doing, local, t, tell, utc } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { tick, type Snippet } from "svelte";
  import { api, dayOnly, type Moment } from "../api";

  let { m, changed, children }: { m: Moment; changed?: () => void; /** What else one does with it, before the two. */ children?: Snippet } = $props();
  let how = $state<"" | "move" | "off">(""), known = $state(false), box = $state<HTMLElement>();
  const doing = new Doing();
  const ask = async (x: typeof how) => ((how = x), await tick(), box?.querySelector<HTMLElement>("input, button")?.focus());
  const change = (x: { start?: string; off?: boolean }) =>
    doing.do(async () => {
      const r = await api.changeAppointment({ id: m.id, ...x, ...(known && { known }) });
      how = "";
      if (m.booked) tell(x.off ? t("Abgesagt. Die Mail dazu ist unterwegs.", "Cancelled. The email about it is on its way.") : t("Verschoben. Die neue Einladung ist unterwegs.", "Moved. The new invitation is on its way."));
      else tell(`${x.off ? t("Abgesagt.", "Called off.") : t("Verschoben.", "Moved.")} ${r?.note ?? ""}`.trim(), { undo: true });
      changed?.();
    }, true);
</script>

{#snippet hint()}
  {#if m.booked}<p class="mute small" role="alert">{how === "off" ? t("Die Absage geht gleich per Mail raus und lässt sich nicht zurückholen.", "The cancellation goes out by email right away and cannot be undone.") : t("Die neue Einladung geht gleich per Mail raus.", "The new invitation goes out by email right away.")}</p>
  {:else}
    <label class="known"><button type="button" class="sw" role="switch" aria-checked={known} aria-label={t("Sie wissen es schon", "They know already")} onclick={() => (known = !known)}></button><span>{t("Sie wissen es schon", "They know already")}</span></label>
    {#if !known}<p class="mute small">{t("Was sie davon erfahren, schreibe ich gleich. Raus geht es erst mit deinem Ja.", "I write what they need to know. It leaves only with your yes.")}</p>{/if}
  {/if}
{/snippet}

<div class="change" bind:this={box}>
  {#if how === "move"}
    <form class="acts" onsubmit={(e) => (e.preventDefault(), void change({ start: utc(new FormData(e.currentTarget).get("at") as string) }))}>
      <input class="in" style:width="230px" type="datetime-local" name="at" required value={dayOnly(m) ? `${m.at.slice(0, 10)}T09:00` : local(m.at)} aria-label={t("Neue Zeit", "New time")} />
      <button class="b p" disabled={doing.now}>{t("Verschieben", "Move it")}</button>
      <button type="button" class="b q" onclick={() => ask("")}>{t("Abbrechen", "Cancel")}</button>
    </form>
    {@render hint()}
  {:else if how === "off"}
    <div class="acts">
      <button class="b p" disabled={doing.now} onclick={() => change({ off: true })}>{t("Ja, Termin absagen", "Yes, cancel the meeting")}</button>
      <button class="b" onclick={() => ask("")}>{t("Nein, der Termin bleibt", "No, the meeting stays")}</button>
    </div>
    {@render hint()}
  {:else}
    <div class="acts">
      {@render children?.()}
      <button class="b" onclick={() => ask("move")}>{t("Verschieben", "Move it")}</button>
      <button class="b" onclick={() => ask("off")}>{t("Absagen", "Cancel it")}</button>
    </div>
  {/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
</div>

<style>
  .change {
    display: grid;
    gap: 8px;
  }
  .known {
    display: flex;
    align-items: center;
    gap: 10px;
    min-height: 32px;
  }
</style>
