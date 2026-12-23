import L from 'leaflet';
import type { StyleSpecification } from 'maplibre-gl';
import { englishStyle } from './mapstyle';

export const MAX_ZOOM = 19;

const STYLE_URL = 'https://tiles.openfreemap.org/styles/liberty';
const ATTRIBUTION = '<a href="https://openfreemap.org">OpenFreeMap</a> © <a href="https://www.openmaptiles.org/">OpenMapTiles</a>'
  + ' © <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>-Mitwirkende';

// MapLibre (rund 1 MB) wird erst mit der ersten Karte geladen; die Startseite bleibt klein.
async function load() {
  const [gl, worker, { maplibreGL }, res] = await Promise.all([
    import('maplibre-gl'),
    import('maplibre-gl/dist/maplibre-gl-worker.mjs?url'),
    import('@maplibre/maplibre-gl-leaflet'),
    fetch(STYLE_URL),
  ]);
  if (!res.ok) throw new Error(`Kartenstil: Fehler ${res.status}`);
  gl.setWorkerUrl(new URL(worker.default, location.href).href);
  return { maplibreGL, style: englishStyle((await res.json()) as StyleSpecification) };
}
let loaded: ReturnType<typeof load> | null = null;

/**
 * Legt den Kartenhintergrund mit englischer Beschriftung unter die Karte (OpenStreetMap-Daten von
 * OpenFreeMap, der Browser lädt sie direkt). Ohne Internet oder WebGL bleiben Pins auf leerem Grund.
 */
export async function addBaseMap(map: L.Map): Promise<void> {
  let removed = false;
  map.once('unload', () => (removed = true));
  try {
    loaded ??= load();
    const { maplibreGL, style } = await loaded;
    if (removed) return;
    maplibreGL({ style, attributionControl: { customAttribution: ATTRIBUTION } }).addTo(map);
  } catch (err) {
    loaded = null; // die nächste Karte versucht es erneut
    console.warn('Kartenhintergrund konnte nicht geladen werden', err);
  }
}
