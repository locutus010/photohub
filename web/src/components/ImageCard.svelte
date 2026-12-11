<script lang="ts">
  import { patchImage, thumbUrl, type ImageDTO } from '../lib/api';
  import { navigate } from '../lib/route';
  import { showToast } from '../lib/toast';
  import { optimisticField } from '../lib/optimistic';
  import Stars from './Stars.svelte';
  import FavoriteButton from './FavoriteButton.svelte';

  let { image, width, height, x, y }: { image: ImageDTO; width: number; height: number; x: number; y: number } = $props();

  // Überschreibbare Ableitungen: Änderungen erscheinen sofort, Fehler setzen zurück.
  let rating = $derived(image.rating);
  let favorite = $derived(image.favorite);

  const ready = $derived(image.previewState === 'done');
  const heic = $derived(image.format === 'heic');
  const where = $derived([image.root, image.dir].filter(Boolean).join(' / '));

  const failed = () => showToast('Änderung konnte nicht gespeichert werden.');
  const setRating = optimisticField(() => rating, (v) => (rating = v), (v) => patchImage(image.id, { rating: v }), failed);
  const setFavorite = optimisticField(() => favorite, (v) => (favorite = v), (v) => patchImage(image.id, { favorite: v }), failed);

  const open = () => navigate({ image: image.id });
</script>

<article class="card" style:width={width + 'px'} style:height={height + 'px'} style:left={x + 'px'} style:top={y + 'px'}>
  <button type="button" class="thumb" onclick={open} aria-label={`${image.name} öffnen`}>
    {#if ready}
      <img src={thumbUrl(image.id)} alt="" loading="lazy" decoding="async" />
    {:else}
      <span class="ph" class:failed={image.previewState === 'failed'}>
        {image.previewState === 'failed' ? 'Keine Vorschau' : 'Vorschau wird erstellt …'}
      </span>
    {/if}
    <span class="marks">
      {#if heic}<span class="mark">HEIC</span>{/if}
      {#if image.gps}<span class="mark" title="Mit Ortsangabe" aria-label="Mit Ortsangabe">
        <svg viewBox="0 0 24 24" width="11" height="11" aria-hidden="true"><path d="M12 2a6.5 6.5 0 0 0-6.5 6.5C5.5 13.4 12 22 12 22s6.5-8.6 6.5-13.5A6.5 6.5 0 0 0 12 2zm0 9a2.5 2.5 0 1 1 0-5 2.5 2.5 0 0 1 0 5z" /></svg>
      </span>{/if}
    </span>
  </button>
  <div class="over">
    <h3 title={where ? `${where} / ${image.name}` : image.name}>{image.name}</h3>
    <div class="row">
      <Stars value={rating} onchange={setRating} />
      <FavoriteButton value={favorite} onchange={setFavorite} />
    </div>
  </div>
</article>

<style>
  .card { position: absolute; overflow: hidden; background: var(--surface); border: 1px solid var(--line);
    border-radius: var(--radius); box-sizing: border-box; }
  .card:hover, .card:focus-within { border-color: color-mix(in srgb, var(--accent) 55%, var(--line)); }
  .thumb { position: absolute; inset: 0; display: block; width: 100%; height: 100%; padding: 0; border: 0; background: none; }
  img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; }
  .ph { position: absolute; inset: 0; display: grid; place-items: center; padding: 8px; text-align: center;
    font-size: 12px; color: var(--text-faint); }
  .ph.failed { color: var(--warn); }
  .marks { position: absolute; left: 6px; top: 6px; display: flex; gap: 4px; }
  .mark { display: inline-flex; align-items: center; font-size: 11px; font-weight: 600; line-height: 1; padding: 3px 5px;
    border-radius: 3px; background: rgb(12 14 17 / 0.78); color: var(--accent); }
  .mark svg { fill: currentColor; }
  .over { position: absolute; left: 0; right: 0; bottom: 0; padding: 18px 8px 6px; opacity: 0; transition: opacity 0.12s;
    background: linear-gradient(to top, rgb(12 14 17 / 0.88), transparent); pointer-events: none; }
  .card:hover .over, .card:focus-within .over { opacity: 1; pointer-events: auto; }
  @media (hover: none) { .over { opacity: 1; pointer-events: auto; } }
  h3 { margin: 0; font-size: 13px; font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .row { display: flex; align-items: center; justify-content: space-between; margin-top: 2px; }
</style>
