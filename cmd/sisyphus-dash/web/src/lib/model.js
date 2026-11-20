import { groupIndex } from './state.svelte.js';

export const STATES = ['open', 'in-progress', 'closed'];
export const PRIORITIES = ['critical', 'high', 'medium', 'low'];
export const EFFORTS = ['small', 'medium', 'large', 'x-large'];
export const TYPES = ['feature', 'bug', 'other'];

export const PRIORITY_RANK = Object.fromEntries(PRIORITIES.map((p, i) => [p, i]));
export const EFFORT_RANK = Object.fromEntries(EFFORTS.map((e, i) => [e, i]));
export const STATE_RANK = { 'in-progress': 0, open: 1, closed: 2 };

// The colors come from CSS custom properties, so that the light and dark themes stay in one place.
export const COLOR_BY = {
  state: { keys: STATES, var: (k) => `--c-state-${k}` },
  priority: { keys: PRIORITIES, var: (k) => `--c-priority-${k}` },
  type: { keys: TYPES, var: (k) => `--c-type-${k}` },
};

export function colorVar(mode, issue) {
  const scheme = COLOR_BY[mode] ?? COLOR_BY.state;
  return `var(${scheme.var(issue[mode] ?? 'other')})`;
}

export const EFFORT_RADIUS = { small: 5, medium: 7, large: 10, 'x-large': 13 };

// matches applies every filter together; a multi-value filter matches any of its values.
export function matches(issue, f, skip = '') {
  const has = (key, value) => skip === key || f[key].length === 0 || f[key].includes(value);
  if (!has('project', issue.project)) return false;
  if (!has('component', issue.component ?? '')) return false;
  if (!has('state', issue.state)) return false;
  if (!has('priority', issue.priority)) return false;
  if (!has('effort', issue.effort)) return false;
  if (!has('type', issue.type)) return false;
  if (skip !== 'tag' && f.tag.length && !f.tag.some((t) => issue.tags?.includes(t))) return false;
  if (skip !== 'group' && f.group.length) {
    const ids = (groupIndex().get(issue.name) ?? []).map((g) => g.id);
    if (!f.group.some((id) => ids.includes(id))) return false;
  }
  if (!has('creator', issue.creator ?? '')) return false;
  if (skip !== 'owner' && f.owner && issue.owner !== f.owner) return false;
  if (skip !== 'ready' && f.ready === 'ready' && !issue.available) return false;
  if (skip !== 'ready' && f.ready === 'blocked' && !issue.blocked) return false;
  if (f.q) {
    const words = f.q.toLowerCase().split(/\s+/).filter(Boolean);
    const hay = `${issue.name} ${issue.title} ${(issue.tags ?? []).join(' ')} ${issue.owner ?? ''}`.toLowerCase();
    if (!words.every((w) => hay.includes(w))) return false;
  }
  return true;
}

export function filterIssues(tracker, f) {
  return tracker ? tracker.issues.filter((i) => matches(i, f)) : [];
}

// facet counts the values of one field over the issues that every other filter keeps, so that
// each option shows how many issues it would add.
export function facet(tracker, f, key, valueOf) {
  const counts = new Map();
  for (const issue of tracker.issues) {
    if (!matches(issue, f, key)) continue;
    for (const v of [valueOf(issue)].flat()) {
      if (v === undefined || v === '') continue;
      counts.set(v, (counts.get(v) ?? 0) + 1);
    }
  }
  return counts;
}

export function daysBetween(a, b) {
  return Math.round((Date.parse(b) - Date.parse(a)) / 86400000);
}

export function today() {
  return new Date().toISOString().slice(0, 10);
}
