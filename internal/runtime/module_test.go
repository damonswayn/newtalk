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
