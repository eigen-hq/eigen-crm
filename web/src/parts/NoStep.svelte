<script lang="ts">
  // No step lies there, and why: one is on its way, what we promised comes first, somebody is missing to
  // write to, it rests. "Nothing to do" stands here only where that is so.
  import { day, Doing, onDay, say as word, t, tell, time } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, dayOnly, open, type Whole } from "../api";
  import Mind from "./Mind.svelte";

  let { v, says, fill, moment }: { v: Whole; /** Something stands above that is to be known first. */ says: boolean; /** Opens where one adds what is missing. */ fill: () => void; moment: (id: number) => void } = $props();
  const doing = new Doing();
  const s = $derived(v.still);
  const deal = $derived(v.deals.find(open));
  const rests = $derived(deal?.restUntil ?? "");
  const owed = $derived(v.promises.filter((p) => p.state === "open" && p.ours).sort((a, b) => (a.due || "9").localeCompare(b.due || "9"))[0]);
  const meet = $derived(v.ahead[0]);
  const cap = (x: string) => x.replace(/^./, (c) => c.toUpperCase());
  const missing = $derived.by(() => {
    const names: Record<string, { de: string; en: string }> = { mail: { de: "Mailadresse", en: "email address" }, phone: { de: "Telefonnummer", en: "phone number" }, address: { de: "Anschrift", en: "postal address" } };
    return new Intl.ListFormat(t("de-DE", "en-GB"), { type: "disjunction" }).format((s?.lacks ?? []).map((x) => word(names[x]!)));
  });
  const next = (what = "") => doing.do(async () => (await api.prepareNext({ companyId: v.company.id, what: what || undefined }), tell(t("Ich bereite etwas vor. Es liegt gleich hier.", "I am preparing something. It will be here in a moment."))));
</script>

<section class="card none">
  <div class="say"><Mind company={v.company.id} /></div>
  {#if s?.making}
    <p class="t2" role="status">{t("Ich bereite gerade den nächsten Schritt vor. Er liegt gleich hier.", "I am preparing the next step. It will be here in a moment.")}</p>
  {:else}
    <div class="tx">
      {#if owed}<p><b>{owed.due ? t(`${cap(owed.due < new Date().toISOString().slice(0, 10) ? "war fällig " + day(owed.due) : "bis " + day(owed.due))}: ${owed.text}`, `${cap(owed.due < new Date().toISOString().slice(0, 10) ? "was due " + day(owed.due) : "by " + day(owed.due))}: ${owed.text}`) : t(`Versprochen: ${owed.text}`, `Promised: ${owed.text}`)}</b></p>{/if}
      <p class="t2">
        {#if missing}{t(`Um den nächsten Schritt vorzubereiten, fehlt mir von dort eine ${missing}.`, `To prepare the next step, I need a ${missing} from there.`)}
        {:else if owed}{t("Rechtzeitig davor lege ich dir alles dafür hierher.", "I put everything for it here in good time.")}
        {:else if meet}{t(`Als Nächstes seht ihr euch ${onDay(meet.at)}${dayOnly(meet) ? "" : ` um ${time(meet.at)}`}. Am Tag davor bereite ich dich darauf vor.`, `Next you meet ${onDay(meet.at)}${dayOnly(meet) ? "" : ` at ${time(meet.at)}`}. I prepare you for it the day before.`)}
        {:else if rests}{t(`Ruht bis ${day(rests)}. Ich melde mich dann von selbst.`, `Paused until ${day(rests)}. I will come back to it by myself.`)}
        {:else if s?.why}{s.why}
        {:else if s?.again}{t(`Ich sehe ${onDay(s.again)} wieder nach und bereite dann etwas vor.`, `I look again ${onDay(s.again)} and prepare something then.`)}
        {:else if v.rhythm.quiet}{t("Es ist länger still als sonst. Soll ich etwas vorbereiten?", "It has been quiet for longer than usual. Shall I prepare something?")}
        {:else if says}{t("Sonst ist gerade nichts zu tun. Sobald sich etwas bewegt, bereite ich den nächsten Schritt vor.", "Nothing else to do right now. As soon as something moves, I prepare the next step.")}
        {:else}{t("Gerade ist nichts zu tun. Sobald sich etwas bewegt, bereite ich den nächsten Schritt vor.", "Nothing to do right now. As soon as something moves, I prepare the next step.")}{/if}
      </p>
    </div>
    {#if missing}<button class="b p" onclick={fill}>{t("Eintragen", "Add it")}</button>
    {:else if meet && !owed}<button class="b" onclick={() => moment(meet.id)}><Icon name="calendar" size={14} />{t("Den Termin ansehen", "See the meeting")}</button>
    {:else}<button class="b" disabled={doing.now} onclick={() => next(owed ? owed.text : "")}><Icon name="ai" size={14} />{owed ? t("Jetzt schon vorbereiten", "Prepare it now") : v.rhythm.quiet ? t("Ja, vorbereiten", "Yes, prepare it") : t("Trotzdem etwas vorbereiten", "Prepare something anyway")}</button>{/if}
  {/if}
</section>

<style>
  .none {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
  }
  .say {
    flex: 1 0 100%;
  }
  .say:empty {
    display: none;
  }
  .tx {
    display: grid;
    flex: 1 1 260px;
    gap: 2px;
    max-width: 52ch;
  }
  b {
    font-weight: 600;
    overflow-wrap: anywhere;
  }
</style>
