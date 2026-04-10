package main

import (
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/sema"
)

func TestRenderCLIErrorRuntimeErrorIncludesStackAndSnippet(t *testing.T) {
	sources := newSourceLoader()
	sources.Add("/tmp/test.nt", "func boom() {\n  badVar\n}\n")

	err := &interpreter.RuntimeError{
		Pos:     lexer.Position{File: "/tmp/test.nt", Line: 2, Column: 3},
		Message: `undefined variable "badVar"`,
		Stack: []interpreter.CallFrame{
			{Name: "boom", Pos: lexer.Position{File: "/tmp/test.nt", Line: 1, Column: 1}},
		},
	}

	rendered := renderCLIError("runtime error", err, sources)
	if !strings.Contains(rendered, `runtime error: /tmp/test.nt:2:3: undefined variable "badVar"`) {
		t.Fatalf("unexpected header:\n%s", rendered)
	}
	if !strings.Contains(rendered, `at boom (/tmp/test.nt:1:1)`) {
		t.Fatalf("missing stack frame:\n%s", rendered)
	}
	if !strings.Contains(rendered, "2 |   badVar") {
		t.Fatalf("missing source snippet:\n%s", rendered)
	}
	if !strings.Contains(rendered, "^") {
		t.Fatalf("missing caret:\n%s", rendered)
	}
}

func TestRenderCLIErrorGenericPositionedErrorIncludesSnippet(t *testing.T) {
	sources := newSourceLoader()
	sources.Add("/tmp/test.nt", "let x = (\n")

	rendered := renderCLIError("parser error", assertError("/tmp/test.nt:1:9: expected expression"), sources)
	if !strings.Contains(rendered, "parser error: /tmp/test.nt:1:9: expected expression") {
		t.Fatalf("unexpected output:\n%s", rendered)
	}
	if !strings.Contains(rendered, "1 | let x = (") {
		t.Fatalf("missing snippet:\n%s", rendered)
	}
}

func TestRenderSemanticDiagnosticIncludesSnippet(t *testing.T) {
	sources := newSourceLoader()
	sources.Add("/tmp/test.nt", `let x: Integer = "no"`)

	diag := sema.Diagnostic{
		Pos:     lexer.Position{File: "/tmp/test.nt", Line: 1, Column: 18},
		Message: "cannot assign String to Integer",
	}

	rendered := renderSemanticDiagnostic("/tmp/test.nt", diag, sources)
	if !strings.Contains(rendered, "semantic error: /tmp/test.nt:1:18: cannot assign String to Integer") {
		t.Fatalf("unexpected output:\n%s", rendered)
	}
	if !strings.Contains(rendered, "1 | let x: Integer = \"no\"") {
		t.Fatalf("missing snippet:\n%s", rendered)
	}
}

type assertError string

func (e assertError) Error() string {
	return string(e)
}
