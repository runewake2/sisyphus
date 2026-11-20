// Proposals are groups that the dashboard finds in the tracker. The user keeps the useful ones as
// saved groups; a kept group is a fixed list of issues, and does not follow its rule later.

export const KINDS = [
  ['work-tree', 'Work trees', 'Issues joined by parent or depends-on links.'],
  ['linked', 'Linked clusters', 'Issues joined by any link, also mentions and deferrals, where that adds to a work tree.'],
  ['tag', 'Cross-cutting tags', 'A tag that issues in more than one component share.'],
  ['session', 'Filing sessions', 'Issues whose metadata names the same session-id.'],
];

const MIN = 3;

function components(names, edges) {
  const parent = new Map(names.map((n) => [n, n]));
  const find = (n) => {
    while (parent.get(n) !== n) {
      parent.set(n, parent.get(parent.get(n)));
      n = parent.get(n);
    }
    return n;
  };
  for (const e of edges) {
    if (parent.has(e.from) && parent.has(e.to)) parent.set(find(e.from), find(e.to));
  }
  const out = new Map();
  for (const n of names) {
    const r = find(n);
    if (!out.has(r)) out.set(r, []);
    out.get(r).push(n);
  }
  return [...out.values()].filter((c) => c.length >= MIN);
}

// head picks the issue that names a cluster: one with no incoming link of the given kinds, with the
// most links.
function head(tracker, members, kinds) {
  const set = new Set(members);
  const incoming = new Set();
  const degree = new Map();
  for (const e of tracker.edges) {
    if (!kinds.includes(e.kind) || !set.has(e.from) || !set.has(e.to)) continue;
    incoming.add(e.to);
    degree.set(e.from, (degree.get(e.from) ?? 0) + 1);
    degree.set(e.to, (degree.get(e.to) ?? 0) + 1);
  }
  const best = (list) => list.sort((a, b) => (degree.get(b) ?? 0) - (degree.get(a) ?? 0) || a.localeCompare(b))[0];
  return tracker.byName.get(best(members.filter((m) => !incoming.has(m))) ?? best([...members]));
}

const key = (members) => [...members].sort().join('\n');

export function proposals(tracker) {
  const names = tracker.issues.map((i) => i.name);
  const out = [];

  const structural = tracker.edges.filter((e) => e.kind === 'parent' || e.kind === 'depends-on');
  const trees = components(names, structural);
  const treeKeys = new Set(trees.map(key));
  for (const members of trees) {
    const h = head(tracker, members, ['parent', 'depends-on']);
    out.push({ kind: 'work-tree', name: h.title, about: `Below and around ${h.name}`, members });
  }

  for (const members of components(names, tracker.edges)) {
    if (treeKeys.has(key(members))) continue;
    const h = head(tracker, members, ['parent', 'depends-on', 'deferred-from', 'mention']);
    out.push({ kind: 'linked', name: `Related to ${h.title}`, about: `Linked to ${h.name}`, members });
  }

  const byTag = new Map();
  for (const i of tracker.issues) {
    for (const t of i.otherTags) {
      if (t === i.component) continue;
      if (!byTag.has(t)) byTag.set(t, []);
      byTag.get(t).push(i);
    }
  }
  for (const [tag, list] of byTag) {
    const places = new Set(list.map((i) => `${i.project}/${i.component ?? ''}`));
    if (list.length < MIN || places.size < 2) continue;
    out.push({ kind: 'tag', name: `#${tag}`, about: `Tagged ${tag} in ${places.size} components`, members: list.map((i) => i.name) });
  }

  const bySession = new Map();
  for (const i of tracker.issues) {
    const id = i.metadata?.['session-id'];
    if (!id) continue;
    if (!bySession.has(id)) bySession.set(id, []);
    bySession.get(id).push(i);
  }
  for (const [id, list] of bySession) {
    if (list.length < MIN) continue;
    const dates = list.map((i) => i.created).filter(Boolean).sort();
    const where = [...new Set(list.map((i) => (i.component ? `${i.project}/${i.component}` : i.project)))];
    const span = dates.length ? (dates[0] === dates.at(-1) ? dates[0] : `${dates[0]} to ${dates.at(-1)}`) : '';
    out.push({
      kind: 'session',
      name: `Session ${id.slice(0, 8)}`,
      about: `${span}${span ? ' · ' : ''}${where.slice(0, 3).join(', ')}${where.length > 3 ? ` and ${where.length - 3} more` : ''}`,
      members: list.map((i) => i.name),
    });
  }

  for (const p of out) {
    p.members = [...p.members].sort();
    p.key = `${p.kind}:${key(p.members)}`;
  }
  return out.sort((a, b) => b.members.length - a.members.length);
}

export function sameMembers(a, b) {
  return key(a) === key(b);
}
