package interpreter

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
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

	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error in %s: %v", filename, errs[0])
	}

	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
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

	// Verify sum = origin + p = Point(3, 4)
	sum, err := interp.Globals().Get("sum")
	if err != nil {
		t.Fatalf("sum not defined: %v", err)
	}
	sumInst, ok := sum.(*runtime.NtInstance)
	if !ok {
		t.Fatalf("sum: expected *NtInstance, got %T", sum)
	}
	sumX := sumInst.Fields["x"].(*runtime.NtInteger).Value
	sumY := sumInst.Fields["y"].(*runtime.NtInteger).Value
	if sumX != 3 || sumY != 4 {
		t.Errorf("sum: got (%d, %d), want (3, 4)", sumX, sumY)
	}
}

func TestRunFibonacciNt(t *testing.T) {
	interp := runFile(t, "fibonacci.nt")

	results, err := interp.Globals().Get("results")
	if err != nil {
		t.Fatalf("results not defined: %v", err)
	}
	arr, ok := results.(*runtime.NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", results)
	}
	if len(arr.Elements) != 10 {
		t.Fatalf("results length: got %d, want 10", len(arr.Elements))
	}

	// Verify the recursive block computed correct fibonacci values.
	expected := []int64{0, 1, 1, 2, 3, 5, 8, 13, 21, 34}
	for i, want := range expected {
		got := arr.Elements[i].(*runtime.NtInteger).Value
		if got != want {
			t.Errorf("fib(%d): got %d, want %d", i, got, want)
		}
	}
}

func TestRunAnimalsNt(t *testing.T) {
	interp := runFile(t, "animals.nt")

	dogSays, _ := interp.Globals().Get("dogSays")
	if dogSays.(*runtime.NtString).Value != "Rex says woof" {
		t.Errorf("dogSays: got %q", dogSays.String())
	}

	catSays, _ := interp.Globals().Get("catSays")
	if catSays.(*runtime.NtString).Value != "Whiskers says meow" {
		t.Errorf("catSays: got %q", catSays.String())
	}
}

func TestRunControlFlowNt(t *testing.T) {
	interp := runFile(t, "control_flow.nt")

	// FizzBuzz: element 0 is 1, element 2 is "Fizz", element 4 is "Buzz", element 14 is "FizzBuzz"
	fb, _ := interp.Globals().Get("fb")
	arr := fb.(*runtime.NtArray)
	if arr.Elements[0].(*runtime.NtInteger).Value != 1 {
		t.Errorf("fb[0]: got %v, want 1", arr.Elements[0])
	}
	if arr.Elements[2].(*runtime.NtString).Value != "Fizz" {
		t.Errorf("fb[2]: got %v, want Fizz", arr.Elements[2])
	}
	if arr.Elements[4].(*runtime.NtString).Value != "Buzz" {
		t.Errorf("fb[4]: got %v, want Buzz", arr.Elements[4])
	}
	if arr.Elements[14].(*runtime.NtString).Value != "FizzBuzz" {
		t.Errorf("fb[14]: got %v, want FizzBuzz", arr.Elements[14])
	}

	// map.call doubled
	doubled, _ := interp.Globals().Get("doubled")
	dArr := doubled.(*runtime.NtArray)
	expected := []int64{2, 4, 6, 8, 10}
	for i, want := range expected {
		got := dArr.Elements[i].(*runtime.NtInteger).Value
		if got != want {
			t.Errorf("doubled[%d]: got %d, want %d", i, got, want)
		}
	}

	// match classify
	c0, _ := interp.Globals().Get("c0")
	if c0.(*runtime.NtString).Value != "zero" {
		t.Errorf("c0: got %q", c0.String())
	}
	c1, _ := interp.Globals().Get("c1")
	if c1.(*runtime.NtString).Value != "one" {
		t.Errorf("c1: got %q", c1.String())
	}
	c42, _ := interp.Globals().Get("c42")
	if c42.(*runtime.NtString).Value != "other: 42" {
		t.Errorf("c42: got %q", c42.String())
	}

	// factorial
	fact5, _ := interp.Globals().Get("fact5")
	if fact5.(*runtime.NtInteger).Value != 120 {
		t.Errorf("fact5: got %d, want 120", fact5.(*runtime.NtInteger).Value)
	}
}

