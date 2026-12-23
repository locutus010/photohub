import { afterEach, expect, test, vi } from 'vitest';
import { getFolders, getImage, listImages, listIds, listPoints, onUnauthorized, login, patchImage, whenWritesSettled } from './api';

afterEach(() => vi.unstubAllGlobals());

test('api 401 emits unauthorized', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response('{"error":"x"}', { status: 401 })));
  const seen = vi.fn();
  const off = onUnauthorized(seen);
  await expect(getFolders()).rejects.toThrow();
  expect(seen).toHaveBeenCalledOnce();
  off();
});

test('login 401 (wrong password) does not emit unauthorized', async () => {
  vi.stubGlobal('fetch', vi.fn(async () => new Response('{"error":"Falsches Passwort"}', { status: 401 })));
  const seen = vi.fn();
  const off = onUnauthorized(seen);
  await expect(login('x')).rejects.toThrow('Falsches Passwort');
  expect(seen).not.toHaveBeenCalled();
  off();
});

test('listImages builds query string', async () => {
  const f = vi.fn(async () => new Response('{"items":[],"total":0}'));
  vi.stubGlobal('fetch', f);
  await listImages({ root: 'Fotos', dir: 'a b', q: 'x&y', sort: 'taken', order: 'desc', favorite: true, offset: 60 });
  const url = (f.mock.calls as unknown as [string][])[0][0];
  expect(url).toBe('/api/images?root=Fotos&dir=a+b&q=x%26y&favorite=1&sort=taken&order=desc&offset=60');
});

test('listIds builds query string and returns ids with rotations', async () => {
  const f = vi.fn(async () => new Response('{"ids":[3,1,2],"rotations":{"1":90}}'));
  vi.stubGlobal('fetch', f);
  const list = await listIds({ tag: 'urlaub', recent: true, minRating: 2 });
  expect((f.mock.calls as unknown as [string][])[0][0]).toBe('/api/images/ids?tag=urlaub&minRating=2&recent=1');
  expect(list).toEqual({ ids: [3, 1, 2], rotations: { 1: 90 } });
});

test('whenWritesSettled waits for running writes, not for reads', async () => {
  const releases: (() => void)[] = [];
  vi.stubGlobal('fetch', vi.fn(() => new Promise<Response>((res) => releases.push(() => res(new Response(null, { status: 204 }))))));
  const read = getImage(1).catch(() => {});
  const write = patchImage(1, { favorite: true });
  const write2 = patchImage(1, { rating: 3 }).catch(() => {});
  let settled = false;
  const s = whenWritesSettled().then(() => (settled = true));
  await Promise.resolve();
  releases[1]();
  await write;
  await new Promise((r) => setTimeout(r));
  expect(settled).toBe(false);
  releases[2]();
  await write2;
  await s;
  expect(settled).toBe(true);
  releases[0]();
  await read;
  await whenWritesSettled(); // nichts offen: sofort erledigt
});

test('listPoints and listIds pass the location filter', async () => {
  const f = vi.fn(async () => new Response('{"points":[{"id":1,"lat":1.5,"lon":-2,"name":"a"}],"total":4}'));
  vi.stubGlobal('fetch', f);
  expect((await listPoints({ favorite: true })).points).toEqual([{ id: 1, lat: 1.5, lon: -2, name: 'a' }]);
  await listIds({ located: true });
  expect((f.mock.calls as unknown as [string][]).map((c) => c[0])).toEqual(['/api/images/map?favorite=1', '/api/images/ids?located=1']);
});
