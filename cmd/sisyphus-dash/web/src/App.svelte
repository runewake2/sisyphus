<script>
  import { onMount } from 'svelte';
  import { app, load, loadGroups, poll, hrefFor, closeIssue } from './lib/state.svelte.js';
  import FilterBar from './components/FilterBar.svelte';
  import Backlog from './views/Backlog.svelte';
  import Cloud from './views/Cloud.svelte';
  import GraphView from './views/GraphView.svelte';
  import Stats from './views/Stats.svelte';
  import Groups from './views/Groups.svelte';
  import Activity from './views/Activity.svelte';
  import IssueView from './views/IssueView.svelte';

  onMount(() => {
    load();
    loadGroups();
    return poll();
  });

  const TABS = [
    ['backlog', 'Backlog'],
    ['cloud', 'Cloud'],
    ['graph', 'Graph'],
    ['groups', 'Groups'],
    ['activity', 'Activity'],
    ['stats', 'Stats'],
  ];
  const view = $derived(app.route.view);
  const open = $derived(app.route.opts.open);

  function onkeydown(e) {
    if (e.key === 'Escape' && open && !e.defaultPrevented) closeIssue();
    if (e.key === '/' && !['INPUT', 'TEXTAREA', 'SELECT'].includes(document.activeElement?.tagName)) {
      e.preventDefault();
      document.querySelector('.bar input[type="search"]')?.focus();
    }
  }

  const unseen = $derived(app.tracker ? app.tracker.issues.filter((i) => i.changed && i.changed > app.seenAt).length : 0);
  const loaded = $derived(app.tracker ? new Date(app.tracker.loadedAt).toLocaleTimeString() : '');
</script>

<svelte:window {onkeydown} />

<div class="shell">
  <nav>
    <a class="brand" href={hrefFor('backlog')}>sisyphus<span>dash</span></a>
    {#each TABS as [key, label]}
      <a class="tab" class:on={view === key} href={hrefFor(key)}>{label}{#if key === 'activity' && unseen}<span class="badge" title="Issues changed since you last looked">{unseen}</span>{/if}</a>
    {/each}
    <span class="spacer"></span>
    {#if app.error}<span class="err" title={app.error}>⚠ cannot reach the server</span>{/if}
    {#if app.tracker}
      <span class="muted small" title={app.tracker.root}>{app.tracker.issues.length} issues · loaded {loaded}</span>
    {/if}
  </nav>

  {#if !app.tracker}
    <p class="muted center">{app.error || 'Loading the tracker…'}</p>
  {:else}
    {#if view !== 'issue' && view !== 'groups'}<FilterBar />{/if}
    <div class="body">
      <main class:scroll={view === 'backlog' || view === 'stats' || view === 'issue' || view === 'groups' || view === 'activity'}>
        {#if view === 'backlog'}<Backlog />
        {:else if view === 'cloud'}<Cloud />
        {:else if view === 'graph'}<GraphView />
        {:else if view === 'groups'}<Groups />
        {:else if view === 'activity'}<Activity />
        {:else if view === 'stats'}<Stats />
        {:else if view === 'issue'}<IssueView name={app.route.name} />
        {/if}
      </main>
      {#if open && view !== 'issue'}
        <aside>
          {#key open}<IssueView name={open} panel />{/key}
        </aside>
      {/if}
    </div>
  {/if}
</div>

<style>
  .shell { display: flex; flex-direction: column; height: 100%; }
  nav {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 0 16px;
    height: 46px;
    flex: none;
    background: var(--surface-1);
    border-bottom: 1px solid var(--border);
  }
  .brand { font-weight: 700; color: var(--text-primary); margin-right: 18px; letter-spacing: -0.01em; }
  .brand span { color: var(--accent); margin-left: 1px; }
  .brand:hover { text-decoration: none; }
  .tab { padding: 12px 12px 11px; color: var(--text-secondary); border-bottom: 2px solid transparent; }
  .tab:hover { color: var(--text-primary); text-decoration: none; }
  .tab.on { color: var(--text-primary); border-bottom-color: var(--accent); font-weight: 600; }
  .spacer { flex: 1; }
  .badge { margin-left: 6px; font-size: 11px; font-weight: 600; padding: 0 6px; border-radius: 999px; background: var(--accent); color: #fff; font-variant-numeric: tabular-nums; }
  .small { font-size: 12px; }
  .err { color: var(--text-primary); border-bottom: 2px solid var(--status-critical); font-size: 12px; margin-right: 10px; }
  .center { text-align: center; padding: 48px; }
  .body { flex: 1; display: flex; min-height: 0; }
  main { flex: 1; min-width: 0; min-height: 0; overflow: hidden; }
  main.scroll { overflow-y: auto; }
  aside {
    width: min(640px, 48vw);
    flex: none;
    border-left: 1px solid var(--border);
    background: var(--surface-0);
    overflow-y: auto;
    box-shadow: -8px 0 24px rgb(0 0 0 / 0.04);
  }
</style>
