import type { Sort } from './route';
import type { IdList, Rotation } from './rotation';

export type GPS = { lat: number; lon: number; alt: number | null };
export type ImageDTO = {
  id: number; root: string; dir: string; name: string; size: number; mtime: string;
  format: string;
  /** Maße ohne die Drehung durch den Nutzer. */
  width: number; height: number;
  rotation: Rotation;
  takenRaw: string; make: string; model: string; lens: string;
  fNumber: number; exposureTime: number; iso: number; focalLength: number;
  flash: boolean | null; gps: GPS | null; place: Place | null;
  rating: number; favorite: boolean; lastViewed: string | null;
  tags: string[]; previewState: string; exifError: string;
};
/** Ort eines Bildes; Stadt und Region sind leer, wenn nur das Land bekannt ist. */
export type Place = { city: string; region: string; country: string };
export type PlaceCount = Place & { key: string; code: string; count: number };
export type Size = { width: number; height: number; rotation: Rotation };
export type MapPoint = Size & { id: number; lat: number; lon: number; name: string };
export type TimelineImage = Size & { id: number };
/** Monat "2019-08" oder "" (ohne Aufnahmedatum) mit der Zahl seiner Bilder. */
export type Month = { month: string; count: number };
export type Timeline = { months: Month[]; images: TimelineImage[] };
/** Änderung an vielen Bildern; `turn` dreht jedes Bild um diesen Winkel weiter. */
export type BatchChange = {
  rating?: number; favorite?: boolean; turn?: Rotation; addTags?: string[]; removeTags?: string[];
  /** Album, in das die Bilder kommen bzw. aus dem sie entfernt werden. */
  addAlbum?: number; removeAlbum?: number;
};
export type Album = { id: number; name: string; count: number };
export type FolderNode = { name: string; root: string; dir: string; count: number; children: FolderNode[] };
export type AuthState = { authenticated: boolean; setupRequired: boolean };
export type ImageList = { items: ImageDTO[]; total: number };
export type TagCount = { name: string; count: number };
export type Status = {
  scan: {
    running: boolean; lastRun: string | null;
    result: { added: number; updated: number; moved: number; missing: number; errors: number; skippedRoots: string[] } | null;
  };
  previews: { pending: number; done: number; failed: number };
};
export type ImageQuery = {
  root?: string; dir?: string; album?: number; q?: string; tag?: string; place?: string; minRating?: number;
  favorite?: boolean; recent?: boolean; located?: boolean; sort?: Sort | 'timeline'; order?: 'asc' | 'desc'; offset?: number; limit?: number;
};

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

const listeners = new Set<() => void>();
/** Registriert einen Handler für abgelaufene Sitzungen (401); gibt die Abmeldefunktion zurück. */
export function onUnauthorized(fn: () => void): () => void {
  listeners.add(fn);
  return () => void listeners.delete(fn);
}

const writes = new Set<Promise<unknown>>();
/** Wartet, bis alle gerade laufenden Schreibanfragen beendet sind (erfolgreich oder nicht). */
export async function whenWritesSettled(): Promise<void> {
  await Promise.allSettled([...writes]);
}

type RequestOpts = { auth?: boolean; keepalive?: boolean };

function request<T>(method: string, path: string, body?: unknown, opts: RequestOpts = {}): Promise<T> {
  const p = send<T>(method, path, body, opts);
  if (method !== 'GET') {
    writes.add(p);
    const done = () => void writes.delete(p);
    p.then(done, done);
  }
  return p;
}

async function send<T>(method: string, path: string, body: unknown, opts: RequestOpts): Promise<T> {
  const res = await fetch(path, {
    method,
    credentials: 'same-origin',
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    keepalive: opts.keepalive,
  });
  if (res.status === 401 && opts.auth !== false) listeners.forEach((fn) => fn());
  if (!res.ok) {
    let msg = `Fehler ${res.status}`;
    try {
      const j = await res.json();
      if (j?.error) msg = j.error;
    } catch { /* kein JSON */ }
    throw new ApiError(res.status, msg);
  }
  if (res.status === 204 || res.status === 202) return undefined as T;
  return (await res.json()) as T;
}

