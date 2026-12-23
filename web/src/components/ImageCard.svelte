<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import { patchImage, thumbUrl, type ImageDTO } from '../lib/api';
  import { navigate } from '../lib/route';
  import { showToast } from '../lib/toast';
  import { optimisticField } from '../lib/optimistic';
  import Stars from './Stars.svelte';
  import FavoriteButton from './FavoriteButton.svelte';
  import RotateButton from './RotateButton.svelte';
  import { inOrder, isQuarter, nextRotation, type Rotation } from '../lib/rotation';

  let { image, width, height, x, y, held = false, selected = false, selecting = false,
    onupdate, onhold, onrelease, onselect }: {
    image: ImageDTO; width: number; height: number; x: number; y: number;
    /** Die Kachel hat noch die Form von vor der Drehung: das Bild wird ganz eingepasst. */
    held?: boolean;
    selected?: boolean;
    /** Es ist schon etwas ausgewählt: ein Klick wählt aus, statt zu öffnen. */
    selecting?: boolean;
    /** Ändert Felder des Galerie-Eintrags; Änderungen erscheinen so sofort, Fehler setzen zurück. */
    onupdate: (id: number, fields: Partial<ImageDTO>) => void;
    /** Vor dem Drehen mit der Maus: die Anordnung soll stehen bleiben. */
    onhold: (id: number, rotation: Rotation) => void;
    /** Die Maus hat die Kachel verlassen. */
    onrelease: (id: number) => void;
    /** Auswahl umschalten; `range` = bis hierher auswählen (Umschalttaste). */
    onselect: (id: number, range: boolean) => void;
  } = $props();

  // Fest gemerkt (die Kacheln sind nach ID geschlüsselt): gilt auch noch, wenn die Kachel beim
  // Speichern schon aus dem Bild gescrollt ist.
  const id = untrack(() => image.id);

  const ready = $derived(image.previewState === 'done');
  const heic = $derived(image.format === 'heic');
  const where = $derived([image.root, image.dir].filter(Boolean).join(' / '));

  const failed = () => showToast('Änderung konnte nicht gespeichert werden.');
  const setRating = optimisticField(() => image.rating, (v) => onupdate(id, { rating: v }), (v) => patchImage(id, { rating: v }), failed);
  const setFavorite = optimisticField(() => image.favorite, (v) => onupdate(id, { favorite: v }), (v) => patchImage(id, { favorite: v }), failed);
  const setRotation = optimisticField(() => image.rotation, (v: Rotation) => onupdate(id, { rotation: v }),
    inOrder((v: Rotation) => patchImage(id, { rotation: v })), failed);

  function rotate(e: MouseEvent) {
    // detail 0 = per Tastatur ausgelöst; ohne Maus gibt es kein Verlassen der Kachel.
    if (e.detail > 0 && matchMedia('(hover: hover)').matches) onhold(id, image.rotation);
    setRotation(nextRotation(image.rotation));
  }
  onDestroy(() => onrelease(id));

  function open(e: MouseEvent) {
    if (selecting || e.shiftKey || e.ctrlKey || e.metaKey) onselect(id, e.shiftKey);
    else navigate({ image: id });
  }
</script>

