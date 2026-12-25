<script lang="ts">
  // What came back to a message to many: the answers, those who want something first, then dead addresses.
  import { ago, num, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import type { ManyWhole } from "../api";
  import MomentSheet from "./MomentSheet.svelte";
  let { v, most = 50 }: { v: ManyWhole; most?: number } = $props();
  let moment = $state(0), all = $state(false);
  const back = $derived(v.to.filter((g) => g.answer && !g.off).sort((a, b) => Number(b.answer!.wants) - Number(a.answer!.wants) || b.answer!.at.localeCompare(a.answer!.at)));
  const dead = $derived(v.to.filter((g) => g.dead)), off = $derived(v.to.filter((g) => g.off)), unsure = $derived(v.to.filter((g) => g.state === "unsure"));
</script>

{#if back.length}
  <div class="rows">
    {#each all ? back : back.slice(0, most) as g (g.companyId)}
      <div class="line">
        <button class="row" onclick={() => (moment = g.answer!.momentId)}><Avatar name={g.company} company size={36} web={g.web} /><span class="mid"><b class="cut">{g.company}</b><small>{g.answer!.gist}</small></span><small class="r">{ago(g.answer!.at)}</small></button>
        {#if g.answer!.card}<a class="b" href="/proposals/{g.answer!.card}">{t("Liegt bereit", "It is ready")}</a>{:else if g.answer!.wants}<span class="tag">{t("Ist geregelt", "Taken care of")}</span>{/if}
      </div>
    {/each}
  </div>
  {#if back.length > most && !all}<button class="b more" onclick={() => (all = true)}>{t(`Alle ${back.length} Antworten`, `All ${back.length} answers`)}</button>{/if}
{/if}
{#if dead.length}
  <p class="t2">{dead.length === 1 ? t("Eine Adresse gibt es nicht mehr:", "One address does not exist:") : t(`${num(dead.length)} Adressen gibt es nicht mehr:`, `${num(dead.length)} addresses do not exist:`)} {#each dead as g, i (g.companyId)}{i ? ", " : ""}<a class="lk" href="/companies/{g.companyId}">{g.name || g.mail}</a> {t("bei", "at")} {g.company}{/each}.</p>
{/if}
{#if off.length}<p class="t2">{t("Möchten von jetzt an keine Werbung mehr:", "Do not want any more advertising:")} {#each off as g, i (g.companyId)}{i ? ", " : ""}<a class="lk" href="/companies/{g.companyId}">{g.name || g.company}</a>{/each}.</p>{/if}
{#if unsure.length}<p class="t2">{t("Beim Senden riss die Verbindung ab. Ob sie ankam, weiß niemand, deshalb ging sie nicht noch einmal hinaus:", "The connection dropped while it was going out. Nobody knows whether it arrived, so it was not sent again:")} {#each unsure as g, i (g.companyId)}{i ? ", " : ""}<a class="lk" href="/companies/{g.companyId}">{g.company}</a>{/each}.</p>{/if}
{#if moment}<MomentSheet id={moment} onclose={() => (moment = 0)} />{/if}

<style>
  .rows {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
  }
  .line {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
    padding-right: 12px;
  }
  .row {
    flex: 1;
    min-width: 0;
  }
  .mid {
    display: grid;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
    line-height: 1.45;
  }
  .r {
    flex: none;
  }
  .more {
    justify-self: start;
  }
  p {
    line-height: 1.5;
  }
  @media (max-width: 720px) {
    .r {
      display: none;
    }
  }
</style>
