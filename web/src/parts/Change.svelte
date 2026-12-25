<script lang="ts">
  // A time a customer picked, moved or called off by us. They hear of it by mail at once, so it is
  // said before it happens.
  import { Doing, t, tell, utc } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { tick, type Snippet } from "svelte";
  import { api, type Moment } from "../api";

  let { m, changed, children }: { m: Moment; changed?: () => void; /** What else one does with it, before the two. */ children?: Snippet } = $props();
  let how = $state<"" | "move" | "off">(""), box = $state<HTMLElement>();
  const doing = new Doing();
  const ask = async (x: typeof how) => ((how = x), await tick(), box?.querySelector<HTMLElement>("input, button")?.focus());
  const change = (x: { start?: string; off?: boolean }) =>
    doing.do(async () => {
      await api.changeAppointment({ id: m.id, ...x });
      how = "";
      tell(x.off ? t("Abgesagt. Die Mail dazu ist unterwegs.", "Called off. The mail about it is on its way.") : t("Verschoben. Die neue Einladung ist unterwegs.", "Moved. The new invitation is on its way."));
      changed?.();
    }, true);
</script>

<div class="change" bind:this={box}>
  {#if how === "move"}
    <form class="acts" onsubmit={(e) => (e.preventDefault(), void change({ start: utc(new FormData(e.currentTarget).get("at") as string) }))}>
      <input class="in" type="datetime-local" name="at" required aria-label={t("Neue Zeit", "New time")} />
      <button class="b p" disabled={doing.now}>{t("Verschieben", "Move it")}</button>
      <button type="button" class="b q" onclick={() => ask("")}>{t("Doch nicht", "Rather not")}</button>
    </form>
    <p class="mute small">{t("Die neue Einladung geht gleich per Mail raus.", "The new invitation leaves by mail at once.")}</p>
  {:else if how === "off"}
    <div class="acts">
      <button class="b p" disabled={doing.now} onclick={() => change({ off: true })}>{t("Ja, absagen", "Yes, call it off")}</button>
      <button class="b" onclick={() => ask("")}>{t("Doch nicht", "Rather not")}</button>
    </div>
    <p class="mute small" role="alert">{t("Die Absage geht gleich per Mail raus und lässt sich nicht zurückholen.", "The cancellation leaves by mail at once and cannot be taken back.")}</p>
  {:else}
    <div class="acts">
      {@render children?.()}
      <button class="b" onclick={() => ask("move")}>{t("Verschieben", "Move it")}</button>
      <button class="b" onclick={() => ask("off")}>{t("Absagen", "Call it off")}</button>
    </div>
  {/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
</div>

<style>
  .change {
    display: grid;
    gap: 8px;
  }
  .in {
    width: auto;
  }
</style>
