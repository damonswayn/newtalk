package interpreter

import (
	"fmt"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// RuntimeError represents an error during interpretation with source position.
type RuntimeError struct {
	Pos     lexer.Position
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%s: %s", e.Pos, e.Message)
}

// ReturnSignal is used to unwind the call stack on 'return'.
// It carries the return value and is caught by function/block call handlers.
type ReturnSignal struct {
	Value runtime.Object
}

func (r *ReturnSignal) Error() string {
	return "return signal (should be caught)"
}
