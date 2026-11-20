<script>
  import { app, openIssue, navigate, closeIssue, hrefFor, setFilter, groupIndex, addToGroup, removeFromGroup, createGroup } from '../lib/state.svelte.js';
  import { StateBadge, PriorityBadge } from '../components/Badges.svelte';
  import { daysBetween, today } from '../lib/model.js';
  import { describe, compact, ago } from '../lib/activity.js';
  import { shellTokens, highlightShell } from '../lib/shell.js';

  let { name, panel = false } = $props();

  let detail = $state(null);
  let error = $state('');

  $effect(() => {
    const target = name;
    // Reading the tracker makes the detail reload when the files change.
    app.tracker?.version;
    let cancelled = false;
    error = '';
    fetch(`/api/issue/${target}`)
      .then(async (r) => {
        if (!r.ok) throw new Error(r.status === 404 ? `No issue named “${target}”.` : await r.text());
        return r.json();
      })
      .then((d) => !cancelled && (detail = d))
      .catch((e) => !cancelled && ((error = e.message), (detail = null)));
    return () => (cancelled = true);
  });

  const issue = $derived(detail && app.tracker?.byName.get(detail.name));
  const get = (n) => app.tracker?.byName.get(n);

  const relations = $derived(
    issue
      ? [
          ['Parent', issue.parent ? [issue.parent] : []],
          ['Sub-issues', issue.children],
          ['Depends on', issue.dependsOn],
          ['Blocks', issue.dependents],
          ['Deferred from', issue.deferredFrom && get(issue.deferredFrom) ? [issue.deferredFrom] : []],
          ['Deferred', issue.deferred],
          ['Mentions', issue.mentions.filter((m) => !issue.children.includes(m) && m !== issue.parent && !issue.dependsOn.includes(m))],
          ['Mentioned by', issue.mentionedBy],
        ].filter(([, list]) => list.length)
      : [],
  );

  const checks = $derived(detail?.criteria?.filter((c) => (c.command || c.script) && c.status !== 'cancelled') ?? []);
  const cancelled = $derived(detail?.criteria?.filter((c) => (c.command || c.script) && c.status === 'cancelled').length ?? 0);
  const failing = $derived(checks.filter((c) => !c.done && c.failingSince).length);
  const neverRun = $derived(checks.filter((c) => !c.done && !c.failingSince && !c.lastRun).length);

  // The state of a check from its last run, as sisyphus run-checks records it on the criterion.
  function checkState(c) {
    if (c.done) return { mark: '✓', kind: 'pass', title: c.passingSince ? `Passing since ${c.passingSince}` : 'Done' };
    if (c.failingSince) return { mark: '✗', kind: 'fail', title: `Failing since ${c.failingSince}` };
    if (c.status === 'in-progress') return { mark: '◐', kind: 'progress', title: 'In progress, and the check has not passed' };
    if (!c.lastRun) return { mark: '○', kind: 'never', title: 'The check has not run' };
    return { mark: '○', kind: 'never', title: 'Not passed' };
  }
  function history(c) {
    const parts = [];
    if (c.done && c.passingSince) parts.push(`passing since ${c.passingSince}`);
    if (!c.done && c.failingSince) parts.push(`failing since ${c.failingSince}`);
    parts.push(c.lastRun ? `last run ${c.lastRun}` : 'never run');
    return parts.join(' · ');
  }
  const scriptOf = (name) => detail?.scripts?.find((s) => s.name === name);

  // The script is the heading with its name in the Checks section; the hash of the URL holds the route.
  function showScript(name) {
    const heading = article?.querySelector(`#s-checks [id="${CSS.escape(name)}"]`);
    heading?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    heading?.classList.add('flash');
    setTimeout(() => heading?.classList.remove('flash'), 1200);
  }
  // A criterion is one line of Markdown; its code spans show as code, and the rest as text.
  const inline = (text) => text.split(/(`+)(.+?)\1/).reduce((parts, piece, i, all) => {
    if (i % 3 === 0) parts.push({ text: piece });
    else if (i % 3 === 2) parts.push({ code: piece });
    return parts;
  }, []);
  const manual = $derived(detail?.criteria?.filter((c) => !c.command && !c.script && c.status !== 'cancelled').length ?? 0);

  let article = $state();
  // {@html} makes new nodes for each new section HTML, so each render needs the pass again.
  $effect(() => {
    if (detail && article) highlightShell(article, '.check-line code, #s-checks code.language-sh, #s-checks code.language-bash');
  });

  const age = $derived(issue?.created ? daysBetween(issue.created, issue.closed || today()) : null);

  function onclick(e) {
    const script = e.target.closest('[data-script]');
    if (script) {
      showScript(script.dataset.script);
      return;
    }
    const a = e.target.closest('a[href^="#/issue/"]');
    if (!a || !panel || e.metaKey || e.ctrlKey) return;
    e.preventDefault();
    openIssue(decodeURIComponent(a.getAttribute('href').slice('#/issue/'.length)));
  }

  function go(n) {
    if (panel) openIssue(n);
    else navigate('issue', n);
  }

  const inGroups = $derived(detail ? (groupIndex().get(detail.name) ?? []) : []);
  const otherGroups = $derived(app.groups.filter((g) => !inGroups.includes(g)));
  let groupError = $state('');

  async function onpick(e) {
    const v = e.target.value;
    e.target.value = '';
    groupError = '';
    try {
      if (v === '+new') {
        const name = prompt('Name of the new group');
        if (name?.trim()) await createGroup(name.trim(), [detail.name]);
      } else if (v) {
        await addToGroup(app.groups.find((g) => g.id === v), detail.name);
      }
    } catch (err) {
      groupError = err.message;
    }
  }

  // A note has only a date, so it sorts at the middle of its day among the commits of that day.
  const feed = $derived(
    detail
      ? compact(
          [
            ...(detail.events ?? []).map((e) => ({ time: e.time, event: e })),
            ...(detail.notes ?? []).map((n) => ({ time: `${n.date}T12:00:00Z`, note: n })),
          ].sort((a, b) => b.time.localeCompare(a.time)),
        )
      : [],
  );
  let allActivity = $state(false);
  const FEED_SHOWN = 8;

  async function copy(text) {
    await navigator.clipboard?.writeText(text);
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<article class:panel {onclick} bind:this={article}>
  {#if error}
    <p class="muted">{error}</p>
  {:else if !detail || !issue}
    <p class="muted">Loading…</p>
  {:else}
    <header>
      <div class="toolbar">
        <button class="name mono" title="Copy the issue name" onclick={() => copy(detail.name)}>{detail.name}</button>
        <span class="spacer"></span>
        {#if panel}
          <a href={hrefFor('issue', detail.name)} title="Open as a page">⤢</a>
          <button class="x" onclick={closeIssue} aria-label="Close">✕</button>
        {/if}
      </div>
      <h1>{detail.title}</h1>
      <div class="chips">
        {@render StateBadge(issue)}
        {@render PriorityBadge(issue.priority)}
        <span class="chip">{issue.effort}</span>
        {#if issue.available}<span class="chip ready" title="Not closed, and nothing that it waits on is open">ready</span>{/if}
        {#if issue.blocked}<span class="chip blocked" title="A depends-on issue is not closed">blocked</span>{/if}
        {#each issue.tags.filter((t) => !t.startsWith('project/')) as tag}
          <button class="chip tag" onclick={() => setFilter('tag', [tag])}>{tag}</button>
        {/each}
      </div>
      {#if issue.tasks}
        <div class="progress" title="{issue.tasksDone} of {issue.tasks} checklist items done">
          <div class="track"><div class="fill" style:width="{(100 * issue.tasksDone) / issue.tasks}%"></div></div>
          <span>{issue.tasksDone}/{issue.tasks}</span>
        </div>
      {/if}
    </header>

    <div class="groups-row">
      <span class="label">Groups</span>
      {#each inGroups as g (g.id)}
        <span class="gchip">
          <button class="link" onclick={() => { setFilter('group', [g.id]); navigate('backlog'); }}>{g.name}</button>
          <button class="gx" title="Remove from {g.name}" onclick={() => removeFromGroup(g, detail.name).catch((e) => (groupError = e.message))}>✕</button>
        </span>
      {/each}
      <select onchange={onpick} aria-label="Add to a group">
        <option value="">+ Add to group</option>
        {#each otherGroups as g (g.id)}<option value={g.id}>{g.name}</option>{/each}
        <option value="+new">New group…</option>
      </select>
      {#if groupError}<span class="muted">⚠ {groupError}</span>{/if}
    </div>

    <dl class="meta">
      <dt>Project</dt>
      <dd>{issue.project}{#if issue.component}<span class="muted"> / {issue.component}</span>{/if}</dd>
      {#if issue.created}<dt>Created</dt><dd>{issue.created}{#if age !== null && !issue.closed}<span class="muted"> · {age}d old</span>{/if}</dd>{/if}
      {#if issue.closed}<dt>Closed</dt><dd>{issue.closed}<span class="muted"> · {issue.resolution} after {age}d</span></dd>{/if}
      {#if issue.creator}<dt>Creator</dt><dd><button class="link" onclick={() => setFilter('creator', [issue.creator])}>{issue.creator}</button></dd>{/if}
      {#if issue.started}<dt>Started</dt><dd>{new Date(issue.started).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}{#if issue.state === 'open'}<span class="muted"> · returned to open later</span>{/if}</dd>{/if}
      {#if issue.changed}<dt>Changed</dt><dd>{ago(issue.changed)}<span class="muted"> · {new Date(issue.changed).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}</span></dd>{/if}
      {#if issue.owner}<dt>Owner</dt><dd><button class="link" onclick={() => setFilter('owner', issue.owner)}>{issue.owner}</button></dd>{/if}
      {#if issue.approver}<dt>Approver</dt><dd>{issue.approver}</dd>{/if}
      {#if issue.bookmark}<dt>Bookmark</dt><dd class="mono">{issue.bookmark}</dd>{/if}
      {#if issue.workspaces?.length}<dt>Workspaces</dt><dd class="mono">{issue.workspaces.join(', ')}</dd>{/if}
      {#if issue.remote}<dt>Remote</dt><dd><a href={issue.remote} target="_blank" rel="noreferrer">{issue.remote}</a></dd>{/if}
      {#if issue.deferredFrom && !get(issue.deferredFrom)}<dt>Deferred from</dt><dd class="mono">{issue.deferredFrom}</dd>{/if}
      {#each Object.entries(issue.metadata ?? {}).filter(([k]) => k !== 'project') as [k, v]}
        <dt>{k}</dt>
        <dd class="mono">
          {#if k === 'session-id'}<button class="link mono" title="Copy the resume command" onclick={() => copy(`claude --resume ${v}`)}>{v}</button>{:else}{v}{/if}
        </dd>
      {/each}
      <dt>File</dt>
      <dd class="mono muted">{issue.path}</dd>
    </dl>

    {#if issue.problems?.length}
      <div class="problems">
        {#each issue.problems as p}<div>⚠ {p}</div>{/each}
      </div>
    {/if}
    {#if issue.missing?.length}
      <div class="problems">
        {#each issue.missing as m}<div>⚠ The link to “{m}” names no issue.</div>{/each}
      </div>
    {/if}

    {#if checks.length}
      <section class="checks" aria-label="Acceptance checks">
        <div class="checks-head">
          <h3>Checks <span class="muted">{checks.filter((c) => c.done).length}/{checks.length} passed{#if failing} · <span class="failing">{failing} failing</span>{/if}{#if neverRun} · {neverRun} never run{/if}{#if manual} · {manual} by hand{/if}{#if cancelled} · {cancelled} cancelled{/if}</span></h3>
          <button class="link mono" title="Copy the command that runs the checks. Add --dir when the code is not in the repo root." onclick={() => copy(`sisyphus run-checks ${detail.name}`)}>sisyphus run-checks {detail.name}</button>
        </div>
        <ul>
          {#each checks as c (c.line)}
            {@const st = checkState(c)}
            <li class="state-{st.kind}">
              <span class="mark" title={st.title}>{st.mark}</span>
              <span class="ct">{#each inline(c.text) as part}{#if part.code !== undefined}<code class="inline">{part.code}</code>{:else}{part.text}{/if}{/each}</span>
              {#if c.script}
                {@const s = scriptOf(c.script)}
                <button class="script-link mono" title="Go to the script, line {s?.line} of the file" onclick={() => showScript(c.script)}>#{c.script}<span class="muted"> · {s?.language}, {s?.lines} {s?.lines === 1 ? 'line' : 'lines'}</span></button>
              {:else}
                <code title="Line {c.line} of the file">{#each shellTokens(c.command) as t}{#if t.kind === 'space' || t.kind === 'word'}{t.text}{:else}<span class="sh-{t.kind}">{t.text}</span>{/if}{/each}</code>
              {/if}
              <span class="history">{history(c)}</span>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    {#if relations.length}
      <section class="relations">
        {#each relations as [label, list]}
          <div class="rel">
            <h3>{label} <span class="muted">{list.length}</span></h3>
            <ul>
              {#each list as n}
                {@const r = get(n)}
                <li>
                  {#if r}
                    <button class="link rel-item" onclick={() => go(n)} title={n}>
                      <span class="dot" style:background="var(--c-state-{r.state})"></span>
                      <span class="t" class:closed={r.state === 'closed'}>{r.title}</span>
                    </button>
                  {:else}
                    <span class="muted mono">{n} (missing)</span>
                  {/if}
                </li>
              {/each}
            </ul>
          </div>
        {/each}
        {#if issue.children.length || issue.dependsOn.length || issue.dependents.length || issue.parent}
          <a class="graph-link" href={hrefFor('graph', detail.name)}>View the work graph →</a>
        {/if}
      </section>
    {/if}

    {#each detail.sections as s (s.id)}
      {#if !s.empty}
        <section class="section" id={s.id}>
          {#if s.heading}<h2>{s.heading}</h2>{/if}
          <div class="prose">{@html s.html}</div>
        </section>
      {/if}
    {/each}
    {#if feed.length}
      <section class="section activity" id="s-activity">
        <h2>Activity <span class="muted">{feed.length}</span></h2>
        <ol class="feed">
          {#each allActivity ? feed : feed.slice(0, FEED_SHOWN) as x, k (k)}
            <li class:new={x.time > app.seenAt} class:note={x.note}>
              <span class="mark" class:state={x.event?.kind === 'state' || x.event?.kind === 'created'} style:background={x.event?.to ? `var(--c-state-${x.event.to})` : null}></span>
              <div class="fx">
                {#if x.note}
                  <div class="fh"><b>Note</b>{#if x.note.author}<span class="muted"> · {x.note.author}</span>{/if}<span class="muted when">{x.note.date}</span></div>
                  <div class="prose">{@html x.note.html}</div>
                {:else}
                  <div class="fh" title="{x.commits.join(', ')} · {x.event.subject}">
                    <b>{describe(x.event)}</b>{#if x.count > 1}<span class="muted"> ×{x.count}</span>{/if}
                    {#if x.event.kind === 'state'}<span class="muted"> · {x.event.from} → {x.event.to}</span>{/if}
                    <span class="muted when" title={new Date(x.time).toLocaleString()}>{ago(x.time)}</span>
                  </div>
                {/if}
              </div>
            </li>
          {/each}
        </ol>
        {#if feed.length > FEED_SHOWN}
          <button class="link" onclick={() => (allActivity = !allActivity)}>{allActivity ? 'Show less' : `Show all ${feed.length}`}</button>
        {/if}
      </section>
    {/if}
    {#if detail.sections.some((s) => s.empty && s.id !== 's-checks')}
      <p class="muted unfilled">Not filled in: {detail.sections.filter((s) => s.empty && s.id !== 's-checks').map((s) => s.heading).join(', ')}</p>
    {/if}
  {/if}
</article>

<style>
  article { max-width: 860px; margin: 0 auto; padding: 24px 32px 64px; }
  article.panel { padding: 16px 22px 48px; max-width: none; }
  .toolbar { display: flex; align-items: center; gap: 8px; }
  .toolbar .spacer { flex: 1; }
  .name { border: 0; background: none; padding: 0; color: var(--text-muted); font-size: 12px; text-align: left; }
  .name:hover { color: var(--text-primary); }
  .x { border: 0; background: none; font-size: 15px; color: var(--text-muted); }
  h1 { font-size: 22px; line-height: 1.3; margin: 6px 0 10px; font-weight: 650; }
  .chips { display: flex; flex-wrap: wrap; gap: 6px 12px; align-items: center; }
  .chip {
    font-size: 12px;
    padding: 1px 8px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text-secondary);
  }
  .chip.tag { cursor: pointer; }
  .chip.ready { border-color: var(--status-good); color: var(--text-primary); }
  .chip.blocked { border-color: var(--status-critical); color: var(--text-primary); }
  .progress { display: flex; align-items: center; gap: 8px; margin-top: 12px; font-size: 12px; color: var(--text-secondary); font-variant-numeric: tabular-nums; }
  .track { flex: 1; max-width: 240px; height: 6px; background: var(--surface-2); border-radius: 3px; overflow: hidden; }
  .fill { height: 100%; background: var(--status-good); border-radius: 3px; }
  .groups-row { display: flex; flex-wrap: wrap; align-items: center; gap: 6px; margin-top: 14px; font-size: 13px; }
  .groups-row .label { color: var(--text-muted); margin-right: 4px; }
  .groups-row select { font-size: 12px; padding: 1px 6px; }
  .gchip { display: inline-flex; align-items: center; gap: 2px; border: 1px solid var(--border); border-radius: 999px; padding: 0 4px 0 9px; background: var(--surface-1); }
  .gx { border: 0; background: none; padding: 0 3px; color: var(--text-muted); font-size: 10px; }
  .gx:hover { color: var(--text-primary); }
  .meta {
    display: grid;
    grid-template-columns: max-content 1fr;
    gap: 3px 16px;
    margin: 18px 0;
    padding: 12px 14px;
    background: var(--surface-1);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    font-size: 13px;
  }
  .meta dt { color: var(--text-muted); }
  .meta dd { margin: 0; overflow-wrap: anywhere; }
  .link { border: 0; background: none; padding: 0; color: var(--accent); cursor: pointer; text-align: left; }
  .link:hover { text-decoration: underline; }
  .problems { margin: 0 0 12px; padding: 8px 12px; border-left: 3px solid var(--status-warning); background: var(--surface-1); font-size: 13px; }
  .checks { margin: 0 0 18px; padding: 10px 14px; border: 1px solid var(--border); border-radius: var(--radius); background: var(--surface-1); font-size: 13px; }
  .checks-head { display: flex; flex-wrap: wrap; align-items: baseline; justify-content: space-between; gap: 4px 12px; margin-bottom: 6px; }
  .checks h3 { font-size: 12px; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-secondary); margin: 0; font-weight: 600; }
  .checks h3 .muted { text-transform: none; letter-spacing: 0; font-weight: 400; }
  .checks-head .link { font-size: 12px; }
  .checks ul { list-style: none; margin: 0; padding: 0; }
  .checks li { display: grid; grid-template-columns: 1.2em 1fr; gap: 0 6px; padding: 3px 0; }
  .checks li code.inline { grid-column: auto; font-size: 0.9em; color: inherit; }
  .checks li > code { grid-column: 2; font-size: 12px; color: var(--text-secondary); overflow-wrap: anywhere; }
  .checks .mark { color: var(--text-muted); }
  .checks li.state-pass .mark { color: var(--status-good); }
  .checks li.state-fail .mark, .checks .failing { color: var(--status-critical); }
  .checks li.state-progress .mark { color: var(--c-state-in-progress); }
  .checks .history { grid-column: 2; font-size: 11px; color: var(--text-muted); }
  .script-link { grid-column: 2; justify-self: start; border: 0; background: none; padding: 0; font-size: 12px; color: var(--accent); cursor: pointer; text-align: left; }
  .script-link:hover { text-decoration: underline; }
  .relations {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
    gap: 10px 20px;
    margin: 0 0 18px;
  }
  .rel h3 { font-size: 12px; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-secondary); margin: 0 0 4px; font-weight: 600; }
  .rel ul { list-style: none; margin: 0; padding: 0; }
  .rel li { margin: 2px 0; }
  .rel-item { display: flex; gap: 6px; align-items: baseline; color: var(--text-primary); }
  .rel-item .dot { transform: translateY(-1px); }
  .rel-item .t.closed { color: var(--text-muted); }
  .graph-link { grid-column: 1 / -1; font-size: 13px; }
  .section { margin-top: 22px; }
  .section h2 {
    font-size: 13px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--text-secondary);
    margin: 0 0 8px;
    padding-bottom: 4px;
    border-bottom: 1px solid var(--border);
    font-weight: 600;
  }
  .feed { list-style: none; margin: 0 0 6px; padding: 0 0 0 14px; border-left: 2px solid var(--border); }
  .feed li { position: relative; padding: 3px 0 7px 10px; font-size: 13px; }
  .feed .mark { position: absolute; left: -20px; top: 8px; width: 9px; height: 9px; border-radius: 50%; background: var(--border-strong); border: 2px solid var(--surface-0); }
  .feed li.note .mark { background: var(--text-secondary); border-radius: 2px; }
  .feed li.new .fh b::after { content: 'new'; margin-left: 6px; font-size: 10px; font-weight: 600; color: var(--accent); text-transform: uppercase; letter-spacing: 0.04em; }
  .fh { display: flex; gap: 2px; align-items: baseline; flex-wrap: wrap; }
  .fh .when { margin-left: auto; font-size: 12px; padding-left: 10px; }
  .feed .prose { margin-top: 2px; font-size: 13px; }
  .unfilled { margin-top: 24px; font-size: 12px; }
</style>
