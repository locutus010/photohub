<script lang="ts">
  import { onDestroy, onMount, untrack } from 'svelte';
  import { fileUrl, getImage, markViewed, patchImage, putTags, type ImageDTO } from '../lib/api';
  import { neighborId, positionOf } from '../lib/navigation';
  import { navigate } from '../lib/route';
  import { optimisticField } from '../lib/optimistic';
  import { inOrder, isQuarter, knownRotation, nextRotation, turned, type IdList, type Rotation } from '../lib/rotation';
  import { placeLabel } from '../lib/places';
  import { showToast } from '../lib/toast';
  import { fitState, pan, toggleZoom, wheel, type ZoomState } from '../lib/zoom';
  import Stars from './Stars.svelte';
  import FavoriteButton from './FavoriteButton.svelte';
  import TagEditor from './TagEditor.svelte';
  import ExifDetails from './ExifDetails.svelte';
  import MapView from './MapView.svelte';

  let { id, items, loadIds, listVersion = 0, onclose, onslideshow, onrotated, fromSlideshow = false }: {
    id: number;
    /** Geladene Galerie-Einträge; nur Ersatz, falls die ID-Liste nicht geladen werden kann. */
    items: { id: number; rotation: Rotation }[];
    /** Alle IDs der aktuellen Ansicht in Anzeigereihenfolge samt Drehungen. */
    loadIds: () => Promise<IdList>;
    /** Wird erhöht, wenn sich der Bestand geändert hat: die ID-Liste wird neu geladen. */
    listVersion?: number;
    onclose: () => void;
    /** Leertaste: Diashow ab diesem Bild. */
    onslideshow?: (startId: number) => void;
    /** Das Bild wurde gedreht (oder die Drehung zurückgenommen, weil das Speichern scheiterte). */
    onrotated?: (id: number, rotation: Rotation) => void;
    /** Das aktuelle Bild stammt aus einer Diashow und wird nicht als angesehen gemeldet. */
    fromSlideshow?: boolean;
  } = $props();

  let image = $state<ImageDTO | null>(null);
  let imgError = $state(false);
  let dataFailed = $state(false);
  // Seitenleiste mit Bewertung, Tags und Details; der Zustand bleibt über Bilder hinweg erhalten.
  const PANEL_KEY = 'ph.viewerPanel';
  let panelOpen = $state(localStorage.getItem(PANEL_KEY) === '1');
  function togglePanel() {
    panelOpen = !panelOpen;
    localStorage.setItem(PANEL_KEY, panelOpen ? '1' : '0');
  }
  let dialog = $state<HTMLElement>();
  let stage = $state<HTMLElement>();
  let img = $state<HTMLImageElement>();

  let rating = $state(0);
  let favorite = $state(false);
  let tags = $state<string[]>([]);

  const opener = document.activeElement as HTMLElement | null;
  let destroyed = false;

  const failed = () => showToast('Änderung konnte nicht gespeichert werden.');
  // Je Bild neu, damit der Zustand einer laufenden Änderung nicht auf das nächste Bild übergeht.
  const setRating = $derived(optimisticField(() => rating, (v) => (rating = v), (v) => patchImage(id, { rating: v }), failed));
  const setFavorite = $derived(optimisticField(() => favorite, (v) => (favorite = v), (v) => patchImage(id, { favorite: v }), failed));
  const setTags = $derived(optimisticField(() => tags, (v) => (tags = v), (v) => putTags(id, v), failed));

  // Reihenfolge über alle Bilder hinweg; die Drehung gehört fest zum Bild, bei dem geklickt wurde.
  const saveRotation = inOrder((v: { id: number; rotation: Rotation }) => patchImage(v.id, { rotation: v.rotation }));
  function showRotation(target: number, v: Rotation) {
    if (image?.id === target) image = { ...image, rotation: v };
    if (list) list = { ...list, rotations: { ...list.rotations, [target]: v } };
    if (target === id) zoom = fitState();
    onrotated?.(target, v);
  }
  const setRotation = $derived.by(() => {
    const target = id;
    return optimisticField(() => rotation ?? 0, (v: Rotation) => showRotation(target, v),
      (v) => saveRotation({ id: target, rotation: v }), failed);
  });
  const rotate = () => { if (rotation !== null && !imgError) setRotation(nextRotation(rotation)); };

  // Beim Öffnen eines Bildes: Daten laden, einmal als angesehen melden.
  let viewedId: number | null = null;
  let loadSeq = 0;
  $effect(() => {
    const cur = id;
    const seq = ++loadSeq;
    // image bleibt stehen, bis die neuen Daten da sind (die Karte bleibt so gemountet).
    imgError = false;
    dataFailed = false;
    zoom = fitState();
    if (viewedId !== cur) {
      viewedId = cur;
      if (!fromSlideshow) markViewed(cur).catch(() => { /* nicht kritisch */ });
    }
    getImage(cur).then((v) => {
      if (destroyed || seq !== loadSeq) return;
      image = v;
      rating = v.rating;
      favorite = v.favorite;
      tags = v.tags ?? [];
    }).catch(() => {
      // Bild bleibt sichtbar; die Seitenleiste zeigt nicht die Daten des vorigen Bildes.
      if (destroyed || seq !== loadSeq) return;
      image = null;
      dataFailed = true;
    });
  });

  // Geblättert wird in der ID-Liste der Ansicht, nicht in den geladenen Galerie-Einträgen:
  // ein Bild tief in der Liste braucht so kein Nachladen der Galerie. Ein Bild, das nicht in
  // der Liste steht (alte Adresse, herausgefiltert), wird gezeigt; Blättern endet dann dort.
  let list = $state.raw<IdList | null>(null);
  const ids = $derived(list?.ids ?? null);
  let listPromise: Promise<IdList> = Promise.resolve({ ids: [], rotations: {} });
  $effect(() => {
    void listVersion;
    // untrack: loadIds liest die Route, die sich mit jedem Bild ändert.
    const p = untrack(() => loadIds()).catch(() => untrack(() => ({
      ids: items.map((it) => it.id),
      rotations: Object.fromEntries(items.map((it) => [it.id, it.rotation])),
    })));
    listPromise = p;
    p.then((v) => { if (listPromise === p && !destroyed) list = v; });
  });
  // Solange die Drehung unbekannt ist, bleibt das Bild verborgen, statt kurz falsch herum zu stehen.
  const rotation = $derived(knownRotation({ id, image, items, list, failed: dataFailed }));
  const pos = $derived(ids ? positionOf(ids, id) : null);
  const hasPrev = $derived(!!pos && pos.index > 0);
  const hasNext = $derived(!!pos && pos.index < pos.total - 1);

  // Die direkten Nachbarn werden vorab geladen.
  const preloaded: HTMLImageElement[] = [];
  $effect(() => {
    preloaded.length = 0;
    if (!ids) return;
    for (const dir of [1, -1] as const) {
      const n = neighborId(ids, id, dir);
      if (n !== null) {
        const p = new Image();
        p.src = fileUrl(n);
        preloaded.push(p);
      }
    }
  });

  let busy = false;
  async function go(dir: 1 | -1) {
    if (busy) return;
    busy = true;
    try {
      const n = neighborId(ids ?? (await listPromise).ids, id, dir);
      // Ersetzen statt anfügen: „Zurück“ führt aus der Ansicht, nicht zum vorigen Bild.
      if (n !== null && !destroyed) navigate({ image: n }, true);
    } finally {
      busy = false;
    }
  }

  onMount(() => dialog?.focus());
  onDestroy(() => {
    destroyed = true;
    if (opener?.isConnected) opener.focus({ preventScroll: true });
  });

  function isTyping(t: EventTarget | null): boolean {
    return t instanceof HTMLElement && !!t.closest('input, textarea, select, [contenteditable]:not([contenteditable="false"])');
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey || isTyping(e.target)) return;
    switch (e.key) {
      case 'Escape':
        if (document.fullscreenElement) return; // der Browser verlässt den Vollbildmodus selbst
        if (panelOpen) togglePanel();
        else onclose();
        break;
      case 'i':
      case 'I':
        togglePanel();
        break;
      case 'r':
      case 'R':
        rotate();
        break;
      case 'ArrowLeft':
        go(-1);
        break;
      case 'ArrowRight':
        go(1);
        break;
      case 'f':
      case 'F':
        if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
        else dialog?.requestFullscreen().catch(() => {});
        break;
      case ' ':
        if (e.target instanceof HTMLButtonElement) return; // Leertaste löst den Knopf aus
        onslideshow?.(id);
        break;
      default:
        return;
    }
    e.preventDefault();
  }

  // --- Zoom und Verschieben ---
  let zoom = $state<ZoomState>(fitState());
  // Maße des Bildes, wie es gedreht auf der Bühne steht.
  const natural = () => turned({ w: img?.naturalWidth || 1, h: img?.naturalHeight || 1 }, rotation ?? 0);
  const fitted = () => turned({ w: img?.clientWidth || 1, h: img?.clientHeight || 1 }, rotation ?? 0);
  const viewport = () => ({ w: stage?.clientWidth || 1, h: stage?.clientHeight || 1 });
  /** Zeigerposition relativ zur Mitte der Bühne. */
  function rel(e: { clientX: number; clientY: number }) {
    const r = stage!.getBoundingClientRect();
    return { x: e.clientX - r.left - r.width / 2, y: e.clientY - r.top - r.height / 2 };
  }
  const clamp = (z: ZoomState) => pan(z, 0, 0, natural(), fitted(), viewport());

  let drag: { x: number; y: number; moved: number } | null = null;
  function onpointerdown(e: PointerEvent) {
    if (e.button !== 0 || imgError) return;
    drag = { x: e.clientX, y: e.clientY, moved: 0 };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  }
  function onpointermove(e: PointerEvent) {
    if (!drag) return;
    const dx = e.clientX - drag.x, dy = e.clientY - drag.y;
    drag.x = e.clientX;
    drag.y = e.clientY;
    drag.moved += Math.abs(dx) + Math.abs(dy);
    if (zoom.scale > 1 && drag.moved > 3) zoom = pan(zoom, dx, dy, natural(), fitted(), viewport());
  }
  function onpointerup(e: PointerEvent) {
    const d = drag;
    drag = null;
    if (d && d.moved <= 3) zoom = clamp(toggleZoom(zoom, natural(), fitted(), rel(e)));
  }

  // Das Mausrad muss die Seite anhalten können, daher nicht passiv.
  $effect(() => {
    const el = stage;
    if (!el) return;
    const onwheel = (e: WheelEvent) => {
      e.preventDefault();
      zoom = clamp(wheel(zoom, e.deltaY, rel(e), natural(), fitted()));
    };
    el.addEventListener('wheel', onwheel, { passive: false });
    return () => el.removeEventListener('wheel', onwheel);
  });

  // Zeigt die Seitenleiste noch das vorige Bild? Dann sind die Bedienelemente gesperrt.
  const stale = $derived(!!image && image.id !== id);
  const where = $derived(image ? [image.root, image.dir].filter(Boolean).join(' / ') : '');
