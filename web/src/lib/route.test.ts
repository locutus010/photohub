import { expect, test } from 'vitest';
import { parseRoute, routeToUrl, viewChange, type RouteState } from './route';

test('roundtrip folder route', () => {
  const s: RouteState = {
    view: { kind: 'folder', root: 'Filme', dir: 'Urlaub 2024/ä#1' },
    q: 'strand & meer?', tag: 'nacht', minRating: 3, sort: 'taken', order: 'desc', image: 12, map: false,
  };
  const url = routeToUrl(s);
  expect(url.startsWith('/folder/Filme/Urlaub%202024/')).toBe(true);
  expect(parseRoute(new URL(url, 'http://x'))).toEqual(s);
});

test('roundtrip root folder without subdir', () => {
  const s: RouteState = { view: { kind: 'folder', root: 'Filme', dir: '' }, q: '', tag: '', minRating: 0, sort: 'name', order: 'asc', image: null, map: false };
  expect(routeToUrl(s)).toBe('/folder/Filme');
  expect(parseRoute(new URL('http://x/folder/Filme'))).toEqual(s);
});

test('search without folder is all view', () => {
  const r = parseRoute(new URL('http://x/?q=strand'));
  expect(r.view).toEqual({ kind: 'all' });
  expect(r.q).toBe('strand');
});

test('defaults', () => {
  expect(parseRoute(new URL('http://x/'))).toEqual({
    view: { kind: 'all' }, q: '', tag: '', sort: 'name', order: 'asc', minRating: 0, image: null, map: false,
  });
});

test('favorites, recent and garbage values', () => {
  expect(parseRoute(new URL('http://x/favorites')).view).toEqual({ kind: 'favorites' });
  expect(parseRoute(new URL('http://x/recent')).view).toEqual({ kind: 'recent' });
  const r = parseRoute(new URL('http://x/?sort=bogus&order=up&minRating=x&image=abc'));
  expect(r).toMatchObject({ sort: 'name', order: 'asc', minRating: 0, image: null });
});

test('folder and search: search wins only without folder', () => {
  const r = parseRoute(new URL('http://x/folder/Filme?q=x'));
  expect(r.view).toEqual({ kind: 'folder', root: 'Filme', dir: '' });
});

test('malformed percent-encoding falls back to all view', () => {
  expect(parseRoute(new URL('http://x/folder/%E0%A4%A')).view).toEqual({ kind: 'all' });
});

test('recent view defaults to last watched, newest first', () => {
  const r = parseRoute(new URL('http://x/recent'));
  expect(r).toMatchObject({ sort: 'viewed', order: 'desc' });
  expect(routeToUrl(r)).toBe('/recent');
  const byName = parseRoute(new URL('http://x/recent?sort=name&order=asc'));
  expect(byName).toMatchObject({ sort: 'name', order: 'asc' });
  expect(parseRoute(new URL(routeToUrl(byName), 'http://x'))).toEqual(byName);
});

test('viewChange resets sorting when entering or leaving recent', () => {
  const all = parseRoute(new URL('http://x/?sort=taken&order=desc'));
  expect(viewChange(all, { kind: 'recent' })).toEqual({ view: { kind: 'recent' }, q: '', image: null, sort: 'viewed', order: 'desc' });
  expect(viewChange(all, { kind: 'favorites' })).toEqual({ view: { kind: 'favorites' }, q: '', image: null });
  const recent = parseRoute(new URL('http://x/recent'));
  expect(viewChange(recent, { kind: 'folder', root: 'A', dir: '' }))
    .toEqual({ view: { kind: 'folder', root: 'A', dir: '' }, q: '', image: null, sort: 'name', order: 'asc' });
});

test('new sort values parse, old ones fall back', () => {
  for (const v of ['name', 'taken', 'date', 'rating', 'viewed']) {
    expect(parseRoute(new URL(`http://x/?sort=${v}`)).sort).toBe(v);
  }
  expect(parseRoute(new URL('http://x/?sort=duration')).sort).toBe('name');
  expect(routeToUrl({ ...parseRoute(new URL('http://x/')), image: 5 })).toBe('/?image=5');
});

test('map has its own address in all, favorites and recent', () => {
  for (const url of ['/?map=1', '/favorites?map=1', '/recent?map=1&image=5', '/?q=meer&map=1']) {
    const r = parseRoute(new URL(url, 'http://x'));
    expect(r.map).toBe(true);
    expect(routeToUrl(r)).toBe(url);
  }
  expect(parseRoute(new URL('http://x/?map=x')).map).toBe(false);
});

test('map stays between the three views and ends in a folder', () => {
  const r = parseRoute(new URL('http://x/?map=1'));
  expect(routeToUrl({ ...r, ...viewChange(r, { kind: 'favorites' }) })).toBe('/favorites?map=1');
  expect(routeToUrl({ ...r, ...viewChange(r, { kind: 'folder', root: 'A', dir: '' }) })).toBe('/folder/A');
  expect(parseRoute(new URL('http://x/folder/A?map=1')).map).toBe(false);
});
