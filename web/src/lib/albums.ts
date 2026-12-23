import { writable, type Readable } from 'svelte/store';
import { getAlbums, type Album } from './api';

const collator = new Intl.Collator('de', { numeric: true });
export const sortAlbums = (list: Album[]): Album[] => [...list].sort((a, b) => collator.compare(a.name, b.name));

const store = writable<Album[] | null>(null);
/** Alle Alben, alphabetisch; null, solange sie noch nie geladen wurden. */
export const albums: Readable<Album[] | null> = { subscribe: store.subscribe };

let runs = 0;
/** Lädt Namen und Anzahlen neu; schlägt das fehl, bleibt der bisherige Stand. */
export async function loadAlbums(): Promise<void> {
  const mine = ++runs;
  try {
    const list = await getAlbums();
    if (mine === runs) store.set(sortAlbums(list));
  } catch { /* bisheriger Stand bleibt */ }
}
