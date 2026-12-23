import { expect, test } from 'vitest';
import { extend, keep, NONE, selectAll, toggle } from './selection';

const ids = (s: { ids: ReadonlySet<number> }) => [...s.ids].sort((a, b) => a - b);
const order = [5, 3, 9, 1, 7];

test('toggle adds and removes without touching the old selection', () => {
  const a = toggle(NONE, 3);
  const b = toggle(a, 9);
  expect(ids(b)).toEqual([3, 9]);
  expect(ids(toggle(b, 3))).toEqual([9]);
  expect(ids(a)).toEqual([3]);
  expect(ids(NONE)).toEqual([]);
});

test('extend selects the range in display order, in both directions, from a fixed anchor', () => {
  const a = toggle(NONE, 9);
  expect(ids(extend(a, 7, order))).toEqual([1, 7, 9]);
  expect(ids(extend(extend(a, 1, order), 5, order))).toEqual([1, 3, 5, 9]);
});

test('extend without a usable anchor selects just that image', () => {
  expect(ids(extend(NONE, 3, order))).toEqual([3]);
  expect(ids(extend(toggle(NONE, 42), 3, order))).toEqual([3, 42]);
});

test('keep drops what left the view, including the anchor', () => {
  const s = toggle(toggle(NONE, 3), 9);
  expect(keep(s, [3, 1])).toEqual({ ids: new Set([3]), anchor: null });
  expect(ids(keep(selectAll(order), order))).toEqual([1, 3, 5, 7, 9]);
});
