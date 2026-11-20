<script>
  import { openIssue } from '../lib/state.svelte.js';

  let { rows, selected = '' } = $props();

  const ROW_H = 26;
  const BAR_H = 12;
  const DAY = 86400000;
  const PAD_R = 18;

  let width = $state(800);
  let hover = $state(null);
  let pointer = $state({ x: 0, y: 0 });
  const now = Date.now();

  const day = (d) => Date.parse(d + 'T00:00:00Z');

  // span splits an issue's life into a waiting part, created to started, and an active part,
  // started to closed or now. Without a recorded start, a closed issue has one part of unknown kind.
  function span(i) {
    const created = i.created ? day(i.created) : i.started ? Date.parse(i.started) : now;
    const end = i.closed ? Math.min(day(i.closed) + DAY, now) : now;
    const started = i.started && i.state !== 'open' ? Math.max(created, Date.parse(i.started)) : null;
    if (i.state === 'open') return { created, waitEnd: end, activeStart: null, end };
    if (started === null) {
      return i.state === 'in-progress' ? { created, waitEnd: created, activeStart: created, end } : { created, waitEnd: null, activeStart: null, end, unknown: true };
    }
    return { created, waitEnd: started, activeStart: started, end };
  }

  const items = $derived(rows.map((i, idx) => ({ issue: i, idx, ...span(i) })));
  // The axis ends just after today and shows at least two weeks, so that new work is not a sliver.
  const t0 = $derived(Math.min(now - 14 * DAY, ...items.map((r) => r.created - DAY)));
  const t1 = now + 2 * DAY;
  const x = (t) => ((t - t0) / (t1 - t0)) * Math.max(1, width - PAD_R);
  const y = (idx) => idx * ROW_H + ROW_H / 2;

  const ticks = $derived.by(() => {
    const out = [];
    const d = new Date(t0);
    d.setUTCHours(0, 0, 0, 0);
    d.setUTCDate(d.getUTCDate() + ((8 - d.getUTCDay()) % 7));
    const stepDays = (t1 - t0) / DAY > 120 ? 28 : (t1 - t0) / DAY > 60 ? 14 : 7;
    for (; d.getTime() < t1; d.setUTCDate(d.getUTCDate() + stepDays)) out.push(d.getTime());
    return out;
  });
  const fmt = (t) => new Date(t).toLocaleDateString(undefined, { month: 'short', day: 'numeric', timeZone: 'UTC' });
  const days = (a, b) => Math.max(0, Math.round((b - a) / DAY));

  function onmove(e, r) {
    const rect = e.currentTarget.closest('.gantt').getBoundingClientRect();
    pointer = { x: e.clientX - rect.left, y: e.clientY - rect.top };
    hover = r;
  }

  const progress = (i) => (i.state === 'closed' ? (i.resolution === 'abandoned' ? 0 : 1) : i.tasks ? i.tasksDone / i.tasks : 0);
</script>

