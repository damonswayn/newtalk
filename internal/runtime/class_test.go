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

func TestTraitStringAndToString(t *testing.T) {
	trait := &NtTrait{Name: "Printable"}

	if got := trait.String(); got != "<trait Printable>" {
		t.Fatalf("String() = %q, want %q", got, "<trait Printable>")
	}

	result, err := trait.Send("toString", nil)
	if err != nil {
		t.Fatalf("Send(toString): %v", err)
	}
	str, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if str.Value != "<trait Printable>" {
		t.Fatalf("toString = %q, want %q", str.Value, "<trait Printable>")
	}
}

func TestTraitSendReturnsNotCallableError(t *testing.T) {
	trait := &NtTrait{Name: "Printable"}

	_, err := trait.Send("call", nil)
	if err == nil {
		t.Fatal("expected trait call to fail")
	}
	if !strings.Contains(err.Error(), "Printable") {
		t.Fatalf("error = %q, want trait name", err.Error())
	}
	if !strings.Contains(err.Error(), "not callable") {
		t.Fatalf("error = %q, want not callable", err.Error())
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

func TestClassDoesNotUnderstandReceivesMessage(t *testing.T) {
	meta := NewClass("Dog class", nil, nil)
	meta.Define("doesNotUnderstand", &NtMethod{
		Name:       "doesNotUnderstand",
		ParamCount: 1,
		Fn: func(self Object, args []Object) (Object, error) {
			msg, ok := args[0].(*NtMessage)
			if !ok {
				t.Fatalf("expected *NtMessage, got %T", args[0])
			}
			if msg.Selector != "bogus" {
				t.Fatalf("message selector = %q, want bogus", msg.Selector)
			}
			return NewString("class-caught: " + msg.String()), nil
		},
	})
	cls := NewClass("Dog", nil, meta)

	result, err := cls.Send("bogus", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtString).Value != "class-caught: bogus" {
		t.Fatalf("result = %q, want %q", result.String(), "class-caught: bogus")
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
		Name:       "doesNotUnderstand",
		ParamCount: 1,
		Fn: func(self Object, args []Object) (Object, error) {
			msg, ok := args[0].(*NtMessage)
			if !ok {
				t.Fatalf("expected *NtMessage, got %T", args[0])
			}
			return NewString("intercepted: " + msg.Selector), nil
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
		Name:       "doesNotUnderstand",
		ParamCount: 3,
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

func TestMessageSendTo(t *testing.T) {
	cls := NewClass("Greeter", nil, nil)
	cls.Define("hello", &NtMethod{
		Name: "hello",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("hi"), nil
		},
	})
	inst := NewInstance(cls)
	msg := NewMessage("hello", nil)

	result, err := msg.Send("sendTo", []Object{inst})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtString).Value != "hi" {
		t.Fatalf("result = %q, want %q", result.String(), "hi")
	}
}

func TestInstanceRespondsToUsesMethodsAndFields(t *testing.T) {
	cls := NewClass("Counter", nil, nil)
	cls.Define("increment", &NtMethod{
		Name: "increment",
		Fn: func(self Object, args []Object) (Object, error) {
			return NtNilValue, nil
		},
	})
	inst := NewInstance(cls)
	inst.Fields["count"] = NewInteger(1)

	result, err := inst.Send("respondsTo", []Object{NewSymbol("increment")})
	if err != nil {
		t.Fatalf("respondsTo increment: %v", err)
	}
	if result != NtTrue {
		t.Fatalf("respondsTo(increment) = %v, want true", result)
	}

	result, err = inst.Send("respondsTo", []Object{NewSymbol("count")})
	if err != nil {
		t.Fatalf("respondsTo count: %v", err)
	}
	if result != NtTrue {
		t.Fatalf("respondsTo(count) = %v, want true", result)
	}

	result, err = inst.Send("respondsTo", []Object{NewSymbol("missing")})
	if err != nil {
		t.Fatalf("respondsTo missing: %v", err)
	}
	if result != NtFalse {
		t.Fatalf("respondsTo(missing) = %v, want false", result)
	}
}

func TestClassRespondsToAndPerformUseMetaclassMethods(t *testing.T) {
	meta := NewClass("Counter class", nil, nil)
	meta.Define("new", &NtMethod{
		Name: "new",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("created"), nil
		},
	})
	cls := NewClass("Counter", nil, meta)

	result, err := cls.Send("respondsTo", []Object{NewSymbol("new")})
	if err != nil {
		t.Fatalf("respondsTo new: %v", err)
	}
	if result != NtTrue {
		t.Fatalf("respondsTo(new) = %v, want true", result)
	}

	performed, err := cls.Send("perform", []Object{NewSymbol("new")})
	if err != nil {
		t.Fatalf("perform new: %v", err)
	}
	str, ok := performed.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", performed)
	}
	if str.Value != "created" {
		t.Fatalf("perform(new) = %q, want %q", str.Value, "created")
	}
}

func TestInstanceAndClassSelectors(t *testing.T) {
	meta := NewClass("Counter class", nil, nil)
	meta.Define("new", &NtMethod{
		Name: "new",
		Fn: func(self Object, args []Object) (Object, error) {
			return NtNilValue, nil
		},
	})
	cls := NewClass("Counter", nil, meta)
	cls.Define("increment", &NtMethod{
		Name: "increment",
		Fn: func(self Object, args []Object) (Object, error) {
			return NtNilValue, nil
		},
	})

	inst := NewInstance(cls)
	inst.Fields["count"] = NewInteger(1)

	className, err := inst.Send("className", nil)
	if err != nil {
		t.Fatalf("instance className: %v", err)
	}
	name, ok := className.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", className)
	}
	if name.Value != "Counter" {
		t.Fatalf("instance className = %q, want %q", name.Value, "Counter")
	}

	selectors, err := inst.Send("selectors", nil)
	if err != nil {
		t.Fatalf("instance selectors: %v", err)
	}
	assertSelectorArrayContains(t, selectors, "increment", "count", "respondsTo", "className", "selectors")

	classSelectors, err := cls.Send("selectors", nil)
	if err != nil {
		t.Fatalf("class selectors: %v", err)
	}
	assertSelectorArrayContains(t, classSelectors, "new", "respondsTo", "className", "selectors")
}

