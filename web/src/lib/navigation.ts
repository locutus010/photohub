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