</script>

<svelte:window {onkeydown} />

<div bind:this={dialog} class="overlay" class:panel-open={panelOpen && !!image} tabindex="-1" role="dialog" aria-modal="true" aria-label={image?.name ?? 'Bild'}>
  <button type="button" class="close" onclick={onclose} aria-label="Schließen (Esc)">
    <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
  </button>
  {#if onslideshow}
    <button type="button" class="show" onclick={() => onslideshow?.(id)} title="Diashow ab diesem Bild (Leertaste)">▶ Diashow</button>
  {/if}
  {#if image}
    <button type="button" class="close details" onclick={togglePanel} aria-pressed={panelOpen}
      aria-label="Details, Bewertung und Tags (i)" title="Details, Bewertung und Tags (i)">
      <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true">
        <path d="M3.5 12.6V4.5a1 1 0 0 1 1-1h8.1l8 8a1.4 1.4 0 0 1 0 2l-7.1 7.1a1.4 1.4 0 0 1-2 0z" /><circle cx="8.2" cy="8.2" r="1.4" />
      </svg>
    </button>
  {/if}
  <button type="button" class="close rotate" onclick={rotate} disabled={rotation === null || imgError}
    aria-label="Nach rechts drehen (r)" title="Nach rechts drehen (r)">
    <svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true"><path d="M19.5 12a7.5 7.5 0 1 1-2.3-5.4L20 9.2M20 4v5.2h-5.2" /></svg>
  </button>
  {#if pos}<p class="counter" aria-live="polite">{pos.index + 1} / {pos.total}</p>{/if}

  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div bind:this={stage} class="stage" class:zoomed={zoom.scale > 1}
    {onpointerdown} {onpointermove} {onpointerup} onpointercancel={() => (drag = null)}>
    {#if imgError}
      <p class="err" role="alert">Bild konnte nicht geladen werden</p>
    {:else}
      {#key id}
        <!-- Die Ausrichtung aus den EXIF-Daten wendet der Browser selbst an. -->
        <img bind:this={img} src={fileUrl(id)} alt={image && !stale ? image.name : ''} draggable="false"
          class:quarter={isQuarter(rotation ?? 0)} style:visibility={rotation === null ? 'hidden' : null}
          style:transform={`translate(-50%, -50%) translate(${zoom.x}px, ${zoom.y}px) scale(${zoom.scale}) rotate(${rotation ?? 0}deg)`}
          onerror={() => (imgError = true)} />
      {/key}
    {/if}
  </div>

  <button type="button" class="nav prev" onclick={() => go(-1)} disabled={!hasPrev} aria-label="Vorheriges Bild (←)">
    <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><path d="M15 5l-7 7 7 7" /></svg>
  </button>
  <button type="button" class="nav next" onclick={() => go(1)} disabled={!hasNext} aria-label="Nächstes Bild (→)">
    <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><path d="M9 5l7 7-7 7" /></svg>
  </button>

  {#if image}
    <section class="info" aria-label="Details" inert={!panelOpen}>
      <div class="main" inert={stale}>
        <h2>{image.name}</h2>
        {#if where}<p class="where">{where}</p>{/if}
        <div class="row">
          <Stars value={rating} onchange={setRating} />
          <FavoriteButton value={favorite} onchange={setFavorite} />
        </div>
        <TagEditor value={tags} onchange={setTags} />
      </div>
      <ExifDetails {image} />
      {#if image.gps}
        <div class="place">
          <h3>Ort</h3>
          {#if image.place}
            <p class="town">{placeLabel(image.place)}</p>
          {/if}
          <MapView lat={image.gps.lat} lon={image.gps.lon} alt={image.gps.alt} visible={panelOpen} />
          {#if image.place}
            <p class="source">Ortsnamen: <a href="https://www.geonames.org" target="_blank" rel="noopener">GeoNames</a>, CC BY 4.0</p>
          {/if}
        </div>
      {/if}
    </section>
  {/if}
</div>

<style>
  .overlay:focus { outline: none; }
  .overlay { position: fixed; inset: 0; z-index: 40; overflow: hidden; background: #000;
    animation: in 0.16s ease-out; --panel: min(400px, 100vw); }
  @keyframes in { from { opacity: 0; } }
  .close { position: fixed; top: 12px; right: 16px; z-index: 3; display: grid; place-items: center;
    width: 36px; height: 36px; border-radius: 50%; border: 1px solid var(--line); background: var(--surface); color: var(--text-dim); }
  .close:hover { color: var(--text); border-color: var(--text-faint); }
  .details { right: auto; left: 16px; }
  .rotate { right: auto; left: 60px; }
  .rotate:disabled { opacity: 0.4; cursor: default; }
  .show { position: fixed; top: 12px; right: 64px; z-index: 3; height: 36px; padding: 0 12px;
    border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface); color: var(--accent); }
  .show:hover { background: var(--surface-hi); }
  .details[aria-pressed='true'] { color: var(--accent); border-color: var(--accent); }
  .close svg, .nav svg { stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; fill: none; }
  .counter { position: fixed; top: 20px; left: 50%; transform: translateX(-50%); z-index: 3; margin: 0;
    font-size: 13px; color: var(--text-dim); font-variant-numeric: tabular-nums; pointer-events: none; }
  /* Die Bühne füllt das ganze Fenster; das Bild wird eingepasst. Ist die Seitenleiste offen, rückt es zur Seite. */
  .stage { position: absolute; inset: 0; display: grid; place-items: center; background: #000; overflow: hidden;
    container-type: size; cursor: zoom-in; touch-action: none; transition: right 0.18s ease-out; }
  .stage.zoomed { cursor: grab; }
  .stage.zoomed:active { cursor: grabbing; }
  .panel-open .stage { right: var(--panel); }
  img { position: absolute; left: 50%; top: 50%; max-width: 100cqw; max-height: 100cqh; object-fit: contain;
    user-select: none; -webkit-user-drag: none; }
  img.quarter { max-width: 100cqh; max-height: 100cqw; }
  .err { margin: 0; padding: 8px 14px; border-radius: var(--radius); background: var(--surface-hi);
    border: 1px solid var(--line); color: var(--danger); }
  .nav { position: absolute; top: 50%; z-index: 2; display: grid; place-items: center; width: 40px; height: 56px;
    margin-top: -28px; border: 1px solid var(--line); border-radius: var(--radius); background: var(--surface);
    color: var(--text-dim); opacity: 0.75; transition: right 0.18s ease-out; }
  .nav:hover:not(:disabled) { color: var(--text); opacity: 1; }
  .nav:disabled { opacity: 0.25; cursor: default; }
  .prev { left: 12px; }
  .next { right: 12px; }
  .panel-open .next { right: calc(var(--panel) + 12px); }
  .info { position: absolute; top: 0; right: 0; bottom: 0; z-index: 2; width: var(--panel); overflow-y: auto;
    display: grid; grid-template-columns: 1fr; gap: 20px; align-content: start; padding: 64px 20px 24px;
    background: var(--surface); border-left: 1px solid var(--line);
    transform: translateX(100%); transition: transform 0.18s ease-out; }
  .panel-open .info { transform: none; }
  .main { min-width: 0; display: grid; gap: 8px; align-content: start; }
  h2 { margin: 0; font-size: 19px; font-weight: 400; overflow-wrap: anywhere; }
  .where { margin: -6px 0 0; color: var(--text-faint); font-size: 13px; overflow-wrap: anywhere; }
  .place { min-width: 0; display: grid; gap: 8px; }
  .town { margin: 0; overflow-wrap: anywhere; }
  .source { margin: 0; font-size: 11px; color: var(--text-faint); }
  .source a { color: inherit; }
  h3 { margin: 0; font-size: 12px; font-weight: 400; color: var(--text-faint); text-transform: uppercase; letter-spacing: 0.06em; }
  .row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
  @media (max-width: 760px) {
    /* Schmal: die Leiste liegt über dem Bild statt es zu verschieben. */
    .panel-open .stage { right: 0; }
    .panel-open .next { right: 12px; }
    .info { padding: 64px 14px 24px; }
  }
</style>
