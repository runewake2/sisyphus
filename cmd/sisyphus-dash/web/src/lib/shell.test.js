import { test } from 'node:test';
import assert from 'node:assert/strict';
import { shellTokens } from './shell.js';

const kinds = (source) =>
  shellTokens(source)
    .filter((t) => t.kind !== 'space')
    .map((t) => `${t.kind}:${t.text}`);

test('a command, its flags, and a quoted pattern', () => {
  assert.deepEqual(kinds("go test -count=1 -run 'TestA|TestB' ./cmd/sisyphus/"), [
    'cmd:go', 'word:test', 'flag:-count=1', 'flag:-run', "str:'TestA|TestB'", 'word:./cmd/sisyphus/',
  ]);
});

test('each command after an operator is a command', () => {
  assert.deepEqual(kinds('test -f a.md && grep -q x b.md | wc -l; echo done'), [
    'cmd:test', 'flag:-f', 'word:a.md', 'op:&&', 'cmd:grep', 'flag:-q', 'word:x', 'word:b.md',
    'op:|', 'cmd:wc', 'flag:-l', 'op:;', 'cmd:echo', 'word:done',
  ]);
});

test('a redirection names a file, and variables and assignments stand out', () => {
  assert.deepEqual(kinds('GOFLAGS=-mod=mod go vet ./... > "$OUT" 2>&1'), [
    'var:GOFLAGS=-mod=mod', 'cmd:go', 'word:vet', 'word:./...', 'op:>', 'str:"$OUT"', 'word:2', 'op:>&', 'word:1',
  ]);
});

test('the tokens always give back the input', () => {
  for (const source of ["echo 'unclosed", 'a "b\\"c" $(date) ${X:-y} $', 'grep -q \'^## Checks$\' docs/x.md']) {
    assert.equal(shellTokens(source).map((t) => t.text).join(''), source);
  }
});

test('a script of several lines starts a command on each line, and has comments', () => {
  assert.deepEqual(kinds('set -e # stop at the first error\nwork=$(mktemp -d)\ntest -d "$work"'), [
    'cmd:set', 'flag:-e', 'comment:# stop at the first error', 'var:work=', 'var:$(', 'cmd:mktemp', 'flag:-d',
    'op:)', 'cmd:test', 'flag:-d', 'str:"$work"',
  ]);
});
