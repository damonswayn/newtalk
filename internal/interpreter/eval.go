package interpreter

import (
	"fmt"
	"strings"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// eval evaluates an expression node and returns the resulting runtime Object.
func (interp *Interpreter) eval(expr parser.Expr, env *runtime.Env) (runtime.Object, error) {
	switch node := expr.(type) {
	case *parser.IntLit:
		return interp.builtins.NewInteger(node.Value), nil

	case *parser.FloatLit:
		return interp.builtins.NewFloat(node.Value), nil

	case *parser.StringLit:
		return interp.builtins.NewString(node.Value), nil

	case *parser.InterpolatedString:
		return interp.evalInterpolatedString(node, env)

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
		return interp.evalRangeLiteral(node, env)

	case *parser.BinaryExpr:
		return interp.evalBinaryExpr(node, env)

	case *parser.UnaryExpr:
		return interp.evalUnaryExpr(node, env)

	case *parser.ArrayLit:
		return interp.evalArrayLiteral(node, env)

	case *parser.DictLit:
		return interp.evalDictLiteral(node, env)

	case *parser.BlockLit:
		return interp.evalBlock(node, env), nil

	case *parser.MessageSend:
		return interp.evalMessageSend(node, env)

	case *parser.MatchExpr:
		return interp.evalMatch(node, env)

	case *parser.SpawnExpr:
		return interp.evalSpawnExpr(node, env)

	case *parser.PipeExpr:
		return interp.evalPipeExpr(node, env)

	case *parser.AwaitExpr:
		return interp.evalAwaitExpr(node, env)

	default:
		return nil, &RuntimeError{
			Pos:     expr.Pos(),
			Message: fmt.Sprintf("not yet implemented: %T", expr),
		}
	}
}

func (interp *Interpreter) evalInterpolatedString(node *parser.InterpolatedString, env *runtime.Env) (runtime.Object, error) {
	var sb strings.Builder
	for _, part := range node.Parts {
		val, err := interp.eval(part, env)
		if err != nil {
			return nil, err
		}

		if s, ok := val.(*runtime.NtString); ok {
			sb.WriteString(s.Value)
			continue
		}

		strVal, sendErr := val.Send("toString", nil)
		if sendErr == nil {
			if s, ok := strVal.(*runtime.NtString); ok {
				sb.WriteString(s.Value)
				continue
			}
		}

		sb.WriteString(val.String())
	}

	return interp.builtins.NewString(sb.String()), nil
}

func (interp *Interpreter) evalRangeLiteral(node *parser.RangeLit, env *runtime.Env) (runtime.Object, error) {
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
		return nil, interp.runtimeError(node.Pos(), fmt.Sprintf("range start must be an integer, got %T", startObj))
	}

	endInt, ok := endObj.(*runtime.NtInteger)
	if !ok {
		return nil, interp.runtimeError(node.Pos(), fmt.Sprintf("range end must be an integer, got %T", endObj))
	}

	return interp.builtins.NewRange(startInt.Value, endInt.Value), nil
}

func (interp *Interpreter) evalBinaryExpr(node *parser.BinaryExpr, env *runtime.Env) (runtime.Object, error) {
	left, err := interp.eval(node.Left, env)
	if err != nil {
		return nil, err
	}

	switch node.Op {
	case "&&":
		if !isTruthy(left) {
			return runtime.NtFalse, nil
		}
		right, err := interp.eval(node.Right, env)
		if err != nil {
			return nil, err
		}
		return runtime.NewBool(isTruthy(right)), nil
	case "||":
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
		return nil, interp.runtimeError(node.Pos(), sendErr.Error())
	}

	return result, nil
}

func (interp *Interpreter) evalUnaryExpr(node *parser.UnaryExpr, env *runtime.Env) (runtime.Object, error) {
	operand, err := interp.eval(node.Operand, env)
	if err != nil {
		return nil, err
	}

	switch node.Op {
	case "!":
		result, sendErr := operand.Send("!", nil)
		if sendErr != nil {
			return nil, interp.runtimeError(node.Pos(), sendErr.Error())
		}
		return result, nil
	case "-":
		switch v := operand.(type) {
		case *runtime.NtInteger:
			return runtime.BuiltinsFor(v).NewInteger(-v.Value), nil
		case *runtime.NtFloat:
			return runtime.BuiltinsFor(v).NewFloat(-v.Value), nil
		default:
			return nil, interp.runtimeError(node.Pos(), fmt.Sprintf("unary '-' not supported on %T", operand))
		}
	default:
		return nil, interp.runtimeError(node.Pos(), fmt.Sprintf("unknown unary operator %q", node.Op))
	}
}

