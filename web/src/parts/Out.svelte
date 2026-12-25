<script lang="ts">
  // What was thrown out as advertising. One mistake there is worth a customer, so it can be looked at
  // and let in with one press.
  import { data, Doing, t, tell, when } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import { api } from "../api";
  let { onclose }: { onclose: () => void } = $props();
  const all = data(() => api.listEnquiries({ out: true }), ["x_enquiry"]);
  const doing = new Doing();
  const why: Record<string, string> = {
    trap: t("Ein Programm hat es ausgefüllt.", "A program filled it in."),
    fast: t("In unter zwei Sekunden ausgefüllt, das schafft kein Mensch.", "Filled in within two seconds, which no person can do."),
    links: t("Voller Links.", "Full of links."),
    again: t("Derselbe Text kam schon mehrmals.", "The same text came several times before."),
    crowd: t("Kam mit sehr vielen anderen in derselben Stunde.", "Came with a great many others in the same hour."),
    ad: t("Klingt nach Werbung.", "Sounds like advertising."),
    you: t("Ihr habt es aussortiert.", "You filtered it out."),
  };
  const keep = (id: number) => doing.do(async () => (await api.sortEnquiry({ id, ad: false }), tell(t("Ist jetzt bei euren Kunden. Die Antwort bereite ich gleich vor.", "It is with your customers now. I will prepare the answer."), { undo: true })), true);
</script>

<Sheet wide title={t("Aussortiert", "Filtered out")} {onclose}>
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} small />
  {:else if !all.value}<div class="wait" style:height="160px"></div>
  {:else}
    <p class="t2 top">{t("Das hielt ich für Werbung. Nach 30 Tagen ist es weg.", "I took these for advertising. They are deleted after 30 days.")}</p>
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    <ul>
      {#each all.value.enquiries as e (e.id)}
        <li>
          <p><b>{e.name || e.mail || e.phone}</b> <small>{when(e.at)}{#if e.name && (e.mail || e.phone)}, {e.mail || e.phone}{/if}</small></p>
          <p class="tx">{e.text}</p>
          <div class="acts"><span class="mute small">{why[e.why ?? ""] ?? e.why}</span><button class="b" disabled={doing.now} onclick={() => keep(e.id)}>{t("Das ist eine echte Anfrage", "This is a real enquiry")}</button></div>
        </li>
      {:else}<li class="mute">{t("Hier liegt nichts mehr.", "Nothing is left here.")}</li>{/each}
    </ul>
  {/if}
</Sheet>

<style>
  .top {
    margin-bottom: var(--s4);
  }
  ul {
    display: grid;
    gap: var(--s3);
  }
  li {
    display: grid;
    gap: 8px;
    padding: 14px 16px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .tx {
    line-height: 1.5;
    white-space: pre-line;
    overflow-wrap: anywhere;
    user-select: text;
  }
  .acts {
    justify-content: space-between;
  }
</style>
