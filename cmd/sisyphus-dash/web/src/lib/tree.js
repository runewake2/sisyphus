// treeRows returns the rows of a table that nests each sub-issue below its parent, as a `tree`
// listing draws it. list holds the issues that pass the filters; byName finds any issue of the
// tracker. An ancestor of a listed issue that is not in list comes in as a context row, so that a
// sub-issue never loses its place in the tree. sort orders the issues of one level. folded holds the
// names of the issues whose sub-issues are hidden.
//
// Each row has the issue, its depth, guides (one boolean for each level above its parent: true when
// the line of that level continues below the row), last (it is the last sub-issue of its parent),
// context, children (the number of its sub-issues in the tree), and folded.
export function treeRows(list, byName, sort, folded = new Set()) {
  const listed = new Set(list.map((i) => i.name));
  const nodes = new Map(list.map((i) => [i.name, i]));
  for (const issue of list) {
    for (let p = byName.get(issue.parent); p && !nodes.has(p.name); p = byName.get(p.parent)) {
      nodes.set(p.name, p);
    }
  }
  const children = new Map();
  const roots = [];
  for (const issue of nodes.values()) {
    if (issue.parent && nodes.has(issue.parent) && issue.parent !== issue.name) {
      if (!children.has(issue.parent)) children.set(issue.parent, []);
      children.get(issue.parent).push(issue);
    } else {
      roots.push(issue);
    }
  }
  const rows = [];
  const seen = new Set();
  const hide = (name) => {
    for (const kid of children.get(name) ?? []) {
      if (!seen.has(kid.name)) {
        seen.add(kid.name);
        hide(kid.name);
      }
    }
  };
  const walk = (issue, depth, guides, last) => {
    // A parent cycle in the files must not loop forever: an issue shows once.
    if (seen.has(issue.name)) return;
    seen.add(issue.name);
    const kids = sort(children.get(issue.name) ?? []);
    const isFolded = folded.has(issue.name) && kids.length > 0;
    rows.push({ issue, depth, guides, last, context: !listed.has(issue.name), children: kids.length, folded: isFolded });
    if (isFolded) {
      hide(issue.name);
      return;
    }
    const below = depth ? [...guides, !last] : guides;
    kids.forEach((kid, i) => walk(kid, depth + 1, below, i === kids.length - 1));
  };
  for (const root of sort(roots)) walk(root, 0, [], true);
  // An issue in a parent cycle has no root above it; show it at the top level.
  for (const issue of sort([...nodes.values()].filter((i) => !seen.has(i.name)))) walk(issue, 0, [], true);
  return rows;
}
