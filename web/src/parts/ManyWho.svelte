<script lang="ts">
  // The names behind the numbers of a message to many: who gets it, and who does not and why.
  import { Doing, num, t, tell } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some, type Getter, type ManyWhole } from "../api";
  let { v, not = false, pick, again }: { v: ManyWhole; /** Those who do not get it. */ not?: boolean; pick?: (i: number) => void; again: () => void } = $props();
  const doing = new Doing();
  let most = $state(12);
  const edit = $derived(v.state === "draft");
  const list = $derived(not ? v.not : v.to);
  /** The same reason once, with everybody it is about. */
  const why = $derived([...Map.groupBy(v.not, (g) => g.why ?? "")].sort((a, b) => b[1].length - a[1].length));
  const put = (g: Getter, out: boolean) =>
    doing.do(async () => {
      await api.changeOneOfMany({ id: v.id, companyId: g.companyId, out });
      again();
      tell(out ? t(`${g.company} bekommt sie nicht.`, `${g.company} does not get it.`) : t(`${g.company} bekommt sie doch.`, `${g.company} gets it after all.`), { undo: true });
    });
</script>

{#if not}
  <div class="why">
    {#each why as [reason, gs] (reason)}
      <div>
        <p class="t2">{reason}</p>
        <p class="names">
          {#each gs.slice(0, most) as g (g.companyId)}
            <span class="tag"><a href="/companies/{g.companyId}"><Avatar name={g.company} company size={16} web={g.web} />{g.company}</a>{#if edit && g.no === "out"}<button disabled={doing.now} aria-label={t(`${g.company} doch dazunehmen`, `Take ${g.company} in after all`)} title={t("Doch dazu", "Take in after all")} onclick={() => put(g, false)}><Icon name="plus" size={12} /></button>{/if}</span>
          {/each}
          {#if gs.length > most}<button class="lk" onclick={() => (most = 500)}>{t(`und ${num(gs.length - most)} weitere`, `and ${num(gs.length - most)} more`)}</button>{/if}
        </p>
      </div>
    {/each}
  </div>
{:else}
  <div class="rows">
    {#each list.slice(0, most) as g, i (g.companyId)}
      <div class="line">
        <button class="row" onclick={() => pick?.(i)}><Avatar name={g.company} company size={28} web={g.web} /><span class="mid"><b class="cut">{g.company}</b><small class="cut">{g.name || g.mail}</small></span></button>
        {#if edit}<button class="b round out" disabled={doing.now} aria-label={t(`${g.company} herausnehmen`, `Take out ${g.company}`)} title={t("Herausnehmen", "Take out")} onclick={() => put(g, true)}><Icon name="x" size={12} /></button>{/if}
      </div>
    {/each}
  </div>
  {#if list.length > most}<button class="b" onclick={() => (most += 100)}>{t(`Noch ${some(list.length - most, "Firma", "Firmen")}`, `${some(list.length - most, "more company", "more companies")}`)}</button>{/if}
{/if}

<style>
  .why {
    display: grid;
    gap: 16px;
  }
  .why > div {
    display: grid;
    gap: 8px;
  }
  .names {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
  }
  .tag a {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .tag a:hover {
    color: var(--ink);
  }
  .tag button {
    display: grid;
    place-items: center;
    min-width: 24px;
    height: 24px;
    margin-right: -8px;
    padding: 0;
    border: 0;
    background: none;
    color: var(--mute);
  }
  .tag button:hover {
    color: var(--ink);
  }
  .rows {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr));
    margin: 0 -8px;
  }
  .line {
    display: flex;
    align-items: center;
    min-width: 0;
  }
  .row {
    flex: 1;
    min-width: 0;
    min-height: 44px;
    padding: 6px 8px;
  }
  .mid {
    display: grid;
  }
  b {
    font-weight: 500;
  }
  small {
    color: var(--mute);
    font-size: var(--t-cap);
  }
  .out {
    box-shadow: none;
    background: none;
    color: var(--mute);
  }
</style>
