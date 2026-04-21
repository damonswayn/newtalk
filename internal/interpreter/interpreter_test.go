package interpreter

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// evalProgram lexes, parses, and runs the input, then returns the value of the
// first variable found by checking "_result", "_r", and "x" in that order.
func evalProgram(t *testing.T, input string) runtime.Object {
	t.Helper()
	obj, err := tryEvalProgram(input)
	if err != nil {
		t.Fatalf("evalProgram failed: %v", err)
	}
	if obj == nil {
		t.Fatal("evalProgram: no result variable found (tried _result, _r, x)")
	}
	return obj
}

// tryEvalProgram is like evalProgram but returns the error instead of failing.
func tryEvalProgram(input string) (runtime.Object, error) {
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		return nil, err
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		return nil, errs[0]
	}
	interp, err := New(io.Discard, strings.NewReader(""))
	if err != nil {
		return nil, err
	}
	if err := interp.Run(prog); err != nil {
		return nil, err
	}
	env := interp.Globals()
	for _, name := range []string{"_result", "_r", "x"} {
		if val, lookupErr := env.Get(name); lookupErr == nil {
			return val, nil
		}
	}
	return nil, nil
}

func assertInt(t *testing.T, obj runtime.Object, want int64) {
	t.Helper()
	v, ok := obj.(*runtime.NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T (%v)", obj, obj)
	}
	if v.Value != want {
		t.Errorf("got %d, want %d", v.Value, want)
	}
}

func assertFloat(t *testing.T, obj runtime.Object, want float64) {
	t.Helper()
	v, ok := obj.(*runtime.NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T (%v)", obj, obj)
	}
	if math.Abs(v.Value-want) > 1e-9 {
		t.Errorf("got %g, want %g", v.Value, want)
	}
}

func assertString(t *testing.T, obj runtime.Object, want string) {
	t.Helper()
	v, ok := obj.(*runtime.NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T (%v)", obj, obj)
	}
	if v.Value != want {
		t.Errorf("got %q, want %q", v.Value, want)
	}
}

func assertBool(t *testing.T, obj runtime.Object, want bool) {
	t.Helper()
	v, ok := obj.(*runtime.NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T (%v)", obj, obj)
	}
	if v.Value != want {
		t.Errorf("got %v, want %v", v.Value, want)
	}
}

func assertNil(t *testing.T, obj runtime.Object) {
	t.Helper()
	if _, ok := obj.(*runtime.NtNil); !ok {
		t.Fatalf("expected *NtNil, got %T (%v)", obj, obj)
	}
}

func frameBindingValue(t *testing.T, bindings []FrameBinding, name string) string {
	t.Helper()
	for _, binding := range bindings {
		if binding.Name == name {
			return binding.Value
		}
	}
	t.Fatalf("binding %q not found in %+v", name, bindings)
	return ""
}

// captureOutput lexes, parses, and runs the input, returning whatever was
// written to the interpreter's output writer.
func captureOutput(t *testing.T, input string) string {
	t.Helper()
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("captureOutput tokenize failed: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("captureOutput parse failed: %v", errs[0])
	}
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	if err := interp.Run(prog); err != nil {
		t.Fatalf("captureOutput run failed: %v", err)
	}
	return buf.String()
}

// ---------------------------------------------------------------------------
// Literal evaluation, arithmetic, and string concatenation
// ---------------------------------------------------------------------------

