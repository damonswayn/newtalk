package runtime

import (
	"bufio"
	"fmt"
	"io"
	"math"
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
