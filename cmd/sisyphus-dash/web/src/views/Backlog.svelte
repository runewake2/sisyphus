<script>
  import { app, openIssue, setOpt, groupIndex } from '../lib/state.svelte.js';
  import { filterIssues, PRIORITY_RANK, EFFORT_RANK, STATE_RANK, daysBetween, today } from '../lib/model.js';
  import { StateBadge, PriorityBadge } from '../components/Badges.svelte';
  import { treeRows } from '../lib/tree.js';

  const opts = $derived(app.route.opts);
  const group = $derived(opts.by ?? 'project');
  const sortKey = $derived(opts.sort ?? 'default');
  const desc = $derived(opts.dir === 'desc');
  const nest = $derived(opts.nest !== '0');

  const issues = $derived(filterIssues(app.tracker, app.route.filters));
  const now = today();

  const ageOf = (i) => (i.created ? daysBetween(i.created, i.closed || now) : -1);

  const compare = {
    default: (a, b) => STATE_RANK[a.state] - STATE_RANK[b.state] || PRIORITY_RANK[a.priority] - PRIORITY_RANK[b.priority] || a.name.localeCompare(b.name),
    priority: (a, b) => PRIORITY_RANK[a.priority] - PRIORITY_RANK[b.priority],
    effort: (a, b) => EFFORT_RANK[a.effort] - EFFORT_RANK[b.effort],
    state: (a, b) => STATE_RANK[a.state] - STATE_RANK[b.state],
    title: (a, b) => a.title.localeCompare(b.title),
    project: (a, b) => `${a.project}/${a.component ?? ''}`.localeCompare(`${b.project}/${b.component ?? ''}`),
    owner: (a, b) => (a.owner ?? '~').localeCompare(b.owner ?? '~'),
    creator: (a, b) => (a.creator ?? '~').localeCompare(b.creator ?? '~'),
    created: (a, b) => (a.created ?? '').localeCompare(b.created ?? ''),
    age: (a, b) => ageOf(a) - ageOf(b),
    progress: (a, b) => (a.tasks ? a.tasksDone / a.tasks : -1) - (b.tasks ? b.tasksDone / b.tasks : -1),
  };

  function sortList(list) {
    const c = compare[sortKey] ?? compare.default;
    return [...list].sort((a, b) => (desc ? -1 : 1) * c(a, b) || compare.default(a, b));
  }

  // keysOf gives the groups of an issue in the table. A user group can hold an issue more than once
  // in the table, because an issue can be in more than one group.
  const keysOf = {
    none: () => [''],
    project: (i) => [i.project],
    component: (i) => [i.component ? `${i.project} / ${i.component}` : i.project],
    state: (i) => [i.state],
    priority: (i) => [i.priority],
    effort: (i) => [i.effort],
    type: (i) => [i.type],
    owner: (i) => [i.owner || '(no owner)'],
    creator: (i) => [i.creator || '(no creator)'],
    group: (i) => {
      const gs = groupIndex().get(i.name) ?? [];
      return gs.length ? gs.map((g) => g.name) : ['(no group)'];
    },
  };
  const groupOrder = {
    state: (k) => STATE_RANK[k],
    priority: (k) => PRIORITY_RANK[k],
    effort: (k) => EFFORT_RANK[k],
  };

  // folded holds the issues whose sub-issues the user hid.
  let folded = $state(new Set());
  function toggleFold(name) {
    const next = new Set(folded);
    next.has(name) ? next.delete(name) : next.add(name);
    folded = next;
  }

  const groups = $derived.by(() => {
    const keysOfIssue = keysOf[group] ?? keysOf.project;
    const byKey = new Map();
    for (const i of issues) {
      for (const k of keysOfIssue(i)) {
        if (!byKey.has(k)) byKey.set(k, []);
        byKey.get(k).push(i);
      }
    }
    const order = groupOrder[group];
    const none = (k) => k.startsWith('(no ');
    const keys = [...byKey.keys()].sort(
      (a, b) =>
        none(a) - none(b) ||
        (order ? order(a) - order(b) : byKey.get(b).length - byKey.get(a).length || a.localeCompare(b)),
    );
    return keys.map((k) => {
      const list = byKey.get(k);
      const rows = nest
        ? treeRows(list, app.tracker.byName, sortList, folded)
        : sortList(list).map((issue) => ({ issue, depth: 0, guides: [], last: true, context: false, children: 0, folded: false }));
      const open = list.filter((i) => i.state !== 'closed').length;
      return { key: k, rows, total: list.length, open, ready: list.filter((i) => i.available).length };
    });
  });

  let collapsed = $state(new Set());
  function toggleGroup(k) {
    const next = new Set(collapsed);
    next.has(k) ? next.delete(k) : next.add(k);
    collapsed = next;
  }

  function sortBy(key) {
    if (sortKey === key) setOpt('dir', desc ? '' : 'desc');
    else {
      setOpt('sort', key);
      setOpt('dir', ['created', 'age', 'progress'].includes(key) ? 'desc' : '');
    }
  }

  const anyCreator = $derived(app.tracker.issues.some((i) => i.creator));
  const baseColumns = [
    ['state', 'State'],
    ['priority', 'Priority'],
    ['effort', 'Size'],
    ['title', 'Issue'],
    ['project', 'Project'],
    ['owner', 'Owner'],
    ['creator', 'Creator'],
    ['created', 'Created'],
    ['age', 'Age'],
    ['progress', 'Checklist'],
  ];
  const selected = $derived(opts.open);
  // With the side panel open, the table keeps only the columns that identify an issue.
  const compact = $derived(!!opts.open);
  const allColumns = $derived(baseColumns.filter(([k]) => k !== 'creator' || anyCreator));
  const columns = $derived(compact ? allColumns.filter(([k]) => ['state', 'priority', 'effort', 'title'].includes(k)) : allColumns);