func TestEvalIntExpressions(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   int64
	}{
		{"literal", "let x = 42", 42},
		{"arithmetic", "let x = 3 + 4 * 2", 11},
		{"subtraction", "let x = 10 - 3", 7},
		{"division", "let x = 10 / 3", 3},
		{"modulo", "let x = 10 % 3", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertInt(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

func TestEvalFloatExpressions(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   float64
	}{
		{"literal", "let x = 3.14", 3.14},
		{"arithmetic", "let x = 1.5 + 2.5", 4.0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertFloat(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

func TestEvalStringExpressions(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"literal", `let x = "hello"`, "hello"},
		{"concat", `let x = "hello" ++ " world"`, "hello world"},
		{"mixed_concat", `let x = "val=" ++ 42`, "val=42"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertString(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

func TestEvalBoolExpressions(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   bool
	}{
		{"true_literal", "let x = true", true},
		{"false_literal", "let x = false", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertBool(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

func TestEvalNilLiteral(t *testing.T) {
	assertNil(t, evalProgram(t, "let x = nil"))
}

func TestEvalSymbolLiteral(t *testing.T) {
	result := evalProgram(t, "let x = :foo")
	sym, ok := result.(*runtime.NtSymbol)
	if !ok {
		t.Fatalf("expected *NtSymbol, got %T", result)
	}
	if sym.Name != "foo" {
		t.Errorf("got %q, want %q", sym.Name, "foo")
	}
}

// ---------------------------------------------------------------------------
// String interpolation
// ---------------------------------------------------------------------------

func TestStringInterpolationEval(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple",
			input: "let name = \"world\"\nlet _r = \"Hello, #{name}!\"",
			want:  "Hello, world!",
		},
		{
			name:  "expression",
			input: `let _r = "2 + 2 = #{2 + 2}"`,
			want:  "2 + 2 = 4",
		},
		{
			name:  "multiple",
			input: "let a = \"foo\"\nlet b = \"bar\"\nlet _r = \"#{a} and #{b}\"",
			want:  "foo and bar",
		},
		{
			name:  "escaped",
			input: `let _r = "\#{not interpolated}"`,
			want:  "#{not interpolated}",
		},
		{
			name:  "nested_call",
			input: "func greet(name) { return \"hi \" ++ name }\nlet _r = \"#{greet(\"world\")}\"",
			want:  "hi world",
		},
		{
			name:  "non_string_value",
			input: `let _r = "count: #{42}"`,
			want:  "count: 42",
		},
		{
			name:  "bool_value",
			input: `let _r = "is true: #{true}"`,
			want:  "is true: true",
		},
		{
			name:  "nil_value",
			input: `let _r = "value: #{nil}"`,
			want:  "value: nil",
		},
		{
			name:  "empty_segments",
			input: "let x = \"a\"\nlet _r = \"#{x}\"",
			want:  "a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertString(t, evalProgram(t, tt.input), tt.want)
		})
	}
}

// ---------------------------------------------------------------------------
// Unary, comparison, logic, precedence
// ---------------------------------------------------------------------------

func TestEvalUnaryOperators(t *testing.T) {
	t.Run("not_false", func(t *testing.T) {
		assertBool(t, evalProgram(t, "let x = !false"), true)
	})
	t.Run("not_true", func(t *testing.T) {
		assertBool(t, evalProgram(t, "let x = !true"), false)
	})
	t.Run("minus_int", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let x = -42"), -42)
	})
	t.Run("minus_float", func(t *testing.T) {
		assertFloat(t, evalProgram(t, "let x = -3.14"), -3.14)
	})
}

func TestEvalComparisonAndLogic(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   bool
	}{
		{"greater_than", "let x = 3 > 2", true},
		{"less_than_false", "let x = 3 < 2", false},
		{"equal_true", "let x = 5 == 5", true},
		{"not_equal_true", "let x = 5 != 3", true},
		{"and_false", "let x = true && false", false},
		{"or_true", "let x = true || false", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertBool(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

func TestEvalPrecedenceAndParens(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   int64
	}{
		{"precedence", "let x = 1 + 2 * 3", 7},
		{"parens", "let x = (1 + 2) * 3", 9},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertInt(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

// ---------------------------------------------------------------------------
// Variables
// ---------------------------------------------------------------------------

func TestEvalVarReassignment(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 1\nvar _r = x"), 1)
}

func TestEvalUndefinedVariable(t *testing.T) {
	_, err := tryEvalProgram("let x = y")
	if err == nil {
		t.Fatal("expected error for undefined variable")
	}
}

func TestEvalLetCreatesBinding(t *testing.T) {
	assertInt(t, evalProgram(t, "let x = 99"), 99)
}

func TestEvalVarCreatesBinding(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 77"), 77)
}

// ---------------------------------------------------------------------------
// Range
// ---------------------------------------------------------------------------

func TestEvalRange(t *testing.T) {
	result := evalProgram(t, "let x = 1..10")
	r, ok := result.(*runtime.NtRange)
	if !ok {
		t.Fatalf("expected *NtRange, got %T", result)
	}
	if r.Start != 1 || r.End != 10 {
		t.Errorf("got %d..%d, want 1..10", r.Start, r.End)
	}
}

// ---------------------------------------------------------------------------
// Multiple declarations
// ---------------------------------------------------------------------------

func TestEvalMultipleDecls(t *testing.T) {
	input := "let a = 10\nlet b = 20\nlet x = a + b"
	assertInt(t, evalProgram(t, input), 30)
}

// ---------------------------------------------------------------------------
// Error cases
// ---------------------------------------------------------------------------

func TestEvalDivisionByZero(t *testing.T) {
	_, err := tryEvalProgram("let x = 10 / 0")
	if err == nil {
		t.Fatal("expected error for division by zero")
	}
}

func TestEvalUnaryMinusOnString(t *testing.T) {
	_, err := tryEvalProgram(`let x = -"hello"`)
	if err == nil {
		t.Fatal("expected error for unary minus on string")
	}
}

func TestEvalBangOnInt(t *testing.T) {
	_, err := tryEvalProgram("let x = !42")
	if err == nil {
		t.Fatal("expected error for ! on integer")
	}
}

// ---------------------------------------------------------------------------
// Interpreter constructor
// ---------------------------------------------------------------------------

func TestNewRegistersBuiltins(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	val, err := interp.Globals().Get("println")
	if err != nil {
		t.Fatalf("expected println to be defined: %v", err)
	}
	if val == nil {
		t.Fatal("println should not be nil")
	}
}

// ---------------------------------------------------------------------------
// Call stack tracking
// ---------------------------------------------------------------------------

func evalProgramError(t *testing.T, source string) error {
	t.Helper()
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	return interp.Run(prog)
}

func TestStackTraceOnError(t *testing.T) {
	// outer tail-calls inner, so TCO replaces outer's frame with inner's.
	// The stack trace shows inner but not outer (standard TCO behavior).
	src := `
func inner(x) {
    return x + badVar
}
func outer() {
    return inner(1)
}
outer()
`
	err := evalProgramError(t, src)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "at inner") {
		t.Errorf("expected stack trace to contain \"at inner\", got:\n%s", msg)
	}
}

func TestStackTraceOnErrorNonTailCall(t *testing.T) {
	// Non-tail call: outer adds 0 to inner's result, so both frames appear.
	src := `
func inner(x) {
    return x + badVar
}
func outer() {
    return 0 + inner(1)
}
outer()
`
	err := evalProgramError(t, src)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	if !strings.Contains(msg, "at inner") {
		t.Errorf("expected stack trace to contain \"at inner\", got:\n%s", msg)
	}
	if !strings.Contains(msg, "at outer") {
		t.Errorf("expected stack trace to contain \"at outer\", got:\n%s", msg)
	}
}

func TestStackOverflow(t *testing.T) {
	// Non-tail recursion: the addition prevents TCO, so we still overflow.
	src := `
func recurse() {
    return 1 + recurse()
}
recurse()
`
	err := evalProgramError(t, src)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "stack overflow (max 256 frames)") {
		t.Errorf("expected stack overflow error, got: %s", err.Error())
	}
}

func TestStackTraceIncludesBlock(t *testing.T) {
	result := evalProgramError(t, `
		func callBlock(fn) {
			fn.call()
		}
		callBlock({ undefined_var })
	`)
	if result == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(result.Error(), "at <block>") {
		t.Errorf("expected 'at <block>' in stack trace, got: %s", result.Error())
	}
	if !strings.Contains(result.Error(), "at callBlock") {
		t.Errorf("expected 'at callBlock' in stack trace, got: %s", result.Error())
	}
}

func TestStackTraceCapturesFrameSelfAndLocals(t *testing.T) {
	err := evalProgramError(t, `
		class Counter {
			class func new(start) { return self.alloc().init(start) }
			func init(start) {
				self.count = start
				return self
			}
			func explode(delta) {
				let total = self.count + delta
				return total + badVar
			}
		}

		Counter.new(2).explode(3)
	`)
	if err == nil {
		t.Fatal("expected error")
	}

	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("expected RuntimeError, got %T", err)
	}
	if len(runtimeErr.Stack) == 0 {
		t.Fatal("expected stack frames")
	}

	frame := runtimeErr.Stack[0]
	if frame.Name != "Counter.explode" {
		t.Fatalf("frame.Name = %q, want %q", frame.Name, "Counter.explode")
	}
	if frame.Self != "<Counter instance>" {
		t.Fatalf("frame.Self = %q, want %q", frame.Self, "<Counter instance>")
	}
	if got := frameBindingValue(t, frame.Locals, "delta"); got != "3" {
		t.Fatalf("delta binding = %q, want %q", got, "3")
	}
	if got := frameBindingValue(t, frame.Locals, "total"); got != "5" {
		t.Fatalf("total binding = %q, want %q", got, "5")
	}
}

func TestRuntimeErrorIncludesPosition(t *testing.T) {
	src := `let x = badVar`
	err := evalProgramError(t, src)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Position should appear in the error string (line:col format)
	msg := err.Error()
	if !strings.Contains(msg, ":") {
		t.Errorf("expected position in error message, got: %s", msg)
	}
}

func TestDebugTraceLogsExecution(t *testing.T) {
	src := `
func inc(x) {
    return x + 1
}
let x = inc(2)
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}

	var debug bytes.Buffer
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	interp.SetDebug(true, false, &debug)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("Run: %v", err)
	}

	output := debug.String()
	if !strings.Contains(output, "debug[exec]: exec MethodDecl") {
		t.Fatalf("expected method execution trace, got:\n%s", output)
	}
	if !strings.Contains(output, "debug[call]: call inc") {
		t.Fatalf("expected callable trace, got:\n%s", output)
	}
	if !strings.Contains(output, `send "+"`) {
		t.Fatalf("expected message send trace, got:\n%s", output)
	}
}

func TestDebugTraceCategoryFiltersOutput(t *testing.T) {
	src := `
func inc(x) {
    return x + 1
}
let x = inc(2)
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}

	var debug bytes.Buffer
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	interp.SetDebugTrace("call", false, &debug)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("Run: %v", err)
	}

	output := debug.String()
	if !strings.Contains(output, "debug[call]: call inc") {
		t.Fatalf("expected call trace, got:\n%s", output)
	}
	if strings.Contains(output, "debug[send]:") {
		t.Fatalf("did not expect send trace, got:\n%s", output)
	}
	if strings.Contains(output, "debug[exec]:") {
		t.Fatalf("did not expect exec trace, got:\n%s", output)
	}
}

func TestDebugASTDumpLogsProgram(t *testing.T) {
	src := `let x = 42`
	var debug bytes.Buffer
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	interp.SetDebug(false, true, &debug)

	if _, err := interp.Eval(src); err != nil {
		t.Fatalf("Eval: %v", err)
	}

	output := debug.String()
	if !strings.Contains(output, "debug: AST") {
		t.Fatalf("expected AST header, got:\n%s", output)
	}
	if !strings.Contains(output, `"type": "Program"`) {
		t.Fatalf("expected AST dump, got:\n%s", output)
	}
}

// ---------------------------------------------------------------------------
// Control flow
// ---------------------------------------------------------------------------

func TestEvalIfTrue(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 0\nif (true) { x = 1 }\nvar _r = x"), 1)
}

func TestEvalIfFalse(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 0\nif (false) { x = 1 } else { x = 2 }\nvar _r = x"), 2)
}

func TestEvalElseIf(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 0\nif (false) { x = 1 } else if (true) { x = 2 } else { x = 3 }\nvar _r = x"), 2)
}

func TestEvalWhile(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 0\nwhile (x < 5) { x = x + 1 }\nvar _r = x"), 5)
}

func TestEvalFor(t *testing.T) {
	assertInt(t, evalProgram(t, "var s = 0\nfor (i in [1, 2, 3]) { s = s + i }\nvar _r = s"), 6)
}

func TestEvalForOverRange(t *testing.T) {
	assertInt(t, evalProgram(t, "var s = 0\nfor (i in 1..4) { s = s + i }\nvar _r = s"), 6)
}

func TestEvalForRequiresIterable(t *testing.T) {
	_, err := tryEvalProgram(`
		for (i in 42) {
			let _x = i
		}
	`)
	if err == nil {
		t.Fatal("expected error for non-iterable for collection")
	}
	if !strings.Contains(err.Error(), "for-in requires an iterable") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEvalReturn(t *testing.T) {
	assertInt(t, evalProgram(t, "func add(a, b) { return a + b }\nlet _r = add(3, 4)"), 7)
}

func TestEvalAssignment(t *testing.T) {
	assertInt(t, evalProgram(t, "var x = 1\nx = 42\nvar _r = x"), 42)
}

func TestEvalLetReassignmentFails(t *testing.T) {
	_, err := tryEvalProgram("let x = 1\nx = 2")
	if err == nil {
		t.Fatal("expected error for let reassignment")
	}
}

// ---------------------------------------------------------------------------
// Function calls
// ---------------------------------------------------------------------------

func TestEvalFreestandingCall(t *testing.T) {
	output := captureOutput(t, `println("hello")`)
	if output != "hello\n" {
		t.Errorf("got %q", output)
	}
}

// ---------------------------------------------------------------------------
// Blocks
// ---------------------------------------------------------------------------

func TestEvalBlockCall(t *testing.T) {
	assertInt(t, evalProgram(t, "let d = (x) => x * 2\nlet _r = d.call(5)"), 10)
}

func TestEvalBlockClosure(t *testing.T) {
	assertInt(t, evalProgram(t, "let n = 10\nlet add = (x) => x + n\nlet _r = add.call(5)"), 15)
}

func TestEvalBlockClosurePreservesSelf(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Adder {
			var base

			class func new(base) { return self.alloc().init(base) }

			func init(base) {
				self.base = base
				return self
			}

			func makeAdder(delta) {
				return (x) => x + self.base + delta
			}
		}

		let add = Adder.new(10).makeAdder(5)
		let _r = add.call(3)
	`), 18)
}

func TestEvalBlockReturn(t *testing.T) {
	assertInt(t, evalProgram(t, "let f = (x) => { if (x > 0) { return x } else { return 0 } }\nlet _r = f.call(5)"), 5)
}

// ---------------------------------------------------------------------------
// Top-level functions
// ---------------------------------------------------------------------------

func TestEvalFuncNoReturn(t *testing.T) {
	assertNil(t, evalProgram(t, "func noop() { let x = 1 }\nlet _r = noop()"))
}

func TestEvalLocalVarInFunc(t *testing.T) {
	assertInt(t, evalProgram(t, "func double(x) { let result = x * 2\nreturn result }\nlet _r = double(5)"), 10)
}

func TestEvalWhileWithLocalVar(t *testing.T) {
	assertInt(t, evalProgram(t, "var sum = 0\nvar i = 0\nwhile (i < 3) { let inc = 1\nsum = sum + inc\ni = i + 1 }\nvar _r = sum"), 3)
}

// ---------------------------------------------------------------------------
// Scoping and error handling
// ---------------------------------------------------------------------------

func TestEvalTopLevelReturnError(t *testing.T) {
	_, err := tryEvalProgram("return 42")
	if err == nil {
		t.Fatal("expected error for top-level return")
	}
	if !strings.Contains(err.Error(), "outside of function or block") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEvalDuplicateLetError(t *testing.T) {
	_, err := tryEvalProgram("let x = 1\nlet x = 2")
	if err == nil {
		t.Fatal("expected error for duplicate let")
	}
	if !strings.Contains(err.Error(), "already defined") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEvalShortCircuitAnd(t *testing.T) {
	// false && (error-producing-expr) should not evaluate the right side.
	// We test by using an undefined variable on the right — if it's evaluated, it errors.
	assertBool(t, evalProgram(t, "let _r = false && undefinedVar"), false)
}

func TestEvalShortCircuitOr(t *testing.T) {
	// true || (error-producing-expr) should not evaluate the right side.
	assertBool(t, evalProgram(t, "let _r = true || undefinedVar"), true)
}

func TestEvalOrPropagatesRightHandSideError(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	_, err := interp.Eval("let _r = false || undefinedVar")
	if err == nil {
		t.Fatal("expected error for undefined variable on right side of ||")
	}
	if !strings.Contains(err.Error(), "undefined variable") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEvalFuncMissingArgs(t *testing.T) {
	// Calling with fewer args than params — missing params should be nil.
	assertNil(t, evalProgram(t, "func foo(a, b) { return b }\nlet _r = foo(1)"))
}

func TestEvalArrayAtIndex0(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = [10, 20, 30].at(0)"), 10)
}

func TestEvalBlockMissingArgs(t *testing.T) {
	// Block called with fewer args than params — missing params should be nil.
	assertNil(t, evalProgram(t, "let f = (a, b) => b\nlet _r = f.call(1)"))
}

func TestEvalMethodMissingArgs(t *testing.T) {
	// Class method called with fewer args — missing params should be nil.
	assertNil(t, evalProgram(t, `
		class Foo {
			func bar(a, b) { return b }
		}
		let _r = Foo.alloc().bar(1)
	`))
}

func TestEvalMatchElseBodyIsLastValue(t *testing.T) {
	// Match else body should return the value of the last ExprStmt.
	// After a non-ExprStmt, the last value resets to nil.
	assertNil(t, evalProgram(t, `
		func test(v) {
			return match (v) {
				else => {
					var x = 1
				}
			}
		}
		let _r = test(42)
	`))
}

func TestEvalWhileBreaksOnFalseCondition(t *testing.T) {
	// Verify that a while loop actually terminates when condition becomes false.
	// This tests the break path in the while implementation.
	assertInt(t, evalProgram(t, `
		var x = 0
		while (x < 3) {
			x = x + 1
		}
		let _r = x
	`), 3)
}

// ---------------------------------------------------------------------------
// Match expressions
// ---------------------------------------------------------------------------

func TestEvalMatchLiteral(t *testing.T) {
	assertString(t, evalProgram(t, `
        func test(v) {
            return match (v) {
                case 0 => "zero"
                case 1 => "one"
                else => "other"
            }
        }
        let _r = test(1)
    `), "one")
}

func TestEvalMatchElse(t *testing.T) {
	assertString(t, evalProgram(t, `
        func test(v) {
            return match (v) {
                case 0 => "zero"
                else => "other"
            }
        }
        let _r = test(42)
    `), "other")
}

func TestEvalMatchBinding(t *testing.T) {
	assertString(t, evalProgram(t, `
        func test(v) {
            return match (v) {
                case let x => "got " ++ x
            }
        }
        let _r = test(42)
    `), "got 42")
}

func TestEvalMatchNoMatch(t *testing.T) {
	assertNil(t, evalProgram(t, `
        func test(v) {
            return match (v) {
                case 0 => "zero"
            }
        }
        let _r = test(99)
    `))
}

func TestEvalMatchWithRange(t *testing.T) {
	assertString(t, evalProgram(t, `
        func test(v) {
            return match (v) {
                case 1 => "one"
                case 2 => "two"
                else => "big"
            }
        }
        let _r = test(2)
    `), "two")
}

func TestEvalMatchBlockBody(t *testing.T) {
	assertInt(t, evalProgram(t, `
        func test(v) {
            return match (v) {
                case 1 => {
                    let a = 10
                    a + 1
                }
                else => 0
            }
        }
        let _r = test(1)
    `), 11)
}

// ---------------------------------------------------------------------------
// Classes and object construction
// ---------------------------------------------------------------------------

func TestEvalPointClass(t *testing.T) {
	assertInt(t, evalProgram(t, `
        class Point {
            let x: Number
            let y: Number
            class func new(x, y) { return self.alloc().init(x, y) }
            func init(x, y) {
                self.x = x
                self.y = y
                return self
            }
            func + (other: Point) {
                return Point.new(self.x + other.x, self.y + other.y)
            }
        }
        let a = Point.new(1, 2)
        let b = Point.new(3, 4)
        let c = a + b
        let _r = c.x
    `), 4)
}

func TestEvalClassInheritance(t *testing.T) {
	assertString(t, evalProgram(t, `
        class Animal {
            func speak { return "..." }
        }
        class Dog : Animal {
            func speak { return "woof" }
        }
        class Puppy : Dog {}
        let _r = Puppy.alloc().speak
    `), "woof")
}

func TestEvalInheritedClassFunc(t *testing.T) {
	// Class funcs (constructors) should be inherited via metaclass chain.
	assertString(t, evalProgram(t, `
		class Animal {
			let name: String
			class func new(name) { return self.alloc().init(name) }
			func init(name) {
				self.name = name
				return self
			}
			func sound { return "..." }
		}
		class Dog : Animal {
			func sound { return "woof" }
		}
		let d = Dog.new("Rex")
		let _r = d.name ++ " says " ++ d.sound
	`), "Rex says woof")
}

func TestEvalFieldAccess(t *testing.T) {
	assertInt(t, evalProgram(t, `
        class Box {
            let value: Number
            func init(v) {
                self.value = v
                return self
            }
        }
        let b = Box.alloc().init(42)
        let _r = b.value
    `), 42)
}

func TestEvalSelfInMethod(t *testing.T) {
	assertInt(t, evalProgram(t, `
        class Counter {
            var count: Number
            func init {
                self.count = 0
                return self
            }
            func inc {
                self.count = self.count + 1
                return self
            }
        }
        let c = Counter.alloc().init.inc.inc.inc
        let _r = c.count
    `), 3)
}

func TestEvalKeywordMessage(t *testing.T) {
	assertString(t, evalProgram(t, `
        class Greeter {
            func greet(name: String) { return "hello " ++ name }
        }
        let g = Greeter.alloc()
        let _r = g.greet(name: "world")
    `), "hello world")
}

func TestEvalInheritedMethod(t *testing.T) {
	assertString(t, evalProgram(t, `
        class Base {
            func greet { return "hi" }
        }
        class Child : Base {}
        let _r = Child.alloc().greet
    `), "hi")
}

// ---------------------------------------------------------------------------
// Error paths and edge cases
// ---------------------------------------------------------------------------

func TestEvalDoesNotUnderstand(t *testing.T) {
	assertString(t, evalProgram(t, `
		class Proxy {
			func doesNotUnderstand(selector) {
				return "caught: " ++ selector
			}
		}
		let p = Proxy.alloc()
		let _r = p.anything
	`), "caught: anything")
}

func TestEvalDoesNotUnderstandWithArgs(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Logger {
			func doesNotUnderstand(selector, a, b) {
				return a + b
			}
		}
		let _r = Logger.alloc().add(3, 4)
	`), 7)
}

func TestEvalDoesNotUnderstandWithMessageObject(t *testing.T) {
	assertString(t, evalProgram(t, `
		class Proxy {
			func doesNotUnderstand(message: Message) {
				return message.selectorString ++ ":" ++ message.argumentCount.toString
			}
		}
		let _r = Proxy.alloc().greet("Ada")
	`), "greet:1")
}

func TestEvalDoesNotUnderstandMessageCanForward(t *testing.T) {
	assertString(t, evalProgram(t, `
		class Target {
			func greet(name) {
				return "hi " ++ name
			}
		}
		class Proxy {
			func init(target) {
				self.target = target
				return self
			}
			func doesNotUnderstand(message: Message) {
				return message.sendTo(self.target)
			}
		}
		let _r = Proxy.alloc().init(Target.alloc()).greet("Ada")
	`), "hi Ada")
}

func TestEvalRespondsToAndPerform(t *testing.T) {
	assertString(t, evalProgram(t, `
		class Greeter {
			func hello { return "hi" }
		}
		let g = Greeter.alloc()
		var result = "missing"
		if (g.respondsTo(:hello)) {
			result = g.perform(:hello)
		}
		let _r = result
	`), "hi")
}

func TestEvalCascadeSendsReuseReceiver(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let xs = [1, 2]
		let _r = xs.push(3); push(4); length
	`), 4)
}

func TestEvalPerformWithArguments(t *testing.T) {
	assertString(t, evalProgram(t, `
		class Greeter {
			func greet(name) { return "hi " ++ name }
		}
		let g = Greeter.alloc()
		let _r = g.performWithArguments(:greet, ["world"])
	`), "hi world")
}

func TestEvalSelectorsAndClassName(t *testing.T) {
	assertBool(t, evalProgram(t, `
		class Greeter {
			func hello { return "hi" }
		}
		let g = Greeter.alloc()
		var sawHello = false
		var sawRespondsTo = false
		g.selectors.each((sel) => {
			if (sel == :hello) { sawHello = true }
			if (sel == :respondsTo) { sawRespondsTo = true }
		})
		let _r = g.className == "Greeter" && sawHello && sawRespondsTo
	`), true)
}

func TestEvalClassBrowserMessages(t *testing.T) {
	assertBool(t, evalProgram(t, `
		protocol Printable {
			func toString -> String
		}

		class Animal {
			func speak { return "?" }
		}

		class Dog : Animal implements Printable {
			class func species { return "dog" }
			func bark { return "woof" }
			func toString -> String { return "dog" }
		}

		var sawSpeak = false
		var sawBark = false
		var sawSpecies = false
		var sawPrintable = false
		Dog.instanceSelectors.each((sel) => {
			if (sel == :speak) { sawSpeak = true }
			if (sel == :bark) { sawBark = true }
		})
		Dog.classSelectors.each((sel) => {
			if (sel == :species) { sawSpecies = true }
		})
		Dog.protocols.each((name) => {
			if (name == "Printable") { sawPrintable = true }
		})
		let barkSource = Dog.methodSource(:bark)
		let speciesSource = Dog.classMethodSource(:species)
		let definesBark = Dog.defines(:bark)
		let definesSpeak = Dog.defines(:speak)
		let definesSpecies = Dog.definesClass(:species)
		let _r = Dog.name == "Dog" &&
			Dog.superclass.name == "Animal" &&
			sawSpeak && sawBark && sawSpecies && sawPrintable &&
			definesBark && !definesSpeak && definesSpecies &&
			barkSource.contains("func bark") &&
			speciesSource.contains("class func species") &&
			Dog.methodSource(:missing) == nil
	`), true)
}

func TestEvalRangeStartNotInteger(t *testing.T) {
	_, err := tryEvalProgram(`let x = "a"..10`)
	if err == nil {
		t.Fatal("expected error for non-integer range start")
	}
}

func TestEvalRangeEndNotInteger(t *testing.T) {
	_, err := tryEvalProgram(`let x = 1.."b"`)
	if err == nil {
		t.Fatal("expected error for non-integer range end")
	}
}

func TestEvalForOnNonIterable(t *testing.T) {
	_, err := tryEvalProgram(`for (x in 42) { }`)
	if err == nil {
		t.Fatal("expected error for for-in on integer")
	}
}

func TestEvalUnknownSuperclass(t *testing.T) {
	_, err := tryEvalProgram(`class Child : Missing {}`)
	if err == nil {
		t.Fatal("expected error for unknown superclass")
	}
}

func TestEvalSuperclassNotAClass(t *testing.T) {
	_, err := tryEvalProgram(`let x = 42
class Child : x {}`)
	if err == nil {
		t.Fatal("expected error for non-class superclass")
	}
}

func TestEvalFieldAssignOnNonInstance(t *testing.T) {
	_, err := tryEvalProgram(`
		let x = 42
		x.field = 5
	`)
	if err == nil {
		t.Fatal("expected error for field assignment on non-instance")
	}
}

func TestEvalCallNonCallable(t *testing.T) {
	_, err := tryEvalProgram(`let x = 42
x.call(1)`)
	if err == nil {
		t.Fatal("expected error for calling non-callable")
	}
}

func TestEvalFreestandingCallNonCallable(t *testing.T) {
	_, err := tryEvalProgram(`let x = 42
x(1)`)
	if err == nil {
		t.Fatal("expected error for freestanding call on non-callable")
	}
}

func TestEvalUnknownMessageOnInt(t *testing.T) {
	_, err := tryEvalProgram(`let _r = 42.bogus`)
	if err == nil {
		t.Fatal("expected error for unknown message on integer")
	}
}

func TestEvalUnaryBangOnInt(t *testing.T) {
	_, err := tryEvalProgram(`let _r = !42`)
	if err == nil {
		t.Fatal("expected error for ! on integer")
	}
}

func TestEvalTraitProvidedMethod(t *testing.T) {
	assertString(t, evalProgram(t, `
		trait Printable {
			func toString { return "<object>" }
		}
		class Foo : Printable {}
		let _r = Foo.alloc().toString
	`), "<object>")
}

func TestEvalTraitRequiredMethodSatisfied(t *testing.T) {
	assertString(t, evalProgram(t, `
		trait Greetable {
			require func name -> String
			func greet { return "hello, " ++ self.name }
		}
		class Person : Greetable {
			func init(n) {
				self.myName = n
				return self
			}
			func name { return self.myName }
		}
		let _r = Person.alloc().init("Alice").greet
	`), "hello, Alice")
}

func TestEvalTraitRequiredMethodMissing(t *testing.T) {
	_, err := tryEvalProgram(`
		trait Greetable {
			require func name -> String
		}
		class Broken : Greetable {}
	`)
	if err == nil {
		t.Fatal("expected error for missing required method")
	}
	if !strings.Contains(err.Error(), "does not implement") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestEvalMultipleTraits(t *testing.T) {
	assertString(t, evalProgram(t, `
		trait A { func a { return "a" } }
		trait B { func b { return "b" } }
		class Both : A + B {}
		let obj = Both.alloc()
		let _r = obj.a ++ obj.b
	`), "ab")
}

func TestEvalTraitMethodOverriddenByClass(t *testing.T) {
	assertString(t, evalProgram(t, `
			trait Default { func value { return "default" } }
			class Custom : Default {
				func value { return "custom" }
			}
			let _r = Custom.alloc().value
		`), "custom")
}

func TestEvalProtocolDeclIsRuntimeNoOp(t *testing.T) {
	assertString(t, evalProgram(t, `
			protocol Printable {
				func toString -> String
			}
			class Pair implements Printable {
				func toString -> String { return "pair" }
			}
			let _r = Pair.alloc().toString
		`), "pair")
}

func TestEvalDuplicateVarError(t *testing.T) {
	_, err := tryEvalProgram(`var x = 1
var x = 2`)
	if err == nil {
		t.Fatal("expected error for duplicate var")
	}
}

func TestEvalTopLevelIfExecution(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var x = 0
		if (true) { x = 1 }
		let _r = x
	`), 1)
}

func TestEvalTopLevelWhileExecution(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var x = 0
		while (x < 3) { x = x + 1 }
		let _r = x
	`), 3)
}

func TestEvalTopLevelForExecution(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var s = 0
		for (i in [1, 2, 3]) { s = s + i }
		let _r = s
	`), 6)
}

func TestEvalSelfMethodCall(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Calc {
			func double(x) { return x * 2 }
			func quadruple(x) { return self.double(self.double(x)) }
		}
		let _r = Calc.alloc().quadruple(3)
	`), 12)
}

func TestEvalInstanceFieldUndefined(t *testing.T) {
	_, err := tryEvalProgram(`
		class Foo {}
		let f = Foo.alloc()
		let _r = f.missing
	`)
	if err == nil {
		t.Fatal("expected error for accessing undefined field")
	}
}

func TestEvalEmptyFuncBody(t *testing.T) {
	assertNil(t, evalProgram(t, `
		func noop {}
		let _r = noop()
	`))
}

func TestEvalNestedBlocks(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let outer = (x) => {
			let inner = (y) => x + y
			inner.call(10)
		}
		let _r = outer.call(5)
	`), 15)
}

