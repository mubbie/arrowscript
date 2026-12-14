package test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mubbie/arrowscript/core/parser"
)

func TestExamples(t *testing.T) {
	wantTypes := map[string]string{
		"flow":     "flow",
		"sequence": "sequence",
		"tree":     "tree",
	}
	for name, wantType := range wantTypes {
		diag, err := parser.ParseDiagramFile("../grammar/examples/" + name + ".arrow")
		if err != nil {
			t.Fatalf("example %s failed: %v", name, err)
		}
		if diag.Type != "diagram" || diag.DiagramType != wantType {
			t.Fatalf("example %s: got (%q, %q), want (diagram, %q)", name, diag.Type, diag.DiagramType, wantType)
		}
		if len(diag.Statements) == 0 {
			t.Fatalf("example %s: expected non-empty statements", name)
		}
	}

	diag, err := parser.ParseDiagramFile("fixtures/diagrams/basic.arrow")
	if err != nil {
		t.Fatalf("basic fixture failed: %v", err)
	}
	if diag.DiagramType != "flow" || len(diag.Statements) != 6 {
		t.Fatalf("basic fixture: got type=%q stmts=%d", diag.DiagramType, len(diag.Statements))
	}
}

func TestCompleteInput(t *testing.T) {
	for _, end := range []string{"", "\n", "\r\n"} {
		if _, err := parser.ParseDiagram("", []byte("diagram: flow\r\na -> b : \"Go\" [info]"+end)); err != nil {
			t.Error(err)
		}
	}
	for _, input := range []string{"a ->", "a -> b [oops]", "bad data", "a = \"unclosed", "a = \"a\nb\""} {
		if _, err := parser.ParseDiagram("", []byte("diagram: flow\na -> b\n"+input)); err == nil {
			t.Errorf("accepted invalid trailing statement %q", input)
		}
	}
}

