export type Box = { index: number; x: number; y: number; width: number; height: number };

/**
 * Ordnet Bilder in Zeilen gleicher Höhe an. Jede Zeile wird auf die volle Breite
 * skaliert; die letzte, unvollständige Zeile bleibt bei `rowHeight`.
 * Unbekannte Maße (0) gelten als 4:3.
 */
export function justify(
  sizes: { w: number; h: number }[], containerWidth: number, rowHeight = 220, gap = 6,
): { boxes: Box[]; height: number } {
  const boxes: Box[] = [];
  if (sizes.length === 0 || containerWidth <= 0) return { boxes, height: 0 };
  const ratios = sizes.map((s) => (s.w > 0 && s.h > 0 ? s.w / s.h : 4 / 3));
  let y = 0;
  let row: number[] = [];
  let sum = 0; // Summe der Seitenverhältnisse der Zeile

  const flush = (full: boolean) => {
    const gaps = gap * (row.length - 1);
    const h = full ? (containerWidth - gaps) / sum : rowHeight;
    const rh = full ? Math.max(1, Math.round(h)) : rowHeight;
    let x = 0;
    row.forEach((idx, k) => {
      const last = k === row.length - 1;
      const width = full && last ? containerWidth - x : Math.max(1, Math.round(ratios[idx] * h));
      boxes.push({ index: idx, x, y, width, height: rh });
      x += width + gap;
    });
    y += rh + gap;
    row = [];
    sum = 0;
  };

  ratios.forEach((r, i) => {
    row.push(i);
    sum += r;
    if (sum * rowHeight + gap * (row.length - 1) >= containerWidth) flush(true);
  });
  if (row.length) flush(false);
  return { boxes, height: y - gap };
}
