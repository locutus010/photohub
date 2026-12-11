/** Nachbar von `id` in der ID-Liste der aktuellen Ansicht; null am Rand oder wenn `id` nicht enthalten ist. */
export function neighborId(ids: readonly number[], id: number, dir: 1 | -1): number | null {
  const i = ids.indexOf(id);
  if (i < 0) return null;
  return ids[i + dir] ?? null;
}

/** Position von `id` in der Liste (0-basiert) und Länge der Liste; null, wenn nicht enthalten. */
export function positionOf(ids: readonly number[], id: number): { index: number; total: number } | null {
  const i = ids.indexOf(id);
  return i < 0 ? null : { index: i, total: ids.length };
}
