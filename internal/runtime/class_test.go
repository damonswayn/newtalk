package runtime

import (
	"strings"
	"testing"
)

func TestClassMethodLookup(t *testing.T) {
	cls := NewClass("Animal", nil, nil)
	cls.Define("speak", &NtMethod{
		Name: "speak",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("..."), nil
		},
	})

	m, ok := cls.Lookup("speak")
	if !ok {
		t.Fatal("expected to find method 'speak'")
	}
	if m.Name != "speak" {
		t.Errorf("expected method name 'speak', got %q", m.Name)
	}
}

func TestClassInheritedLookup(t *testing.T) {
	parent := NewClass("Animal", nil, nil)
	parent.Define("breathe", &NtMethod{
		Name: "breathe",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("inhale"), nil
		},
	})

	child := NewClass("Dog", parent, nil)

	m, ok := child.Lookup("breathe")
	if !ok {
		t.Fatal("expected child to inherit method 'breathe' from parent")
	}
	if m.Name != "breathe" {
		t.Errorf("expected method name 'breathe', got %q", m.Name)
	}
}

func TestClassOverrideLookup(t *testing.T) {
	parent := NewClass("Animal", nil, nil)
	parent.Define("speak", &NtMethod{
		Name: "speak",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("..."), nil
		},
	})

	child := NewClass("Dog", parent, nil)
	child.Define("speak", &NtMethod{
		Name: "speak",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("woof"), nil
		},
	})

	m, ok := child.Lookup("speak")
	if !ok {
		t.Fatal("expected to find overridden method 'speak'")
	}

	result, err := m.Fn(nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	str, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if str.Value != "woof" {
		t.Errorf("expected 'woof', got %q", str.Value)
	}
}

func TestClassLookupMiss(t *testing.T) {
	cls := NewClass("Animal", nil, nil)

	_, ok := cls.Lookup("nonexistent")
	if ok {
		t.Fatal("expected Lookup to return false for undefined method")
	}
}

func TestClassSendToMetaclass(t *testing.T) {
	meta := NewClass("Dog class", nil, nil)
	meta.Define("new", &NtMethod{
		Name: "new",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("created"), nil
		},
	})

	cls := NewClass("Dog", nil, meta)

	result, err := cls.Send("new", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	str, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if str.Value != "created" {
		t.Errorf("expected 'created', got %q", str.Value)
	}
}

func TestClassSendUnknownMessage(t *testing.T) {
	meta := NewClass("Dog class", nil, nil)
	cls := NewClass("Dog", nil, meta)

	_, err := cls.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on class, got nil")
	}
	if !strings.Contains(err.Error(), "Dog") {
		t.Errorf("expected error to contain class name 'Dog', got: %v", err)
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected 'bogus' in error, got: %v", err)
	}
}

func TestInstanceSend(t *testing.T) {
	cls := NewClass("Dog", nil, nil)
	cls.Define("speak", &NtMethod{
		Name: "speak",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("woof"), nil
		},
	})

	inst := NewInstance(cls)

	result, err := inst.Send("speak", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	str, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if str.Value != "woof" {
		t.Errorf("expected 'woof', got %q", str.Value)
	}
}

