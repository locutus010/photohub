<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { getTimeline, listImages, type ImageDTO, type ImageQuery, type Month, type TimelineImage } from '../lib/api';
  import { loadScroll, PAGE_SIZE, saveScroll } from '../lib/gallery';
  import { turned, type Rotation } from '../lib/rotation';
  import type { Selection } from '../lib/selection';
  import { layoutTimeline, missingPages, monthLabel } from '../lib/timeline';
  import { visibleRange } from '../lib/virtual';
  import ImageCard from './ImageCard.svelte';
  import TimelineRail from './TimelineRail.svelte';

  let { query, scrollKey, version = 0, selection, onselect, oncount }: {
    /** Filter und Richtung der Ansicht. */
    query: ImageQuery;
    /** Schlüssel der gemerkten Bildlaufposition. */
    scrollKey: string;
    /** Wird erhöht, wenn sich der Bestand geändert hat: neu laden, Position behalten. */
    version?: number;
    selection: Selection;
    onselect: (id: number, range: boolean) => void;
    /** Zahl der Treffer; null, solange geladen wird. */
    oncount: (n: number | null) => void;
  } = $props();

  let months = $state.raw<Month[]>([]);
  // Maße aller Treffer: damit steht die Anordnung fest, bevor die übrigen Daten geladen sind.
  let entries = $state.raw<TimelineImage[]>([]);
  let details = $state.raw<ReadonlyMap<number, ImageDTO>>(new Map());
  let phase = $state<'loading' | 'ready' | 'error'>('loading');
  let error = $state('');

  let grid = $state<HTMLElement>();
  let gridWidth = $state(0);
  let scroller: HTMLElement | null = null;
  let view = $state({ top: 0, height: 0 });
  // Wie im Raster: mit der Maus gedrehte Kachel behält ihre Form, bis der Zeiger sie verlässt.
  let held = $state.raw<{ id: number; rotation: Rotation } | null>(null);

  const ids = $derived(entries.map((e) => e.id));
  const layout = $derived(layoutTimeline(months, entries.map((e) =>
    turned({ w: e.width, h: e.height }, held?.id === e.id ? held.rotation : e.rotation)), gridWidth));
  const range = $derived.by(() => {
    const h = view.height || window.innerHeight;
    return visibleRange(layout.boxes, view.top - 1.5 * h, view.top + 2.5 * h);
  });
  const boxes = $derived(layout.boxes.slice(range.start, range.end));

  /** Alle Bilder in Anzeigereihenfolge. */
  export const order = (): number[] => ids;

  export function update(id: number, fields: Partial<ImageDTO>) {
    const d = details.get(id);
    if (d) details = new Map(details).set(id, { ...d, ...fields });
    if (fields.rotation !== undefined) {
      const rotation = fields.rotation;
      entries = entries.map((e) => (e.id === id ? { ...e, rotation } : e));
    }
  }
  /** Weitere Vorschauen sind fertig: sichtbare Platzhalter ersetzen. */
  export function refreshPending() {
    if ([...details.values()].some((d) => d.previewState === 'pending')) refetch();
  }

  let generation = 0;
  let asked = new Set<number>();
  async function loadPage(page: number) {
    const gen = generation;
    asked.add(page);
    try {
      const r = await listImages({ ...(JSON.parse(key) as ImageQuery), offset: page * PAGE_SIZE, limit: PAGE_SIZE });
      if (gen !== generation) return;
      const next = new Map(details);
      for (const i of r.items) next.set(i.id, i);
      details = next;
    } catch {
      if (gen === generation) asked.delete(page); // der nächste Bildlauf versucht es erneut
    }
  }
  /** Lädt den sichtbaren Bereich still neu und vergisst den Rest. */
  function refetch() {
    generation++;
    const shown = new Set(ids.slice(range.start, range.end));
    details = new Map([...details].filter(([id]) => shown.has(id)));
    asked = new Set();
    for (const p of missingPages(ids, new Map(), range.start, range.end, PAGE_SIZE)) loadPage(p);
  }
  // Erst wenn der Bildlauf kurz ruht: beim Ziehen über Jahre hinweg wird nicht alles geladen.
  $effect(() => {
    const { start, end } = range;
    const list = ids;
    const known = details;
    const t = setTimeout(() => {
      for (const p of missingPages(list, known, start, end, PAGE_SIZE)) if (!asked.has(p)) loadPage(p);
    }, 60);
    return () => clearTimeout(t);
  });

  let seq = 0;
  let restored = false; // erst danach wird die Bildlaufposition gemerkt
  async function load(fresh: boolean) {
    const mine = ++seq;
    if (fresh) {
      phase = 'loading';
      restored = false;
      generation++;
      asked = new Set();
      months = [];
      entries = [];
      details = new Map();
      oncount(null);
    }
    try {
      const r = await getTimeline(JSON.parse(key) as ImageQuery);
      if (mine !== seq) return;
      months = r.months;
      entries = r.images;
      oncount(r.images.length);
      phase = 'ready'; // vor dem Wiederherstellen: „Lädt …“ nähme sonst noch Platz ein
      if (!fresh) {
        await tick();
        if (mine === seq) refetch();
        return;
      }
      // Mehrere Bilder lang: mit dem Inhalt erscheinen Sprung- und Bildlaufleiste, das Raster wird
      // schmaler und ordnet sich neu an. Vorher ist es eventuell zu kurz für die gemerkte Position.
      const target = loadScroll(scrollKey);
      for (let i = 0; i < 4; i++) {
        await tick();
        if (mine !== seq) return;
        if (scroller) scroller.scrollTop = target;
        measure();
        if (!scroller || Math.abs(scroller.scrollTop - target) < 1) break;
        await new Promise(requestAnimationFrame);
      }
      restored = mine === seq;
    } catch (err) {
      if (mine !== seq || !fresh) return; // beim stillen Neuladen bleibt der bisherige Stand
      phase = 'error';
      error = err instanceof Error ? err.message : 'Fehler beim Laden';
    }
  }
  const key = $derived(JSON.stringify(query));
  let shownKey: string | null = null;
  $effect(() => {
    void version;
    const fresh = key !== shownKey;
    shownKey = key;
    load(fresh);
  });

  const offset = () => grid!.getBoundingClientRect().top - scroller!.getBoundingClientRect().top + scroller!.scrollTop;
  function measure() {
    if (!scroller || !grid) return;
    const top = scroller.scrollTop - offset();
    const height = scroller.clientHeight;
    if (top !== view.top || height !== view.height) view = { top, height };
  }
  function jump(y: number) {
    if (scroller) scroller.scrollTop = offset() + y;
  }

  onMount(() => {
    scroller = grid?.closest('main') ?? null;
    let raf = 0;
    const onview = () => {
      if (raf) return;
      raf = requestAnimationFrame(() => {
        raf = 0;
        measure();
        if (scroller && restored) saveScroll(scrollKey, scroller.scrollTop);
      });
    };
    scroller?.addEventListener('scroll', onview, { passive: true });
    const ro = new ResizeObserver(onview);
    if (scroller) ro.observe(scroller);
    measure();
    return () => {
      seq++;
      generation++;
      scroller?.removeEventListener('scroll', onview);
      ro.disconnect();
      cancelAnimationFrame(raf);
    };
  });
