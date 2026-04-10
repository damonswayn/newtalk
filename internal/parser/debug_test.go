package parser

import (
	"strings"
	"testing"
)

func TestDumpProgramIncludesNodeTypes(t *testing.T) {
	prog := mustParse(t, `let x = 42`)

	dump := DumpProgram(prog)
	if !strings.Contains(dump, `"type": "Program"`) {
		t.Fatalf("expected Program node in dump, got:\n%s", dump)
	}
	if !strings.Contains(dump, `"type": "LetDecl"`) {
		t.Fatalf("expected LetDecl node in dump, got:\n%s", dump)
	}
	if !strings.Contains(dump, `"type": "IntLit"`) {
		t.Fatalf("expected IntLit node in dump, got:\n%s", dump)
	}
}
