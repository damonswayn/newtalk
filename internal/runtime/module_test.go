package runtime

import (
	"strings"
	"testing"
)

func TestModuleDefineAndGet(t *testing.T) {
	mod := NewModule("Math")
	val := NewInteger(42)
	mod.Define("answer", val)

	got, ok := mod.Get("answer")
	if !ok {
		t.Fatal("expected Get to find 'answer'")
	}
	intVal, ok := got.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", got)
	}
	if intVal.Value != 42 {
		t.Errorf("expected 42, got %d", intVal.Value)
	}
}

func TestModuleGetMissing(t *testing.T) {
	mod := NewModule("Math")

	_, ok := mod.Get("nonexistent")
	if ok {
		t.Error("expected Get to return false for missing member")
	}
}

func TestModuleSendLookup(t *testing.T) {
	mod := NewModule("Config")
	mod.Define("version", NewString("1.0"))

	result, err := mod.Send("version", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "1.0" {
		t.Errorf("expected \"1.0\", got %q", strResult.Value)
	}
}

func TestModuleSendWithArgs(t *testing.T) {
	mod := NewModule("Math")
	mod.Define("add", NewBuiltinFunc("add", func(args []Object) (Object, error) {
		a := args[0].(*NtInteger)
		b := args[1].(*NtInteger)
		return NewInteger(a.Value + b.Value), nil
	}))

	result, err := mod.Send("add", []Object{NewInteger(3), NewInteger(7)})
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

func TestModuleSendMissing(t *testing.T) {
	mod := NewModule("Math")

	_, err := mod.Send("nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for missing member, got nil")
	}
	if !strings.Contains(err.Error(), "Math") {
		t.Errorf("expected 'Math' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("expected 'nonexistent' in error, got: %v", err)
	}
}

func TestModuleString(t *testing.T) {
	mod := NewModule("IO")

	got := mod.String()
	if got != "<module IO>" {
		t.Errorf("expected \"<module IO>\", got %q", got)
	}
}

func TestModuleRespondsToAndPerform(t *testing.T) {
	mod := NewModule("Math")
	mod.Define("answer", NewInteger(42))
	mod.Define("ping", NewBuiltinFunc("ping", func(args []Object) (Object, error) {
		return NewString("pong"), nil
	}))
	mod.Define("double", NewBuiltinFunc("double", func(args []Object) (Object, error) {
		n := args[0].(*NtInteger)
		return NewInteger(n.Value * 2), nil
	}))

	result, err := mod.Send("respondsTo", []Object{NewSymbol("answer")})
	if err != nil {
		t.Fatalf("respondsTo answer: %v", err)
	}
	if result != NtTrue {
		t.Fatalf("respondsTo(answer) = %v, want true", result)
	}

	result, err = mod.Send("respondsTo", []Object{NewSymbol("missing")})
	if err != nil {
		t.Fatalf("respondsTo missing: %v", err)
	}
	if result != NtFalse {
		t.Fatalf("respondsTo(missing) = %v, want false", result)
	}

	performed, err := mod.Send("perform", []Object{NewSymbol("double"), NewInteger(21)})
	if err != nil {
		t.Fatalf("perform double: %v", err)
	}
	intResult, ok := performed.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", performed)
	}
	if intResult.Value != 42 {
		t.Fatalf("perform(double, 21) = %d, want 42", intResult.Value)
	}

	performed, err = mod.Send("perform", []Object{NewSymbol("ping")})
	if err != nil {
		t.Fatalf("perform ping: %v", err)
	}
	strResult, ok := performed.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", performed)
	}
	if strResult.Value != "pong" {
		t.Fatalf("perform(ping) = %q, want %q", strResult.Value, "pong")
	}

	performed, err = mod.Send("performWithArguments", []Object{
		NewSymbol("double"),
		NewArray([]Object{NewInteger(11)}),
	})
	if err != nil {
		t.Fatalf("performWithArguments double: %v", err)
	}
	intResult, ok = performed.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", performed)
	}
	if intResult.Value != 22 {
		t.Fatalf("performWithArguments(double, [11]) = %d, want 22", intResult.Value)
	}

	performed, err = mod.Send("performWithArguments", []Object{
		NewSymbol("ping"),
		NewArray(nil),
	})
	if err != nil {
		t.Fatalf("performWithArguments ping: %v", err)
	}
	strResult, ok = performed.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", performed)
	}
	if strResult.Value != "pong" {
		t.Fatalf("performWithArguments(ping, []) = %q, want %q", strResult.Value, "pong")
	}

	className, err := mod.Send("className", nil)
	if err != nil {
		t.Fatalf("className: %v", err)
	}
	name, ok := className.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", className)
	}
	if name.Value != "Module" {
		t.Fatalf("className = %q, want %q", name.Value, "Module")
	}

	selectors, err := mod.Send("selectors", nil)
	if err != nil {
		t.Fatalf("selectors: %v", err)
	}
	assertSelectorArrayContains(t, selectors, "answer", "double", "ping", "respondsTo", "className", "selectors")

	named, err := mod.Send("name", nil)
	if err != nil {
		t.Fatalf("name: %v", err)
	}
	nameStr, ok := named.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", named)
	}
	if nameStr.Value != "Math" {
		t.Fatalf("name = %q, want %q", nameStr.Value, "Math")
	}
}
