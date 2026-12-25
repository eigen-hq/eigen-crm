<script lang="ts">
  // Somebody wrote through the website. The answer is on its way to this place; whoever is faster
  // calls or writes and says so.
  import { data, here, t, type CardProps } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import NoAsk from "../parts/NoAsk.svelte";
  import Said from "../parts/Said.svelte";

  let { p, input, change, done }: CardProps = $props();
  const it = data(async () => (await api.listEnquiries({ id: Number(input.enquiryId) })).enquiries[0], ["x_enquiry"]);
  const e = $derived(it.value);
  const writing = $derived(!!input.companyId && !!here.me?.model && !here.me.still && Date.now() - Date.parse(p.at) < 3 * 6e4);
</script>

{#if e}
  <Said name={e.name || e.mail || e.phone || ""} at={e.at} text={e.text ?? ""} />
  <div class="acts">
    {#if e.phone}<a class="b" href="tel:{e.phone.replace(/[^+\d]/g, '')}"><Icon name="phone" size={14} />{e.phone}</a>{/if}
    {#if e.mail}<a class="b" href="mailto:{e.mail}"><Icon name="mail" size={14} />{e.mail}</a>{/if}
    {#if !done}<NoAsk id={e.id} from={e.mail} />{/if}
  </div>
  {#if !done && writing}<p class="t2" role="status">{t("Ich schreibe gerade die Antwort. Sie liegt gleich hier.", "I am writing the answer. It will be here in a moment.")}</p>
  {:else if !done && input.companyId}
    <label class="field">
      <span>{t("Was hast du geantwortet?", "What did you answer?")}</span>
      <textarea value={input.said ?? ""} placeholder={t("Ein paar Worte reichen, oder nichts.", "A few words are enough, or none.")} oninput={(x) => change({ said: x.currentTarget.value })}></textarea>
    </label>
  {/if}
{:else if it.fault}<p class="mute">{it.fault.message}</p>
{:else if it.value === undefined}<div class="wait" style:height="96px"></div>{/if}

<style>
  .field textarea {
    min-height: 64px;
  }
</style>
