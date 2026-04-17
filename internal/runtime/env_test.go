package runtime

import (
	"fmt"
	"sync"
	"testing"
)

func TestEnvDefineAndGet(t *testing.T) {
	env := NewEnv(nil)
	env.Define("x", NewInteger(42), false)

	val, err := env.Get("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intVal, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if intVal.Value != 42 {
		t.Errorf("expected 42, got %d", intVal.Value)
	}
}

func TestEnvGetUndefined(t *testing.T) {
	env := NewEnv(nil)

	_, err := env.Get("nope")
	if err == nil {
		t.Fatal("expected error for undefined variable, got nil")
	}
}

func TestEnvSetMutable(t *testing.T) {
	env := NewEnv(nil)
	env.Define("x", NewInteger(1), true)

	err := env.Set("x", NewInteger(99))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, err := env.Get("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intVal, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if intVal.Value != 99 {
		t.Errorf("expected 99, got %d", intVal.Value)
	}
}

func TestEnvSetImmutableFails(t *testing.T) {
	env := NewEnv(nil)
	env.Define("x", NewInteger(1), false)

	err := env.Set("x", NewInteger(99))
	if err == nil {
		t.Fatal("expected error when assigning to immutable variable, got nil")
	}
}

func TestEnvSetUndefined(t *testing.T) {
	env := NewEnv(nil)

	err := env.Set("nope", NewInteger(1))
	if err == nil {
		t.Fatal("expected error for undefined variable, got nil")
	}
}

func TestEnvEnclosedScope(t *testing.T) {
	outer := NewEnv(nil)
	outer.Define("x", NewInteger(10), false)

	inner := NewEnv(outer)

	val, err := inner.Get("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intVal, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if intVal.Value != 10 {
		t.Errorf("expected 10, got %d", intVal.Value)
	}
}

func TestEnvInnerShadowsOuter(t *testing.T) {
	outer := NewEnv(nil)
	outer.Define("x", NewInteger(1), false)

	inner := NewEnv(outer)
	inner.Define("x", NewInteger(2), false)

	// Inner sees shadowed value.
	innerVal, err := inner.Get("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	innerInt, ok := innerVal.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", innerVal)
	}
	if innerInt.Value != 2 {
		t.Errorf("expected inner to see 2, got %d", innerInt.Value)
	}

	// Outer is unaffected.
	outerVal, err := outer.Get("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	outerInt, ok := outerVal.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", outerVal)
	}
	if outerInt.Value != 1 {
		t.Errorf("expected outer to still see 1, got %d", outerInt.Value)
	}
}

func TestEnvSetInEnclosingScope(t *testing.T) {
	outer := NewEnv(nil)
	outer.Define("x", NewInteger(1), true)

	inner := NewEnv(outer)

	err := inner.Set("x", NewInteger(99))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Outer should see the updated value.
	val, err := outer.Get("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intVal, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if intVal.Value != 99 {
		t.Errorf("expected 99, got %d", intVal.Value)
	}
}

func TestEnvIsDefined(t *testing.T) {
	env := NewEnv(nil)
	if env.IsDefined("x") {
		t.Error("expected x to not be defined")
	}
	env.Define("x", NewInteger(1), false)
	if !env.IsDefined("x") {
		t.Error("expected x to be defined")
	}
}

func TestEnvIsDefinedDoesNotCheckParent(t *testing.T) {
	outer := NewEnv(nil)
	outer.Define("x", NewInteger(1), false)
	inner := NewEnv(outer)
	if inner.IsDefined("x") {
		t.Error("IsDefined should not check parent scope")
	}
}

func TestEnvAllBindingsReturnsCurrentScope(t *testing.T) {
	outer := NewEnv(nil)
	outer.Define("a", NewInteger(1), false)

	inner := NewEnv(outer)
	inner.Define("b", NewInteger(2), false)
	inner.Define("c", NewInteger(3), true)

	bindings := inner.AllBindings()
	if len(bindings) != 2 {
		t.Fatalf("expected 2 bindings, got %d", len(bindings))
	}

	bVal, ok := bindings["b"]
	if !ok {
		t.Fatal("expected binding 'b' to exist")
	}
	if bVal.(*NtInteger).Value != 2 {
		t.Errorf("expected b=2, got %d", bVal.(*NtInteger).Value)
	}

	cVal, ok := bindings["c"]
	if !ok {
		t.Fatal("expected binding 'c' to exist")
	}
	if cVal.(*NtInteger).Value != 3 {
		t.Errorf("expected c=3, got %d", cVal.(*NtInteger).Value)
	}

	// Parent binding should not appear.
	if _, ok := bindings["a"]; ok {
		t.Error("AllBindings should not include parent scope bindings")
	}
}

func TestEnvAllBindingsEmptyScope(t *testing.T) {
	env := NewEnv(nil)
	bindings := env.AllBindings()
	if len(bindings) != 0 {
		t.Fatalf("expected 0 bindings, got %d", len(bindings))
	}
}

func TestEnvConcurrentSetAcrossScopeChain(t *testing.T) {
	// Parent contains mutable bindings that child envs update from multiple
	// goroutines. Verifies that walking the parent chain under concurrent
	// Set is race-free and always produces a valid, defined value.
	outer := NewEnv(nil)
	for i := 0; i < 10; i++ {
		outer.Define(fmt.Sprintf("var%d", i), NewInteger(-1), true)
	}

	var wg sync.WaitGroup
	for w := 0; w < 10; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			child := NewEnv(outer)
			key := fmt.Sprintf("var%d", id)
			for n := 0; n < 500; n++ {
				if err := child.Set(key, NewInteger(int64(n))); err != nil {
					t.Errorf("Set via child(%q) failed: %v", key, err)
					return
				}
				val, err := child.Get(key)
				if err != nil {
					t.Errorf("Get via child(%q) failed: %v", key, err)
					return
				}
				if _, ok := val.(*NtInteger); !ok {
					t.Errorf("unexpected type %T from Get(%q)", val, key)
					return
				}
			}
		}(w)
	}
	wg.Wait()

	// After all writers finish, final values should be defined and valid.
	for i := 0; i < 10; i++ {
		val, err := outer.Get(fmt.Sprintf("var%d", i))
		if err != nil {
			t.Errorf("final Get failed for var%d: %v", i, err)
			continue
		}
		if _, ok := val.(*NtInteger); !ok {
			t.Errorf("final value for var%d not NtInteger: %T", i, val)
		}
	}
}

func TestEnvConcurrentAccess(t *testing.T) {
	env := NewEnv(nil)

	// Pre-define mutable bindings that writer goroutines will update.
	for i := 0; i < 10; i++ {
		env.Define(fmt.Sprintf("var%d", i), NewInteger(0), true)
	}

	var wg sync.WaitGroup

	// 10 writer goroutines, 100 Set operations each.
	for w := 0; w < 10; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("var%d", id)
			for n := 0; n < 100; n++ {
				if err := env.Set(key, NewInteger(int64(n))); err != nil {
					t.Errorf("Set(%q) failed: %v", key, err)
					return
				}
			}
		}(w)
	}

	// 10 reader goroutines, 100 Get operations each.
	for r := 0; r < 10; r++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("var%d", id)
			for n := 0; n < 100; n++ {
				if _, err := env.Get(key); err != nil {
					t.Errorf("Get(%q) failed: %v", key, err)
					return
				}
			}
		}(r)
	}

	wg.Wait()
}