func TestEvalBinaryExprErrorPropagation(t *testing.T) {
	// Error in binary expr right side
	_, err := tryEvalProgram(`let _r = 1 + undefined_var`)
	if err == nil {
		t.Fatal("expected error for undefined var in binary expr")
	}
}

func TestEvalIfConditionError(t *testing.T) {
	_, err := tryEvalProgram(`if (undefined_var) { }`)
	if err == nil {
		t.Fatal("expected error for undefined var in if condition")
	}
}

func TestEvalWhileConditionError(t *testing.T) {
	_, err := tryEvalProgram(`while (undefined_var) { }`)
	if err == nil {
		t.Fatal("expected error for undefined var in while condition")
	}
}

func TestEvalForCollectionError(t *testing.T) {
	_, err := tryEvalProgram(`for (x in undefined_var) { }`)
	if err == nil {
		t.Fatal("expected error for undefined var in for collection")
	}
}

// ---------------------------------------------------------------------------
// Modules, import, export
// ---------------------------------------------------------------------------

func TestEvalModuleDecl(t *testing.T) {
	assertString(t, evalProgram(t, `
		module Greeting { let message = "hello" }
		let _r = Greeting.message
	`), "hello")
}

func TestEvalModuleWithClass(t *testing.T) {
	assertInt(t, evalProgram(t, `
		module Geometry {
			class Point {
				let x: Number
				let y: Number
				class func new(x, y) { return self.alloc().init(x, y) }
				func init(x, y) {
					self.x = x
					self.y = y
					return self
				}
			}
		}
		let p = Geometry.Point.new(3, 4)
		let _r = p.x
	`), 3)
}

func TestEvalImportFromModule(t *testing.T) {
	assertInt(t, evalProgram(t, `
		module Geometry {
			class Point {
				let x: Number
				class func new(x) { return self.alloc().init(x) }
				func init(x) {
					self.x = x
					return self
				}
			}
		}
		import Geometry.Point
		let _r = Point.new(42).x
	`), 42)
}

func TestEvalImportModule(t *testing.T) {
	assertString(t, evalProgram(t, `
		module Greeting { let msg = "hi" }
		import Greeting
		let _r = Greeting.msg
	`), "hi")
}

func TestEvalExportIsTransparent(t *testing.T) {
	assertInt(t, evalProgram(t, `
		module M { export let x = 42 }
		let _r = M.x
	`), 42)
}

func TestEvalImportUnknownModule(t *testing.T) {
	_, err := tryEvalProgram(`import Missing.Foo`)
	if err == nil {
		t.Fatal("expected error for importing from unknown module")
	}
}

func TestEvalImportUnknownMember(t *testing.T) {
	_, err := tryEvalProgram(`
		module M { let x = 1 }
		import M.missing
	`)
	if err == nil {
		t.Fatal("expected error for importing unknown member")
	}
}

// ---------------------------------------------------------------------------
// String methods (split, trim, contains, toUpper, toLower)
// ---------------------------------------------------------------------------

func TestEvalStringMethods(t *testing.T) {
	t.Run("split_length", func(t *testing.T) {
		assertInt(t, evalProgram(t, `let _r = "a,b,c".split(",").length`), 3)
	})
	t.Run("trim", func(t *testing.T) {
		assertString(t, evalProgram(t, `let _r = "  hello  ".trim`), "hello")
	})
	t.Run("contains", func(t *testing.T) {
		assertBool(t, evalProgram(t, `let _r = "hello world".contains("world")`), true)
	})
	t.Run("to_upper", func(t *testing.T) {
		assertString(t, evalProgram(t, `let _r = "hello".toUpper`), "HELLO")
	})
}

// ---------------------------------------------------------------------------
// Array higher-order methods
// ---------------------------------------------------------------------------

func TestEvalArrayHigherOrder(t *testing.T) {
	t.Run("map", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = [1, 2, 3].map((x) => x * 2).at(1)"), 4)
	})
	t.Run("filter", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = [1, 2, 3, 4].filter((x) => x % 2 == 0).length"), 2)
	})
	t.Run("reduce", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = [1, 2, 3, 4].reduce(0, (acc, x) => acc + x)"), 10)
	})
	t.Run("first", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = [10, 20, 30].first"), 10)
	})
	t.Run("last", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = [10, 20, 30].last"), 30)
	})
	t.Run("is_empty_true", func(t *testing.T) {
		assertBool(t, evalProgram(t, "let _r = [].isEmpty"), true)
	})
	t.Run("is_empty_false", func(t *testing.T) {
		assertBool(t, evalProgram(t, "let _r = [1].isEmpty"), false)
	})
	t.Run("first_empty_is_nil", func(t *testing.T) {
		assertNil(t, evalProgram(t, "let _r = [].first"))
	})
	t.Run("last_empty_is_nil", func(t *testing.T) {
		assertNil(t, evalProgram(t, "let _r = [].last"))
	})
}

// ---------------------------------------------------------------------------
// Integer and Float abs/min/max
// ---------------------------------------------------------------------------

func TestEvalIntegerNumericMethods(t *testing.T) {
	t.Run("abs_negative", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let x = -5\nlet _r = x.abs"), 5)
	})
	t.Run("abs_positive", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = 5.abs"), 5)
	})
	t.Run("min", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = 3.min(7)"), 3)
	})
	t.Run("max", func(t *testing.T) {
		assertInt(t, evalProgram(t, "let _r = 3.max(7)"), 7)
	})
}

func TestEvalFloatNumericMethods(t *testing.T) {
	t.Run("abs", func(t *testing.T) {
		assertFloat(t, evalProgram(t, "let x = -3.14\nlet _r = x.abs"), 3.14)
	})
	t.Run("min", func(t *testing.T) {
		assertFloat(t, evalProgram(t, "let _r = 1.5.min(2.5)"), 1.5)
	})
	t.Run("max", func(t *testing.T) {
		assertFloat(t, evalProgram(t, "let _r = 1.5.max(2.5)"), 2.5)
	})
}

// ---------------------------------------------------------------------------
// Math module
// ---------------------------------------------------------------------------

func TestEvalMathPi(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.pi"), 3.141592653589793)
}

func TestEvalMathE(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.e"), 2.718281828459045)
}

func TestEvalMathFloor(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.floor(3.7)"), 3)
}

func TestEvalMathCeil(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.ceil(3.2)"), 4)
}

func TestEvalMathRound(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.round(3.5)"), 4)
}

func TestEvalMathRoundDown(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.round(3.4)"), 3)
}

func TestEvalMathFloorNegative(t *testing.T) {
	assertInt(t, evalProgram(t, "let x = -3.2\nlet _r = Math.floor(x)"), -4)
}

