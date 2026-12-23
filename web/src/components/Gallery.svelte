<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { changeImages, getImage, listIds, listImages, whenWritesSettled, type BatchChange, type ImageDTO } from '../lib/api';
  import { navigate, route, routeToUrl, type RouteState } from '../lib/route';
  import { justify } from '../lib/justify';
  import { visibleRange } from '../lib/virtual';
  import { createGallery, loadScroll, PAGE_SIZE, queryFromRoute, saveScroll } from '../lib/gallery';
  import { turned, type Rotation } from '../lib/rotation';
  import { extend, keep, NONE, selectAll, toggle, type Selection } from '../lib/selection';
  import { showToast, toast } from '../lib/toast';
  import Toolbar from './Toolbar.svelte';
  import ImageCard from './ImageCard.svelte';
  import ViewerOverlay from './ViewerOverlay.svelte';
  import WorldMap from './WorldMap.svelte';
  import Timeline from './Timeline.svelte';
  import SelectionBar from './SelectionBar.svelte';

  // Der Schlüssel ignoriert `image`, damit das Öffnen eines Bildes die Liste nicht verwirft.
  const keyOf = (r: RouteState) => routeToUrl({ ...r, image: null });
  const queryFor = (r: RouteState) => (offset: number, limit = PAGE_SIZE) => {
    return listImages({
      ...queryFromRoute(r),
      offset, limit,
    });
  };

  const gallery = createGallery(queryFor($route));
  let { onslideshow, onclose, fromSlideshow = false }: {
    /** Das geöffnete Bild stammt aus einer Diashow (kein „angesehen“). */
    fromSlideshow?: boolean;
    onslideshow?: (startId?: number) => void;
    /** Schließt die Bildansicht (Layout entscheidet, ob per Verlauf oder durch Ersetzen). */
    onclose: () => void;
  } = $props();
  let toolbar = $state<Toolbar>();
  let timeline = $state<Timeline>();

  /** Der Bestand hat sich geändert (Scan beendet): geladene Einträge still neu laden. */
  export function libraryChanged() {
    if ($route.mode === 'grid') gallery.refresh();
    listVersion++;
    toolbar?.reloadFilters();
  }
  // Zähler für Bildansicht, Karte und Zeitleiste: sie laden nach Änderungen am Bestand neu.
  let listVersion = $state(0);
  const loadIds = () => listIds(queryFromRoute($route));

  /** Weitere Vorschauen sind fertig: wartende Karten aktualisieren. */
  export function previewsProgressed() {
    gallery.refreshPending();
    timeline?.refreshPending();
  }

  /** Die Ansicht von `id` wurde geschlossen: Bewertung, Favorit und Tags übernehmen. */
  export async function imageClosed(id: number) {
    await tick(); // die Ansicht speichert beim Abbauen
    await whenWritesSettled();
    toolbar?.reloadFilters();
    if ($route.mode === 'map') return; // die Weltkarte zeigt nichts davon
    // In „Zuletzt angesehen“ ändert sich die Reihenfolge, sonst genügt die eine Kachel.
    if ($route.view.kind === 'recent' && $route.mode === 'grid') {
      gallery.refresh();
      return;
    }
    try {
      update(id, await getImage(id));
    } catch { /* Karte bleibt wie sie ist */ }
  }
  /** Ändert Felder eines Bildes in der gezeigten Darstellung. */
  function update(id: number, fields: Partial<ImageDTO>) {
    gallery.update(id, fields);
    timeline?.update(id, fields);
  }

  // --- Mehrfachauswahl ---
  let selection = $state.raw<Selection>(NONE);
  let changing = $state(false);
  function select(id: number, range: boolean) {
    selection = range ? extend(selection, id, timeline?.order() ?? $gallery.items.map((i) => i.id)) : toggle(selection, id);
  }
  async function pickAll() {
    const key = currentKey;
    try {
      const { ids } = await loadIds();
      if (key === currentKey) selection = selectAll(ids);
    } catch {
      showToast('Auswahl konnte nicht geladen werden.');
    }
  }
  /** Ab so vielen Bildern wird vor einer Änderung gefragt: es gibt kein Rückgängig. */
  const ASK_FROM = 100;
  async function change(c: BatchChange) {
    const key = currentKey;
    const ids = [...selection.ids];
    if (ids.length >= ASK_FROM && !confirm(`${ids.length.toLocaleString('de')} Bilder ändern? Das lässt sich nicht rückgängig machen.`)) return;
    changing = true;
    try {
      const { changed } = await changeImages(ids, c);
      showToast(changed === 1 ? '1 Bild geändert.' : `${changed.toLocaleString('de')} Bilder geändert.`);
      if (key !== currentKey) return;
      libraryChanged();
      const { ids: left } = await loadIds();
      if (key === currentKey) selection = keep(selection, left);
    } catch {
      showToast('Änderung konnte nicht gespeichert werden.');
    } finally {
      changing = false;
    }
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.key !== 'Escape' || selection.ids.size === 0 || $route.image !== null) return;
    selection = NONE;
  }

  let currentKey = keyOf($route);
  let root = $state<HTMLElement>();
  let sentinel = $state<HTMLElement>();
  let scroller: HTMLElement | null = null;
  let restoring = false;
  let raf = 0;

  let currentLoaded = $state(false);
  let timelineCount = $state<number | null>(null);
  let mapCount = $state<{ located: number; total: number } | null>(null);
  const g = $derived($gallery);
  // Breite des Rasters; die Kacheln werden in Zeilen gleicher Höhe angeordnet.
  let gridWidth = $state(0);
  // Mit der Maus gedrehte Kachel: bis der Zeiger sie verlässt, gilt für die Anordnung die alte
  // Drehung. Sonst spränge der Knopf beim zweiten Klick unter dem Zeiger weg.
  let held = $state.raw<{ id: number; rotation: Rotation } | null>(null);
  const layout = $derived(justify(g.items.map((i) =>
    turned({ w: i.width, h: i.height }, held?.id === i.id ? held.rotation : i.rotation)), gridWidth));
  // Nur Kacheln im sichtbaren Bereich ±2 Bildschirmhöhen stehen im DOM; das Raster behält
  // die volle Höhe, damit Bildlaufleiste und gespeicherte Position stimmen.
  let grid = $state<HTMLElement>();
  let view = $state({ top: 0, height: 0 }); // Ausschnitt relativ zur Oberkante des Rasters
  function measure() {
    if (!scroller || !grid) return;
    const top = scroller.scrollTop - (grid.getBoundingClientRect().top - scroller.getBoundingClientRect().top + scroller.scrollTop);
    const height = scroller.clientHeight;
    if (top !== view.top || height !== view.height) view = { top, height };
  }
  const visible = $derived.by(() => {
    const h = view.height || window.innerHeight;
    const r = visibleRange(layout.boxes, view.top - 2 * h, view.top + 3 * h);
    return layout.boxes.slice(r.start, r.end);
  });
  const settled = $derived(g.total > 0 || (!g.loading && !g.error && currentLoaded));

  const title = $derived.by(() => {
    const v = $route.view;
    if (v.kind === 'favorites') return 'Favoriten';
    if (v.kind === 'recent') return 'Zuletzt angesehen';
    if (v.kind === 'folder') return [v.root, ...(v.dir ? v.dir.split('/') : [])].join(' / ');
    return $route.q ? `Suche: ${$route.q}` : 'Alle Bilder';
  });

  // Lädt die erste Seite und stellt die gespeicherte Position `target` wieder her.
  // `restoring` bleibt gesetzt, damit weder Scroll-Ereignisse noch der Sentinel dazwischenfunken.
  async function start(key: string, target: number) {
    restoring = true;
    currentLoaded = false;
    if (scroller) scroller.scrollTop = 0;
    if ($route.mode !== 'grid') return; // Karte und Zeitleiste laden selbst
    await gallery.loadMore();
    await tick();
    if (key !== currentKey) return; // ein neuerer Start ist zuständig
    measure(); // nach Karte oder Zeitleiste ist das Raster neu im Dokument
    currentLoaded = true;
    // So viele Seiten nachladen, bis die gespeicherte Position erreichbar ist.
    while (scroller && target > 0 && key === currentKey && scroller.scrollHeight - scroller.clientHeight < target) {
      const before = $gallery.items.length;
      await gallery.loadMore();
      await tick();
      if ($gallery.items.length === before) break;
    }
    if (key !== currentKey) return;
    if (scroller && target > 0) scroller.scrollTop = target;
    restoring = false;
    fillViewport();
  }

  $effect(() => {
    const key = keyOf($route);
    if (key === currentKey) return;
    // Ziel zuerst lesen: das Zurücksetzen der Position löst ein Scroll-Ereignis aus.
    const target = loadScroll(key);
    restoring = true;
    cancelAnimationFrame(raf);
    raf = 0;
    currentKey = key;
    selection = NONE;
    gallery.reset(queryFor($route));
    start(key, target);
  });

  onMount(() => {
    scroller = root?.closest('main') ?? null;
    let vraf = 0;
    const onview = () => {
      if (vraf) return;
      vraf = requestAnimationFrame(() => { vraf = 0; measure(); });
    };
    scroller?.addEventListener('scroll', onview, { passive: true });
    const ro = new ResizeObserver(onview);
    if (scroller) ro.observe(scroller);
    measure();
    const onscroll = () => {
      if (restoring || raf) return;
      raf = requestAnimationFrame(() => {
        raf = 0;
        if (scroller && !restoring) saveScroll(currentKey, scroller.scrollTop);
      });
    };
    scroller?.addEventListener('scroll', onscroll, { passive: true });
    const io = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting) && !restoring) gallery.loadMore();
    }, { root: scroller, rootMargin: '600px 0px' });
    if (sentinel) io.observe(sentinel);
    start(currentKey, loadScroll(currentKey));
    return () => {
      scroller?.removeEventListener('scroll', onscroll);
      scroller?.removeEventListener('scroll', onview);
      ro.disconnect();
      cancelAnimationFrame(raf);
      cancelAnimationFrame(vraf);
      io.disconnect();
    };
  });

  // Lädt nach, solange der Sentinel noch in Reichweite ist (z. B. nach einer Seite oder nach dem Wiederherstellen).
  function fillViewport() {
    if (!sentinel || !scroller || restoring || $gallery.error) return;
    const r = sentinel.getBoundingClientRect();
    const s = scroller.getBoundingClientRect();
    if (r.top < s.bottom + 600 && $gallery.items.length < $gallery.total) gallery.loadMore();
  }
  $effect(() => {
    void g.items.length;
    void g.error;
    fillViewport();
  });
