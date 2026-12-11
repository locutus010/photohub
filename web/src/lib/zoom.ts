/**
 * Zoom relativ zur eingepassten Darstellung: `scale` 1 = eingepasst, Verschiebung in Pixeln.
 * Das Bild wird mit `translate(x, y) scale(scale)` um seine Mitte gezeichnet; Zeigerpositionen `at`
 * sind Abstände zur Bildmitte (bei Zoom 1 gleich zur Mitte der Bühne).
 */
export type ZoomState = { scale: number; x: number; y: number };
type Size = { w: number; h: number };
type Point = { x: number; y: number };

const MAX_FACTOR = 4;

export const fitState = (): ZoomState => ({ scale: 1, x: 0, y: 0 });

/** Maßstab der Originalgröße relativ zur eingepassten Darstellung. */
const naturalScale = (natural: Size, fitted: Size) => (fitted.w > 0 ? Math.max(1, natural.w / fitted.w) : 1);

/** Setzt den Maßstab so, dass der Bildpunkt unter `at` dort bleibt. */
function zoomAt(s: ZoomState, scale: number, at: Point): ZoomState {
  if (scale <= 1) return fitState();
  const k = scale / s.scale;
  return { scale, x: at.x - (at.x - s.x) * k, y: at.y - (at.y - s.y) * k };
}

export function toggleZoom(s: ZoomState, natural: Size, fitted: Size, at: Point): ZoomState {
  if (s.scale > 1) return fitState();
  return zoomAt(s, naturalScale(natural, fitted), at);
}

export function wheel(s: ZoomState, deltaY: number, at: Point, natural: Size, fitted: Size): ZoomState {
  const max = naturalScale(natural, fitted) * MAX_FACTOR;
  const scale = Math.min(max, Math.max(1, s.scale * Math.exp(-deltaY * 0.002)));
  return zoomAt(s, scale, at);
}

/** Verschiebt um (dx, dy), hält das Bild aber im Sichtbereich; ist es kleiner, bleibt es mittig. */
export function pan(s: ZoomState, dx: number, dy: number, _natural: Size, fitted: Size, viewport: Size): ZoomState {
  const limit = (shown: number, view: number) => Math.max(0, (shown - view) / 2);
  const lx = limit(fitted.w * s.scale, viewport.w);
  const ly = limit(fitted.h * s.scale, viewport.h);
  return {
    scale: s.scale,
    x: Math.min(lx, Math.max(-lx, s.x + dx)),
    y: Math.min(ly, Math.max(-ly, s.y + dy)),
  };
}
