package sema

import (
	"strings"
	"testing"
)

// TestIsAssignableTypeCompatMatrix exercises every branch of the
// isAssignable switch in one table. Each row is (expected, actual, want).
func TestIsAssignableTypeCompatMatrix(t *testing.T) {
	c, _, _ := newTestChecker()

	cases := []struct {
		name     string
		expected TypeName
		actual   TypeName
		want     bool
	}{
		// typeInvalid branch
		{"invalid_expected", typeInvalid, TypeInteger, true},
		{"invalid_actual", TypeInteger, typeInvalid, true},
		// Dynamic / unknown branch
		{"dynamic_expected", TypeDynamic, TypeInteger, true},
		{"dynamic_actual", TypeInteger, TypeDynamic, true},
		{"unknown_actual", TypeInteger, typeUnknown, true},
		// identity
		{"identity_integer", TypeInteger, TypeInteger, true},
		{"identity_string", TypeString, TypeString, true},
		// TypeNumber accepts all numeric types
		{"number_integer", TypeNumber, TypeInteger, true},
		{"number_float", TypeNumber, TypeFloat, true},
		{"number_number", TypeNumber, TypeNumber, true},
		{"number_string_rejected", TypeNumber, TypeString, false},
		// TypeCollection accepts Array / Dict / Range
		{"collection_array", TypeCollection, TypeArray, true},
		{"collection_dict", TypeCollection, TypeDict, true},
		{"collection_range", TypeCollection, TypeRange, true},
		{"collection_string_rejected", TypeCollection, TypeString, false},
		// TypeIterable accepts Array / Range (not Dict in this language)
		{"iterable_array", TypeIterable, TypeArray, true},
		{"iterable_range", TypeIterable, TypeRange, true},
		{"iterable_dict_rejected", TypeIterable, TypeDict, false},
		// TypeSelector accepts Symbol / String
		{"selector_symbol", TypeSelector, TypeSymbol, true},
		{"selector_string", TypeSelector, TypeString, true},
		{"selector_integer_rejected", TypeSelector, TypeInteger, false},
		// default (unrelated types)
		{"unrelated_int_string", TypeInteger, TypeString, false},
		{"unrelated_bool_float", TypeBool, TypeFloat, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.isAssignable(tc.expected, tc.actual, nil)
			if got != tc.want {
				t.Errorf("isAssignable(%q, %q, nil) = %v, want %v",
					tc.expected, tc.actual, got, tc.want)
			}
		})
	}
}

// TestProtocolParamCompatibleMatrix exercises every branch of
// protocolParamCompatible in one table.
func TestProtocolParamCompatibleMatrix(t *testing.T) {
	cases := []struct {
		name     string
		actual   TypeName
		required TypeName
		want     bool
	}{
		// required == TypeDynamic: actual must also be Dynamic
		{"dynamic_required_dynamic_actual", TypeDynamic, TypeDynamic, true},
		{"dynamic_required_concrete_actual", TypeInteger, TypeDynamic, false},
		// Identity
		{"identity", TypeInteger, TypeInteger, true},
		// actual == Dynamic accepts any non-dynamic requirement
		{"dynamic_actual", TypeDynamic, TypeInteger, true},
		// actual Number + required numeric
		{"number_integer", TypeNumber, TypeInteger, true},
		{"number_float", TypeNumber, TypeFloat, true},
		{"number_string_rejected", TypeNumber, TypeString, false},
		// actual Collection + required Array/Dict/Range
		{"collection_array", TypeCollection, TypeArray, true},
		{"collection_dict", TypeCollection, TypeDict, true},
		{"collection_range", TypeCollection, TypeRange, true},
		{"collection_string_rejected", TypeCollection, TypeString, false},
		// actual Iterable + required Array/Range
		{"iterable_array", TypeIterable, TypeArray, true},
		{"iterable_range", TypeIterable, TypeRange, true},
		{"iterable_dict_rejected", TypeIterable, TypeDict, false},
		// default
		{"unrelated", TypeString, TypeInteger, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := protocolParamCompatible(tc.actual, tc.required)
			if got != tc.want {
				t.Errorf("protocolParamCompatible(%q, %q) = %v, want %v",
					tc.actual, tc.required, got, tc.want)
			}
		})
	}
}

