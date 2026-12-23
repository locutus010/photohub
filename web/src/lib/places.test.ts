import { expect, test } from 'vitest';
import { placeLabel, placeOptions } from './places';

const p = (code: string, country: string, region: string, city: string, count: number) =>
  ({ key: `${code}/${region}/${city}`, code, country, region, city, count });

test('countries sum up their cities; twins carry their region', () => {
  const NBSP = '\u2003';
  expect(placeOptions([
    p('DE', 'Deutschland', '', '', 2), p('DE', 'Deutschland', 'Bayern', 'Neustadt', 3),
    p('DE', 'Deutschland', 'Hessen', 'Neustadt', 1), p('JP', 'Japan', 'Kyoto', 'Kyoto', 4),
  ])).toEqual([
    { value: 'DE', label: 'Deutschland (6)' },
    { value: 'DE/Bayern/Neustadt', label: NBSP + 'Neustadt, Bayern (3)' },
    { value: 'DE/Hessen/Neustadt', label: NBSP + 'Neustadt, Hessen (1)' },
    { value: 'JP', label: 'Japan (4)' },
    { value: 'JP/Kyoto/Kyoto', label: NBSP + 'Kyoto (4)' },
  ]);
  expect(placeOptions([])).toEqual([]);
});

test('umlauts sort like their base letter', () => {
  const list = [p('US', 'USA', '', '', 1), p('AT', 'Österreich', '', '', 1), p('IT', 'Italien', '', '', 1), p('EG', 'Ägypten', '', '', 1)];
  expect(placeOptions(list).map((o) => o.value)).toEqual(['EG', 'IT', 'AT', 'US']);
});

test('labels do not repeat equal names', () => {
  expect(placeLabel({ city: 'Kyoto', region: 'Kyoto', country: 'Japan' })).toBe('Kyoto, Japan');
  expect(placeLabel({ city: 'München', region: 'Bayern', country: 'Deutschland' })).toBe('München, Bayern, Deutschland');
  expect(placeLabel({ city: '', region: '', country: 'Namibia' })).toBe('Namibia');
  expect(placeLabel({ city: 'Singapur', region: '', country: 'Singapur' })).toBe('Singapur');
});