</script>

{#if phase === 'loading'}<p class="msg" aria-live="polite">Lädt …</p>
{:else if phase === 'error'}
  <p class="msg err" role="alert">{error} <button type="button" onclick={() => load(true)}>Erneut versuchen</button></p>
{:else if entries.length === 0}<p class="msg">Keine Bilder gefunden. Passe Suche oder Filter an.</p>{/if}

<div class="timeline">
  <div class="grid" bind:this={grid} bind:clientWidth={gridWidth} style:height={layout.height + 'px'}>
    {#each layout.sections as s (s.month)}
      <h3 style:top={s.y + 'px'}>{monthLabel(s.month)} <span>{s.count.toLocaleString('de')}</span></h3>
    {/each}
    {#each boxes as b (entries[b.index].id)}
      {@const id = entries[b.index].id}
      {@const image = details.get(id)}
      {#if image}
        <ImageCard {image} width={b.width} height={b.height} x={b.x} y={b.y} held={held?.id === id}
          selected={selection.ids.has(id)} selecting={selection.ids.size > 0} {onselect} onupdate={update}
          onhold={(i, rotation) => { if (held?.id !== i) held = { id: i, rotation }; }}
          onrelease={(i) => { if (held?.id === i) held = null; }} />
      {:else}
        <div class="wait" style:width={b.width + 'px'} style:height={b.height + 'px'} style:left={b.x + 'px'} style:top={b.y + 'px'}></div>
      {/if}
    {/each}
  </div>
  {#if layout.sections.length > 1}
    <TimelineRail sections={layout.sections} height={layout.height} top={view.top} viewHeight={view.height} onjump={jump} />
  {/if}
</div>

<style>
  .timeline { display: flex; gap: 12px; align-items: flex-start; }
  .grid { position: relative; flex: 1 1 auto; min-width: 0; }
  h3 { position: absolute; left: 0; margin: 0; height: 44px; line-height: 44px; font-size: 16px; font-weight: 500; }
  h3 span { margin-left: 6px; font-size: 13px; font-weight: 400; color: var(--text-faint); font-variant-numeric: tabular-nums; }
  .wait { position: absolute; background: var(--surface); border: 1px solid var(--line); border-radius: var(--radius); }
  .msg { color: var(--text-faint); margin: 24px 0; }
  .err { color: var(--danger); }
  .err button { margin-left: 8px; background: var(--surface-hi); border: 1px solid var(--line); border-radius: var(--radius); padding: 3px 10px; }
</style>
