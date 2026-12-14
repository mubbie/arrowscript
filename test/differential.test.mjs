import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { parseDiagram, SyntaxError } from '../web/lib/src/index.ts';

function runGoBatch(inputs) {
  const payload = inputs.map((s) => JSON.stringify(s)).join('\n') + '\n';
  const res = spawnSync('go', ['run', './test/internal/parsejson'], {
    input: payload,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  });
  assert.equal(res.status, 0, `go parser helper failed: ${res.stderr}`);
  return res.stdout.trim().split('\n').map((line) => JSON.parse(line));
}

function generateCorpus() {
  const inputs = [
    readFileSync('grammar/examples/flow.arrow', 'utf8'),
    readFileSync('grammar/examples/sequence.arrow', 'utf8'),
    readFileSync('grammar/examples/tree.arrow', 'utf8'),
    readFileSync('test/fixtures/diagrams/basic.arrow', 'utf8'),
    '',
    'diagram: flow',
    'diagram: flow\n',
    'diagram: flow\r\n',
    'diagram: flow\r',
    '\uFEFFdiagram: flow\n',
    '\uFEFF\n# header\r\n\ndiagram: sequence\na -> b',
    'diagram: flow\n\uFEFFa -> b',
    'diagram: flow\na ->\n',
    'diagram: flow\na = "unclosed\n',
    'diagram: flow\na = "foo\\\\"',
    'diagram: flow\na = "foo\\""',
    'diagram: flow\na = "foo\\\\\\""',
    'diagram: flow\na = "foo\\"',
    'diagram: flow\na = "foo\\',
    'diagram: flow\na = "a\rb"',
    'diagram: flow\n# a\rb',
    'diagram: flow\na -> b : "héllo 🏹" [oops]',
    'diagram: flow\ncafé -> 日本語 : "🏹" [info]',
    'diagram: flow\n𝐀_1 <-> α : label   [success]',
    'diagram: flow\n"" -> "" : "" [loop]',
    'diagram: flow\n#',
    'diagram: flow\na -> b : [info]',
    'diagram: flow\na -> b : \t\n',
    'diagram: flow\nx = "<script>alert(1)</script>"\nx -> y : <b>hi</b> [danger]',
  ];

  let seed = 0x243f6a88;
  const rand = () => {
    seed ^= seed << 13;
    seed ^= seed >>> 17;
    seed ^= seed << 5;
    return (seed >>> 0) / 0x100000000;
  };
  const pick = (arr) => arr[Math.floor(rand() * arr.length)];

  const styles = ['success', 'danger', 'warning', 'info', 'loop'];
  const ids = ['start', 'node_1', 'café', 'α', '日本語', '𝐀_1', '_'];
  const quoted = ['""', '"hello"', '"a\\"b"', '"a\\\\"', '"a\\\\\\"b"', '"C:\\path"', '"héllo 🏹\\t"'];

  // 400 structured valid diagrams
  for (let i = 0; i < 400; i++) {
    const nl = pick(['\n', '\r\n']);
    let s = rand() < 0.25 ? '\uFEFF' : '';
    if (rand() < 0.35) s += '# header 🏹' + nl + nl;
    s += 'diagram: ' + pick(['flow', 'tree', 'sequence']);
    const lines = Math.floor(rand() * 10);
    for (let l = 0; l < lines; l++) {
      s += nl;
      const kind = Math.floor(rand() * 5);
      if (kind === 0) s += ' \t ';
      else if (kind === 1) s += '# ' + pick(['', 'note', '🏹 日本語']);
      else if (kind === 2) s += pick(ids) + ' = ' + pick(quoted);
      else {
        const from = rand() < 0.5 ? pick(ids) : pick(quoted);
        const to = rand() < 0.5 ? pick(ids) : pick(quoted);
        s += `${from} ${pick(['->', '<->'])} ${to}`;
        if (rand() < 0.6) {
          s += ' : ' + (rand() < 0.5 ? pick(quoted) : pick(['begin', 'retry 🏹', 'a : b', 'café   ']));
        }
        if (rand() < 0.5) s += ' [' + pick(styles) + ']';
      }
    }
    if (rand() < 0.5) s += nl;
    inputs.push(s);
  }

  // 800 chaotic/adversarial inputs
  const tokens = [
    'diagram:', 'flow', 'tree', 'sequence', ' ', '\t', '\n', '\r\n', '\r',
    '#', '=', '->', '<->', ':', '[', ']', 'success', 'danger', 'warning',
    'info', 'loop', '"', '\\"', '\\\\', '\\', 'a', '_', '0', 'foo_1',
    '\uFEFF', 'α', '日本語', '𝐀', '🏹', '\x00', '!', '""', 'a -> b', 'a = "b"',
  ];
  for (let i = 0; i < 800; i++) {
    let s = '';
    if (rand() < 0.15) s += '\uFEFF';
    if (rand() < 0.7) {
      s += pick(['diagram: flow', 'diagram: tree', 'diagram: sequence']) + pick(['\n', '\r\n', '']);
    }
    const n = Math.floor(rand() * 14);
    for (let j = 0; j < n; j++) s += pick(tokens);
    inputs.push(s);
  }

  return inputs;
}

test('Go and JavaScript parsers produce identical ASTs and identical error locations', () => {
  const inputs = generateCorpus();
  const goResults = runGoBatch(inputs);
  assert.equal(goResults.length, inputs.length);

  for (let i = 0; i < inputs.length; i++) {
    const input = inputs[i];
    const goRes = goResults[i];
    let jsOk = true;
    let jsAst = null;
    let jsLine = 0;
    let jsCol = 0;

    try {
      jsAst = parseDiagram(input);
    } catch (err) {
      assert.ok(err instanceof SyntaxError, `case ${i}: unexpected error type`);
      jsOk = false;
      jsLine = err.location.start.line;
      jsCol = err.location.start.column;
    }

    assert.equal(jsOk, goRes.ok, `case ${i} accept/reject mismatch for ${JSON.stringify(input)}`);
    if (jsOk) {
      assert.deepEqual(jsAst, goRes.ast, `case ${i} AST mismatch for ${JSON.stringify(input)}`);
    } else {
      assert.equal(jsLine, goRes.line, `case ${i} error line mismatch for ${JSON.stringify(input)}`);
      assert.equal(jsCol, goRes.col, `case ${i} error column mismatch for ${JSON.stringify(input)}`);
    }
  }
});
