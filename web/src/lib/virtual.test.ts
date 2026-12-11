import { describe, expect, it } from 'vitest';
import { visibleRange } from './virtual';
import { justify } from './justify';

// Zeilen zu 100 px Höhe, je zwei Kacheln.
const rows = (n: number) =>
  Array.from({ length: n * 2 }, (_, i) => ({ index: i, x: (i % 2) * 50, y: Math.floor(i / 2) * 100, width: 50, height: 100 }));

describe('visibleRange', () => {
  it('leer', () => expect(visibleRange([], 0, 1000)).toEqual({ start: 0, end: 0 }));
  it('alle Kacheln im Bereich', () => expect(visibleRange(rows(3), 0, 1000)).toEqual({ start: 0, end: 6 }));
  it('nur Zeilen, die den Bereich schneiden', () => {
    // Bereich 250–420: Zeilen 2 (200–300), 3 (300–400) und 4 (400–500)
    expect(visibleRange(rows(10), 250, 420)).toEqual({ start: 4, end: 10 });
  });
  it('Kante: Zeile endet genau am Bereichsanfang zählt nicht', () => {
    expect(visibleRange(rows(10), 200, 299)).toEqual({ start: 4, end: 6 });
  });
  it('Bereich unterhalb aller Kacheln', () => expect(visibleRange(rows(3), 5000, 6000)).toEqual({ start: 6, end: 6 }));
  it('Bereich oberhalb (negativ)', () => expect(visibleRange(rows(3), -500, -10)).toEqual({ start: 0, end: 0 }));
  it('große Liste aus justify: wenige Kacheln, zusammenhängend', () => {
    const { boxes, height } = justify(Array.from({ length: 100_000 }, () => ({ w: 4, h: 3 })), 1200);
    const r = visibleRange(boxes, height / 2, height / 2 + 3000);
    expect(r.end - r.start).toBeGreaterThan(0);
    expect(r.end - r.start).toBeLessThan(200);
    for (let i = r.start; i < r.end; i++) {
      expect(boxes[i].y + boxes[i].height).toBeGreaterThan(height / 2);
      expect(boxes[i].y).toBeLessThan(height / 2 + 3000);
    }
    expect(boxes[r.start - 1].y + boxes[r.start - 1].height).toBeLessThanOrEqual(height / 2);
    expect(boxes[r.end].y).toBeGreaterThanOrEqual(height / 2 + 3000);
  });
});