func TestRunCollectionsNt(t *testing.T) {
	interp := runFile(t, "collections.nt")

	assertGlobalInt := func(name string, want int64) {
		t.Helper()
		v, err := interp.Globals().Get(name)
		if err != nil {
			t.Fatalf("%s not defined: %v", name, err)
		}
		got := v.(*runtime.NtInteger).Value
		if got != want {
			t.Errorf("%s: got %d, want %d", name, got, want)
		}
	}

	assertGlobalInt("first", 10)
	assertGlobalInt("last", 50)
	assertGlobalInt("len", 5)
	assertGlobalInt("port", 8080)
	assertGlobalInt("rangeSum", 15) // 1+2+3+4+5
	assertGlobalInt("product", 24)  // 2*3*4
	assertGlobalInt("cell", 2)      // matrix[0][1]
	assertGlobalInt("builtLen", 3)

	host, _ := interp.Globals().Get("host")
	if host.(*runtime.NtString).Value != "localhost" {
		t.Errorf("host: got %q", host.String())
	}

	// missing key returns nil
	missing, _ := interp.Globals().Get("missing")
	if _, ok := missing.(*runtime.NtNil); !ok {
		t.Errorf("missing: expected nil, got %T", missing)
	}
}

func TestRunPrintDemoNt(t *testing.T) {
	// This one actually produces output — capture it.
	root := projectRoot(t)
	source, err := os.ReadFile(filepath.Join(root, "examples", "print_demo.nt"))
	if err != nil {
		t.Fatalf("failed to read print_demo.nt: %v", err)
	}
	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}

	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	if err := interp.Run(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}

	want := "Hello from Newtalk!\none two three\n42\ntrue\nnil\n"
	if buf.String() != want {
		t.Errorf("output:\ngot:  %q\nwant: %q", buf.String(), want)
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

func TestRunModulesNt(t *testing.T) {
	interp := runFile(t, "modules.nt")

	assertGlobal := func(name string, check func(runtime.Object)) {
		t.Helper()
		v, err := interp.Globals().Get(name)
		if err != nil {
			t.Fatalf("%s not defined: %v", name, err)
		}
		check(v)
	}

	assertGlobal("dist", func(v runtime.Object) {
		if v.(*runtime.NtFloat).Value != 5.0 {
			t.Errorf("dist: got %f, want 5.0", v.(*runtime.NtFloat).Value)
		}
	})

	// evens = [2,4,6,8,10], doubled = [4,8,12,16,20], sum = 60
	assertGlobal("sum", func(v runtime.Object) {
		if v.(*runtime.NtInteger).Value != 60 {
			t.Errorf("sum: got %d, want 60", v.(*runtime.NtInteger).Value)
		}
	})

	assertGlobal("trimmed", func(v runtime.Object) {
		if v.(*runtime.NtString).Value != "Hello, Newtalk!" {
			t.Errorf("trimmed: got %q", v.String())
		}
	})

	assertGlobal("upper", func(v runtime.Object) {
		if v.(*runtime.NtString).Value != "HELLO, NEWTALK!" {
			t.Errorf("upper: got %q", v.String())
		}
	})

	assertGlobal("parts", func(v runtime.Object) {
		arr := v.(*runtime.NtArray)
		if len(arr.Elements) != 3 {
			t.Errorf("parts: got %d elements, want 3", len(arr.Elements))
		}
	})

	assertGlobal("pi", func(v runtime.Object) {
		if v.(*runtime.NtFloat).Value != 3.141592653589793 {
			t.Errorf("pi: got %f", v.(*runtime.NtFloat).Value)
		}
	})

	assertGlobal("rounded", func(v runtime.Object) {
		if v.(*runtime.NtInteger).Value != 4 {
			t.Errorf("rounded: got %d, want 4", v.(*runtime.NtInteger).Value)
		}
	})
}

func TestRunActorsNt(t *testing.T) {
	runFile(t, "actors.nt")
}

func TestRunRequireNt(t *testing.T) {
	root := projectRoot(t)
	path := filepath.Join(root, "examples", "require", "main.nt")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read main.nt: %v", err)
	}
	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	interp.SetBaseDir(filepath.Dir(path))
	if err := interp.Run(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}
}
