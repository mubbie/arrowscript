package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/mubbie/arrowscript/core/parser"
)

type parseResult struct {
	OK   bool            `json:"ok"`
	AST  json.RawMessage `json:"ast,omitempty"`
	Line int             `json:"line,omitempty"`
	Col  int             `json:"col,omitempty"`
	Err  string          `json:"err,omitempty"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)

	for scanner.Scan() {
		var input string
		if err := json.Unmarshal(scanner.Bytes(), &input); err != nil {
			fmt.Fprintf(os.Stderr, "invalid input json: %v\n", err)
			os.Exit(1)
		}

		diag, err := parser.ParseDiagram("", []byte(input))
		if err != nil {
			res := parseResult{OK: false, Err: err.Error()}
			var se *parser.SyntaxError
			if errors.As(err, &se) {
				res.Line = se.Line
				res.Col = se.Column
			}
			if err := enc.Encode(res); err != nil {
				fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
				os.Exit(1)
			}
			continue
		}

		astBytes, err := json.Marshal(diag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "marshal ast: %v\n", err)
			os.Exit(1)
		}
		if err := enc.Encode(parseResult{OK: true, AST: astBytes}); err != nil {
			fmt.Fprintf(os.Stderr, "encode error: %v\n", err)
			os.Exit(1)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "read stdin: %v\n", err)
		os.Exit(1)
	}
}