func TestEvalMathCeilNegative(t *testing.T) {
	assertInt(t, evalProgram(t, "let x = -3.8\nlet _r = Math.ceil(x)"), -3)
}

// ---------------------------------------------------------------------------
// readLine, clock, FileStream, regex builtins
// ---------------------------------------------------------------------------

func TestEvalReadLine(t *testing.T) {
	tokens, err := lexer.Tokenize("let _r = readLine()")
	if err != nil {
		t.Fatalf("lex: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs[0])
	}
	interp := newTestInterpreter(t, io.Discard, strings.NewReader("hello from stdin\n"))
	if err := interp.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	val, _ := interp.Globals().Get("_r")
	if val.(*runtime.NtString).Value != "hello from stdin" {
		t.Errorf("got %q", val.String())
	}
}

func TestEvalClock(t *testing.T) {
	result := evalProgram(t, "let _r = clock()")
	f, ok := result.(*runtime.NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}
	if f.Value < 1000000000 {
		t.Errorf("clock too small: %f", f.Value)
	}
}

func TestEvalFileStreamRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/test.txt"
	src := fmt.Sprintf(`
		let f = FileStream.create("%s")
		f.write("hello newtalk")
		f.close
		let r = FileStream.open("%s")
		let _r = r.contents
		r.close
	`, path, path)
	result := evalProgram(t, src)
	if result.(*runtime.NtString).Value != "hello newtalk" {
		t.Errorf("got %q", result.String())
	}
}

func TestEvalFileStreamExists(t *testing.T) {
	assertBool(t, evalProgram(t, `let _r = FileStream.exists("/nonexistent")`), false)
}

func TestEvalRegexMatch(t *testing.T) {
	assertBool(t, evalProgram(t, `let _r = "hello123".matchesRegex("[0-9]+")`), true)
}

func TestEvalRegexReplace(t *testing.T) {
	assertString(t, evalProgram(t, `let _r = "hello world".replaceRegex("[aeiou]", "*")`), "h*ll* w*rld")
}

func TestEvalRegexFindAll(t *testing.T) {
	assertInt(t, evalProgram(t, `let _r = "a1b2c3".findAllRegex("[0-9]").length`), 3)
}

// ---------------------------------------------------------------------------
// Class reopening
// ---------------------------------------------------------------------------

func TestEvalClassReopening(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Counter {
			func value { return 42 }
		}
		class Counter {
			func doubled { return 84 }
		}
		let _r = Counter.alloc().doubled
	`), 84)
}

func TestEvalClassReopeningPreservesExisting(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Foo {
			func a { return 1 }
		}
		class Foo {
			func b { return 2 }
		}
		let f = Foo.alloc()
		let _r = f.a + f.b
	`), 3)
}

func TestEvalClassReopeningOverride(t *testing.T) {
	assertString(t, evalProgram(t, `
		class Greet {
			func hello { return "hi" }
		}
		class Greet {
			func hello { return "hey" }
		}
		let _r = Greet.alloc().hello
	`), "hey")
}

func TestEvalReopenBuiltinArray(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Array {
			func second { return self.at(1) }
		}
		let _r = [10, 20, 30].second
	`), 20)
}

func TestEvalReopenBuiltinInteger(t *testing.T) {
	assertInt(t, evalProgram(t, `
		class Integer {
			func double { return self + self }
		}
		let _r = 21.double
	`), 42)
}

// ---------------------------------------------------------------------------
// Try / Catch / Throw / Finally
// ---------------------------------------------------------------------------

func TestTryCatchBasic(t *testing.T) {
	assertString(t, evalProgram(t, `
		var _r = "not caught"
		try {
			throw "oops"
		} catch (e) {
			_r = e
		}
	`), "oops")
}

func TestTryCatchDoesNotCatchNoThrow(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var _r = 0
		try {
			_r = 42
		} catch (e) {
			_r = -1
		}
	`), 42)
}

func TestThrowNil(t *testing.T) {
	assertNil(t, evalProgram(t, `
		var _r = "not nil"
		try {
			throw nil
		} catch (e) {
			_r = e
		}
	`))
}

func TestTryCatchFinally(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var _r = 0
		try {
			throw "err"
		} catch (e) {
			_r = 1
		} finally {
			_r = _r + 10
		}
	`), 11)
}

func TestFinallyRunsWithoutThrow(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var _r = 0
		try {
			_r = 1
		} catch (e) {
			_r = -1
		} finally {
			_r = _r + 10
		}
	`), 11)
}

func TestUncaughtThrow(t *testing.T) {
	err := evalProgramError(t, `throw "boom"`)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "uncaught exception") {
		t.Errorf("expected 'uncaught exception', got: %s", err.Error())
	}
}

func TestReturnInsideTryWithFinally(t *testing.T) {
	// Return value propagates through finally.
	assertInt(t, evalProgram(t, `
		func doWork() {
			try {
				return 42
			} catch (e) {
				return -1
			} finally {
				let x = 1
			}
		}
		let _r = doWork()
	`), 42)

	// Finally side effect happens.
	assertInt(t, evalProgram(t, `
		var log = 0
		func doWork() {
			try {
				return 42
			} catch (e) {
				return -1
			} finally {
				log = 99
			}
		}
		doWork()
		let _r = log
	`), 99)
}

func TestFinallyErrorOverridesEarlierControlFlow(t *testing.T) {
	err := evalProgramError(t, `
		func doWork() {
			try {
				return 42
			} catch (e) {
				return -1
			} finally {
				throw "final"
			}
		}
		doWork()
	`)
	if err == nil {
		t.Fatal("expected error from finally")
	}
	if !strings.Contains(err.Error(), "final") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNestedTryCatch(t *testing.T) {
	assertString(t, evalProgram(t, `
		var _r = ""
		try {
			try {
				throw "inner"
			} catch (e) {
				_r = e
				throw "outer"
			}
		} catch (e) {
			_r = _r ++ " " ++ e
		}
	`), "inner outer")
}

// ---------------------------------------------------------------------------
// Expanded stdlib Array methods
// ---------------------------------------------------------------------------

func TestStdlibExpandedArrayMethods(t *testing.T) {
	t.Run("Array.flatMap", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [1, 2, 3].flatMap((x) => [x, x * 10]).length
        `), 6)
	})

	t.Run("Array.flatMap_values", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [1, 2].flatMap((x) => [x, x * 10]).at(2)
        `), 2)
	})

	t.Run("Array.contains_true", func(t *testing.T) {
		assertBool(t, evalProgram(t, `
            let _r = [1, 2, 3].contains(2)
        `), true)
	})

	t.Run("Array.contains_false", func(t *testing.T) {
		assertBool(t, evalProgram(t, `
            let _r = [1, 2, 3].contains(99)
        `), false)
	})

	t.Run("Array.indexOf_found", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [10, 20, 30].indexOf(20)
        `), 1)
	})

	t.Run("Array.indexOf_notFound", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [10, 20, 30].indexOf(99)
        `), -1)
	})

	t.Run("Array.reverse", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [1, 2, 3].reverse.at(0)
        `), 3)
	})

	t.Run("Array.reverse_length", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [1, 2, 3].reverse.length
        `), 3)
	})

	t.Run("Array.zip", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let pairs = [1, 2].zip([10, 20])
            let _r = pairs.at(0).at(1)
        `), 10)
	})

	t.Run("Array.zip_uneven", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [1, 2, 3].zip([10]).length
        `), 1)
	})

	t.Run("Array.sort_endToEnd", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [3, 1, 2].sort().at(0)
        `), 1)
	})

	t.Run("Array.sort_custom", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
            let _r = [1, 3, 2].sort((a, b) => a > b).at(0)
        `), 3)
	})
}

// ---------------------------------------------------------------------------
// Eval() tests
// ---------------------------------------------------------------------------

func TestEvalReturnsExpressionValue(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	result, err := interp.Eval("2 + 3")
	if err != nil {
		t.Fatal(err)
	}
	assertInt(t, result, 5)
}

func TestEvalReturnsNilForDeclaration(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	result, err := interp.Eval("let x = 42")
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result.(*runtime.NtNil); !ok {
		t.Errorf("expected nil, got %T", result)
	}
}

func TestEvalPersistsState(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	_, err := interp.Eval("let x = 42")
	if err != nil {
		t.Fatal(err)
	}
	result, err := interp.Eval("x + 8")
	if err != nil {
		t.Fatal(err)
	}
	assertInt(t, result, 50)
}

func TestBuiltinClassReopenDoesNotLeakAcrossInterpreters(t *testing.T) {
	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval(`
		class Integer {
			func double { return self * 2 }
		}
	`); err != nil {
		t.Fatalf("reopen Integer in interp1: %v", err)
	}

	result, err := interp1.Eval("21.double")
	if err != nil {
		t.Fatalf("eval interp1 double: %v", err)
	}
	assertInt(t, result, 42)

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp2.Eval("21.double"); err == nil {
		t.Fatal("expected interp2 to reject Integer.double from interp1")
	}
}

func TestBuiltinClassReopenSurvivesNewInterpreterCreation(t *testing.T) {
	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval(`
		class Integer {
			func double { return self * 2 }
		}
	`); err != nil {
		t.Fatalf("reopen Integer in interp1: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp2.Eval("let noop = 1"); err != nil {
		t.Fatalf("interp2 smoke eval: %v", err)
	}

	result, err := interp1.Eval("21.double")
	if err != nil {
		t.Fatalf("eval interp1 double after interp2 creation: %v", err)
	}
	assertInt(t, result, 42)
}

// ---------------------------------------------------------------------------
// Spawn / Await
// ---------------------------------------------------------------------------

func TestSpawnAndAwait(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let f = spawn { 2 + 3 }
		let _r = await f
	`), 5)
}

func TestSpawnBlock(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let work = { 10 * 10 }
		let f = spawn work
		let _r = await f
	`), 100)
}

func TestSpawnWithThrow(t *testing.T) {
	assertString(t, evalProgram(t, `
		let f = spawn { throw "boom" }
		var _r = "no error"
		try {
			await f
		} catch (e) {
			_r = "caught"
		}
	`), "caught")
}

func TestAwaitNonFutureError(t *testing.T) {
	_, err := tryEvalProgram(`let _r = await 42`)
	if err == nil {
		t.Fatal("expected error for awaiting a non-future")
	}
	if !strings.Contains(err.Error(), "await expects a future") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFutureDoneEndToEnd(t *testing.T) {
	assertBool(t, evalProgram(t, `
		let f = spawn { 42 }
		await f
		let _r = f.done
	`), true)
}

func TestMultipleSpawns(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let f1 = spawn { 10 }
		let f2 = spawn { 20 }
		let f3 = spawn { 30 }
		let _r = (await f1) + (await f2) + (await f3)
	`), 60)
}

func TestFutureDebugTraceIncludesIDs(t *testing.T) {
	src := `
		let f = spawn { 2 + 3 }
		let _r = await f
	`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}

	var debug bytes.Buffer
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	interp.SetDebugTrace("future", false, &debug)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("Run: %v", err)
	}

	output := debug.String()
	if !strings.Contains(output, "future#") {
		t.Fatalf("expected future ID trace, got:\n%s", output)
	}
	if !strings.Contains(output, "await future#") {
		t.Fatalf("expected await trace, got:\n%s", output)
	}
}

// ---------------------------------------------------------------------------
// Actor tests
// ---------------------------------------------------------------------------

func TestActorBasic(t *testing.T) {
	assertInt(t, evalProgram(t, `
		actor Counter {
			var count = 0
			func increment() {
				count = count + 1
			}
			func get() {
				return count
			}
		}
		let c = Counter.new()
		c.increment()
		c.increment()
		let _r = await c.get()
	`), 2)
}

func TestActorWithInit(t *testing.T) {
	assertString(t, evalProgram(t, `
		actor Greeter {
			var name
			func init(n) {
				name = n
			}
			func greet() {
				return "Hello, #{name}"
			}
		}
		let g = Greeter.new("World")
		let _r = await g.greet()
	`), "Hello, World")
}

func TestActorMethodDefaultParameter(t *testing.T) {
	assertInt(t, evalProgram(t, `
		actor Counter {
			func add(n = 5) {
				return n + 1
			}
		}
		let c = Counter.new()
		let _r = await c.add()
	`), 6)
}

func TestActorIsolation(t *testing.T) {
	assertInt(t, evalProgram(t, `
		actor Counter {
			var count = 0
			func increment() { count = count + 1 }
			func get() { return count }
		}
		let a = Counter.new()
		let b = Counter.new()
		a.increment()
		a.increment()
		a.increment()
		b.increment()
		let _r = await a.get()
	`), 3)
}

func TestActorMethodError(t *testing.T) {
	assertString(t, evalProgram(t, `
		actor Faulty {
			func explode() {
				throw "kaboom"
			}
		}
		let f = Faulty.new()
		var _r = "no error"
		try {
			await f.explode()
		} catch (e) {
			_r = "caught"
		}
	`), "caught")
}

func TestActorDebugTraceIncludesIDs(t *testing.T) {
	src := `
		actor Counter {
			func get() { return 1 }
		}
		let c = Counter.new()
		let _r = await c.get()
	`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}

	var debug bytes.Buffer
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	interp.SetDebugTrace("actor", false, &debug)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("Run: %v", err)
	}

	output := debug.String()
	if !strings.Contains(output, "actor#") {
		t.Fatalf("expected actor ID trace, got:\n%s", output)
	}
	if !strings.Contains(output, `send "get" to actor#`) {
		t.Fatalf("expected actor send trace, got:\n%s", output)
	}
}

func TestActorFireAndForget(t *testing.T) {
	assertInt(t, evalProgram(t, `
		actor Acc {
			var total = 0
			func add(n) { total = total + n }
			func get() { return total }
		}
		let a = Acc.new()
		a.add(10)
		a.add(20)
		let _r = await a.get()
	`), 30)
}

// ---------------------------------------------------------------------------
// require tests
// ---------------------------------------------------------------------------

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	os.MkdirAll(filepath.Dir(path), 0755)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", name, err)
	}
}

