<script>
  import { app, openIssue, setOpt, markSeen } from '../lib/state.svelte.js';
  import { matches } from '../lib/model.js';
  import { CHANGE_KINDS, RANGES, changeKind, cutoff, describe, ago } from '../lib/activity.js';

  const range = $derived(RANGES.some(([k]) => k === app.route.opts.since) ? app.route.opts.since : 'seen');
  const since = $derived(cutoff(range, app.seenAt));

  // Every filter applies here except state, because a closed issue is one of the changes to show.
  const changed = $derived.by(() => {
    const rows = [];
    for (const issue of app.tracker.issues) {
      if (!matches(issue, app.route.filters, 'state')) continue;
      const recent = issue.events.filter((e) => e.time > since);
      if (recent.length) rows.push({ issue, recent, kind: changeKind(recent), latest: recent[0].time });
    }
    return rows.sort((a, b) => b.latest.localeCompare(a.latest));
  });

  const sections = $derived(
    CHANGE_KINDS.map(([key, label]) => ({ key, label, rows: changed.filter((r) => r.kind === key) })).filter((s) => s.rows.length),
  );

  // summary folds the events of one issue into short phrases, such as "Edited ×3".
  function summary(events) {
    const counts = new Map();
    for (const e of [...events].reverse()) {
      const d = describe(e);
      counts.set(d, (counts.get(d) ?? 0) + 1);
    }
    return [...counts].map(([d, n]) => (n > 1 ? `${d} ×${n}` : d)).join(' · ');
  }

  const seenLabel = $derived(new Date(app.seenAt).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }));
</script>

<div class="activity">
  <div class="controls">
    {#each RANGES as [key, label]}
      <button class:active={range === key} onclick={() => setOpt('since', key === 'seen' ? '' : key)}>{label}</button>
    {/each}
    <span class="spacer"></span>
    <span class="muted">Last looked: {seenLabel}</span>
    <button onclick={() => markSeen()} title="Count only the changes after now as new">Mark all as seen</button>
  </div>

  <div class="tiles">
    {#each CHANGE_KINDS as [key, label]}
      {@const n = changed.filter((r) => r.kind === key).length}
      <a class="tile" class:zero={!n} href="#{key}" onclick={(e) => { e.preventDefault(); document.getElementById(`act-${key}`)?.scrollIntoView({ behavior: 'smooth' }); }}>
        <span class="tv">{n}</span><span class="tl">{label}</span>
      </a>
    {/each}
  </div>

  {#if !changed.length}
    <p class="muted empty">Nothing changed {range === 'seen' ? 'since you last looked' : 'in this range'}{app.route.filters.q || app.route.filters.project.length ? ' for these filters' : ''}.</p>
  {/if}

  {#each sections as s (s.key)}
    <section id="act-{s.key}">
      <h2>{s.label} <span class="muted">{s.rows.length}</span></h2>
      <ul>
        {#each s.rows as r (r.issue.name)}
          <li>
            <button class="row" class:sel={app.route.opts.open === r.issue.name} onclick={() => openIssue(r.issue.name)}>
              <span class="dot" style:background="var(--c-state-{r.issue.state})"></span>
              <span class="main">
                <span class="t" class:closed={r.issue.state === 'closed'}>{r.issue.title}</span>
                <span class="mono muted small">{r.issue.name}</span>
              </span>
              <span class="what">{summary(r.recent)}</span>
              <span class="when muted" title={new Date(r.latest).toLocaleString()}>{ago(r.latest)}</span>
            </button>
          </li>
        {/each}
      </ul>
    </section>
  {/each}
</div>

<style>
  .activity { padding: 12px 18px 48px; }
  .controls { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; margin-bottom: 12px; }
  .spacer { flex: 1; }
  .tiles { display: grid; grid-template-columns: repeat(5, minmax(110px, 1fr)); gap: 8px; margin-bottom: 18px; }
  .tile { display: flex; flex-direction: column; padding: 10px 12px; background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); color: var(--text-primary); }
  .tile:hover { border-color: var(--border-strong); text-decoration: none; }
  .tile.zero { color: var(--text-muted); }
  .tv { font-size: 22px; font-weight: 650; font-variant-numeric: tabular-nums; line-height: 1.1; }
  .tl { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }
  .empty { padding: 24px; text-align: center; }
  section { margin-bottom: 18px; }
  h2 { font-size: 13px; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-secondary); margin: 0 0 6px; font-weight: 600; }
  ul { list-style: none; margin: 0; padding: 0; background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); overflow: hidden; }
  li + li { border-top: 1px solid var(--grid); }
  .row { display: grid; grid-template-columns: auto 1fr minmax(160px, 30%) 90px; gap: 10px; align-items: center; width: 100%; border: 0; border-radius: 0; background: none; text-align: left; padding: 7px 12px; }
  .row:hover { background: var(--surface-2); }
  .row.sel { background: var(--accent-soft); }
  .main { display: flex; flex-direction: column; min-width: 0; }
  .t { font-weight: 500; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .t.closed { color: var(--text-muted); }
  .small { font-size: 11px; }
  .what { font-size: 12px; color: var(--text-secondary); }
  .when { font-size: 12px; text-align: right; white-space: nowrap; }
</style>
