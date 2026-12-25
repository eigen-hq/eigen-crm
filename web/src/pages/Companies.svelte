<script lang="ts">
  // Everyone we do business with: first who is close and who drifts away,
  // then the names.
  import { ago, data, go, here, say, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Empty from "@cell/app/Empty.svelte";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, Num, stage, type Company } from "../api";
  import Amount from "../parts/Amount.svelte";
  import CompanySheet from "../parts/CompanySheet.svelte";
  import Near from "../parts/Near.svelte";
  import Team from "../parts/Team.svelte";
  let q = $state(""), only = $state<"all" | "mine" | "won" | "open" | "quiet">("all"), whose = $state(""), add = $state(false);
  const all = data(() => api.findCompanies({ limit: 500 }), ["company", "moment", "deal"]);
  const hits = data(() => (q.trim() ? api.findCompanies({ q: q.trim(), limit: 100 }) : Promise.resolve({ companies: [] as Company[], total: 0 })), ["company"]);
  const list = $derived(all.value?.companies ?? []);
  const since = (c: Company) => (c.lastAt ? (Date.now() - new Date(c.lastAt).getTime()) / 864e5 : 0);
  const quiet = $derived(list.filter((c) => c.stage !== "lost" && since(c) > 31));
  // Where one person runs it, everybody is theirs, and nothing of a team shows.
  const me = $derived(here.me?.person.sub ?? ""), team = $derived(!!here.me?.team && list.some((c) => c.owner && c.owner !== me));
  const show = (sub: string) => ((whose = sub), (only = "all"), (q = ""));
  const shown = $derived(q.trim() ? (hits.value?.companies ?? []) : whose ? list.filter((c) => (whose === "nobody" ? !c.owner : c.owner === whose)) : only === "mine" ? list.filter((c) => c.owner === me) : only === "won" ? list.filter((c) => c.stage === "won") : only === "quiet" ? quiet : only === "open" ? list.filter((c) => c.stage && c.stage !== "won" && c.stage !== "lost") : list);
  const customers = $derived(list.filter((c) => c.stage === "won").length);
</script>

<div class="page">
  {#if all.fault && !all.value}<Fault fault={all.fault} again={all.again} />
  {:else if !all.value}<div class="head"><div class="wait" style:height="52px" style:width="min(480px, 80%)"></div></div><div class="wait" style:height="420px"></div>
  {:else if !list.length}
    <section class="card"><Empty mood="hello" title={t("Noch kennt das CRM niemanden.", "The CRM does not know anyone yet.")} text={t("Verbinde ein Postfach, dann trage ich alle Firmen und Menschen von selbst ein. Oder erzähl mir unten von einem Kunden.", "Connect a mailbox and I add all companies and people by myself. Or tell me about a customer below.")}><a class="b p" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a><button class="b" onclick={() => (add = true)}>{t("Selbst eintragen", "Add one myself")}</button></Empty></section>
  {:else}
    <header class="head">
      <h1 class="headline">{quiet.length ? (quiet.length === 1 ? t(`Von ${quiet[0]!.name} habt ihr länger nichts gehört.`, `You have not heard from ${quiet[0]!.name} in a while.`) : t(`Bei ${Num(quiet.length).toLowerCase()} ist es still geworden.`, `${Num(quiet.length)} have gone quiet.`)) : t("Ihr seid mit allen in Kontakt.", "You are in touch with everyone.")}</h1>
      <p class="lead">{t(`${list.length} Firmen, ${customers} davon kaufen bei euch.`, `${list.length} companies, ${customers} of them buy from you.`)}</p>
    </header>
    <section class="card"><h2 class="ct"><Icon name="team" />{t("Wie nah sie gerade sind", "How close they are right now")}</h2><Near companies={list} /></section>
    {#if here.me?.team}<Team picked={whose} pick={show} />{/if}
    <section class="card">
      <div class="bar">
        <label class="find"><Icon name="search" size={16} /><input type="search" bind:value={q} placeholder={t("Firma, Mensch oder Ort", "Company, person or place")} aria-label={t("Firma, Mensch oder Ort finden", "Find a company, person or place")} onkeydown={(e) => e.key === "Enter" && shown[0] && go(`/companies/${shown[0].id}`)} /></label>
        <div class="seg" role="radiogroup" aria-label={t("Wen zeigen?", "Whom to show?")}>
          {#each [["all", t("Alle", "All")], ...(team ? [["mine", t("Meine", "Mine")] as const] : []), ["won", t("Kunden", "Customers")], ["open", t("Offen", "Open")], ["quiet", t("Still", "Quiet")]] as const as [k, l] (k)}<button role="radio" aria-checked={only === k && !whose && !q.trim()} onclick={() => ((only = k), (whose = ""), (q = ""))}>{l}</button>{/each}
        </div>
        <button class="b round end" aria-label={t("Firma eintragen", "Add a company")} title={t("Firma eintragen", "Add a company")} onclick={() => (add = true)}><Icon name="plus" size={16} /></button>
      </div>
      <div class="rows">
        {#each shown as c (c.id)}
          <a class="row" href="/companies/{c.id}">
            <Avatar name={c.name} company size={36} />
            <span class="mid"><b class="cut">{c.name}</b><small class="cut">{c.standing || c.about || [c.industry, c.city].filter(Boolean).join(", ")}</small></span>
            <span class="r">{#if c.stage}<span class="tag">{say(stage(c.stage)!.short)}</span>{/if}</span>
            <span class="r am"><Amount amount={c.amount} per={c.per} /></span>
            <small class="r ago">{c.lastAt ? ago(c.lastAt) : ""}</small>
          </a>
        {:else}<p class="mute none">{q.trim() ? t(`Zu „${q.trim()}“ habe ich niemanden.`, `I have nobody for “${q.trim()}”.`) : t("Hier ist gerade niemand.", "Nobody here right now.")}</p>{/each}
      </div>
    </section>
  {/if}
</div>
{#if add}<CompanySheet onclose={() => (add = false)} />{/if}

<style>
  .bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
    margin-bottom: var(--s3);
  }
  .find {
    display: flex;
    flex: 1 1 220px;
    max-width: 320px;
    align-items: center;
    gap: 10px;
    height: 36px;
    padding: 0 14px;
    border-radius: var(--r-pill);
    background: var(--field);
    box-shadow: inset 0 0 0 1px var(--edge);
    color: var(--mute);
  }
  .find:focus-within {
    outline: 2px solid var(--focus);
  }
  .find input {
    flex: 1;
    min-width: 0;
    border: 0;
    outline: 0;
    background: none;
    color: var(--ink);
  }
  .end {
    margin-left: auto;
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
  }
  .r {
    flex: none;
    text-align: right;
  }
  .am {
    width: 150px;
  }
  .ago {
    width: 110px;
  }
  .none {
    padding: 24px 12px;
  }
  @container sheet (max-width: 900px) {
    .am {
      display: none;
    }
  }
  @media (max-width: 720px) {
    .find {
      max-width: none;
    }
    .bar .end {
      order: 1;
    }
    .bar .seg {
      order: 2;
    }
    .ago {
      display: none;
    }
  }
</style>
