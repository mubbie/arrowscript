import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { performance } from 'node:perf_hooks';
import { parse, parseDiagram, SyntaxError } from '../web/lib/src/index.ts';

test('all example diagrams and fixtures parse into ASTs', () => {
  for (const name of ['flow', 'sequence', 'tree']) {
    const ast = parseDiagram(readFileSync(`grammar/examples/${name}.arrow`, 'utf8'));
    assert.equal(ast.type, 'diagram');
    assert.equal(ast.diagramType, name);
    assert.ok(ast.statements.length > 0);
  }
  const basic = parseDiagram(readFileSync('test/fixtures/diagrams/basic.arrow', 'utf8'));
  assert.equal(basic.diagramType, 'flow');
  assert.equal(basic.statements.length, 6);
});

test('last line is parsed with or without a line ending', () => {
  for (const end of ['', '\n', '\r\n']) {
    const ast = parse('diagram: flow\r\na -> b : "Go" [info]' + end);
    assert.equal(ast.statements.length, 1);
    assert.deepEqual(ast.statements[0], {
      type: 'edge',
      from: 'a',
      to: 'b',
      arrow: '->',
      label: 'Go',
      style: 'info',
    });
  }
  for (const line of ['a ->', 'a -> b [oops]', 'bad data', 'a = "unclosed', 'a = "a\nb"']) {
    assert.throws(() => parse('diagram: flow\na -> b\n' + line), SyntaxError);
  }
});

test('handles BOM, leading comments, unicode identifiers, escapes, tabs, and CRLF', () => {
  const bom = parseDiagram('\uFEFFdiagram: flow\na -> b');
  assert.equal(bom.diagramType, 'flow');
  assert.equal(bom.statements.length, 1);

  const leading = parseDiagram('\n# header\r\n  # second\n\ndiagram: tree\na -> b');
  assert.equal(leading.diagramType, 'tree');
  assert.equal(leading.statements.length, 3);
  assert.deepEqual(leading.statements[0], { type: 'comment', text: ' header' });

  const unicode = parseDiagram(
    'diagram: flow\ncafé = "Café"\n日本語_1 = "テスト"\nα -> β : "héllo 🏹" [info]\n𝐀_1 <-> 日本語_1 : ok [loop]'
  );
  assert.equal(unicode.statements.length, 4);
  assert.deepEqual(unicode.statements[0], { type: 'node', id: 'café', label: 'Café' });
  assert.deepEqual(unicode.statements[2], {
    type: 'edge',
    from: 'α',
    to: 'β',
    arrow: '->',
    label: 'héllo 🏹',
    style: 'info',
  });

  const escapes = parseDiagram(
    'diagram: flow\na = "foo\\\\"\nb = "a\\"b\\\\\\"c"\nc = "C:\\temp"\na -> b : "" [success]'
  );
  assert.equal(escapes.statements[0].label, 'foo\\');
  assert.equal(escapes.statements[1].label, 'a"b\\"c');
  assert.equal(escapes.statements[2].label, 'C:\\temp');
  assert.equal(escapes.statements[3].label, '');

  const tabsCrlf = parseDiagram(
    '\tdiagram:\tsequence\t\r\n\ta\t=\t"A\tB"\t\r\n\ta\t<->\tb\t:\tlabel\t[warning]\t\r\n\t# tab comment\t'
  );
  assert.equal(tabsCrlf.statements.length, 3);
  assert.equal(tabsCrlf.statements[1].label, 'label');
  assert.equal(tabsCrlf.statements[1].style, 'warning');

  const htmlPayload = parseDiagram(
    'diagram: flow\nx = "<script>alert(1)</script>"\nx -> y : <img src=x onerror=alert(1)> [danger]'
  );
  assert.equal(htmlPayload.statements[0].label, '<script>alert(1)</script>');
  assert.equal(htmlPayload.statements[1].label, '<img src=x onerror=alert(1)>');
});

