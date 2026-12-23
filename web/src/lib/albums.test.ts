import { get } from 'svelte/store';
import { afterEach, expect, test, vi } from 'vitest';
import { albums, loadAlbums, sortAlbums } from './albums';

afterEach(() => vi.unstubAllGlobals());

const names = (list: { name: string }[] | null) => list?.map((a) => a.name);

test('sorts like a German reader expects', () => {
  const list = ['Zypern', 'Ägypten', 'Tour 10', 'berge', 'Tour 2'].map((name, id) => ({ id, name, count: 0 }));
  expect(names(sortAlbums(list))).toEqual(['Ägypten', 'berge', 'Tour 2', 'Tour 10', 'Zypern']);
});

test('keeps the newest answer and survives errors', async () => {
  const pending: ((name: string) => void)[] = [];
  vi.stubGlobal('fetch', () => new Promise((resolve) =>
    pending.push((name) => resolve(new Response(JSON.stringify([{ id: 1, name, count: 0 }]))))));
  const first = loadAlbums();
  const second = loadAlbums();
  pending[1]('neu');
  pending[0]('alt');
  await Promise.all([first, second]);
  expect(names(get(albums))).toEqual(['neu']);
  vi.stubGlobal('fetch', () => Promise.reject(new Error('weg')));
  await loadAlbums();
  expect(names(get(albums))).toEqual(['neu']);
});
