import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { createSlideshow, loadPrefs, order, savePrefs } from './slideshow';

beforeEach(() => { vi.useFakeTimers(); localStorage.clear(); });
afterEach(() => vi.useRealTimers());

const flush = () => vi.advanceTimersByTimeAsync(0);

test('order ohne Zufall rotiert, sodass der Start vorn steht', () => {
  expect(order([1, 2, 3, 4], 3, false)).toEqual([3, 4, 1, 2]);
  expect(order([1, 2, 3, 4], null, false)).toEqual([1, 2, 3, 4]);
  expect(order([1, 2, 3, 4], 99, false)).toEqual([1, 2, 3, 4]);
});

test('order mit Zufall: Start vorn, alle genau einmal', () => {
  const r = order([1, 2, 3, 4, 5], 3, true, () => 0.3);
  expect(r[0]).toBe(3);
  expect([...r].sort()).toEqual([1, 2, 3, 4, 5]);
  expect(order([1, 2, 3], null, true, () => 0.5)).toHaveLength(3);
});

test('Einstellungen: Vorgabe, Speichern, ungültige Werte', () => {
  expect(loadPrefs()).toEqual({ interval: 5, shuffle: false });
  savePrefs({ interval: 10, shuffle: true });
  expect(loadPrefs()).toEqual({ interval: 10, shuffle: true });
  localStorage.setItem('ph-slideshow', '{"interval":7,"shuffle":1}');
  expect(loadPrefs()).toEqual({ interval: 5, shuffle: false });
  localStorage.setItem('ph-slideshow', 'kaputt');
  expect(loadPrefs()).toEqual({ interval: 5, shuffle: false });
});

function setup(ids: number[], load?: (id: number) => Promise<void>, extra: { loadTimeoutMs?: number } = {}) {
  const shown: number[] = [];
  const loads: number[] = [];
  const ld = vi.fn((id: number) => { loads.push(id); return load ? load(id) : Promise.resolve(); });
  const s = createSlideshow({ ids, intervalMs: 1000, load: ld, show: (id) => shown.push(id), ...extra });
  return { s, shown, loads };
}

test('start zeigt das erste Bild, danach im Takt das nächste; Endlosschleife', async () => {
  const { s, shown } = setup([1, 2, 3]);
  s.start();
  await flush();
  expect(shown).toEqual([1]);
  await vi.advanceTimersByTimeAsync(1000);
  expect(shown).toEqual([1, 2]);
  await vi.advanceTimersByTimeAsync(2000);
  expect(shown).toEqual([1, 2, 3, 1]);
  s.stop();
});

test('das nächste Bild wird direkt nach show geladen', async () => {
  const { s, shown, loads } = setup([1, 2, 3]);
  s.start();
  await flush();
  expect(shown).toEqual([1]);
  expect(loads).toEqual([1, 2]);
  await vi.advanceTimersByTimeAsync(1000);
  expect(loads).toEqual([1, 2, 3]);
  s.stop();
});

test('wartet auf das Laden und zeigt sofort nach dessen Ende', async () => {
  let release!: () => void;
  const { s, shown } = setup([1, 2], (id) => id === 2 ? new Promise<void>((r) => (release = r)) : Promise.resolve());
  s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(5000);
  expect(shown).toEqual([1]);
  release();
  await flush();
  expect(shown).toEqual([1, 2]);
  s.stop();
});

test('überspringt Bilder mit Ladefehler', async () => {
  const { s, shown } = setup([1, 2, 3], (id) => id === 2 ? Promise.reject(new Error('x')) : Promise.resolve());
  s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(1000);
  expect(shown).toEqual([1, 3]);
  s.stop();
});

