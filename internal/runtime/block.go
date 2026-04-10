package runtime

import "fmt"

// NtBlock is a closure that captures its enclosing Env.
type NtBlock struct {
	Params  []string
	Source  string
	Fn      func(args []Object, closureEnv *Env) (Object, error)
	Closure *Env
}

// NewBlock creates a new NtBlock with the given params, body function, and closure env.
func NewBlock(params []string, fn func(args []Object, closureEnv *Env) (Object, error), closure *Env) *NtBlock {
	return &NtBlock{
		Params:  params,
		Fn:      fn,
		Closure: closure,
	}
}

func (b *NtBlock) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("block", b, sel, args, func(target string) bool {
		return supportsSelector(target, "call", "toString")
	}); handled {
		return result, err
	}

	if sel == "call" {
		return b.Fn(args, b.Closure)
	}
	if sel == "toString" {
		return NewString(b.String()), nil
	}
	return nil, fmt.Errorf("block does not understand %q", sel)
}

func (b *NtBlock) Class() *NtClass { return nil }

func (b *NtBlock) String() string { return "<block>" }

// NtBuiltinFunc wraps a Go function as an Object.
type NtBuiltinFunc struct {
	Name string
	Fn   func(args []Object) (Object, error)
}

// NewBuiltinFunc creates a new NtBuiltinFunc with the given name and function.
func NewBuiltinFunc(name string, fn func(args []Object) (Object, error)) *NtBuiltinFunc {
	return &NtBuiltinFunc{
		Name: name,
		Fn:   fn,
	}
}

func (f *NtBuiltinFunc) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend(f.Name, f, sel, args, func(target string) bool {
		return supportsSelector(target, "call", "toString")
	}); handled {
		return result, err
	}

	if sel == "call" {
		return f.Fn(args)
	}
	if sel == "toString" {
		return NewString(f.String()), nil
	}
	return nil, fmt.Errorf("%s does not understand %q", f.Name, sel)
}

func (f *NtBuiltinFunc) Class() *NtClass { return nil }

func (f *NtBuiltinFunc) String() string {
	return fmt.Sprintf("<builtin:%s>", f.Name)
}
