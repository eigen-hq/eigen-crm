<script lang="ts">
  // A phone number one can tap, wherever it stands. The page asks afterwards
  // what came of the call.
  import type { Snippet } from "svelte";
  import { calls, tel } from "../calls.svelte";
  let { phone, companyId, company, who = "", class: cls = "lk", label, card, after, children }: { phone: string; companyId: number; company: string; who?: string; class?: string; label?: string; /** The prepared step it is made for. */ card?: number; /** Once it rings, such as closing what lies over the page. */ after?: () => void; children?: Snippet } = $props();
</script>

<a class={cls} href={tel(phone)} aria-label={label} onclick={() => (calls.dial({ companyId, company, who, phone, card }), after && setTimeout(after))}>{#if children}{@render children()}{:else}{phone}{/if}</a>