func (interp *Interpreter) evalArrayLiteral(node *parser.ArrayLit, env *runtime.Env) (runtime.Object, error) {
	elements := make([]runtime.Object, len(node.Elements))
	for i, elemExpr := range node.Elements {
		val, err := interp.eval(elemExpr, env)
		if err != nil {
			return nil, err
		}
		elements[i] = val
	}

	return interp.builtins.NewArray(elements), nil
}

func (interp *Interpreter) evalDictLiteral(node *parser.DictLit, env *runtime.Env) (runtime.Object, error) {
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

	return interp.builtins.NewDict(entries), nil
}

func (interp *Interpreter) evalSpawnExpr(node *parser.SpawnExpr, env *runtime.Env) (runtime.Object, error) {
	callable, err := interp.eval(node.Value, env)
	if err != nil {
		return nil, err
	}

	future := runtime.NewFuture()
	go func() {
		result, callErr := callable.Send("call", nil)
		if callErr != nil {
			future.Resolve(nil, callErr)
			return
		}
		future.Resolve(result, nil)
	}()

	return future, nil
}

func (interp *Interpreter) evalPipeExpr(node *parser.PipeExpr, env *runtime.Env) (runtime.Object, error) {
	left, err := interp.eval(node.Left, env)
	if err != nil {
		return nil, err
	}

	right, err := interp.eval(node.Right, env)
	if err != nil {
		return nil, err
	}

	result, callErr := right.Send("call", []runtime.Object{left})
	if callErr != nil {
		return nil, interp.wrapSendError(node.Pos(), callErr)
	}

	return result, nil
}

func (interp *Interpreter) evalAwaitExpr(node *parser.AwaitExpr, env *runtime.Env) (runtime.Object, error) {
	val, err := interp.eval(node.Value, env)
	if err != nil {
		return nil, err
	}

	future, ok := val.(*runtime.NtFuture)
	if !ok {
		return nil, interp.runtimeError(node.Pos(), fmt.Sprintf("await expects a future, got %T", val))
	}

	result, awaitErr := future.Await()
	if awaitErr == nil {
		return result, nil
	}

	if ts, ok := awaitErr.(*ThrowSignal); ok {
		return nil, &ThrowSignal{
			Value: ts.Value,
			Pos:   node.Pos(),
			Stack: ts.Stack,
		}
	}

	return nil, interp.runtimeError(node.Pos(), awaitErr.Error())
}

func (interp *Interpreter) wrapSendError(pos lexer.Position, err error) error {
	switch err.(type) {
	case *RuntimeError, *ThrowSignal, *ReturnSignal:
		return err
	default:
		return interp.runtimeError(pos, err.Error())
	}
}

// evalBlock creates an NtBlock from a BlockLit AST node, capturing the current env.
func (interp *Interpreter) evalBlock(node *parser.BlockLit, env *runtime.Env) *runtime.NtBlock {
	params := node.Params
	callParams := blockParams(params)
	body := node.Body
	blockPos := node.Pos()
	block := runtime.NewBlock(params, func(args []runtime.Object, closureEnv *runtime.Env) (runtime.Object, error) {
		return interp.invokeCallableWithBindings("<block>", blockPos, closureEnv, body, func(childEnv *runtime.Env) error {
			return interp.bindParams(childEnv, callParams, args)
		})
	}, env)
	block.Source = parser.PrintBlockLit(node)
	return block
}

// evalMessageSend handles both freestanding calls (Receiver==nil) and dot-syntax calls.
func (interp *Interpreter) evalMessageSend(node *parser.MessageSend, env *runtime.Env) (runtime.Object, error) {
	args := make([]runtime.Object, len(node.Args))
	for i, argExpr := range node.Args {
		val, err := interp.eval(argExpr, env)
		if err != nil {
			return nil, err
		}
		args[i] = val
	}

	if node.Receiver == nil {
		obj, err := env.Get(node.Selector)
		if err != nil {
			return nil, interp.runtimeError(node.Pos(), err.Error())
		}
		result, sendErr := obj.Send("call", args)
		if sendErr != nil {
			return nil, interp.wrapSendError(node.Pos(), sendErr)
		}
		return result, nil
	}

	receiver, err := interp.eval(node.Receiver, env)
	if err != nil {
		return nil, err
	}
	if node.NilSafe {
		if _, isNil := receiver.(*runtime.NtNil); isNil {
			return runtime.NtNilValue, nil
		}
	}
	var result runtime.Object
	var sendErr error
	// When the receiver is a module and the call used explicit parentheses,
	// use Call so that zero-arg functions are invoked rather than returned.
	if mod, ok := receiver.(*runtime.NtModule); ok && node.HasParens {
		result, sendErr = mod.Call(node.Selector, args)
	} else {
		result, sendErr = receiver.Send(node.Selector, args)
	}
	if sendErr != nil {
		return nil, interp.wrapSendError(node.Pos(), sendErr)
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
