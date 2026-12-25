<script lang="ts">
  // What has been silent for months, to put aside in one go. Whoever writes again is back by itself.
  import { Doing, num, t, tell, type CardProps } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api, type Deal } from "../api";
  import Silent from "../cards/Silent.svelte";
  let { deals, onclose }: { deals: Deal[]; onclose: () => void } = $props();
  // svelte-ignore state_referenced_locally
  const all = deals.map((d) => d.id);
  let ids = $state.raw(all);
  const doing = new Doing();
  const yes = () =>
    doing.do(async () => {
      await api.closeDeals({ ids });
      onclose();
      tell(t(`${num(ids.length)} abgelegt. Wer sich wieder meldet, ist sofort wieder da.`, `${num(ids.length)} put aside. Whoever writes again is back at once.`), { undo: true });
    }, true);
</script>

<Sheet title={t("Seit Monaten still", "Silent for months")} {onclose}>
  <Silent p={{ input: { ids: all } } as unknown as CardProps["p"]} input={{ ids }} change={(x) => (ids = x.ids)} done={false} />
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
  {#snippet foot()}<button class="b p l" disabled={doing.now || !ids.length} onclick={yes}>{t(`${num(ids.length)} ablegen`, `Put ${num(ids.length)} aside`)}</button><button class="b l" onclick={onclose}>{t("Abbrechen", "Cancel")}</button>{/snippet}
</Sheet>
