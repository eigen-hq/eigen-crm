<script lang="ts">
  // Who got a paper of ours and has not seen its latest version. One press, and the mail that brings it is written.
  import { data, Doing, go, sinceDay, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Sheet from "@cell/app/Sheet.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some, type Paper } from "../api";

  let { paper, onclose }: { paper: Paper; onclose: () => void } = $props();
  // svelte-ignore state_referenced_locally
  const { id } = paper; // the sheet is about this one until it is gone
  let which = $state<"old" | "current">("old");
  $effect.pre(() => void (which = paper.old ? "old" : "current"));
  const got = data(() => api.whoHasPaper({ id, which: "any" }), ["moment", "edition", "proposal"]);
  const rows = $derived((got.value?.companies ?? []).filter((c) => c.old === (which === "old")));
  const same = $derived(rows.length > 1 && rows.every((c) => c.file === rows[0]?.file) ? rows[0]?.file : ""); // said once, not in every row
  const doing = new Doing();
  let asked = $state.raw<number[]>([]);
  // Who may be written to and has nothing on its way: with some of them one message for all is the way.
  const open = $derived(rows.filter((c) => c.old && !c.waits && !asked.includes(c.companyId) && !(c.people?.length && c.people.every((p) => p.objected))));
  const all = () =>
    doing.do(async () => {
      const m = await api.prepareToMany({ say: t(`Unsere neue Fassung ist da: ${paper.name}. Sie gilt ab jetzt und hängt an.`, `We have a new version of our ${paper.name}. It applies from now on and is attached.`), companyIds: open.map((c) => c.companyId), fileIds: [paper.fileId] });
      onclose();
      await go(`/many/${m.id}`);
    }, true);
  const send = (c: { companyId: number; company: string }) =>
    doing.do(async () => {
      await api.prepareNext({ companyId: c.companyId, what: t(`Schick ihnen die neue Fassung: ${paper.name}. Sie haben noch eine ältere.`, `Send them the new version: ${paper.name}. They still have an older one.`) });
      asked = [...asked, c.companyId];
      tell(t(`Die Mail an ${c.company} liegt gleich auf Heute.`, `The email to ${c.company} will be on Today in a moment.`));
    }, true);
</script>

<Sheet wide title={paper.name} {onclose}>
  {#if got.fault && !got.value}<Fault fault={got.fault} again={got.again} />
  {:else if !got.value}<div class="wait" style:height="240px"></div>
  {:else}
    {#if paper.old && paper.got}
      <div class="seg" role="radiogroup" aria-label={t("Welche Fassung", "Which version")}>
        <button role="radio" aria-checked={which === "old"} onclick={() => (which = "old")}>{t(`${paper.old} mit einer älteren`, `${paper.old} with an older one`)}</button>
        <button role="radio" aria-checked={which === "current"} onclick={() => (which = "current")}>{t(`${paper.got} mit der jetzigen`, `${paper.got} with this one`)}</button>
      </div>
    {:else if rows.length}<p class="t2">{which === "old" ? t(`${some(rows.length, "Firma hat", "Firmen haben")} noch eine ältere Fassung.`, `${some(rows.length, "company still has", "companies still have")} an older version.`) : t(`${some(rows.length, "Firma hat", "Firmen haben")} diese Fassung.`, `${some(rows.length, "company has", "companies have")} this version.`)}</p>{/if}
    {#if same}<p class="t2">{t(`Sie haben ${same}.`, `They have ${same}.`)}</p>{/if}
    {#if which === "old" && open.length > 1}
      <div class="acts"><button class="b p" disabled={doing.now} onclick={all}>{doing.now ? t("Ich schreibe sie …", "Writing it …") : t(`Allen ${open.length} die neue schicken`, `Send the new one to all ${open.length}`)}</button><span class="mute small">{t("Jeder bekommt eine eigene Mail. Du liest sie vorher.", "Each gets an email of their own, and you read it first.")}</span></div>
    {/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    <ul class="rows">
      {#each rows as c (c.companyId)}
        <li class="row">
          <Avatar name={c.company} company size={32} web={c.web} />
          <span class="mid"><a href="/companies/{c.companyId}?m={c.momentId}">{c.company}</a><small>{same ? sinceDay(c.at).replace(/^./, (x) => x.toUpperCase()) : `${c.file}, ${sinceDay(c.at)}`}{#if c.people?.length && c.people.every((p) => p.objected)}{t(", möchte keine Angebote", ", wants no offers")}{/if}</small></span>
          {#if c.old && (c.waits || asked.includes(c.companyId))}<span class="tag"><Icon name="check" size={12} />{c.waits ? t("Liegt auf Heute", "Is on Today") : t("Kommt auf Heute", "Coming to Today")}</span>
          {:else if c.old && !c.people?.every((p) => p.objected && c.people!.length)}<button class="b" disabled={doing.now} aria-label={t(`Neue schicken an ${c.company}`, `Send the new one to ${c.company}`)} onclick={() => send(c)}>{t("Neue schicken", "Send the new one")}</button>{/if}
        </li>
      {:else}<li><Empty mood="happy" title={which === "old" ? t("Niemand hat noch eine alte.", "Nobody has an old one any more.") : t("Diese Fassung ging noch an niemanden.", "This version has not gone to anyone yet.")} /></li>{/each}
    </ul>
  {/if}
</Sheet>

<style>
  .seg {
    margin-bottom: 14px;
  }
  .t2 {
    margin-bottom: 8px;
  }
  .acts {
    gap: 8px 14px;
    margin-bottom: 14px;
  }
  ul {
    padding: 0;
    list-style: none;
  }
  .mid {
    display: grid;
  }
  a:hover {
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
    overflow-wrap: anywhere;
  }
  .row > :global(:last-child) {
    flex: none;
  }
</style>