export const getAuth = () => request<AuthState>('GET', '/api/auth');
export const setup = (password: string) => request<void>('POST', '/api/setup', { password });
// Ein 401 beim Anmelden heißt „falsches Passwort“, nicht „Sitzung abgelaufen“.
export const login = (password: string) => request<void>('POST', '/api/login', { password }, { auth: false });
export const logout = () => request<void>('POST', '/api/logout');
export const getFolders = () => request<FolderNode[]>('GET', '/api/folders');

function queryString(q: Omit<ImageQuery, 'offset' | 'limit'> & { offset?: number; limit?: number }): string {
  const p = new URLSearchParams();
  if (q.root) p.set('root', q.root);
  if (q.dir) p.set('dir', q.dir);
  if (q.album) p.set('album', String(q.album));
  if (q.q) p.set('q', q.q);
  if (q.tag) p.set('tag', q.tag);
  if (q.place) p.set('place', q.place);
  if (q.minRating) p.set('minRating', String(q.minRating));
  if (q.favorite) p.set('favorite', '1');
  if (q.recent) p.set('recent', '1');
  if (q.located) p.set('located', '1');
  if (q.sort) p.set('sort', q.sort);
  if (q.order) p.set('order', q.order);
  if (q.offset) p.set('offset', String(q.offset));
  if (q.limit) p.set('limit', String(q.limit));
  const qs = p.toString();
  return qs ? '?' + qs : '';
}

export const listImages = (q: ImageQuery = {}) => request<ImageList>('GET', '/api/images' + queryString(q));
/** Alle IDs der Abfrage in Anzeigereihenfolge (Offset und Limit entfallen) samt Drehungen. */
export const listIds = (q: Omit<ImageQuery, 'offset' | 'limit'> = {}) =>
  request<IdList>('GET', '/api/images/ids' + queryString(q));
/** Aufnahmeorte aller Treffer; `total` zählt auch die Bilder ohne Ort. */
export const listPoints = (q: Omit<ImageQuery, 'offset' | 'limit'> = {}) =>
  request<{ points: MapPoint[]; total: number }>('GET', '/api/images/map' + queryString(q));
/** Alle Treffer nach Aufnahmezeit mit Maßen und Drehung, dazu die Monate in derselben Reihenfolge. */
export async function getTimeline(q: Omit<ImageQuery, 'offset' | 'limit'> = {}): Promise<Timeline> {
  const r = await request<{ months: Month[]; images: [number, number, number, Rotation][] }>(
    'GET', '/api/images/timeline' + queryString(q));
  return { months: r.months, images: r.images.map(([id, width, height, rotation]) => ({ id, width, height, rotation })) };
}
export const changeImages = (ids: number[], change: BatchChange) =>
  request<{ changed: number }>('POST', '/api/images/batch', { ids, ...change });
export const getImage = (id: number) => request<ImageDTO>('GET', `/api/images/${id}`);
export const patchImage = (id: number, patch: { rating?: number; favorite?: boolean; rotation?: Rotation }) =>
  request<ImageDTO>('PATCH', `/api/images/${id}`, patch);
export const putTags = (id: number, tags: string[]) => request<ImageDTO>('PUT', `/api/images/${id}/tags`, { tags });
export const markViewed = (id: number) => request<void>('POST', `/api/images/${id}/viewed`);
export const getTags = () => request<TagCount[]>('GET', '/api/tags');
export const getPlaces = () => request<PlaceCount[]>('GET', '/api/places');
export const getAlbums = () => request<Album[]>('GET', '/api/albums');
export const createAlbum = (name: string, ids: number[] = []) => request<Album>('POST', '/api/albums', { name, ids });
export const renameAlbum = (id: number, name: string) => request<Album>('PATCH', `/api/albums/${id}`, { name });
export const deleteAlbum = (id: number) => request<void>('DELETE', `/api/albums/${id}`);
export const getStatus = () => request<Status>('GET', '/api/status');
export const triggerScan = () => request<void>('POST', '/api/scan');
export const thumbUrl = (id: number) => `/api/images/${id}/thumb`;
export const fileUrl = (id: number) => `/api/images/${id}/file`;
