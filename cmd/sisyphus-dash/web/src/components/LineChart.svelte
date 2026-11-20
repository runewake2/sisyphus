<script>
  // rows: [{ label, [series.key]: number }]; series: [{ key, label, color }].
  let { rows, series, area = false, height = 220, label = '' } = $props();

  const PAD = { l: 36, r: 16, t: 14, b: 26 };
  let width = $state(600);
  let hover = $state(null);

  const max = $derived(Math.max(1, ...rows.flatMap((r) => series.map((s) => r[s.key]))));
  const step = $derived(niceStep(max));
  const top = $derived(Math.ceil(max / step) * step);
  const ticks = $derived(Array.from({ length: Math.floor(top / step) + 1 }, (_, i) => i * step));

  function niceStep(m) {
    const raw = m / 4;
    const mag = 10 ** Math.floor(Math.log10(raw || 1));
    return [1, 2, 5, 10].map((f) => f * mag).find((s) => s >= raw) ?? mag * 10;
  }

  const x = (i) => PAD.l + (rows.length <= 1 ? (width - PAD.l - PAD.r) / 2 : (i * (width - PAD.l - PAD.r)) / (rows.length - 1));
  const y = (v) => height - PAD.b - (v / top) * (height - PAD.t - PAD.b);
  const path = (key) => rows.map((r, i) => `${i ? 'L' : 'M'}${x(i)},${y(r[key])}`).join(' ');
  const every = $derived(Math.max(1, Math.ceil((rows.length * 64) / Math.max(1, width - PAD.l - PAD.r))));

  function onmove(e) {
    const rect = e.currentTarget.getBoundingClientRect();
    const px = e.clientX - rect.left;
    const s = rows.length > 1 ? (width - PAD.l - PAD.r) / (rows.length - 1) : 1;
    hover = Math.max(0, Math.min(rows.length - 1, Math.round((px - PAD.l) / s)));
  }
</script>

<div class="chart" bind:clientWidth={width}>
  <svg {width} {height} role="img" aria-label={label} onpointermove={onmove} onpointerleave={() => (hover = null)}>
    {#each ticks as v}
      <line x1={PAD.l} x2={width - PAD.r} y1={y(v)} y2={y(v)} class="grid-line" />
      <text x={PAD.l - 6} y={y(v) + 4} class="axis" text-anchor="end">{v}</text>
    {/each}
    {#each rows as r, i}
      {#if i % every === 0 || i === rows.length - 1}
        <text x={x(i)} y={height - 8} class="axis" text-anchor={i === rows.length - 1 && rows.length > 1 ? 'end' : i === 0 ? 'start' : 'middle'}>{r.label}</text>
      {/if}
    {/each}
    {#if hover !== null}<line x1={x(hover)} x2={x(hover)} y1={PAD.t} y2={height - PAD.b} class="cross" />{/if}
    {#if area && series.length === 1}
      <path d="{path(series[0].key)} L{x(rows.length - 1)},{y(0)} L{x(0)},{y(0)} Z" class="area" style:fill={series[0].color} />
    {/if}
    {#each series as s (s.key)}
      <path d={path(s.key)} class="series" style:stroke={s.color} />
      {#each rows as r, i}
        <circle cx={x(i)} cy={y(r[s.key])} r={hover === i ? 5 : 3} class="mark" style:fill={s.color} />
      {/each}
    {/each}
  </svg>
  {#if hover !== null}
    <div class="tip" style:left="{x(hover)}px">
      <b>{rows[hover].title ?? rows[hover].label}</b>
      {#each series as s}
        <div><span class="sw" style:background={s.color}></span>{rows[hover][s.key]} {s.label}</div>
      {/each}
    </div>
  {/if}
</div>

<style>
  .chart { position: relative; }
  svg { display: block; }
  .grid-line { stroke: var(--grid); stroke-width: 1; }
  .axis { font-size: 11px; fill: var(--text-muted); font-variant-numeric: tabular-nums; }
  .series { fill: none; stroke-width: 2; stroke-linejoin: round; }
  .area { opacity: 0.1; }
  .mark { stroke: var(--surface-1); stroke-width: 2; }
  .cross { stroke: var(--border-strong); stroke-width: 1; }
  .tip {
    position: absolute;
    top: 0;
    transform: translateX(-50%);
    background: var(--surface-1);
    border: 1px solid var(--border);
    border-radius: 6px;
    padding: 4px 8px;
    font-size: 12px;
    pointer-events: none;
    white-space: nowrap;
    box-shadow: 0 4px 12px rgb(0 0 0 / 0.1);
  }
  .sw { display: inline-block; width: 10px; height: 2px; vertical-align: middle; margin-right: 5px; }
</style>
