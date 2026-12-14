import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { parse, SyntaxError } from '../web/lib/src/parser.ts';

test('all example diagrams parse', () => {
  for (const name of ['flow', 'sequence', 'tree']) {
    parse(readFileSync(`grammar/examples/${name}.arrow`, 'utf8'));
  }
});

test('last line is parsed with or without a line ending', () => {
  for (const end of ['', '\n', '\r\n']) {
    parse('diagram: flow\r\na -> b : "Go" [info]' + end);
  }
  for (const line of ['a ->', 'a -> b [oops]', 'bad data', 'a = "unclosed', 'a = "a\nb"']) {
    assert.throws(() => parse('diagram: flow\na -> b\n' + line), SyntaxError);
  }
});
