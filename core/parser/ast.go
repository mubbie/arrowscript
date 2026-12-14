package parser

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// Diagram is the parsed root AST node of an Arrowscript document.
type Diagram struct {
	Type        string      `json:"type"`
	DiagramType string      `json:"diagramType"`
	Statements  []Statement `json:"statements"`
}

// Statement is implemented by Comment, NodeDef, and EdgeDef.
type Statement interface {
	statementNode()
}

// Comment represents a "#" comment line.
type Comment struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func (Comment) statementNode() {}

// NodeDef represents an identifier = "label" declaration.
type NodeDef struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

func (NodeDef) statementNode() {}

// EdgeDef represents a directed or bidirectional edge with optional label and style.
type EdgeDef struct {
	Type  string  `json:"type"`
	From  string  `json:"from"`
	To    string  `json:"to"`
	Arrow string  `json:"arrow"`
	Label *string `json:"label"`
	Style *string `json:"style"`
}

func (EdgeDef) statementNode() {}

// SyntaxError describes a syntax or UTF-8 encoding error with 1-based line and
// Unicode code-point column positions.
type SyntaxError struct {
	Filename string
	Line     int
	Column   int
	Offset   int
	Message  string
	Expected []string
}

func (e *SyntaxError) Error() string {
	if e.Filename != "" {
		return fmt.Sprintf("%s:%d:%d (%d): %s", e.Filename, e.Line, e.Column, e.Offset, e.Message)
	}
	return fmt.Sprintf("%d:%d (%d): %s", e.Line, e.Column, e.Offset, e.Message)
}

// ParseDiagram parses an Arrowscript document into a Diagram AST, validating
// UTF-8 upfront and reporting accurate 1-based line and Unicode column numbers.
func ParseDiagram(filename string, src []byte) (*Diagram, error) {
	if off, ok := firstInvalidUTF8(src); !ok {
		line, col := positionAtOffset(src, off)
		return nil, &SyntaxError{
			Filename: filename,
			Line:     line,
			Column:   col,
			Offset:   off,
			Message:  "invalid UTF-8 encoding",
		}
	}

	raw, err := Parse(filename, src)
	if err != nil {
		return nil, normalizeParseError(filename, src, err)
	}

	diag, ok := raw.(*Diagram)
	if !ok {
		return nil, fmt.Errorf("unexpected parse result type %T", raw)
	}
	return diag, nil
}

// ParseDiagramReader parses an Arrowscript document from r.
func ParseDiagramReader(filename string, r io.Reader) (*Diagram, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return ParseDiagram(filename, src)
}

// ParseDiagramFile reads and parses an Arrowscript file from disk.
func ParseDiagramFile(filename string) (*Diagram, error) {
	src, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return ParseDiagram(filename, src)
}

func firstInvalidUTF8(b []byte) (int, bool) {
	if utf8.Valid(b) {
		return 0, true
	}
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && size == 1 {
			return i, false
		}
		i += size
	}
	return 0, true
}

// positionAtOffset returns the 1-based line and 1-based Unicode code-point
// column for a byte offset in b. An error at a '\n' byte is positioned at the
// end of that line rather than on the following line at column 0.
func positionAtOffset(b []byte, offset int) (line, col int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(b) {
		offset = len(b)
	}
	line = 1
	col = 1
	for i := 0; i < offset; {
		if b[i] == '\n' {
			line++
			col = 1
			i++
			continue
		}
		_, size := utf8.DecodeRune(b[i:offset])
		if size <= 0 {
			size = 1
		}
		col++
		i += size
	}
	return line, col
}

func normalizeParseError(filename string, src []byte, err error) error {
	var pe *parserError
	var el errList
	if errors.As(err, &el) && len(el) > 0 {
		errors.As(el[0], &pe)
	} else {
		errors.As(err, &pe)
	}
	if pe == nil {
		return err
	}
	line, col := positionAtOffset(src, pe.pos.offset)
	msg := pe.Inner.Error()
	return &SyntaxError{
		Filename: filename,
		Line:     line,
		Column:   col,
		Offset:   pe.pos.offset,
		Message:  msg,
		Expected: pe.expected,
	}
}

func unescapeQuoted(raw string) string {
	if !strings.ContainsRune(raw, '\\') {
		return raw
	}
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' && i+1 < len(raw) && (raw[i+1] == '"' || raw[i+1] == '\\') {
			i++
			b.WriteByte(raw[i])
			continue
		}
		b.WriteByte(raw[i])
	}
	return b.String()
}

type identTail struct {
	isNode bool
	label  *string
	arrow  string
	to     string
	style  *string
}

func optionalString(v any) *string {
	if v == nil {
		return nil
	}
	s := v.(string)
	return &s
}

func collectStatements(leading, rest any) []Statement {
	stmts := make([]Statement, 0)
	if list, ok := leading.([]any); ok {
		for _, item := range list {
			if st, ok := item.(Statement); ok {
				stmts = append(stmts, st)
			}
		}
	}
	if list, ok := rest.([]any); ok {
		for _, item := range list {
			if st, ok := item.(Statement); ok {
				stmts = append(stmts, st)
			}
		}
	}
	return stmts
}
