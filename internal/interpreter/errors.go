package interpreter

import (
	"fmt"
	"strings"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// CallFrame records a single entry in the call stack for error reporting.
type FrameBinding struct {
	Name  string
	Value string
}

type CallFrame struct {
	Name   string
	Pos    lexer.Position
	Self   string
	Locals []FrameBinding
}

// RuntimeError represents an error during interpretation with source position
// and an optional stack trace.
type RuntimeError struct {
	Pos     lexer.Position
	Message string
	Stack   []CallFrame
}

func (e *RuntimeError) Error() string {
	if len(e.Stack) == 0 {
		return fmt.Sprintf("%s: %s", e.Pos, e.Message)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s", e.Pos, e.Message)
	for _, f := range e.Stack {
		fmt.Fprintf(&b, "\n  at %s (%s)", f.Name, f.Pos)
	}
	return b.String()
}

// ReturnSignal is used to unwind the call stack on 'return'.
// It carries the return value and is caught by function/block call handlers.
type ReturnSignal struct {
	Value runtime.Object
}

func (r *ReturnSignal) Error() string {
	return "return signal (should be caught)"
}

// ThrowSignal is used to unwind the call stack on 'throw'.
// It carries the thrown value and is caught by try/catch handlers.
type ThrowSignal struct {
	Value runtime.Object
	Pos   lexer.Position
	Stack []CallFrame
}

func (t *ThrowSignal) Error() string {
	return fmt.Sprintf("%s: uncaught exception: %s", t.Pos, t.Value.String())
}

// TailCallSignal is returned from execBody when a tail-position call is
// detected. The trampoline in invokeCallableWithBindings catches it and
// re-invokes the callable without growing the Go stack.
type TailCallSignal struct {
	Callable func([]runtime.Object) (runtime.Object, error)
	Args     []runtime.Object
}

func (t *TailCallSignal) Error() string {
	return "tail call signal (should be caught by trampoline)"
}