</script>

<svelte:window {onkeydown} />

<section bind:this={root} class:map={$route.mode === 'map'} class:picking={selection.ids.size > 0}>
  <h2>{title}</h2>
  <Toolbar bind:this={toolbar} {onslideshow} located={$route.mode === 'map' ? mapCount?.located : null}
    total={$route.mode === 'map' ? (mapCount?.total ?? null) : $route.mode === 'timeline' ? timelineCount
      : currentLoaded || g.total ? g.total : null} />
  {#if g.error}
    <p class="msg err" role="alert">
      {g.error} <button type="button" onclick={() => gallery.loadMore()}>Erneut versuchen</button>
    </p>
  {/if}
  {#if $route.mode === 'map'}
    <WorldMap query={queryFromRoute($route)} version={listVersion}
      onopen={(id) => navigate({ image: id })} oncount={(c) => (mapCount = c)} />
  {:else if $route.mode === 'timeline'}
    <Timeline bind:this={timeline} query={queryFromRoute($route)} scrollKey={keyOf($route)} version={listVersion}
      {selection} onselect={select} oncount={(n) => (timelineCount = n)} />
  {:else}
  <div class="grid" bind:this={grid} bind:clientWidth={gridWidth} style:height={layout.height + 'px'}>
    {#each visible as b (g.items[b.index].id)}
      {@const image = g.items[b.index]}
      <ImageCard {image} width={b.width} height={b.height} x={b.x} y={b.y} held={held?.id === image.id}
        selected={selection.ids.has(image.id)} selecting={selection.ids.size > 0} onselect={select}
        onupdate={gallery.update}
        onhold={(id, rotation) => { if (held?.id !== id) held = { id, rotation }; }}
        onrelease={(id) => { if (held?.id === id) held = null; }} />
    {/each}
  </div>
  {/if}
  {#if $route.image !== null}
    <ViewerOverlay id={$route.image} items={g.items} {loadIds} {listVersion} {onclose} {onslideshow} {fromSlideshow}
      onrotated={(id, rotation) => update(id, { rotation })} />
  {/if}
  {#if $route.mode === 'grid' && settled && !g.loading && !g.error && g.items.length === 0}
    <p class="msg">Keine Bilder gefunden. Passe Suche oder Filter an.</p>
  {/if}
  {#if g.loading}<p class="msg" aria-live="polite">Lädt …</p>{/if}
  <div bind:this={sentinel} class="sentinel"></div>
</section>
{#if selection.ids.size > 0 && $route.image === null}
  <SelectionBar count={selection.ids.size} busy={changing} onall={pickAll} onclear={() => (selection = NONE)} onchange={change} />
{/if}
{#if $toast}<div class="toast" class:raised={selection.ids.size > 0} role="status">{$toast}</div>{/if}

<style>
  h2 { margin: 0 0 14px; font-size: 20px; font-weight: 400; }
  .grid { position: relative; }
  section.map { height: 100%; display: flex; flex-direction: column; }
  .msg { color: var(--text-faint); margin: 24px 0; }
  .err { color: var(--danger); }
  .err button { margin-left: 8px; background: var(--surface-hi); border: 1px solid var(--line); border-radius: var(--radius); padding: 3px 10px; }
  .sentinel { height: 1px; }
  .picking { padding-bottom: 80px; } /* Platz für die Auswahlleiste */
  .toast { position: fixed; left: 50%; bottom: 24px; transform: translateX(-50%); z-index: 50;
    background: var(--surface-hi); border: 1px solid var(--line); border-radius: var(--radius);
    padding: 8px 16px; box-shadow: 0 6px 24px rgb(0 0 0 / 0.4); }
  .toast.raised { bottom: 88px; }
</style>
