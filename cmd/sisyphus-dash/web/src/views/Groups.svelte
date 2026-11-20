<script>
  import { app, navigate, openIssue, setOpt, createGroup, updateGroup, deleteGroup, removeFromGroup, resetFilters, setFilter } from '../lib/state.svelte.js';
  import { proposals, sameMembers, KINDS } from '../lib/proposals.js';
  import { STATES } from '../lib/model.js';

  const t = $derived(app.tracker);
  const all = $derived(proposals(t));
  const openOnly = $derived(app.route.opts.all !== '1');
  const shown = $derived(
    all.filter(
      (p) =>
        !app.groups.some((g) => sameMembers(g.members, p.members)) &&
        (!openOnly || p.members.some((m) => t.byName.get(m)?.state !== 'closed')),
    ),
  );
  const kind = $derived(app.route.opts.kind ?? 'work-tree');
  const ofKind = $derived(shown.filter((p) => p.kind === kind));

  let error = $state('');
  let expanded = $state(new Set());
  let editing = $state('');
  let draft = $state('');
  let newName = $state('');

  async function act(fn) {
    error = '';
    try {
      await fn();
    } catch (e) {
      error = e.message;
    }
  }

  function toggle(id) {
    const next = new Set(expanded);
    next.has(id) ? next.delete(id) : next.add(id);
    expanded = next;
  }

  function counts(members) {
    const c = { open: 0, 'in-progress': 0, closed: 0, missing: 0 };
    for (const m of members) {
      const i = t.byName.get(m);
      i ? c[i.state]++ : c.missing++;
    }
    return c;
  }

  function show(view, g) {
    resetFilters();
    setFilter('state', []);
    setFilter('group', [g.id]);
    navigate(view, '', view === 'cloud' ? { cluster: 'component' } : {});
  }

  async function rename(g) {
    const name = draft.trim();
    editing = '';
    if (name && name !== g.name) await act(() => updateGroup({ ...g, name }));
  }
</script>

