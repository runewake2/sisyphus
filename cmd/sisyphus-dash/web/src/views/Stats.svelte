<script>
  import { app, setFilter, navigate } from '../lib/state.svelte.js';
  import LineChart from '../components/LineChart.svelte';
  import { matches, STATES, PRIORITIES, EFFORTS, daysBetween, today } from '../lib/model.js';

  // Every filter applies here except state: each chart splits by state itself.
  const issues = $derived(app.tracker.issues.filter((i) => matches(i, app.route.filters, 'state')));
  const now = today();
  const notClosed = $derived(issues.filter((i) => i.state !== 'closed'));

  const median = (xs) => {
    if (!xs.length) return null;
    const s = [...xs].sort((a, b) => a - b);
    const m = Math.floor(s.length / 2);
    return s.length % 2 ? s[m] : Math.round((s[m - 1] + s[m]) / 2);
  };
  const ago = (d) => new Date(Date.now() - d * 86400000).toISOString().slice(0, 10);

  const kpis = $derived.by(() => {
    const closed30 = issues.filter((i) => i.state === 'closed' && i.closed && i.closed >= ago(30));
    const created30 = issues.filter((i) => i.created && i.created >= ago(30));
    const cycle = issues.filter((i) => i.state === 'closed' && i.resolution !== 'abandoned' && i.created && i.closed).map((i) => daysBetween(i.created, i.closed));
    return [
      { label: 'Not closed', value: notClosed.length, filter: () => setFilter('state', ['open', 'in-progress']) },
      { label: 'In progress', value: issues.filter((i) => i.state === 'in-progress').length, filter: () => setFilter('state', ['in-progress']) },
      { label: 'Ready to start', value: issues.filter((i) => i.available && i.state === 'open').length, filter: () => { setFilter('state', ['open']); setFilter('ready', 'ready'); } },
      { label: 'Blocked', value: issues.filter((i) => i.blocked).length, filter: () => setFilter('ready', 'blocked') },
      { label: 'Created, last 30 days', value: created30.length },
      { label: 'Closed, last 30 days', value: closed30.length },
      { label: 'Median age, not closed', value: median(notClosed.filter((i) => i.created).map((i) => daysBetween(i.created, now))), unit: 'd' },
      { label: 'Median days to complete', value: median(cycle), unit: 'd' },
    ];
  });

  // Issues by project, stacked by state.
  const byProject = $derived.by(() => {
    const m = new Map();
    for (const i of issues) {
      const row = m.get(i.project) ?? { key: i.project, open: 0, 'in-progress': 0, closed: 0, total: 0 };
      row[i.state]++;
      row.total++;
      m.set(i.project, row);
    }
    return [...m.values()].sort((a, b) => b.total - a.total);
  });
  const maxProject = $derived(Math.max(1, ...byProject.map((r) => r.total)));

  // Weekly throughput: weeks start on Monday, in UTC, so that the buckets match the ISO dates.
  function weekOf(date) {
    const d = new Date(date + 'T00:00:00Z');
    d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7));
    return d.toISOString().slice(0, 10);
  }
  const weeks = $derived.by(() => {
    const dates = issues.flatMap((i) => [i.created, i.closed]).filter(Boolean).sort();
    if (!dates.length) return [];
    const out = [];
    const end = weekOf(now);
    for (let w = weekOf(dates[0]); w <= end; ) {
      out.push({ week: w, created: 0, closed: 0, backlog: 0 });
      const d = new Date(w + 'T00:00:00Z');
      d.setUTCDate(d.getUTCDate() + 7);
      w = d.toISOString().slice(0, 10);
    }
    const idx = new Map(out.map((r, i) => [r.week, i]));
    for (const i of issues) {
      if (i.created) out[idx.get(weekOf(i.created))].created++;
      if (i.state === 'closed' && i.closed) out[idx.get(weekOf(i.closed))].closed++;
    }
    let open = 0;
    for (const r of out) {
      open += r.created - r.closed;
      r.backlog = open;
    }
    return out;
  });

  // Priority by size for the issues that are not closed.
  const heat = $derived.by(() => {
    const cells = PRIORITIES.map((p) => EFFORTS.map((e) => notClosed.filter((i) => i.priority === p && i.effort === e).length));
    return { cells, max: Math.max(1, ...cells.flat()) };
  });
  const HEAT = ['#cde2fb', '#9ec5f4', '#6da7ec', '#3987e5', '#256abf', '#184f95', '#0d366b'];
  const heatColor = (v) => (v === 0 ? 'var(--surface-2)' : HEAT[Math.min(HEAT.length - 1, Math.floor((v / heat.max) * (HEAT.length - 1)))]);
  const heatInk = (v) => (v / heat.max > 0.45 ? '#fff' : '#0b0b0b');

  const AGE_BUCKETS = [
    ['< 1 week', 0, 7],
    ['1–2 weeks', 7, 14],
    ['2–4 weeks', 14, 30],
    ['1–2 months', 30, 60],
    ['2+ months', 60, Infinity],
  ];
  const ages = $derived(
    AGE_BUCKETS.map(([label, lo, hi]) => ({
      label,
      n: notClosed.filter((i) => i.created && daysBetween(i.created, now) >= lo && daysBetween(i.created, now) < hi).length,
    })),
  );
  const maxAge = $derived(Math.max(1, ...ages.map((a) => a.n)));

  const components = $derived.by(() => {
    const m = new Map();
    for (const i of notClosed) {
      const k = i.component ? `${i.project}/${i.component}` : i.project;
      const r = m.get(k) ?? { key: k, project: i.project, component: i.component ?? '', n: 0, ready: 0, blocked: 0, progress: 0, high: 0 };
      r.n++;
      if (i.available && i.state === 'open') r.ready++;
      if (i.blocked) r.blocked++;
      if (i.state === 'in-progress') r.progress++;
      if (i.priority === 'critical' || i.priority === 'high') r.high++;
      m.set(k, r);
    }
    return [...m.values()].sort((a, b) => b.n - a.n);
  });

  const shortDate = (d) => new Date(d + 'T00:00:00Z').toLocaleDateString(undefined, { month: 'short', day: 'numeric', timeZone: 'UTC' });
  const weekRows = $derived(weeks.map((w) => ({ ...w, label: shortDate(w.week), title: `Week of ${shortDate(w.week)}` })));

  let showTable = $state(false);
