<script>
  import dagre from '@dagrejs/dagre';
  import { zoom as d3zoom, zoomIdentity } from 'd3-zoom';
  import { select } from 'd3-selection';
  import { app, navigate, openIssue, setOpt, hrefFor } from '../lib/state.svelte.js';
  import { workGraph, roots } from '../lib/graph.js';
  import { filterIssues } from '../lib/model.js';
  import { StateBadge } from '../components/Badges.svelte';
  import Gantt from '../components/Gantt.svelte';

  const BOX_W = 230;
  const BOX_H = 58;

  const name = $derived(app.route.name);
  const opts = $derived(app.route.opts);
  const full = $derived(opts.full === '1');
  const hideClosed = $derived(opts.closed === '0');
  const t = $derived(app.tracker);
  const focusIssue = $derived(name ? t.byName.get(name) : null);

  const filtered = $derived(filterIssues(t, app.route.filters));

  // A whole map draws every work tree in the filter at once.
  const whole = $derived(!name && opts.all === '1');

  const graph = $derived.by(() => {
    if (name && focusIssue) return workGraph(t, name, { full, states: hideClosed ? ['open', 'in-progress'] : null });
    if (!whole) return null;
    const keep = new Set(filtered.map((i) => i.name));
    const edges = t.edges.filter((e) => (e.kind === 'parent' || e.kind === 'depends-on') && keep.has(e.from) && keep.has(e.to));
    const used = new Set(edges.flatMap((e) => [e.from, e.to]));
    return { nodes: [...used].map((n) => ({ name: n, issue: t.byName.get(n), focus: false, indirect: false })), edges, filtered: 0, hidden: 0 };
  });

  const layout = $derived.by(() => {
    if (!graph || !graph.nodes.length) return null;
    const g = new dagre.graphlib.Graph({ multigraph: true });
    g.setGraph({ rankdir: opts.dir === 'lr' ? 'LR' : 'TB', nodesep: 24, ranksep: 54, marginx: 20, marginy: 20 });
    g.setDefaultEdgeLabel(() => ({}));
    for (const n of graph.nodes) g.setNode(n.name, { width: BOX_W, height: BOX_H, data: n });
    graph.edges.forEach((e, i) => g.setEdge(e.from, e.to, { kind: e.kind, through: e.through }, `${e.kind}${i}`));
    dagre.layout(g);
    const nodes = g.nodes().map((id) => {
      const v = g.node(id);
      return { ...v.data, x: v.x - BOX_W / 2, y: v.y - BOX_H / 2 };
    });
    const edges = g.edges().map((ed) => {
      const v = g.edge(ed);
      return { from: ed.v, to: ed.w, kind: v.kind, through: v.through, d: path(v.points) };
    });
    const info = g.graph();
    return { nodes, edges, width: info.width, height: info.height };
  });

  function path(points) {
    if (points.length < 2) return '';
    let d = `M${points[0].x},${points[0].y}`;
    for (let i = 1; i < points.length - 1; i++) {
      const p = points[i];
      const n = points[i + 1];
      d += ` Q${p.x},${p.y} ${(p.x + n.x) / 2},${(p.y + n.y) / 2}`;
    }
    const last = points[points.length - 1];
    return d + ` L${last.x},${last.y}`;
  }

  const showGantt = $derived(opts.gantt !== '0');
  // The timeline lists the issues in the order that the graph draws them: by rank, then across.
  const ganttRows = $derived(
    layout
      ? layout.nodes
          .filter((n) => n.issue)
          .sort((a, b) => (opts.dir === 'lr' ? a.x - b.x || a.y - b.y : a.y - b.y || a.x - b.x))
          .map((n) => n.issue)
      : [],
  );

  let svg = $state();
  let width = $state(800);
  let height = $state(600);
  let transform = $state({ x: 0, y: 0, k: 1 });
  let zoomer;

  $effect(() => {
    if (!svg) return;
    zoomer = d3zoom()
      .scaleExtent([0.1, 3])
      .on('zoom', (e) => (transform = { x: e.transform.x, y: e.transform.y, k: e.transform.k }));
    select(svg).call(zoomer).on('dblclick.zoom', null);
  });

  $effect(() => {
    if (layout && svg && zoomer && width) fit(layout);
  });

  function fit(l = layout) {
    const k = Math.min(1, 0.95 * Math.min(width / l.width, height / l.height));
    const focus = l.nodes.find((n) => n.focus);
    let x = (width - k * l.width) / 2;
    let y = Math.max(10, (height - k * l.height) / 2);
    // A graph too large to read at fit scale opens at readable size on its focus.
    if (k < 0.7 && focus) {
      const kk = 0.9;
      x = width / 2 - kk * (focus.x + BOX_W / 2);
      y = height / 3 - kk * (focus.y + BOX_H / 2);
      select(svg).call(zoomer.transform, zoomIdentity.translate(x, y).scale(kk));
      return;
    }
    select(svg).call(zoomer.transform, zoomIdentity.translate(x, y).scale(k));
  }

  function lines(title, max = 28) {
    const words = title.split(/\s+/);
    const out = [''];
    for (const w of words) {
      const cur = out[out.length - 1];
      if ((cur + ' ' + w).trim().length > max) {
        if (out.length === 2) {
          out[1] = (cur.length > max - 1 ? cur.slice(0, max - 1) : cur) + '…';
          return out;
        }
        out.push(w);
      } else out[out.length - 1] = (cur + ' ' + w).trim();
    }
    return out;
  }

  // The picker lists the issues at the top of a work tree, largest first.
  const starts = $derived.by(() => {
    if (name) return [];
    return roots(t, filtered)
      .map((i) => ({ issue: i, size: workGraph(t, i.name).nodes.length - 1, open: workGraph(t, i.name).nodes.filter((n) => n.issue && n.issue.state !== 'closed').length }))
      .sort((a, b) => b.size - a.size || a.issue.name.localeCompare(b.issue.name));
  });

  let pick = $state('');
  const pickMatches = $derived(
    pick.length < 2 ? [] : t.issues.filter((i) => `${i.name} ${i.title}`.toLowerCase().includes(pick.toLowerCase())).slice(0, 12),
  );

  const counts = $derived(
    graph
      ? {
          total: graph.nodes.length,
          closed: graph.nodes.filter((n) => n.issue?.state === 'closed').length,
          ready: graph.nodes.filter((n) => n.issue?.available).length,
        }
      : null,
  );
