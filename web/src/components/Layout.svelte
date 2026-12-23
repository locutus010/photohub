<script lang="ts">
  import { onMount } from 'svelte';
  import { ApiError, getFolders, listIds, logout, type FolderNode, type Status } from '../lib/api';
  import { route, navigate, viewChange } from '../lib/route';
  import { loadAlbums } from '../lib/albums';
  import { statusChanges } from '../lib/status';
  import { queryFromRoute } from '../lib/gallery';
  import type { IdList } from '../lib/rotation';
  import { showToast } from '../lib/toast';
  import Sidebar from './Sidebar.svelte';
  import Gallery from './Gallery.svelte';
  import StatusBadge from './StatusBadge.svelte';
  import Slideshow from './Slideshow.svelte';

  let { onloggedout }: { onloggedout: () => void } = $props();
  let folders = $state<FolderNode[]>([]);
  let lastStatus: Status | null = null;
  let gallery = $state<Gallery>();

  let folderError = $state('');
  async function loadFolders() {
    try {
      folders = await getFolders();
      folderError = '';
    } catch (err) {
      // 401 meldet api.ts und führt zur Anmeldung.
      if (!(err instanceof ApiError && err.status === 401)) folderError = 'Ordner konnten nicht geladen werden.';
    }
  }
  onMount(() => {
    loadFolders();
    loadAlbums();
  });

  // Nach einem Scan ändern sich Baum und Liste; fertige Vorschauen ersetzen Platzhalter.
  function onstatus(s: Status) {
    const changed = statusChanges(lastStatus, s);
    lastStatus = s;
    if (changed.library) {
      loadFolders();
      gallery?.libraryChanged();
    } else if (changed.previews) {
      gallery?.previewsProgressed();
    }
  }

  // Wurde das Bild aus der Galerie geöffnet, führt Schließen per Verlauf zurück (wie „Zurück“);
  // bei direkt aufgerufener Adresse wird der Eintrag ersetzt, statt die Seite zu verlassen.
  // Schließt eine Bildansicht, meldet die Galerie das Bild zum Aktualisieren.
  let openedInApp = false;
  let lastImage: number | null = $route.image;
  $effect(() => {
    const v = $route.image;
    if (v !== null && lastImage === null) openedInApp = true;
    if (v === null) openedInApp = false;
    if (lastImage !== null && v !== lastImage) gallery?.imageClosed(lastImage);
    lastImage = v;
  });
  function closeImage() {
    if (openedInApp) history.back();
    else navigate({ image: null }, true);
  }

  // Diashow über der Galerie; `endedOn` ist das Bild, auf dem sie endete (die Ansicht meldet es nicht als angesehen).
  let slideshow = $state.raw<(IdList & { startId: number | null }) | null>(null);
  let endedOn = $state<number | null>(null);
  let starting = false;
  async function onslideshow(startId?: number) {
    if (slideshow || starting) return;
    starting = true;
    try {
      const list = await listIds(queryFromRoute($route));
      if (list.ids.length === 0) showToast('Keine Bilder für die Diashow');
      else slideshow = { ...list, startId: startId ?? null };
    } catch {
      showToast('Diashow konnte nicht gestartet werden.');
    } finally {
      starting = false;
    }
  }
  function slideshowEnded(lastId: number | null) {
    slideshow = null;
    if (lastId === null) return;
    endedOn = lastId;
    if (lastId !== $route.image) navigate({ image: lastId }, $route.image !== null);
  }
  $effect(() => { if ($route.image === null) endedOn = null; });

  async function doLogout() {
    try { await logout(); } catch { /* trotzdem zur Anmeldung */ }
    onloggedout();
  }

</script>

<div class="shell">
  <header>
    <a class="brand" href="/" onclick={(e) => { e.preventDefault(); navigate(viewChange($route, { kind: 'all' })); }}>Photohub</a>
    <div class="status"><StatusBadge {onstatus} /></div>
    <button class="out" onclick={doLogout}>Abmelden</button>
  </header>
  <aside><Sidebar {folders} error={folderError} /></aside>
  <main>
    <Gallery bind:this={gallery} {onslideshow} onclose={closeImage} fromSlideshow={$route.image !== null && $route.image === endedOn} />
  </main>
</div>
{#if slideshow}
  <Slideshow ids={slideshow.ids} rotations={slideshow.rotations} startId={slideshow.startId} onend={slideshowEnded} />
{/if}

<style>
  .shell { height: 100%; display: grid; grid-template: 52px 1fr / 260px 1fr; }
  header { grid-column: 1 / -1; display: flex; align-items: center; gap: 16px; padding: 0 16px;
    border-bottom: 1px solid var(--line); background: var(--bg-side); }
  .brand { font-size: 17px; font-weight: 300; letter-spacing: 0.05em; color: var(--text); text-decoration: none; width: 228px; flex: none; }
  .status { flex: 1; min-width: 0; }
  .out { background: none; border: 0; color: var(--text-faint); padding: 4px 6px; }
  .out:hover { color: var(--text); }
  aside { background: var(--bg-side); border-right: 1px solid var(--line); overflow-y: auto; }
  main { overflow-y: auto; padding: 20px 28px; }
  @media (max-width: 760px) {
    .shell { grid-template: 52px auto 1fr / 1fr; }
    .brand { width: auto; }
    .status { display: none; }
    aside { max-height: 30vh; border-right: 0; border-bottom: 1px solid var(--line); }
  }
</style>
