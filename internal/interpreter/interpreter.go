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
func New(w io.Writer) *Interpreter {
	env := runtime.NewEnv(nil)
	runtime.RegisterBuiltins(env, w)
	return &Interpreter{globals: env, output: w}
}

// Globals returns the top-level environment, primarily for testing.
func (interp *Interpreter) Globals() *runtime.Env {
	return interp.globals
}

// Run executes a parsed program by evaluating each top-level declaration.
func (interp *Interpreter) Run(prog *parser.Program) error {
	for _, decl := range prog.Decls {
		if err := interp.execDecl(decl, interp.globals); err != nil {
			return err
		}
	}
	return nil
}

// eval evaluates an expression node and returns the resulting runtime Object.
func (interp *Interpreter) eval(expr parser.Expr, env *runtime.Env) (runtime.Object, error) {
	switch node := expr.(type) {
	case *parser.IntLit:
		return runtime.NewInteger(node.Value), nil

	case *parser.FloatLit:
		return runtime.NewFloat(node.Value), nil

	case *parser.StringLit:
		return runtime.NewString(node.Value), nil

	case *parser.BoolLit:
		return runtime.NewBool(node.Value), nil

	case *parser.NilLit:
		return runtime.NtNilValue, nil

	case *parser.SymbolLit:
		return runtime.NewSymbol(node.Name), nil

	case *parser.Ident:
		val, err := env.Get(node.Name)
		if err != nil {
			return nil, &RuntimeError{Pos: node.Pos(), Message: err.Error()}
		}
		return val, nil

	case *parser.SelfExpr:
		val, err := env.Get("self")
		if err != nil {
			return nil, &RuntimeError{Pos: node.Pos(), Message: err.Error()}
		}
		return val, nil

	case *parser.ParenExpr:
		return interp.eval(node.Inner, env)

	case *parser.RangeLit:
		startObj, err := interp.eval(node.Start, env)
		if err != nil {
			return nil, err
		}
		endObj, err := interp.eval(node.End, env)
		if err != nil {
			return nil, err
		}
		startInt, ok := startObj.(*runtime.NtInteger)
		if !ok {
			return nil, &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("range start must be an integer, got %T", startObj),
			}
		}
		endInt, ok := endObj.(*runtime.NtInteger)
		if !ok {
			return nil, &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("range end must be an integer, got %T", endObj),
			}
		}
		return runtime.NewRange(startInt.Value, endInt.Value), nil

	case *parser.BinaryExpr:
		left, err := interp.eval(node.Left, env)
		if err != nil {
			return nil, err
		}
		right, err := interp.eval(node.Right, env)
		if err != nil {
			return nil, err
		}
		result, sendErr := left.Send(node.Op, []runtime.Object{right})
		if sendErr != nil {
			return nil, &RuntimeError{Pos: node.Pos(), Message: sendErr.Error()}
		}
		return result, nil

	case *parser.UnaryExpr:
		operand, err := interp.eval(node.Operand, env)
		if err != nil {
			return nil, err
		}
		switch node.Op {
		case "!":
			result, sendErr := operand.Send("!", nil)
			if sendErr != nil {
				return nil, &RuntimeError{Pos: node.Pos(), Message: sendErr.Error()}
			}
			return result, nil
		case "-":
			switch v := operand.(type) {
			case *runtime.NtInteger:
				return runtime.NewInteger(-v.Value), nil
			case *runtime.NtFloat:
				return runtime.NewFloat(-v.Value), nil
			default:
				return nil, &RuntimeError{
					Pos:     node.Pos(),
					Message: fmt.Sprintf("unary '-' not supported on %T", operand),
				}
			}
		default:
			return nil, &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("unknown unary operator %q", node.Op),
			}
		}

	default:
		return nil, &RuntimeError{
			Pos:     expr.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", expr),
		}
	}
}

// execDecl executes a top-level declaration.
func (interp *Interpreter) execDecl(decl parser.Decl, env *runtime.Env) error {
	switch node := decl.(type) {
	case *parser.LetDecl:
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		env.Define(node.Name, val, false)
		return nil

	case *parser.VarDecl:
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		env.Define(node.Name, val, true)
		return nil

	case *parser.MethodDecl:
		return &RuntimeError{Pos: node.Pos(), Message: "not yet implemented: *parser.MethodDecl"}

	case *parser.ClassDecl:
		return &RuntimeError{Pos: node.Pos(), Message: "not yet implemented: *parser.ClassDecl"}

	case *parser.TraitDecl:
		return &RuntimeError{Pos: node.Pos(), Message: "trait declarations not yet supported"}

	case *parser.ModuleDecl:
		return &RuntimeError{Pos: node.Pos(), Message: "module declarations not yet supported"}

	case *parser.ImportDecl:
		return &RuntimeError{Pos: node.Pos(), Message: "import not yet supported"}

	case *parser.ExportDecl:
		return &RuntimeError{Pos: node.Pos(), Message: "export not yet supported"}

	default:
		return &RuntimeError{
			Pos:     decl.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", decl),
		}
	}
}

// execStmt executes a statement node.
func (interp *Interpreter) execStmt(stmt parser.Stmt, env *runtime.Env) error {
	switch node := stmt.(type) {
	case *parser.LetDecl:
		return interp.execDecl(node, env)

	case *parser.VarDecl:
		return interp.execDecl(node, env)

	case *parser.ExprStmt:
		_, err := interp.eval(node.Expr, env)
		return err

	default:
		return &RuntimeError{
			Pos:     stmt.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", stmt),
		}
	}
}
