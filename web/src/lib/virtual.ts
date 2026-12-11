import type { Box } from './justify';

/**
 * Bereich [start, end) der Kacheln, die den senkrechten Ausschnitt [top, bottom) schneiden.
 * `boxes` müssen nach y aufsteigend sortiert sein (wie von justify geliefert).
 */
export function visibleRange(boxes: readonly Box[], top: number, bottom: number): { start: number; end: number } {
  // erste Kachel, deren Unterkante unterhalb von top liegt
  let lo = 0, hi = boxes.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (boxes[mid].y + boxes[mid].height <= top) lo = mid + 1;
    else hi = mid;
  }
  const start = lo;
  // erste Kachel, deren Oberkante bei oder unterhalb von bottom liegt
  hi = boxes.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (boxes[mid].y < bottom) lo = mid + 1;
    else hi = mid;
  }
  return { start, end: Math.max(start, lo) };
}
