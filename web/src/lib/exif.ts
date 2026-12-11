import type { ImageDTO } from './api';

/** Zahl mit höchstens `d` Nachkommastellen, deutsches Komma. */
function num(n: number, d: number): string {
  return String(Number(n.toFixed(d))).replace('.', ',');
}

const fixed = (n: number) => n.toFixed(5).replace('.', ',');

/** "2024-08-14T18:32:05+02:00" → "14.08.2024, 18:32" (Ortszeit der Aufnahme, ohne Umrechnung). */
export function formatTaken(raw: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})[T ](\d{2}):(\d{2})/.exec(raw);
  return m ? `${m[3]}.${m[2]}.${m[1]}, ${m[4]}:${m[5]}` : raw;
}

export function formatExposure(sec: number): string {
  if (sec > 0 && sec < 1) return `1/${Math.round(1 / sec)} s`;
  return `${num(sec, 1)} s`;
}

export const formatAperture = (f: number) => `f/${num(f, 1)}`;
export const formatFocal = (mm: number) => `${num(mm, 1)} mm`;
export const formatCoord = (lat: number, lon: number) => `${fixed(lat)}, ${fixed(lon)}`;

/** Link auf die Position in OpenStreetMap (Punkt mit Dezimalpunkt, 5 Nachkommastellen). */
export const osmLink = (lat: number, lon: number) =>
  `https://www.openstreetmap.org/?mlat=${lat.toFixed(5)}&mlon=${lon.toFixed(5)}#map=16/${lat.toFixed(5)}/${lon.toFixed(5)}`;

export function formatSize(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let n = bytes, i = 0;
  while (n >= 1000 && i < units.length - 1) { n /= 1000; i++; }
  return `${num(n, i >= 3 ? 2 : 1)} ${units[i]}`;
}

/** Nur vorhandene Felder, in fester Reihenfolge. Die Ortsangabe zeigt die Karte. */
export function detailRows(img: ImageDTO): { label: string; value: string }[] {
  const rows: { label: string; value: string }[] = [];
  const add = (label: string, value: string) => { if (value) rows.push({ label, value }); };

  add('Aufnahme', formatTaken(img.takenRaw));
  const camera = img.model && img.make && !img.model.toLowerCase().startsWith(img.make.toLowerCase())
    ? `${img.make} ${img.model}` : img.model || img.make;
  add('Kamera', camera);
  add('Objektiv', img.lens);
  add('Belichtung', [
    img.fNumber > 0 ? formatAperture(img.fNumber) : '',
    img.exposureTime > 0 ? formatExposure(img.exposureTime) : '',
    img.iso > 0 ? `ISO ${img.iso}` : '',
  ].filter(Boolean).join(' · '));
  add('Brennweite', img.focalLength > 0 ? formatFocal(img.focalLength) : '');
  add('Blitz', img.flash === null ? '' : img.flash ? 'ausgelöst' : 'nicht ausgelöst');
  add('Auflösung', img.width > 0 && img.height > 0 ? `${img.width} × ${img.height}` : '');
  add('Datei', [img.size > 0 ? formatSize(img.size) : '', img.format.toUpperCase()].filter(Boolean).join(' · '));
  add('Fehler', img.exifError);
  return rows;
}