func TestPathologicalAndEdgeCases(t *testing.T) {
	validCases := []struct {
		name  string
		input string
		check func(t *testing.T, d *parser.Diagram)
	}{
		{
			name:  "utf8 bom",
			input: "\ufeffdiagram: flow\na -> b",
			check: func(t *testing.T, d *parser.Diagram) {
				if d.DiagramType != "flow" || len(d.Statements) != 1 {
					t.Fatalf("unexpected diagram: %+v", d)
				}
			},
		},
		{
			name:  "leading comments and blank lines",
			input: "\n# header\r\n  # second\n\ndiagram: tree\na -> b",
			check: func(t *testing.T, d *parser.Diagram) {
				if d.DiagramType != "tree" || len(d.Statements) != 3 {
					t.Fatalf("got %d statements: %+v", len(d.Statements), d.Statements)
				}
			},
		},
		{
			name:  "unicode identifiers including astral letters and combining marks",
			input: "diagram: flow\ncafé = \"Café\"\ncafe\u0301 = \"NFD Café\"\n日本語_1 = \"テスト\"\nनमस्ते = \"Devanagari\"\nสวัสดี = \"Thai\"\nمَرْحَبًا = \"Arabic\"\n\u1112\u1161\u11ab\u1100\u1173\u11af = \"Hangul Jamo\"\nα -> β : \"héllo 🏹\" [info]\n𝐀_1 <-> 日本語_1 : ok [loop]\nनमस्ते -> สวัสดี : हिन्दी [success]\nمَرْحَبًا <-> \u1112\u1161\u11ab\u1100\u1173\u11af\nⅠ_1 -> a‿b",
			check: func(t *testing.T, d *parser.Diagram) {
				if len(d.Statements) != 12 {
					t.Fatalf("expected 12 statements, got %d", len(d.Statements))
				}
				n := d.Statements[0].(parser.NodeDef)
				if n.ID != "café" || n.Label != "Café" {
					t.Fatalf("unexpected node: %+v", n)
				}
				nfd := d.Statements[1].(parser.NodeDef)
				if nfd.ID != "cafe\u0301" || nfd.Label != "NFD Café" {
					t.Fatalf("unexpected NFD node: %+v", nfd)
				}
				dev := d.Statements[3].(parser.NodeDef)
				if dev.ID != "नमस्ते" {
					t.Fatalf("unexpected Devanagari node: %+v", dev)
				}
				thai := d.Statements[4].(parser.NodeDef)
				if thai.ID != "สวัสดี" {
					t.Fatalf("unexpected Thai node: %+v", thai)
				}
				arab := d.Statements[5].(parser.NodeDef)
				if arab.ID != "مَرْحَبًا" {
					t.Fatalf("unexpected Arabic node: %+v", arab)
				}
				hangul := d.Statements[6].(parser.NodeDef)
				if hangul.ID != "\u1112\u1161\u11ab\u1100\u1173\u11af" {
					t.Fatalf("unexpected Hangul jamo node: %+v", hangul)
				}
				e := d.Statements[7].(parser.EdgeDef)
				if e.From != "α" || e.To != "β" || e.Label == nil || *e.Label != "héllo 🏹" {
					t.Fatalf("unexpected edge: %+v", e)
				}
				nlEdge := d.Statements[11].(parser.EdgeDef)
				if nlEdge.From != "Ⅰ_1" || nlEdge.To != "a‿b" {
					t.Fatalf("unexpected Nl/Pc edge: %+v", nlEdge)
				}
			},
		},
		{
			name:  "doubled crlf line endings and bare cr in comments labels and strings",
			input: "\r\r\n# leading\r\r\ndiagram: flow\r\r\na = \"a\rb\"\r\r\nb = \"a\r\rb\"\r\r\n# c\rd\r\r\na -> b : note\r\r\na -> b : note\rmore\r\r\na -> b : note\r [info]\r\r\n# eof\r",
			check: func(t *testing.T, d *parser.Diagram) {
				if len(d.Statements) != 8 {
					t.Fatalf("expected 8 statements, got %d: %+v", len(d.Statements), d.Statements)
				}
				if got := d.Statements[0].(parser.Comment).Text; got != " leading" {
					t.Fatalf("leading comment = %q, want %q", got, " leading")
				}
				if got := d.Statements[1].(parser.NodeDef).Label; got != "a\rb" {
					t.Fatalf("node a label = %q, want %q", got, "a\rb")
				}
				if got := d.Statements[2].(parser.NodeDef).Label; got != "a\r\rb" {
					t.Fatalf("node b label = %q, want %q", got, "a\r\rb")
				}
				if got := d.Statements[3].(parser.Comment).Text; got != " c\rd" {
					t.Fatalf("comment = %q, want %q", got, " c\rd")
				}
				e1 := d.Statements[4].(parser.EdgeDef)
				if e1.Label == nil || *e1.Label != "note" {
					t.Fatalf("edge 1 label = %v, want note", e1.Label)
				}
				e2 := d.Statements[5].(parser.EdgeDef)
				if e2.Label == nil || *e2.Label != "note\rmore" {
					t.Fatalf("edge 2 label = %v, want note\\rmore", e2.Label)
				}
				e3 := d.Statements[6].(parser.EdgeDef)
				if e3.Label == nil || *e3.Label != "note\r" || e3.Style == nil || *e3.Style != "info" {
					t.Fatalf("edge 3 = %+v", e3)
				}
				if got := d.Statements[7].(parser.Comment).Text; got != " eof\r" {
					t.Fatalf("eof comment = %q, want %q", got, " eof\r")
				}
			},
		},
		{
			name:  "escaped backslashes and quotes",
			input: "diagram: flow\na = \"foo\\\\\"\nb = \"a\\\"b\\\\\\\"c\"\nc = \"C:\\temp\"\na -> b : \"\" [success]",
			check: func(t *testing.T, d *parser.Diagram) {
				if got := d.Statements[0].(parser.NodeDef).Label; got != `foo\` {
					t.Fatalf("got %q, want %q", got, `foo\`)
				}
				if got := d.Statements[1].(parser.NodeDef).Label; got != `a"b\"c` {
					t.Fatalf("got %q, want %q", got, `a"b\"c`)
				}
				if got := d.Statements[2].(parser.NodeDef).Label; got != `C:\temp` {
					t.Fatalf("got %q, want %q", got, `C:\temp`)
				}
				e := d.Statements[3].(parser.EdgeDef)
				if e.Label == nil || *e.Label != "" {
					t.Fatalf("expected empty quoted label, got %v", e.Label)
				}
			},
		},
		{
			name:  "tabs and crlf everywhere",
			input: "\tdiagram:\tsequence\t\r\n\ta\t=\t\"A\tB\"\t\r\n\ta\t<->\tb\t:\tlabel\t[warning]\t\r\n\t# tab comment\t",
			check: func(t *testing.T, d *parser.Diagram) {
				if len(d.Statements) != 3 {
					t.Fatalf("expected 3 statements, got %d", len(d.Statements))
				}
				e := d.Statements[1].(parser.EdgeDef)
				if e.Label == nil || *e.Label != "label" || e.Style == nil || *e.Style != "warning" {
					t.Fatalf("unexpected edge: %+v", e)
				}
			},
		},
		{
			name:  "html and script payloads stay literal data",
			input: "diagram: flow\nx = \"<script>alert(1)</script>\"\nx -> y : <img src=x onerror=alert(1)> [danger]",
			check: func(t *testing.T, d *parser.Diagram) {
				n := d.Statements[0].(parser.NodeDef)
				if n.Label != "<script>alert(1)</script>" {
					t.Fatalf("unexpected label: %q", n.Label)
				}
			},
		},
		{
			name:  "empty comment at eof",
			input: "diagram: flow\n#",
			check: func(t *testing.T, d *parser.Diagram) {
				c := d.Statements[0].(parser.Comment)
				if c.Text != "" {
					t.Fatalf("expected empty comment text, got %q", c.Text)
				}
			},
		},
	}

	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			d, err := parser.ParseDiagram(tc.name, []byte(tc.input))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.check != nil {
				tc.check(t, d)
			}
		})
	}
}

