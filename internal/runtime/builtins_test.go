package runtime

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestRegisterBuiltinsPrint(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("print call failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "hello" {
		t.Errorf("expected output %q, got %q", "hello", buf.String())
	}
}

func TestRegisterBuiltinsPrintln(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("println")
	if err != nil {
		t.Fatalf("expected println to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("println call failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "hello\n" {
		t.Errorf("expected output %q, got %q", "hello\n", buf.String())
	}
}

func TestRegisterBuiltinsPrintMultipleArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	_, err = obj.Send("call", []Object{
		NewString("hello"),
		NewString(" "),
		NewString("world"),
	})
	if err != nil {
		t.Fatalf("print call failed: %v", err)
	}

	if buf.String() != "hello world" {
		t.Errorf("expected output %q, got %q", "hello world", buf.String())
	}
}

func TestRegisterBuiltinsPrintNonStringArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	_, err = obj.Send("call", []Object{
		NewInteger(42),
		NewString(" is "),
		NewBool(true),
	})
	if err != nil {
		t.Fatalf("print call failed: %v", err)
	}

	if buf.String() != "42 is true" {
		t.Errorf("expected output %q, got %q", "42 is true", buf.String())
	}
}

func TestRegisterBuiltinsImmutable(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	err := env.Set("print", NtNilValue)
	if err == nil {
		t.Fatal("expected error when reassigning immutable builtin print")
	}

	err = env.Set("println", NtNilValue)
	if err == nil {
		t.Fatal("expected error when reassigning immutable builtin println")
	}
}

func TestRegisterBuiltinsPrintNoArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{})
	if err != nil {
		t.Fatalf("print call with no args failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "" {
		t.Errorf("expected empty output, got %q", buf.String())
	}
}

func TestRegisterBuiltinsPrintlnNoArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("println")
	if err != nil {
		t.Fatalf("expected println to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{})
	if err != nil {
		t.Fatalf("println call with no args failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "\n" {
		t.Errorf("expected output %q, got %q", "\n", buf.String())
	}
}

// failWriter is an io.Writer that always returns an error.
type failWriter struct{}

func (f *failWriter) Write(p []byte) (int, error) {
	return 0, fmt.Errorf("write failed")
}

func TestPrintWithFailingWriter(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, &failWriter{}, strings.NewReader(""))
	printFn, err := env.Get("print")
	if err != nil {
		t.Fatalf("print not defined: %v", err)
	}
	_, err = printFn.Send("call", []Object{NewString("hello")})
	if err == nil {
		t.Fatal("expected error from failing writer")
	}
}

func TestPrintlnWithFailingWriter(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, &failWriter{}, strings.NewReader(""))
	printlnFn, err := env.Get("println")
	if err != nil {
		t.Fatalf("println not defined: %v", err)
	}
	_, err = printlnFn.Send("call", []Object{NewString("hello")})
	if err == nil {
		t.Fatal("expected error from failing writer")
	}
}