func evalFile(t *testing.T, dir, name string) runtime.Object {
	t.Helper()
	path := filepath.Join(dir, name)
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", name, err)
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
	interp.SetBaseDir(dir)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("runtime error: %v", err)
	}
	val, err := interp.Globals().Get("_r")
	if err != nil {
		t.Fatalf("_r not defined: %v", err)
	}
	return val
}

func TestRequireBasic(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "utils.nt", `let PI = 3`)
	writeFile(t, dir, "main.nt", `
require "utils.nt"
let _r = PI
`)
	assertInt(t, evalFile(t, dir, "main.nt"), 3)
}

func TestRequireNested(t *testing.T) {
	dir := t.TempDir()
	// helpers.nt lives in lib/ and defines a value.
	writeFile(t, dir, "lib/helpers.nt", `let ANSWER = 42`)
	// lib/utils.nt requires helpers.nt relative to itself.
	writeFile(t, dir, "lib/utils.nt", `
require "helpers.nt"
`)
	// main.nt requires lib/utils.nt; ANSWER must be visible after transitive load.
	writeFile(t, dir, "main.nt", `
require "lib/utils.nt"
let _r = ANSWER
`)
	assertInt(t, evalFile(t, dir, "main.nt"), 42)
}

func TestRequireLoadOnce(t *testing.T) {
	dir := t.TempDir()
	// side_effect.nt defines a mutable counter and increments it.
	writeFile(t, dir, "counter.nt", `
var sideCount = 0
sideCount = sideCount + 1
`)
	writeFile(t, dir, "main.nt", `
require "counter.nt"
require "counter.nt"
let _r = sideCount
`)
	// Even though required twice, side effect runs only once.
	assertInt(t, evalFile(t, dir, "main.nt"), 1)
}

func TestRequireCircular(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.nt", `
var visitedA = 1
require "b.nt"
`)
	writeFile(t, dir, "b.nt", `
var visitedB = 1
require "a.nt"
`)
	writeFile(t, dir, "main.nt", `
require "a.nt"
let _r = visitedA
`)
	// Must not loop infinitely; both files define their var exactly once.
	assertInt(t, evalFile(t, dir, "main.nt"), 1)
}

func TestRequireFileNotFound(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "main.nt", `require "missing.nt"`)

	path := filepath.Join(dir, "main.nt")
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
	interp.SetBaseDir(dir)
	runErr := interp.Run(prog)
	if runErr == nil {
		t.Fatal("expected error for missing file, got nil")
	}
	if !strings.Contains(runErr.Error(), "cannot read") {
		t.Errorf("expected 'cannot read' in error, got: %v", runErr)
	}
}

func TestRequireErrorInFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "bad.nt", `let x = undefinedVar`)
	writeFile(t, dir, "main.nt", `require "bad.nt"`)

	path := filepath.Join(dir, "main.nt")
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
	interp.SetBaseDir(dir)
	runErr := interp.Run(prog)
	if runErr == nil {
		t.Fatal("expected error from bad.nt, got nil")
	}
	if !strings.Contains(runErr.Error(), "bad.nt") {
		t.Errorf("expected 'bad.nt' in error message, got: %v", runErr)
	}
}

func TestRequireCanRetryAfterFailure(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "bad.nt", `let broken = (`)
	writeFile(t, dir, "main.nt", `
require "bad.nt"
let _r = recovered
`)

	path := filepath.Join(dir, "main.nt")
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
	interp.SetBaseDir(dir)

	runErr := interp.Run(prog)
	if runErr == nil {
		t.Fatal("expected error from bad.nt, got nil")
	}

	writeFile(t, dir, "bad.nt", `let recovered = 42`)

	if err := interp.Run(prog); err != nil {
		t.Fatalf("expected require retry to succeed, got: %v", err)
	}

	result, err := interp.Globals().Get("_r")
	if err != nil {
		t.Fatalf("_r not defined after retry: %v", err)
	}
	assertInt(t, result, 42)
}

// ---------------------------------------------------------------------------
// for-in iterator protocol
// ---------------------------------------------------------------------------

func TestForInWithIterator(t *testing.T) {
	// Arrays and ranges should still work with for-in via the iterator protocol.
	tests := []struct {
		name  string
		input string
		want  int64
	}{
		{
			name: "array",
			input: `
				var _result = 0
				for (x in [10, 20, 30]) {
					_result = _result + x
				}
			`,
			want: 60,
		},
		{
			name: "range",
			input: `
				var _result = 0
				for (i in 0..5) {
					_result = _result + i
				}
			`,
			want: 10,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertInt(t, evalProgram(t, tt.input), tt.want)
		})
	}
}

func TestForInCustomIterable(t *testing.T) {
	input := `
		class Pair {
			class func new(a, b) { return self.alloc().init(a, b) }
			func init(a, b) {
				self.a = a
				self.b = b
				return self
			}
			func iterator() {
				return PairIterator.new(self)
			}
		}
		class PairIterator {
			class func new(pair) { return self.alloc().init(pair) }
			func init(pair) {
				self.pair = pair
				self.index = 0
				return self
			}
			func next() {
				if (self.index == 0) {
					self.index = 1
					return self.pair.a
				}
				if (self.index == 1) {
					self.index = 2
					return self.pair.b
				}
				return nil
			}
		}
		var _result = 0
		let p = Pair.new(100, 200)
		for (x in p) {
			_result = _result + x
		}
	`
	assertInt(t, evalProgram(t, input), 300)
}

func TestForInNonIterable(t *testing.T) {
	input := `
		for (x in 42) {
			let y = x
		}
	`
	_, err := tryEvalProgram(input)
	if err == nil {
		t.Fatal("expected error for non-iterable, got nil")
	}
	if !strings.Contains(err.Error(), "iterable") {
		t.Errorf("expected error mentioning 'iterable', got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// reopenClass trait support
// ---------------------------------------------------------------------------

func TestReopenClassWithTrait(t *testing.T) {
	input := `
		trait Greetable {
			func greet() {
				return "hello"
			}
		}
		class Person {
			class func new(name) { return self.alloc().init(name) }
			func init(name) {
				self.name = name
				return self
			}
		}
		class Person : Greetable {}
		let p = Person.new("Alice")
		let _result = p.greet()
	`
	assertString(t, evalProgram(t, input), "hello")
}

func TestReopenClassWithTraitDoesNotOverwriteExisting(t *testing.T) {
	input := `
		trait Describable {
			func describe() {
				return "default"
			}
		}
		class Widget {
			class func new() { return self.alloc().init() }
			func init() { return self }
			func describe() {
				return "widget"
			}
		}
		class Widget : Describable {}
		let w = Widget.new()
		let _result = w.describe()
	`
	assertString(t, evalProgram(t, input), "widget")
}

func TestReopenClassWithTraitRequiredMethodMissing(t *testing.T) {
	input := `
		trait Printable {
			require func toString()
		}
		class Empty {
			class func new() { return self.alloc() }
		}
		class Empty : Printable {}
	`
	_, err := tryEvalProgram(input)
	if err == nil {
		t.Fatal("expected error for missing required method, got nil")
	}
	if !strings.Contains(err.Error(), "does not implement required method") {
		t.Errorf("expected 'does not implement required method' in error, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Subscript syntax and atPut
// ---------------------------------------------------------------------------

func TestSubscriptRead(t *testing.T) {
	assertInt(t, evalProgram(t, "let _result = [10, 20, 30][1]"), 20)
}

func TestSubscriptReadDict(t *testing.T) {
	assertInt(t, evalProgram(t, `let _result = #{"port": 8080}["port"]`), 8080)
}

func TestSubscriptChain(t *testing.T) {
	assertInt(t, evalProgram(t, "let _result = [[1,2],[3,4]][0][1]"), 2)
}

func TestSubscriptAssignArray(t *testing.T) {
	input := `
		var arr = [10, 20, 30]
		arr[1] = 99
		let _result = arr[1]
	`
	assertInt(t, evalProgram(t, input), 99)
}

func TestSubscriptAssignDict(t *testing.T) {
	input := `
		var d = #{"a": "old"}
		d["a"] = "new"
		let _result = d["a"]
	`
	assertString(t, evalProgram(t, input), "new")
}

func TestSubscriptAssignDictNewKey(t *testing.T) {
	input := `
		var d = #{}
		d["x"] = 42
		let _result = d["x"]
	`
	assertInt(t, evalProgram(t, input), 42)
}

func TestIterableTraitOnCustomClass(t *testing.T) {
	t.Run("custom_map", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			class MyRange {
				let n: Number
				class func new(n) { return self.alloc().init(n) }
				func init(n) {
					self.n = n
					return self
				}
				func iterator { return MyRangeIter.new(self.n) }
			}
			class MyRangeIter {
				var i
				var max
				class func new(n) { return self.alloc().init(n) }
				func init(n) {
					self.i = 0
					self.max = n
					return self
				}
				func next {
					if (self.i >= self.max) { return nil }
					self.i = self.i + 1
					return self.i
				}
			}
			class MyRange : Iterable {}
			let _r = MyRange.new(3).map((x) => x * 10).at(1)
		`), 20)
	})

	t.Run("custom_filter", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			class MyRange {
				let n: Number
				class func new(n) { return self.alloc().init(n) }
				func init(n) {
					self.n = n
					return self
				}
				func iterator { return MyRangeIter.new(self.n) }
			}
			class MyRangeIter {
				var i
				var max
				class func new(n) { return self.alloc().init(n) }
				func init(n) {
					self.i = 0
					self.max = n
					return self
				}
				func next {
					if (self.i >= self.max) { return nil }
					self.i = self.i + 1
					return self.i
				}
			}
			class MyRange : Iterable {}
			let _r = MyRange.new(5).filter((x) => x > 3).length
		`), 2)
	})

	t.Run("custom_reduce", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			class MyRange {
				let n: Number
				class func new(n) { return self.alloc().init(n) }
				func init(n) {
					self.n = n
					return self
				}
				func iterator { return MyRangeIter.new(self.n) }
			}
			class MyRangeIter {
				var i
				var max
				class func new(n) { return self.alloc().init(n) }
				func init(n) {
					self.i = 0
					self.max = n
					return self
				}
				func next {
					if (self.i >= self.max) { return nil }
					self.i = self.i + 1
					return self.i
				}
			}
			class MyRange : Iterable {}
			let _r = MyRange.new(4).reduce(0, (acc, x) => acc + x)
		`), 10)
	})
}

func TestMethodSourceCaptured(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	_, err := interp.Eval(`
		class Foo {
			func bar(x) { return x * 2 }
		}
	`)
	if err != nil {
		t.Fatalf("Eval failed: %v", err)
	}
	fooVal, getErr := interp.Globals().Get("Foo")
	if getErr != nil {
		t.Fatalf("Foo not found in globals: %v", getErr)
	}
	foo, ok := fooVal.(*runtime.NtClass)
	if !ok {
		t.Fatalf("expected *runtime.NtClass, got %T", fooVal)
	}
	bar, found := foo.Lookup("bar")
	if !found {
		t.Fatal("method bar not found on Foo")
	}
	if bar.Source == "" {
		t.Fatal("expected method source to be captured")
	}
	if !strings.Contains(bar.Source, "func bar") {
		t.Errorf("source doesn't contain 'func bar': %q", bar.Source)
	}
}

// ---------------------------------------------------------------------------
// SaveImage / LoadImage
// ---------------------------------------------------------------------------

func TestSaveAndLoadImage(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "test.json")

	// Session 1: create state.
	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval("let x = 42"); err != nil {
		t.Fatalf("eval let x: %v", err)
	}
	if _, err := interp1.Eval(`var name = "hello"`); err != nil {
		t.Fatalf("eval var name: %v", err)
	}

	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	// Session 2: load state.
	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval("x")
	if err != nil {
		t.Fatalf("eval x: %v", err)
	}
	intVal, ok := result.(*runtime.NtInteger)
	if !ok {
		t.Fatalf("x: got %T, want *NtInteger", result)
	}
	if intVal.Value != 42 {
		t.Errorf("x: got %d, want 42", intVal.Value)
	}

	result, err = interp2.Eval("name")
	if err != nil {
		t.Fatalf("eval name: %v", err)
	}
	strVal, ok := result.(*runtime.NtString)
	if !ok {
		t.Fatalf("name: got %T, want *NtString", result)
	}
	if strVal.Value != "hello" {
		t.Errorf("name: got %q, want %q", strVal.Value, "hello")
	}
}

func TestSaveAndLoadImageWithClass(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "test.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	_, err := interp1.Eval(`
		class Dog {
			let name: String
			class func new(n) { return self.alloc().init(n) }
			func init(n) {
				self.name = n
				return self
			}
			func speak { return self.name ++ " says woof" }
		}
	`)
	if err != nil {
		t.Fatalf("eval class Dog: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval(`Dog.new("Rex").speak`)
	if err != nil {
		t.Fatalf("eval Dog.new.speak: %v", err)
	}
	strVal, ok := result.(*runtime.NtString)
	if !ok {
		t.Fatalf("speak result: got %T, want *NtString", result)
	}
	if strVal.Value != "Rex says woof" {
		t.Errorf("speak result: got %q, want %q", strVal.Value, "Rex says woof")
	}
}

func TestSaveAndLoadImagePreservesMethodDefaultParameters(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "test.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	_, err := interp1.Eval(`
		class Counter {
			func add(n = 5) {
				return n + 1
			}
		}
	`)
	if err != nil {
		t.Fatalf("eval class Counter: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval(`Counter.alloc().add`)
	if err != nil {
		t.Fatalf("eval Counter.alloc().add: %v", err)
	}
	intVal, ok := result.(*runtime.NtInteger)
	if !ok {
		t.Fatalf("add result: got %T, want *NtInteger", result)
	}
	if intVal.Value != 6 {
		t.Errorf("add result: got %d, want 6", intVal.Value)
	}
}

func TestSaveImageCreatesDirectory(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "sub", "dir", "test.json")

	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp.Eval("let a = 1"); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}
	if _, err := os.Stat(imgPath); err != nil {
		t.Fatalf("image file does not exist: %v", err)
	}
}

func TestLoadImageNonexistentFile(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	err := interp.LoadImage("/tmp/does_not_exist_newtalk_test.json")
	if err == nil {
		t.Fatal("expected error loading nonexistent file, got nil")
	}
}

// ---------------------------------------------------------------------------
// TestCase and AssertionError stdlib tests
// ---------------------------------------------------------------------------

func TestTestCaseInStdlib(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))

	tcVal, err := interp.Globals().Get("TestCase")
	if err != nil {
		t.Fatalf("TestCase not found in globals: %v", err)
	}
	if _, ok := tcVal.(*runtime.NtClass); !ok {
		t.Fatalf("expected TestCase to be *runtime.NtClass, got %T", tcVal)
	}

	aeVal, err := interp.Globals().Get("AssertionError")
	if err != nil {
		t.Fatalf("AssertionError not found in globals: %v", err)
	}
	if _, ok := aeVal.(*runtime.NtClass); !ok {
		t.Fatalf("expected AssertionError to be *runtime.NtClass, got %T", aeVal)
	}
}

func TestAssertEqual(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertEqual(1, 1)
		`)
		if err != nil {
			t.Fatalf("assertEqual pass case returned unexpected error: %v", err)
		}
	})

	t.Run("fail", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertEqual(1, 2)
		`)
		if err == nil {
			t.Fatal("assertEqual fail case: expected an error, got nil")
		}
	})
}

func TestAssertThrows(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertThrows({ throw "boom" })
		`)
		if err != nil {
			t.Fatalf("assertThrows pass case returned unexpected error: %v", err)
		}
	})

	t.Run("fail", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertThrows({ let x = 1 })
		`)
		if err == nil {
			t.Fatal("assertThrows fail case: expected an error, got nil")
		}
	})
}

func TestAssertTrue(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertTrue(true)
		`)
		if err != nil {
			t.Fatalf("assertTrue pass case returned unexpected error: %v", err)
		}
	})

	t.Run("fail", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertTrue(false)
		`)
		if err == nil {
			t.Fatal("assertTrue fail case: expected an error, got nil")
		}
	})
}

func TestAssertNil(t *testing.T) {
	t.Run("pass", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertNil(nil)
		`)
		if err != nil {
			t.Fatalf("assertNil pass case returned unexpected error: %v", err)
		}
	})

	t.Run("fail", func(t *testing.T) {
		err := evalProgramError(t, `
			class MyTest : TestCase {}
			let tc = MyTest.alloc()
			tc.assertNil(42)
		`)
		if err == nil {
			t.Fatal("assertNil fail case: expected an error, got nil")
		}
	})
}

