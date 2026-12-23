import { expect, test } from 'vitest';
import { inOrder, isQuarter, knownRotation, nextRotation, turned } from './rotation';

test('nextRotation turns clockwise and wraps', () => {
  expect([nextRotation(0), nextRotation(90), nextRotation(180), nextRotation(270)]).toEqual([90, 180, 270, 0]);
});

test('quarter turns swap the sides, half turns do not', () => {
  expect([0, 90, 180, 270].map((r) => isQuarter(r as 0))).toEqual([false, true, false, true]);
  expect(turned({ w: 4, h: 3 }, 90)).toEqual({ w: 3, h: 4 });
  expect(turned({ w: 4, h: 3 }, 270)).toEqual({ w: 3, h: 4 });
  expect(turned({ w: 4, h: 3 }, 180)).toEqual({ w: 4, h: 3 });
});

test('inOrder sends one after the other, so the last value wins on the server', async () => {
  const started: number[] = [];
  const finish: (() => void)[] = [];
  const save = inOrder((v: number) => {
    started.push(v);
    return new Promise<void>((resolve) => finish.push(resolve));
  });
  const a = save(90), b = save(180);
  await Promise.resolve();
  expect(started).toEqual([90]);
  finish[0]();
  await a;
  await new Promise((r) => setTimeout(r));
  expect(started).toEqual([90, 180]);
  finish[1]();
  await b;
});

test('inOrder continues after a failure and reports it to its caller only', async () => {
  const save = inOrder((v: number) => (v === 90 ? Promise.reject(new Error('weg')) : Promise.resolve(v)));
  const a = save(90), b = save(180);
  await expect(a).rejects.toThrow('weg');
  await expect(b).resolves.toBe(180);
});

test('knownRotation prefers the freshest source and stays null while nothing is known', () => {
  const none = { id: 7, image: null, items: [], list: null, failed: false };
  expect(knownRotation(none)).toBeNull();
  expect(knownRotation({ ...none, failed: true })).toBe(0);
  const list = { ids: [6, 7], rotations: { 7: 90 as const } };
  expect(knownRotation({ ...none, list })).toBe(90);
  expect(knownRotation({ ...none, id: 6, list })).toBe(0); // in der Liste, nicht gedreht
  expect(knownRotation({ ...none, id: 8, list })).toBeNull(); // nicht in der Liste: noch unbekannt
  expect(knownRotation({ ...none, list, items: [{ id: 7, rotation: 180 }] })).toBe(180);
  expect(knownRotation({ ...none, list, image: { id: 7, rotation: 270 } })).toBe(270);
  expect(knownRotation({ ...none, image: { id: 6, rotation: 270 } })).toBeNull(); // noch das vorige Bild
});
