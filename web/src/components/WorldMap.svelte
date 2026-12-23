<script lang="ts">
  import { onMount } from 'svelte';
  import L from 'leaflet';
  import 'leaflet/dist/leaflet.css';
  import { MarkerClusterGroup } from 'leaflet.markercluster';
  import { listPoints, thumbUrl, type ImageQuery, type MapPoint } from '../lib/api';
  import { addBaseMap, MAX_ZOOM } from '../lib/basemap';
  import { isQuarter, turned } from '../lib/rotation';

  let { query, version = 0, onopen, oncount }: {
    /** Filter der Ansicht; ändern sie sich, zeigt die Karte wieder alle Pins. */
    query: ImageQuery;
    /** Wird erhöht, wenn sich der Bestand geändert hat: Pins neu laden, Ausschnitt behalten. */
    version?: number;
    onopen: (id: number) => void;
    /** Zahl der Bilder mit Ort und aller Bilder der Ansicht; null, solange geladen wird. */
    oncount: (count: { located: number; total: number } | null) => void;
  } = $props();

  let el = $state<HTMLDivElement>();
  let map: L.Map | undefined;
  let pins: L.Layer | undefined;
  let phase = $state<'loading' | 'ready' | 'empty' | 'unlocated' | 'error'>('loading');
  let error = $state('');

  const pin = L.divIcon({
    className: 'ph-pin', iconSize: [28, 36], iconAnchor: [14, 35],
    html: '<svg viewBox="0 0 28 36" width="28" height="36" aria-hidden="true"><path d="M14 1.5A12 12 0 0 0 2 13.5C2 22.6 14 34.5 14 34.5S26 22.6 26 13.5A12 12 0 0 0 14 1.5z"/><circle cx="14" cy="13.5" r="4.5"/></svg>',
  });

  function clusterIcon(n: number) {
    const size = n < 10 ? 34 : n < 100 ? 40 : n < 1000 ? 48 : 56;
    return L.divIcon({ className: 'ph-cluster', iconSize: [size, size], html: `<span>${n.toLocaleString('de')}</span>` });
  }

  // Eine Vorschau für alle Pins; sie erscheint beim Darüberfahren oder mit dem Tastaturfokus.
  const PREVIEW = 200;
  const tip = L.tooltip({ direction: 'top', offset: [0, -34], opacity: 1, className: 'ph-preview' });
  function preview(p: MapPoint, at: L.LatLng) {
    if (!map) return;
    const box = document.createElement('div');
    const s = turned({ w: p.width || 4, h: p.height || 3 }, p.rotation);
    const f = PREVIEW / Math.max(s.w, s.h);
    const w = Math.round(s.w * f), h = Math.round(s.h * f);
    const frame = document.createElement('div');
    frame.className = 'frame';
    // Die Größe steht vor dem Laden fest, sonst säße die Vorschau danach falsch.
    frame.style.cssText = `width:${w}px;height:${h}px`;
    const img = document.createElement('img');
    img.alt = '';
    const quarter = isQuarter(p.rotation);
    img.style.cssText = `width:${quarter ? h : w}px;height:${quarter ? w : h}px;rotate:${p.rotation}deg`;
    img.onerror = () => img.remove(); // Vorschau noch nicht fertig: nur der Name
    img.src = thumbUrl(p.id);
    frame.append(img);
    const name = document.createElement('p');
    name.style.maxWidth = `${Math.max(w, 120)}px`;
    name.textContent = p.name;
    box.append(frame, name);
    tip.setLatLng(at).setContent(box);
    // Nahe am oberen Rand klappt die Vorschau nach unten.
    const below = map.latLngToContainerPoint(at).y < h + 90;
    tip.options.direction = below ? 'bottom' : 'top';
    tip.options.offset = below ? [0, 6] : [0, -34];
    tip.openOn(map);
  }
  const hidePreview = () => void tip.remove();

  function marker(p: MapPoint): L.Marker {
    const m = L.marker([p.lat, p.lon], { icon: pin });
    m.on('click', () => { hidePreview(); onopen(p.id); });
    const show = () => preview(p, m.getLatLng()); // aufgefächerte Pins stehen neben ihrem Ort
    m.on('mouseover', show);
    m.on('mouseout remove', hidePreview);
    m.on('add', () => {
      const e = m.getElement();
      e?.setAttribute('aria-label', p.name);
      e?.addEventListener('focus', () => { if (e.matches(':focus-visible')) show(); });
      e?.addEventListener('blur', hidePreview);
    });
    return m;
  }

  function draw(points: MapPoint[], fit: boolean) {
    if (!map) return;
    hidePreview();
    pins?.remove();
    const group = new MarkerClusterGroup<L.Marker>({
      maxClusterRadius: 60,
      showCoverageOnHover: false,
      spiderLegPolylineOptions: { color: '#0c1218', weight: 1.5, opacity: 0.7 },
      iconCreateFunction: (c) => clusterIcon(c.getChildCount()),
      clusterLabel: (c) => `${c.getChildCount()} Bilder`,
    });
    group.addLayers(points.map(marker));
    if (fit && points.length) {
      map.fitBounds(L.latLngBounds(points.map((p) => [p.lat, p.lon])), { padding: [48, 48], maxZoom: 14, animate: false });
    }
    // Die Typen von markercluster 2 sind für Leaflet 2 geschrieben; zur Laufzeit ist es ein Layer von 1.9.
    pins = (group as unknown as L.Layer).addTo(map);
  }

  let seq = 0;
  async function load(q: ImageQuery, fit: boolean) {
    const mine = ++seq;
    if (fit) {
      phase = 'loading';
      oncount(null);
    }
    try {
      const r = await listPoints(q);
      if (mine !== seq || !map) return;
      draw(r.points, fit);
      phase = r.points.length ? 'ready' : r.total ? 'unlocated' : 'empty';
      oncount({ located: r.points.length, total: r.total });
    } catch (err) {
      if (mine !== seq || !fit) return; // beim stillen Neuladen bleiben die bisherigen Pins
      pins?.remove();
      phase = 'error';
      error = err instanceof Error ? err.message : 'Fehler beim Laden';
    }
  }

  onMount(() => {
    map = L.map(el!, { minZoom: 1, maxZoom: MAX_ZOOM, worldCopyJump: true }).setView([25, 10], 2);
    addBaseMap(map);
    const ro = new ResizeObserver(() => map?.invalidateSize());
    ro.observe(el!);
    return () => {
      seq++;
      ro.disconnect();
      map?.remove();
      map = undefined;
    };
  });

  // Läuft nach onMount zuerst mit der Anfangsabfrage. Der Schlüssel hält Bildwechsel heraus, die
  // die Route ändern, aber nicht die Filter.
  const key = $derived(JSON.stringify(query));
  let shownKey: string | null = null;
  $effect(() => {
    void version;
    const fit = key !== shownKey;
    shownKey = key;
    load(JSON.parse(key), fit);
  });
