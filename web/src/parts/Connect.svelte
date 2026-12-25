<script lang="ts">
  // Somebody said yes to a mail and has no mailbox yet: it is connected right
  // here, and the mail leaves after it.
  import { t } from "@cell/app";
  import Sheet from "@cell/app/Sheet.svelte";
  import { mine } from "../mine.svelte";
  import Mailboxes from "./Mailboxes.svelte";
  $effect(() => {
    if (!mine.wants || !mine.boxes.length) return;
    const go = mine.wants;
    mine.wants = undefined;
    go();
  });
</script>

{#if mine.wants}
  <Sheet title={t("Von welcher Adresse geht die Mail raus?", "Which address does the email leave from?")} onclose={() => (mine.wants = undefined)}>
    <div class="c">
      <p class="t2">{t("Verbinde dein Postfach, dann schicke ich sie gleich los. Wer dir schreibt und auf dich wartet, sehe ich ab da auch.", "Connect your mailbox, and I send it right away. From then on I also see who writes to you and waits for you.")}</p>
      <Mailboxes first />
    </div>
  </Sheet>
{/if}

<style>
  .c {
    display: grid;
    gap: 20px;
  }
</style>