<article class="card" class:selected class:selecting style:width={width + 'px'} style:height={height + 'px'} style:left={x + 'px'} style:top={y + 'px'}
  onpointerleave={() => onrelease(id)}>
  <button type="button" class="thumb" onclick={open}
    aria-label={`${image.name} ${selecting ? 'auswählen' : 'öffnen'}`}>
    {#if ready}
      <span class="pic">
        <img src={thumbUrl(image.id)} alt="" loading="lazy" decoding="async"
          class:quarter={isQuarter(image.rotation)} class:held style:rotate={`${image.rotation}deg`} />
      </span>
    {:else}
      <span class="ph" class:failed={image.previewState === 'failed'}>
        {image.previewState === 'failed' ? 'Keine Vorschau' : 'Vorschau wird erstellt …'}
      </span>
    {/if}
    <span class="marks">
      {#if heic}<span class="mark">HEIC</span>{/if}
      {#if image.gps}<span class="mark place" title="Mit Ortsangabe" aria-label="Mit Ortsangabe">
        <svg viewBox="0 0 24 24" width="11" height="11" aria-hidden="true"><path d="M12 2a6.5 6.5 0 0 0-6.5 6.5C5.5 13.4 12 22 12 22s6.5-8.6 6.5-13.5A6.5 6.5 0 0 0 12 2zm0 9a2.5 2.5 0 1 1 0-5 2.5 2.5 0 0 1 0 5z" /></svg>
      </span>{/if}
    </span>
  </button>
  <button type="button" class="pick" aria-pressed={selected} aria-label={`${image.name} auswählen`}
    title="Auswählen (Umschalt-Klick: Bereich)" onclick={(e) => onselect(id, e.shiftKey)}>
    <svg viewBox="0 0 24 24" width="22" height="22" aria-hidden="true"><circle cx="12" cy="12" r="9" /><path d="M7.8 12.3l2.8 2.8 5.6-6" /></svg>
  </button>
  <div class="over">
    <h3 title={where ? `${where} / ${image.name}` : image.name}>{image.name}</h3>
    <div class="row">
      <Stars value={image.rating} onchange={setRating} />
      <span class="tools">
        {#if ready}<RotateButton onclick={rotate} />{/if}
        <FavoriteButton value={image.favorite} onchange={setFavorite} />
      </span>
    </div>
  </div>
</article>

<style>
  .card { position: absolute; overflow: hidden; background: var(--surface); border: 1px solid var(--line);
    border-radius: var(--radius); box-sizing: border-box; }
  .card:hover, .card:focus-within { border-color: color-mix(in srgb, var(--accent) 55%, var(--line)); }
  .thumb { position: absolute; inset: 0; display: block; width: 100%; height: 100%; padding: 0; border: 0; background: none; }
  .pic { position: absolute; inset: 0; container-type: size; }
  img { position: absolute; left: 50%; top: 50%; width: 100%; height: 100%; translate: -50% -50%; object-fit: cover; }
  /* Quer gedreht: Breite und Höhe der Kachel vertauscht. */
  img.quarter { width: 100cqh; height: 100cqw; }
  img.held { object-fit: contain; }
  .ph { position: absolute; inset: 0; display: grid; place-items: center; padding: 8px; text-align: center;
    font-size: 12px; color: var(--text-faint); }
  .ph.failed { color: var(--warn); }
  .marks { position: absolute; left: 6px; top: 6px; display: flex; gap: 4px; }
  .mark { display: inline-flex; align-items: center; font-size: 11px; font-weight: 600; line-height: 1; padding: 3px 5px;
    border-radius: 3px; background: rgb(12 14 17 / 0.78); color: var(--accent); }
  .mark svg { fill: currentColor; }
  /* Wie die Bedienleiste: erst beim Darüberfahren. HEIC bleibt immer sichtbar. */
  .place { opacity: 0; transition: opacity 0.12s; }
  .card:hover .place, .card:focus-within .place { opacity: 1; }
  .over { position: absolute; left: 0; right: 0; bottom: 0; padding: 18px 8px 6px; opacity: 0; transition: opacity 0.12s;
    background: linear-gradient(to top, rgb(12 14 17 / 0.88), transparent); pointer-events: none; }
  .card:hover .over, .card:focus-within .over { opacity: 1; pointer-events: auto; }
  .pick { position: absolute; right: 2px; top: 2px; padding: 4px; border: 0; background: none; line-height: 0; opacity: 0;
    transition: opacity 0.12s; }
  .pick svg { fill: rgb(12 14 17 / 0.6); stroke: var(--text); stroke-width: 1.6; stroke-linecap: round; stroke-linejoin: round; }
  .pick path { fill: none; opacity: 0; }
  .pick:hover path { opacity: 0.6; }
  .card:hover .pick, .card:focus-within .pick, .selecting .pick { opacity: 1; }
  .pick[aria-pressed='true'] svg { fill: var(--accent); stroke: var(--accent-ink); }
  .pick[aria-pressed='true'] path { opacity: 1; stroke-width: 2.2; }
  .card.selected { border-color: var(--accent); box-shadow: 0 0 0 2px var(--accent); }
  .selected .pic { opacity: 0.7; }
  @media (hover: none) { .pick { opacity: 1; } .over { opacity: 1; pointer-events: auto; } .place { opacity: 1; } }
  h3 { margin: 0; font-size: 13px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  /* Schmale Hochformat-Kacheln: Drehen und Favorit rutschen unter die Sterne statt aus der Kachel. */
  .row { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; margin-top: 2px; }
  .tools { display: inline-flex; align-items: center; gap: 4px; margin-left: auto; }
</style>
