<script lang="ts">
  import { onMount } from 'svelte';
  import { getTags, type BatchChange } from '../lib/api';
  import { albums } from '../lib/albums';
  import AlbumName from './AlbumName.svelte';
  import RotateButton from './RotateButton.svelte';

  let { count, busy, album, height = $bindable(0), onall, onclear, onchange, onnewalbum }: {
    count: number;
    /** Eine Änderung läuft: Bedienelemente gesperrt. */
    busy: boolean;
    /** Das gezeigte Album; null = eine andere Ansicht. */
    album: number | null;
    /** Höhe der Leiste; schmal bricht sie auf mehrere Zeilen um. */
    height?: number;
    onall: () => void;
    onclear: () => void;
    onchange: (change: BatchChange) => void;
    /** Legt ein Album mit der Auswahl an; false = nicht gelungen. */
    onnewalbum: (name: string) => Promise<boolean>;
  } = $props();
  let tag = $state('');
  let naming = $state(false);
  let known = $state<string[]>([]);

  onMount(async () => {
    try {
      known = (await getTags()).map((t) => t.name);
    } catch { /* ohne Vorschläge weiter */ }
  });

  function pickAlbum(value: string) {
    if (value === 'new') naming = true;
    else onchange({ addAlbum: Number(value) });
  }
  async function saveAlbum(name: string) {
    const ok = await onnewalbum(name);
    if (ok) naming = false;
    return ok;
  }

  function changeTag(kind: 'addTags' | 'removeTags') {
    const t = tag.trim();
    if (!t) return;
    tag = '';
    // Schreibweise eines vorhandenen Tags übernehmen.
    onchange({ [kind]: [known.find((k) => k.toLowerCase() === t.toLowerCase()) ?? t] });
  }
</script>

<div class="bar" bind:offsetHeight={height} role="toolbar" aria-label="Auswahl bearbeiten">
  <span class="count" aria-live="polite">{count.toLocaleString('de')} ausgewählt</span>
  <button type="button" disabled={busy} onclick={onall}>Alle auswählen</button>
  <select aria-label="Bewertung setzen" disabled={busy} value=""
    onchange={(e) => { const v = e.currentTarget.value; e.currentTarget.value = ''; onchange({ rating: Number(v) }); }}>
    <option value="" disabled hidden>Bewerten …</option>
    {#each [5, 4, 3, 2, 1] as n (n)}<option value={String(n)}>{'★'.repeat(n)}</option>{/each}
    <option value="0">Keine Sterne</option>
  </select>
  <span class="group">
    <button type="button" disabled={busy} onclick={() => onchange({ favorite: true })}>Favorit</button>
    <button type="button" disabled={busy} onclick={() => onchange({ favorite: false })}>Kein Favorit</button>
  </span>
  <span class="turn" inert={busy}><RotateButton onclick={() => onchange({ turn: 90 })} /></span>
  <span class="group">
    <input type="text" bind:value={tag} list="selection-tags" placeholder="Tag" aria-label="Tag für die Auswahl"
      autocomplete="off" disabled={busy}
      onkeydown={(e) => { if (e.key === 'Enter') { e.preventDefault(); changeTag('addTags'); } }} />
    <button type="button" disabled={busy || !tag.trim()} onclick={() => changeTag('addTags')}>Hinzufügen</button>
    <button type="button" disabled={busy || !tag.trim()} onclick={() => changeTag('removeTags')}>Entfernen</button>
  </span>
  <datalist id="selection-tags">{#each known as t (t)}<option value={t}></option>{/each}</datalist>
  {#if naming}
    <AlbumName label="Name des neuen Albums" onsave={saveAlbum} oncancel={() => (naming = false)} />
  {:else}
    <select class="album" aria-label="Zu Album hinzufügen" disabled={busy} value=""
      onchange={(e) => { const v = e.currentTarget.value; e.currentTarget.value = ''; pickAlbum(v); }}>
      <option value="" disabled hidden>Zu Album …</option>
      <option value="new">Neues Album …</option>
      {#each ($albums ?? []).filter((a) => a.id !== album) as a (a.id)}<option value={String(a.id)}>{a.name}</option>{/each}
    </select>
  {/if}
  {#if album !== null}
    <button type="button" disabled={busy} onclick={() => onchange({ removeAlbum: album })}>Aus Album entfernen</button>
  {/if}
  <button type="button" class="clear" onclick={onclear} title="Auswahl aufheben (Esc)">Aufheben</button>
</div>

<style>
  .bar { position: fixed; left: 50%; bottom: 16px; transform: translateX(-50%); z-index: 30; display: flex; flex-wrap: wrap;
    align-items: center; gap: 8px; width: max-content; max-width: calc(100vw - 24px); padding: 8px 12px;
    background: var(--surface); border: 1px solid var(--accent); border-radius: var(--radius); box-shadow: 0 6px 24px rgb(0 0 0 / 0.5); }
  .count { font-weight: 600; color: var(--accent); font-variant-numeric: tabular-nums; margin-right: 4px; }
  button, select, input { background: var(--surface-hi); border: 1px solid var(--line); border-radius: var(--radius); padding: 5px 10px;
    color: var(--text); }
  button:hover:not(:disabled) { border-color: var(--text-faint); }
  button:disabled { color: var(--text-faint); cursor: default; }
  input { width: 130px; }
  input:focus, select:focus { border-color: var(--accent); outline: none; }
  .group { display: inline-flex; }
  .group > * { border-radius: 0; margin-left: -1px; }
  .group > :first-child { border-radius: var(--radius) 0 0 var(--radius); margin-left: 0; }
  .group > :last-child { border-radius: 0 var(--radius) var(--radius) 0; }
  .turn { display: inline-flex; padding: 0 4px; }
  .turn :global(button) { color: var(--text); }
  .album { max-width: 200px; }
  .clear { color: var(--text-dim); }
</style>