</script>

<div class="stats">
  <p class="note muted">All filters apply here except state; each chart shows every state. {issues.length} issues.</p>

  <div class="kpis">
    {#each kpis as k}
      <button class="kpi" class:clickable={k.filter} onclick={() => { if (k.filter) { k.filter(); navigate('backlog'); } }} disabled={!k.filter}>
        <div class="kv">{k.value ?? '–'}{#if k.value !== null && k.unit}<span class="unit">{k.unit}</span>{/if}</div>
        <div class="kl">{k.label}</div>
      </button>
    {/each}
  </div>

  <div class="grid">
    <section class="card wide">
      <header>
        <h3>Issues by project</h3>
        <div class="legend">
          {#each STATES as s}<span><span class="sw" style:background="var(--c-state-{s})"></span>{s}</span>{/each}
        </div>
      </header>
      <div class="hbars">
        {#each byProject as r (r.key)}
          <button class="hrow" onclick={() => setFilter('project', [r.key])} title="Filter to {r.key}">
            <span class="hl">{r.key}</span>
            <span class="htrack">
              {#each STATES as s}
                {#if r[s]}
                  <span class="seg" style:width="{(100 * r[s]) / maxProject}%" style:background="var(--c-state-{s})" title="{r[s]} {s}"></span>
                {/if}
              {/each}
              <span class="hv">{r.total}<span class="muted"> · {r.open + r['in-progress']} not closed</span></span>
            </span>
          </button>
        {/each}
      </div>
    </section>

    <section class="card">
      <header>
        <h3>Created and closed per week</h3>
        <div class="legend">
          <span><span class="sw line" style:background="var(--c-state-open)"></span>created</span>
          <span><span class="sw line" style:background="var(--c-state-in-progress)"></span>closed</span>
        </div>
      </header>
      {#if weeks.length}
        <LineChart label="Issues created and closed per week" rows={weekRows} series={[
          { key: 'created', label: 'created', color: 'var(--c-state-open)' },
          { key: 'closed', label: 'closed', color: 'var(--c-state-in-progress)' },
        ]} />
      {:else}<p class="muted">No dates.</p>{/if}
    </section>

    <section class="card">
      <header><h3>Issues not closed, at the end of each week</h3></header>
      {#if weeks.length}
        <LineChart label="Issues not closed over time" rows={weekRows} area series={[{ key: 'backlog', label: 'not closed', color: 'var(--c-state-open)' }]} />
      {/if}
    </section>

    <section class="card">
      <header><h3>Priority by size, not closed</h3></header>
      <table class="heat">
        <thead><tr><th></th>{#each EFFORTS as e}<th>{e}</th>{/each}</tr></thead>
        <tbody>
          {#each PRIORITIES as p, pi}
            <tr>
              <th>{p}</th>
              {#each EFFORTS as e, ei}
                {@const v = heat.cells[pi][ei]}
                <td>
                  <button style:background={heatColor(v)} style:color={v ? heatInk(v) : 'var(--text-muted)'}
                    onclick={() => { setFilter('priority', [p]); setFilter('effort', [e]); setFilter('state', ['open', 'in-progress']); navigate('backlog'); }}
                    title="{v} {p}-priority {e} issues">{v}</button>
                </td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </section>

    <section class="card">
      <header><h3>Age of issues not closed</h3></header>
      <div class="vbars">
        {#each ages as a}
          <div class="vcol" title="{a.n} issues">
            <span class="vv">{a.n}</span>
            <span class="vbar" style:height="{(100 * a.n) / maxAge}%"></span>
            <span class="vl">{a.label}</span>
          </div>
        {/each}
      </div>
    </section>

    <section class="card wide">
      <header>
        <h3>Components with work not closed</h3>
        <button onclick={() => (showTable = !showTable)}>{showTable ? 'Top 12' : 'Show all'}</button>
      </header>
      <table class="comp">
        <thead><tr><th>Component</th><th>Not closed</th><th>In progress</th><th>Ready</th><th>Blocked</th><th>Critical or high</th></tr></thead>
        <tbody>
          {#each showTable ? components : components.slice(0, 12) as c (c.key)}
            <tr onclick={() => { setFilter('project', [c.project]); setFilter('component', c.component ? [c.component] : []); navigate('backlog'); }}>
              <td>{c.key}</td><td>{c.n}</td><td>{c.progress || ''}</td><td>{c.ready || ''}</td><td>{c.blocked || ''}</td><td>{c.high || ''}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </section>
  </div>
</div>

<style>
  .stats { padding: 14px 18px 48px; }
  .note { margin: 0 0 12px; font-size: 12px; }
  .kpis { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 10px; margin-bottom: 14px; }
  .kpi { text-align: left; padding: 12px 14px; background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); cursor: default; }
  .kpi.clickable { cursor: pointer; }
  .kpi.clickable:hover { border-color: var(--border-strong); }
  .kpi:disabled { color: inherit; }
  .kv { font-size: 26px; font-weight: 650; font-variant-numeric: tabular-nums; line-height: 1.1; }
  .unit { font-size: 14px; color: var(--text-muted); margin-left: 2px; font-weight: 500; }
  .kl { font-size: 12px; color: var(--text-secondary); margin-top: 4px; }
  .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(440px, 1fr)); gap: 14px; }
  .card { background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); padding: 12px 16px 14px; min-width: 0; }
  .card.wide { grid-column: 1 / -1; }
  .card header { display: flex; align-items: center; gap: 12px; margin-bottom: 10px; }
  .card h3 { margin: 0; font-size: 14px; font-weight: 600; flex: 1; }
  .legend { display: flex; gap: 12px; font-size: 12px; color: var(--text-secondary); }
  .legend > span { display: inline-flex; align-items: center; gap: 5px; }
  .sw { width: 10px; height: 10px; border-radius: 2px; display: inline-block; }
  .sw.line { height: 2px; width: 14px; }

  .hbars { display: grid; gap: 4px; }
  .hrow { display: grid; grid-template-columns: 120px 1fr; gap: 10px; align-items: center; border: 0; background: none; padding: 2px 0; text-align: left; border-radius: 4px; }
  .hrow:hover { background: var(--surface-2); }
  .hl { font-size: 13px; color: var(--text-secondary); text-align: right; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .htrack { display: flex; align-items: center; gap: 2px; height: 18px; }
  .seg { height: 100%; }
  .seg:first-child { border-radius: 4px 0 0 4px; }
  .seg:nth-last-child(2) { border-radius: 0 4px 4px 0; }
  .seg:first-child:nth-last-child(2) { border-radius: 4px; }
  .hv { font-size: 12px; margin-left: 6px; white-space: nowrap; font-variant-numeric: tabular-nums; }


  .heat { border-collapse: separate; border-spacing: 2px; width: 100%; }
  .heat th { font-size: 12px; font-weight: 500; color: var(--text-secondary); text-align: center; padding: 2px 4px; }
  .heat tbody th { text-align: right; width: 70px; }
  .heat td { padding: 0; }
  .heat td button { width: 100%; height: 38px; border: 0; border-radius: 4px; font-variant-numeric: tabular-nums; font-weight: 600; }

  .vbars { display: flex; gap: 10px; height: 180px; align-items: stretch; }
  .vcol { flex: 1; display: flex; flex-direction: column; justify-content: flex-end; align-items: center; gap: 4px; }
  .vbar { width: 100%; max-width: 56px; background: var(--c-state-open); border-radius: 4px 4px 0 0; min-height: 1px; }
  .vv { font-size: 12px; font-variant-numeric: tabular-nums; color: var(--text-secondary); }
  .vl { font-size: 11px; color: var(--text-muted); white-space: nowrap; }

  .comp { width: 100%; border-collapse: collapse; font-size: 13px; }
  .comp th { text-align: left; font-size: 11px; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-secondary); font-weight: 600; padding: 4px 8px; border-bottom: 1px solid var(--border); }
  .comp td { padding: 4px 8px; border-bottom: 1px solid var(--grid); font-variant-numeric: tabular-nums; }
  .comp tbody tr { cursor: pointer; }
  .comp tbody tr:hover td { background: var(--surface-2); }
</style>
