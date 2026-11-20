<script>
  import { onMount } from 'svelte';
  import { forceSimulation, forceLink, forceManyBody, forceCollide, forceX, forceY } from 'd3-force';
  import { zoom as d3zoom, zoomIdentity } from 'd3-zoom';
  import { select } from 'd3-selection';
  import { app, openIssue, setOpt, groupIndex } from '../lib/state.svelte.js';
  import { filterIssues, COLOR_BY, colorVar, EFFORT_RADIUS, EFFORTS } from '../lib/model.js';

  const KINDS = [
    ['parent', 'Parent → sub-issue'],
    ['depends-on', 'Dependency → dependent'],
    ['deferred-from', 'Deferred from'],
    ['mention', 'Mention in the body'],
  ];
  const LINK_DISTANCE = { parent: 34, 'depends-on': 46, 'deferred-from': 56, mention: 80 };
  const LINK_STRENGTH = { parent: 0.5, 'depends-on': 0.35, 'deferred-from': 0.15, mention: 0.03 };

  const opts = $derived(app.route.opts);
  const colorMode = $derived(COLOR_BY[opts.color] ? opts.color : 'state');
  const clusterBy = $derived(opts.cluster ?? 'component');
  const kinds = $derived(opts.links ? opts.links.split(',').filter(Boolean) : ['parent', 'depends-on', 'deferred-from', 'mention']);
  const linkedOnly = $derived(opts.linked === '1');

  const issues = $derived(filterIssues(app.tracker, app.route.filters));

  // An issue in more than one group clusters with the first group that holds it.
  const clusterOf = (i) =>
    clusterBy === 'project'
      ? i.project
      : clusterBy === 'component'
        ? i.component ? `${i.project}/${i.component}` : i.project
        : clusterBy === 'group'
          ? (groupIndex().get(i.name)?.[0]?.name ?? '(no group)')
          : '';

  let width = $state(800);
  let height = $state(600);
  let svg;
  let zoomer;
  let transform = $state({ x: 0, y: 0, k: 1 });
  let frame = $state.raw({ nodes: [], links: [], clusters: [] });
  let hover = $state(null);
  let pointer = $state({ x: 0, y: 0 });
  const positions = new Map();
  let fitted = false;

  const model = $derived.by(() => {
    const names = new Set(issues.map((i) => i.name));
    const links = (app.tracker?.edges ?? []).filter((e) => kinds.includes(e.kind) && names.has(e.from) && names.has(e.to));
    let list = issues;
    if (linkedOnly) {
      const linked = new Set(links.flatMap((e) => [e.from, e.to]));
      list = issues.filter((i) => linked.has(i.name));
    }
    return { list, links };
  });

  const neighbors = $derived.by(() => {
    const m = new Map();
    for (const e of model.links) {
      if (!m.has(e.from)) m.set(e.from, new Set());
      if (!m.has(e.to)) m.set(e.to, new Set());
      m.get(e.from).add(e.to);
      m.get(e.to).add(e.from);
    }
    return m;
  });

  const focus = $derived(hover?.id ?? opts.open ?? null);
  const lit = $derived(focus ? new Set([focus, ...(neighbors.get(focus) ?? [])]) : null);

  $effect(() => {
    const { list, links } = model;
    const key = clusterOf;
    const centers = packClusters(list, key);

    const nodes = list.map((issue) => {
      const p = positions.get(issue.name) ?? { ...(centers.get(key(issue)) ?? { x: 0, y: 0 }) };
      return { id: issue.name, issue, r: EFFORT_RADIUS[issue.effort] ?? 7, x: p.x + Math.random() * 4, y: p.y + Math.random() * 4, cluster: key(issue) };
    });
    const simLinks = links.map((e) => ({ source: e.from, target: e.to, kind: e.kind }));
    const sim = forceSimulation(nodes)
      .force(
        'link',
        forceLink(simLinks)
          .id((d) => d.id)
          .distance((l) => LINK_DISTANCE[l.kind])
          // A link between clusters pulls weakly, so that it does not drag a small cluster into a large one.
          .strength((l) => LINK_STRENGTH[l.kind] * (l.source.cluster === l.target.cluster ? 1 : 0.15)),
      )
      .force('charge', forceManyBody().strength(-38).distanceMax(320))
      .force('collide', forceCollide((d) => d.r + 3))
      .force('x', forceX((d) => centers.get(d.cluster)?.x ?? 0).strength(clusterBy === 'none' ? 0.03 : 0.16))
      .force('y', forceY((d) => centers.get(d.cluster)?.y ?? 0).strength(clusterBy === 'none' ? 0.03 : 0.16))
      .alpha(positions.size ? 0.5 : 1)
      .alphaDecay(0.035);

    let ticks = 0;
    sim.on('tick', () => {
      if (++ticks === 160 && !fitted) {
        fitted = true;
        queueMicrotask(fit);
      }
      const byCluster = new Map();
      for (const n of nodes) {
        positions.set(n.id, { x: n.x, y: n.y });
        if (!n.cluster) continue;
        const c = byCluster.get(n.cluster) ?? { sx: 0, n: 0, minY: Infinity, minX: Infinity, maxX: -Infinity };
        c.sx += n.x;
        c.n++;
        c.minY = Math.min(c.minY, n.y - n.r);
        byCluster.set(n.cluster, c);
      }
      frame = {
        nodes: nodes.map((n) => ({ id: n.id, x: n.x, y: n.y, r: n.r, issue: n.issue })),
        links: simLinks.map((l) => ({ ...shorten(l.source, l.target), kind: l.kind, from: l.source.id, to: l.target.id })),
        clusters: [...byCluster.entries()].map(([name, c]) => ({ name, x: c.sx / c.n, y: c.minY - 10, n: c.n })),
      };
    });
    return () => sim.stop();
  });

  // packClusters gives each cluster a center so that no two cluster circles overlap. The largest
  // cluster sits in the middle; each next one takes the first free spot on a spiral around it.
  function packClusters(list, key) {
    const area = new Map();
    for (const i of list) {
      const r = (EFFORT_RADIUS[i.effort] ?? 7) + 3;
      area.set(key(i), (area.get(key(i)) ?? 0) + r * r);
    }
    const placed = [];
    const centers = new Map();
    for (const [k, a] of [...area.entries()].sort((x, y) => y[1] - x[1])) {
      const r = Math.sqrt(a) * 1.35 + 24;
      let x = 0;
      let y = 0;
      for (let step = 0; step < 4000; step++) {
        const ang = step * 0.35;
        const dist = step * 2.2;
        x = dist * Math.cos(ang);
        y = dist * Math.sin(ang) * 0.75;
        if (placed.every((p) => Math.hypot(p.x - x, p.y - y) > p.r + r)) break;
      }
      placed.push({ x, y, r });
      centers.set(k, { x, y });
    }
    return centers;
  }

  // shorten ends a link at the edge of its target circle, so that an arrowhead stays visible.
  function shorten(s, t) {
    const dx = t.x - s.x;
    const dy = t.y - s.y;
    const d = Math.hypot(dx, dy) || 1;
    return { x1: s.x, y1: s.y, x2: t.x - (dx / d) * (t.r + 2), y2: t.y - (dy / d) * (t.r + 2) };
  }

  function fit() {
    const ns = frame.nodes;
    if (!ns.length || !svg) return;
    let [x0, y0, x1, y1] = [Infinity, Infinity, -Infinity, -Infinity];
    for (const n of ns) {
      x0 = Math.min(x0, n.x - n.r);
      y0 = Math.min(y0, n.y - n.r - 20);
      x1 = Math.max(x1, n.x + n.r);
      y1 = Math.max(y1, n.y + n.r);
    }
    const k = Math.min(1.5, 0.92 * Math.min(width / (x1 - x0 || 1), height / (y1 - y0 || 1)));
    const t = zoomIdentity.translate(width / 2 - (k * (x0 + x1)) / 2, height / 2 - (k * (y0 + y1)) / 2).scale(k);
    select(svg).transition().duration(400).call(zoomer.transform, t);
  }

  onMount(() => {
    zoomer = d3zoom()
      .scaleExtent([0.1, 8])
      .on('zoom', (e) => (transform = { x: e.transform.x, y: e.transform.y, k: e.transform.k }));
    select(svg).call(zoomer).on('dblclick.zoom', null);
    select(svg).call(zoomer.transform, zoomIdentity.translate(width / 2, height / 2).scale(0.8));
  });

  function toggleKind(k) {
    const next = kinds.includes(k) ? kinds.filter((x) => x !== k) : [...kinds, k];
    setOpt('links', next.length === KINDS.length ? '' : next.join(',') || 'none');
  }

  function onmove(e, n) {
    const rect = svg.getBoundingClientRect();
    pointer = { x: e.clientX - rect.left, y: e.clientY - rect.top };
    hover = n;
  }

  const showAllLabels = $derived(transform.k > (frame.nodes.length > 80 ? 3 : 1.7));
  const truncate = (s, n = 34) => (s.length > n ? s.slice(0, n - 1) + '…' : s);
