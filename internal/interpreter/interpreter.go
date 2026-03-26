package interpreter

import (
	"fmt"
	"io"
	"sync"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

const maxCallDepth = 256

// Interpreter walks the AST and evaluates the program.
type Interpreter struct {
	globals   *runtime.Env
	output    io.Writer
	callStack []CallFrame
	fileStack []string
	loaded    map[string]bool
	mu        sync.Mutex
}

// New creates a new Interpreter with built-in functions registered.
func New(w io.Writer, r io.Reader) *Interpreter {
	env := runtime.NewEnv(nil)
	runtime.RegisterBuiltins(env, w, r)
	interp := &Interpreter{globals: env, output: w, loaded: make(map[string]bool)}
	if err := interp.loadStdlib(); err != nil {
		panic(fmt.Sprintf("failed to load stdlib: %v", err))
	}
	return interp
}

// SetBaseDir sets the base directory used for resolving require paths.
// It should be called with the directory of the entry-point file before Run.
func (interp *Interpreter) SetBaseDir(dir string) {
	interp.fileStack = []string{dir}
}

// Globals returns the top-level environment, primarily for testing.
func (interp *Interpreter) Globals() *runtime.Env {
	return interp.globals
}

// pushFrame adds a frame to the call stack, returning an error if the max
// call depth is exceeded.
func (interp *Interpreter) pushFrame(name string, pos lexer.Position) error {
	interp.mu.Lock()
	defer interp.mu.Unlock()
	if len(interp.callStack) >= maxCallDepth {
		return &RuntimeError{
			Pos:     pos,
			Message: "stack overflow (max 256 frames)",
			Stack:   interp.snapshotStackLocked(),
		}
	}
	interp.callStack = append(interp.callStack, CallFrame{Name: name, Pos: pos})
	return nil
}

// popFrame removes the most recent frame from the call stack.
func (interp *Interpreter) popFrame() {
	interp.mu.Lock()
	if len(interp.callStack) > 0 {
		interp.callStack = interp.callStack[:len(interp.callStack)-1]
	}
	interp.mu.Unlock()
}

// snapshotStack returns a copy of the current call stack, in order from
// innermost (most recent) to outermost frame. Acquires mu.
func (interp *Interpreter) snapshotStack() []CallFrame {
	interp.mu.Lock()
	defer interp.mu.Unlock()
	return interp.snapshotStackLocked()
}

// snapshotStackLocked returns a copy of the current call stack, in order from
// innermost (most recent) to outermost frame. Caller must hold mu.
func (interp *Interpreter) snapshotStackLocked() []CallFrame {
	if len(interp.callStack) == 0 {
		return nil
	}
	snap := make([]CallFrame, len(interp.callStack))
	// Reverse so innermost frame is first in the slice.
	for i, f := range interp.callStack {
		snap[len(interp.callStack)-1-i] = f
	}
	return snap
}

// clone creates a lightweight copy of the interpreter sharing globals and
// output but with an independent call stack for use in spawned goroutines.
// fileStack is copied so spawned goroutines start with the same search path,
// and loaded is shared by reference so require guards apply across goroutines.
func (interp *Interpreter) clone() *Interpreter {
	return &Interpreter{
		globals:   interp.globals,
		output:    interp.output,
		callStack: nil,
		fileStack: append([]string{}, interp.fileStack...),
		loaded:    interp.loaded,
	}
}

// runtimeError creates a RuntimeError at the given position with a stack
// snapshot attached.
func (interp *Interpreter) runtimeError(pos lexer.Position, msg string) *RuntimeError {
	return &RuntimeError{
		Pos:     pos,
		Message: msg,
		Stack:   interp.snapshotStack(),
	}
}

// Eval tokenizes, parses, and runs the given source. Returns the value of the
// last expression statement, or NtNilValue for non-expression declarations.
func (interp *Interpreter) Eval(source string) (runtime.Object, error) {
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		return nil, err
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		return nil, err
	}
	if len(prog.Decls) == 0 {
		return runtime.NtNilValue, nil
	}

	// Execute all declarations except the last.
	for _, decl := range prog.Decls[:len(prog.Decls)-1] {
		if err := interp.execDeclChecked(decl); err != nil {
			return nil, err
		}
	}

	// For the last: if it's an expression statement, evaluate and return value.
	last := prog.Decls[len(prog.Decls)-1]
	if sd, ok := last.(*parser.StmtDecl); ok {
		if es, ok := sd.Stmt.(*parser.ExprStmt); ok {
			val, err := interp.eval(es.Expr, interp.globals)
			if err != nil {
				return nil, err
			}
			return val, nil
		}
	}

	// Not an expression — execute normally, return nil.
	if err := interp.execDeclChecked(last); err != nil {
		return nil, err
	}
	return runtime.NtNilValue, nil
}

// execDeclChecked runs a declaration and converts signal errors.
func (interp *Interpreter) execDeclChecked(decl parser.Decl) error {
	err := interp.execDecl(decl, interp.globals)
	if err == nil {
		return nil
	}
	if _, ok := err.(*ReturnSignal); ok {
		return interp.runtimeError(decl.Pos(), "return statement outside of function or block")
	}
	if ts, ok := err.(*ThrowSignal); ok {
		return &RuntimeError{
			Pos:     ts.Pos,
			Message: fmt.Sprintf("uncaught exception: %s", ts.Value.String()),
			Stack:   ts.Stack,
		}
	}
	return err
}

// Run executes a parsed program by evaluating each top-level declaration.
func (interp *Interpreter) Run(prog *parser.Program) error {
	for _, decl := range prog.Decls {
		if err := interp.execDecl(decl, interp.globals); err != nil {
			if _, ok := err.(*ReturnSignal); ok {
				return &RuntimeError{
					Pos:     decl.Pos(),
					Message: "return statement outside of function or block",
				}
			}
			if ts, ok := err.(*ThrowSignal); ok {
				return &RuntimeError{
					Pos:     ts.Pos,
					Message: fmt.Sprintf("uncaught exception: %s", ts.Value.String()),
					Stack:   ts.Stack,
				}
			}
			return err
		}
	}
	return nil
}

// isTruthy returns whether a runtime Object is considered truthy.
// Only NtNil and NtBool{false} are falsy; everything else is truthy.
func isTruthy(obj runtime.Object) bool {
	switch v := obj.(type) {
	case *runtime.NtNil:
		return false
	case *runtime.NtBool:
		return v.Value
	default:
		return true
	}
}

// execBody executes a list of statements, catching ReturnSignal as a local
// return. Returns the value of the last ExprStmt, or NtNilValue if the body
// is empty or the last statement is not an expression.
func (interp *Interpreter) execBody(stmts []parser.Stmt, env *runtime.Env) (runtime.Object, error) {
	var lastVal runtime.Object = runtime.NtNilValue
	for _, stmt := range stmts {
		if es, ok := stmt.(*parser.ExprStmt); ok {
			val, err := interp.eval(es.Expr, env)
			if err != nil {
				return nil, err
			}
			lastVal = val
			continue
		}
		if err := interp.execStmt(stmt, env); err != nil {
			if ret, ok := err.(*ReturnSignal); ok {
				return ret.Value, nil
			}
			return nil, err
		}
		lastVal = runtime.NtNilValue
	}
	return lastVal, nil
}
