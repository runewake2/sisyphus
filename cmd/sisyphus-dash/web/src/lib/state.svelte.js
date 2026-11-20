import { storedSeenAt, storeSeenAt } from './activity.js';

// The app state lives in the URL hash, "#/<view>/<name>?<filters>", so that every view and filter
// can be bookmarked and shared.

export const VIEWS = ['backlog', 'cloud', 'graph', 'groups', 'activity', 'stats', 'issue'];

export const FILTER_KEYS = ['project', 'component', 'state', 'priority', 'effort', 'type', 'tag', 'group', 'creator', 'owner', 'ready', 'q'];

const MULTI = new Set(['project', 'component', 'state', 'priority', 'effort', 'type', 'tag', 'group', 'creator']);

// Like sisyphus list, the default view leaves out closed issues.
const DEFAULT_STATE = ['open', 'in-progress'];

function parseHash(hash) {
  const raw = hash.replace(/^#\/?/, '');
  const [path, query = ''] = raw.split('?');
  const [view, ...rest] = path.split('/');
  const params = new URLSearchParams(query);
  const filters = {};
  for (const key of FILTER_KEYS) {
    if (MULTI.has(key)) {
      const v = params.get(key);
      filters[key] = v === null ? (key === 'state' ? DEFAULT_STATE : []) : v.split(',').filter(Boolean);
    } else {
      filters[key] = params.get(key) ?? '';
    }
  }
  const opts = {};
  for (const [k, v] of params) if (!FILTER_KEYS.includes(k)) opts[k] = v;
  return {
    view: VIEWS.includes(view) ? view : 'backlog',
    name: decodeURIComponent(rest.join('/')),
    filters,
    opts,
  };
}

function buildHash(route) {
  const params = new URLSearchParams();
  for (const key of FILTER_KEYS) {
    const v = route.filters[key];
    if (MULTI.has(key)) {
      const isDefault = key === 'state' && v.length === DEFAULT_STATE.length && DEFAULT_STATE.every((s) => v.includes(s));
      // An empty state list means every state, so only state keeps an empty value.
      if (!isDefault && (v.length || key === 'state')) params.set(key, v.join(','));
    } else if (v) {
      params.set(key, v);
    }
  }
  for (const [k, v] of Object.entries(route.opts)) if (v !== '' && v != null) params.set(k, v);
  const q = params.toString().replaceAll('%2C', ',').replaceAll('%2F', '/');
  return `#/${route.view}${route.name ? '/' + route.name : ''}${q ? '?' + q : ''}`;
}

class App {
  tracker = $state.raw(null);
  seenAt = $state(storedSeenAt());
  groups = $state.raw([]);
  error = $state('');
  route = $state.raw(parseHash(location.hash));
}

export const app = new App();

// markSeen moves the seen time, so that the changes before it no longer count as new.
export function markSeen(iso = new Date().toISOString()) {
  storeSeenAt(iso);
  app.seenAt = iso;
}

window.addEventListener('hashchange', () => {
  app.route = parseHash(location.hash);
});

function commit(route, push) {
  const hash = buildHash(route);
  if (hash === location.hash) return;
  if (push) {
    location.hash = hash;
  } else {
    history.replaceState(null, '', hash);
    app.route = parseHash(hash);
  }
}

export function navigate(view, name = '', opts = {}) {
  commit({ ...app.route, view, name, opts: view === app.route.view ? { ...app.route.opts, ...opts } : opts }, true);
}

export function setFilter(key, value) {
  commit({ ...app.route, filters: { ...app.route.filters, [key]: value } }, false);
}

export function resetFilters() {
  const filters = {};
  for (const key of FILTER_KEYS) filters[key] = MULTI.has(key) ? (key === 'state' ? DEFAULT_STATE : []) : '';
  commit({ ...app.route, filters }, false);
}

export function setOpt(key, value) {
  commit({ ...app.route, opts: { ...app.route.opts, [key]: value } }, false);
}

// openIssue shows an issue in the side panel of the current view.
export function openIssue(name) {
  commit({ ...app.route, opts: { ...app.route.opts, open: name } }, true);
}

export function closeIssue() {
  const opts = { ...app.route.opts };
  delete opts.open;
  commit({ ...app.route, opts }, false);
}

export function hrefFor(view, name = '') {
  return buildHash({ ...app.route, view, name, opts: {} });
}

let version = '';

export async function load() {
  try {
    const res = await fetch('/api/tracker');
    if (!res.ok) throw new Error(`${res.status} ${await res.text()}`);
    const data = await res.json();
    version = data.version;
    app.tracker = index(data);
    app.error = '';
  } catch (err) {
    app.error = String(err);
  }
}

// poll reloads the tracker when the issue files change on disk.
export function poll(ms = 4000) {
  const id = setInterval(async () => {
    if (document.hidden) return;
    try {
      const res = await fetch('/api/version');
      const data = await res.json();
      if (data.version !== version) await load();
    } catch {
      // The server is down for a moment; the next tick tries again.
    }
  }, ms);
  return () => clearInterval(id);
}

export async function loadGroups() {
  try {
    const res = await fetch('/api/groups');
    if (res.ok) app.groups = (await res.json()).groups;
  } catch (err) {
    app.error = String(err);
  }
}

async function send(method, path, body) {
  const res = await fetch(path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
  });
  if (!res.ok) throw new Error(`${res.status} ${await res.text()}`);
  await loadGroups();
  return res.status === 204 ? null : res.json();
}

export const createGroup = (name, members = [], source = 'manual') => send('POST', '/api/groups', { name, members, source });
export const updateGroup = (g) => send('PUT', `/api/groups/${g.id}`, { name: g.name, members: g.members });
export const deleteGroup = (id) => send('DELETE', `/api/groups/${id}`);

export function addToGroup(group, name) {
  return updateGroup({ ...group, members: [...new Set([...group.members, name])] });
}

export function removeFromGroup(group, name) {
  return updateGroup({ ...group, members: group.members.filter((m) => m !== name) });
}

let indexed = { groups: null, map: new Map() };

// groupIndex maps an issue name to the groups that hold it. Reading app.groups here makes every
// derived value that filters by group update when the groups change.
export function groupIndex() {
  const groups = app.groups;
  if (indexed.groups !== groups) {
    const map = new Map();
    for (const g of groups) for (const m of g.members) map.set(m, [...(map.get(m) ?? []), g]);
    indexed = { groups, map };
  }
  return indexed.map;
}

function index(data) {
  const byName = new Map();
  for (const issue of data.issues) {
    issue.type = issue.tags?.includes('bug') ? 'bug' : issue.tags?.includes('feature') ? 'feature' : 'other';
    issue.otherTags = (issue.tags ?? []).filter((t) => !t.startsWith('project/') && t !== 'bug' && t !== 'feature');
    issue.children ??= [];
    issue.dependsOn ??= [];
    issue.mentions ??= [];
    issue.dependents = [];
    issue.events = [];
    issue.deferred = [];
    issue.mentionedBy = [];
    byName.set(issue.name, issue);
  }
  for (const e of data.edges) {
    const to = byName.get(e.to);
    const from = byName.get(e.from);
    if (e.kind === 'depends-on' && from) from.dependents.push(e.to);
    if (e.kind === 'deferred-from' && from) from.deferred.push(e.to);
    if (e.kind === 'mention' && to) to.mentionedBy.push(e.from);
  }
  for (const e of data.events ?? []) byName.get(e.issue)?.events.push(e);
  return { ...data, byName };
}
