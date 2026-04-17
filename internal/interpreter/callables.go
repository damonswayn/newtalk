package interpreter

import (
	"fmt"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

func (interp *Interpreter) newFunction(
	selector string,
	definingEnv *runtime.Env,
	params []parser.Param,
	body []parser.Stmt,
	declPos lexer.Position,
) *runtime.NtBuiltinFunc {
	return runtime.NewBuiltinFunc(selector, func(args []runtime.Object) (runtime.Object, error) {
		return interp.invokeCallable(selector, declPos, definingEnv, runtime.NtNilValue, params, body, args)
	})
}

func (interp *Interpreter) newMethod(
	selector string,
	source string,
	frameName string,
	definingEnv *runtime.Env,
	params []parser.Param,
	body []parser.Stmt,
	declPos lexer.Position,
) *runtime.NtMethod {
	return &runtime.NtMethod{
		Name:       selector,
		Source:     source,
		ParamCount: len(params),
		Builtins:   runtime.BuiltinsFromEnv(definingEnv),
		Fn: func(self runtime.Object, args []runtime.Object) (runtime.Object, error) {
			return interp.invokeCallable(frameName, declPos, definingEnv, self, params, body, args)
		},
	}
}

func (interp *Interpreter) invokeCallable(
	frameName string,
	declPos lexer.Position,
	definingEnv *runtime.Env,
	self runtime.Object,
	params []parser.Param,
	body []parser.Stmt,
	args []runtime.Object,
) (runtime.Object, error) {
	return interp.invokeCallableWithBindings(frameName, declPos, definingEnv, body, func(childEnv *runtime.Env) error {
		childEnv.Define("self", self, false)
		return interp.bindParams(childEnv, params, args)
	})
}

func (interp *Interpreter) invokeCallableWithBindings(
	frameName string,
	declPos lexer.Position,
	definingEnv *runtime.Env,
	body []parser.Stmt,
	bind func(*runtime.Env) error,
) (runtime.Object, error) {
	interp.tracef("call", "call %s at %s", frameName, declPos)
	childEnv := runtime.NewEnv(definingEnv)
	if pushErr := interp.pushFrame(frameName, declPos, childEnv); pushErr != nil {
		return nil, pushErr
	}
	defer interp.popFrame()

	if bind != nil {
		if err := bind(childEnv); err != nil {
			return nil, err
		}
	}

	result, err := interp.execBody(body, childEnv)
	if err != nil {
		if tc, ok := err.(*TailCallSignal); ok {
			if interp.inTrampoline {
				// Already inside a trampoline higher in the call chain.
				// Propagate the signal so the owning trampoline can bounce.
				return nil, err
			}
			// We own the trampoline. Each bounce pushes and pops its own
			// frame inside tc.Callable, so stack depth stays bounded without
			// touching the current frame. The deferred popFrame above still
			// fires on exit, which keeps the caller's frame intact.
			interp.inTrampoline = true
			for {
				result, err = tc.Callable(tc.Args)
				if err == nil {
					interp.inTrampoline = false
					return result, nil
				}
				tc2, ok := err.(*TailCallSignal)
				if !ok {
					interp.inTrampoline = false
					break
				}
				tc = tc2
			}
		}
		if re, ok := err.(*RuntimeError); ok && re.Stack == nil {
			re.Stack = interp.snapshotStack()
		}
	}
	return result, err
}

func (interp *Interpreter) bindParams(env *runtime.Env, params []parser.Param, args []runtime.Object) error {
	for i, param := range params {
		if i < len(args) {
			env.Define(param.Name, args[i], false)
			continue
		}
		if param.Default != nil {
			defVal, err := interp.eval(param.Default, env)
			if err != nil {
				return err
			}
			env.Define(param.Name, defVal, false)
			continue
		}
		env.Define(param.Name, runtime.NtNilValue, false)
	}
	return nil
}

func blockParams(params []string) []parser.Param {
	if len(params) == 0 {
		return nil
	}

	callParams := make([]parser.Param, 0, len(params))
	for _, name := range params {
		callParams = append(callParams, parser.Param{Name: name})
	}
	return callParams
}

func (interp *Interpreter) rebuildMethod(source string, env *runtime.Env) (*runtime.NtMethod, error) {
	wrapped := "class __reload__ { " + source + " }"
	tokens, err := lexer.TokenizeFile("<reload>", wrapped)
	if err != nil {
		return nil, fmt.Errorf("tokenize method source: %w", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		return nil, fmt.Errorf("parse method source: %w", errs[0])
	}
	if len(prog.Decls) == 0 {
		return nil, fmt.Errorf("no declarations in method source")
	}

	cls, ok := prog.Decls[0].(*parser.ClassDecl)
	if !ok || len(cls.Methods) == 0 {
		return nil, fmt.Errorf("could not extract method from source: %q", source)
	}

	md := &cls.Methods[0]
	methodEnv := env
	if methodEnv == nil {
		methodEnv = interp.globals
	}

	return interp.newMethod(
		md.Selector,
		source,
		"__reload__."+md.Selector,
		methodEnv,
		md.Params,
		md.Body,
		md.Pos(),
	), nil
}
