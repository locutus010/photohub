import type { Month } from './api';
import { justify, type Box } from './justify';

export const HEADER = 44;
const GAP = 18;

/** Überschrift eines Monats; `y` ist ihre Oberkante, `index` das erste Bild darunter. */
export type Section = Month & { y: number; index: number };

/** Ordnet jeden Monat für sich in Zeilen an, mit Platz für seine Überschrift. */
export function layoutTimeline(months: readonly Month[], sizes: readonly { w: number; h: number }[], width: number):
  { boxes: Box[]; sections: Section[]; height: number } {
  const boxes: Box[] = [];
  const sections: Section[] = [];
  let y = 0, index = 0;
  for (const m of months) {
    if (sections.length) y += GAP;
    sections.push({ ...m, y, index });
    y += HEADER;
    const part = justify(sizes.slice(index, index + m.count), width);
    for (const b of part.boxes) boxes.push({ ...b, index: b.index + index, y: b.y + y });
    y += part.height;
    index += m.count;
  }
  return { boxes, sections, height: y };
}

const NAMES = ['Januar', 'Februar', 'März', 'April', 'Mai', 'Juni', 'Juli', 'August', 'September', 'Oktober', 'November', 'Dezember'];

/** "2019-08" → "August 2019". */
export function monthLabel(month: string): string {
  const [y, m] = month.split('-').map(Number);
  return month ? `${NAMES[m - 1]} ${y}` : 'Ohne Aufnahmedatum';
}

/** Monat, in dem die Höhe `y` liegt. */
export function sectionAt(sections: readonly Section[], y: number): number {
  let lo = 0, hi = sections.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (sections[mid].y <= y) lo = mid + 1;
    else hi = mid;
  }
  return Math.max(0, lo - 1);
}

/** Jahreszahlen der Sprungleiste: Lage als Anteil der Höhe; zu dicht folgende entfallen. */
export function yearMarks(sections: readonly Section[], height: number, minGap: number): { label: string; at: number }[] {
  const out: { label: string; at: number }[] = [];
  let last = '';
  for (const s of sections) {
    const label = s.month ? s.month.slice(0, 4) : '';
    if (!label || label === last) continue;
    const at = s.y / height;
    if (out.length && at - out[out.length - 1].at < minGap) continue;
    last = label;
    out.push({ label, at });
  }
  return out;
}

/** Seiten (Nummern) mit Bildern aus [start, end), von denen noch Daten fehlen. */
export function missingPages(ids: readonly number[], known: ReadonlyMap<number, unknown>, start: number, end: number, size: number): number[] {
  const pages: number[] = [];
  for (let p = Math.floor(start / size); p * size < end; p++) {
    for (let i = Math.max(start, p * size); i < Math.min(end, (p + 1) * size, ids.length); i++) {
      if (!known.has(ids[i])) {
        pages.push(p);
        break;
      }
    }
  }
  return pages;
}
