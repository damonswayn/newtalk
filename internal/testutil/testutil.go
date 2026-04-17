// Package testutil holds assertion helpers shared across test files.
//
// Runtime's own package-internal tests cannot import this package without
// creating an import cycle, but external tests of the sema, lsp, and
// interpreter packages can. Each helper takes a runtime.Object so callers
// don't have to re-type-assert.
package testutil

import (
	"math"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

// AssertInt fails the test unless obj is an *NtInteger equal to want.
func AssertInt(t *testing.T, obj runtime.Object, want int64) {
	t.Helper()
	v, ok := obj.(*runtime.NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T (%v)", obj, obj)
	}
	if v.Value != want {
		t.Errorf("got %d, want %d", v.Value, want)
	}
}

// AssertFloat fails the test unless obj is an *NtFloat within 1e-9 of want.
func AssertFloat(t *testing.T, obj runtime.Object, want float64) {
	t.Helper()
	v, ok := obj.(*runtime.NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T (%v)", obj, obj)
	}
	if math.Abs(v.Value-want) > 1e-9 {
		t.Errorf("got %g, want %g", v.Value, want)
	}
}

// AssertString fails the test unless obj is an *NtString equal to want.
func AssertString(t *testing.T, obj runtime.Object, want string) {
	t.Helper()
	v, ok := obj.(*runtime.NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T (%v)", obj, obj)
	}
	if v.Value != want {
		t.Errorf("got %q, want %q", v.Value, want)
	}
}

// AssertBool fails the test unless obj is an *NtBool equal to want.
func AssertBool(t *testing.T, obj runtime.Object, want bool) {
	t.Helper()
	v, ok := obj.(*runtime.NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T (%v)", obj, obj)
	}
	if v.Value != want {
		t.Errorf("got %v, want %v", v.Value, want)
	}
}

// AssertNil fails the test unless obj is *NtNil.
func AssertNil(t *testing.T, obj runtime.Object) {
	t.Helper()
	if _, ok := obj.(*runtime.NtNil); !ok {
		t.Fatalf("expected *NtNil, got %T (%v)", obj, obj)
	}
}

// MustParse lexes and parses source, failing the test on lex or parse
// errors. Returns the resulting AST.
func MustParse(t *testing.T, source string) *parser.Program {
	t.Helper()
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("Parse: %v", errs[0])
	}
	return prog
}
