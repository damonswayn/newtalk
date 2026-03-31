package runtime

import (
	"bufio"
	"fmt"
	"io"
	gomath "math"
	"math/rand"
	"os"
	"time"
)

// RegisterBuiltins defines the built-in functions (print, println) in the given
// environment, writing their output to w.
func RegisterBuiltins(env *Env, w io.Writer, r io.Reader) {
	InitBuiltinClasses()
	env.Define("Integer", IntegerClass, false)
	env.Define("Float", FloatClass, false)
	env.Define("Array", ArrayClass, false)
	env.Define("Range", RangeClass, false)

	ArrayClass.Define("iterator", &NtMethod{
		Name: "iterator",
		Fn: func(self Object, args []Object) (Object, error) {
			arr := self.(*NtArray)
			return NewArrayIterator(arr.Elements), nil
		},
	})

	RangeClass.Define("iterator", &NtMethod{
		Name: "iterator",
		Fn: func(self Object, args []Object) (Object, error) {
			r := self.(*NtRange)
			return NewRangeIterator(r.Start, r.End), nil
		},
	})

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
		return NewInteger(int64(gomath.Floor(f.Value))), nil
	}))
	mathMod.Define("ceil", NewBuiltinFunc("Math.ceil", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.ceil expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.ceil expects NtFloat, got %T", args[0])
		}
		return NewInteger(int64(gomath.Ceil(f.Value))), nil
	}))
	mathMod.Define("round", NewBuiltinFunc("Math.round", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.round expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.round expects NtFloat, got %T", args[0])
		}
		return NewInteger(int64(gomath.Round(f.Value))), nil
	}))
	mathMod.Define("random", NewBuiltinFunc("Math.random", func(args []Object) (Object, error) {
		return NewFloat(rand.Float64()), nil
	}))
	mathMod.Define("abs", NewBuiltinFunc("Math.abs", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.abs expects 1 argument")
		}
		switch v := args[0].(type) {
		case *NtInteger:
			if v.Value < 0 {
				return NewInteger(-v.Value), nil
			}
			return v, nil
		case *NtFloat:
			return NewFloat(gomath.Abs(v.Value)), nil
		default:
			return nil, fmt.Errorf("Math.abs expects a number, got %T", args[0])
		}
	}))
	mathMod.Define("min", NewBuiltinFunc("Math.min", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Math.min expects 2 arguments")
		}
		switch a := args[0].(type) {
		case *NtInteger:
			b, ok := args[1].(*NtInteger)
			if !ok {
				return nil, fmt.Errorf("Math.min: both arguments must be the same type")
			}
			if a.Value < b.Value {
				return a, nil
			}
			return b, nil
		case *NtFloat:
			b, ok := args[1].(*NtFloat)
			if !ok {
				return nil, fmt.Errorf("Math.min: both arguments must be the same type")
			}
			return NewFloat(gomath.Min(a.Value, b.Value)), nil
		default:
			return nil, fmt.Errorf("Math.min expects numbers")
		}
	}))
	mathMod.Define("max", NewBuiltinFunc("Math.max", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Math.max expects 2 arguments")
		}
		switch a := args[0].(type) {
		case *NtInteger:
			b, ok := args[1].(*NtInteger)
			if !ok {
				return nil, fmt.Errorf("Math.max: both arguments must be the same type")
			}
			if a.Value > b.Value {
				return a, nil
			}
			return b, nil
		case *NtFloat:
			b, ok := args[1].(*NtFloat)
			if !ok {
				return nil, fmt.Errorf("Math.max: both arguments must be the same type")
			}
			return NewFloat(gomath.Max(a.Value, b.Value)), nil
		default:
			return nil, fmt.Errorf("Math.max expects numbers")
		}
	}))
	mathMod.Define("pow", NewBuiltinFunc("Math.pow", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Math.pow expects 2 arguments")
		}
		var base, exp float64
		switch v := args[0].(type) {
		case *NtInteger:
			base = float64(v.Value)
		case *NtFloat:
			base = v.Value
		default:
			return nil, fmt.Errorf("Math.pow expects numbers")
		}
		switch v := args[1].(type) {
		case *NtInteger:
			exp = float64(v.Value)
		case *NtFloat:
			exp = v.Value
		default:
			return nil, fmt.Errorf("Math.pow expects numbers")
		}
		return NewFloat(gomath.Pow(base, exp)), nil
	}))
	env.Define("Math", mathMod, false)

	// FileStream class
	env.Define("FileStream", NewFileStreamClass(), false)

	// readLine reads a line from the reader (stdin in production)
	scanner := bufio.NewScanner(r)
	env.Define("readLine", NewBuiltinFunc("readLine", func(args []Object) (Object, error) {
		if scanner.Scan() {
			return NewString(scanner.Text()), nil
		}
		return NtNilValue, nil
	}), false)

	// exit terminates the process
	env.Define("exit", NewBuiltinFunc("exit", func(args []Object) (Object, error) {
		code := 0
		if len(args) > 0 {
			if intArg, ok := args[0].(*NtInteger); ok {
				code = int(intArg.Value)
			}
		}
		os.Exit(code)
		return NtNilValue, nil
	}), false)

	// clock returns current time as seconds since Unix epoch
	env.Define("clock", NewBuiltinFunc("clock", func(args []Object) (Object, error) {
		return NewFloat(float64(time.Now().UnixNano()) / 1e9), nil
	}), false)
}
