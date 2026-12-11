/** Nachbar von `id` in der geladenen Liste. `needMore`: Ende der geladenen Liste, es gibt aber weitere. */
export function neighbor(
  items: { id: number }[], total: number, id: number, dir: 1 | -1,
): { id: number } | { needMore: true } | { edge: true } {
  const i = items.findIndex((it) => it.id === id);
  if (i < 0) return { edge: true };
  const next = items[i + dir];
  if (next) return { id: next.id };
  if (dir === 1 && total > items.length) return { needMore: true };
  return { edge: true };
}

/** Das Bild fehlt in der geladenen Liste, es gibt aber noch weitere Einträge (Aufruf per Adresse tief in der Liste). */
export function needsMoreToFind(items: { id: number }[], total: number, id: number): boolean {
  return total > items.length && !items.some((it) => it.id === id);
}
