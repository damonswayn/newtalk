// Package integration exercises the full Newtalk pipeline — lexer, parser,
// sema, and interpreter — from Go code. Existing per-package tests cover
// each stage in isolation; tests here catch integration issues where the
// output of one stage feeds the next in unexpected ways.
package integration

import (
	"io"
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
	"github.com/damonswayn/newtalk/internal/sema"
	"github.com/damonswayn/newtalk/internal/testutil"
)

// runPipeline drives source through lex → parse → sema → interpret. Fails
// the test on any stage error. Returns the value bound to `_r` (a
// convention the interpreter tests already use), or nil if none exists.
func runPipeline(t *testing.T, source string) runtime.Object {
	t.Helper()

	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}

	prog, parseErrs := parser.Parse(tokens)
	if len(parseErrs) > 0 {
		t.Fatalf("parser: %v", parseErrs[0])
	}

	for _, diag := range sema.Analyze(prog) {
		if diag.Severity == sema.SeverityError {
			t.Fatalf("sema: %s", diag.Message)
		}
	}

	interp, err := interpreter.New(io.Discard, strings.NewReader(""))
	if err != nil {
		t.Fatalf("interpreter init: %v", err)
	}
	if err := interp.Run(prog); err != nil {
		t.Fatalf("interpreter run: %v", err)
	}

	val, err := interp.Globals().Get("_r")
	if err != nil {
		return nil
	}
	return val
}

func TestPipelineArithmetic(t *testing.T) {
	result := runPipeline(t, `let _r = 1 + 2 * 3`)
	testutil.AssertInt(t, result, 7)
}

func TestPipelineClassWithMethod(t *testing.T) {
	result := runPipeline(t, `
class Greeter {
	func hello { return "hi" }
	func double(x) { return x * 2 }
}
let g = Greeter.alloc()
let _r = g.double(6)
`)
	testutil.AssertInt(t, result, 12)
}

func TestPipelineHigherOrderArray(t *testing.T) {
	result := runPipeline(t, `
let _r = [1, 2, 3, 4, 5]
	.map((x) => x * x)
	.filter((x) => x > 4)
	.reduce(0, (acc, x) => acc + x)
`)
	// 1,2,3,4,5 → 1,4,9,16,25 → 9,16,25 → 50
	testutil.AssertInt(t, result, 50)
}

func TestPipelineStringInterpolation(t *testing.T) {
	result := runPipeline(t, `
let name = "world"
let _r = "Hello, #{name}!"
`)
	testutil.AssertString(t, result, "Hello, world!")
}

func TestPipelineTryCatch(t *testing.T) {
	result := runPipeline(t, `
var caught = "none"
try { throw "boom" } catch (e) { caught = e }
let _r = caught
`)
	testutil.AssertString(t, result, "boom")
}

func TestPipelineDeepTailRecursion(t *testing.T) {
	result := runPipeline(t, `
func countdown(n) {
	if (n <= 0) { return 0 }
	return countdown(n - 1)
}
let _r = countdown(5000)
`)
	testutil.AssertInt(t, result, 0)
}

func TestPipelineRangeWithIterable(t *testing.T) {
	result := runPipeline(t, `
let _r = (1..5).map((x) => x * 10).reduce(0, (acc, x) => acc + x)
`)
	// 1..5 => [1,2,3,4] → [10,20,30,40] → 100
	testutil.AssertInt(t, result, 100)
}

func TestPipelineSemaCatchesTypeMismatch(t *testing.T) {
	source := `let x: Integer = "not a number"`
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	prog, parseErrs := parser.Parse(tokens)
	if len(parseErrs) > 0 {
		t.Fatalf("parser: %v", parseErrs[0])
	}
	diags := sema.Analyze(prog)
	var errorCount int
	for _, d := range diags {
		if d.Severity == sema.SeverityError {
			errorCount++
		}
	}
	if errorCount == 0 {
		t.Errorf("expected at least one sema error for type mismatch, got %d", len(diags))
	}
}
