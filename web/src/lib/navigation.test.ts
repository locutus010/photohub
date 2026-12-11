import { describe, expect, it } from 'vitest';
import { neighborId, positionOf } from './navigation';

const ids = [10, 20, 30];

describe('neighborId', () => {
  it('Mitte liefert den Nachbarn', () => {
    expect(neighborId(ids, 20, 1)).toBe(30);
    expect(neighborId(ids, 20, -1)).toBe(10);
  });
  it('Ränder', () => {
    expect(neighborId(ids, 30, 1)).toBeNull();
    expect(neighborId(ids, 10, -1)).toBeNull();
  });
  it('Bild nicht in der Liste: kein Nachbar in beide Richtungen', () => {
    expect(neighborId(ids, 99, 1)).toBeNull();
    expect(neighborId(ids, 99, -1)).toBeNull();
  });
  it('leere Liste', () => expect(neighborId([], 10, 1)).toBeNull());
});

describe('positionOf', () => {
  it('Position und Anzahl', () => expect(positionOf(ids, 30)).toEqual({ index: 2, total: 3 }));
  it('nicht enthalten', () => expect(positionOf(ids, 99)).toBeNull());
});