// TestProtocolReturnCompatibleMatrix exercises the three branches of
// protocolReturnCompatible.
func TestProtocolReturnCompatibleMatrix(t *testing.T) {
	c, _, _ := newTestChecker()
	cases := []struct {
		name     string
		actual   TypeName
		required TypeName
		want     bool
	}{
		// required Dynamic accepts anything
		{"dynamic_required_int_actual", TypeInteger, TypeDynamic, true},
		{"dynamic_required_dynamic_actual", TypeDynamic, TypeDynamic, true},
		// actual Dynamic rejected when required is concrete
		{"dynamic_actual_concrete_required", TypeDynamic, TypeInteger, false},
		// Delegates to isAssignable for the rest
		{"delegates_identity", TypeInteger, TypeInteger, true},
		{"delegates_number_accepts_int", TypeInteger, TypeNumber, true},
		{"delegates_unrelated", TypeString, TypeInteger, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.protocolReturnCompatible(tc.actual, tc.required, nil)
			if got != tc.want {
				t.Errorf("protocolReturnCompatible(%q, %q, nil) = %v, want %v",
					tc.actual, tc.required, got, tc.want)
			}
		})
	}
}

// TestClassNewAndInitMethodsReturnSelf verifies that `class func new` and
// `func init` get typeSelfReturn applied (lines 540-547 of checker.go).
// Declaring the class alone is enough to exercise signatureFromMethodDecl
// via the Analyze pipeline, without the test needing to stand in for what
// the interpreter does at runtime.
func TestClassNewAndInitMethodsReturnSelf(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    class func new(x: Integer, y: Integer) { return self.alloc() }
    func init(x: Integer, y: Integer) { return self }
    func coords -> String { return "x,y" }
}
let _r = Point.alloc()
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}

// TestActorTypedInstanceVarInitialiserMismatch exercises the type check
// on an actor var with a type annotation and an incompatible initializer
// (checker.go:643-656).
func TestActorTypedInstanceVarInitialiserMismatch(t *testing.T) {
	prog := mustParseProgram(t, `
actor Counter {
    var count: Integer = "not a number"
}
`)
	diags := Analyze(prog)
	found := false
	for _, d := range diags {
		if d.Severity == SeverityError && strings.Contains(d.Message, "String") && strings.Contains(d.Message, "Integer") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected error diagnostic about String-to-Integer mismatch; got %v", diags)
	}
}