func TestInstanceSendReceivesSelf(t *testing.T) {
	cls := NewClass("Dog", nil, nil)
	cls.Define("self_check", &NtMethod{
		Name: "self_check",
		Fn: func(self Object, args []Object) (Object, error) {
			inst, ok := self.(*NtInstance)
			if !ok {
				return NtFalse, nil
			}
			if inst.Cls.Name != "Dog" {
				return NtFalse, nil
			}
			return NtTrue, nil
		},
	})

	inst := NewInstance(cls)
	result, err := inst.Send("self_check", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if !b.Value {
		t.Error("expected self to be the instance")
	}
}

func TestInstanceFieldAccess(t *testing.T) {
	cls := NewClass("Point", nil, nil)
	inst := NewInstance(cls)
	inst.Fields["x"] = NewInteger(10)
	inst.Fields["y"] = NewInteger(20)

	result, err := inst.Send("x", nil)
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

	result, err = inst.Send("y", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intResult, ok = result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 20 {
		t.Errorf("expected 20, got %d", intResult.Value)
	}
}

func TestInstanceSendUnknownMessage(t *testing.T) {
	cls := NewClass("Dog", nil, nil)
	inst := NewInstance(cls)

	_, err := inst.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on instance, got nil")
	}
	if !strings.Contains(err.Error(), "Dog") {
		t.Errorf("expected error to contain class name 'Dog', got: %v", err)
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected 'bogus' in error, got: %v", err)
	}
}

func TestInstanceDoesNotUnderstand(t *testing.T) {
	cls := NewClass("Proxy", nil, nil)
	cls.Define("doesNotUnderstand", &NtMethod{
		Name: "doesNotUnderstand",
		Fn: func(self Object, args []Object) (Object, error) {
			sel := args[0].(*NtString).Value
			return NewString("intercepted: " + sel), nil
		},
	})
	inst := NewInstance(cls)
	result, err := inst.Send("anything", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtString).Value != "intercepted: anything" {
		t.Errorf("got %q, want %q", result.String(), "intercepted: anything")
	}
}

func TestInstanceDoesNotUnderstandNotDefined(t *testing.T) {
	cls := NewClass("Plain", nil, nil)
	inst := NewInstance(cls)
	_, err := inst.Send("missing", nil)
	if err == nil {
		t.Fatal("expected error for undefined method without doesNotUnderstand")
	}
}

func TestInstanceDoesNotUnderstandPassesArgs(t *testing.T) {
	cls := NewClass("Echo", nil, nil)
	cls.Define("doesNotUnderstand", &NtMethod{
		Name: "doesNotUnderstand",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewInteger(int64(len(args) - 1)), nil // -1 for selector
		},
	})
	inst := NewInstance(cls)
	result, err := inst.Send("foo", []Object{NewInteger(1), NewInteger(2)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtInteger).Value != 2 {
		t.Errorf("got %d, want 2", result.(*NtInteger).Value)
	}
}

func TestNewInstance(t *testing.T) {
	cls := NewClass("Foo", nil, nil)
	inst := NewInstance(cls)

	if inst.Cls != cls {
		t.Error("expected instance Cls to point to the class")
	}
	if inst.Fields == nil {
		t.Fatal("expected Fields map to be initialized, got nil")
	}
	if len(inst.Fields) != 0 {
		t.Errorf("expected empty Fields map, got %d entries", len(inst.Fields))
	}
}

func TestClassString(t *testing.T) {
	cls := NewClass("Animal", nil, nil)

	if cls.String() != "Animal" {
		t.Errorf("expected 'Animal', got %q", cls.String())
	}
}

func TestInstanceString(t *testing.T) {
	cls := NewClass("Dog", nil, nil)
	inst := NewInstance(cls)

	got := inst.String()
	if !strings.Contains(got, "Dog") {
		t.Errorf("expected instance String() to contain class name 'Dog', got %q", got)
	}
}

func TestClassClassReturnsMetaClass(t *testing.T) {
	meta := NewClass("Dog class", nil, nil)
	cls := NewClass("Dog", nil, meta)

	if cls.Class() != meta {
		t.Error("expected Class() to return the metaclass")
	}
}

func TestClassClassReturnsNilWithoutMeta(t *testing.T) {
	cls := NewClass("Dog", nil, nil)

	if cls.Class() != nil {
		t.Error("expected Class() to return nil when no metaclass is set")
	}
}

func TestInstanceClassReturnsClass(t *testing.T) {
	cls := NewClass("Dog", nil, nil)
	inst := NewInstance(cls)

	if inst.Class() != cls {
		t.Error("expected instance Class() to return the class")
	}
}

func TestClassMethodPrecedenceOverField(t *testing.T) {
	cls := NewClass("Point", nil, nil)
	cls.Define("x", &NtMethod{
		Name: "x",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewInteger(999), nil
		},
	})

	inst := NewInstance(cls)
	inst.Fields["x"] = NewInteger(10)

	// Method should take precedence over field.
	result, err := inst.Send("x", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 999 {
		t.Errorf("expected method result 999, got %d", intResult.Value)
	}
}

func TestClassSendNilMetaclass(t *testing.T) {
	cls := NewClass("Dog", nil, nil)

	_, err := cls.Send("anything", nil)
	if err == nil {
		t.Fatal("expected error when sending to class with nil metaclass, got nil")
	}
}

func TestInheritanceChainLookup(t *testing.T) {
	grandparent := NewClass("Object", nil, nil)
	grandparent.Define("identity", &NtMethod{
		Name: "identity",
		Fn: func(self Object, args []Object) (Object, error) {
			return self, nil
		},
	})

	parent := NewClass("Animal", grandparent, nil)
	child := NewClass("Dog", parent, nil)

	m, ok := child.Lookup("identity")
	if !ok {
		t.Fatal("expected to find 'identity' through two levels of inheritance")
	}
	if m.Name != "identity" {
		t.Errorf("expected method name 'identity', got %q", m.Name)
	}
}