func TestErrorLocations(t *testing.T) {
	cases := []struct {
		name     string
		input    []byte
		wantLine int
		wantCol  int
	}{
		{"empty input", []byte(""), 1, 1},
		{"unterminated edge before LF", []byte("diagram: flow\na ->\n"), 2, 5},
		{"unterminated string before LF", []byte("diagram: flow\na = \"unclosed\n"), 2, 14},
		{"multiline string at LF", []byte("diagram: flow\na = \"a\nb\"\n"), 2, 7},
		{"unterminated escaped quote at EOF", []byte("diagram: flow\na = \"foo\\\""), 2, 11},
		{"unterminated trailing backslash", []byte("diagram: flow\na = \"foo\\"), 2, 10},
		{"bad style after astral emoji", []byte("diagram: flow\na -> b : \"héllo 🏹\" [oops]"), 2, 21},
		{"bad style after CRLF", []byte("diagram: flow\r\na -> b\r\na -> b [oops]"), 3, 9},
		{"bad style after doubled CRLF", []byte("diagram: flow\r\r\na -> b\r\r\na -> b [oops]"), 3, 9},
		{"CRLF inside string", []byte("diagram: flow\na = \"a\r\nb\""), 2, 8},
		{"doubled CRLF inside string", []byte("diagram: flow\na = \"a\r\r\nb\""), 2, 9},
		{"bare CR line ending", []byte("diagram: flow\ra -> b"), 1, 15},
		{"colon before doubled CRLF", []byte("diagram: flow\na -> b : \r\r\n"), 2, 12},
		{"mid-file BOM", []byte("diagram: flow\n\ufeffa -> b"), 2, 1},
		{"emoji identifier rejected", []byte("diagram: flow\n🏹 -> b"), 2, 1},
		{"digit-leading identifier rejected", []byte("diagram: flow\n1a -> b"), 2, 1},
		{"combining mark at start of identifier rejected", []byte("diagram: flow\n\u0301a -> b"), 2, 1},
		{"bad style after NFD combining mark", []byte("diagram: flow\ncafe\u0301 -> b [oops]"), 2, 13},
		{"bad style after Devanagari identifier", []byte("diagram: flow\nनमस्ते -> b [oops]"), 2, 14},
		{"colon with only tabs before LF", []byte("diagram: flow\na -> b : \t\n"), 2, 11},
		{"colon directly followed by style", []byte("diagram: flow\na -> b : [info]\n"), 2, 10},
		{"invalid UTF-8 at start of comment", append([]byte("diagram: flow\n# "), bytes.Repeat([]byte{0xff}, 5000)...), 2, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parser.ParseDiagram(tc.name, tc.input)
			if err == nil {
				t.Fatalf("expected error for %q, got nil", tc.name)
			}
			var se *parser.SyntaxError
			if !errors.As(err, &se) {
				t.Fatalf("expected *parser.SyntaxError, got %T: %v", err, err)
			}
			if se.Line != tc.wantLine || se.Column != tc.wantCol {
				t.Fatalf("got %d:%d (offset %d, msg=%q), want %d:%d",
					se.Line, se.Column, se.Offset, se.Message, tc.wantLine, tc.wantCol)
			}
			if len(err.Error()) > 512 {
				t.Fatalf("error message unexpectedly large (%d bytes)", len(err.Error()))
			}
		})
	}
}

