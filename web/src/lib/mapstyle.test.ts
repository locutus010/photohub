import { expect, test } from 'vitest';
import type { StyleSpecification } from 'maplibre-gl';
import { ENGLISH_NAME, englishStyle } from './mapstyle';

type Layer = { id: string; type: string; maxzoom?: number; layout?: Record<string, unknown> };
const symbol = (id: string, field?: unknown): Layer =>
  ({ id, type: 'symbol', layout: { 'icon-image': 'x', ...(field === undefined ? {} : { 'text-field': field }) } });
const apply = (layers: object[]) =>
  englishStyle({ version: 8, sources: {}, layers } as unknown as StyleSpecification).layers as unknown as Layer[];

test('every way of writing a name becomes the English one', () => {
  const layers = [
    { id: 'bg', type: 'background' },
    symbol('stadt', ['coalesce', ['get', 'name_en'], ['get', 'name']]),
    symbol('fluss', '{name:latin} {name:nonlatin}'),
    symbol('pfeil'),
  ];
  const before = JSON.stringify(layers);
  const out = apply(layers);
  expect(out.map((l) => l.layout?.['text-field'])).toEqual([undefined, ENGLISH_NAME, ENGLISH_NAME, undefined]);
  expect(out[1].layout?.['icon-image']).toBe('x');
  expect(JSON.stringify(layers)).toBe(before); // die Vorlage bleibt unverändert
});

test('road shields lose text and icon together when the number is not latin', () => {
  const ref = ['to-string', ['get', 'ref']];
  const latin = ['<', ref, '\u0250'];
  expect(apply([symbol('schild', ref)])[0].layout)
    .toEqual({ 'text-field': ['case', latin, ref, ''], 'icon-image': ['case', latin, 'x', ''] });
  expect('総武1' < '\u0250').toBe(false);
  expect(['C1', '1;20', 'E 45', 'A9'].every((r) => r < '\u0250')).toBe(true);
});

test('buildings stay flat at every zoom', () => {
  expect(apply([
    { id: 'building', type: 'fill', 'source-layer': 'building', minzoom: 13, maxzoom: 14 },
    { id: 'park', type: 'fill', 'source-layer': 'park', maxzoom: 9 },
    { id: 'building-3d', type: 'fill-extrusion', 'source-layer': 'building' },
  ])).toEqual([
    { id: 'building', type: 'fill', 'source-layer': 'building', minzoom: 13 },
    { id: 'park', type: 'fill', 'source-layer': 'park', maxzoom: 9 },
  ]);
});
