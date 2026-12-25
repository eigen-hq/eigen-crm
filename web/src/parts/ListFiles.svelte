<script lang="ts">
  // The files somebody gave, in the order they are read, each with what it was taken for. An export of
  // another program is more than one file: what is missing is said, and can be given now.
  import { list, num, say, t } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import type { Preview } from "../api";
  import { abouts } from "../lists";
  let { p, busy, open, add }: { p: Preview; busy: boolean; /** Shows how the columns of a file were read. */ open: (n: number) => void; add: (files: File[]) => void } = $props();
  const missing = $derived(p.from ? (Object.keys(abouts) as (keyof typeof abouts)[]).filter((a) => !p.files.some((f) => f.about === a)).map((a) => say(abouts[a].more)) : []);
</script>

<section class="card">
  <h2 class="ct"><Icon name="files" />{p.files.length > 1 ? t(`${num(p.files.length)} Dateien, zusammen gelesen`, `${num(p.files.length)} files, read as one`) : t(`Eine Datei aus ${p.from}`, `One file from ${p.from}`)}</h2>
  <div class="rows">
    {#each p.files as f, i (i)}
      {#if f.about}
        <button class="row" disabled={busy} onclick={() => open(i)}>
          <Icon name={abouts[f.about].icon} size={18} />
          <span class="mid"><b>{say(abouts[f.about].name)}</b><small class="cut">{f.name}{f.sheet && (f.sheets?.length ?? 0) > 1 ? `, ${f.sheet}` : ""}</small></span>
          <span class="n">{num(f.rows)}</span>
        </button>
      {:else}
        <div class="row off"><Icon name="info" size={18} /><span class="mid"><b class="cut">{f.name}</b><small>{f.fault}</small></span></div>
      {/if}
    {/each}
  </div>
  {#if missing.length}<p class="t2 small miss">{t(`Aus ${p.from} fehlen noch: ${list(missing)}. Gibst du sie dazu, ist die ganze Geschichte da.`, `From ${p.from} these are still missing: ${list(missing)}. Add them, and the whole history is here.`)}</p>{/if}
  <label class="b add" class:off={busy}><Icon name="plus" size={14} />{t("Datei dazugeben", "Add a file")}<input class="vh" type="file" multiple disabled={busy} accept=".xlsx,.xls,.ods,.csv,.tsv,.txt,.vcf" onchange={(e) => (add([...(e.currentTarget.files ?? [])]), (e.currentTarget.value = ""))} /></label>
</section>

<style>
  .row :global(svg) {
    flex: none;
    color: var(--t2);
  }
  b {
    display: block;
    font-weight: 500;
  }
  small {
    display: block;
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .n {
    color: var(--t2);
    font-variant-numeric: tabular-nums;
  }
  .miss {
    margin-top: 12px;
    line-height: 1.5;
    text-wrap: pretty;
  }
  .add {
    position: relative;
    margin-top: 14px;
    cursor: pointer;
  }
  .add.off {
    opacity: 0.5;
  }
  .add:has(:focus-visible) {
    outline: 2px solid var(--focus);
    outline-offset: 2px;
  }
</style>
