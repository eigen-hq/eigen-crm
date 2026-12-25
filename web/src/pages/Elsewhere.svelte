<script lang="ts">
  // Where a link into another app ends in the example: only the CRM runs
  // there, so this says what would open and leads back.
  import { at, go, here, t } from "@cell/app";
  if (!here.me?.demo) void go("/", true);
  const [, , app, , kind] = $derived(at.path.split("/"));
  const name = $derived(app === "service" ? t("Eigen Kundenservice", "Eigen Customer Service") : "Eigen ERP");
  const what = $derived(kind === "request" ? t("die Anfrage, mit allem, was dazu geschrieben wurde", "the request, with everything written about it") : kind === "partner" ? t("alle Rechnungen und Angebote dieses Kunden", "all invoices and offers of this customer") : t("genau dieses Dokument. Dort prüfst du es und schickst es ab", "this document. You check it and send it there"));
</script>

<div class="page">
  <header class="head">
    <h1 class="headline">{t(`Hier geht es weiter in ${name}.`, `This continues in ${name}.`)}</h1>
    <p class="lead">{t(`Bei euch öffnet sich ${what}. In diesem Beispiel läuft nur das CRM.`, `In your own cell this opens ${what}. Only the CRM runs in this example.`)}</p>
  </header>
  <div class="acts"><a class="b p l" href="/">{t("Zurück zu Heute", "Back to Today")}</a></div>
</div>
