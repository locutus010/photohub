<script lang="ts">
  let { onclick }: { onclick: (e: MouseEvent) => void } = $props();
</script>

<button type="button" class="turn" aria-label="Nach rechts drehen" title="Nach rechts drehen"
  onclick={(e) => { e.stopPropagation(); onclick(e); }}>
  <svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true"><path d="M19.5 12a7.5 7.5 0 1 1-2.3-5.4L20 9.2M20 4v5.2h-5.2" /></svg>
</button>

<style>
  .turn { background: none; border: 0; padding: 2px; line-height: 0; color: var(--text-faint); }
  .turn:hover { color: var(--text-dim); }
  .turn svg { fill: none; stroke: currentColor; stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; }
</style>
