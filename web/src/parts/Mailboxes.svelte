<script lang="ts">
  // Whose mail comes in, and connecting one: the cell's own with a click,
  // any other with its address and password.
  import { ago, data, Doing, here, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { bringList } from "../bring";
  import { api, some, type Boxes } from "../api";
  import Readers from "./Readers.svelte";
  let { first = false }: { first?: boolean } = $props();
  const all = data(() => api.listMailboxes(), ["mailbox", "x_box"]);
  const v = $derived(all.value);
  let other = $state(false), address = $state(""), password = $state(""), servers = $state(false);
  let imap = $state(""), smtp = $state("");
  const doing = new Doing();
  // Whose mailbox it is shows in the address: what it takes, and whether it opens at all, is said before anyone types a password.
  let at = $state.raw<Awaited<ReturnType<typeof api.getMailProvider>>>();
  $effect(() => {
    const a = address.trim();
    if (!/^[^@\s]+@[^@\s]+\.[^@\s.]{2,}$/.test(a)) return void (at = undefined);
    let on = true;
    const w = setTimeout(() => void api.getMailProvider({ address: a }).then((p) => on && ((at = p), p.shut && (password = ""))).catch(() => {}), 400);
    return () => ((on = false), clearTimeout(w));
  });
  const own = (address: string) => doing.do(async () => void (await api.connectCellMailbox({ address })), true);
  // One of the cell needs no password: its person is signed in, or it is shared with us.
  const again = (b: Boxes["mailboxes"][number]) => (b.kind === "other" ? void ((other = true), (address = b.address)) : void own(b.kind === "shared" ? b.address : ""));
  const says = (b: Boxes["mailboxes"][number]) =>
    b.state === "rests"
      ? t("Ruht, solange das Konto dieses Menschen gesperrt ist.", "On hold while this person's account is locked.")
      : b.state === "trouble"
        ? b.fault || t("Ich komme gerade nicht hinein.", "I cannot get in right now.")
        : b.state === "first"
          ? t(`Ich lese die letzten drei Monate, ${some(b.seen, "Mail", "Mails")} bisher.`, `I am reading the last three months, ${some(b.seen, "email", "emails")} so far.`)
          : t(`${some(b.seen, "Mail", "Mails")} angesehen${b.lookedAt ? `, zuletzt ${ago(b.lookedAt)}` : ""}`, `${some(b.seen, "email", "emails")} looked at${b.lookedAt ? `, last ${ago(b.lookedAt)}` : ""}`);
  const connect = () =>
    doing.do(async () => {
      try {
        const b = await api.connectMailbox({ address, password, ...(servers ? { imap: { host: imap, port: 0, tls: "" }, smtp: { host: smtp, port: 0, tls: "" } } : {}) });
        address = password = "";
        other = false;
        if (b.everyone) tell(t(`${b.address} ist verbunden. Alle hier schreiben daraus.`, `${b.address} is connected. Everyone here writes from it.`));
      } catch (e) {
        // Not found by itself, or it is not where one would look: then someone says where.
        if (["mailbox-unknown", "mailbox-away"].includes((e as { code?: string }).code ?? "")) servers = true;
        throw e;
      }
    }, true);
  const me = $derived(here.me?.person.sub);
  const share = (id: number, everyone: boolean) => doing.do(async () => (await api.changeMailbox({ id, everyone }), tell(everyone ? t("Alle hier können jetzt daraus schreiben.", "Everyone here can write from it now.") : t("Jetzt schreibst nur noch du daraus.", "Now only you write from it."), { undo: true })));
  const drop = (id: number, a: string) => doing.do(async () => (await api.disconnectMailbox({ id }), tell(t(`${a} ist getrennt. Was schon da ist, bleibt.`, `${a} is disconnected. What is already here stays.`))));
</script>

{#if all.fault && !v}<Fault fault={all.fault} again={all.again} small />
{:else if v}
  <div class="b1">
    {#each v.mailboxes as b (b.id)}
      <div class="box">
        <Icon name="mail" size={18} />
        <div>
          <b>{b.address}</b><small>{says(b)}</small>
          {#if !first && b.kind === "other" && (b.everyone || b.sub === me)}
            <small>{b.everyone ? t("Alle hier schreiben daraus.", "Everyone here writes from it.") : t("Nur du schreibst daraus.", "Only you write from it.")}{#if b.sub === me}{" "}<button class="lk" disabled={doing.now} onclick={() => share(b.id, !b.everyone)}>{b.everyone ? t("Nur für mich", "Keep it to myself") : t("Für alle öffnen", "Open it to everyone")}</button>{/if}</small>
          {/if}
        </div>
        {#if b.state === "trouble"}<button class="b" disabled={doing.now} onclick={() => again(b)}>{t("Neu verbinden", "Connect again")}</button>{/if}
        {#if !first}<button class="b" disabled={doing.now} onclick={() => drop(b.id, b.address)}>{t("Trennen", "Disconnect")}</button>{/if}
      </div>
    {/each}
    {#each v.offers as o (o.address)}
      <div class="box"><Icon name="mail" size={18} /><div><b>{o.address}</b><small>{o.kind === "shared" ? t("Gemeinsames Postfach eurer Firma", "A shared mailbox of your company") : t("Dein Postfach in eurer Zelle", "Your mailbox in your cell")}</small></div><button class="b p" disabled={doing.now} onclick={() => own(o.address)}>{t("Verbinden", "Connect")}</button></div>
    {/each}
    {#if other || (!v.mailboxes.length && !v.offers.length)}
      <form onsubmit={(e) => (e.preventDefault(), connect())}>
        <label class="field"><span>{t("Mailadresse", "Email address")}</span><input type="email" required autocomplete="off" bind:value={address} placeholder="hallo@example.com" /></label>
        {#if at?.shut}
          <div class="wide shut">
            <Fault small fault={{ message: at.shut.error, detail: at.shut.detail ?? "", next: at.shut.next ?? "", raw: "", code: "input" }}><button type="button" class="b p" onclick={bringList}>{t("Kundenliste hereinholen", "Bring in a customer list")}</button>{#if other}<button type="button" class="b" onclick={() => (other = false)}>{t("Abbrechen", "Cancel")}</button>{/if}</Fault>
            <p class="mute small">{at.hint}</p>
          </div>
        {:else}
          <label class="field"><span>{t("Passwort", "Password")}</span><input type="password" required autocomplete="off" bind:value={password} /></label>
          {#if at?.hint}<p class="wide small">{at.hint}{#if at.link}{" "}<a class="lk" href={at.link} target="_blank" rel="noreferrer">{t(`Bei ${at.name} öffnen`, `Open it at ${at.name}`)}</a>{/if}</p>{/if}
          <p class="wide mute small">{t("Das Passwort liegt hier verschlüsselt, und keine KI bekommt es zu sehen.", "The password is kept encrypted here, and no AI ever sees it.")}</p>
          {#if servers}
            <label class="field"><span>{t("Server für eingehende Mail (IMAP)", "Server for incoming mail (IMAP)")}</span><input required bind:value={imap} placeholder="imap.example.com" /></label>
            <label class="field"><span>{t("Server für ausgehende Mail (SMTP)", "Server for outgoing mail (SMTP)")}</span><input required bind:value={smtp} placeholder="smtp.example.com" /></label>
          {/if}
          <div class="acts wide"><button class="b p l" disabled={doing.now}>{doing.now ? t("Ich probiere es aus …", "Trying it out …") : t("Verbinden", "Connect")}</button>{#if other}<button type="button" class="b l" onclick={() => (other = false)}>{t("Abbrechen", "Cancel")}</button>{/if}</div>
        {/if}
      </form>
    {:else}<button class="b add" onclick={() => (other = true)}><Icon name="plus" size={14} />{t("Postfach bei einem anderen Anbieter", "Mailbox at another provider")}</button>{/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
    <Readers />
  </div>
{:else}<div class="wait" style:height="80px"></div>{/if}

<style>
  .b1 {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px;
  }
  .box {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px 14px;
  }
  .box div {
    flex: 1;
    display: grid;
    min-width: 200px;
  }
  .box b {
    font-weight: 500;
    overflow-wrap: anywhere;
  }
  small {
    color: var(--mute);
    font-size: var(--t-sm);
  }
  form {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 220px), 1fr));
    gap: 14px;
  }
  .wide {
    grid-column: 1 / -1;
  }
  .shut {
    display: grid;
    gap: 14px;
    padding-top: 4px;
  }
  .add {
    justify-self: start;
    max-width: 100%;
    height: auto;
    min-height: 38px;
    padding-block: 6px;
    text-align: left;
    white-space: normal;
  }
</style>
