<script lang="ts">
  import { ApiError, createAlbum, type FolderNode } from '../lib/api';
  import { albums, loadAlbums } from '../lib/albums';
  import { showToast } from '../lib/toast';
  import { route, navigate, routeToUrl, viewChange, type View } from '../lib/route';
  import AlbumName from './AlbumName.svelte';
  import FolderTree from './FolderTree.svelte';

  let { folders, error = '' }: { folders: FolderNode[]; error?: string } = $props();

  const entries: { label: string; view: View }[] = [
    { label: 'Alle', view: { kind: 'all' } },
    { label: 'Favoriten', view: { kind: 'favorites' } },
    { label: 'Zuletzt angesehen', view: { kind: 'recent' } },
  ];

  function go(e: MouseEvent, view: View) {
    if (e.metaKey || e.ctrlKey || e.shiftKey) return;
    e.preventDefault();
    navigate(viewChange($route, view));
  }

  let adding = $state(false);
  async function add(name: string): Promise<boolean> {
    try {
      const a = await createAlbum(name);
      await loadAlbums();
      adding = false;
      navigate(viewChange($route, { kind: 'album', id: a.id }));
      return true;
    } catch (err) {
      showToast(err instanceof ApiError && err.status === 409 ? `${err.message}.` : 'Album konnte nicht angelegt werden.');
      return false;
    }
  }
</script>

<nav aria-label="Bibliothek">
  <ul class="fixed">
    {#each entries as e (e.label)}
      <li>
        <a href={routeToUrl({ ...$route, ...viewChange($route, e.view) })}
          class:current={$route.view.kind === e.view.kind} onclick={(ev) => go(ev, e.view)}>{e.label}</a>
      </li>
    {/each}
  </ul>
  <hr />
  <div class="head">
    <h3>Alben</h3>
    <button type="button" aria-label="Neues Album" title="Neues Album" onclick={() => (adding = true)}>+</button>
  </div>
  {#if adding}
    <div class="add"><AlbumName label="Name des neuen Albums" onsave={add} oncancel={() => (adding = false)} /></div>
  {/if}
  <ul class="fixed">
    {#each $albums ?? [] as a (a.id)}
      {@const view = { kind: 'album' as const, id: a.id }}
      <li>
        <a class="album" href={routeToUrl({ ...$route, ...viewChange($route, view) })} title={a.name}
          class:current={$route.view.kind === 'album' && $route.view.id === a.id} onclick={(ev) => go(ev, view)}>
          <span class="name">{a.name}</span>
          {#if a.count > 0}<span class="count">{a.count}</span>{/if}
        </a>
      </li>
    {/each}
  </ul>
  <hr />
  {#if error}
    <p class="empty err" role="alert">{error}</p>
  {/if}
  {#if folders.length}
    <FolderTree nodes={folders} />
  {:else if !error}
    <p class="empty">Noch keine Ordner. Lege Bilder in einen Unterordner von PH_MEDIA_ROOT.</p>
  {/if}
</nav>

<style>
  nav { padding: 14px 8px; }
  ul.fixed { list-style: none; margin: 0; padding: 0; }
  a { display: block; padding: 5px 10px; border-radius: var(--radius); color: var(--text-dim); text-decoration: none; }
  a:hover { background: var(--surface); }
  a.current { background: var(--surface-hi); color: var(--text); }
  a.album { display: flex; justify-content: space-between; align-items: baseline; gap: 8px; }
  .name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .count { font-size: 12px; color: var(--text-faint); font-variant-numeric: tabular-nums; }
  .head { display: flex; align-items: center; justify-content: space-between; padding: 0 6px 2px 10px; }
  h3 { margin: 0; font-size: 12px; font-weight: 400; color: var(--text-faint); }
  .head button { width: 24px; height: 24px; padding: 0; background: none; border: 0; border-radius: var(--radius);
    font-size: 18px; line-height: 1; color: var(--text-dim); }
  .head button:hover { background: var(--surface); color: var(--text); }
  .add { padding: 2px 6px 6px; }
  hr { border: 0; border-top: 1px solid var(--line); margin: 12px 8px; }
  .err { color: var(--danger); margin-bottom: 8px; }
  .empty { margin: 0 10px; color: var(--text-faint); font-size: 13px; }
</style>
