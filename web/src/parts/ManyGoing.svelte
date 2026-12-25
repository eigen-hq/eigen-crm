<script lang="ts">
  // How far a message to many is, and the way to stop it. What stands still says why, once.
  import { day, daysTo, Doing, here, num, t, tell, time } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import { api, some, type Many } from "../api";
  let { m, minutes, again, link = false }: { m: Many; minutes?: number; again?: () => void; /** It stands beside other things: the way to it. */ link?: boolean } = $props();
  const doing = new Doing();
  const gone = $derived(m.count.to - m.count.left);
  const wait = $derived(m.state === "going" && m.stuck?.until ? m.stuck : undefined);
  const go = () =>
    doing.do(async () => {
      await api.sendToMany({ id: m.id, seen: m.version });
      again?.();
    }, true);
  const stop = () =>
    doing.do(async () => {
      const now = await api.stopMany({ id: m.id });
      again?.();
      tell(now.count.left ? t(`Angehalten. ${some(now.count.left, "Firma bekommt", "Firmen bekommen")} sie nicht.`, `Stopped. ${some(now.count.left, "company does", "companies do")} not get it.`) : t("Es waren schon alle hinaus.", "They had all gone out already."));
    }, true);
  const at = (iso: string) => (daysTo(iso) === 0 ? t(`um ${time(iso)}`, `at ${time(iso)}`) : t(`${day(iso)} um ${time(iso)}`, `${day(iso)} at ${time(iso)}`));
</script>

<div class="g" aria-live="polite">
  {#if m.state === "going"}
    <div class="line">
      <p>
        {#if link}<a class="lk" href="/many/{m.id}">{m.title}</a>{": "}{gone ? t(`${num(gone)} von ${num(m.count.to)} sind raus.`, `${num(gone)} of ${num(m.count.to)} are out.`) : t("Die erste geht gleich raus.", "The first one leaves in a moment.")}
        {:else}{gone ? t("Eine nach der anderen, damit dein Mailanbieter mitmacht.", "One after another, to keep your mail provider happy.") : t("Die erste geht gleich raus.", "The first one leaves in a moment.")}{/if}
        {#if wait}<span class="t2">{wait.error} {t(`Es geht ${at(wait.until!)} von selbst weiter.`, `It carries on by itself ${at(wait.until!)}.`)}</span>
        {:else if minutes && !here.me?.demo}<span class="mute">{minutes < 2 ? t("Noch etwa eine Minute.", "About one more minute.") : t(`Noch etwa ${num(minutes)} Minuten.`, `About ${num(minutes)} more minutes.`)}</span>{/if}
      </p>
      <button class="b" disabled={doing.now} onclick={stop}>{t("Anhalten", "Stop")}</button>
    </div>
    <span class="bar" role="progressbar" aria-label={t("Wie weit sie ist", "How far it has got")} aria-valuemin={0} aria-valuemax={m.count.to} aria-valuenow={gone} style:--w="{(gone / Math.max(1, m.count.to)) * 100}%"><i></i></span>
  {:else if m.state === "stopped" && m.count.left}
    <div class="line">
      <p>{t(`${some(m.count.left, "Firma hat", "Firmen haben")} sie nicht bekommen.`, `${some(m.count.left, "company has", "companies have")} not received it.`)}</p>
      <button class="b" disabled={doing.now} onclick={go}>{t(`Doch noch an ${m.count.left === 1 ? "die eine" : `die ${num(m.count.left)}`} senden`, `Send it to ${m.count.left === 1 ? "that one" : `those ${num(m.count.left)}`} after all`)}</button>
    </div>
  {:else if m.state === "held" && m.stuck}
    <Fault fault={{ message: m.stuck.error, code: m.stuck.code, detail: m.stuck.detail ?? "", next: m.stuck.next ?? "", raw: m.stuck.raw ?? "" }}>
      <button class="b p" disabled={doing.now} onclick={go}>{t("Weiter senden", "Keep sending")}</button>
      <button class="b" disabled={doing.now} onclick={stop}>{t("Dabei belassen", "Leave it at that")}</button>
    </Fault>
  {/if}
  {#if doing.fault}<Fault fault={doing.fault} small />{/if}
</div>

<style>
  .g {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 12px;
  }
  .line {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px 20px;
  }
  .line .b {
    flex: none;
  }
  p {
    line-height: 1.5;
    font-variant-numeric: tabular-nums;
  }
  .bar {
    display: block;
    height: 6px;
    border-radius: 3px;
    background: var(--field);
    overflow: hidden;
  }
  .bar i {
    display: block;
    width: var(--w);
    height: 100%;
    border-radius: 3px;
    background: linear-gradient(90deg, var(--g1), var(--g2));
    transition: width var(--d3) var(--ease);
  }
</style>
