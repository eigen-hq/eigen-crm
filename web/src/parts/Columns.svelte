<script lang="ts">
  // How the columns of a list were read. Nobody has to look here; whoever sees
  // something in the wrong place puts it right with one choice.
  import { say, t } from "@cell/app";
  import Sheet from "@cell/app/Sheet.svelte";
  import type { Preview } from "../api";
  import { kinds, rest, word } from "../columns";
  let { p, busy, set, sheet, onclose }: { p: Preview; busy: boolean; set: (n: number, is: Preview["columns"][number]["is"]) => void; sheet: (name: string) => void; onclose: () => void } = $props();
  const used = $derived(p.columns.filter((c) => c.is !== "nothing" && c.is !== "private")), off = $derived(p.columns.filter((c) => c.is === "nothing" || c.is === "private"));
</script>

{#snippet one(c: Preview["columns"][number])}
  <label class="field">
    <span><b>{c.name}</b></span>
    <select disabled={busy} value={c.is} onchange={(e) => set(c.n, e.currentTarget.value as typeof c.is)}>
      {#if c.is === "private"}<option value="private">{say(word("private"))}</option>{/if}
      {#each rest as [is, w] (is)}<option value={is}>{say(w)}</option>{/each}
      {#each kinds as k (k.name.en)}<optgroup label={say(k.name)}>{#each k.of as [is, w] (is)}<option value={is}>{say(w)}</option>{/each}</optgroup>{/each}
    </select>
    <small class="cut">{c.examples.join(" | ")}</small>
  </label>
{/snippet}

<Sheet title={t("So habe ich die Spalten gelesen", "How I read the columns")} {onclose}>
  <div class="stack s">
    {#if (p.sheets?.length ?? 0) > 1}
      <label class="field">
        <span>{t("Blatt", "Sheet")}</span>
        <select disabled={busy} value={p.sheet} onchange={(e) => sheet(e.currentTarget.value)}>{#each p.sheets! as s (s)}<option>{s}</option>{/each}</select>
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