</script>

<div class="wrap">
  <div class="controls">
    <label>Group by
      <select value={group} onchange={(e) => setOpt('by', e.target.value)}>
        {#each Object.keys(keysOf) as g}<option value={g}>{g}</option>{/each}
      </select>
    </label>
    <label><input type="checkbox" checked={nest} onchange={(e) => setOpt('nest', e.target.checked ? '' : '0')} /> Nest sub-issues under their parent</label>
    {#if sortKey !== 'default'}
      <button onclick={() => { setOpt('sort', ''); setOpt('dir', ''); }}>Default sort</button>
    {/if}
    <span class="spacer"></span>
    {#if groups.length > 1}
      <button onclick={() => (collapsed = collapsed.size ? new Set() : new Set(groups.map((g) => g.key)))}>
        {collapsed.size ? 'Expand all' : 'Collapse all'}
      </button>
    {/if}
  </div>

  {#if !issues.length}
    <p class="muted empty">No issues match the filters.</p>
  {:else}
    <table>
      <thead>
        <tr>
          {#each columns as [key, label]}
            <th class={key}>
              <button class:sorted={sortKey === key} onclick={() => sortBy(key)}>
                {label}{#if sortKey === key}{desc ? ' ↓' : ' ↑'}{/if}
              </button>
            </th>
          {/each}
        </tr>
      </thead>
      {#each groups as g (g.key)}
        <tbody>
          {#if group !== 'none'}
            <tr class="group">
              <td colspan={columns.length}>
                <button onclick={() => toggleGroup(g.key)}>
                  <span class="caret">{collapsed.has(g.key) ? '▸' : '▾'}</span>
                  <b>{g.key}</b>
                  <span class="muted">{g.total} issues · {g.open} not closed · {g.ready} ready</span>
                </button>
              </td>
            </tr>
          {/if}
          {#if !collapsed.has(g.key)}
            {#each g.rows as { issue, depth, guides, last, context, children, folded: isFolded } (issue.name)}
              <tr class="row" class:sel={selected === issue.name} class:closed={issue.state === 'closed'} class:context onclick={() => openIssue(issue.name)}>
                <td class="state">{@render StateBadge(issue)}</td>
                <td class="priority">{@render PriorityBadge(issue.priority)}</td>
                <td class="effort"><span class="size size-{issue.effort}">{issue.effort}</span></td>
                <td class="title">
                  <div class="tree-cell">
                  {#each guides as continues}<span class="guide" class:continues></span>{/each}
                  {#if depth}<span class="guide elbow" class:last></span>{/if}
                  <div class="tree-body">
                  <div class="t">
                    {#if children}
                      <button class="fold" title={isFolded ? `Show ${children} sub-issues` : 'Hide the sub-issues'} onclick={(e) => { e.stopPropagation(); toggleFold(issue.name); }}>{isFolded ? '▸' : '▾'}</button>
                    {/if}
                    {#if context}<span class="context-label" title="It does not match the filters. It shows here because a sub-issue below it does.">context</span>{/if}
                    {#if issue.available}<span class="ready" title="Ready: nothing that it waits on is open">●</span>{/if}
                    {#if issue.blocked}<span class="blocked" title="Blocked by an open dependency">⊘</span>{/if}
                    {#if issue.changed && issue.changed > app.seenAt}<span class="changed" title="Changed since you last looked">changed</span>{/if}
                    <a href="#/issue/{issue.name}" onclick={(e) => { e.preventDefault(); }}>{issue.title}</a>
                    {#if issue.children.length}<span class="kids" title="Sub-issues">{issue.children.filter((c) => app.tracker.byName.get(c)?.state === 'closed').length}/{issue.children.length}</span>{/if}
                  </div>
                  <div class="sub mono">{issue.name}{#each issue.otherTags as tag}<span class="tag">{tag}</span>{/each}</div>
                  </div>
                  </div>
                </td>
                {#if !compact}<td class="project">{issue.project}{#if issue.component}<span class="muted">/{issue.component}</span>{/if}</td>
                <td class="owner">{issue.owner ?? ''}</td>
                {#if anyCreator}<td class="owner">{issue.creator ?? ''}</td>{/if}
                <td class="created mono">{issue.created ?? ''}</td>
                <td class="age mono">{ageOf(issue) >= 0 ? `${ageOf(issue)}d` : ''}</td>
                <td class="progress">
                  {#if issue.tasks}
                    <div class="bar" title="{issue.tasksDone} of {issue.tasks} done"><div style:width="{(100 * issue.tasksDone) / issue.tasks}%"></div></div>
                    <span class="mono">{issue.tasksDone}/{issue.tasks}</span>
                  {/if}
                  {#if issue.checks}
                    <span class="checks mono" class:failing={issue.checksFailing} title="{issue.checksDone} of {issue.checks} checks passed at the last sisyphus run-checks{issue.checksFailing ? `, ${issue.checksFailing} failing` : ''}">⚙ {issue.checksDone}/{issue.checks}</span>
                  {/if}
                </td>{/if}
              </tr>
            {/each}
          {/if}
        </tbody>
      {/each}
    </table>
  {/if}
</div>

<style>
  .wrap { padding: 12px 16px 48px; }
  .controls { display: flex; align-items: center; gap: 16px; margin-bottom: 10px; color: var(--text-secondary); }
  .controls label { display: flex; align-items: center; gap: 6px; }
  .spacer { flex: 1; }
  .empty { padding: 32px; text-align: center; }
  table { width: 100%; border-collapse: separate; border-spacing: 0; background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); }
  thead th { position: sticky; top: 0; z-index: 2; background: var(--surface-1); border-bottom: 1px solid var(--border); text-align: left; padding: 0; font-weight: 600; }
  thead th:first-child { border-top-left-radius: var(--radius); }
  thead th:last-child { border-top-right-radius: var(--radius); }
  th button { border: 0; background: none; padding: 8px 10px; width: 100%; text-align: left; font-weight: 600; color: var(--text-secondary); font-size: 12px; text-transform: uppercase; letter-spacing: 0.04em; border-radius: 0; }
  th button.sorted { color: var(--text-primary); }
  td { padding: 6px 10px; border-bottom: 1px solid var(--grid); vertical-align: top; }
  tr.group td { background: var(--surface-2); padding: 0; }
  tr.group button { border: 0; background: none; width: 100%; text-align: left; padding: 6px 10px; display: flex; gap: 10px; align-items: baseline; border-radius: 0; }
  .caret { width: 10px; color: var(--text-muted); }
  tr.row { cursor: pointer; }
  tr.row:hover td { background: var(--surface-2); }
  tr.row.sel td { background: var(--accent-soft); }
  tr.row.closed .t a { color: var(--text-muted); }
  td.state, td.priority, td.effort, td.created, td.age, td.owner { white-space: nowrap; }
  td.state, td.priority, td.effort { padding-top: 8px; }
  td.title { width: 48%; }
  .t { display: flex; gap: 6px; align-items: baseline; }
  .t a { color: var(--text-primary); font-weight: 500; }
  /* The guides span the whole cell, padding included, so that the lines of a level join between rows. */
  .tree-cell { display: flex; margin: -6px 0 -6px -4px; }
  .tree-body { flex: 1; min-width: 0; padding: 6px 0; }
  .guide { flex: none; width: 18px; position: relative; }
  .guide.continues::before, .guide.elbow::before { content: ''; position: absolute; left: 8px; top: 0; bottom: 0; border-left: 1px solid var(--text-muted); opacity: 0.5; }
  .guide.elbow.last::before { bottom: auto; height: 16px; }
  .guide.elbow { margin-right: 4px; }
  .guide.elbow::after { content: ''; position: absolute; left: 8px; top: 16px; width: 9px; border-top: 1px solid var(--text-muted); opacity: 0.5; }
  .fold { border: 0; background: none; padding: 0 2px; margin: 0; color: var(--text-muted); font-size: 11px; line-height: 1; cursor: pointer; }
  .fold:hover { color: var(--text-primary); }
  tr.row.context td { opacity: 0.6; }
  tr.row.context .t a { font-style: italic; }
  .context-label { font-size: 10px; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-muted); border: 1px dashed var(--border); border-radius: 3px; padding: 0 4px; }
  .ready { color: var(--status-good); font-size: 10px; }
  .changed { order: 9; font-size: 10px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.04em; color: var(--accent); }
  .blocked { color: var(--status-critical); }
  .kids { font-size: 11px; color: var(--text-muted); border: 1px solid var(--border); border-radius: 999px; padding: 0 6px; font-variant-numeric: tabular-nums; }
  .sub { font-size: 11px; color: var(--text-muted); display: flex; flex-wrap: wrap; gap: 6px; margin-top: 1px; }
  .tag { background: var(--surface-2); border-radius: 3px; padding: 0 4px; font-family: var(--sans); }
  .size { font-size: 12px; color: var(--text-secondary); }
  .size-large, .size-x-large { color: var(--text-primary); font-weight: 600; }
  td.project { color: var(--text-secondary); font-size: 13px; white-space: nowrap; }
  td.owner { font-size: 13px; color: var(--text-secondary); }
  td.created, td.age { font-size: 12px; color: var(--text-secondary); }
  td.progress { white-space: nowrap; font-size: 11px; color: var(--text-secondary); }
  td.progress .bar { display: inline-block; width: 48px; height: 5px; background: var(--surface-2); border-radius: 3px; overflow: hidden; vertical-align: middle; margin-right: 4px; }
  td.progress .bar div { height: 100%; background: var(--status-good); }
  td.progress .checks { margin-left: 6px; color: var(--text-muted); }
  td.progress .checks.failing { color: var(--status-critical); }
</style>
