<script lang="ts">
  import { onMount } from 'svelte';

  let { value = '', label, onsave, oncancel }: {
    value?: string;
    label: string;
    /** Speichert den Namen; false = nicht gespeichert, das Feld bleibt offen. */
    onsave: (name: string) => Promise<boolean>;
    oncancel: () => void;
  } = $props();
  // svelte-ignore state_referenced_locally
  let name = $state(value);
  let saving = $state(false);
  let input: HTMLInputElement;

  onMount(() => input.select());

  async function save(e: SubmitEvent) {
    e.preventDefault();
    const n = name.trim();
    if (!n || saving) return;
    saving = true;
    if (!(await onsave(n))) {
      saving = false;
      input?.focus();
    }
  }
  function onkeydown(e: KeyboardEvent) {
    if (e.key !== 'Escape') return;
    e.preventDefault(); // die Galerie hebt sonst die Auswahl auf
    oncancel();
  }
</script>

<form onsubmit={save}>
  <input type="text" bind:this={input} bind:value={name} {onkeydown} aria-label={label} placeholder="Name des Albums"
    maxlength="100" autocomplete="off" readonly={saving} />
  <button type="submit" disabled={saving || !name.trim()}>Speichern</button>
  <button type="button" onclick={oncancel} aria-label="Abbrechen" title="Abbrechen (Esc)">✕</button>
</form>

<style>
  form { display: flex; min-width: 0; }
  input, button { background: var(--surface-hi); border: 1px solid var(--line); color: var(--text); padding: 5px 9px; font-size: 14px; }
  input { flex: 1 1 200px; min-width: 0; border-radius: var(--radius) 0 0 var(--radius); }
  input:focus { border-color: var(--accent); outline: none; }
  button { margin-left: -1px; }
  button:last-child { border-radius: 0 var(--radius) var(--radius) 0; }
  button:hover:not(:disabled) { border-color: var(--text-faint); }
  button:disabled { color: var(--text-faint); cursor: default; }
</style>
