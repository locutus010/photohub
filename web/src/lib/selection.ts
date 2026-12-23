/** Auswahl mehrerer Bilder; `anchor` ist das zuletzt einzeln gewählte (Beginn eines Bereichs). */
export type Selection = { ids: ReadonlySet<number>; anchor: number | null };

export const NONE: Selection = { ids: new Set(), anchor: null };

export function toggle(s: Selection, id: number): Selection {
  const ids = new Set(s.ids);
  if (!ids.delete(id)) ids.add(id);
  return { ids, anchor: id };
}

/**
 * Wählt alles vom Anker bis `id` in der Anzeigereihenfolge `order` dazu. Ohne brauchbaren Anker
 * nur das eine Bild.
 */
export function extend(s: Selection, id: number, order: readonly number[]): Selection {
  const a = s.anchor === null ? -1 : order.indexOf(s.anchor);
  const b = order.indexOf(id);
  const ids = new Set(s.ids);
  if (a < 0 || b < 0) return { ids: ids.add(id), anchor: id };
  for (let i = Math.min(a, b); i <= Math.max(a, b); i++) ids.add(order[i]);
  return { ids, anchor: s.anchor };
}

export const selectAll = (order: readonly number[]): Selection => ({ ids: new Set(order), anchor: null });

/** Behält nur, was noch in der Ansicht steht (nach „kein Favorit“ in „Favoriten“ zum Beispiel). */
export function keep(s: Selection, order: readonly number[]): Selection {
  const there = new Set(order);
  return {
    ids: new Set([...s.ids].filter((id) => there.has(id))),
    anchor: s.anchor !== null && there.has(s.anchor) ? s.anchor : null,
  };
}
