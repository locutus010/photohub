<script lang="ts">
  import { monthLabel, sectionAt, yearMarks, type Section } from '../lib/timeline';

  let { sections, height, top, viewHeight, onjump }: {
    sections: Section[];
    /** Höhe der ganzen Zeitleiste. */
    height: number;
    /** Oberkante des sichtbaren Ausschnitts in der Zeitleiste. */
    top: number;
    viewHeight: number;
    /** Springt zur Höhe `y`. */
    onjump: (y: number) => void;
  } = $props();

  let el = $state<HTMLElement>();
  /** Zeiger auf der Leiste: Anteil der Höhe. */
  let hover = $state<number | null>(null);
  let dragging = false;

  const marks = $derived(yearMarks(sections, height, 20 / Math.max(viewHeight, 1)));
  // Ein Pixel Spielraum: nach einem Sprung kann die Bildlaufposition gerundet sein.
  const current = $derived(sectionAt(sections, top + 1));
  const share = (y: number) => Math.min(1, Math.max(0, y / height));
  const hovered = $derived(hover === null ? null : sections[sectionAt(sections, hover * height)]);

  function at(e: PointerEvent) {
    const r = el!.getBoundingClientRect();
    return Math.min(1, Math.max(0, (e.clientY - r.top) / r.height));
  }
  const jump = (index: number) => onjump(sections[Math.min(sections.length - 1, Math.max(0, index))].y);

  function onpointerdown(e: PointerEvent) {
    if (e.button !== 0) return;
    dragging = true;
    el!.setPointerCapture(e.pointerId);
    hover = at(e);
    jump(sectionAt(sections, hover * height));
  }
  function onpointermove(e: PointerEvent) {
    hover = at(e);
    if (dragging) jump(sectionAt(sections, hover * height));
  }
  function onkeydown(e: KeyboardEvent) {
    const to = { ArrowDown: current + 1, ArrowUp: current - 1, PageDown: current + 12, PageUp: current - 12,
      Home: 0, End: sections.length - 1 }[e.key];
    if (to === undefined) return;
    e.preventDefault();
    jump(to);
  }
</script>

<div class="rail" bind:this={el} style:height={viewHeight + 'px'} role="slider" tabindex="0" aria-orientation="vertical"
  aria-label="Zu einem Monat springen" aria-valuemin={0} aria-valuemax={sections.length - 1} aria-valuenow={current}
  aria-valuetext={monthLabel(sections[current].month)}
  {onpointerdown} {onpointermove} {onkeydown}
  onpointerup={() => (dragging = false)} onpointercancel={() => (dragging = false)}
  onpointerleave={() => { if (!dragging) hover = null; }}>
  {#each marks as m (m.label)}<span class="year" style:top={`${m.at * 100}%`}>{m.label}</span>{/each}
  <span class="here" style:top={`${share(top) * 100}%`}></span>
  {#if hovered && hover !== null}
    <span class="bubble" style:top={`clamp(14px, ${hover * 100}%, calc(100% - 14px))`}>{monthLabel(hovered.month)}</span>
  {/if}
</div>

<style>
  .rail { position: sticky; top: 0; width: 44px; margin-right: -20px; cursor: pointer; touch-action: none; user-select: none;
    border-radius: var(--radius); }
  .rail:hover { background: var(--surface); }
  .year { position: absolute; right: 8px; font-size: 11px; line-height: 1; padding-top: 3px; color: var(--text-faint);
    font-variant-numeric: tabular-nums; pointer-events: none; }
  .here { position: absolute; left: 4px; right: 4px; height: 2px; background: var(--accent); pointer-events: none; }
  .bubble { position: absolute; right: 48px; translate: 0 -50%; white-space: nowrap; padding: 4px 10px; font-size: 13px;
    background: var(--surface-hi); border: 1px solid var(--accent); border-radius: var(--radius); pointer-events: none; z-index: 2; }
</style>
