<script lang="ts">
  // A link to something said, or to a person: it opens where that belongs.
  import { at, go, t } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { data } from "@cell/app";
  import { api } from "../api";
  const to = data(async () => {
    const [, what, id] = at.path.split("/");
    if (what === "moments") return `/companies/${(await api.getMoment({ id: Number(id) })).companyId}?m=${id}`;
    return `/companies/${(await api.getPerson({ id: Number(id) })).company.id}?p=${id}`;
  });
  $effect(() => {
    if (to.value) void go(to.value, true);
  });
</script>

{#if to.fault}<div class="page"><Fault fault={to.fault}><a class="b" href="/">{t("Zu Heute", "To Today")}</a></Fault></div>{/if}
