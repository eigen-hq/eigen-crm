<script lang="ts">
  // Whose mail comes in, and connecting one: the cell's own with a click,
  // any other with its address and password.
  import { ago, data, Doing, t, tell } from "@cell/app";
  import Fault from "@cell/app/Fault.svelte";
  import Icon from "@cell/ui/Icon.svelte";
  import { api, some, type Boxes } from "../api";
  let { first = false }: { first?: boolean } = $props();
  const all = data(() => api.listMailboxes(), ["mailbox", "x_box"]);
  const v = $derived(all.value);
  let other = $state(false), address = $state(""), password = $state(""), servers = $state(false);
  let imap = $state(""), smtp = $state("");
  const doing = new Doing();
  const own = (address: string) => doing.do(async () => void (await api.connectCellMailbox({ address })), true);
  // One of the cell needs no password: its person is signed in, or it is shared with us.
  const again = (b: Boxes["mailboxes"][number]) => (b.kind === "other" ? void ((other = true), (address = b.address)) : void own(b.kind === "shared" ? b.address : ""));
  const says = (b: Boxes["mailboxes"][number]) =>
    b.state === "rests"
      ? t("Ruht, solange das Konto dieses Menschen gesperrt ist.", "Rests as long as this person's account is locked.")
      : b.state === "trouble"
        ? b.fault || t("Ich komme gerade nicht hinein.", "I cannot get in right now.")
        : b.state === "first"
          ? t(`Ich lese die letzten drei Monate, ${some(b.seen, "Mail", "Mails")} bisher.`, `I am reading the last three months, ${some(b.seen, "mail", "mails")} so far.`)
          : t(`${some(b.seen, "Mail", "Mails")} angesehen${b.lookedAt ? `, zuletzt ${ago(b.lookedAt)}` : ""}`, `${some(b.seen, "mail", "mails")} looked at${b.lookedAt ? `, last ${ago(b.lookedAt)}` : ""}`);
  const connect = () =>
    doing.do(async () => {
      try {
        await api.connectMailbox({ address, password, ...(servers ? { imap: { host: imap, port: 0, tls: "" }, smtp: { host: smtp, port: 0, tls: "" } } : {}) });
        address = password = "";
        other = false;
      } catch (e) {
        // Not found by itself, or it is not where one would look: then someone says where.
        if (["mailbox-unknown", "mailbox-away"].includes((e as { code?: string }).code ?? "")) servers = true;
        throw e;
      }
    }, true);
  const drop = (id: number, a: string) => doing.do(async () => (await api.disconnectMailbox({ id }), tell(t(`${a} ist getrennt. Was schon da ist, bleibt.`, `${a} is disconnected. What is already here stays.`))));
</script>

{#if all.fault && !v}<Fault fault={all.fault} again={all.again} small />
{:else if v}
  <div class="b1">
    {#each v.mailboxes as b (b.id)}
      <div class="box">
        <Icon name="mail" size={18} />
        <div><b>{b.address}</b><small>{says(b)}</small></div>
        {#if b.state === "trouble"}<button class="b" disabled={doing.now} onclick={() => again(b)}>{t("Neu verbinden", "Connect again")}</button>{/if}
        {#if !first}<button class="b" disabled={doing.now} onclick={() => drop(b.id, b.address)}>{t("Trennen", "Disconnect")}</button>{/if}
      </div>
    {/each}
    {#each v.offers as o (o.address)}
      <div class="box"><Icon name="mail" size={18} /><div><b>{o.address}</b><small>{o.kind === "shared" ? t("Gemeinsames Postfach eurer Firma", "A shared mailbox of your company") : t("Dein Postfach in eurer Zelle", "Your mailbox in your cell")}</small></div><button class="b p" disabled={doing.now} onclick={() => own(o.address)}>{t("Verbinden", "Connect")}</button></div>
    {/each}
    {#if other || (!v.mailboxes.length && !v.offers.length)}
      <form onsubmit={(e) => (e.preventDefault(), connect())}>
        <label class="field"><span>{t("Mailadresse", "Mail address")}</span><input type="email" required autocomplete="off" bind:value={address} placeholder="hallo@example.com" /></label>
        <label class="field"><span>{t("Passwort", "Password")}</span><input type="password" required autocomplete="off" bind:value={password} /></label>
        <p class="wide mute small">{t("Bei Google, Apple und einigen anderen brauchst du ein App-Passwort. Du legst es dort in den Sicherheitseinstellungen an. Es liegt hier verschlüsselt, und keine KI bekommt es zu sehen.", "With Google, Apple and some others you need an app password. You create it there in the security settings. It is kept encrypted here, and no AI gets to see it.")}</p>
        {#if servers}
          <label class="field"><span>{t("Server für eingehende Mail (IMAP)", "Server for incoming mail (IMAP)")}</span><input required bind:value={imap} placeholder="imap.example.com" /></label>
          <label class="field"><span>{t("Server für ausgehende Mail (SMTP)", "Server for outgoing mail (SMTP)")}</span><input required bind:value={smtp} placeholder="smtp.example.com" /></label>
        {/if}
        <div class="acts wide"><button class="b p l" disabled={doing.now}>{doing.now ? t("Ich probiere es aus …", "Trying it out …") : t("Verbinden", "Connect")}</button>{#if other}<button type="button" class="b l" onclick={() => (other = false)}>{t("Abbrechen", "Cancel")}</button>{/if}</div>
      </form>
    {:else}<button class="b add" onclick={() => (other = true)}><Icon name="plus" size={14} />{t("Postfach bei einem anderen Anbieter", "Mailbox at another provider")}</button>{/if}
    {#if doing.fault}<Fault fault={doing.fault} small />{/if}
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
