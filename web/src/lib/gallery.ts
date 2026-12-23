import { writable, type Readable } from 'svelte/store';
import type { ImageDTO, ImageQuery } from './api';
import type { RouteState } from './route';

export const PAGE_SIZE = 60;
/** Höchstes Limit, das der Server je Anfrage erlaubt. */
const MAX_LIMIT = 200;

export type FetchPage = (offset: number, limit?: number) => Promise<{ items: ImageDTO[]; total: number }>;
export type GalleryState = { items: ImageDTO[]; total: number; loading: boolean; error: string };
export type Gallery = Readable<GalleryState> & {
  loadMore: () => Promise<void>;
  /** Verwirft Liste und laufende Antworten; optional mit neuer Abfrage. */
  reset: (fetchPage?: FetchPage) => void;
  /** Lädt die bereits geladenen Einträge (mindestens eine Seite) still neu; die Länge bleibt, die Scrollposition damit auch. */
  refresh: () => Promise<void>;
  /** Wie refresh, aber nur, wenn ein geladener Eintrag noch auf seine Vorschau wartet. */
  refreshPending: () => Promise<void>;
  /** Ersetzt den geladenen Eintrag mit derselben ID. */
  patch: (image: ImageDTO) => void;
  /** Ändert einzelne Felder des geladenen Eintrags mit dieser ID. */
  update: (id: number, fields: Partial<ImageDTO>) => void;
};

const EMPTY: GalleryState = { items: [], total: 0, loading: false, error: '' };

export function createGallery(initial: FetchPage): Gallery {
  const store = writable<GalleryState>({ ...EMPTY });
  let state: GalleryState = { ...EMPTY };
  let fetchPage = initial;
  let generation = 0;
  let inflight: Promise<void> | null = null;
  let runs = 0; // Nummer des zuletzt gestarteten Ladevorgangs (inflight)
  let loaded = false;

  const set = (s: GalleryState) => store.set((state = s));

  function loadMore(): Promise<void> {
    if (inflight) return inflight;
    if (loaded && state.items.length >= state.total) return Promise.resolve();
    const gen = generation;
    const mine = ++runs;
    set({ ...state, loading: true, error: '' });
    const run = (async () => {
      try {
        const page = await fetchPage(state.items.length);
        if (gen !== generation) return; // veraltete Antwort
        loaded = true;
        set({ items: [...state.items, ...page.items], total: page.total, loading: false, error: '' });
        // Eine leere Seite vor dem Ende darf nicht endlos nachladen.
        if (page.items.length === 0) set({ ...state, total: state.items.length });
      } catch (err) {
        if (gen !== generation) return;
        set({ ...state, loading: false, error: err instanceof Error ? err.message : 'Fehler beim Laden' });
      } finally {
        if (runs === mine) inflight = null;
      }
    })();
    inflight = run;
    return run;
  }

  function refresh(): Promise<void> {
    const before = inflight ?? Promise.resolve();
    const gen = generation;
    const mine = ++runs;
    const run = (async () => {
      await before;
      if (gen !== generation) return;
      const want = Math.max(state.items.length, PAGE_SIZE);
      const items: ImageDTO[] = [];
      let total = 0;
      try {
        while (items.length < want) {
          const page = await fetchPage(items.length, Math.min(MAX_LIMIT, want - items.length));
          if (gen !== generation) return;
          items.push(...page.items);
          total = page.items.length === 0 ? items.length : page.total;
          if (page.items.length === 0 || items.length >= page.total) break;
        }
      } catch {
        return; // Die bisherige Liste bleibt; der nächste Anlass versucht es erneut.
      } finally {
        if (runs === mine) inflight = null;
      }
      loaded = true;
      set({ items, total, loading: false, error: '' });
    })();
    inflight = run;
    return run;
  }

  function refreshPending(): Promise<void> {
    if (!state.items.some((v) => v.previewState === 'pending')) return Promise.resolve();
    return refresh();
  }

  function update(id: number, fields: Partial<ImageDTO>) {
    if (!state.items.some((v) => v.id === id)) return;
    set({ ...state, items: state.items.map((v) => (v.id === id ? { ...v, ...fields } : v)) });
  }
  const patch = (image: ImageDTO) => update(image.id, image);

  function reset(next?: FetchPage) {
    generation++;
    inflight = null;
    loaded = false;
    if (next) fetchPage = next;
    set({ ...EMPTY });
  }

  return { subscribe: store.subscribe, loadMore, reset, refresh, refreshPending, patch, update };
}

const SCROLL_PREFIX = 'ph-scroll:';

export function saveScroll(key: string, top: number): void {
  try { sessionStorage.setItem(SCROLL_PREFIX + key, String(Math.round(top))); } catch { /* voll oder gesperrt */ }
}

export function loadScroll(key: string): number {
  try {
    const n = Number(sessionStorage.getItem(SCROLL_PREFIX + key));
    return Number.isFinite(n) && n > 0 ? n : 0;
  } catch { return 0; }
}

/** Listenabfrage (ohne Seitenangaben) zu einer Route; Galerie und Diashow nutzen dieselben Filter und Sortierung. */
export function queryFromRoute(r: RouteState): Omit<ImageQuery, 'offset' | 'limit'> {
  const v = r.view;
  return {
    root: v.kind === 'folder' ? v.root : undefined,
    dir: v.kind === 'folder' ? v.dir : undefined,
    album: v.kind === 'album' ? v.id : undefined,
    favorite: v.kind === 'favorites',
    recent: v.kind === 'recent',
    located: r.mode === 'map', // Blättern und Diashow laufen auf der Karte nur durch Bilder mit Ort
    q: r.q, tag: r.tag, place: r.place, minRating: r.minRating,
    sort: r.mode === 'timeline' ? 'timeline' : r.sort, order: r.order,
  };
}
