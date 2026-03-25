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
		// Short-circuit && and ||: only evaluate right side if needed.
		if node.Op == "&&" {
			if !isTruthy(left) {
				return runtime.NtFalse, nil
			}
			right, err := interp.eval(node.Right, env)
			if err != nil {
				return nil, err
			}
			return runtime.NewBool(isTruthy(right)), nil
		}
		if node.Op == "||" {
			if isTruthy(left) {
				return runtime.NtTrue, nil
			}
			right, err := interp.eval(node.Right, env)
			if err != nil {
				return nil, err
			}
			return runtime.NewBool(isTruthy(right)), nil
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

	case *parser.ArrayLit:
		elements := make([]runtime.Object, len(node.Elements))
		for i, elemExpr := range node.Elements {
			val, err := interp.eval(elemExpr, env)
			if err != nil {
				return nil, err
			}
			elements[i] = val
		}
		return runtime.NewArray(elements), nil

	case *parser.DictLit:
		entries := make([]runtime.NtDictEntry, len(node.Entries))
		for i, entry := range node.Entries {
			key, err := interp.eval(entry.Key, env)
			if err != nil {
				return nil, err
			}
			val, err := interp.eval(entry.Value, env)
			if err != nil {
				return nil, err
			}
			entries[i] = runtime.NtDictEntry{Key: key, Value: val}
		}
		return runtime.NewDict(entries), nil

	case *parser.BlockLit:
		return interp.evalBlock(node, env), nil

	case *parser.MessageSend:
		return interp.evalMessageSend(node, env)

	case *parser.MatchExpr:
		return interp.evalMatch(node, env)

	default:
		return nil, &RuntimeError{
			Pos:     expr.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", expr),
		}
	}
}

// evalBlock creates an NtBlock from a BlockLit AST node, capturing the current env.
func (interp *Interpreter) evalBlock(node *parser.BlockLit, env *runtime.Env) *runtime.NtBlock {
	params := node.Params
	body := node.Body
	return runtime.NewBlock(params, func(args []runtime.Object, closureEnv *runtime.Env) (runtime.Object, error) {
		childEnv := runtime.NewEnv(closureEnv)
		for i, param := range params {
			if i < len(args) {
				childEnv.Define(param, args[i], false)
			} else {
				childEnv.Define(param, runtime.NtNilValue, false)
			}
		}
		return interp.execBody(body, childEnv)
	}, env)
}

// evalMessageSend handles both freestanding calls (Receiver==nil) and dot-syntax calls.
func (interp *Interpreter) evalMessageSend(node *parser.MessageSend, env *runtime.Env) (runtime.Object, error) {
	// Evaluate all arguments
	args := make([]runtime.Object, len(node.Args))
	for i, argExpr := range node.Args {
		val, err := interp.eval(argExpr, env)
		if err != nil {
			return nil, err
		}
		args[i] = val
	}

	if node.Receiver == nil {
		// Freestanding call: look up the selector in env
		obj, err := env.Get(node.Selector)
		if err != nil {
			return nil, &RuntimeError{Pos: node.Pos(), Message: err.Error()}
		}
		result, sendErr := obj.Send("call", args)
		if sendErr != nil {
			return nil, &RuntimeError{Pos: node.Pos(), Message: sendErr.Error()}
		}
		return result, nil
	}

	// Dot-syntax: eval receiver, then send selector
	receiver, err := interp.eval(node.Receiver, env)
	if err != nil {
		return nil, err
	}
	result, sendErr := receiver.Send(node.Selector, args)
	if sendErr != nil {
		return nil, &RuntimeError{Pos: node.Pos(), Message: sendErr.Error()}
	}
	return result, nil
}

