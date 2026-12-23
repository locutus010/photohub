import type { Place, PlaceCount } from './api';

const byName = new Intl.Collator('de').compare;

export type PlaceOption = { value: string; label: string };

/** Einträge des Ortsfilters: je Land eine Zeile mit der Summe, darunter seine Städte, alphabetisch. */
export function placeOptions(places: readonly PlaceCount[]): PlaceOption[] {
  const countries = new Map<string, PlaceCount[]>();
  for (const p of places) countries.set(p.code, [...(countries.get(p.code) ?? []), p]);
  const out: PlaceOption[] = [];
  // Hier statt in der Datenbank sortiert: SQLite stellt „Ägypten“ und „Österreich“ ans Ende.
  const sorted = [...countries].sort(([, a], [, b]) => byName(a[0].country, b[0].country));
  for (const [code, list] of sorted) {
    list.sort((a, b) => byName(a.city, b.city) || byName(a.region, b.region));
    out.push({ value: code, label: `${list[0].country} (${list.reduce((n, p) => n + p.count, 0)})` });
    for (const p of list) {
      if (!p.city) continue; // nur das Land bekannt: in der Summe enthalten
      const twin = list.some((o) => o !== p && o.city === p.city);
      out.push({ value: p.key, label: `\u2003${p.city}${twin ? `, ${p.region}` : ''} (${p.count})` });
    }
  }
  return out;
}

/** "Kyoto, Japan"; die Region nur, wenn sie anders heißt als die Stadt. */
export const placeLabel = (p: Place): string =>
  [p.city, p.region !== p.city ? p.region : '', p.country].filter((s, i, a) => s && a.indexOf(s) === i).join(', ');
