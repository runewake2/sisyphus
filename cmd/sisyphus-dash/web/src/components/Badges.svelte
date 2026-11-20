<script module>
  const LEVEL = { critical: 4, high: 3, medium: 2, low: 1 };
  export { StateBadge, PriorityBadge };
</script>

{#snippet StateBadge(issue)}
  <span class="badge" title={issue.resolution ? `${issue.state} · ${issue.resolution}` : issue.state}>
    <span class="dot" style:background="var(--c-state-{issue.state})"></span>
    {issue.state === 'closed' && issue.resolution === 'abandoned' ? 'abandoned' : issue.state}
  </span>
{/snippet}

{#snippet PriorityBadge(priority)}
  <span class="badge prio-{priority}">
    <span class="bars" aria-hidden="true">
      {#each [0, 1, 2, 3] as k}
        <i class:on={k < LEVEL[priority]}></i>
      {/each}
    </span>
    {priority}
  </span>
{/snippet}

<style>
  .badge {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    white-space: nowrap;
    color: var(--text-secondary);
  }
  .bars { display: inline-flex; gap: 1px; align-items: flex-end; height: 10px; }
  .bars i { width: 3px; background: var(--border-strong); border-radius: 1px; }
  .bars i:nth-child(1) { height: 4px; }
  .bars i:nth-child(2) { height: 6px; }
  .bars i:nth-child(3) { height: 8px; }
  .bars i:nth-child(4) { height: 10px; }
  .bars i.on { background: var(--text-secondary); }
  .prio-critical .bars i.on { background: var(--status-critical); }
  .prio-critical { color: var(--text-primary); font-weight: 600; }
</style>
