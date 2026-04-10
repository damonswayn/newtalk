package sema

import (
	"fmt"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// Diagnostic is a semantic analysis error at a source position.
type Diagnostic struct {
	Pos     lexer.Position
	Message string
}

func (d Diagnostic) String() string {
	return fmt.Sprintf("%d:%d: %s", d.Pos.Line, d.Pos.Column, d.Message)
}