</script>

<div class="gv">
  <div class="controls">
    <div class="picker">
      <input type="search" placeholder="Draw the graph of an issue…" bind:value={pick} />
      {#if pickMatches.length}
        <div class="menu">
          {#each pickMatches as i}
            <button onclick={() => { pick = ''; navigate('graph', i.name, { full: opts.full, closed: opts.closed }); }}>
              <span class="dot" style:background="var(--c-state-{i.state})"></span>
              <span class="pt">{i.title}</span>
              <span class="mono muted">{i.name}</span>
            </button>
          {/each}
        </div>
      {/if}
    </div>
    {#if name}
      <label><input type="checkbox" checked={full} onchange={(e) => setOpt('full', e.target.checked ? '1' : '')} /> Full: every linked issue</label>
    {/if}
    <label><input type="checkbox" checked={hideClosed} onchange={(e) => setOpt('closed', e.target.checked ? '0' : '')} disabled={!name} /> Hide closed</label>
    <label>Direction
      <select value={opts.dir ?? 'tb'} onchange={(e) => setOpt('dir', e.target.value === 'tb' ? '' : e.target.value)}>
        <option value="tb">top to bottom</option>
        <option value="lr">left to right</option>
      </select>
    </label>
    <span class="spacer"></span>
    {#if counts}
      <span class="muted">{counts.total} issues · {counts.closed} closed · {counts.ready} ready{#if graph.hidden} · {graph.hidden} linked issues not drawn{/if}{#if graph.filtered} · {graph.filtered} closed hidden{/if}</span>
      <button onclick={() => fit()}>Fit</button>
    {/if}
    {#if layout && !showGantt}<button onclick={() => setOpt('gantt', '')}>Show timeline</button>{/if}
    {#if name || whole}<a href={hrefFor('graph')}>All work trees</a>{/if}
  </div>

  {#if name && !focusIssue}
    <p class="muted pad">No issue named “{name}”.</p>
  {:else if layout}
    <div class="split" class:with-gantt={showGantt}>
    <div class="stage" bind:clientWidth={width} bind:clientHeight={height}>
      <svg bind:this={svg} {width} {height}>
        <defs>
          <marker id="g-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
            <path d="M0,1 L9,5 L0,9 z" class="arrowhead" />
          </marker>
          <clipPath id="g-box-text"><rect x="10" y="0" width={BOX_W - 18} height={BOX_H} /></clipPath>
        </defs>
        <g transform="translate({transform.x},{transform.y}) scale({transform.k})">
          {#each layout.edges as e}
            <path d={e.d} class="gedge gedge-{e.kind}" marker-end="url(#g-arrow)">
              {#if e.through?.length}<title>through {e.through.join(', ')}</title>{/if}
            </path>
          {/each}
          {#each layout.nodes as n (n.name)}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <g
              class="box"
              class:focus={n.focus}
              class:avail={n.issue?.available}
              class:indirect={n.indirect}
              class:missing={!n.issue}
              class:closed={n.issue?.state === 'closed'}
              class:sel={opts.open === n.name}
              transform="translate({n.x},{n.y})"
              onclick={() => n.issue && openIssue(n.name)}
              ondblclick={() => n.issue && navigate('graph', n.name, { full: opts.full, closed: opts.closed })}
              role="button"
              tabindex="-1"
            >
              <rect width={BOX_W} height={BOX_H} rx="6" class="outer" />
              {#if n.focus}<rect x="4" y="4" width={BOX_W - 8} height={BOX_H - 8} rx="4" class="inner" />{/if}
              <rect x="0" y="0" width="5" height={BOX_H} rx="2" class="stripe" style:fill={n.issue ? `var(--c-state-${n.issue.state})` : 'var(--status-warning)'} />
              <g clip-path="url(#g-box-text)">
              {#if n.issue}
                {#each lines(n.issue.title) as line, li}
                  <text x="14" y={20 + li * 15} class="title">{line}</text>
                {/each}
                <text x="14" y={BOX_H - 9} class="meta">{n.issue.state}{n.issue.resolution === 'abandoned' ? ' (abandoned)' : ''} · {n.issue.priority} · {n.issue.effort}{n.issue.available ? ' · ready' : ''}</text>
              {:else}
                <text x="14" y="24" class="title">? {n.name}</text>
                <text x="14" y={BOX_H - 9} class="meta">the link names no issue</text>
              {/if}
              </g>
            </g>
          {/each}
        </g>
      </svg>
      <div class="legend">
        <div><svg width="34" height="10"><path d="M1,5 L33,5" class="gedge gedge-parent" /></svg> parent → sub-issue</div>
        <div><svg width="34" height="10"><path d="M1,5 L33,5" class="gedge gedge-depends-on" /></svg> dependency → dependent</div>
        <div><span class="key key-focus"></span> focus <span class="key key-avail"></span> ready <span class="key key-indirect"></span> only with full</div>
        <div class="muted">Click to read · double-click to refocus</div>
      </div>
    </div>
    {#if showGantt}
      <div class="timeline">
        <div class="tl-head">
          <h3>Timeline</h3>
          <span class="muted">Waiting <span class="key wait"></span> created to started · active <span class="key act"></span> started to closed or today, filled to the checklist progress · started is the first move to in-progress in ~/notes history</span>
          <span class="spacer"></span>
          <button onclick={() => setOpt('gantt', '0')}>Hide</button>
        </div>
        <Gantt rows={ganttRows} selected={opts.open ?? ''} />
      </div>
    {/if}
    </div>
  {:else}
    <div class="starts">
      {#if whole}
        <p class="muted">No issue in the filter has a parent or depends-on link.</p>
      {:else}
        <div class="starts-head">
          <h2>Work trees</h2>
          <p class="muted">Issues at the top of a parent or depends-on chain, for the current filters. Pick one to draw it the way <code>sisyphus graph</code> does.</p>
          <button onclick={() => setOpt('all', '1')}>Draw every work tree at once</button>
        </div>
        <div class="cards">
          {#each starts as s (s.issue.name)}
            <a class="card" href={hrefFor('graph', s.issue.name)}>
              <div class="ct">{s.issue.title}</div>
              <div class="mono muted small">{s.issue.name}</div>
              <div class="cm">
                {@render StateBadge(s.issue)}
                <span class="muted">{s.size} below or above · {s.open} not closed</span>
              </div>
            </a>
          {:else}
            <p class="muted">No issue in the filter starts a work tree.</p>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .gv { display: flex; flex-direction: column; height: 100%; }
  .controls { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 14px; padding: 8px 16px; color: var(--text-secondary); border-bottom: 1px solid var(--border); background: var(--surface-1); }
  .controls label { display: flex; gap: 6px; align-items: center; }
  .spacer { flex: 1; }
  .picker { position: relative; }
  .picker input { width: 300px; }
  .menu { position: absolute; z-index: 20; top: calc(100% + 4px); left: 0; width: 560px; background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); box-shadow: 0 8px 24px rgb(0 0 0 / 0.12); padding: 4px; }
  .menu button { display: flex; width: 100%; gap: 8px; align-items: center; border: 0; text-align: left; background: none; }
  .menu button:hover { background: var(--surface-2); }
  .pt { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; color: var(--text-primary); }
  .menu .mono { font-size: 11px; }
  .pad { padding: 24px; }
  .split { flex: 1; min-height: 0; display: flex; flex-direction: column; }
  .stage { position: relative; flex: 1; min-height: 0; overflow: hidden; background: var(--surface-1); }
  .with-gantt .stage { flex: 1 1 58%; }
  .timeline { flex: 0 1 42%; min-height: 160px; overflow: auto; border-top: 1px solid var(--border-strong); background: var(--surface-1); }
  .tl-head { display: flex; align-items: center; gap: 12px; padding: 6px 12px; border-bottom: 1px solid var(--border); font-size: 12px; position: sticky; left: 0; }
  .tl-head h3 { margin: 0; font-size: 13px; }
  .tl-head .key { display: inline-block; width: 18px; height: 8px; border-radius: 2px; vertical-align: middle; margin: 0 2px; }
  .tl-head .key.wait { background: var(--text-muted); opacity: 0.35; height: 5px; }
  .tl-head .key.act { background: var(--c-state-open); }
  svg { display: block; cursor: grab; }

  .gedge { fill: none; stroke: var(--text-secondary); stroke-width: 1.5; }
  .gedge-depends-on { stroke-dasharray: 2 4; stroke-linecap: round; stroke-width: 1.8; }
  .arrowhead { fill: var(--text-secondary); }

  .box { cursor: pointer; }
  .box .outer { fill: var(--surface-1); stroke: var(--border-strong); stroke-width: 1; }
  .box:hover .outer { stroke: var(--text-secondary); }
  .box.avail .outer { stroke: var(--text-primary); stroke-width: 2.5; }
  .box.indirect .outer { stroke-dasharray: 5 4; }
  .box.focus .outer { stroke: var(--text-primary); stroke-width: 1.5; }
  .box .inner { fill: none; stroke: var(--text-primary); stroke-width: 1.5; }
  .box.missing .outer { stroke: var(--status-warning); stroke-dasharray: 3 3; }
  .box.sel .outer { stroke: var(--accent); stroke-width: 3; }
  .box .title { font-size: 12.5px; font-weight: 550; fill: var(--text-primary); }
  .box.closed .title { fill: var(--text-muted); }
  .box .meta { font-size: 11px; fill: var(--text-muted); }

  .legend { position: absolute; left: 12px; bottom: 12px; background: color-mix(in srgb, var(--surface-1) 92%, transparent); border: 1px solid var(--border); border-radius: var(--radius); padding: 8px 12px; font-size: 12px; color: var(--text-secondary); display: grid; gap: 3px; }
  .legend > div { display: flex; align-items: center; gap: 6px; }
  .key { display: inline-block; width: 18px; height: 11px; border-radius: 3px; border: 1px solid var(--border-strong); margin-left: 6px; }
  .key-focus { border: 3px double var(--text-primary); }
  .key-avail { border: 2.5px solid var(--text-primary); }
  .key-indirect { border-style: dashed; }

  .starts { padding: 20px 24px 48px; overflow: auto; }
  .starts-head { margin-bottom: 14px; }
  .starts-head h2 { margin: 0 0 4px; font-size: 18px; }
  .starts-head p { margin: 0 0 10px; }
  .cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 10px; }
  .card { display: block; padding: 10px 12px; background: var(--surface-1); border: 1px solid var(--border); border-radius: var(--radius); color: var(--text-primary); }
  .card:hover { border-color: var(--border-strong); text-decoration: none; }
  .ct { font-weight: 600; line-height: 1.35; }
  .small { font-size: 11px; }
  .cm { display: flex; gap: 12px; margin-top: 6px; font-size: 12px; }
</style>
