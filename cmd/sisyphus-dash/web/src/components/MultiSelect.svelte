<script>
  let { label, options, selected, counts, onchange, colorOf = null, searchable = false, labelOf = (o) => o } = $props();

  let open = $state(false);
  let query = $state('');
  let root;

  const shown = $derived(
    options.filter((o) => !query || labelOf(o).toLowerCase().includes(query.toLowerCase())),
  );

  function toggle(value) {
    onchange(selected.includes(value) ? selected.filter((v) => v !== value) : [...selected, value]);
  }

  function onwindowclick(e) {
    if (open && root && !root.contains(e.target)) open = false;
  }
</script>

<svelte:window onclick={onwindowclick} onkeydown={(e) => e.key === 'Escape' && (open = false)} />

<div class="ms" bind:this={root}>
  <button class:active={selected.length > 0} onclick={() => (open = !open)} aria-expanded={open}>
    {label}{#if selected.length === 1}: <b>{labelOf(selected[0])}</b>{:else if selected.length > 1}: <b>{selected.length}</b>{/if}
    <span class="caret">▾</span>
  </button>
  {#if open}
    <div class="menu">
      {#if searchable}
        <!-- svelte-ignore a11y_autofocus -->
        <input type="search" placeholder="Filter…" bind:value={query} autofocus />
      {/if}
      <div class="items">
        {#each shown as option (option)}
          <label class:zero={!counts?.get(option)}>
            <input type="checkbox" checked={selected.includes(option)} onchange={() => toggle(option)} />
            {#if colorOf}<span class="dot" style:background={colorOf(option)}></span>{/if}
            <span class="name">{labelOf(option) || '(none)'}</span>
            <span class="count">{counts?.get(option) ?? 0}</span>
          </label>
        {:else}
          <div class="muted empty">No matches</div>
        {/each}
      </div>
      {#if selected.length}
        <button class="clear" onclick={() => onchange([])}>Clear</button>
      {/if}
    </div>
  {/if}
</div>

<style>
  .ms { position: relative; }
  .caret { color: var(--text-muted); font-size: 0.8em; margin-left: 2px; }
  .menu {
    position: absolute;
    z-index: 30;
    top: calc(100% + 4px);
    left: 0;
    min-width: 220px;
    max-width: 340px;
    background: var(--surface-1);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 8px 24px rgb(0 0 0 / 0.12);
    padding: 6px;
  }
  .menu input[type='search'] { width: 100%; margin-bottom: 4px; }
  .items { max-height: 320px; overflow-y: auto; }
  label {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 3px 6px;
    border-radius: 4px;
    cursor: pointer;
    white-space: nowrap;
  }
  label:hover { background: var(--surface-2); }
  label.zero { color: var(--text-muted); }
  .name { flex: 1; overflow: hidden; text-overflow: ellipsis; }
  .count { color: var(--text-muted); font-variant-numeric: tabular-nums; font-size: 0.9em; }
  .empty { padding: 6px; }
  .clear { width: 100%; margin-top: 4px; }
</style>
