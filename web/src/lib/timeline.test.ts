import { expect, test } from 'vitest';
import { HEADER, layoutTimeline, missingPages, monthLabel, sectionAt, yearMarks } from './timeline';
import { visibleRange } from './virtual';

const months = [{ month: '2020-01', count: 9 }, { month: '2019-08', count: 1 }, { month: '', count: 2 }];
const sizes = Array.from({ length: 12 }, () => ({ w: 3, h: 2 }));

test('every month starts its own rows below its heading', () => {
  const { boxes, sections, height } = layoutTimeline(months, sizes, 1000);
  expect(boxes.map((b) => b.index)).toEqual([...Array(12).keys()]);
  expect(sections.map((s) => s.index)).toEqual([0, 9, 10]);
  for (const s of sections) {
    expect(boxes[s.index].y).toBe(s.y + HEADER);
    expect(boxes[s.index].x).toBe(0);
  }
  for (let i = 1; i < sections.length; i++) {
    const above = boxes[sections[i].index - 1];
    expect(sections[i].y).toBeGreaterThan(above.y + above.height);
  }
  expect(height).toBe(boxes[11].y + boxes[11].height);
  const seen = visibleRange(boxes, boxes[9].y, boxes[9].y + 1); // aufsteigend sortiert, also auffindbar
  expect([seen.start, seen.end]).toEqual([9, 10]);
});

test('an empty timeline has no height', () => {
  expect(layoutTimeline([], [], 1000)).toEqual({ boxes: [], sections: [], height: 0 });
  expect(sectionAt([], 100)).toBe(0);
});

test('labels name the month in German', () => {
  expect(['2019-08', '2020-03', ''].map(monthLabel)).toEqual(['August 2019', 'März 2020', 'Ohne Aufnahmedatum']);
});

test('sectionAt finds the month at a height, also outside', () => {
  const { sections, height } = layoutTimeline(months, sizes, 1000);
  expect([-5, 0, sections[1].y - 1, sections[1].y, height * 2].map((y) => sectionAt(sections, y))).toEqual([0, 0, 0, 1, 2]);
});

test('year marks appear once, keep their distance and skip undated images', () => {
  const at = (month: string, y: number) => ({ month, y, count: 1, index: 0 });
  const s = [at('2021-02', 0), at('2021-01', 100), at('2020-12', 105), at('2020-03', 300), at('2019-01', 600), at('', 900)];
  expect(yearMarks(s, 1000, 0.15)).toEqual([{ label: '2021', at: 0 }, { label: '2020', at: 0.3 }, { label: '2019', at: 0.6 }]);
});

test('only pages with unknown images in range are requested', () => {
  const ids = [...Array(25).keys()];
  const known = new Map(ids.slice(10, 20).map((i) => [i, 1]));
  expect(missingPages(ids, known, 0, 25, 10)).toEqual([0, 2]);
  expect(missingPages(ids, known, 12, 18, 10)).toEqual([]);
  expect(missingPages(ids, new Map(), 9, 11, 10)).toEqual([0, 1]);
  expect(missingPages(ids, new Map(), 5, 5, 10)).toEqual([]);
});
