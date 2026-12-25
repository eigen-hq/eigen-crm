<script lang="ts">
  // Two entries that are most likely one: both side by side, so one sees it at
  // a glance, and which of them the other goes into.
  import { ago, data, t, type CardProps } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some } from "../api";
  let { p, input, change, done }: CardProps = $props();
  type Side = { id: number; name: string; company: boolean; href: string; lines: string[] };
  const person = $derived(p.op === "mergePeople");
  // They keep their places when one picks the other one.
  // svelte-ignore state_referenced_locally
  const ids = [p.input.id, p.input.other] as number[];
  const see = async (id: number): Promise<Side> => {
    if (person) {
      const k = await api.getPerson({ id });
      return { id, name: k.person.name, company: false, href: `/companies/${k.company.id}?p=${id}`, lines: [k.person.role, ...k.person.mails, k.person.phone, k.person.mobile, k.person.lastAt && t(`Letzter Kontakt ${ago(k.person.lastAt)}`, `Last contact ${ago(k.person.lastAt)}`)].filter((x) => !!x) as string[] };
    }
    const w = await api.getCompany({ id }), c = w.company;
    return { id, name: c.name, company: true, href: `/companies/${id}`, lines: [[c.street, [c.zip, c.city].filter(Boolean).join(" ")].filter(Boolean).join(", "), c.domain || c.website, c.phone, w.people.length ? some(w.people.length, t("Mensch", "person"), t("Menschen", "people")) : "", c.lastAt && t(`Letzter Kontakt ${ago(c.lastAt)}`, `Last contact ${ago(c.lastAt)}`)].filter((x) => !!x) as string[] };
  };
  const both = data(async () => (done ? [] : Promise.all(ids.map(see))), ["company", "person"]);
</script>

{#if both.value?.length}
  <div class="two" role="radiogroup" aria-label={t("Welcher Eintrag bleibt?", "Which entry stays?")}>
    {#each both.value as s, i (s.id)}
      {@const stays = input.id === s.id}
      <button role="radio" aria-checked={stays} class:stays onclick={() => change({ id: s.id, other: ids[1 - i] })}>
        <Avatar name={s.name} company={s.company} size={36} />
        <b>{s.name}</b>
        {#each s.lines as l, k (k)}<small>{l}</small>{/each}
        <span class="tag">{#if stays}<Icon name="check" size={12} />{t("Bleibt", "Stays")}{:else}{t("Geht darin auf", "Goes into it")}{/if}</span>
      </button>
    {/each}
  </div>
{/if}

<style>
  .two {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--s3);
  }
  button {
    display: grid;
    align-content: start;
    justify-items: start;
    gap: 4px;
    min-width: 0;
    padding: 16px;
    border: 0;
    border-radius: var(--r-md);
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--edge);
    text-align: left;
  }
  .stays {
    box-shadow: inset 0 0 0 2px var(--ink);
  }
  b {
    margin-top: 6px;
    font-weight: 600;
    overflow-wrap: anywhere;
  }
  small {
    max-width: 100%;
    color: var(--mute);
    font-size: var(--t-sm);
    overflow-wrap: anywhere;
  }
  .tag {
    margin-top: 8px;
  }
</style>
