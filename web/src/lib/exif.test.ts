import { describe, expect, it } from 'vitest';
import type { ImageDTO } from './api';
import {
  detailRows, formatAperture, formatCoord, formatExposure, formatFocal, formatSize, formatTaken, osmLink,
} from './exif';

const base: ImageDTO = {
  id: 1, root: 'a', dir: '', name: 'x', size: 0, mtime: '', format: 'png', width: 0, height: 0, rotation: 0,
  takenRaw: '', make: '', model: '', lens: '', fNumber: 0, exposureTime: 0, iso: 0, focalLength: 0,
  flash: null, gps: null, place: null, rating: 0, favorite: false, lastViewed: null, tags: [], previewState: 'done', exifError: '',
};

describe('Formate', () => {
  it('Aufnahmezeit', () => {
    expect(formatTaken('2024-08-14T18:32:05+02:00')).toBe('14.08.2024, 18:32');
    expect(formatTaken('')).toBe('');
  });
  it('Belichtung', () => {
    expect(formatExposure(0.004)).toBe('1/250 s');
    expect(formatExposure(0.5)).toBe('1/2 s');
    expect(formatExposure(2)).toBe('2 s');
    expect(formatExposure(1.3)).toBe('1,3 s');
  });
  it('Blende, Brennweite, Koordinaten, Größe', () => {
    expect(formatAperture(1.8)).toBe('f/1,8');
    expect(formatAperture(8)).toBe('f/8');
    expect(formatFocal(6.86)).toBe('6,9 mm');
    expect(formatFocal(50)).toBe('50 mm');
    expect(formatCoord(44.4123, 8.9321)).toBe('44,41230, 8,93210');
    expect(formatSize(2_150_000)).toBe('2,1 MB');
  });
});

describe('detailRows', () => {
  it('PNG ohne EXIF: nur Auflösung und Datei', () => {
    const rows = detailRows({ ...base, width: 800, height: 600, size: 1500, format: 'png' });
    expect(rows).toEqual([
      { label: 'Auflösung', value: '800 × 600' },
      { label: 'Datei', value: '1,5 KB · PNG' },
    ]);
  });
  it('iPhone-Bild', () => {
    const rows = detailRows({
      ...base, format: 'heic', size: 2_150_000, width: 4032, height: 3024,
      takenRaw: '2024-08-14T18:32:05+02:00', make: 'Apple', model: 'Apple iPhone 15',
      lens: 'iPhone 15 Rückkamera', fNumber: 1.8, exposureTime: 0.004, iso: 80, focalLength: 6.86, flash: false,
    });
    expect(rows).toEqual([
      { label: 'Aufnahme', value: '14.08.2024, 18:32' },
      { label: 'Kamera', value: 'Apple iPhone 15' },
      { label: 'Objektiv', value: 'iPhone 15 Rückkamera' },
      { label: 'Belichtung', value: 'f/1,8 · 1/250 s · ISO 80' },
      { label: 'Brennweite', value: '6,9 mm' },
      { label: 'Blitz', value: 'nicht ausgelöst' },
      { label: 'Auflösung', value: '4032 × 3024' },
      { label: 'Datei', value: '2,1 MB · HEIC' },
    ]);
  });
  it('Hersteller wird vorangestellt, Blitz ausgelöst, Fehler', () => {
    const rows = detailRows({ ...base, make: 'Canon', model: 'EOS R5', flash: true, exifError: 'kaputt', format: 'jpeg' });
    expect(rows.find((r) => r.label === 'Kamera')?.value).toBe('Canon EOS R5');
    expect(rows.find((r) => r.label === 'Blitz')?.value).toBe('ausgelöst');
    expect(rows.at(-1)).toEqual({ label: 'Fehler', value: 'kaputt' });
  });
});

describe('osmLink', () => {
  it('baut den OpenStreetMap-Link mit 5 Nachkommastellen', () => {
    expect(osmLink(-33.8568, 151.2153)).toBe(
      'https://www.openstreetmap.org/?mlat=-33.85680&mlon=151.21530#map=16/-33.85680/151.21530',
    );
  });
});