<div class="gantt">
  <div class="head">
    <div class="lab"></div>
    <div class="axis" bind:clientWidth={width}>
      <svg {width} height="22">
        {#each ticks as tk}<text x={x(tk)} y="15" class="tick">{fmt(tk)}</text>{/each}
        <text x={x(now)} y="15" class="today-label">today</text>
      </svg>
    </div>
  </div>
  <div class="body">
    <div class="labels">
      {#each items as r (r.issue.name)}
        <button class="lrow" class:sel={selected === r.issue.name} class:hot={hover?.issue === r.issue} style:height="{ROW_H}px"
          onclick={() => openIssue(r.issue.name)} onpointerenter={() => (hover = r)} onpointerleave={() => (hover = null)} title={r.issue.name}>
          <span class="dot" style:background="var(--c-state-{r.issue.state})"></span>
          <span class="lt" class:closed={r.issue.state === 'closed'}>{r.issue.title}</span>
        </button>
      {/each}
    </div>
    <svg class="plot" {width} height={items.length * ROW_H}>
      <defs>
        <pattern id="gantt-hatch" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
          <line x1="0" y1="0" x2="0" y2="6" class="hatch" />
        </pattern>
      </defs>
      {#each ticks as tk}<line x1={x(tk)} x2={x(tk)} y1="0" y2={items.length * ROW_H} class="grid" />{/each}
      {#each items as r (r.issue.name)}
        {#if r.idx % 2}<rect x="0" y={r.idx * ROW_H} {width} height={ROW_H} class="band" />{/if}
      {/each}
      {#each items as r (r.issue.name)}
        {@const i = r.issue}
        {@const top = y(r.idx) - BAR_H / 2}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <g class="row" class:sel={selected === i.name} class:dim={hover && hover !== r} onpointermove={(e) => onmove(e, r)} onpointerleave={() => (hover = null)} onclick={() => openIssue(i.name)} role="button" tabindex="-1">
          <rect x="0" y={r.idx * ROW_H} {width} height={ROW_H} class="hit" />
          {#if r.unknown}
            <rect x={x(r.created)} y={top} width={Math.max(3, x(r.end) - x(r.created))} height={BAR_H} rx="3" class="unknown" />
          {:else}
            {#if r.waitEnd !== null && r.waitEnd > r.created}
              <rect x={x(r.created)} y={top + 2} width={Math.max(2, x(r.waitEnd) - x(r.created))} height={BAR_H - 4} rx="2" class="wait" />
            {/if}
            {#if r.activeStart !== null}
              {@const w = Math.max(3, x(r.end) - x(r.activeStart))}
              <rect x={x(r.activeStart)} y={top} width={w} height={BAR_H} rx="3" class="active" style:fill="var(--c-state-{i.state})" />
              {#if progress(i) > 0}
                <rect x={x(r.activeStart)} y={top} width={w * progress(i)} height={BAR_H} rx="3" class="done" style:fill="var(--c-state-{i.state})" />
              {/if}
              {#if i.resolution === 'abandoned'}<rect x={x(r.activeStart)} y={top} width={w} height={BAR_H} rx="3" fill="url(#gantt-hatch)" />{/if}
            {/if}
          {/if}
          {#if i.tasks && i.state !== 'closed'}
            <text x={x(r.end) + 5} y={y(r.idx) + 4} class="pct">{i.tasksDone}/{i.tasks}</text>
          {/if}
        </g>
      {/each}
      <line x1={x(now)} x2={x(now)} y1="0" y2={items.length * ROW_H} class="today" />
    </svg>
  </div>

  {#if hover}
    {@const i = hover.issue}
    <div class="tip" style:left="{pointer.x + 304 > 300 + width ? Math.max(0, pointer.x - 300) : pointer.x + 14}px" style:top="{pointer.y + 16}px">
      <div class="tt">{i.title}</div>
      <div class="muted mono small">{i.name}</div>
      <div class="grid2">
        <span>Created</span><span>{i.created ?? '–'}</span>
        <span>Started</span><span>{i.started ? new Date(i.started).toLocaleDateString() : 'not recorded'}</span>
        {#if i.closed}<span>Closed</span><span>{i.closed} · {i.resolution}</span>{/if}
        {#if hover.waitEnd !== null && !hover.unknown}<span>Waited</span><span>{days(hover.created, hover.waitEnd)}d</span>{/if}
        {#if hover.activeStart !== null}<span>Active</span><span>{days(hover.activeStart, hover.end)}d</span>{/if}
        {#if hover.unknown}<span>Open for</span><span>{days(hover.created, hover.end)}d, start not recorded</span>{/if}
        <span>Checklist</span><span>{i.tasks ? `${i.tasksDone} of ${i.tasks}` : 'none'}</span>
        {#if i.checks}<span>Checks</span><span>{i.checksDone} of {i.checks} passed{i.checksFailing ? `, ${i.checksFailing} failing` : ''}</span>{/if}
      </div>
    </div>
  {/if}
</div>

<style>
  .gantt { position: relative; font-size: 12px; }
  .head { display: flex; position: sticky; top: 0; z-index: 3; background: var(--surface-1); border-bottom: 1px solid var(--border); }
  .lab { width: 300px; flex: none; }
  .axis { flex: 1; min-width: 0; }
  .tick { fill: var(--text-muted); font-size: 11px; text-anchor: middle; font-variant-numeric: tabular-nums; }
  .today-label { fill: var(--accent); font-size: 11px; text-anchor: middle; font-weight: 600; }
  .body { display: flex; }
  .labels { width: 300px; flex: none; border-right: 1px solid var(--border); }
  .lrow { display: flex; align-items: center; gap: 6px; width: 100%; border: 0; border-radius: 0; background: none; padding: 0 10px; text-align: left; }
  .lrow:nth-child(even) { background: var(--surface-0); }
  .lrow.hot, .lrow:hover { background: var(--surface-2); }
  .lrow.sel { background: var(--accent-soft); }
  .lt { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .lt.closed { color: var(--text-muted); }
  .plot { display: block; flex: 1; min-width: 0; }
  .grid { stroke: var(--grid); }
  .band { fill: var(--surface-0); }
  .hit { fill: transparent; }
  .row { cursor: pointer; }
  .row.dim { opacity: 0.55; }
  .wait { fill: var(--text-muted); opacity: 0.35; }
  .active { opacity: 0.35; }
  .done { opacity: 1; }
  .unknown { fill: var(--c-state-closed); opacity: 0.45; stroke: var(--c-state-closed); stroke-dasharray: 3 2; }
  .hatch { stroke: var(--text-secondary); stroke-width: 1.5; }
  .row.sel .active, .row.sel .wait, .row.sel .unknown { stroke: var(--accent); stroke-width: 2; }
  .pct { fill: var(--text-secondary); font-size: 10.5px; font-variant-numeric: tabular-nums; }
  .today { stroke: var(--accent); stroke-width: 1.5; stroke-dasharray: 4 3; }
  .tip {
    position: absolute;
    z-index: 5;
    pointer-events: none;
    width: 290px;
    background: var(--surface-1);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 6px 20px rgb(0 0 0 / 0.14);
    padding: 8px 10px;
  }
  .tt { font-weight: 600; font-size: 13px; line-height: 1.35; }
  .small { font-size: 11px; }
  .grid2 { display: grid; grid-template-columns: max-content 1fr; gap: 1px 10px; margin-top: 6px; color: var(--text-secondary); }
  .grid2 span:nth-child(odd) { color: var(--text-muted); }
</style>