test('überspringt Bilder, die das Zeitlimit überschreiten', async () => {
  const { s, shown } = setup([1, 2, 3], (id) => id === 2 ? new Promise<void>(() => {}) : Promise.resolve(), { loadTimeoutMs: 4000 });
  s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(1000);
  expect(shown).toEqual([1]);
  await vi.advanceTimersByTimeAsync(3100);
  expect(shown).toEqual([1, 3]);
  s.stop();
});

test('schlagen alle fehl, bleibt die Diashow ohne Endlosschleife stehen', async () => {
  const { s, shown, loads } = setup([1, 2, 3], () => Promise.reject(new Error('x')));
  s.start();
  await vi.advanceTimersByTimeAsync(60000);
  expect(shown).toEqual([]);
  expect(loads.length).toBeLessThanOrEqual(6);
  expect(vi.getTimerCount()).toBe(0);
});

test('pause hält an, resume startet den Zeitgeber neu', async () => {
  const { s, shown } = setup([1, 2, 3]);
  s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(600);
  s.pause();
  await vi.advanceTimersByTimeAsync(5000);
  expect(shown).toEqual([1]);
  s.resume();
  await vi.advanceTimersByTimeAsync(900);
  expect(shown).toEqual([1]);
  await vi.advanceTimersByTimeAsync(100);
  expect(shown).toEqual([1, 2]);
  s.toggle();
  await vi.advanceTimersByTimeAsync(5000);
  expect(shown).toEqual([1, 2]);
  s.stop();
});

test('next und prev blättern sofort und starten den Zeitgeber neu', async () => {
  const { s, shown } = setup([1, 2, 3]);
  s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(800);
  s.next();
  await flush();
  expect(shown).toEqual([1, 2]);
  await vi.advanceTimersByTimeAsync(900);
  expect(shown).toEqual([1, 2]);
  await vi.advanceTimersByTimeAsync(100);
  expect(shown).toEqual([1, 2, 3]);
  s.prev();
  await flush();
  expect(shown).toEqual([1, 2, 3, 2]);
  s.prev();
  s.prev();
  await flush();
  expect(shown.slice(-2)).toEqual([2, 3]); // schnelle Eingaben: nur das Ziel wird gezeigt
  s.stop();
});

test('next während der Pause blättert, ohne den Zeitgeber zu starten', async () => {
  const { s, shown } = setup([1, 2, 3]);
  s.start();
  await flush();
  s.pause();
  s.next();
  await flush();
  expect(shown).toEqual([1, 2]);
  await vi.advanceTimersByTimeAsync(5000);
  expect(shown).toEqual([1, 2]);
  s.stop();
});

test('stop liefert die zuletzt gezeigte ID und räumt Zeitgeber ab', async () => {
  const { s } = setup([1, 2, 3]);
  expect(s.stop()).toBeNull();
  const t = setup([1, 2, 3]);
  t.s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(1000);
  expect(t.s.stop()).toBe(2);
  expect(vi.getTimerCount()).toBe(0);
  await vi.advanceTimersByTimeAsync(5000);
  expect(t.shown).toEqual([1, 2]);
});

test('setInterval ändert den Takt', async () => {
  const { s, shown } = setup([1, 2, 3]);
  s.start();
  await flush();
  s.setInterval(3);
  await vi.advanceTimersByTimeAsync(2900);
  expect(shown).toEqual([1]);
  await vi.advanceTimersByTimeAsync(100);
  expect(shown).toEqual([1, 2]);
  s.stop();
});

test('Pause während des Ladens überspringt das Zielbild nicht', async () => {
  let release!: () => void;
  const { s, shown } = setup([1, 2, 3], (id) => (id === 2 ? new Promise<void>((r) => (release = r)) : Promise.resolve()));
  s.start();
  await flush();
  await vi.advanceTimersByTimeAsync(1000); // Wechsel zu 2 läuft, Laden hängt
  s.pause();
  release();
  await flush();
  s.resume();
  await vi.advanceTimersByTimeAsync(1000);
  expect(shown).toEqual([1, 2]);
  s.stop();
});
