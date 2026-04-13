package sema

import (
	"fmt"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// Severity indicates the importance of a diagnostic.
// Values match the LSP DiagnosticSeverity enum.
type Severity int

const (
	SeverityError   Severity = 1
	SeverityWarning Severity = 2
	SeverityHint    Severity = 4
)

// Diagnostic is a semantic analysis error or warning at a source position.
type Diagnostic struct {
	Pos      lexer.Position
	Message  string
	Severity Severity
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%d:%d: %s", d.Pos.Line, d.Pos.Column, d.Message)
}
