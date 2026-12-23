import { writable, type Readable } from 'svelte/store';

export type Sort = 'name' | 'taken' | 'date' | 'rating' | 'viewed';
export type View =
  | { kind: 'folder'; root: string; dir: string }
  | { kind: 'all' }
  | { kind: 'favorites' }
  | { kind: 'recent' }
  | { kind: 'album'; id: number };
/** Darstellung der Treffer; Ordner haben keine Karte. */
export type Mode = 'grid' | 'timeline' | 'map';
export type RouteState = {
  view: View; q: string; tag: string;
  /** Länderkürzel oder Ortsschlüssel vom Server; leer = alle Orte. */
  place: string;
  minRating: number; sort: Sort; order: 'asc' | 'desc'; image: number | null;
  mode: Mode;
};

const SORTS: Sort[] = ['name', 'taken', 'date', 'rating', 'viewed'];

/** Standardsortierung einer Ansicht: „Zuletzt angesehen“ und die Zeitleiste zeigen das neueste zuerst,
 * Alben erzählen von vorn. */
export function defaultSort(view: View, mode: Mode = 'grid'): { sort: Sort; order: 'asc' | 'desc' } {
  if (view.kind === 'album') return { sort: 'taken', order: 'asc' };
  if (mode === 'timeline') return { sort: 'taken', order: 'desc' };
  return view.kind === 'recent' ? { sort: 'viewed', order: 'desc' } : { sort: 'name', order: 'asc' };
}

/** Zustandsänderung für einen Ansichtswechsel; hat die Zielansicht eine andere Standardsortierung
 * als die bisherige, gilt wieder diese. */
export function viewChange(current: RouteState, view: View): Partial<RouteState> {
  const patch: Partial<RouteState> = { view, q: '', image: null };
  const from = defaultSort(current.view, current.mode);
  const to = defaultSort(view, current.mode);
  if (from.sort !== to.sort || from.order !== to.order) Object.assign(patch, to);
  return patch;
}

/** Zustandsänderung für eine andere Darstellung. Die Zeitleiste hat ihre eigene Sortierung. */
export function modeChange(current: RouteState, mode: Mode): Partial<RouteState> {
  const patch: Partial<RouteState> = { mode, image: null };
  if ((current.mode === 'timeline') !== (mode === 'timeline')) Object.assign(patch, defaultSort(current.view, mode));
  return patch;
}

export function parseRoute(url: URL): RouteState {
  const p = url.searchParams;
  let view: View = { kind: 'all' };
  const path = url.pathname;
  if (path === '/favorites') view = { kind: 'favorites' };
  else if (path === '/recent') view = { kind: 'recent' };
  else if (path.startsWith('/album/')) {
    const id = Number(path.slice('/album/'.length));
    if (Number.isSafeInteger(id) && id > 0) view = { kind: 'album', id };
  } else if (path.startsWith('/folder/')) {
    let parts: string[] = [];
    try {
      parts = path.slice('/folder/'.length).split('/').filter(Boolean).map(decodeURIComponent);
    } catch { /* ungültige Kodierung: Ansicht „Alle“ */ }
    if (parts.length > 0) view = { kind: 'folder', root: parts[0], dir: parts.slice(1).join('/') };
  }
  const sort = p.get('sort') as Sort;
  const order = p.get('order');
  const mode: Mode = p.get('timeline') === '1' ? 'timeline'
    : view.kind !== 'folder' && p.get('map') === '1' ? 'map' : 'grid';
  const def = defaultSort(view, mode);
  const rating = Number(p.get('minRating'));
  const image = Number(p.get('image'));
  return {
    view,
    q: p.get('q') ?? '',
    tag: p.get('tag') ?? '',
    place: p.get('place') ?? '',
    minRating: Number.isInteger(rating) && rating >= 1 && rating <= 5 ? rating : 0,
    sort: mode !== 'timeline' && SORTS.includes(sort) ? sort : def.sort,
    order: order === 'desc' || order === 'asc' ? order : def.order,
    image: p.get('image') !== null && Number.isInteger(image) && image > 0 ? image : null,
    mode,
  };
}

export function routeToUrl(s: RouteState): string {
  let path = '/';
  const v = s.view;
  if (v.kind === 'favorites') path = '/favorites';
  else if (v.kind === 'recent') path = '/recent';
  else if (v.kind === 'album') path = `/album/${v.id}`;
  else if (v.kind === 'folder') {
    const segs = [v.root, ...(v.dir ? v.dir.split('/') : [])];
    path = '/folder/' + segs.map(encodeURIComponent).join('/');
  }
  const p = new URLSearchParams();
  if (s.q) p.set('q', s.q);
  if (s.tag) p.set('tag', s.tag);
  if (s.place) p.set('place', s.place);
  if (s.minRating) p.set('minRating', String(s.minRating));
  const def = defaultSort(v, s.mode);
  if (s.mode !== 'timeline' && s.sort !== def.sort) p.set('sort', s.sort);
  if (s.order !== def.order) p.set('order', s.order);
  if (s.mode === 'timeline') p.set('timeline', '1');
  if (s.mode === 'map' && v.kind !== 'folder') p.set('map', '1');
  if (s.image !== null) p.set('image', String(s.image));
  const qs = p.toString();
  return qs ? `${path}?${qs}` : path;
}

const store = writable<RouteState>(parseRoute(new URL(window.location.href)));
export const route: Readable<RouteState> = { subscribe: store.subscribe };

let current = parseRoute(new URL(window.location.href));
store.subscribe((s) => (current = s));

window.addEventListener('popstate', () => store.set(parseRoute(new URL(window.location.href))));

/** Ändert den Zustand; eine Suche ohne Ordner läuft über alle Ordner. */
export function navigate(patch: Partial<RouteState>, replace = false): void {
  const next = { ...current, ...patch };
  const url = routeToUrl(next);
  if (replace) history.replaceState(null, '', url);
  else history.pushState(null, '', url);
  store.set(parseRoute(new URL(url, window.location.origin)));
}
