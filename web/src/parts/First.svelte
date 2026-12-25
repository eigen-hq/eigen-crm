<script lang="ts">
  // The first look through a mailbox: who is found, while they are found. Nobody has to stay for it.
  import { num, t } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  import Mascot from "@cell/ui/Mascot.svelte";
  import { some, type Today } from "../api";
  import { greeting } from "../greeting";
  let { f, name, again }: { f: NonNullable<Today["reading"]["first"]>; name: string; again: () => void } = $props();
  // The last steps change nothing one could hear of: it asks.
  $effect(() => {
    const i = setInterval(again, 5000);
    return () => clearInterval(i);
  });
  $effect(() => scrollTo(0, 0)); // it takes the place of the button that began it
  const done = $derived(f.found + f.out);
  const long = $derived(
    !f.minutes ? "" : f.minutes < 2 ? t("Noch ungefähr eine Minute. ", "About one more minute. ") : f.minutes < 90 ? t(`Noch ungefähr ${num(f.minutes)} Minuten. `, `About ${num(f.minutes)} more minutes. `) : t(`Noch ungefähr ${num(Math.round(f.minutes / 60))} Stunden. `, `About ${num(Math.round(f.minutes / 60))} more hours. `),
  );
</script>

<header class="head">
  <p class="eyebrow">{greeting(name)}</p>
  <h1 class="headline">{f.found ? t(`Schon ${some(f.found, "Kunde", "Kunden")} gefunden.`, `${some(f.found, "customer", "customers")} found so far.`) : t("Ich lese gerade eure Mails.", "I am reading your mail.")}</h1>
  <div class="did">
    <Mascot mood={f.fault ? "worry" : "think"} size={32} ring />
    <p class="lead">
      {#if f.fault}{f.fault} {t("Ich versuche es von selbst wieder.", "I will keep trying by myself.")}
      {:else}{long}{t("Du kannst zumachen, ich mache allein weiter. Danach liegt hier, wer auf euch wartet und was ihr versprochen habt.", "You can close this, I will carry on by myself. After that you will find here who is waiting for you and what you promised.")}{/if}
    </p>
  </div>
</header>

<section class="card came">
  <p class="far">
    <span>{f.looking ? t(`${some(f.mails, "Mail", "Mails")} angesehen, drei Monate zurück`, `${some(f.mails, "email", "emails")} looked at, going back three months`) : t(`${some(f.mails, "Mail", "Mails")} angesehen`, `${some(f.mails, "email", "emails")} looked at`)}</span>
    {#if f.senders}<span class="mute">{t(`noch ${some(f.senders, "Absender", "Absender")} zu sortieren`, `${some(f.senders, "sender", "senders")} still to sort`)}</span>{:else if !f.looking}<span class="mute">{t("alle Absender sortiert, jetzt lese ich", "all senders sorted, reading now")}</span>{/if}
  </p>
  {#if f.senders}<span class="bar" role="progressbar" aria-label={t("Wie weit ich bin", "How far I have got")} aria-valuemin={0} aria-valuemax={done + f.senders} aria-valuenow={done} style:--w="{(done / (done + f.senders)) * 100}%"><i></i></span>{/if}
  {#if f.newest.length}
    <div class="who">
      {#each f.newest as c (c.id)}
        <a class="row" href="/companies/{c.id}"><Avatar name={c.name} company size={36} web={c.domain} /><span class="mid"><b class="cut">{c.name}</b><small class="cut">{c.about || t("Das lese ich gleich", "I will read this in a moment")}</small></span></a>
      {/each}
    </div>
    {#if f.found > f.newest.length}<a class="lk" href="/companies">{t(`Alle ${num(f.found)} ansehen`, `See all ${num(f.found)}`)}</a>{/if}
  {/if}
  {#if f.out}<p class="mute small">{t(`${some(f.out, "Absender ist kein Kunde", "Absender sind keine Kunden")}: Werbung, Lieferanten, Privates. Deren Mails nehme ich nicht auf.`, `${some(f.out, "sender is no customer", "senders are no customers")}: advertising, suppliers, private email. I do not take in what they wrote.`)}</p>{/if}
</section>

<style>
  .did {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    margin-top: 6px;
  }
  .did .lead {
    max-width: 62ch;
    padding-top: 4px;
  }
  .came {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  .far {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 2px 16px;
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
  .who {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 260px), 1fr));
    gap: 2px 8px;
    margin: 0 -12px;
  }
  .who .mid {
    display: grid;
  }
  .who b {
    font-weight: 500;
  }
  .who small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  @media (max-width: 720px) {
    .who .row:nth-child(n + 6) {
      display: none;
    }
  }
</style>
