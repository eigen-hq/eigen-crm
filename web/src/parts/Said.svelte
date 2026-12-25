<script lang="ts">
  // What somebody from outside wrote, in their own words. It is a stranger's text: shown as it is, never drawn as anything else.
  import { when } from "@cell/app";
  import Avatar from "@cell/app/Avatar.svelte";
  let { name, at, text }: { name: string; at: string; text: string } = $props();
</script>

<div class="said">
  <Avatar name={name || "?"} size={28} />
  <div><small>{name ? `${name}, ` : ""}{when(at)}</small><p>{text}</p></div>
</div>

<style>
  .said {
    display: flex;
    gap: 12px;
  }
  .said > div {
    display: grid;
    gap: 4px;
    padding: 12px 16px;
    border-radius: 4px 18px 18px 18px;
    background: var(--field);
  }
  p {
    line-height: 1.5;
    white-space: pre-line;
    overflow-wrap: anywhere;
    user-select: text;
  }
  small {
    color: var(--mute);
    font-size: var(--t-cap);
  }
</style>
