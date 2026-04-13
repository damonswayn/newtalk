package lsp

import (
	"regexp"
	"strconv"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/sema"
)

// Diagnostic represents a single error or warning at a source location.
// Line and Col are 0-based following LSP convention.
type Diagnostic struct {
	Line     int
	Col      int
	Message  string
	Severity int
}

// errPattern matches error strings of the form "line:col: message".
var errPattern = regexp.MustCompile(`^(?:(.+):)?(\d+):(\d+):\s*(.+)$`)

// ParseAndDiagnose tokenizes and parses the given source string.
// On success it returns an empty slice and the parsed program.
// On any lex or parse error it returns a slice with one Diagnostic and nil.
// The diagnostic position is converted from 1-based to 0-based.
func ParseAndDiagnose(source string) ([]Diagnostic, *parser.Program) {
	return ParseAndDiagnoseFile("", source)
}

// ParseAndDiagnoseFile tokenizes and parses source while associating diagnostics with filename.
func ParseAndDiagnoseFile(filename, source string) ([]Diagnostic, *parser.Program) {
	tokens, err := lexer.TokenizeFile(filename, source)
	if err != nil {
		d := parseDiagnostic(err.Error())
		d.Severity = 1
		return []Diagnostic{d}, nil
	}

	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		diags := make([]Diagnostic, 0, len(errs))
		for _, e := range errs {
			d := parseDiagnostic(e.Error())
			d.Severity = 1
			diags = append(diags, d)
		}
		return diags, nil
	}

	semaDiags := sema.Analyze(prog)
	if len(semaDiags) == 0 {
		return nil, prog
	}

	diags := make([]Diagnostic, 0, len(semaDiags))
	for _, diag := range semaDiags {
		diags = append(diags, Diagnostic{
			Line:     diag.Pos.Line - 1,
			Col:      diag.Pos.Column - 1,
			Message:  diag.Message,
			Severity: int(diag.Severity),
		})
	}

	return diags, prog
}

// parseDiagnostic converts an error string into a Diagnostic.
// The error string is expected to be in the format "line:col: message".
// If the format does not match, line and col default to 0.
func parseDiagnostic(msg string) Diagnostic {
	m := errPattern.FindStringSubmatch(msg)
	if m == nil {
		return Diagnostic{Line: 0, Col: 0, Message: msg}
	}

	line, err := strconv.Atoi(m[2])
	if err != nil {
		return Diagnostic{Line: 0, Col: 0, Message: msg}
	}

	col, err := strconv.Atoi(m[3])
	if err != nil {
		return Diagnostic{Line: 0, Col: 0, Message: msg}
	}

	// Convert 1-based to 0-based.
	return Diagnostic{
		Line:    line - 1,
		Col:     col - 1,
		Message: m[4],
	}
}
