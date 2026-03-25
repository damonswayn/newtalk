package interpreter

import (
	"fmt"
	"io"

	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// Interpreter walks the AST and evaluates the program.
type Interpreter struct {
	globals *runtime.Env
	output  io.Writer
}

// New creates a new Interpreter with built-in functions registered.
func New(w io.Writer, r io.Reader) *Interpreter {
	env := runtime.NewEnv(nil)
	runtime.RegisterBuiltins(env, w, r)
	interp := &Interpreter{globals: env, output: w}
	if err := interp.loadStdlib(); err != nil {
		panic(fmt.Sprintf("failed to load stdlib: %v", err))
	}
	return interp
}

// Globals returns the top-level environment, primarily for testing.
func (interp *Interpreter) Globals() *runtime.Env {
	return interp.globals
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
