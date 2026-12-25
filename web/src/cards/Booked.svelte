<script lang="ts">
  // A time a customer picked themselves, moved or called off; and ours to change, when the agent
  // proposes it.
  import { data, day, here, t, time, type CardProps } from "@cell/app";
  import Icon from "@cell/ui/Icon.svelte";
  import { api } from "../api";
  import Change from "../parts/Change.svelte";

  let { p, input, done }: CardProps = $props();
  const ours = $derived(p.op === "changeAppointment");
  const it = data(() => api.getMoment({ id: Number(input.momentId ?? input.id) }), ["moment"]);
  const words = data(async () => (input.saidId ? await api.getMoment({ id: Number(input.saidId) }) : undefined));
  const m = $derived(it.value);
  const off = $derived(ours ? !!input.off : m?.state === "off");
  const at = $derived(ours && input.start ? (input.start as string) : m?.at);
  const was = $derived(ours && input.start ? m?.at : (input.was as string | undefined));
  const leaf = (o: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat(t("de-DE", "en-GB"), { ...o, timeZone: here.me?.zone }).format(new Date(at!));
  const cap = (s: string) => s.replace(/^./, (c) => c.toUpperCase());
  const phone = $derived(/^[+\d][\d\s()/.-]{5,}$/.test(m?.place ?? "") ? m!.place! : "");
</script>

{#if m && at}
  <div class="time" class:off>
    <span class="leaf" aria-hidden="true"><small>{leaf({ month: "short" })}</small><b>{leaf({ day: "numeric" })}</b></span>
    <p><b>{cap(day(at))}, {time(at)}</b>{#if was && was !== at && !off}<small>{t("Vorher", "Before")}: {day(was)}, {time(was)}</small>{:else if m.place && !phone}<small>{m.place}</small>{/if}</p>
  </div>
  {#if words.value?.text}<blockquote>{words.value.text}</blockquote>{/if}
  {#if ours}<p class="t2">{off ? t("Die Absage geht per Mail raus, auch an den Kalender dort.", "The cancellation leaves by mail, also for the calendar there.") : t("Die neue Einladung geht per Mail raus.", "The new invitation leaves by mail.")}</p>
  {:else}
    {#if !done && !input.told}<p class="t2">{off ? t("Eine Mail dazu ging nicht raus, weil kein Postfach verbunden ist.", "No mail about it went out, because no mailbox is connected.") : t("Die Bestätigung ging nicht per Mail raus, weil kein Postfach verbunden ist. Der Termin steht trotzdem.", "The confirmation did not go out by mail, because no mailbox is connected. The appointment stands all the same.")} <a class="lk" href="/settings#mail">{t("Postfach verbinden", "Connect a mailbox")}</a></p>{/if}
    {#if !done && !off && Date.parse(at) > Date.now()}<Change {m}>{#if phone}<a class="b" href="tel:{phone.replace(/[^+\d]/g, '')}"><Icon name="phone" size={14} />{phone}</a>{/if}</Change>{/if}
  {/if}
{:else if it.fault}<p class="mute">{it.fault.message}</p>
{:else}<div class="wait" style:height="62px"></div>{/if}

<style>
  .time {
    display: flex;
    align-items: center;
    gap: var(--s4);
  }
  .leaf {
    display: grid;
    flex: none;
    justify-items: center;
    width: 56px;
    overflow: hidden;
    padding-bottom: 6px;
    border-radius: var(--r-md);
    background: var(--field);
  }
  .leaf small {
    width: 100%;
    margin-bottom: 4px;
    padding: 2px 0;
    background: var(--ink);
    color: var(--bg-page);
    font-size: var(--t-cap);
    text-align: center;
  }
  .leaf b {
    font-size: 1.375rem;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }
  .time p {
    display: grid;
    gap: 2px;
  }
  .time p b {
    font-size: var(--t-title);
    font-weight: 600;
    letter-spacing: var(--tr-t);
  }
  .time p small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  .off p b {
    text-decoration: line-through;
  }
  blockquote {
    margin: 0;
    padding: 12px 16px;
    border-radius: 4px 18px 18px 18px;
    background: var(--field);
    line-height: 1.5;
    white-space: pre-line;
    overflow-wrap: anywhere;
    justify-self: start;
  }
</style>
