<script lang="ts">
  import { onMount } from 'svelte';
  import { getPlaces, getTags, triggerScan, type TagCount } from '../lib/api';
  import { placeOptions, type PlaceOption } from '../lib/places';
  import { modeChange, navigate, route, type Mode, type Sort } from '../lib/route';
  import { showToast } from '../lib/toast';

  let { total, located = null, onslideshow }: {
    total: number | null;
    /** Auf der Karte: wie viele der Bilder einen Ort haben. */
    located?: number | null;
    onslideshow?: () => void;
  } = $props();
  let search = $state('');
  let tags = $state<TagCount[]>([]);
  let places = $state<PlaceOption[]>([]);
  let timer: ReturnType<typeof setTimeout>;

  const sorts: { value: Sort; label: string }[] = [
    { value: 'name', label: 'Name' },
    { value: 'taken', label: 'Aufnahmedatum' },
    { value: 'date', label: 'Dateidatum' },
    { value: 'rating', label: 'Bewertung' },
    { value: 'viewed', label: 'Zuletzt angesehen' },
  ];

  const modes = $derived<{ value: Mode; label: string }[]>([
    { value: 'grid', label: 'Raster' },
    { value: 'timeline', label: 'Zeitleiste' },
    ...($route.view.kind === 'folder' ? [] : [{ value: 'map' as const, label: 'Karte' }]),
  ]);

  /** Lädt Tags und Orte neu (z. B. nach einer Änderung in der Bildansicht oder einem Scan). */
  export function reloadFilters() {
    getPlaces().then((p) => (places = placeOptions(p))).catch(() => { /* Filter bleibt wie er ist */ });
    getTags().then((t) => (tags = t)).catch(() => { /* Filter bleibt wie er ist */ });
  }

  onMount(() => {
    reloadFilters();
    return () => clearTimeout(timer);
  });

  $effect(() => { search = $route.q; });

  function onsearch() {
    clearTimeout(timer);
    // Der erste Buchstabe erzeugt einen Verlaufseintrag, weitere ersetzen ihn.
    timer = setTimeout(() => navigate({ q: search.trim(), image: null }, $route.q !== ''), 250);
  }

  async function rescan() {
    try {
      await triggerScan();
      showToast('Einlesen gestartet.');
    } catch {
      showToast('Einlesen konnte nicht gestartet werden.');
    }
  }
</script>

<div class="bar" role="search">
  <div class="mode" role="group" aria-label="Darstellung">
    {#each modes as m (m.value)}
      <button type="button" aria-pressed={$route.mode === m.value} onclick={() => navigate(modeChange($route, m.value))}>{m.label}</button>
    {/each}
  </div>
  <input class="search" type="search" placeholder={$route.view.kind === 'folder' ? 'In diesem Ordner suchen …'
    : $route.view.kind === 'album' ? 'In diesem Album suchen …' : 'Alle Ordner durchsuchen …'} aria-label="Suchen"
    bind:value={search} oninput={onsearch} />
  <select aria-label="Tag" value={$route.tag} onchange={(e) => navigate({ tag: e.currentTarget.value, image: null })}>
    <option value="">Alle Tags</option>
    {#each tags as t (t.name)}<option value={t.name}>{t.name} ({t.count})</option>{/each}
    {#if $route.tag && !tags.some((t) => t.name === $route.tag)}<option value={$route.tag}>{$route.tag}</option>{/if}
  </select>
  {#if places.length || $route.place}
    <select class="place" aria-label="Ort" value={$route.place} onchange={(e) => navigate({ place: e.currentTarget.value, image: null })}>
      <option value="">Alle Orte</option>
      {#each places as p (p.value)}<option value={p.value}>{p.label}</option>{/each}
      {#if $route.place && !places.some((p) => p.value === $route.place)}<option value={$route.place}>{$route.place}</option>{/if}
    </select>
  {/if}
  <select aria-label="Mindestbewertung" value={String($route.minRating)}
    onchange={(e) => navigate({ minRating: Number(e.currentTarget.value), image: null })}>
    <option value="0">Jede Bewertung</option>
    {#each [1, 2, 3, 4, 5] as n (n)}<option value={String(n)}>ab {n} {n === 1 ? 'Stern' : 'Sternen'}</option>{/each}
  </select>
  {#if $route.mode !== 'timeline'}
    <select aria-label="Sortierung" value={$route.sort}
      onchange={(e) => navigate({ sort: e.currentTarget.value as Sort, image: null })}>
      {#each sorts as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
    </select>
  {/if}
  <button type="button" class="dir" aria-label={$route.order === 'asc' ? 'Aufsteigend' : 'Absteigend'}
    title={$route.order === 'asc' ? 'Aufsteigend' : 'Absteigend'}
    onclick={() => navigate({ order: $route.order === 'asc' ? 'desc' : 'asc', image: null })}>
    {$route.order === 'asc' ? '↑' : '↓'}
  </button>
  <button type="button" class="show" onclick={() => onslideshow?.()}>▶ Diashow</button>
  <button type="button" class="scan" onclick={rescan}>Neu einlesen</button>
  {#if total !== null}<span class="count">{#if located !== null}{located} von {total} mit Ort{:else}{total} {total === 1 ? 'Bild' : 'Bilder'}{/if}</span>{/if}
</div>

<style>
  .bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-bottom: 20px; }
  .search { flex: 1 1 220px; max-width: 360px; }
  input, select, button { background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius);
    padding: 6px 10px; color: var(--text); }
  input:focus, select:focus { border-color: var(--accent); outline: none; }
  button:hover, select:hover { background: var(--surface-hi); }
  .mode { display: inline-flex; }
  .mode button { color: var(--text-dim); }
  .mode button:first-child:first-child { border-radius: var(--radius) 0 0 var(--radius); }
  .mode button { border-radius: 0; }
  .mode button + button { border-left: 0; }
  .mode button:last-child { border-radius: 0 var(--radius) var(--radius) 0; }
  .mode button[aria-pressed='true'] { background: var(--surface-hi); color: var(--accent); }
  .place { max-width: 200px; }
  .dir { padding: 6px 10px; }
  .show { color: var(--accent); }
  .scan { color: var(--text-dim); }
  .count { margin-left: auto; color: var(--text-faint); font-size: 13px; }
</style>