test('reports accurate 1-based line and Unicode column locations on errors', () => {
  const cases = [
    ['empty input', '', 1, 1],
    ['unterminated edge before LF', 'diagram: flow\na ->\n', 2, 5],
    ['unterminated string before LF', 'diagram: flow\na = "unclosed\n', 2, 14],
    ['multiline string at LF', 'diagram: flow\na = "a\nb"\n', 2, 7],
    ['unterminated escaped quote at EOF', 'diagram: flow\na = "foo\\"', 2, 11],
    ['unterminated trailing backslash', 'diagram: flow\na = "foo\\', 2, 10],
    ['bad style after astral emoji', 'diagram: flow\na -> b : "héllo 🏹" [oops]', 2, 21],
    ['bad style after CRLF', 'diagram: flow\r\na -> b\r\na -> b [oops]', 3, 9],
    ['bare CR inside string', 'diagram: flow\na = "a\rb"', 2, 7],
    ['bare CR inside comment', 'diagram: flow\n# a\rb', 2, 4],
    ['bare CR line ending', 'diagram: flow\ra -> b', 1, 14],
    ['mid-file BOM', 'diagram: flow\n\uFEFFa -> b', 2, 1],
    ['emoji identifier rejected', 'diagram: flow\n🏹 -> b', 2, 1],
    ['digit-leading identifier rejected', 'diagram: flow\n1a -> b', 2, 1],
    ['colon with only tabs before LF', 'diagram: flow\na -> b : \t\n', 2, 11],
    ['colon directly followed by style', 'diagram: flow\na -> b : [info]\n', 2, 10],
    ['lone UTF-16 surrogate rejected', 'diagram: flow\n# \uD800bad', 2, 3],
  ];

  for (const [name, input, wantLine, wantCol] of cases) {
    assert.throws(
      () => parseDiagram(input),
      (err) => {
        assert.ok(err instanceof SyntaxError, `${name}: expected SyntaxError`);
        assert.equal(err.location.start.line, wantLine, `${name}: line mismatch`);
        assert.equal(err.location.start.column, wantCol, `${name}: column mismatch`);
        return true;
      },
      `${name}: expected error`
    );
  }

  assert.throws(() => parseDiagram(123), TypeError);
});

test('pathological inputs and linear scaling', () => {
  const hostile = [
    'diagram: flow\n' + '['.repeat(50000),
    'diagram: flow\n' + '"'.repeat(50000),
    'diagram: flow\n' + '\\'.repeat(50000),
    'diagram: flow\n' + ':'.repeat(50000),
    'diagram: flow\n' + '->'.repeat(25000),
    'diagram: flow\n' + 'a'.repeat(100000) + '!',
    'diagram: flow\na = "' + 'x'.repeat(100000) + '"',
    'diagram: flow\na -> b' + ' '.repeat(100000) + '\n',
  ];
  for (const input of hostile) {
    const t0 = performance.now();
    try {
      parseDiagram(input);
    } catch (err) {
      assert.ok(err instanceof SyntaxError);
    }
    assert.ok(performance.now() - t0 < 2000, 'pathological input exceeded time budget');
  }

  const buildChain = (n) => {
    const lines = ['diagram: flow'];
    for (let i = 0; i < n; i++) lines.push(`n${i} -> n${i + 1} : step [info]`);
    return lines.join('\n') + '\n';
  };
  const small = buildChain(2000);
  const large = buildChain(20000);

  parseDiagram(small); // warm up JIT
  const t0 = performance.now();
  for (let i = 0; i < 5; i++) parseDiagram(small);
  const smallMs = (performance.now() - t0) / 5;

  const t1 = performance.now();
  const ast = parseDiagram(large);
  const largeMs = performance.now() - t1;

  assert.equal(ast.statements.length, 20000);
  assert.ok(largeMs / Math.max(smallMs, 0.1) < 30, `superlinear scaling: small=${smallMs.toFixed(2)}ms large=${largeMs.toFixed(2)}ms`);
});

test('seeded random fuzzing never crashes or violates AST/error invariants', () => {
  let seed = 0x51f15e3d;
  const rand = () => {
    seed ^= seed << 13;
    seed ^= seed >>> 17;
    seed ^= seed << 5;
    return (seed >>> 0) / 0x100000000;
  };
  const pick = (arr) => arr[Math.floor(rand() * arr.length)];
  const tokens = [
    'diagram:', 'flow', 'tree', 'sequence', ' ', '\t', '\n', '\r\n', '\r',
    '#', '=', '->', '<->', ':', '[', ']', 'success', 'danger', 'warning',
    'info', 'loop', '"', '\\"', '\\\\', '\\', 'a', '_', '0', 'node_1',
    '\uFEFF', 'α', '日本語', '𝐀', '🏹', '\uD800', '\x00', '!', '""',
  ];

  for (let i = 0; i < 3000; i++) {
    let s = rand() < 0.6 ? 'diagram: ' + pick(['flow', 'tree', 'sequence']) + pick(['\n', '\r\n', '']) : '';
    const count = Math.floor(rand() * 20);
    for (let j = 0; j < count; j++) s += pick(tokens);
    try {
      const ast = parseDiagram(s);
      assert.equal(ast.type, 'diagram');
      assert.ok(['flow', 'tree', 'sequence'].includes(ast.diagramType));
      assert.ok(Array.isArray(ast.statements));
    } catch (err) {
      assert.ok(err instanceof SyntaxError);
      assert.ok(err.location.start.line >= 1);
      assert.ok(err.location.start.column >= 1);
      assert.ok(err.location.start.offset >= 0 && err.location.start.offset <= s.length);
    }
  }
});
