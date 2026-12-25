<script lang="ts">
  // What was read out of something somebody told, piece by piece. A tap on one opens the sentence it
  // rests on and what to change; what a person changes stays theirs.
  import { day, Doing, first, local, money, say, t, tell, time, utc, when } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import type { IconName } from "@cell/ui/icons";
  import { api, cents, stage, stages, type Deal, type Learnt } from "../api";

  let { list, few = 0 }: { list: Learnt[]; /** Show so many, the rest on a tap. */ few?: number } = $props();
  let at = $state(""), all = $state(false);
  const key = (l: Learnt) => `${l.what}/${l.ref}`;
  const now = $derived(list.find((l) => key(l) === at));
  const shown = $derived(few && !all && list.length > few + 1 ? list.slice(0, few) : list);
  const doing = new Doing();
  const icon: Record<string, IconName> = { fact: "know", promise: "check", kept: "check", meeting: "calendar", person: "team", left: "team", amount: "card", stage: "card", day: "card" };
  const till = (iso?: string) => (iso ? t(`, bis ${day(iso)}`, `, by ${day(iso)}`) : "");
  const per = (l: Learnt) => (l.per === "month" ? t(" im Monat", " a month") : l.per === "year" ? t(" im Jahr", " a year") : "");
  const text = (l: Learnt): string => {
    const name = first(l.who ?? ""), by = name && !l.text.includes(name) ? `${name}: ` : "";
    switch (l.what) {
      case "fact": return `${l.key}: ${l.text}`;
      case "promise": return (l.ours ? by : t("Von ihnen: ", "From them: ")) + l.text + till(l.at);
      case "kept": return t(`Erledigt: ${l.text}`, `Done: ${l.text}`);
      case "meeting": return l.off ? t(`Abgesagt: ${when(l.at!)}`, `Called off: ${when(l.at!)}`) : by + t(`Termin ${l.at!.endsWith("T00:00:00.000Z") ? day(l.at!.slice(0, 10)) : when(l.at!)}`, `Meeting ${l.at!.endsWith("T00:00:00.000Z") ? day(l.at!.slice(0, 10)) : when(l.at!)}`);
      case "person": return t(`Neu: ${l.text}`, `New: ${l.text}`);
      case "left": return t(`Nicht mehr dort: ${l.text}`, `No longer there: ${l.text}`);
      case "amount": return l.amount == null ? l.text : t("Geschäft: ", "Deal: ") + money(l.amount) + per(l);
      case "stage": return t("Geschäft: ", "Deal: ") + say(stage(l.stage ?? "talking")!.name);
      default: return l.at ? t(`Entscheidung ${day(l.at)}`, `Decision ${day(l.at)}`) : l.text;
    }
  };
  const change = (l: Learnt, f: FormData | null) =>
    doing.do(async () => {
      const v = (n: string) => String(f?.get(n) ?? "").trim(), id = l.ref;
      if (l.what === "fact" || l.what === "left") await api.setFact({ id, value: f ? v("text") : "" });
      else if (l.what === "promise") await api.updatePromise(f ? { id, text: v("text"), due: v("due") } : { id, state: "dropped" });
      else if (l.what === "kept") await api.updatePromise({ id, state: "open" });
      else if (l.what === "meeting") await (f ? api.changeAppointment({ id, start: utc(v("at")), known: true }) : api.leaveOut({ momentId: id }));
      else if (l.what === "person") await api.updatePerson({ id, name: v("text"), role: v("role") });
      else await api.updateDeal({ id, ...(l.what === "amount" ? { amount: cents(v("text")) } : l.what === "stage" ? { stage: v("stage") as Deal["stage"] } : { closeOn: v("due") }) });
      at = "";
      tell(f ? t("Geändert. So bleibt es.", "Changed. It stays that way.") : t("Weg.", "Gone."), { undo: true });
    });
</script>

<ul>
  {#each shown as l (key(l))}
    <li><button class="tag" class:off={l.off} aria-expanded={at === key(l)} title={l.quote} onclick={() => (at = at === key(l) ? "" : key(l))}><Icon name={icon[l.what] ?? "info"} size={12} /><span>{text(l)}</span></button></li>
  {/each}
  {#if shown.length < list.length}<li><button class="tag" onclick={() => (all = true)}>{t(`und ${list.length - shown.length} weitere`, `and ${list.length - shown.length} more`)}</button></li>{/if}
</ul>
{#if now}
  {@const l = now}
  {#key at}
    <form onsubmit={(e) => (e.preventDefault(), void change(l, new FormData(e.currentTarget)))}>
      {#if l.quote}<p class="mute small">„{l.quote}“</p>{/if}
      {#if l.what !== "kept" && l.what !== "left"}
        <div class="in2">
          {#if l.what === "fact" || l.what === "promise"}<input class="in" name="text" required value={l.text} aria-label={l.key || t("Was wurde versprochen?", "What was promised?")} />
          {:else if l.what === "person"}<input class="in" name="text" required value={l.text.split(", ")[0]} aria-label={t("Name", "Name")} /><input class="in" name="role" value={l.text.split(", ").slice(1).join(", ")} placeholder={t("Aufgabe", "Role")} aria-label={t("Aufgabe", "Role")} />
          {:else if l.what === "amount"}<input class="in" name="text" required inputmode="decimal" value={l.amount == null ? "" : String(l.amount / 100)} aria-label={t("Wert in Euro", "Worth in euros")} />
          {:else if l.what === "stage"}<select class="in" name="stage" aria-label={t("Wo steht das Geschäft?", "Where does the deal stand?")}>{#each stages as s (s.id)}<option value={s.id} selected={s.id === l.stage}>{say(s.name)}</option>{/each}</select>
          {:else if l.what === "meeting" && !l.off}<input class="in" type="datetime-local" name="at" required value={local(l.at!)} aria-label={t("Wann ist der Termin?", "When is the meeting?")} />{/if}
          {#if l.what === "promise" || l.what === "day"}<input class="in" type="date" name="due" value={l.at?.slice(0, 10) ?? ""} aria-label={t("Bis wann?", "By when?")} />{/if}
        </div>
      {/if}
      <div class="acts">
        {#if l.what === "kept"}<button type="button" class="b" disabled={doing.now} onclick={() => change(l, null)}>{t("Ist noch offen", "Is still open")}</button>
        {:else}
          {#if l.what !== "left" && !l.off}<button class="b p" disabled={doing.now}>{t("So stimmt es", "That is right")}</button>{/if}
          {#if ["fact", "promise", "meeting", "left"].includes(l.what)}<button type="button" class="b" disabled={doing.now} onclick={() => change(l, null)}>{t("Stimmt nicht, weg damit", "Not true, drop it")}</button>{/if}
        {/if}
      </div>
      {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    </form>
  {/key}
{/if}

<style>
  ul {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  li {
    min-width: 0;
    max-width: 100%;
  }
  .tag {
    max-width: 100%;
    height: auto;
    min-height: 32px;
    padding-block: 6px;
    border: 0;
    border-radius: 16px;
    white-space: normal;
    text-align: left;
    line-height: 1.35;
  }
  .tag span {
    overflow-wrap: anywhere;
  }
  .tag:hover,
  .tag[aria-expanded="true"] {
    background: var(--tint2);
    color: var(--ink);
  }
  .tag.off span {
    text-decoration: line-through;
  }
  form {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 10px;
  }
  .in2 {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .in2 .in {
    flex: 1 1 160px;
    min-width: 0;
  }
</style>
