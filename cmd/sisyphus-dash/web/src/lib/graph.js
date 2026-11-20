// workGraph selects the issues that sisyphus graph draws: the focus, everything below it, and the
// path above it. With full, it adds every issue that a chain of parent or depends-on links reaches,
// and marks those as indirect. Only parent and depends-on links count; mentions and deferrals do
// not order the work.
export function workGraph(tracker, focus, { full = false, states = null } = {}) {
  const structural = tracker.edges.filter((e) => e.kind === 'parent' || e.kind === 'depends-on');
  const out = new Map();
  const inc = new Map();
  for (const e of structural) {
    if (!out.has(e.from)) out.set(e.from, []);
    if (!inc.has(e.to)) inc.set(e.to, []);
    out.get(e.from).push(e.to);
    inc.get(e.to).push(e.from);
  }
  const reach = (start, next) => {
    const seen = new Set([start]);
    const stack = [start];
    while (stack.length) {
      for (const n of next.get(stack.pop()) ?? []) {
        if (!seen.has(n)) {
          seen.add(n);
          stack.push(n);
        }
      }
    }
    return seen;
  };
  const direct = new Set([...reach(focus, out), ...reach(focus, inc)]);
  let names = direct;
  if (full) {
    const both = new Map();
    for (const [k, v] of out) both.set(k, [...(both.get(k) ?? []), ...v]);
    for (const [k, v] of inc) both.set(k, [...(both.get(k) ?? []), ...v]);
    names = reach(focus, both);
  }
  const missing = new Set();
  const issue = (n) => tracker.byName.get(n);
  for (const n of names) {
    for (const dep of issue(n)?.missing ?? []) missing.add(dep);
  }
  let nodes = [...names].map((n) => ({ name: n, issue: issue(n), focus: n === focus, indirect: !direct.has(n) }));
  let edges = structural.filter((e) => names.has(e.from) && names.has(e.to)).map((e) => ({ ...e }));
  for (const n of names) {
    const i = issue(n);
    if (!i) continue;
    for (const m of i.missing ?? []) {
      const kind = i.parent === m ? 'parent' : 'depends-on';
      edges.push({ from: m, to: n, kind });
    }
  }
  nodes.push(...[...missing].map((m) => ({ name: m, issue: null, focus: false, indirect: false })));
  let filtered = 0;
  if (states && states.length) {
    const keep = (n) => n.focus || !n.issue || states.includes(n.issue.state);
    filtered = nodes.filter((n) => !keep(n)).length;
    const kept = new Set(nodes.filter(keep).map((n) => n.name));
    edges = joinThrough(edges, kept, tracker);
    nodes = nodes.filter(keep);
  }
  return { nodes, edges, filtered, hidden: full ? 0 : countHidden(tracker, names, structural) };
}

// joinThrough keeps the links between the kept issues, and joins a chain through left-out issues
// when the chain still tells the truth, as sisyphus graph --state does: a chain of sub-issues joins,
// a chain of dependencies through issues that are not closed joins, and a mixed chain never does.
function joinThrough(edges, kept, tracker) {
  const byFrom = new Map();
  for (const e of edges) {
    if (!byFrom.has(e.from)) byFrom.set(e.from, []);
    byFrom.get(e.from).push(e);
  }
  const result = [];
  const seen = new Set();
  for (const e of edges) {
    if (!kept.has(e.from)) continue;
    const stack = [{ at: e.to, kind: e.kind, through: [] }];
    while (stack.length) {
      const { at, kind, through } = stack.pop();
      if (kept.has(at)) {
        const key = `${e.from}>${at}>${kind}`;
        if (!seen.has(key)) {
          seen.add(key);
          result.push({ from: e.from, to: at, kind, through });
        }
        continue;
      }
      if (kind === 'depends-on' && tracker.byName.get(at)?.state === 'closed') continue;
      for (const next of byFrom.get(at) ?? []) {
        if (next.kind !== kind || through.includes(at)) continue;
        stack.push({ at: next.to, kind, through: [...through, at] });
      }
    }
  }
  return result;
}

function countHidden(tracker, names, structural) {
  const hidden = new Set();
  for (const e of structural) {
    if (names.has(e.from) && !names.has(e.to)) hidden.add(e.to);
    if (names.has(e.to) && !names.has(e.from)) hidden.add(e.from);
  }
  return hidden.size;
}

// roots returns the issues with structural links and no parent or dependency of their own: the
// natural starting points for the graph view.
export function roots(tracker, issues) {
  const keep = new Set(issues.map((i) => i.name));
  const hasIn = new Set();
  const hasLink = new Set();
  for (const e of tracker.edges) {
    if (e.kind !== 'parent' && e.kind !== 'depends-on') continue;
    hasLink.add(e.from);
    hasLink.add(e.to);
    hasIn.add(e.to);
  }
  return issues.filter((i) => keep.has(i.name) && hasLink.has(i.name) && !hasIn.has(i.name));
}
