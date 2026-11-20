import { test } from 'node:test';
import assert from 'node:assert/strict';
import { changeKind, compact, describe } from './activity.js';

test('an issue filed and closed in the range counts as closed', () => {
  assert.equal(changeKind([{ kind: 'state', from: 'in-progress', to: 'closed' }, { kind: 'created', to: 'in-progress' }]), 'closed');
  assert.equal(changeKind([{ kind: 'created', to: 'in-progress' }]), 'started');
  assert.equal(changeKind([{ kind: 'edited', from: 'open' }, { kind: 'created', to: 'open' }]), 'new');
  assert.equal(changeKind([{ kind: 'edited', from: 'open' }]), 'edited');
});

test('edits on one day fold into one entry', () => {
  const ev = (time, kind = 'edited') => ({ time, event: { kind, commit: time } });
  const out = compact([ev('2026-11-19T10:00:00Z'), ev('2026-11-19T09:00:00Z'), ev('2026-11-18T09:00:00Z'), ev('2026-11-18T08:00:00Z', 'state')]);
  assert.deepEqual(out.map((x) => x.count), [2, 1, 1]);
});

test('state changes have plain names', () => {
  assert.equal(describe({ kind: 'state', from: 'in-progress', to: 'open' }), 'Returned to open');
  assert.equal(describe({ kind: 'state', from: 'closed', to: 'open' }), 'Reopened');
  assert.equal(describe({ kind: 'created', to: 'in-progress' }), 'Filed as in-progress');
});
