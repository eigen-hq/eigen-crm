<script lang="ts">
  // What came through the website and is advertising after all: out, with the entry it had made.
  import { Doing, t, tell } from "@cell/app";
  import { api } from "../api";
  let { id, out }: { id: number; out?: () => void } = $props();
  const doing = new Doing();
  const press = () => doing.do(async () => (await api.sortEnquiry({ id, ad: true }), tell(t("Raus damit. In den Einstellungen findest du es noch 30 Tage.", "Out it goes. The settings keep it for another 30 days."), { undo: true }), out?.()));
</script>

<button class="b q" disabled={doing.now} onclick={press}>{t("Das ist Werbung", "This is advertising")}</button>
