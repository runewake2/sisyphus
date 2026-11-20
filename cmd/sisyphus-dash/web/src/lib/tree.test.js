import { test } from 'node:test';
import assert from 'node:assert/strict';
import { treeRows } from './tree.js';

const issue = (name, parent, state = 'open') => ({ name, parent, state });
const byName = (issues) => new Map(issues.map((i) => [i.name, i]));
const byNameSort = (list) => [...list].sort((a, b) => a.name.localeCompare(b.name));
const shape = (rows) =>
  rows.map((r) => `${r.guides.map((g) => (g ? '│ ' : '  ')).join('')}${r.depth ? (r.last ? '└ ' : '├ ') : ''}${r.issue.name}${r.context ? ' (context)' : ''}${r.folded ? ' +' : ''}`);

test('a tree of three levels has a line for each level that continues', () => {
  const all = [issue('epic'), issue('a', 'epic'), issue('a1', 'a'), issue('a2', 'a'), issue('b', 'epic'), issue('solo')];

  const rows = treeRows(all, byName(all), byNameSort);

  assert.deepEqual(shape(rows), ['epic', '├ a', '│ ├ a1', '│ └ a2', '└ b', 'solo']);
  assert.equal(rows[0].children, 2);
});

test('a hidden ancestor of a listed sub-issue comes in as a context row', () => {
  const all = [issue('epic', undefined, 'closed'), issue('mid', 'epic', 'closed'), issue('leaf', 'mid'), issue('other')];

  const rows = treeRows([all[2], all[3]], byName(all), byNameSort);

  assert.deepEqual(shape(rows), ['epic (context)', '└ mid (context)', '  └ leaf', 'other']);
});

test('a folded issue hides its sub-issues and still counts them', () => {
  const all = [issue('epic'), issue('a', 'epic'), issue('a1', 'a')];

  const rows = treeRows(all, byName(all), byNameSort, new Set(['a']));

  assert.deepEqual(shape(rows), ['epic', '└ a +']);
  assert.equal(rows[1].children, 1);
});

test('a parent cycle shows each issue once', () => {
  const all = [issue('x', 'y'), issue('y', 'x')];

  const rows = treeRows(all, byName(all), byNameSort);

  assert.deepEqual(rows.map((r) => r.issue.name).sort(), ['x', 'y']);
});
