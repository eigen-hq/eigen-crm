<script lang="ts">
  import { at, t } from "@cell/app";
  import Frame from "@cell/app/Frame.svelte";
  import Start from "@cell/app/Start.svelte";
  import Log from "@cell/app/Log.svelte";
  import Look from "@cell/app/Look.svelte";
</script>

<Start>
  {#snippet children(me)}
    <Frame title="CRM" {me} ideas={[t("Wer wartet auf uns?", "Who is waiting for us?")]} areas={[{ href: "/", label: t("Heute", "Today"), icon: "sun", count: 3 }, { href: "/deals", label: "Pipeline", icon: "sliders" }]}>
      <div class="page"><h1 class="headline">{at.path}</h1><section class="card"><Log /></section><section class="card"><Look /></section></div>
    </Frame>
  {/snippet}
</Start>
