package runtime

import (
	"fmt"
	"io"
	"math"
)

// RegisterBuiltins defines the built-in functions (print, println) in the given
// environment, writing their output to w.
func RegisterBuiltins(env *Env, w io.Writer) {
	env.Define("print", NewBuiltinFunc("print", func(args []Object) (Object, error) {
		for _, arg := range args {
			_, err := fmt.Fprint(w, arg.String())
			if err != nil {
				return nil, fmt.Errorf("print: %w", err)
			}
		}
		return NtNilValue, nil
	}), false)

	env.Define("println", NewBuiltinFunc("println", func(args []Object) (Object, error) {
		for _, arg := range args {
			_, err := fmt.Fprint(w, arg.String())
			if err != nil {
				return nil, fmt.Errorf("println: %w", err)
			}
		}
		_, err := fmt.Fprint(w, "\n")
		if err != nil {
			return nil, fmt.Errorf("println: %w", err)
		}
		return NtNilValue, nil
	}), false)

	mathMod := NewModule("Math")
	mathMod.Define("pi", NewFloat(3.141592653589793))
	mathMod.Define("e", NewFloat(2.718281828459045))
	mathMod.Define("floor", NewBuiltinFunc("Math.floor", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.floor expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.floor expects NtFloat, got %T", args[0])
		}
		return NewInteger(int64(math.Floor(f.Value))), nil
	}))
	mathMod.Define("ceil", NewBuiltinFunc("Math.ceil", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.ceil expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.ceil expects NtFloat, got %T", args[0])
		}
		return NewInteger(int64(math.Ceil(f.Value))), nil
	}))
	mathMod.Define("round", NewBuiltinFunc("Math.round", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.round expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.round expects NtFloat, got %T", args[0])
		}
		return NewInteger(int64(math.Round(f.Value))), nil
	}))
	env.Define("Math", mathMod, false)
}
