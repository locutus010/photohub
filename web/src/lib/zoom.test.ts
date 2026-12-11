import { describe, expect, it } from 'vitest';
import { fitState, pan, toggleZoom, wheel } from './zoom';

const natural = { w: 4000, h: 3000 };
const fitted = { w: 1000, h: 750 };
const viewport = { w: 1200, h: 800 };

describe('zoom', () => {
  it('Umschalten: Einpassen -> Originalgröße -> Einpassen', () => {
    const z = toggleZoom(fitState(), natural, fitted, { x: 0, y: 0 });
    expect(z.scale).toBe(4);
    expect(toggleZoom(z, natural, fitted, { x: 0, y: 0 })).toEqual(fitState());
  });
  it('der Klickpunkt bleibt unter dem Zeiger', () => {
    const at = { x: 100, y: -50 }; // relativ zur Bildmitte
    const z = toggleZoom(fitState(), natural, fitted, at);
    // Bildpunkt unter dem Zeiger vorher: at; nachher: at = x + q * scale
    expect(z.x + at.x * z.scale).toBeCloseTo(at.x);
    expect(z.y + at.y * z.scale).toBeCloseTo(at.y);
  });
  it('pan hält das Bild im Sichtbereich', () => {
    const z = { scale: 4, x: 0, y: 0 };
    const p = pan(z, -99999, 99999, natural, fitted, viewport);
    expect(p.x).toBe(-(4000 - 1200) / 2);
    expect(p.y).toBe((3000 - 800) / 2);
  });
  it('pan zentriert, wenn das Bild kleiner als der Sichtbereich ist', () => {
    expect(pan({ scale: 1, x: 5, y: 5 }, 40, 40, natural, fitted, viewport)).toEqual({ scale: 1, x: 0, y: 0 });
  });
  it('wheel begrenzt auf Einpassen bis 4-fache Originalgröße', () => {
    let z = fitState();
    for (let i = 0; i < 200; i++) z = wheel(z, -100, { x: 0, y: 0 }, natural, fitted);
    expect(z.scale).toBeCloseTo(16);
    for (let i = 0; i < 400; i++) z = wheel(z, 100, { x: 0, y: 0 }, natural, fitted);
    expect(z).toEqual(fitState());
  });
});