</script>

<div class="cloud">
  <div class="controls">
    <label>Color
      <select value={colorMode} onchange={(e) => setOpt('color', e.target.value)}>
        <option value="state">state</option>
        <option value="priority">priority</option>
        <option value="type">type</option>
      </select>
    </label>
    <label>Cluster
      <select value={clusterBy} onchange={(e) => { setOpt('cluster', e.target.value); }}>
        <option value="component">component</option>
        <option value="project">project</option>
        {#if app.groups.length}<option value="group">group</option>{/if}
        <option value="none">none</option>
      </select>
    </label>
    <span class="sep"></span>
    {#each KINDS as [k, label]}
      <button class="kind" class:active={kinds.includes(k)} onclick={() => toggleKind(k)} title={label}>
        <svg width="26" height="10" aria-hidden="true"><line x1="1" y1="5" x2="25" y2="5" class="edge edge-{k}" /></svg>
        {k}
      </button>
    {/each}
    <label><input type="checkbox" checked={linkedOnly} onchange={(e) => setOpt('linked', e.target.checked ? '1' : '')} /> Only linked issues</label>
    <span class="spacer"></span>
    <span class="muted">{frame.nodes.length} issues · {frame.links.length} links</span>
    <button onclick={fit}>Fit</button>
  </div>

  <div class="stage" bind:clientWidth={width} bind:clientHeight={height}>
    <svg bind:this={svg} {width} {height} role="img" aria-label="Cloud of related issues">
      <defs>
        {#each KINDS as [k]}
          <marker id="arrow-{k}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
            <path d="M0,1 L9,5 L0,9 z" class="arrow arrow-{k}" />
          </marker>
        {/each}
      </defs>
      <g transform="translate({transform.x},{transform.y}) scale({transform.k})">
        <g class="links">
          {#each frame.links as l (l.from + '>' + l.to + l.kind)}
            <line
              x1={l.x1} y1={l.y1} x2={l.x2} y2={l.y2}
              class="edge edge-{l.kind}"
              class:dim={lit && !(l.from === focus || l.to === focus)}
              class:hot={lit && (l.from === focus || l.to === focus)}
              marker-end={l.kind === 'mention' ? null : `url(#arrow-${l.kind})`}
              stroke-width={1.3 / Math.sqrt(transform.k)}
            />
          {/each}
        </g>
        {#if clusterBy !== 'none'}
          <g class="clusters">
            {#each frame.clusters as c (c.name)}
              {#if c.n >= 2 || showAllLabels}
                <text x={c.x} y={c.y} font-size={12 / Math.sqrt(transform.k)} class:dim={lit}>{c.name} <tspan class="n">{c.n}</tspan></text>
              {/if}
            {/each}
          </g>
        {/if}
        <g class="nodes">
          {#each frame.nodes as n (n.id)}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <g
              transform="translate({n.x},{n.y})"
              class="node"
              class:dim={lit && !lit.has(n.id)}
              class:sel={opts.open === n.id}
              onpointermove={(e) => onmove(e, n)}
              onpointerleave={() => (hover = null)}
              onclick={() => openIssue(n.id)}
              role="button"
              tabindex="-1"
            >
              <circle r={n.r + 6} class="hit" />
              <circle r={n.r} fill={colorVar(colorMode, n.issue)} class:closed={n.issue.state === 'closed'} class:blocked={n.issue.blocked} />
              {#if showAllLabels || (lit && lit.has(n.id))}
                <text y={n.r + 11} font-size={11 / Math.sqrt(transform.k)}>{truncate(n.issue.title)}</text>
              {/if}
            </g>
          {/each}
        </g>
      </g>
    </svg>

    {#if hover}
      <div class="tip" style:left="{Math.min(pointer.x + 14, width - 300)}px" style:top="{pointer.y + 14}px">
        <div class="tt">{hover.issue.title}</div>
        <div class="mono muted small">{hover.id}</div>
        <div class="row">
          <span><span class="dot" style:background="var(--c-state-{hover.issue.state})"></span> {hover.issue.state}</span>
          <span>{hover.issue.priority}</span>
          <span>{hover.issue.effort}</span>
          {#if hover.issue.available}<span class="ok">ready</span>{/if}
          {#if hover.issue.blocked}<span class="bad">blocked</span>{/if}
        </div>
        {#if neighbors.get(hover.id)?.size}<div class="muted small">{neighbors.get(hover.id).size} linked issues</div>{/if}
      </div>
    {/if}

    <div class="legend">
      <div class="lg-title">{colorMode}</div>
      {#each COLOR_BY[colorMode].keys as k}
        <div class="lg"><span class="dot" style:background="var({COLOR_BY[colorMode].var(k)})"></span>{k}</div>
      {/each}
      <div class="lg-title">size</div>
      <div class="sizes">
        {#each EFFORTS as e}
          <span class="lg"><svg width={EFFORT_RADIUS[e] * 2 + 2} height="28"><circle cx={EFFORT_RADIUS[e] + 1} cy="14" r={EFFORT_RADIUS[e]} class="size-dot" /></svg>{e}</span>
        {/each}
      </div>
      <div class="muted small hint">A red ring marks a blocked issue. Hover to see the links of an issue. Scroll to zoom; drag to pan.</div>
    </div>
  </div>
</div>

<style>
  .cloud { display: flex; flex-direction: column; height: 100%; }
  .controls { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; padding: 8px 16px; color: var(--text-secondary); border-bottom: 1px solid var(--border); background: var(--surface-1); }
  .controls label { display: flex; align-items: center; gap: 6px; }
  .sep { width: 1px; height: 18px; background: var(--border); }
  .spacer { flex: 1; }
  .kind { display: inline-flex; align-items: center; gap: 4px; font-size: 12px; opacity: 0.55; }
  .kind.active { opacity: 1; }
  .stage { position: relative; flex: 1; min-height: 0; overflow: hidden; background: var(--surface-1); }
  svg { display: block; cursor: grab; touch-action: none; }
  svg:active { cursor: grabbing; }

  .edge { stroke: var(--text-muted); fill: none; opacity: 0.7; }
  .edge-parent { stroke: var(--text-secondary); }
  .edge-depends-on { stroke-dasharray: 5 3; }
  .edge-deferred-from { stroke-dasharray: 1.5 3; stroke-linecap: round; }
  .edge-mention { opacity: 0.35; }
  .kind .edge { stroke-width: 1.5; opacity: 1; }
  .edge.dim { opacity: 0.08; }
  .edge.hot { opacity: 1; stroke: var(--text-primary); }
  .arrow { fill: var(--text-muted); }
  .arrow-parent { fill: var(--text-secondary); }

  .node { cursor: pointer; transition: opacity 120ms; }
  .node.dim { opacity: 0.15; }
  .hit { fill: transparent; }
  .node circle:not(.hit) { stroke: var(--surface-1); stroke-width: 2; }
  .node circle.blocked { stroke: var(--status-critical); stroke-width: 2.5; }
  .node circle.closed { opacity: 0.75; }
  .node.sel circle:not(.hit) { stroke: var(--accent); stroke-width: 3; }
  .node text { fill: var(--text-primary); text-anchor: middle; pointer-events: none; paint-order: stroke; stroke: var(--surface-1); stroke-width: 3px; }
  .clusters text { fill: var(--text-secondary); text-anchor: middle; font-weight: 600; pointer-events: none; paint-order: stroke; stroke: var(--surface-1); stroke-width: 4px; }
  .clusters text.dim { opacity: 0.25; }
  .clusters .n { fill: var(--text-muted); font-weight: 400; }

  .tip {
    position: absolute;
    pointer-events: none;
    max-width: 300px;
    background: var(--surface-1);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 6px 20px rgb(0 0 0 / 0.14);
    padding: 8px 10px;
    font-size: 13px;
    z-index: 5;
  }
  .tt { font-weight: 600; line-height: 1.35; }
  .small { font-size: 11px; }
  .row { display: flex; gap: 10px; margin-top: 4px; color: var(--text-secondary); }
  .ok { color: var(--text-primary); border-bottom: 2px solid var(--status-good); }
  .bad { color: var(--text-primary); border-bottom: 2px solid var(--status-critical); }

  .legend {
    position: absolute;
    left: 12px;
    bottom: 12px;
    background: color-mix(in srgb, var(--surface-1) 92%, transparent);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    padding: 8px 12px;
    font-size: 12px;
    color: var(--text-secondary);
  }
  .lg-title { font-size: 11px; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-muted); margin-top: 4px; }
  .lg { display: flex; align-items: center; gap: 6px; }
  .sizes { display: flex; gap: 10px; align-items: center; }
  .size-dot { fill: var(--border-strong); }
  .hint { margin-top: 6px; max-width: 220px; }
</style>
