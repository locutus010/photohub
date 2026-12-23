/** Drehung durch den Nutzer in Grad im Uhrzeigersinn, zusätzlich zur EXIF-Ausrichtung. */
export type Rotation = 0 | 90 | 180 | 270;
/** IDs einer Ansicht in Anzeigereihenfolge und die Drehung der gedrehten Bilder darin. */
export type IdList = { ids: number[]; rotations: Record<number, Rotation> };

export const nextRotation = (r: Rotation): Rotation => ((r + 90) % 360) as Rotation;

/** Viertel- und Dreivierteldrehung vertauschen Breite und Höhe. */
export const isQuarter = (r: Rotation): boolean => r % 180 !== 0;

/** Größe nach der Drehung. */
export const turned = (s: { w: number; h: number }, r: Rotation): { w: number; h: number } =>
  isQuarter(r) ? { w: s.h, h: s.w } : s;

/**
 * Speichert nacheinander statt gleichzeitig. Schnelle Klicks könnten den Server sonst in
 * vertauschter Reihenfolge erreichen, und ein älterer Winkel bliebe gespeichert.
 */
export function inOrder<T, R>(save: (v: T) => Promise<R>): (v: T) => Promise<R> {
  let tail: Promise<unknown> = Promise.resolve();
  return (v) => {
    const run = tail.then(() => save(v));
    tail = run.catch(() => { /* meldet der Aufrufer */ });
    return run;
  };
}

type Turned = { id: number; rotation: Rotation };

/** Drehung von Bild `id` aus der frischesten Quelle; null, solange sie noch unterwegs ist. */
export function knownRotation({ id, image, items, list, failed }: {
  id: number;
  /** Zuletzt geladenes Bild, eventuell noch das vorige. */
  image: Turned | null;
  /** Geladene Galerie-Einträge. */
  items: Turned[];
  list: IdList | null;
  /** Die Bilddaten konnten nicht geladen werden: dann ungedreht zeigen statt gar nicht. */
  failed: boolean;
}): Rotation | null {
  if (image?.id === id) return image.rotation;
  const item = items.find((i) => i.id === id);
  if (item) return item.rotation;
  if (list?.ids.includes(id)) return list.rotations[id] ?? 0;
  return failed ? 0 : null;
}
