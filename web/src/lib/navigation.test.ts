import { describe, expect, it } from 'vitest';
import { neighbor, needsMoreToFind } from './navigation';

const items = [{ id: 10 }, { id: 20 }, { id: 30 }];

describe('neighbor', () => {
  it('Mitte liefert den Nachbarn', () => {
    expect(neighbor(items, 3, 20, 1)).toEqual({ id: 30 });
    expect(neighbor(items, 3, 20, -1)).toEqual({ id: 10 });
  });
  it('letztes geladenes Element bei größerem total: needMore', () => {
    expect(neighbor(items, 9, 30, 1)).toEqual({ needMore: true });
  });
  it('Ränder', () => {
    expect(neighbor(items, 3, 30, 1)).toEqual({ edge: true });
    expect(neighbor(items, 9, 10, -1)).toEqual({ edge: true });
  });
  it('unbekannte ID', () => {
    expect(neighbor(items, 3, 99, 1)).toEqual({ edge: true });
  });
});

describe('needsMoreToFind', () => {
  const items = [{ id: 1 }, { id: 2 }];
  it('lädt nach, wenn das Bild fehlt und es mehr gibt', () => expect(needsMoreToFind(items, 10, 9)).toBe(true));
  it('nicht, wenn das Bild geladen ist', () => expect(needsMoreToFind(items, 10, 2)).toBe(false));
  it('nicht, wenn alles geladen ist', () => expect(needsMoreToFind(items, 2, 9)).toBe(false));
});
