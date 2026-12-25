<script lang="ts">
  // How the columns of a list were read. Nobody has to look here; whoever sees
  // something in the wrong place puts it right with one choice.
  import { say, t } from "@cell/app";
  import Sheet from "@cell/app/Sheet.svelte";
  import type { Preview } from "../api";
  import { kinds, rest, word } from "../columns";
  import { abouts } from "../lists";
  type File = Preview["files"][number];
  type Column = File["columns"][number];
  let { files, nth, busy, pick, set, sheet, onclose }: { files: File[]; /** Which of them is shown. */ nth: number; busy: boolean; pick: (n: number) => void; set: (file: number | undefined, n: number, is: Column["is"]) => void; sheet: (file: number | undefined, name: string) => void; onclose: () => void } = $props();
  const f = $derived(files[nth] ?? files[0]!);
  const used = $derived(f.columns.filter((c) => c.is !== "nothing" && c.is !== "private")), off = $derived(f.columns.filter((c) => c.is === "nothing" || c.is === "private"));
</script>

{#snippet one(c: Column)}
  <label class="field">
    <span><b>{c.name}</b></span>
    <select disabled={busy} value={c.is} onchange={(e) => set(f.fileId, c.n, e.currentTarget.value as typeof c.is)}>
      {#if c.is === "private"}<option value="private">{say(word("private"))}</option>{/if}
      {#each rest as [is, w] (is)}<option value={is}>{say(w)}</option>{/each}
      {#each kinds as k (k.name.en)}<optgroup label={say(k.name)}>{#each k.of as [is, w] (is)}<option value={is}>{say(w)}</option>{/each}</optgroup>{/each}
    </select>
    <small class="cut">{c.examples.join(" | ")}</small>
  </label>
{/snippet}

<Sheet title={t("So habe ich die Spalten gelesen", "How I read the columns")} {onclose}>
  <div class="stack s">
    {#if files.length > 1}
      <label class="field">
        <span>{t("Datei", "File")}</span>
        <select value={nth} onchange={(e) => pick(Number(e.currentTarget.value))}>{#each files as x, i (i)}{#if x.about}<option value={i}>{say(abouts[x.about].name)}, {x.name}</option>{/if}{/each}</select>
      </label>
    {/if}
    {#if (f.sheets?.length ?? 0) > 1}
      <label class="field">
        <span>{t("Blatt", "Sheet")}</span>
        <select disabled={busy} value={f.sheet} onchange={(e) => sheet(f.fileId, e.currentTarget.value)}>{#each f.sheets! as s (s)}<option>{s}</option>{/each}</select>
      </label>
    {/if}
    {#each used as c (c.n)}{@render one(c)}{/each}
    {#if off.length}
      <details>
        <summary>{t(`${off.length} lasse ich weg`, `${off.length} I leave out`)}</summary>
        <div class="stack s">{#each off as c (c.n)}{@render one(c)}{/each}</div>
      </details>
    {/if}
  </div>
  {#snippet foot()}<button class="b p l" onclick={onclose}>{t("Fertig", "Done")}</button>{/snippet}
</Sheet>

<style>
  .s {
    gap: 18px;
  }
  b {
    color: var(--ink);
    font-weight: 600;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  summary {
    padding: 8px 0;
    color: var(--t2);
    cursor: pointer;
  }
  details .s {
    padding-top: 12px;
  }
</style>
