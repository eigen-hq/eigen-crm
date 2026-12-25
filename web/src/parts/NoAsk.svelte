<script lang="ts">
  // What came through the website and is advertising after all, or only one's own try: out, with the entry it had made.
  import { Doing, here, t, tell } from "@cell/app";
  import { api } from "../api";
  let { id, from, out }: { id: number; /** The address it came from. */ from?: string; out?: () => void } = $props();
  const doing = new Doing();
  const own = $derived(!!from && from.toLowerCase() === here.me?.person.email.toLowerCase());
  const press = () => doing.do(async () => (await api.sortEnquiry({ id, ad: true }), tell(own ? t("Deine Probe ist weg.", "Your test is gone.") : t("Raus damit. In den Einstellungen findest du es noch 30 Tage.", "Out it goes. You can still find it in the settings for 30 days."), { undo: true }), out?.()));
</script>

<button class="b q" disabled={doing.now} onclick={press}>{own ? t("War nur eine Probe", "That was only a test") : t("Das ist Werbung", "This is advertising")}</button>
