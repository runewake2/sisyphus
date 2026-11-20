// Tokens of an sh command or script, for syntax highlighting. It is not a parser: a token it cannot
// classify is plain text, and the concatenated token texts always equal the input.

const OPERATORS = ['&&', '||', '>>', '>&', '<&', '|', ';', '&', '>', '<', '(', ')'];
const WORD_END = /[\s'"|;&<>()$]/;

/** @returns {{ kind: 'cmd' | 'flag' | 'str' | 'op' | 'var' | 'comment' | 'word' | 'space', text: string }[]} */
export function shellTokens(source) {
  const tokens = [];
  let i = 0;
  let commandNext = true;
  const push = (kind, text) => {
    tokens.push({ kind, text });
    i += text.length;
  };
  while (i < source.length) {
    const rest = source.slice(i);
    const space = rest.match(/^\s+/);
    if (space) {
      push('space', space[0]);
      if (space[0].includes('\n')) commandNext = true;
      continue;
    }
    const before = source[i - 1];
    if (rest[0] === '#' && (before === undefined || /\s/.test(before))) {
      push('comment', rest.match(/^#[^\n]*/)[0]);
      continue;
    }
    if (rest[0] === "'") {
      const end = rest.indexOf("'", 1);
      push('str', end < 0 ? rest : rest.slice(0, end + 1));
      commandNext = false;
      continue;
    }
    if (rest[0] === '"') {
      let end = 1;
      while (end < rest.length && rest[end] !== '"') end += rest[end] === '\\' ? 2 : 1;
      push('str', rest.slice(0, end + 1));
      commandNext = false;
      continue;
    }
    if (rest[0] === '$') {
      const variable = rest.match(/^\$(\{[^}]*\}?|\(|[A-Za-z_][A-Za-z0-9_]*|[0-9?#@*!$-])/);
      if (variable) {
        push('var', variable[0]);
        if (variable[0] === '$(') commandNext = true;
        continue;
      }
    }
    const operator = OPERATORS.find((op) => rest.startsWith(op));
    if (operator) {
      push('op', operator);
      // A redirection names a file next, not a command.
      commandNext = !['>', '>>', '<', '>&', '<&'].includes(operator);
      continue;
    }
    let end = 0;
    while (end < rest.length && !WORD_END.test(rest[end])) end++;
    const word = rest.slice(0, Math.max(end, 1));
    if (commandNext && /^[A-Za-z_][A-Za-z0-9_]*=/.test(word)) {
      push('var', word);
    } else if (commandNext) {
      push('cmd', word);
      commandNext = false;
    } else {
      push(word.startsWith('-') && word.length > 1 ? 'flag' : 'word', word);
    }
  }
  return tokens;
}

// highlightShell replaces the text of each element that selector matches below root with
// highlighted tokens. It writes text nodes only, so a command can never inject markup.
export function highlightShell(root, selector) {
  for (const el of root.querySelectorAll(selector)) {
    if (el.dataset.highlighted) continue;
    const text = el.textContent;
    el.replaceChildren(
      ...shellTokens(text).map(({ kind, text }) => {
        if (kind === 'space' || kind === 'word') return document.createTextNode(text);
        const span = document.createElement('span');
        span.className = `sh-${kind}`;
        span.textContent = text;
        return span;
      }),
    );
    el.dataset.highlighted = '1';
  }
}
