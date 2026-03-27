package lsp

import (
	"strings"
	"testing"
)

func TestParseAndDiagnose_ValidSource(t *testing.T) {
	src := `
let x = 42
func greet(name) { }
class Point {
    var x
    var y
}
`
	diags, prog := ParseAndDiagnose(src)
	if len(diags) != 0 {
		t.Errorf("expected no diagnostics, got %d: %v", len(diags), diags)
	}
	if prog == nil {
		t.Fatal("expected a parsed program, got nil")
	}
}

func TestParseAndDiagnose_LexError_UnterminatedString(t *testing.T) {
	src := `let x = "unterminated`
	diags, prog := ParseAndDiagnose(src)
	if len(diags) == 0 {
		t.Fatal("expected at least one diagnostic for lex error")
	}
	if prog != nil {
		t.Error("expected nil program on lex error")
	}
	if !strings.Contains(diags[0].Message, "unterminated") {
		t.Errorf("expected 'unterminated' in message, got: %q", diags[0].Message)
	}
}

func TestParseAndDiagnose_ParseError(t *testing.T) {
	// Missing closing brace is a parse error.
	src := `func foo( {`
	diags, prog := ParseAndDiagnose(src)
	if len(diags) == 0 {
		t.Fatal("expected at least one diagnostic for parse error")
	}
	if prog != nil {
		t.Error("expected nil program on parse error")
	}
}

func TestParseAndDiagnose_PositionConversion(t *testing.T) {
	// An unterminated string on line 1 col 9 should give line=0, col=8 (0-based).
	src := `let x = "oops`
	diags, _ := ParseAndDiagnose(src)
	if len(diags) == 0 {
		t.Fatal("expected a diagnostic")
	}
	d := diags[0]
	// The error occurs at the opening quote on line 1, col 9.
	if d.Line != 0 {
		t.Errorf("line: got %d, want 0 (0-based)", d.Line)
	}
	if d.Col != 8 {
		t.Errorf("col: got %d, want 8 (0-based)", d.Col)
	}
}

func TestParseAndDiagnose_DiagnosticPosition_MultiLine(t *testing.T) {
	// Put a bad token on line 3 to confirm multi-line position extraction.
	src := `let a = 1
let b = 2
let c = "bad
`
	diags, _ := ParseAndDiagnose(src)
	if len(diags) == 0 {
		t.Fatal("expected a diagnostic")
	}
	d := diags[0]
	// Error should be on line 3 (1-based) -> 2 (0-based).
	if d.Line != 2 {
		t.Errorf("line: got %d, want 2 (0-based)", d.Line)
	}
}