{#snippet stateBar(members)}
  {@const c = counts(members)}
  <div class="sbar" title="{c.open} open · {c['in-progress']} in progress · {c.closed} closed{c.missing ? ` · ${c.missing} missing` : ''}">
    {#each STATES as s}
      {#if c[s]}<span style:flex={c[s]} style:background="var(--c-state-{s})"></span>{/if}
    {/each}
  </div>
  <span class="muted small">{members.length} issues · {c.open + c['in-progress']} not closed{c.missing ? ` · ${c.missing} missing` : ''}</span>
{/snippet}

{#snippet memberList(members, group)}
  <ul class="members">
    {#each members as m (m)}
      {@const i = t.byName.get(m)}
      <li>
        {#if i}
          <button class="link item" onclick={() => openIssue(m)} title={m}>
            <span class="dot" style:background="var(--c-state-{i.state})"></span>
            <span class:closed={i.state === 'closed'}>{i.title}</span>
          </button>
        {:else}
          <span class="muted mono">{m} (missing)</span>
        {/if}
        {#if group}
          <button class="x" title="Remove from {group.name}" onclick={() => act(() => removeFromGroup(group, m))}>✕</button>
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

<div class="groups">
  {#if error}<p class="err">⚠ {error}</p>{/if}

  <section>
    <header>
      <h2>Your groups</h2>
      <form onsubmit={(e) => { e.preventDefault(); const n = newName.trim(); if (n) act(async () => { await createGroup(n); newName = ''; }); }}>
        <input type="text" placeholder="New group name" bind:value={newName} />
        <button type="submit" disabled={!newName.trim()}>Create</button>
      </form>
    </header>
    {#if !app.groups.length}
      <p class="muted">No groups yet. Keep a proposal below, or create a group and add issues to it from the issue panel.</p>
    {:else}
      <div class="cards">
        {#each app.groups as g (g.id)}
          <div class="card">
            <div class="top">
              {#if editing === g.id}
                <!-- svelte-ignore a11y_autofocus -->
                <input class="rename" bind:value={draft} autofocus onblur={() => rename(g)} onkeydown={(e) => { if (e.key === 'Enter') rename(g); if (e.key === 'Escape') editing = ''; }} />
              {:else}
                <button class="name" title="Rename" onclick={() => { editing = g.id; draft = g.name; }}>{g.name}</button>
              {/if}
              <span class="chip">{g.source}</span>
            </div>
            {@render stateBar(g.members)}
            <div class="actions">
              <button onclick={() => show('backlog', g)}>Backlog</button>
              <button onclick={() => show('cloud', g)}>Cloud</button>
              <button onclick={() => toggle(g.id)}>{expanded.has(g.id) ? 'Hide issues' : 'Issues'}</button>
              <span class="spacer"></span>
              <button class="danger" onclick={() => confirm(`Delete the group “${g.name}”? The issues stay.`) && act(() => deleteGroup(g.id))}>Delete</button>
            </div>
            {#if expanded.has(g.id)}
              {#if g.members.length}{@render memberList(g.members, g)}{:else}<p class="muted small">Empty. Add issues from the issue panel.</p>{/if}
            {/if}
          </div>
        {/each}
      </div>
    {/if}
  </section>

  <section>
    <header>
      <h2>Proposals</h2>
      <label class="muted"><input type="checkbox" checked={!openOnly} onchange={(e) => setOpt('all', e.target.checked ? '1' : '')} /> Include proposals where every issue is closed</label>
    </header>
    <div class="tabs">
      {#each KINDS as [k, label]}
        <button class:active={kind === k} onclick={() => setOpt('kind', k)}>{label} <span class="muted">{shown.filter((p) => p.kind === k).length}</span></button>
      {/each}
    </div>
    <p class="muted small">{KINDS.find(([k]) => k === kind)?.[2]} A kept group holds the issues it has now, and does not follow the rule later.</p>
    <div class="cards">
      {#each ofKind as p (p.key)}
        <div class="card">
          <div class="top"><span class="pname">{p.name}</span></div>
          <div class="muted small about">{p.about}</div>
          {@render stateBar(p.members)}
          <div class="actions">
            <button class="active" onclick={() => act(() => createGroup(p.name, p.members, p.kind))}>Keep</button>
            <button onclick={() => toggle(p.key)}>{expanded.has(p.key) ? 'Hide issues' : 'Issues'}</button>
          </div>
          {#if expanded.has(p.key)}{@render memberList(p.members, null)}{/if}
        </div>
      {:else}
        <p class="muted">No proposals of this kind.</p>
      {/each}
    </div>
  </section>
</div>

<style>
  .groups { padding: 16px 20px 48px; display: grid; gap: 28px; }
  header { display: flex; align-items: center; gap: 16px; margin-bottom: 10px; flex-wrap: wrap; }
  h2 { font-size: 17px; margin: 0; flex: 1; }
  form { display: flex; gap: 6px; }
  .err { color: var(--text-primary); border-left: 3px solid var(--status-critical); padding: 6px 10px; background: var(--surface-1); margin: 0; }
  .cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(330px, 1fr)); gap: 10px; }
  .card { background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); padding: 10px 12px; display: grid; gap: 6px; align-content: start; }
  .top { display: flex; align-items: center; gap: 8px; }
  .name { border: 0; background: none; padding: 0; font-weight: 600; font-size: 14px; text-align: left; flex: 1; cursor: text; }
  .name:hover { text-decoration: underline dotted; }
  .rename { flex: 1; font-weight: 600; }
  .pname { font-weight: 600; flex: 1; line-height: 1.35; }
  .about { margin-top: -4px; }
  .chip { font-size: 11px; padding: 0 7px; border-radius: 999px; border: 1px solid var(--border); color: var(--text-secondary); background: var(--surface-2); }
  .sbar { display: flex; gap: 2px; height: 6px; border-radius: 3px; overflow: hidden; background: var(--surface-2); }
  .small { font-size: 12px; }
  .actions { display: flex; gap: 6px; align-items: center; }
  .actions button { font-size: 12px; }
  .spacer { flex: 1; }
  .danger:hover { border-color: var(--status-critical); }
  .tabs { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 6px; }
  .members { list-style: none; margin: 4px 0 0; padding: 0; max-height: 260px; overflow-y: auto; border-top: 1px solid var(--grid); }
  .members li { display: flex; align-items: baseline; gap: 6px; padding: 2px 0; }
  .item { display: flex; gap: 6px; align-items: baseline; flex: 1; color: var(--text-primary); text-align: left; font-size: 13px; }
  .item .closed { color: var(--text-muted); }
  .link { border: 0; background: none; padding: 0; cursor: pointer; }
  .x { border: 0; background: none; color: var(--text-muted); padding: 0 4px; font-size: 11px; }
  .x:hover { color: var(--text-primary); }
</style>
