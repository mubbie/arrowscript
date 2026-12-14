package test

import (
	"github.com/mubbie/arrowscript/core/parser"
	"testing"
)

func TestExamples(t *testing.T) {
	for _, name := range []string{"flow", "sequence", "tree"} {
		if _, err := parser.ParseFile("../grammar/examples/" + name + ".arrow"); err != nil {
			t.Error(err)
		}
	}
}

func TestCompleteInput(t *testing.T) {
	for _, end := range []string{"", "\n", "\r\n"} {
		if _, err := parser.Parse("", []byte("diagram: flow\r\na -> b : \"Go\" [info]"+end)); err != nil {
			t.Error(err)
		}
	}
	for _, input := range []string{"a ->", "a -> b [oops]", "bad data", "a = \"unclosed", "a = \"a\nb\""} {
		if _, err := parser.Parse("", []byte("diagram: flow\na -> b\n"+input)); err == nil {
			t.Errorf("accepted invalid trailing statement %q", input)
		}
	}
}