</script>

<div class="world">
  <div class="map" bind:this={el} role="application" aria-label="Weltkarte der Aufnahmeorte"></div>
  {#if phase !== 'ready'}
    <p class="note" class:err={phase === 'error'} role={phase === 'error' ? 'alert' : 'status'}>
      {#if phase === 'loading'}Lädt …
      {:else if phase === 'empty'}Keine Bilder gefunden. Passe Suche oder Filter an.
      {:else if phase === 'unlocated'}Keines dieser Bilder hat eine Ortsangabe.
      {:else}{error} <button type="button" onclick={() => load(JSON.parse(key), true)}>Erneut versuchen</button>{/if}
    </p>
  {/if}
</div>

<style>
  /* Eigener Stapelkontext: Leaflet nutzt z-index bis 1000 und läge sonst über der Bildansicht. */
  .world { position: relative; isolation: isolate; flex: 1 1 auto; min-height: 320px; }
  .map { position: absolute; inset: 0; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface-hi); }
  .note { position: absolute; left: 50%; top: 16px; transform: translateX(-50%); z-index: 1000; margin: 0; padding: 8px 16px;
    border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); color: var(--text-dim); }
  .note.err { color: var(--danger); }
  .note button { margin-left: 8px; background: var(--surface-hi); border: 1px solid var(--line); border-radius: var(--radius); padding: 3px 10px; }
  .map :global(.ph-preview) { padding: 6px; border: 1px solid var(--accent); border-radius: var(--radius); background: var(--surface);
    color: var(--text); box-shadow: 0 6px 24px rgb(0 0 0 / 0.5); }
  .map :global(.ph-preview::before) { display: none; }
  .map :global(.ph-preview .frame) { position: relative; overflow: hidden; margin: 0 auto; border-radius: 3px; background: var(--surface-hi); }
  .map :global(.ph-preview img) { position: absolute; left: 50%; top: 50%; translate: -50% -50%; object-fit: cover; }
  .map :global(.ph-preview p) { margin: 4px auto 0; font: 12px/1.4 var(--font); text-align: center; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .map :global(.ph-pin svg) { display: block; fill: var(--accent-ink); stroke: var(--accent); stroke-width: 1.5; }
  .map :global(.ph-pin circle) { fill: var(--accent); stroke: none; }
  .map :global(.ph-pin:hover svg) { fill: #2a4358; }
  .map :global(.ph-cluster) { display: grid; place-items: center; border-radius: 50%; background: var(--accent-ink);
    border: 2px solid var(--accent); box-shadow: 0 0 0 4px rgb(12 18 24 / 0.3); color: var(--accent);
    font-size: 13px; font-weight: 600; font-variant-numeric: tabular-nums; }
  .map :global(.ph-cluster:hover) { background: #2a4358; }
</style>