func TestClassBrowserMessages(t *testing.T) {
	animalMeta := NewClass("Animal class", nil, nil)
	animal := NewClass("Animal", nil, animalMeta)
	animal.Define("speak", &NtMethod{
		Name:   "speak",
		Source: "func speak { return \"?\" }",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("?"), nil
		},
	})

	dogMeta := NewClass("Dog class", nil, nil)
	dogMeta.Define("species", &NtMethod{
		Name:   "species",
		Source: "class func species { return \"dog\" }",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("dog"), nil
		},
	})
	dog := NewClass("Dog", animal, dogMeta)
	dog.Protocols = []string{"Printable", "Runnable"}
	dog.Define("bark", &NtMethod{
		Name:   "bark",
		Source: "func bark { return \"woof\" }",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewString("woof"), nil
		},
	})

	name, err := dog.Send("name", nil)
	if err != nil {
		t.Fatalf("name: %v", err)
	}
	nameStr, ok := name.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", name)
	}
	if nameStr.Value != "Dog" {
		t.Fatalf("name = %q, want %q", nameStr.Value, "Dog")
	}

	superclass, err := dog.Send("superclass", nil)
	if err != nil {
		t.Fatalf("superclass: %v", err)
	}
	superCls, ok := superclass.(*NtClass)
	if !ok {
		t.Fatalf("expected *NtClass, got %T", superclass)
	}
	if superCls.Name != "Animal" {
		t.Fatalf("superclass = %q, want %q", superCls.Name, "Animal")
	}

	instanceSelectors, err := dog.Send("instanceSelectors", nil)
	if err != nil {
		t.Fatalf("instanceSelectors: %v", err)
	}
	assertSelectorArrayContains(t, instanceSelectors, "speak", "bark")

	classSelectors, err := dog.Send("classSelectors", nil)
	if err != nil {
		t.Fatalf("classSelectors: %v", err)
	}
	assertSelectorArrayContains(t, classSelectors, "species")

	protocols, err := dog.Send("protocols", nil)
	if err != nil {
		t.Fatalf("protocols: %v", err)
	}
	assertStringArrayContains(t, protocols, "Printable", "Runnable")

	barkSource, err := dog.Send("methodSource", []Object{NewSymbol("bark")})
	if err != nil {
		t.Fatalf("methodSource bark: %v", err)
	}
	barkSourceStr, ok := barkSource.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", barkSource)
	}
	if barkSourceStr.Value != `func bark { return "woof" }` {
		t.Fatalf("methodSource(bark) = %q", barkSourceStr.Value)
	}

	inheritedSource, err := dog.Send("methodSource", []Object{NewSymbol("speak")})
	if err != nil {
		t.Fatalf("methodSource speak: %v", err)
	}
	inheritedSourceStr, ok := inheritedSource.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", inheritedSource)
	}
	if inheritedSourceStr.Value != `func speak { return "?" }` {
		t.Fatalf("methodSource(speak) = %q", inheritedSourceStr.Value)
	}

	classSource, err := dog.Send("classMethodSource", []Object{NewSymbol("species")})
	if err != nil {
		t.Fatalf("classMethodSource species: %v", err)
	}
	classSourceStr, ok := classSource.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", classSource)
	}
	if classSourceStr.Value != `class func species { return "dog" }` {
		t.Fatalf("classMethodSource(species) = %q", classSourceStr.Value)
	}

	missingSource, err := dog.Send("methodSource", []Object{NewSymbol("missing")})
	if err != nil {
		t.Fatalf("methodSource missing: %v", err)
	}
	if missingSource != NtNilValue {
		t.Fatalf("expected nil for missing method source, got %T (%v)", missingSource, missingSource)
	}

	definesBark, err := dog.Send("defines", []Object{NewSymbol("bark")})
	if err != nil {
		t.Fatalf("defines bark: %v", err)
	}
	if definesBark != NtTrue {
		t.Fatalf("defines(bark) = %v, want true", definesBark)
	}

	definesSpeak, err := dog.Send("defines", []Object{NewSymbol("speak")})
	if err != nil {
		t.Fatalf("defines speak: %v", err)
	}
	if definesSpeak != NtFalse {
		t.Fatalf("defines(speak) = %v, want false", definesSpeak)
	}

	definesSpecies, err := dog.Send("definesClass", []Object{NewSymbol("species")})
	if err != nil {
		t.Fatalf("definesClass species: %v", err)
	}
	if definesSpecies != NtTrue {
		t.Fatalf("definesClass(species) = %v, want true", definesSpecies)
	}

	definesMissingClass, err := dog.Send("definesClass", []Object{NewSymbol("missing")})
	if err != nil {
		t.Fatalf("definesClass missing: %v", err)
	}
	if definesMissingClass != NtFalse {
		t.Fatalf("definesClass(missing) = %v, want false", definesMissingClass)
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
