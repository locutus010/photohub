<script lang="ts">
  import type { ImageDTO } from '../lib/api';
  import { detailRows } from '../lib/exif';

  let { image }: { image: ImageDTO } = $props();
  const rows = $derived(detailRows(image));
</script>

<dl class="tech">
  {#each rows as r (r.label)}<dt>{r.label}</dt><dd class:err={r.label === 'Fehler'}>{r.value}</dd>{/each}
</dl>

<style>
  .tech { margin: 0; display: grid; grid-template-columns: auto 1fr; gap: 3px 18px; align-content: start;
    font-size: 12px; font-variant-numeric: tabular-nums; }
  dt { color: var(--text-faint); }
  dd { margin: 0; color: var(--text-dim); overflow-wrap: anywhere; }
  dd.err { color: var(--warn); }
</style>
