export const INTERVALS = [3, 5, 10, 20] as const;
export type SlideshowPrefs = { interval: 3 | 5 | 10 | 20; shuffle: boolean };

const KEY = 'ph-slideshow';
const DEFAULT: SlideshowPrefs = { interval: 5, shuffle: false };

export function loadPrefs(): SlideshowPrefs {
  try {
    const p = JSON.parse(localStorage.getItem(KEY) ?? 'null');
    const interval = INTERVALS.find((i) => i === p?.interval);
    if (interval) return { interval, shuffle: p.shuffle === true };
  } catch { /* ungültig: Vorgabe */ }
  return { ...DEFAULT };
}

export function savePrefs(p: SlideshowPrefs): void {
  try { localStorage.setItem(KEY, JSON.stringify(p)); } catch { /* voll oder gesperrt */ }
}

/** Reihenfolge der Diashow: `startId` steht vorn; ohne Zufall folgt die Liste rotiert, mit Zufall der gemischte Rest. */
export function order(ids: number[], startId: number | null, shuffle: boolean, rand: () => number = Math.random): number[] {
  const at = startId === null ? -1 : ids.indexOf(startId);
  const start = Math.max(at, 0);
  if (!shuffle) return [...ids.slice(start), ...ids.slice(0, start)];
  const rest = ids.filter((_, i) => i !== at);
  for (let i = rest.length - 1; i > 0; i--) {
    const j = Math.floor(rand() * (i + 1));
    [rest[i], rest[j]] = [rest[j], rest[i]];
  }
  return at >= 0 ? [ids[at], ...rest] : rest;
}

export type Slideshow = {
  start(): void; pause(): void; resume(): void; toggle(): void;
  next(): void; prev(): void; stop(): number | null; // gibt die zuletzt gezeigte ID zurück
  setInterval(s: number): void;
};

export function createSlideshow(opts: {
  ids: number[]; intervalMs: number;
  load: (id: number) => Promise<void>;
  show: (id: number) => void;
  timers?: { set: typeof setTimeout; clear: typeof clearTimeout };
  loadTimeoutMs?: number;
}): Slideshow {
  const { ids, load, show } = opts;
  const n = ids.length;
  const set = opts.timers?.set ?? ((f: () => void, ms?: number) => setTimeout(f, ms)) as typeof setTimeout;
  const clear = opts.timers?.clear ?? ((t?: Parameters<typeof clearTimeout>[0]) => clearTimeout(t)) as typeof clearTimeout;
  const loadTimeoutMs = opts.loadTimeoutMs ?? 15000;
  let intervalMs = opts.intervalMs;

  let cur = -1; // Index des gezeigten Bildes
  let pos = -1; // Index, zu dem gerade gewechselt wird (sofort aktuell, damit schnelle Eingaben zählen)
  let gen = 0; // erhöht sich bei jedem Eingriff; veraltete Abläufe brechen ab
  let paused = false;
  let stopped = false;
  let timer: ReturnType<typeof setTimeout> | null = null;
  const loaded = new Map<number, Promise<boolean>>();

  const wrap = (i: number) => ((i % n) + n) % n;

  /** Lädt das Bild mit Zeitlimit; Ergebnis false bei Fehler oder Überschreitung. Zwischengespeichert je Index. */
  function ready(i: number): Promise<boolean> {
    let p = loaded.get(i);
    if (!p) {
      p = new Promise<boolean>((resolve) => {
        const t = set(() => resolve(false), loadTimeoutMs);
        load(ids[i]).then(() => resolve(true), () => resolve(false)).finally(() => clear(t));
      });
      loaded.set(i, p);
    }
    return p;
  }

  function clearTimer() {
    if (timer !== null) clear(timer);
    timer = null;
  }

  function schedule() {
    clearTimer();
    if (paused || stopped) return;
    timer = set(() => { timer = null; void goTo(wrap(pos + 1), 1, false); }, intervalMs);
  }

  /** Zeigt Bild `i`; ist es nicht ladbar, wird in Richtung `dir` weitergesucht, höchstens einmal rundum. */
  async function goTo(i: number, dir: 1 | -1, restart: boolean) {
    if (n === 0 || stopped) return;
    const my = ++gen;
    pos = i;
    clearTimer();
    for (let tries = 0; tries < n; tries++, i = wrap(i + dir)) {
      const ok = await ready(i);
      if (my !== gen) return;
      if (!ok) continue;
      cur = pos = i;
      show(ids[i]);
      if (n > 1) void ready(wrap(i + 1));
      if (restart || !paused) schedule();
      return;
    }
    pos = cur; // alle Bilder fehlgeschlagen: stehen bleiben
  }

  return {
    start() { stopped = false; paused = false; cur = pos = -1; void goTo(0, 1, true); },
    pause() { if (stopped) return; paused = true; gen++; pos = cur; clearTimer(); }, // ein noch ladendes Ziel gilt nicht als gezeigt
    resume() {
      if (stopped || !paused) return;
      paused = false;
      if (cur >= 0) schedule(); else void goTo(0, 1, true);
    },
    toggle() { if (paused) this.resume(); else this.pause(); },
    next() { void goTo(wrap(pos + 1), 1, !paused); },
    prev() { void goTo(wrap(pos - 1), -1, !paused); },
    stop() {
      stopped = true;
      gen++;
      clearTimer();
      return cur >= 0 ? ids[cur] : null;
    },
    setInterval(s: number) {
      intervalMs = s * 1000;
      if (timer !== null) schedule();
    },
  };
}
