package runtime

import (
	"strings"
	"testing"
)

func TestBlockCall(t *testing.T) {
	// Block that adds two integer arguments.
	blk := NewBlock(
		[]string{"a", "b"},
		func(args []Object, closureEnv *Env) (Object, error) {
			a := args[0].(*NtInteger)
			b := args[1].(*NtInteger)
			return NewInteger(a.Value + b.Value), nil
		},
		NewEnv(nil),
	)

	result, err := blk.Send("call", []Object{NewInteger(3), NewInteger(7)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 10 {
		t.Errorf("expected 10, got %d", intResult.Value)
	}
}

func TestBlockClosure(t *testing.T) {
	// The block's closure captures a variable from the enclosing env.
	outer := NewEnv(nil)
	outer.Define("factor", NewInteger(5), false)

	blk := NewBlock(
		[]string{"x"},
		func(args []Object, closureEnv *Env) (Object, error) {
			factorObj, err := closureEnv.Get("factor")
			if err != nil {
				return nil, err
			}
			factor := factorObj.(*NtInteger)
			x := args[0].(*NtInteger)
			return NewInteger(x.Value * factor.Value), nil
		},
		outer,
	)

	result, err := blk.Send("call", []Object{NewInteger(4)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 20 {
		t.Errorf("expected 20, got %d", intResult.Value)
	}
}

func TestBlockUnknownMessage(t *testing.T) {
	blk := NewBlock(
		nil,
		func(args []Object, closureEnv *Env) (Object, error) {
			return NtNilValue, nil
		},
		NewEnv(nil),
	)

	_, err := blk.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on block, got nil")
	}
	if !strings.Contains(err.Error(), "block does not understand") {
		t.Errorf("expected 'block does not understand' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected 'bogus' in error, got: %v", err)
	}
}

func TestBlockString(t *testing.T) {
	blk := NewBlock(
		nil,
		func(args []Object, closureEnv *Env) (Object, error) {
			return NtNilValue, nil
		},
		NewEnv(nil),
	)

	got := blk.String()
	if got != "<block>" {
		t.Errorf("expected \"<block>\", got %q", got)
	}
}

func TestBlockClassReturnsNil(t *testing.T) {
	blk := NewBlock(
		nil,
		func(args []Object, closureEnv *Env) (Object, error) {
			return NtNilValue, nil
		},
		NewEnv(nil),
	)

	if blk.Class() != nil {
		t.Error("expected block Class() to return nil")
	}
}

func TestBuiltinFuncCall(t *testing.T) {
	fn := NewBuiltinFunc("add", func(args []Object) (Object, error) {
		a := args[0].(*NtInteger)
		b := args[1].(*NtInteger)
		return NewInteger(a.Value + b.Value), nil
	})

	result, err := fn.Send("call", []Object{NewInteger(11), NewInteger(22)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 33 {
		t.Errorf("expected 33, got %d", intResult.Value)
	}
}

func TestBuiltinFuncUnknownMessage(t *testing.T) {
	fn := NewBuiltinFunc("add", func(args []Object) (Object, error) {
		return NtNilValue, nil
	})

	_, err := fn.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on builtin func, got nil")
	}
	if !strings.Contains(err.Error(), "add") {
		t.Errorf("expected 'add' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected 'bogus' in error, got: %v", err)
	}
}

func TestBuiltinFuncString(t *testing.T) {
	fn := NewBuiltinFunc("println", func(args []Object) (Object, error) {
		return NtNilValue, nil
	})

	got := fn.String()
	if got != "<builtin:println>" {
		t.Errorf("expected \"<builtin:println>\", got %q", got)
	}
}

func TestBuiltinFuncClassReturnsNil(t *testing.T) {
	fn := NewBuiltinFunc("noop", func(args []Object) (Object, error) {
		return NtNilValue, nil
	})

	if fn.Class() != nil {
		t.Error("expected builtin func Class() to return nil")
	}
}
