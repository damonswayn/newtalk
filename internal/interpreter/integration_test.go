package interpreter

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// projectRoot walks up from the test's working directory until it finds go.mod.
func projectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find project root (no go.mod found)")
		}
		dir = parent
	}
}

// runFile reads the given example .nt file, lexes, parses, and runs it through
// the interpreter. It returns the interpreter so tests can inspect globals.
func runFile(t *testing.T, filename string) *Interpreter {
	t.Helper()
	root := projectRoot(t)
	path := filepath.Join(root, "examples", filename)
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", filename, err)
	}

	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		t.Fatalf("lexer error in %s: %v", filename, err)
	}

	prog, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("parser error in %s: %v", filename, err)
	}

	interp := New(io.Discard)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("runtime error in %s: %v", filename, err)
	}

	return interp
}

func TestRunHelloNt(t *testing.T) {
	interp := runFile(t, "hello.nt")

	msg, err := interp.Globals().Get("message")
	if err != nil {
		t.Fatalf("message not defined: %v", err)
	}
	s, ok := msg.(*runtime.NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", msg)
	}
	if s.Value != "Hello, World! Welcome to Newtalk." {
		t.Errorf("message: got %q, want %q", s.Value, "Hello, World! Welcome to Newtalk.")
	}
}

func TestRunPointNt(t *testing.T) {
	interp := runFile(t, "point.nt")

	// Verify dist was computed (distance from origin to (3,4) = 5.0)
	dist, err := interp.Globals().Get("dist")
	if err != nil {
		t.Fatalf("dist not defined: %v", err)
	}
	f, ok := dist.(*runtime.NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", dist)
	}
	if f.Value != 5.0 {
		t.Errorf("dist: got %f, want 5.0", f.Value)
	}
}

func TestRunFibonacciNt(t *testing.T) {
	interp := runFile(t, "fibonacci.nt")

	// Verify the results array exists and has the right length
	results, err := interp.Globals().Get("results")
	if err != nil {
		t.Fatalf("results not defined: %v", err)
	}
	arr, ok := results.(*runtime.NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", results)
	}
	if len(arr.Elements) != 10 {
		t.Errorf("results length: got %d, want 10", len(arr.Elements))
	}
}

func TestFibonacciCorrectness(t *testing.T) {
	result := evalProgram(t, `
		func fib(n) {
			var a = 0
			var b = 1
			var i = 0
			while (i < n) {
				let t = b
				b = a + b
				a = t
				i = i + 1
			}
			return a
		}
		let _r = fib(10)
	`)
	assertInt(t, result, 55)
}