// ---------------------------------------------------------------------------
// RunTests
// ---------------------------------------------------------------------------

func TestRunTestsBasic(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class MathTest : TestCase {
			func testAdd { self.assertEqual(2 + 3, 5) }
			func testSub { self.assertEqual(5 - 3, 2) }
		}
	`)
	failures := interp.RunTests(false, "")
	if failures != 0 {
		t.Errorf("expected 0 failures, got %d\noutput: %s", failures, buf.String())
	}
	if !strings.Contains(buf.String(), "2 passed") {
		t.Errorf("expected '2 passed' in output: %s", buf.String())
	}
}

func TestRunTestsWithFailure(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class FailTest : TestCase {
			func testWrong { self.assertEqual(1, 2) }
		}
	`)
	failures := interp.RunTests(false, "")
	if failures != 1 {
		t.Errorf("expected 1 failure, got %d", failures)
	}
	if !strings.Contains(buf.String(), "FAIL") {
		t.Errorf("expected FAIL in output: %s", buf.String())
	}
}

func TestRunTestsVerbose(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class VerbTest : TestCase {
			func testOne { self.assertTrue(true) }
		}
	`)
	interp.RunTests(true, "")
	if !strings.Contains(buf.String(), "PASS") {
		t.Errorf("expected PASS in verbose output: %s", buf.String())
	}
}

func TestRunTestsSetUpTearDown(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		var log = []
		class LifecycleTest : TestCase {
			func setUp { log.push("setUp") }
			func tearDown { log.push("tearDown") }
			func testA { log.push("testA") }
			func testB { log.push("testB") }
		}
	`)
	interp.RunTests(false, "")
	logVal, _ := interp.Globals().Get("log")
	arr := logVal.(*runtime.NtArray)
	if len(arr.Elements) != 6 {
		t.Fatalf("expected 6 log entries, got %d: %v", len(arr.Elements), arr)
	}
}

func TestImportFrom(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "geometry.nt", `
		module Geometry {
			class Point {
				class func new(x, y) { return self.alloc().init(x, y) }
				func init(x, y) {
					self.x = x
					self.y = y
					return self
				}
			}
		}
	`)
	writeFile(t, dir, "main.nt", `
		import Geometry.Point from "geometry.nt"
		let p = Point.new(3, 4)
		let _r = p.x
	`)
	result := evalFile(t, dir, "main.nt")
	assertInt(t, result, 3)
}

func TestImportFromGroup(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "utils.nt", `
		module StringUtils {
			func shout(s) { return s.toUpper }
		}
		module MathUtils {
			func double(n) { return n * 2 }
		}
	`)
	writeFile(t, dir, "main.nt", `
		import { StringUtils.shout, MathUtils.double } from "utils.nt"
		let _r = double(21)
	`)
	result := evalFile(t, dir, "main.nt")
	assertInt(t, result, 42)
}

// ---------------------------------------------------------------------------
// Nil-safe navigation (?.)
// ---------------------------------------------------------------------------

func TestNilSafeNavigation(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let x = nil
		let _r = x?.toString
	`))
}

func TestNilSafeNavigationNonNil(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let x = 42
		let _r = x?.toString.length
	`), 2)
}

func TestNilSafeChain(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let x = nil
		let _r = x?.foo?.bar
	`))
}

func TestNilSafeWithArgs(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let arr = nil
		let _r = arr?.at(0)
	`))
}

// ---------------------------------------------------------------------------
// Default parameter values
// ---------------------------------------------------------------------------

func TestDefaultParams(t *testing.T) {
	assertString(t, evalProgram(t, `
		func greet(name = "World") {
			return "Hello, #{name}!"
		}
		let _r = greet()
	`), "Hello, World!")
}

func TestDefaultParamsOverride(t *testing.T) {
	assertString(t, evalProgram(t, `
		func greet(name = "World") {
			return "Hello, #{name}!"
		}
		let _r = greet("Newtalk")
	`), "Hello, Newtalk!")
}

func TestDefaultParamsMultiple(t *testing.T) {
	assertInt(t, evalProgram(t, `
		func add(a, b = 10) {
			return a + b
		}
		let _r = add(5)
	`), 15)
}

func TestDefaultParamsExpression(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let base = 100
		func compute(x = base * 2) {
			return x
		}
		let _r = compute()
	`), 200)
}

// ---------------------------------------------------------------------------
// Pipe operator (|>)
// ---------------------------------------------------------------------------

func TestPipeOperator(t *testing.T) {
	assertInt(t, evalProgram(t, `
		func double(x) { return x * 2 }
		let _r = 5 |> double
	`), 10)
}

func TestPipeChain(t *testing.T) {
	assertInt(t, evalProgram(t, `
		func double(x) { return x * 2 }
		func addOne(x) { return x + 1 }
		let _r = 5 |> double |> addOne
	`), 11)
}

func TestPipeWithBlock(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let _r = 5 |> (x) => x * 3
	`), 15)
}

func TestPipeWithMethod(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = "hello" |> (s) => s.toUpper
	`), "HELLO")
}

func TestMathRandom(t *testing.T) {
	result := evalProgram(t, "let f = Math.random\nlet _r = f()")
	if _, ok := result.(*runtime.NtFloat); !ok {
		t.Errorf("expected float, got %T", result)
	}
}

func TestMathAbs(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.abs(-42)"), 42)
}

func TestMathAbsPositive(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.abs(7)"), 7)
}

func TestMathAbsFloat(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.abs(-3.5)"), 3.5)
}

func TestMathMinMax(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.min(3, 7)"), 3)
	assertInt(t, evalProgram(t, "let _r = Math.max(3, 7)"), 7)
}

func TestMathPow(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.pow(2, 10)"), 1024.0)
}

// ---------------------------------------------------------------------------
// Collection stdlib additions: eachWithIndex, Dict for-in
// ---------------------------------------------------------------------------

func TestArrayEachWithIndex(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var sum = 0
		let nums = [10, 20, 30]
		nums.eachWithIndex((item, i) => {
			sum = sum + i
		})
		let _r = sum
	`), 3) // 0 + 1 + 2
}

func TestArrayEachWithIndexItems(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var total = 0
		let nums = [10, 20, 30]
		nums.eachWithIndex((item, i) => {
			total = total + item
		})
		let _r = total
	`), 60)
}

func TestDictForIn(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var count = 0
		let d = #{"a": 1, "b": 2}
		for (pair in d) {
			count = count + 1
		}
		let _r = count
	`), 2)
}

func TestArrayTakeInterpreter(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let src = [1, 2, 3, 4, 5]
		let arr = src.take(3)
		let _r = arr.length
	`), 3)
}

func TestArrayDropInterpreter(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let src = [1, 2, 3, 4, 5]
		let arr = src.drop(2)
		let _r = arr.length
	`), 3)
}

func TestArrayUniqueInterpreter(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let src = [1, 2, 1, 3, 2]
		let arr = src.unique
		let _r = arr.length
	`), 3)
}

func TestArrayChunkInterpreter(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let src = [1, 2, 3, 4, 5]
		let arr = src.chunk(2)
		let _r = arr.length
	`), 3)
}

func TestArrayJoinInterpreter(t *testing.T) {
	assertString(t, evalProgram(t, `
		let parts = ["a", "b", "c"]
		let _r = parts.join(", ")
	`), "a, b, c")
}

// ---------------------------------------------------------------------------
// JSON module
// ---------------------------------------------------------------------------

func TestJSONParse(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let data = JSON.parse("{\"x\": 42}")
		let _r = data["x"]
	`), 42)
}

func TestJSONParseArray(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let arr = JSON.parse("[1, 2, 3]")
		let _r = arr.length
	`), 3)
}

func TestJSONParseString(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = JSON.parse("\"hello\"")
	`), "hello")
}

func TestJSONParseBool(t *testing.T) {
	assertBool(t, evalProgram(t, `
		let _r = JSON.parse("true")
	`), true)
}

func TestJSONParseNull(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let _r = JSON.parse("null")
	`))
}

func TestJSONParseFloat(t *testing.T) {
	assertFloat(t, evalProgram(t, `
		let _r = JSON.parse("3.14")
	`), 3.14)
}

func TestJSONParseNested(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let data = JSON.parse("{\"a\": {\"b\": 99}}")
		let inner = data["a"]
		let _r = inner["b"]
	`), 99)
}

func TestJSONParseInvalidError(t *testing.T) {
	_, err := tryEvalProgram(`let _r = JSON.parse("not json")`)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestJSONParseArgCount(t *testing.T) {
	_, err := tryEvalProgram(`let _r = JSON.parse()`)
	if err == nil {
		t.Fatal("expected error for no arguments")
	}
}

func TestJSONParseArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = JSON.parse(42)`)
	if err == nil {
		t.Fatal("expected error for non-string argument")
	}
}

func TestJSONStringify(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = JSON.stringify(#{"a": 1})
	`), `{"a":1}`)
}

func TestJSONStringifyArray(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = JSON.stringify([1, 2, 3])
	`), `[1,2,3]`)
}

func TestJSONStringifyString(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = JSON.stringify("hello")
	`), `"hello"`)
}

func TestJSONStringifyNil(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = JSON.stringify(nil)
	`), `null`)
}

func TestJSONStringifyBool(t *testing.T) {
	assertString(t, evalProgram(t, `
		let _r = JSON.stringify(true)
	`), `true`)
}

func TestJSONStringifyArgCount(t *testing.T) {
	_, err := tryEvalProgram(`let _r = JSON.stringify()`)
	if err == nil {
		t.Fatal("expected error for no arguments")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let original = #{"name": "test", "value": 42}
		let json = JSON.stringify(original)
		let parsed = JSON.parse(json)
		let _r = parsed["value"]
	`), 42)
}

// ---------------------------------------------------------------------------
// Env module
// ---------------------------------------------------------------------------

func TestEnvGet(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	result, err := interp.Eval(`Env.get("HOME")`)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result.(*runtime.NtString); !ok {
		t.Errorf("expected string for HOME, got %T", result)
	}
}

func TestEnvGetMissing(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let _r = Env.get("NEWTALK_NONEXISTENT_VAR_12345")
	`))
}

func TestEnvSetAndGet(t *testing.T) {
	assertString(t, evalProgram(t, `
		Env.set("NEWTALK_TEST_VAR_ABC", "hello_nt")
		let _r = Env.get("NEWTALK_TEST_VAR_ABC")
	`), "hello_nt")
	os.Unsetenv("NEWTALK_TEST_VAR_ABC")
}

func TestEnvAll(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	result, err := interp.Eval(`Env.all()`)
	if err != nil {
		t.Fatal(err)
	}
	dict, ok := result.(*runtime.NtDict)
	if !ok {
		t.Fatalf("expected *NtDict, got %T", result)
	}
	if len(dict.Entries) == 0 {
		t.Error("expected at least one env var in Env.all()")
	}
}

func TestEnvGetArgCount(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Env.get()`)
	if err == nil {
		t.Fatal("expected error for no arguments")
	}
}

func TestEnvGetArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Env.get(42)`)
	if err == nil {
		t.Fatal("expected error for non-string argument")
	}
}

func TestEnvSetArgCount(t *testing.T) {
	_, err := tryEvalProgram(`Env.set("X")`)
	if err == nil {
		t.Fatal("expected error for wrong argument count")
	}
}

func TestEnvSetArgType(t *testing.T) {
	_, err := tryEvalProgram(`
		Env.set(42, "value")
		let _r = nil
	`)
	if err == nil {
		t.Fatal("expected error for non-string name argument")
	}
}

// ---------------------------------------------------------------------------
// Process module
// ---------------------------------------------------------------------------

func TestProcessExec(t *testing.T) {
	assertString(t, evalProgram(t, `
		let result = Process.exec("echo hello")
		let _r = result["stdout"].trim
	`), "hello")
}

