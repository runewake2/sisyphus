<script>
  import MultiSelect from './MultiSelect.svelte';
  import { app, setFilter, resetFilters, groupIndex } from '../lib/state.svelte.js';
  import { STATES, PRIORITIES, EFFORTS, TYPES, facet, filterIssues } from '../lib/model.js';

  const t = $derived(app.tracker);
  const f = $derived(app.route.filters);

  const sorted = (counts) => [...counts.keys()].sort((a, b) => counts.get(b) - counts.get(a) || a.localeCompare(b));
  const withSelected = (list, key) => [...new Set([...list, ...f[key]])];

  const projects = $derived(facet(t, f, 'project', (i) => i.project));
  const components = $derived(facet(t, f, 'component', (i) => i.component ?? ''));
  const states = $derived(facet(t, f, 'state', (i) => i.state));
  const priorities = $derived(facet(t, f, 'priority', (i) => i.priority));
  const efforts = $derived(facet(t, f, 'effort', (i) => i.effort));
  const types = $derived(facet(t, f, 'type', (i) => i.type));
  const tags = $derived(facet(t, f, 'tag', (i) => i.otherTags));
  const groups = $derived(facet(t, f, 'group', (i) => (groupIndex().get(i.name) ?? []).map((g) => g.id)));
  const groupName = (id) => app.groups.find((g) => g.id === id)?.name ?? id;
  const creators = $derived(facet(t, f, 'creator', (i) => i.creator ?? ''));
  const anyCreator = $derived(t.issues.some((i) => i.creator));
  const count = $derived(filterIssues(t, f).length);

  let q = $state(app.route.filters.q);
  let sent = app.route.filters.q;
  let timer;
  function onsearch(e) {
    q = e.target.value;
    clearTimeout(timer);
    timer = setTimeout(() => setFilter('q', (sent = q)), 150);
  }
  // A change of the URL from outside the box, such as Reset or a link, replaces the typed text.
  $effect(() => {
    if (f.q !== sent) {
      clearTimeout(timer);
      q = sent = f.q;
    }
  });

  const active = $derived(
    f.project.length || f.component.length || f.priority.length || f.effort.length || f.type.length ||
      f.tag.length || f.group.length || f.creator.length || f.owner || f.ready || f.q || f.state.length !== 2 || f.state.includes('closed'),
  );
</script>

<div class="bar">
  <input type="search" placeholder="Search titles, names, tags…" value={q} oninput={onsearch} />
  <MultiSelect label="Project" options={withSelected(sorted(projects), 'project')} selected={f.project} counts={projects} onchange={(v) => setFilter('project', v)} />
  <MultiSelect label="Component" options={withSelected(sorted(components), 'component')} selected={f.component} counts={components} searchable onchange={(v) => setFilter('component', v)} />
  <MultiSelect label="State" options={STATES} selected={f.state} counts={states} colorOf={(s) => `var(--c-state-${s})`} onchange={(v) => setFilter('state', v)} />
  <MultiSelect label="Priority" options={PRIORITIES} selected={f.priority} counts={priorities} colorOf={(p) => `var(--c-priority-${p})`} onchange={(v) => setFilter('priority', v)} />
  <MultiSelect label="Size" options={EFFORTS} selected={f.effort} counts={efforts} onchange={(v) => setFilter('effort', v)} />
  <MultiSelect label="Type" options={TYPES} selected={f.type} counts={types} colorOf={(k) => `var(--c-type-${k})`} onchange={(v) => setFilter('type', v)} />
  <MultiSelect label="Tag" options={withSelected(sorted(tags), 'tag')} selected={f.tag} counts={tags} searchable onchange={(v) => setFilter('tag', v)} />
  {#if app.groups.length}
    <MultiSelect label="Group" options={app.groups.map((g) => g.id)} labelOf={groupName} selected={f.group} counts={groups} searchable onchange={(v) => setFilter('group', v)} />
  {/if}
  {#if anyCreator || f.creator.length}
    <MultiSelect label="Creator" options={withSelected(sorted(creators), 'creator')} selected={f.creator} counts={creators} searchable onchange={(v) => setFilter('creator', v)} />
  {/if}
  <select value={f.ready} onchange={(e) => setFilter('ready', e.target.value)} aria-label="Readiness">
    <option value="">Ready or not</option>
    <option value="ready">Ready to start</option>
    <option value="blocked">Blocked</option>
  </select>
  {#if f.owner}
    <button class="active" onclick={() => setFilter('owner', '')}>Owner: <b>{f.owner}</b> ✕</button>
  {/if}
  <span class="spacer"></span>
  <span class="count"><b>{count}</b> of {t.issues.length} issues</span>
  {#if active}<button onclick={resetFilters}>Reset</button>{/if}
</div>

<style>
  .bar {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    align-items: center;
    padding: 8px 16px;
    background: var(--surface-1);
    border-bottom: 1px solid var(--border);
  }
  input[type='search'] { width: 240px; }
  .spacer { flex: 1; }
  .count { color: var(--text-secondary); font-variant-numeric: tabular-nums; }
</style>
