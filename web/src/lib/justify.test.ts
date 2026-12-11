import { expect, test } from 'vitest';
import { justify } from './justify';

const rowsOf = (boxes: { y: number }[]) => [...new Set(boxes.map((b) => b.y))];

test('letzte Zeile wird nicht gestreckt', () => {
  const { boxes, height } = justify(Array.from({ length: 3 }, () => ({ w: 4000, h: 3000 })), 2000);
  expect(rowsOf(boxes)).toHaveLength(1);
  for (const b of boxes) expect(b.height).toBe(220);
  expect(height).toBe(220);
});

test('volle Zeilen füllen die Breite, Seitenverhältnis bleibt', () => {
  const W = 1000, gap = 6;
  const { boxes } = justify(Array.from({ length: 10 }, () => ({ w: 3000, h: 2000 })), W);
  const ys = rowsOf(boxes);
  expect(ys.length).toBeGreaterThan(1);
  ys.slice(0, -1).forEach((y) => {
    const row = boxes.filter((b) => b.y === y);
    const total = row.reduce((s, b) => s + b.width, 0) + gap * (row.length - 1);
    expect(Math.abs(total - W)).toBeLessThanOrEqual(1);
  });
  for (const b of boxes) {
    expect(Math.abs(b.width / b.height / 1.5 - 1)).toBeLessThan(0.01);
    expect(b.height).toBeGreaterThanOrEqual(150);
    expect(b.height).toBeLessThanOrEqual(330);
  }
});

test('unbekannte Maße gelten als 4:3', () => {
  const a = justify([{ w: 0, h: 100 }], 2000).boxes[0];
  const b = justify([{ w: 100, h: 0 }], 2000).boxes[0];
  const c = justify([{ w: 4, h: 3 }], 2000).boxes[0];
  expect(a).toEqual(c);
  expect(b).toEqual(c);
});

test('Panorama bekommt eigene Zeile ohne Überlauf', () => {
  const { boxes } = justify([{ w: 20000, h: 1000 }, { w: 3000, h: 2000 }], 1000);
  expect(boxes[0].x).toBe(0);
  expect(boxes[0].width).toBe(1000);
  expect(boxes[0].height).toBeLessThan(220);
  expect(boxes[1].y).toBeGreaterThan(boxes[0].y);
});

test('leere Liste hat Höhe 0', () => {
  expect(justify([], 1000)).toEqual({ boxes: [], height: 0 });
});
