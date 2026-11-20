// The labels and rules of the activity feed. Events come from the git history of the tracker, newest
// first (tracker/history.go).

export function describe(e) {
  switch (e.kind) {
    case 'created':
      return e.to === 'open' ? 'Filed' : `Filed as ${e.to}`;
    case 'state':
      if (e.to === 'in-progress') return e.from === 'closed' ? 'Reopened and started' : 'Started';
      if (e.to === 'closed') return 'Closed';
      if (e.to === 'open') return e.from === 'closed' ? 'Reopened' : 'Returned to open';
      return `${e.from} → ${e.to}`;
    case 'edited':
      return 'Edited';
    case 'moved':
      return 'Moved to another directory';
    case 'deleted':
      return 'Deleted';
    default:
      return e.kind;
  }
}

// A kind of change, for the Activity view. An issue is listed once, under the first kind that one
// of its events since the cutoff has, so an issue filed and closed in the range counts as closed.
export const CHANGE_KINDS = [
  ['closed', 'Closed', (e) => e.to === 'closed'],
  ['started', 'Started', (e) => e.to === 'in-progress'],
  ['reopened', 'Back to open', (e) => e.kind === 'state' && e.to === 'open'],
  ['new', 'New', (e) => e.kind === 'created'],
  ['edited', 'Edited', () => true],
];

export function changeKind(events) {
  for (const [key, , test] of CHANGE_KINDS) if (events.some(test)) return key;
  return 'edited';
}

// The seen time is stored in this browser only. With no stored time, a first visit shows a week.
const SEEN_KEY = 'sisyphus-dash.seen-at';

export function storedSeenAt() {
  return localStorage.getItem(SEEN_KEY) ?? new Date(Date.now() - 7 * 86400000).toISOString();
}

export function storeSeenAt(iso) {
  localStorage.setItem(SEEN_KEY, iso);
}

export const RANGES = [
  ['seen', 'Since I last looked'],
  ['1d', 'Last 24 hours'],
  ['7d', 'Last 7 days'],
  ['30d', 'Last 30 days'],
];

export function cutoff(range, seenAt) {
  const days = { '1d': 1, '7d': 7, '30d': 30 }[range];
  return days ? new Date(Date.now() - days * 86400000).toISOString() : seenAt;
}

export function ago(iso) {
  const s = (Date.now() - Date.parse(iso)) / 1000;
  if (s < 90) return 'just now';
  if (s < 3600) return `${Math.round(s / 60)} min ago`;
  if (s < 86400) return `${Math.round(s / 3600)} h ago`;
  if (s < 86400 * 14) return `${Math.round(s / 86400)} d ago`;
  return new Date(iso).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
}

// compact folds a run of edits in one day into one entry with a count, because land-issues makes a
// commit for each small change.
export function compact(entries) {
  const out = [];
  for (const x of entries) {
    const prev = out.at(-1);
    if (x.event?.kind === 'edited' && prev?.event?.kind === 'edited' && prev.time.slice(0, 10) === x.time.slice(0, 10)) {
      prev.count++;
      prev.commits.push(x.event.commit);
      continue;
    }
    out.push({ ...x, count: 1, commits: x.event ? [x.event.commit] : [] });
  }
  return out;
}
