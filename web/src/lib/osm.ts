import L from 'leaflet';

export const MAX_ZOOM = 19;

/** Kartenhintergrund von OpenStreetMap samt vorgeschriebener Namensnennung; lädt der Browser direkt. */
export const osmLayer = () => L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
  maxZoom: MAX_ZOOM,
  attribution: '© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>-Mitwirkende',
});