func TestProcessExecExitCode(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let result = Process.exec("exit 0")
		let _r = result["exitCode"]
	`), 0)
}

func TestProcessExecNonZeroExit(t *testing.T) {
	assertInt(t, evalProgram(t, `
		let result = Process.exec("exit 42")
		let _r = result["exitCode"]
	`), 42)
}

func TestProcessExecStderr(t *testing.T) {
	assertString(t, evalProgram(t, `
		let result = Process.exec("echo oops >&2")
		let _r = result["stderr"].trim
	`), "oops")
}

func TestProcessExecArgCount(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Process.exec()`)
	if err == nil {
		t.Fatal("expected error for no arguments")
	}
}

func TestProcessExecArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Process.exec(42)`)
	if err == nil {
		t.Fatal("expected error for non-string argument")
	}
}

func TestProcessArgs(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	result, err := interp.Eval(`Process.args()`)
	if err != nil {
		t.Fatal(err)
	}
	arr, ok := result.(*runtime.NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(arr.Elements) == 0 {
		t.Error("expected at least one element in Process.args()")
	}
}

// ---------------------------------------------------------------------------
// Math module — edge cases targeting mutation survivors
// ---------------------------------------------------------------------------

func TestMathFloorNegative(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.floor(-1.5)"), -2)
}

func TestMathFloorIntegerLike(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.floor(3.0)"), 3)
}

func TestMathCeilNegative(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.ceil(-1.5)"), -1)
}

func TestMathCeilIntegerLike(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.ceil(3.0)"), 3)
}

func TestMathRoundHalf(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.round(2.5)"), 3)
}

func TestMathRoundDown(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.round(2.4)"), 2)
}

func TestMathAbsZero(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.abs(0)"), 0)
}

func TestMathAbsZeroFloat(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.abs(0.0)"), 0.0)
}

func TestMathMinEqual(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.min(5, 5)"), 5)
}

func TestMathMaxEqual(t *testing.T) {
	assertInt(t, evalProgram(t, "let _r = Math.max(5, 5)"), 5)
}

func TestMathMinFloat(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.min(1.5, 2.5)"), 1.5)
}

func TestMathMaxFloat(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.max(1.5, 2.5)"), 2.5)
}

func TestMathPowZeroExponent(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.pow(2.0, 0.0)"), 1.0)
}

func TestMathPowZeroBase(t *testing.T) {
	assertFloat(t, evalProgram(t, "let _r = Math.pow(0.0, 5.0)"), 0.0)
}

func TestMathFloorArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.floor()")
	if err == nil {
		t.Fatal("expected error for Math.floor() with no args")
	}
}

func TestMathCeilArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.ceil()")
	if err == nil {
		t.Fatal("expected error for Math.ceil() with no args")
	}
}

func TestMathRoundArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.round()")
	if err == nil {
		t.Fatal("expected error for Math.round() with no args")
	}
}

func TestMathAbsArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.abs()")
	if err == nil {
		t.Fatal("expected error for Math.abs() with no args")
	}
}

func TestMathMinArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.min(1)")
	if err == nil {
		t.Fatal("expected error for Math.min() with 1 arg")
	}
}

func TestMathMaxArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.max(1)")
	if err == nil {
		t.Fatal("expected error for Math.max() with 1 arg")
	}
}

func TestMathPowArgCount(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.pow(2.0)")
	if err == nil {
		t.Fatal("expected error for Math.pow() with 1 arg")
	}
}

func TestMathFloorArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Math.floor("hello")`)
	if err == nil {
		t.Fatal("expected error for Math.floor with string arg")
	}
}

func TestMathCeilArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Math.ceil("hello")`)
	if err == nil {
		t.Fatal("expected error for Math.ceil with string arg")
	}
}

func TestMathRoundArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Math.round("hello")`)
	if err == nil {
		t.Fatal("expected error for Math.round with string arg")
	}
}

func TestMathAbsArgType(t *testing.T) {
	_, err := tryEvalProgram(`let _r = Math.abs("hello")`)
	if err == nil {
		t.Fatal("expected error for Math.abs with string arg")
	}
}

func TestMathMinMixedTypes(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.min(1, 2.0)")
	if err == nil {
		t.Fatal("expected error for Math.min with mixed int/float args")
	}
}

func TestMathMaxMixedTypes(t *testing.T) {
	_, err := tryEvalProgram("let _r = Math.max(1, 2.0)")
	if err == nil {
		t.Fatal("expected error for Math.max with mixed int/float args")
	}
}

// ---------------------------------------------------------------------------
// FileStream — writeLine and nextLine targeting mutation survivors
// ---------------------------------------------------------------------------

func TestFileStreamWriteLineAndNextLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")

	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))

	_, err := interp.Eval(fmt.Sprintf(`
		let f = FileStream.create("%s")
		f.writeLine("first")
		f.writeLine("second")
		f.writeLine("third")
		f.close
	`, path))
	if err != nil {
		t.Fatalf("write phase: %v", err)
	}

	result, err := interp.Eval(fmt.Sprintf(`
		let r = FileStream.open("%s")
		let line1 = r.nextLine
		let line2 = r.nextLine
		let line3 = r.nextLine
		r.close
		line1
	`, path))
	if err != nil {
		t.Fatalf("read phase: %v", err)
	}
	s, ok := result.(*runtime.NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "first" {
		t.Errorf("line1: got %q, want %q", s.Value, "first")
	}
}

func TestFileStreamNextLineSequence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "seq.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0644); err != nil {
		t.Fatal(err)
	}

	assertString(t, evalProgram(t, fmt.Sprintf(`
		let f = FileStream.open("%s")
		let _first = f.nextLine
		let _r = f.nextLine
		f.close
	`, path)), "two")
}

func TestFileStreamNextLineEOF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "eof.txt")
	if err := os.WriteFile(path, []byte("only\n"), 0644); err != nil {
		t.Fatal(err)
	}

	assertNil(t, evalProgram(t, fmt.Sprintf(`
		let f = FileStream.open("%s")
		let _first = f.nextLine
		let _r = f.nextLine
		f.close
	`, path)))
}

func TestFileStreamMode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mode.txt")
	if err := os.WriteFile(path, []byte("hi"), 0644); err != nil {
		t.Fatal(err)
	}

	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))

	readResult, err := interp.Eval(fmt.Sprintf(`
		let rf = FileStream.open("%s")
		rf.close
		rf
	`, path))
	if err != nil {
		t.Fatalf("open for read: %v", err)
	}
	rf, ok := readResult.(*runtime.NtFileStream)
	if !ok {
		t.Fatalf("expected *NtFileStream, got %T", readResult)
	}
	if rf.Mode() != "read" {
		t.Errorf("Mode() = %q, want %q", rf.Mode(), "read")
	}

	writeResult, err := interp.Eval(fmt.Sprintf(`
		let wf = FileStream.create("%s")
		wf.close
		wf
	`, path))
	if err != nil {
		t.Fatalf("open for write: %v", err)
	}
	wf, ok := writeResult.(*runtime.NtFileStream)
	if !ok {
		t.Fatalf("expected *NtFileStream, got %T", writeResult)
	}
	if wf.Mode() != "write" {
		t.Errorf("Mode() = %q, want %q", wf.Mode(), "write")
	}
}

// ---------------------------------------------------------------------------
// Image persistence — round trips targeting mutation survivors
// ---------------------------------------------------------------------------

func TestImageRoundTripArray(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval("let nums = [10, 20, 30]"); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval("nums.length")
	if err != nil {
		t.Fatalf("eval nums.length: %v", err)
	}
	assertInt(t, result, 3)

	result, err = interp2.Eval("nums[1]")
	if err != nil {
		t.Fatalf("eval nums[1]: %v", err)
	}
	assertInt(t, result, 20)
}

func TestImageRoundTripDict(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval(`let config = #{"host": "localhost", "port": 8080}`); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval(`config["host"]`)
	if err != nil {
		t.Fatalf("eval config[host]: %v", err)
	}
	assertString(t, result, "localhost")

	result, err = interp2.Eval(`config["port"]`)
	if err != nil {
		t.Fatalf("eval config[port]: %v", err)
	}
	assertInt(t, result, 8080)
}

func TestImageRoundTripNestedCollections(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval(`let data = [1, [2, 3], #{"k": 4}]`); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval("data.length")
	if err != nil {
		t.Fatalf("eval data.length: %v", err)
	}
	assertInt(t, result, 3)

	result, err = interp2.Eval("data[1][0]")
	if err != nil {
		t.Fatalf("eval data[1][0]: %v", err)
	}
	assertInt(t, result, 2)

	result, err = interp2.Eval(`data[2]["k"]`)
	if err != nil {
		t.Fatalf("eval data[2][k]: %v", err)
	}
	assertInt(t, result, 4)
}

func TestImageRoundTripMutableBinding(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval("var counter = 10"); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	// Verify value survived.
	result, err := interp2.Eval("counter")
	if err != nil {
		t.Fatalf("eval counter: %v", err)
	}
	assertInt(t, result, 10)

	// Verify it is still mutable after load.
	if _, err := interp2.Eval("counter = 99"); err != nil {
		t.Fatalf("mutate counter: %v", err)
	}
	result, err = interp2.Eval("counter")
	if err != nil {
		t.Fatalf("eval counter after mutate: %v", err)
	}
	assertInt(t, result, 99)
}

func TestImageRoundTripInstanceFields(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	_, err := interp1.Eval(`
		class Point {
			class func new(x, y) { return self.alloc().init(x, y) }
			func init(x, y) {
				self.x = x
				self.y = y
				return self
			}
		}
		let p = Point.new(3, 4)
	`)
	if err != nil {
		t.Fatalf("eval class+instance: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval("p.x")
	if err != nil {
		t.Fatalf("eval p.x: %v", err)
	}
	assertInt(t, result, 3)

	result, err = interp2.Eval("p.y")
	if err != nil {
		t.Fatalf("eval p.y: %v", err)
	}
	assertInt(t, result, 4)
}

func TestImageRoundTripBlockPrimitiveClosure(t *testing.T) {
	// Blocks that capture primitive values (integers, strings, booleans) round-trip
	// through image persistence correctly. This verifies the block serialization path.
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	// Use a block defined inside a function call so it closes over the numeric
	// argument rather than any global names.
	_, err := interp1.Eval(`
		func makeAdder(n) { return (x) => { x + n } }
		let addFive = makeAdder(5)
	`)
	if err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval("addFive.call(10)")
	if err != nil {
		t.Fatalf("eval addFive.call(10): %v", err)
	}
	assertInt(t, result, 15)
}

func TestImageRoundTripSymbol(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "img.json")

	interp1 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if _, err := interp1.Eval("let tag = :active"); err != nil {
		t.Fatalf("eval: %v", err)
	}
	if err := interp1.SaveImage(imgPath); err != nil {
		t.Fatalf("SaveImage: %v", err)
	}

	interp2 := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if err := interp2.LoadImage(imgPath); err != nil {
		t.Fatalf("LoadImage: %v", err)
	}

	result, err := interp2.Eval("tag")
	if err != nil {
		t.Fatalf("eval tag: %v", err)
	}
	sym, ok := result.(*runtime.NtSymbol)
	if !ok {
		t.Fatalf("expected *NtSymbol, got %T", result)
	}
	if sym.Name != "active" {
		t.Errorf("sym.Name = %q, want %q", sym.Name, "active")
	}
}

// ---------------------------------------------------------------------------
// Actor — multiple methods with shared state targeting mutation survivors
// ---------------------------------------------------------------------------

func TestActorMultipleMethodsSharedState(t *testing.T) {
	assertInt(t, evalProgram(t, `
		actor Calc {
			var result = 0
			func add(n) { result = result + n }
			func subtract(n) { result = result - n }
			func get() { return result }
		}
		let c = Calc.new()
		c.add(10)
		c.add(20)
		c.subtract(5)
		let _r = await c.get()
	`), 25)
}

func TestActorUnknownMessage(t *testing.T) {
	_, err := tryEvalProgram(`
		actor Empty {}
		let a = Empty.new()
		let _r = await a.nonexistent()
	`)
	if err == nil {
		t.Fatal("expected error sending unknown message to actor")
	}
}

// ---------------------------------------------------------------------------
// RunTests edge cases (Area 3)
// ---------------------------------------------------------------------------

func TestRunTestsSetUpFailure(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class BadSetUp : TestCase {
			func setUp {
				throw "setUp exploded"
			}
			func testSomething {
				self.assertTrue(true)
			}
		}
	`)
	failures := interp.RunTests(false, "")
	if failures == 0 {
		t.Error("expected failures when setUp throws")
	}
	output := buf.String()
	if !strings.Contains(output, "setUp failed") {
		t.Errorf("expected 'setUp failed' in output: %s", output)
	}
}

func TestRunTestsUnexpectedError(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class ErrorTest : TestCase {
			func testBadAccess {
				let x = nil
				x.nonexistent
			}
		}
	`)
	failures := interp.RunTests(false, "")
	if failures == 0 {
		t.Error("expected failures for runtime error")
	}
}

func TestRunTestsNoTestCaseSubclasses(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	failures := interp.RunTests(false, "")
	if failures != 0 {
		t.Error("expected 0 failures when no tests exist")
	}
	if !strings.Contains(buf.String(), "0 passed") {
		t.Errorf("expected '0 passed' in output: %s", buf.String())
	}
}

func TestRunTestsTearDownAlwaysRuns(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		var tearDownRan = false
		class TearDownTest : TestCase {
			func testFail {
				self.assertEqual(1, 2)
			}
			func tearDown {
				tearDownRan = true
			}
		}
	`)
	interp.RunTests(false, "")
	val, _ := interp.Globals().Get("tearDownRan")
	if val.(*runtime.NtBool).Value != true {
		t.Error("expected tearDown to run even when test fails")
	}
}

func TestRunTestsMultipleClasses(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class AlphaTest : TestCase {
			func testA { self.assertTrue(true) }
		}
		class BetaTest : TestCase {
			func testB { self.assertTrue(true) }
		}
	`)
	failures := interp.RunTests(true, "")
	if failures != 0 {
		t.Errorf("expected 0 failures, got %d", failures)
	}
	output := buf.String()
	if !strings.Contains(output, "AlphaTest") || !strings.Contains(output, "BetaTest") {
		t.Errorf("expected both class names in verbose output: %s", output)
	}
	if !strings.Contains(output, "2 passed") {
		t.Errorf("expected '2 passed': %s", output)
	}
}

