# 🏹 Arrowscript

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![PEG](https://img.shields.io/badge/grammar-PEG-brightgreen)
![Status](https://img.shields.io/badge/status-WIP-yellow)
![Go](https://img.shields.io/badge/built%20with-Go-00ADD8?logo=go)
![TypeScript](https://badgen.net/badge/Built%20With/TypeScript/blue)
![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)

While I love [Mermaid](https://mermaid.js.org/), but sometimes its syntax feels a bit heavy for quick diagrams. Arrowscript is my attempt to build a fast, minimal diagram language with a near-zero learning curve. It’s useful for sketching out ideas in plain text and supports the most common diagram types with a single, unified syntax.

## 📝 Example Syntax

### Flowchart

```arrow
diagram: flow

start = "Start"
check = "Check input"
fix = "Fix issue"
done = "Finish"

start -> check : begin
check -> fix : invalid [danger]
check -> done : valid [success]
fix -> check : retry [loop]
```

### Sequence Diagram

```arrow
diagram: sequence

agent = "Support Agent"
system = "System"

user -> agent : "I need help"
agent -> system : "Fetch logs" [info]
system -> agent : "Logs sent" [success]
agent -> user : "Issue fixed" [success]
```

### Tree

```arrow
diagram: tree

root = "Project"
design = "Design"
dev = "Development"
test = "Testing"

root -> design
root -> dev
dev -> test : next [info]
```

## 🎯Project Goals

- Learn by building
- Minimal syntax, instant rendering
- PEG-based grammar shared across Go and TypeScript
- VSCode plugin with live diagram preview
- LSP support, syntax highlighting, and error reporting
- Export to SVG, PNG, ASCII
- Web playground with editor and live preview

## 🛠 Tech Stack


| Component | Tool/Language |
|-----------|---------------|
| Grammar | .peg PEG grammar |
| Go Parser | [Pigeon](https://github.com/mna/pigeon) |
| JS Parser | [Peggy](https://peggyjs.org/) |
| Rendering | SVG, ASCII, PNG |
| Playground | TypeScript + D3 |
| Editor Plugin | VSCode + LSP |

## 🚧 Development

This is very much a work in progress. The grammar is defined and the parsers have been generated. Next steps are:

- Expand parser tests as new syntax is added.
- Build full flow from grammar to parser to AST to renderer.
- Create the web playground.
- Create the VSCode plugin.

## 🤝 Contributing

If Arrowscript sounds useful or fun, feel free to jump in! Help is welcome, whether with rendering, UI, testing, docs, or ideas.

## Parser API

Use the high-level entry points for production parsing — both return the same structured AST shape, validate input encoding upfront, and report 1-based line and Unicode code-point column numbers on syntax errors:

- **Go (`github.com/mubbie/arrowscript/core/parser`)**: `ParseDiagram(filename, src)` (plus `ParseDiagramReader` and `ParseDiagramFile`). Validates UTF-8 upfront, returns `*Diagram`, and normalizes parse errors to `*SyntaxError`.
- **JavaScript / TypeScript (`web/lib/src/index.ts`)**: `parseDiagram(input, options?)`. Rejects non-string input with `TypeError` and lone UTF-16 surrogates with `SyntaxError`, returns a `Diagram` object, and normalizes `SyntaxError.location` to 1-based line and Unicode code-point columns.

The generated `Parse` (Go) and `parse` (JS) functions are low-level entry points. They now return the structured AST directly instead of raw generator slices/arrays (a breaking change), skip upfront UTF-8/UTF-16 validation, and report raw generator error positions (UTF-8 byte / UTF-16 code-unit offsets and generator line/column numbers).

### AST Shape

A parsed document is a `diagram` node with `diagramType` (`"flow" | "tree" | "sequence"`) and an ordered `statements` array of `comment`, `node`, and `edge` objects (`edge.label` and `edge.style` are `null` when omitted).

Input:

```arrow
# login flow
diagram: flow
start = "Start"
start -> done : ok [success]
```

JSON output (identical from Go and JS):

```json
{
  "type": "diagram",
  "diagramType": "flow",
  "statements": [
    {
      "type": "comment",
      "text": " login flow"
    },
    {
      "type": "node",
      "id": "start",
      "label": "Start"
    },
    {
      "type": "edge",
      "from": "start",
      "to": "done",
      "arrow": "->",
      "label": "ok",
      "style": "success"
    }
  ]
}
```

### Parsing Rules

- **Quoted string escapes**: Inside `"..."`, `\\` unescapes to `\` and `\"` unescapes to `"`. Any other backslash sequence (such as `C:\temp`) is kept literally.
- **BOM and leading lines**: An optional UTF-8 BOM (`\uFEFF`) at the start of the file and any number of leading blank or `#` comment lines are allowed before `diagram: <type>`. Leading comments are preserved in `statements`.
- **Line endings**: `\n`, `\r\n`, and any run of `\r` immediately preceding `\n` (such as `\r\r\n` from doubled CRLF conversion) are treated as a single line terminator. A bare `\r` not followed by `\n` is not a line terminator, but is permitted inside comments, unquoted labels, and quoted strings.
- **Unicode identifiers**: Identifiers follow UAX #31 categories — start with `\p{L}`, `\p{Nl}`, or `_`, and continue with `\p{L}`, `\p{M}` (combining marks), `\p{N}`, `\p{Pc}`, or `_`. This supports NFD Latin, Devanagari, Thai, Arabic, Hangul jamo, and astral letters. Because identifier matching uses the runtime's Unicode tables (`unicode` in Go and RegExp `/u` property escapes in JS), `go.mod` targets Go 1.27 (Unicode 17.0) to match Node 26's Unicode 17.0 tables; building or running with older Go or JS runtimes may differ on characters added in recent Unicode editions.

## Changes

- **Breaking**: `Parse` (Go) and `parse` (JS) now return structured `Diagram` ASTs instead of raw PEG slice/array structures.
- **Breaking**: `\\` is now an escape sequence inside quoted strings alongside `\"`. Inputs such as `"x\\" b"` no longer treat `\\"` as an escaped quote inside one string; `"x\\"` terminates at the quote after `\\`.
- **Behavior**: Added `ParseDiagram` / `parseDiagram` with upfront UTF-8 / UTF-16 validation and normalized Unicode code-point error columns; added support for leading UTF-8 BOM, leading blank/comment lines, UAX #31 Unicode identifiers, and repeated `\r` before `\n` line terminators.

## Parser checks

Requires Node `>=22.18.0` for native `.ts` execution and `String.prototype.isWellFormed`, and Go `1.27+` for the Go parser and matching Unicode 17.0 tables.

Run `npm ci`, `npm run typecheck`, and `npm test` for the web parser (the Go/JS differential test is skipped if `go` is not on `PATH`), then `go test ./...` for Go.
After editing both grammars, run `npm run generate` to rebuild both parsers.
