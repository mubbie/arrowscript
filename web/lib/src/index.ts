import { parse, SyntaxError } from "./parser.ts";

export { parse, SyntaxError };

function firstLoneSurrogate(input) {
  for (let i = 0; i < input.length; i++) {
    const code = input.charCodeAt(i);
    if (code >= 0xd800 && code <= 0xdbff) {
      const next = input.charCodeAt(i + 1);
      if (next >= 0xdc00 && next <= 0xdfff) {
        i++;
        continue;
      }
      return i;
    }
    if (code >= 0xdc00 && code <= 0xdfff) {
      return i;
    }
  }
  return -1;
}

function positionAtOffset(input, offset) {
  const limit = Math.max(0, Math.min(offset, input.length));
  let line = 1;
  let column = 1;
  for (let i = 0; i < limit; i++) {
    const code = input.charCodeAt(i);
    if (code === 10) {
      line++;
      column = 1;
      continue;
    }
    if (code >= 0xd800 && code <= 0xdbff && i + 1 < limit) {
      const next = input.charCodeAt(i + 1);
      if (next >= 0xdc00 && next <= 0xdfff) {
        i++;
      }
    }
    column++;
  }
  return { offset: limit, line, column };
}

/**
 * Parse an Arrowscript diagram into a structured AST with validated UTF-16
 * input and 1-based Unicode code-point column numbers on syntax errors.
 */
export function parseDiagram(input, options) {
  if (typeof input !== "string") {
    throw new TypeError("Arrowscript input must be a string");
  }
  if (!input.isWellFormed()) {
    const idx = firstLoneSurrogate(input);
    const start = positionAtOffset(input, idx);
    const end = positionAtOffset(input, idx + 1);
    throw new SyntaxError(
      "Invalid UTF-16 encoding: lone surrogate.",
      [],
      input.charAt(idx),
      { source: options?.grammarSource, start, end }
    );
  }
  try {
    return parse(input, options);
  } catch (err) {
    if (err instanceof SyntaxError && err.location) {
      const start = positionAtOffset(input, err.location.start.offset);
      const end = positionAtOffset(input, err.location.end.offset);
      err.location = {
        source: err.location.source,
        start,
        end,
      };
    }
    throw err;
  }
}