func TestRunTestsSetUpFailureVerbose(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class VerboseSetUpFail : TestCase {
			func setUp {
				throw "boom"
			}
			func testA {
				self.assertTrue(true)
			}
		}
	`)
	failures := interp.RunTests(true, "")
	if failures == 0 {
		t.Error("expected failures when setUp throws")
	}
	output := buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Errorf("expected ERROR in verbose output: %s", output)
	}
}

func TestRunTestsUnexpectedErrorVerbose(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class VerboseErrorTest : TestCase {
			func testBoom {
				throw "unexpected"
			}
		}
	`)
	failures := interp.RunTests(true, "")
	if failures == 0 {
		t.Error("expected failures for unexpected throw")
	}
	output := buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Errorf("expected ERROR in verbose output: %s", output)
	}
}

func TestRunTestsFailureVerbose(t *testing.T) {
	var buf bytes.Buffer
	interp := newTestInterpreter(t, &buf, strings.NewReader(""))
	interp.Eval(`
		class VerboseFailTest : TestCase {
			func testBadAssert {
				self.assertEqual(1, 2)
			}
		}
	`)
	failures := interp.RunTests(true, "")
	if failures != 1 {
		t.Errorf("expected 1 failure, got %d", failures)
	}
	output := buf.String()
	if !strings.Contains(output, "FAIL") {
		t.Errorf("expected FAIL in verbose output: %s", output)
	}
}

// ---------------------------------------------------------------------------
// Trait error paths (Area 4)
// ---------------------------------------------------------------------------

func TestTraitUnknownInClass(t *testing.T) {
	_, err := tryEvalProgram(`
		class Foo : NonexistentTrait {}
	`)
	if err == nil {
		t.Error("expected error for unknown trait")
	}
}

func TestTraitRequiredMethodMissingFromClass(t *testing.T) {
	_, err := tryEvalProgram(`
		trait Describable {
			require func describe
			func display { return self.describe }
		}
		class Foo : Describable {}
	`)
	if err == nil {
		t.Error("expected error for missing required method")
	}
	if !strings.Contains(err.Error(), "does not implement required method") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestTraitNotATrait(t *testing.T) {
	_, err := tryEvalProgram(`
		let x = 42
		class Foo : x {}
	`)
	if err == nil {
		t.Error("expected error when trait name resolves to non-trait")
	}
}

func TestReopenClassUnknownTraitInTraitList(t *testing.T) {
	// When the unknown trait is in the traits list (+ syntax), the
	// reopening code correctly errors.
	_, err := tryEvalProgram(`
		trait A { func a { return "a" } }
		class Foo {}
		class Foo : A + NonexistentTrait {}
	`)
	if err == nil {
		t.Error("expected error for unknown trait in reopening trait list")
	}
	if !strings.Contains(err.Error(), "unknown trait") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestReopenClassNotATraitInTraitList(t *testing.T) {
	// When a non-trait value is referenced in the traits list, it should error.
	_, err := tryEvalProgram(`
		trait A { func a { return "a" } }
		let notATrait = 42
		class Foo {}
		class Foo : A + notATrait {}
	`)
	if err == nil {
		t.Error("expected error when reopening class with non-trait value in trait list")
	}
	if !strings.Contains(err.Error(), "is not a trait") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// ---------------------------------------------------------------------------
// RunTests filter and timing
// ---------------------------------------------------------------------------

func setupTestInterpreter(t *testing.T, source string) *Interpreter {
	t.Helper()
	interp, err := New(io.Discard, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parse error: %v", errs[0])
	}
	if err := interp.Run(prog); err != nil {
		t.Fatalf("run error: %v", err)
	}
	return interp
}

func TestRunTestsFilterByMethod(t *testing.T) {
	interp := setupTestInterpreter(t, `
class MathTest : TestCase {
	func testAdd() {
		self.assertEqual(1 + 1, 2)
	}
	func testSub() {
		self.assertEqual(3 - 1, 2)
	}
}
`)
	failures := interp.RunTests(false, "testAdd")
	if failures != 0 {
		t.Fatalf("expected 0 failures, got %d", failures)
	}
}

func TestRunTestsFilterByClass(t *testing.T) {
	interp := setupTestInterpreter(t, `
class MathTest : TestCase {
	func testAdd() {
		self.assertEqual(1 + 1, 2)
	}
}
class StringTest : TestCase {
	func testLength() {
		self.assertEqual("hi".length, 2)
	}
}
`)
	failures := interp.RunTests(true, "MathTest")
	if failures != 0 {
		t.Fatalf("expected 0 failures, got %d", failures)
	}
}

func TestRunTestsFilterWithDot(t *testing.T) {
	interp := setupTestInterpreter(t, `
class MathTest : TestCase {
	func testAdd() {
		self.assertEqual(1 + 1, 2)
	}
	func testSub() {
		self.assertEqual(3 - 1, 2)
	}
}
`)
	failures := interp.RunTests(false, "MathTest.testAdd")
	if failures != 0 {
		t.Fatalf("expected 0 failures, got %d", failures)
	}
}

func TestRunTestsEmptyFilter(t *testing.T) {
	interp := setupTestInterpreter(t, `
class MathTest : TestCase {
	func testAdd() {
		self.assertEqual(1 + 1, 2)
	}
}
`)
	failures := interp.RunTests(false, "")
	if failures != 0 {
		t.Fatalf("expected 0 failures, got %d", failures)
	}
}

// ---------------------------------------------------------------------------
// Tail call optimization tests
// ---------------------------------------------------------------------------

func TestTCO_DeepSelfRecursion(t *testing.T) {
	src := `
func countdown(n) {
	if (n <= 0) {
		return 0
	}
	return countdown(n - 1)
}
let _result = countdown(10000)
`
	result := evalProgram(t, src)
	if result.String() != "0" {
		t.Fatalf("expected 0, got %s", result.String())
	}
}

func TestTCO_MutualRecursion(t *testing.T) {
	src := `
func isEven(n) {
	if (n == 0) {
		return true
	}
	return isOdd(n - 1)
}

func isOdd(n) {
	if (n == 0) {
		return false
	}
	return isEven(n - 1)
}

let _result = isEven(10000)
`
	result := evalProgram(t, src)
	if result.String() != "true" {
		t.Fatalf("expected true, got %s", result.String())
	}
}

func TestTCO_ReturnValuePreserved(t *testing.T) {
	src := `
func factorial(n, acc) {
	if (n <= 1) {
		return acc
	}
	return factorial(n - 1, n * acc)
}
let _result = factorial(10, 1)
`
	result := evalProgram(t, src)
	if result.String() != "3628800" {
		t.Fatalf("expected 3628800, got %s", result.String())
	}
}

func TestTCO_NonTailRecursionStillOverflows(t *testing.T) {
	src := `
func nonTail(n) {
	if (n <= 0) {
		return 0
	}
	return 1 + nonTail(n - 1)
}
nonTail(300)
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parse error: %v", errs[0])
	}

	interp := MustNew(io.Discard, nil)
	err = interp.Run(prog)
	if err == nil {
		t.Fatal("expected stack overflow error, got nil")
	}
	if !strings.Contains(err.Error(), "stack overflow") {
		t.Fatalf("expected stack overflow, got: %v", err)
	}
}

func TestTCO_MethodTailCall(t *testing.T) {
	src := `
class Counter {
	func countdown(n) {
		if (n <= 0) {
			return 0
		}
		return self.countdown(n - 1)
	}
}
let c = Counter.alloc()
let _result = c.countdown(10000)
`
	result := evalProgram(t, src)
	if result.String() != "0" {
		t.Fatalf("expected 0, got %s", result.String())
	}
}

// After a TCO call returns, the caller's frame must still be on the call stack.
// If the trampoline prematurely pops the caller's frame, a subsequent runtime
// error reports a stack trace missing the true calling function.
func TestTCO_CallerFrameSurvivesAfterTrampoline(t *testing.T) {
	src := `
func countdown(n) {
	if (n <= 0) {
		return 0
	}
	return countdown(n - 1)
}
func wrapper {
	let _ = countdown(50)
	return notDefined
}
wrapper()
`
	_, err := tryEvalProgram(src)
	if err == nil {
		t.Fatal("expected runtime error for undefined name")
	}
	re, ok := err.(*RuntimeError)
	if !ok {
		t.Fatalf("expected *RuntimeError, got %T: %v", err, err)
	}
	found := false
	for _, f := range re.Stack {
		if f.Name == "wrapper" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("stack trace missing 'wrapper' frame after trampoline returned; got: %v", re.Stack)
	}
}

// Using 'self' outside an instance-method context is a specific mistake
// that deserves a targeted diagnostic, not the generic "undefined variable"
// message env.Get would otherwise produce.
func TestSelfOutsideInstanceMethodHasTargetedError(t *testing.T) {
	_, err := tryEvalProgram(`let x = self`)
	if err == nil {
		t.Fatal("expected error for self at top level")
	}
	if !strings.Contains(err.Error(), "'self' is only available inside instance methods") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// A throw raised inside a user-defined operator overload, match comparator,
// for-in iterator, or subscript assignment must propagate as a ThrowSignal
// so try/catch can handle it. A Send call site that wraps such signals into
// RuntimeError would make catches silently miss.
func TestThrowFromOverloadedOperatorIsCatchable(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{
			"binary operator",
			`
class Box { func +(other) { throw "binop-boom" } }
let b = Box.alloc()
var _r = "missed"
try { let _ = b + 1 } catch (e) { _r = e }
`,
		},
		{
			"match equality",
			`
class Box { func ==(other) { throw "match-boom" } }
let b = Box.alloc()
var _r = "missed"
try {
  let _ = match (b) {
    case 1 => "one"
    case let x => "other"
  }
} catch (e) { _r = e }
`,
		},
		{
			"for-in iterator",
			`
class BadIter { func next { throw "iter-boom" } }
class BadIterable { func iterator { return BadIter.alloc() } }
var _r = "missed"
try {
  for (x in BadIterable.alloc()) {
    println(x)
  }
} catch (e) { _r = e }
`,
		},
		{
			"subscript assignment",
			`
class Box { func atPut(i, v) { throw "atPut-boom" } }
let b = Box.alloc()
var _r = "missed"
try { b[0] = 1 } catch (e) { _r = e }
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			obj, err := tryEvalProgram(tc.source)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			s, ok := obj.(*runtime.NtString)
			if !ok {
				t.Fatalf("expected *NtString, got %T", obj)
			}
			if s.Value == "missed" {
				t.Errorf("catch did not run — ThrowSignal was swallowed")
			}
		})
	}
}

// Deep non-tail recursion that then tail-calls from the base case is
// still bounded by maxCallDepth: the non-tail stack has to fit, and the
// trampoline only saves future tail bounces — not the existing frames.
// A file that uses 200 non-tail frames before entering a long tail loop
// works; 260 non-tail frames hits the limit before the loop can start.
func TestTCO_NonTailDepthPlusTailLoopRespectsLimit(t *testing.T) {
	t.Run("within_limit", func(t *testing.T) {
		src := `
func nonTail(n, after) {
    if (n <= 0) { return after() }
    return 1 + nonTail(n - 1, after)
}
func tailCounter(n) {
    if (n <= 0) { return 0 }
    return tailCounter(n - 1)
}
let _result = nonTail(200, () => tailCounter(5000))
`
		result := evalProgram(t, src)
		if result.String() != "200" {
			t.Errorf("expected 200, got %s", result.String())
		}
	})

	t.Run("over_limit_is_fatal_runtime_error", func(t *testing.T) {
		src := `
func nonTail(n, after) {
    if (n <= 0) { return after() }
    return 1 + nonTail(n - 1, after)
}
func tailCounter(n) {
    if (n <= 0) { return 0 }
    return tailCounter(n - 1)
}
let _ = nonTail(260, () => tailCounter(5000))
`
		_, err := tryEvalProgram(src)
		if err == nil {
			t.Fatal("expected stack overflow")
		}
		if _, ok := err.(*RuntimeError); !ok {
			t.Errorf("expected *RuntimeError, got %T", err)
		}
		if !strings.Contains(err.Error(), "stack overflow") {
			t.Errorf("expected stack-overflow message, got %v", err)
		}
	})
}

// TestStackOverflowEscapesTryCatch documents that stack overflow is a
// fatal RuntimeError rather than a catchable ThrowSignal. Unlike other
// runtime errors (does-not-understand, divide-by-zero, index out of
// bounds) that were unified as ThrowSignals, stack exhaustion stays
// fatal because recovery is unsafe when the stack is full.
func TestStackOverflowEscapesTryCatch(t *testing.T) {
	src := `
func deep(n) {
    if (n <= 0) { return 0 }
    return 1 + deep(n - 1)
}
var caught = "nope"
try { let _ = deep(1000) } catch (e) { caught = e }
let _r = caught
`
	_, err := tryEvalProgram(src)
	if err == nil {
		t.Fatal("expected overflow to escape try/catch")
	}
	re, ok := err.(*RuntimeError)
	if !ok {
		t.Fatalf("expected *RuntimeError, got %T", err)
	}
	if !strings.Contains(re.Message, "stack overflow") {
		t.Errorf("expected stack-overflow message, got %q", re.Message)
	}
}

// After a TCO call returns via the trampoline, the interpreter's callStack
// must return to its prior depth. A premature manual pop inside the
// trampoline double-pops once the deferred popFrame also fires on return.
func TestTCO_CallStackDepthRestoredAfterTrampoline(t *testing.T) {
	src := `
func countdown(n) {
	if (n <= 0) {
		return 0
	}
	return countdown(n - 1)
}
let _result = countdown(20)
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parse error: %v", errs[0])
	}
	interp := MustNew(io.Discard, nil)
	before := len(interp.callStack)
	if err := interp.Run(prog); err != nil {
		t.Fatalf("run: %v", err)
	}
	after := len(interp.callStack)
	if after != before {
		t.Errorf("callStack depth changed after TCO run: before=%d after=%d", before, after)
	}
}