// evalMatch evaluates a match expression by comparing the subject against each case.
func (interp *Interpreter) evalMatch(node *parser.MatchExpr, env *runtime.Env) (runtime.Object, error) {
	subject, err := interp.eval(node.Subject, env)
	if err != nil {
		return nil, err
	}

	for _, mc := range node.Cases {
		if mc.Pattern != nil {
			pattern, err := interp.eval(mc.Pattern, env)
			if err != nil {
				return nil, err
			}
			result, sendErr := subject.Send("==", []runtime.Object{pattern})
			if sendErr != nil {
				return nil, &RuntimeError{Pos: node.Pos(), Message: sendErr.Error()}
			}
			boolResult, ok := result.(*runtime.NtBool)
			if !ok || !boolResult.Value {
				continue
			}
			return interp.execBody(mc.Body, env)
		}

		if mc.Binding != "" {
			childEnv := runtime.NewEnv(env)
			childEnv.Define(mc.Binding, subject, false)
			return interp.execBody(mc.Body, childEnv)
		}
	}

	if len(node.ElseBody) > 0 {
		return interp.execBody(node.ElseBody, env)
	}

	return runtime.NtNilValue, nil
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

// execDecl executes a top-level declaration.
func (interp *Interpreter) execDecl(decl parser.Decl, env *runtime.Env) error {
	switch node := decl.(type) {
	case *parser.LetDecl:
		if env.IsDefined(node.Name) {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("variable %q already defined in this scope", node.Name)}
		}
		// Recursive block fix: define a placeholder first so the block
		// can reference itself via the variable name, then overwrite.
		if _, isBlock := node.Value.(*parser.BlockLit); isBlock {
			env.Define(node.Name, runtime.NtNilValue, false)
			val, err := interp.eval(node.Value, env)
			if err != nil {
				return err
			}
			env.Define(node.Name, val, false) // overwrite placeholder
			return nil
		}
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		env.Define(node.Name, val, false)
		return nil

	case *parser.VarDecl:
		if env.IsDefined(node.Name) {
			return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("variable %q already defined in this scope", node.Name)}
		}
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		env.Define(node.Name, val, true)
		return nil

	case *parser.MethodDecl:
		params := node.Params
		body := node.Body
		definingEnv := env
		fn := runtime.NewBuiltinFunc(node.Selector, func(args []runtime.Object) (runtime.Object, error) {
			childEnv := runtime.NewEnv(definingEnv)
			childEnv.Define("self", runtime.NtNilValue, false)
			for i, param := range params {
				if i < len(args) {
					childEnv.Define(param.Name, args[i], false)
				} else {
					childEnv.Define(param.Name, runtime.NtNilValue, false)
				}
			}
			return interp.execBody(body, childEnv)
		})
		env.Define(node.Selector, fn, false)
		return nil

	case *parser.StmtDecl:
		return interp.execStmt(node.Stmt, env)

	case *parser.ClassDecl:
		// Resolve superclass if specified.
		var super *runtime.NtClass
		if node.Superclass != "" {
			superVal, err := env.Get(node.Superclass)
			if err != nil {
				return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("unknown superclass %q", node.Superclass)}
			}
			var ok bool
			super, ok = superVal.(*runtime.NtClass)
			if !ok {
				return &RuntimeError{Pos: node.Pos(), Message: fmt.Sprintf("%q is not a class", node.Superclass)}
			}
		}

		// Create metaclass and class. If there's a superclass, the metaclass
		// inherits from the superclass's metaclass so class-side methods
		// (like constructors) are inherited.
		var superMeta *runtime.NtClass
		if super != nil {
			superMeta = super.MetaClass
		}
		meta := runtime.NewClass(node.Name+" metaclass", superMeta, nil)
		cls := runtime.NewClass(node.Name, super, meta)

		// Add built-in alloc method to metaclass.
		meta.Define("alloc", &runtime.NtMethod{
			Name: "alloc",
			Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
				return runtime.NewInstance(cls), nil
			},
		})

		// Register user-defined methods.
		definingEnv := env
		for i := range node.Methods {
			md := &node.Methods[i]
			methodParams := md.Params
			methodBody := md.Body

			ntMethod := &runtime.NtMethod{
				Name: md.Selector,
				Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
					childEnv := runtime.NewEnv(definingEnv)
					childEnv.Define("self", self, false)
					for j, param := range methodParams {
						if j < len(args) {
							childEnv.Define(param.Name, args[j], false)
						} else {
							childEnv.Define(param.Name, runtime.NtNilValue, false)
						}
					}
					return interp.execBody(methodBody, childEnv)
				},
			}

			if md.IsClassFunc {
				meta.Define(md.Selector, ntMethod)
			} else {
				cls.Define(md.Selector, ntMethod)
			}
		}

		// Register the class in the environment.
		env.Define(node.Name, cls, false)
		return nil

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

	case *parser.IfStmt:
		condVal, err := interp.eval(node.Condition, env)
		if err != nil {
			return err
		}
		if isTruthy(condVal) {
			childEnv := runtime.NewEnv(env)
			for _, s := range node.Then {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		} else {
			childEnv := runtime.NewEnv(env)
			for _, s := range node.Else {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		}
		return nil

	case *parser.WhileStmt:
		for {
			condVal, err := interp.eval(node.Condition, env)
			if err != nil {
				return err
			}
			if !isTruthy(condVal) {
				break
			}
			childEnv := runtime.NewEnv(env)
			for _, s := range node.Body {
				if err := interp.execStmt(s, childEnv); err != nil {
					return err
				}
			}
		}
		return nil

	case *parser.ForStmt:
		collVal, err := interp.eval(node.Collection, env)
		if err != nil {
			return err
		}
		switch coll := collVal.(type) {
		case *runtime.NtArray:
			for _, elem := range coll.Elements {
				childEnv := runtime.NewEnv(env)
				childEnv.Define(node.VarName, elem, false)
				for _, s := range node.Body {
					if err := interp.execStmt(s, childEnv); err != nil {
						return err
					}
				}
			}
		case *runtime.NtRange:
			for i := coll.Start; i < coll.End; i++ {
				childEnv := runtime.NewEnv(env)
				childEnv.Define(node.VarName, runtime.NewInteger(i), false)
				for _, s := range node.Body {
					if err := interp.execStmt(s, childEnv); err != nil {
						return err
					}
				}
			}
		default:
			return &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("for-in requires an array or range, got %T", collVal),
			}
		}
		return nil

	case *parser.ReturnStmt:
		if node.Value == nil {
			return &ReturnSignal{Value: runtime.NtNilValue}
		}
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		return &ReturnSignal{Value: val}

	case *parser.AssignStmt:
		val, err := interp.eval(node.Value, env)
		if err != nil {
			return err
		}
		switch target := node.Target.(type) {
		case *parser.Ident:
			if setErr := env.Set(target.Name, val); setErr != nil {
				return &RuntimeError{Pos: node.Pos(), Message: setErr.Error()}
			}
			return nil
		case *parser.MessageSend:
			receiver, err := interp.eval(target.Receiver, env)
			if err != nil {
				return err
			}
			inst, ok := receiver.(*runtime.NtInstance)
			if !ok {
				return &RuntimeError{Pos: node.Pos(), Message: "can only assign fields on instances"}
			}
			inst.Fields[target.Selector] = val
			return nil
		default:
			return &RuntimeError{
				Pos:     node.Pos(),
				Message: fmt.Sprintf("invalid assignment target: %T", node.Target),
			}
		}

	default:
		return &RuntimeError{
			Pos:     stmt.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", stmt),
		}
	}
}
