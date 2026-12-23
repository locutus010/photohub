import type { LayerSpecification, StyleSpecification } from 'maplibre-gl';

/**
 * Englischer Name, sonst die lateinische Schreibweise. Gibt es den Namen nur in anderer Schrift
 * (z. B. kleine Gewässer in Japan), bleibt er weg. `name_en` taugt nicht: ohne Übersetzung steht
 * dort der Name in der Landessprache.
 */
export const ENGLISH_NAME = ['coalesce', ['get', 'name:en'], ['get', 'name:latin'],
  ['case', ['has', 'name:nonlatin'], '', ['get', 'name']]];

/** Kürzel auf Straßenschildern beginnt mit lateinischem Zeichen oder Ziffer (nicht „総武1“). */
const LATIN_REF = ['<', ['to-string', ['get', 'ref']], '\u0250'];

function english(l: LayerSpecification): LayerSpecification {
  if (l.type !== 'symbol') return l;
  const field = l.layout?.['text-field'];
  const text = JSON.stringify(field ?? '');
  if (text.includes('name')) return { ...l, layout: { ...l.layout, 'text-field': ENGLISH_NAME as never } };
  if (!text.includes('ref')) return l;
  // Ohne lesbares Kürzel entfällt das ganze Schild, nicht nur die Schrift darauf.
  const only = (v: unknown) => ['case', LATIN_REF, v, ''] as never;
  const icon = l.layout?.['icon-image'];
  return { ...l, layout: { ...l.layout, 'text-field': only(field), ...(icon ? { 'icon-image': only(icon) } : {}) } };
}

/** Kartenstil mit englischer Beschriftung und flachen Gebäuden (3D-Häuser verdecken Orte neben den Pins). */
export function englishStyle(style: StyleSpecification): StyleSpecification {
  const layers = style.layers.filter((l) => l.type !== 'fill-extrusion').map((l) => {
    if (l.type !== 'fill' || l['source-layer'] !== 'building') return english(l);
    const { maxzoom: _, ...flat } = l; // in der Vorlage lösen die 3D-Häuser sie ab Stufe 14 ab
    return flat;
  });
  return { ...style, layers };
}