func TestLinearScalingAndPathologicalInputs(t *testing.T) {
	// Verify adversarial repeated patterns finish quickly without panicking.
	hostile := []string{
		"diagram: flow\n" + strings.Repeat("[", 50000),
		"diagram: flow\n" + strings.Repeat("\"", 50000),
		"diagram: flow\n" + strings.Repeat("\\", 50000),
		"diagram: flow\n" + strings.Repeat(":", 50000),
		"diagram: flow\n" + strings.Repeat("->", 25000),
		"diagram: flow\n" + strings.Repeat("a", 100000) + "!",
		"diagram: flow\na = \"" + strings.Repeat("x", 100000) + "\"",
		"diagram: flow\na -> b" + strings.Repeat(" ", 100000) + "\n",
		"diagram: flow\n# " + strings.Repeat("\r", 50000) + "\n",
		"diagram: flow\na = \"" + strings.Repeat("\r", 50000) + "\n\"",
		"diagram: flow\na -> b : " + strings.Repeat("\r", 50000) + "\n",
		"diagram: flow\n" + strings.Repeat("\r", 50000) + "a -> b",
	}
	for i, h := range hostile {
		t0 := time.Now()
		_, _ = parser.ParseDiagram("hostile", []byte(h))
		if dt := time.Since(t0); dt > 2*time.Second {
			t.Fatalf("hostile case %d took %v (too slow)", i, dt)
		}
	}

	// Verify 10x input size scales roughly linearly (well below 100x quadratic).
	buildChain := func(n int) []byte {
		var sb strings.Builder
		sb.WriteString("diagram: flow\n")
		for i := 0; i < n; i++ {
			fmt.Fprintf(&sb, "n%d -> n%d : step [info]\n", i, i+1)
		}
		return []byte(sb.String())
	}
	small := buildChain(2000)
	large := buildChain(20000)

	// Warm up
	if _, err := parser.ParseDiagram("small", small); err != nil {
		t.Fatal(err)
	}
	t0 := time.Now()
	for i := 0; i < 5; i++ {
		if _, err := parser.ParseDiagram("small", small); err != nil {
			t.Fatal(err)
		}
	}
	smallDur := time.Since(t0) / 5

	t1 := time.Now()
	d, err := parser.ParseDiagram("large", large)
	largeDur := time.Since(t1)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Statements) != 20000 {
		t.Fatalf("got %d statements, want 20000", len(d.Statements))
	}
	if smallDur > 0 && float64(largeDur)/float64(smallDur) > 30 {
		t.Fatalf("superlinear scaling detected: small=%v large=%v (ratio %.1fx)",
			smallDur, largeDur, float64(largeDur)/float64(smallDur))
	}
}

func FuzzParseDiagram(f *testing.F) {
	for _, path := range []string{
		"../grammar/examples/flow.arrow",
		"../grammar/examples/sequence.arrow",
		"../grammar/examples/tree.arrow",
		"fixtures/diagrams/basic.arrow",
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatalf("read seed %s: %v", path, err)
		}
		f.Add(data)
	}
	seeds := []string{
		"",
		"\ufeffdiagram: flow\n",
		"diagram: flow\na -> b\n",
		"diagram: tree\r\n# comment\r\nα = \"héllo 🏹 \\\"\\\\\"\r\nα <-> β : lbl [loop]\r\n",
		"diagram: sequence\na ->\n",
		"diagram: flow\na = \"unclosed",
		"diagram: flow\na = \"foo\\\\\"",
		"diagram: flow\na -> b : [info]",
		"diagram: flow\na -> b [oops]",
		"diagram: flow\n\"quoted\" -> \"target\" : \"text\" [danger]",
		"diagram: flow\n# \xff\xfe",
		"diagram: flow\r\r\na -> b : note\r\r\n# c\rd\r\r\na = \"a\rb\"\r\r\n",
		"diagram: flow\ncafe\u0301 -> नमस्ते : สวัสดี [info]\nمَرْحَبًا <-> \u1112\u1161\u11ab\u1100\u1173\u11af\nⅠ_1 -> a‿b\n",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		// Guard against oversized fuzzer mutations causing OOM in fuzz workers.
		if len(data) > 256*1024 {
			return
		}
		diag, err := parser.ParseDiagram("fuzz", data)
		if err != nil {
			var se *parser.SyntaxError
			if !errors.As(err, &se) {
				t.Fatalf("unexpected error type %T: %v", err, err)
			}
			if se.Line < 1 || se.Column < 1 {
				t.Fatalf("invalid error location %d:%d for input %q", se.Line, se.Column, data)
			}
			if se.Offset < 0 || se.Offset > len(data) {
				t.Fatalf("invalid error offset %d (len %d) for input %q", se.Offset, len(data), data)
			}
			if len(err.Error()) > 1024 {
				t.Fatalf("excessive error length %d for input len %d", len(err.Error()), len(data))
			}
			return
		}

		if !utf8.Valid(data) {
			t.Fatalf("ParseDiagram accepted invalid UTF-8: %q", data)
		}
		if diag == nil || diag.Type != "diagram" || diag.Statements == nil {
			t.Fatalf("invalid diagram AST: %+v", diag)
		}
		switch diag.DiagramType {
		case "flow", "tree", "sequence":
		default:
			t.Fatalf("unexpected diagram type %q", diag.DiagramType)
		}
		if _, err := json.Marshal(diag); err != nil {
			t.Fatalf("AST failed JSON marshal: %v", err)
		}
	})
}