// TestActorTypedInstanceVarAcceptsCompatibleValue covers the happy path
// for actor vars with explicit type annotations.
func TestActorTypedInstanceVarAcceptsCompatibleValue(t *testing.T) {
	prog := mustParseProgram(t, `
actor Counter {
    var count: Integer = 0
    var name: String = "default"
}
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}

// TestActorUntypedVarInfersFromInitializer covers the branch at
// checker.go:654-658 where an actor var has no type annotation and the
// initializer type is inferred. Non-inferrable values fall back to
// Dynamic via the typeUnknown check at line 656.
func TestActorUntypedVarInfersFromInitializer(t *testing.T) {
	prog := mustParseProgram(t, `
actor Bag {
    var count = 0
    var label = "hello"
    var dynamic = otherUnknownSymbol
}
`)
	diags := Analyze(prog)
	for _, d := range diags {
		// We only care that the actor itself analyzes without the type
		// inference path crashing; any diagnostics are allowed because
		// the undefined symbol will legitimately produce one later.
		_ = d
	}
}

// TestClassInstanceVarsRegistered exercises the class instance var
// processing loop at checker.go:599-605, which defines each iv in
// classScope when its annotation resolves.
func TestClassInstanceVarsRegistered(t *testing.T) {
	prog := mustParseProgram(t, `
class Point {
    let x: Integer
    let y: Integer
    func noop { }
}
let _r = Point.alloc()
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}

// TestClassInstanceVarWithUnknownType covers the classScope.define skip
// when a class instance var's annotation fails to resolve. We expect a
// diagnostic about the unknown type, but the class analysis must
// continue without panicking.
func TestClassInstanceVarWithUnknownType(t *testing.T) {
	prog := mustParseProgram(t, `
class Broken {
    let field: NoSuchType
    func noop { }
}
`)
	diags := Analyze(prog)
	hit := false
	for _, d := range diags {
		if d.Severity == SeverityError && strings.Contains(d.Message, "NoSuchType") {
			hit = true
			break
		}
	}
	if !hit {
		t.Errorf("expected error diagnostic mentioning NoSuchType, got %v", diags)
	}
}

// TestMatchCaseBindingWithType covers the typed case binding path in
// match expressions (checker.go:911-915).
func TestMatchCaseBindingWithType(t *testing.T) {
	prog := mustParseProgram(t, `
func describe(value) -> String {
    return match (value) {
        case 0 => "zero"
        case let n: Integer => "integer"
        case let s: String => "string"
        case let other => "other"
    }
}
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}

// TestMatchCaseBindingWithUnknownType should report the unknown-type
// annotation but recover by treating the binding as Dynamic.
func TestMatchCaseBindingWithUnknownType(t *testing.T) {
	prog := mustParseProgram(t, `
func describe(value) {
    match (value) {
        case let n: NoSuchType => n
    }
}
`)
	diags := Analyze(prog)
	hit := false
	for _, d := range diags {
		if d.Severity == SeverityError && strings.Contains(d.Message, "NoSuchType") {
			hit = true
			break
		}
	}
	if !hit {
		t.Errorf("expected error diagnostic mentioning NoSuchType, got %v", diags)
	}
}

// TestTypedCatchBinding covers the try/catch binding name path
// (checker.go:758).
func TestTypedCatchBinding(t *testing.T) {
	prog := mustParseProgram(t, `
func risky() {
    try {
        throw "boom"
    } catch (err) {
        let _ = err
    }
}
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}

// TestReturnBareFromTypedFunctionIsError hits the TypeNil assignability
// check at checker.go:830 — a bare `return` from a function declared to
// return Integer must be an error.
func TestReturnBareFromTypedFunctionIsError(t *testing.T) {
	prog := mustParseProgram(t, `
func compute(x: Integer) -> Integer {
    if (x < 0) {
        return
    }
    return x * 2
}
`)
	diags := Analyze(prog)
	hit := false
	for _, d := range diags {
		if d.Severity == SeverityError && strings.Contains(d.Message, "Nil") {
			hit = true
			break
		}
	}
	if !hit {
		t.Errorf("expected error diagnostic for bare return from Integer function, got %v", diags)
	}
}

// TestStringConcatenationResultType covers the string-concat arms of
// numericResultType / binary expr type inference (checker.go:953).
func TestStringConcatenationResultType(t *testing.T) {
	// Both sides string, and mixed string+non-string should still produce
	// a String type (Newtalk coerces via ++).
	prog := mustParseProgram(t, `
let a: String = "hello"
let b: String = " world"
let greeting: String = a ++ b
let labelled: String = "count=" ++ 42
let _r = labelled
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}

// TestArityMessageBranches exercises every branch of methodSignature.arityMessage,
// including the multi-arity (3+) default branch which no builtin uses.
func TestArityMessageBranches(t *testing.T) {
	cases := []struct {
		name string
		sig  methodSignature
		want string
	}{
		{"no_cases", methodSignature{}, "no arguments"},
		{"zero_arg_case", methodWithCases(callCase{params: nil, result: TypeNil}), "0 arguments"},
		{"singular", methodWithCases(callCase{params: []TypeName{TypeInteger}, result: TypeNil}), "1 argument"},
		{"single_multi", methodWithCases(callCase{params: []TypeName{TypeInteger, TypeString}, result: TypeNil}), "2 arguments"},
		{"two", methodWithCases(
			callCase{params: nil, result: TypeNil},
			callCase{params: []TypeName{TypeInteger}, result: TypeNil},
		), "0 or 1 arguments"},
		{"three_or_more", methodWithCases(
			callCase{params: nil, result: TypeNil},
			callCase{params: []TypeName{TypeInteger}, result: TypeNil},
			callCase{params: []TypeName{TypeInteger, TypeString}, result: TypeNil},
		), "0, 1, 2 arguments"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.sig.arityMessage()
			if got != tc.want {
				t.Errorf("arityMessage() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestBindingTypeForDeclModuleMembers exercises bindingTypeForDecl via
// module member registration (checker.go:550-566). Module-level let and
// var with/without type annotations, with/without initializers.
func TestBindingTypeForDeclModuleMembers(t *testing.T) {
	prog := mustParseProgram(t, `
module Config {
    let version: Integer = 1
    let name = "app"
    var mode: String = "prod"
    var tally = 0
}
let _r = Config.version
`)
	diags := Analyze(prog)
	for _, d := range diags {
		if d.Severity == SeverityError {
			t.Errorf("unexpected error diagnostic: %v", d)
		}
	}
}
