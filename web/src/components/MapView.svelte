<script lang="ts">
  import { onMount, tick } from 'svelte';
  import L from 'leaflet';
  import 'leaflet/dist/leaflet.css';
  import { formatCoord, osmLink } from '../lib/exif';

  let { lat, lon, alt = null, visible = true }: {
    lat: number;
    lon: number;
    alt?: number | null;
    /** Seitenleiste aufgeklappt: dann hat der Container seine Größe. */
    visible?: boolean;
  } = $props();

  let el = $state<HTMLDivElement>();
  let map: L.Map | undefined;
  let marker: L.CircleMarker | undefined;

  onMount(() => {
    const accent = getComputedStyle(document.documentElement).getPropertyValue('--accent').trim() || '#8fb8d9';
    map = L.map(el!, { zoomControl: true }).setView([lat, lon], 13);
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      attribution: '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>-Mitwirkende',
    }).addTo(map);
    marker = L.circleMarker([lat, lon], {
      radius: 8, color: accent, weight: 2, fillColor: accent, fillOpacity: 0.8,
    }).addTo(map);
    return () => {
      map?.remove();
      map = undefined;
      marker = undefined;
    };
  });

  // Bildwechsel: Karte behalten, nur Ausschnitt und Markierung verschieben.
  $effect(() => {
    const pos: [number, number] = [lat, lon];
    if (!map || !marker) return;
    map.setView(pos, 13);
    marker.setLatLng(pos);
  });

  // Nach dem Aufklappen der Seitenleiste hat der Container erst seine endgültige Größe.
  $effect(() => {
    if (!visible) return;
    tick().then(() => map?.invalidateSize());
    const t = setTimeout(() => map?.invalidateSize(), 220);
    return () => clearTimeout(t);
  });
</script>

<div class="map" bind:this={el}></div>
<p class="coord">
  <a href={osmLink(lat, lon)} target="_blank" rel="noopener">{formatCoord(lat, lon)}</a>{#if alt !== null} · {Math.round(alt)} m{/if}
</p>

<style>
  .map { width: 100%; height: 180px; border-radius: var(--radius); overflow: hidden; background: var(--surface-hi); }
  .coord { margin: 0; font-size: 12px; color: var(--text-dim); font-variant-numeric: tabular-nums; }
  .coord a { color: var(--accent); }
</style>
