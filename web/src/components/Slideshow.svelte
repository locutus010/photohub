<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { fileUrl } from '../lib/api';
  import { isQuarter, type IdList } from '../lib/rotation';
  import { INTERVALS, createSlideshow, loadPrefs, order, savePrefs, type Slideshow } from '../lib/slideshow';

  let { ids, rotations, startId, onend }: {
    ids: number[];
    rotations: IdList['rotations'];
    startId: number | null;
    /** Die Diashow ist beendet; Übergabe der zuletzt gezeigten ID. */
    onend: (lastId: number | null) => void;
  } = $props();

  const prefs = loadPrefs();
  let interval = $state<number>(prefs.interval);
  let shuffle = $state(prefs.shuffle); // wirkt beim nächsten Start
  let paused = $state(false);
  let barVisible = $state(true);
  let root = $state<HTMLElement>();

  // Zwei übereinanderliegende Bilder für die Überblendung; die Ausrichtung aus den EXIF-Daten wendet der Browser an.
  let slots = $state<(number | null)[]>([null, null]);
  let front = $state(0);

  let show: Slideshow;
  let wake: { release(): Promise<void> } | null = null;
  let ended = false;

  function end() {
    if (ended) return;
    ended = true;
    const last = show?.stop() ?? null;
    wake?.release().catch(() => {});
    wake = null;
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    onend(last);
  }

  // Erst im Vollbild gilt „Vollbild verlassen“ als Ende der Diashow.
  let wasFullscreen = false;
  function onfullscreenchange() {
    if (document.fullscreenElement === root) wasFullscreen = true;
    else if (wasFullscreen) end();
  }

  let hideTimer: ReturnType<typeof setTimeout>;
  function wakeBar() {
    barVisible = true;
    clearTimeout(hideTimer);
    hideTimer = setTimeout(() => (barVisible = false), 2500);
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === ' ') {
      if (e.target instanceof HTMLButtonElement || e.target instanceof HTMLSelectElement) return;
      toggle();
    } else if (e.key === 'ArrowLeft') show.prev();
    else if (e.key === 'ArrowRight') show.next();
    else if (e.key === 'Escape') end();
    else {
      e.stopImmediatePropagation(); // andere Tasten (i, f …) gehören nicht der Bildansicht darunter
      return;
    }
    e.preventDefault();
    e.stopImmediatePropagation(); // die darunterliegende Bildansicht soll die Taste nicht sehen
    wakeBar();
  }

  function toggle() {
    show.toggle();
    paused = !paused;
  }

  function setInterval(v: number) {
    interval = v;
    show.setInterval(v);
    savePrefs({ interval: v as 3 | 5 | 10 | 20, shuffle });
  }
  function setShuffle(v: boolean) {
    shuffle = v;
    savePrefs({ interval: interval as 3 | 5 | 10 | 20, shuffle });
  }

  onMount(() => {
    // In der Fangphase, damit die Bildansicht darunter die Tasten nicht zuerst bekommt.
    window.addEventListener('keydown', onkeydown, true);
    show = createSlideshow({
      ids: order(ids, startId, shuffle),
      intervalMs: interval * 1000,
      load: (id) => {
        const i = new Image();
        i.src = fileUrl(id);
        return i.decode();
      },
      show: (id) => {
        const back = 1 - front;
        slots[back] = id;
        front = back;
      },
    });
    show.start();
    root?.focus();
    root?.requestFullscreen?.().catch(() => { /* Vollbild verweigert: Anzeige im Fenster */ });
    (navigator as Navigator & { wakeLock?: { request(t: 'screen'): Promise<{ release(): Promise<void> }> } })
      .wakeLock?.request('screen').then((l) => {
        if (ended) l.release().catch(() => {}); // Diashow endete, bevor die Sperre bewilligt war
        else wake = l;
      }, () => {});
    wakeBar();
  });
  onDestroy(() => {
    window.removeEventListener('keydown', onkeydown, true);
    clearTimeout(hideTimer);
    if (!ended) {
      ended = true;
      show?.stop();
      wake?.release().catch(() => {});
    }
  });
</script>

<svelte:document {onfullscreenchange} />

<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div bind:this={root} class="show" class:idle={!barVisible} role="dialog" aria-modal="true" aria-label="Diashow"
  tabindex="0" onmousemove={wakeBar} onpointerdown={wakeBar}>
  {#each slots as id, i (i)}
    {#if id !== null}
      {@const rotation = rotations[id] ?? 0}
      <img src={fileUrl(id)} alt="" draggable="false" class:on={front === i}
        class:quarter={isQuarter(rotation)} style:rotate={`${rotation}deg`} />
    {/if}
  {/each}
  <div class="bar" role="toolbar" aria-label="Diashow-Steuerung">
    <button type="button" onclick={() => { show.prev(); wakeBar(); }} aria-label="Zurück (←)" title="Zurück (←)">‹</button>
    <button type="button" onclick={toggle} aria-label={paused ? 'Weiter (Leertaste)' : 'Pause (Leertaste)'}
      title={paused ? 'Weiter (Leertaste)' : 'Pause (Leertaste)'}>{paused ? '▶' : '❚❚'}</button>
    <button type="button" onclick={() => { show.next(); wakeBar(); }} aria-label="Vor (→)" title="Vor (→)">›</button>
    <label>Intervall
      <select value={interval} onchange={(e) => setInterval(Number(e.currentTarget.value))}>
        {#each INTERVALS as s}<option value={s}>{s} s</option>{/each}
      </select>
    </label>
    <label class="check" title="Wirkt beim nächsten Start">
      <input type="checkbox" checked={shuffle} onchange={(e) => setShuffle(e.currentTarget.checked)} /> Zufall
    </label>
    <button type="button" class="end" onclick={end}>Beenden</button>
  </div>
</div>

<style>
  .show { position: fixed; inset: 0; z-index: 60; background: #000; cursor: default; container-type: size; }
  .show:focus { outline: none; }
  .show.idle { cursor: none; }
  img { position: absolute; left: 50%; top: 50%; width: 100%; height: 100%; translate: -50% -50%; object-fit: contain; opacity: 0;
    transition: opacity 600ms ease; user-select: none; -webkit-user-drag: none; }
  img.on { opacity: 1; }
  img.quarter { width: 100cqh; height: 100cqw; }
  .bar { position: absolute; left: 50%; bottom: 24px; transform: translateX(-50%); display: flex; align-items: center;
    gap: 10px; padding: 8px 12px; border: 1px solid var(--line); border-radius: var(--radius);
    background: var(--surface); color: var(--text-dim); font-size: 13px; transition: opacity 0.3s; }
  .idle .bar { opacity: 0; pointer-events: none; }
  button { min-width: 32px; height: 32px; padding: 0 10px; border: 1px solid var(--line); border-radius: var(--radius);
    background: var(--surface-hi); color: var(--text-dim); }
  button:hover { color: var(--text); border-color: var(--text-faint); }
  .end { color: var(--text); }
  label { display: flex; align-items: center; gap: 6px; }
  select { background: var(--surface-hi); color: var(--text); border: 1px solid var(--line); border-radius: var(--radius); padding: 4px 6px; }
  @media (max-width: 760px) { .bar { flex-wrap: wrap; justify-content: center; width: calc(100% - 24px); } }
</style>
