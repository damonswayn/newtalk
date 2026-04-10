package runtime

import (
	"math"
	"strings"
	"testing"
)

func TestIntegerArithmetic(t *testing.T) {
	tests := []struct {
		name     string
		left     int64
		selector string
		right    int64
		want     int64
	}{
		{"addition", 10, "+", 3, 13},
		{"subtraction", 10, "-", 3, 7},
		{"multiplication", 4, "*", 5, 20},
		{"division", 20, "/", 4, 5},
		{"modulo", 10, "%", 3, 1},
		{"add negative", 5, "+", -3, 2},
		{"multiply by zero", 99, "*", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left := NewInteger(tt.left)
			right := NewInteger(tt.right)

			result, err := left.Send(tt.selector, []Object{right})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			intResult, ok := result.(*NtInteger)
			if !ok {
				t.Fatalf("expected *NtInteger, got %T", result)
			}
			if intResult.Value != tt.want {
				t.Errorf("expected %d, got %d", tt.want, intResult.Value)
			}
		})
	}
}

func TestIntegerDivisionByZero(t *testing.T) {
	left := NewInteger(10)
	right := NewInteger(0)

	_, err := left.Send("/", []Object{right})
	if err == nil {
		t.Fatal("expected error for division by zero, got nil")
	}
}

func TestIntegerModuloByZero(t *testing.T) {
	left := NewInteger(10)
	right := NewInteger(0)

	_, err := left.Send("%", []Object{right})
	if err == nil {
		t.Fatal("expected error for modulo by zero, got nil")
	}
}

func TestIntegerComparison(t *testing.T) {
	tests := []struct {
		name     string
		left     int64
		selector string
		right    int64
		want     bool
	}{
		{"equal true", 5, "==", 5, true},
		{"equal false", 5, "==", 6, false},
		{"not equal true", 5, "!=", 6, true},
		{"not equal false", 5, "!=", 5, false},
		{"less than true", 3, "<", 5, true},
		{"less than false", 5, "<", 3, false},
		{"less than equal", 5, "<", 5, false},
		{"greater than true", 5, ">", 3, true},
		{"greater than false", 3, ">", 5, false},
		{"greater than equal", 5, ">", 5, false},
		{"less or equal true", 5, "<=", 5, true},
		{"less or equal less", 3, "<=", 5, true},
		{"less or equal false", 6, "<=", 5, false},
		{"greater or equal true", 5, ">=", 5, true},
		{"greater or equal greater", 6, ">=", 5, true},
		{"greater or equal false", 3, ">=", 5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left := NewInteger(tt.left)
			right := NewInteger(tt.right)

			result, err := left.Send(tt.selector, []Object{right})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			boolResult, ok := result.(*NtBool)
			if !ok {
				t.Fatalf("expected *NtBool, got %T", result)
			}
			if boolResult.Value != tt.want {
				t.Errorf("expected %v, got %v", tt.want, boolResult.Value)
			}
		})
	}
}

func TestIntegerSqrt(t *testing.T) {
	n := NewInteger(9)

	result, err := n.Send("sqrt", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	floatResult, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}
	if floatResult.Value != 3.0 {
		t.Errorf("expected 3.0, got %f", floatResult.Value)
	}
}

func TestIntegerUnknownMessage(t *testing.T) {
	n := NewInteger(1)

	_, err := n.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message, got nil")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected 'bogus' in error, got: %v", err)
	}
}

func TestIntegerEqualityWithNil(t *testing.T) {
	n := NewInteger(1)

	result, err := n.Send("==", []Object{NtNilValue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected 1 == nil to be false")
	}
}

func TestIntegerNotEqualWithNil(t *testing.T) {
	n := NewInteger(1)

	result, err := n.Send("!=", []Object{NtNilValue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected 1 != nil to be true")
	}
}

// ---------------------------------------------------------------------------
// TestToStringOnAllTypes
// ---------------------------------------------------------------------------

func TestToStringOnAllTypes(t *testing.T) {
	tests := []struct {
		name string
		obj  Object
		want string
	}{
		{"integer", NewInteger(42), "42"},
		{"negative integer", NewInteger(-7), "-7"},
		{"float", NewFloat(3.14), "3.14"},
		{"string", NewString("hello"), "hello"},
		{"bool true", NtTrue, "true"},
		{"bool false", NtFalse, "false"},
		{"nil", NtNilValue, "nil"},
		{"symbol", NewSymbol("foo"), ":foo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.obj.Send("toString", nil)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			s, ok := result.(*NtString)
			if !ok {
				t.Fatalf("expected *NtString, got %T", result)
			}
			if s.Value != tt.want {
				t.Errorf("expected %q, got %q", tt.want, s.Value)
			}
		})
	}
}

func TestStringToStringReturnsSelf(t *testing.T) {
	str := NewString("hello")
	result, err := str.Send("toString", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != str {
		t.Error("expected toString on NtString to return the receiver itself")
	}
}

func TestStringRespondsToAndPerform(t *testing.T) {
	str := NewString("hello")

	result, err := str.Send("respondsTo", []Object{NewSymbol("toUpper")})
	if err != nil {
		t.Fatalf("respondsTo: %v", err)
	}
	if result != NtTrue {
		t.Fatalf("respondsTo(toUpper) = %v, want true", result)
	}

	result, err = str.Send("respondsTo", []Object{NewSymbol("missing")})
	if err != nil {
		t.Fatalf("respondsTo missing: %v", err)
	}
	if result != NtFalse {
		t.Fatalf("respondsTo(missing) = %v, want false", result)
	}

	performed, err := str.Send("perform", []Object{NewSymbol("toUpper")})
	if err != nil {
		t.Fatalf("perform: %v", err)
	}
	upper, ok := performed.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", performed)
	}
	if upper.Value != "HELLO" {
		t.Fatalf("perform(toUpper) = %q, want %q", upper.Value, "HELLO")
	}

	performed, err = str.Send("performWithArguments", []Object{
		NewSymbol("substring"),
		NewArray([]Object{NewInteger(1), NewInteger(4)}),
	})
	if err != nil {
		t.Fatalf("performWithArguments: %v", err)
	}
	part, ok := performed.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", performed)
	}
	if part.Value != "ell" {
		t.Fatalf("performWithArguments(substring) = %q, want %q", part.Value, "ell")
	}
}

func TestStringClassNameAndSelectors(t *testing.T) {
	str := NewString("hello")

	className, err := str.Send("className", nil)
	if err != nil {
		t.Fatalf("className: %v", err)
	}
	name, ok := className.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", className)
	}
	if name.Value != "String" {
		t.Fatalf("className = %q, want %q", name.Value, "String")
	}

	selectors, err := str.Send("selectors", nil)
	if err != nil {
		t.Fatalf("selectors: %v", err)
	}
	assertSelectorArrayContains(t, selectors, "toUpper", "respondsTo", "className", "selectors")
}

func assertSelectorArrayContains(t *testing.T, obj Object, expected ...string) {
	t.Helper()

	arr, ok := obj.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", obj)
	}

	found := make(map[string]bool, len(arr.Elements))
	for _, el := range arr.Elements {
		sym, ok := el.(*NtSymbol)
		if !ok {
			t.Fatalf("expected selector array element to be *NtSymbol, got %T", el)
		}
		found[sym.Name] = true
	}

	for _, selector := range expected {
		if !found[selector] {
			t.Fatalf("expected selector %q in %v", selector, found)
		}
	}
}

func assertStringArrayContains(t *testing.T, obj Object, expected ...string) {
	t.Helper()

	arr, ok := obj.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", obj)
	}

	found := make(map[string]bool, len(arr.Elements))
	for _, el := range arr.Elements {
		str, ok := el.(*NtString)
		if !ok {
			t.Fatalf("expected string array element to be *NtString, got %T", el)
		}
		found[str.Value] = true
	}

	for _, value := range expected {
		if !found[value] {
			t.Fatalf("expected value %q in %v", value, found)
		}
	}
}

// ---------------------------------------------------------------------------
// TestTypeConversions
// ---------------------------------------------------------------------------

func TestIntegerToFloat(t *testing.T) {
	n := NewInteger(42)
	result, err := n.Send("toFloat", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}
	if f.Value != 42.0 {
		t.Errorf("expected 42.0, got %f", f.Value)
	}
}

func TestFloatToInteger(t *testing.T) {
	n := NewFloat(3.9)
	result, err := n.Send("toInteger", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	i, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if i.Value != 3 {
		t.Errorf("expected 3 (truncated), got %d", i.Value)
	}
}

func TestStringToIntegerValid(t *testing.T) {
	s := NewString("123")
	result, err := s.Send("toInteger", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	i, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if i.Value != 123 {
		t.Errorf("expected 123, got %d", i.Value)
	}
}

func TestStringToIntegerWithWhitespace(t *testing.T) {
	s := NewString("  456  ")
	result, err := s.Send("toInteger", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	i, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if i.Value != 456 {
		t.Errorf("expected 456, got %d", i.Value)
	}
}

func TestStringToIntegerInvalid(t *testing.T) {
	s := NewString("not a number")
	result, err := s.Send("toInteger", nil)
	if err != nil {
		t.Fatalf("expected no error for invalid toInteger, got %v", err)
	}
	if result != NtNilValue {
		t.Errorf("expected NtNilValue for invalid toInteger, got %T (%v)", result, result)
	}
}

func TestStringToFloatValid(t *testing.T) {
	s := NewString("2.718")
	result, err := s.Send("toFloat", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}
	if math.Abs(f.Value-2.718) > 1e-9 {
		t.Errorf("expected 2.718, got %f", f.Value)
	}
}

func TestStringToFloatWithWhitespace(t *testing.T) {
	s := NewString("  1.5  ")
	result, err := s.Send("toFloat", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}
	if math.Abs(f.Value-1.5) > 1e-9 {
		t.Errorf("expected 1.5, got %f", f.Value)
	}
}

func TestStringToFloatInvalid(t *testing.T) {
	s := NewString("abc")
	result, err := s.Send("toFloat", nil)
	if err != nil {
		t.Fatalf("expected no error for invalid toFloat, got %v", err)
	}
	if result != NtNilValue {
		t.Errorf("expected NtNilValue for invalid toFloat, got %T (%v)", result, result)
	}
}

func TestIntegerArithmeticTypeMismatch(t *testing.T) {
	n := NewInteger(1)

	_, err := n.Send("+", []Object{NewString("oops")})
	if err == nil {
		t.Fatal("expected error for type mismatch, got nil")
	}
}

func TestIntegerArithmeticWrongArgCount(t *testing.T) {
	n := NewInteger(1)

	_, err := n.Send("+", nil)
	if err == nil {
		t.Fatal("expected error for wrong arg count, got nil")
	}

	_, err = n.Send("+", []Object{NewInteger(1), NewInteger(2)})
	if err == nil {
		t.Fatal("expected error for too many args, got nil")
	}
}

func TestFloatArithmetic(t *testing.T) {
	tests := []struct {
		name     string
		left     float64
		selector string
		right    float64
		want     float64
	}{
		{"addition", 1.5, "+", 2.5, 4.0},
		{"subtraction", 10.0, "-", 3.5, 6.5},
		{"multiplication", 2.5, "*", 4.0, 10.0},
		{"division", 10.0, "/", 4.0, 2.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left := NewFloat(tt.left)
			right := NewFloat(tt.right)

			result, err := left.Send(tt.selector, []Object{right})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			floatResult, ok := result.(*NtFloat)
			if !ok {
				t.Fatalf("expected *NtFloat, got %T", result)
			}
			if floatResult.Value != tt.want {
				t.Errorf("expected %f, got %f", tt.want, floatResult.Value)
			}
		})
	}
}

func TestFloatDivisionByZero(t *testing.T) {
	left := NewFloat(10.0)
	right := NewFloat(0.0)

	_, err := left.Send("/", []Object{right})
	if err == nil {
		t.Fatal("expected error for division by zero, got nil")
	}
}

func TestFloatComparison(t *testing.T) {
	tests := []struct {
		name     string
		left     float64
		selector string
		right    float64
		want     bool
	}{
		{"equal true", 3.14, "==", 3.14, true},
		{"equal false", 3.14, "==", 2.71, false},
		{"not equal true", 3.14, "!=", 2.71, true},
		{"not equal false", 3.14, "!=", 3.14, false},
		{"less than true", 1.0, "<", 2.0, true},
		{"less than false", 2.0, "<", 1.0, false},
		{"greater than true", 2.0, ">", 1.0, true},
		{"greater than false", 1.0, ">", 2.0, false},
		{"less or equal true", 1.0, "<=", 1.0, true},
		{"less or equal false", 2.0, "<=", 1.0, false},
		{"greater or equal true", 1.0, ">=", 1.0, true},
		{"greater or equal false", 1.0, ">=", 2.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left := NewFloat(tt.left)
			right := NewFloat(tt.right)

			result, err := left.Send(tt.selector, []Object{right})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			boolResult, ok := result.(*NtBool)
			if !ok {
				t.Fatalf("expected *NtBool, got %T", result)
			}
			if boolResult.Value != tt.want {
				t.Errorf("expected %v, got %v", tt.want, boolResult.Value)
			}
		})
	}
}

func TestFloatSqrt(t *testing.T) {
	n := NewFloat(2.0)

	result, err := n.Send("sqrt", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	floatResult, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}

	expected := math.Sqrt(2.0)
	if floatResult.Value != expected {
		t.Errorf("expected %f, got %f", expected, floatResult.Value)
	}
}

func TestFloatEqualityCrossType(t *testing.T) {
	f := NewFloat(1.0)

	result, err := f.Send("==", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected cross-type equality to be false")
	}
}

func TestStringConcat(t *testing.T) {
	left := NewString("hello")
	right := NewString(" world")

	result, err := left.Send("++", []Object{right})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "hello world" {
		t.Errorf("expected %q, got %q", "hello world", strResult.Value)
	}
}

func TestStringConcatMixedType(t *testing.T) {
	left := NewString("x=")
	right := NewInteger(42)

	result, err := left.Send("++", []Object{right})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "x=42" {
		t.Errorf("expected %q, got %q", "x=42", strResult.Value)
	}
}

func TestStringLength(t *testing.T) {
	s := NewString("hello")

	result, err := s.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 5 {
		t.Errorf("expected 5, got %d", intResult.Value)
	}
}

func TestStringLengthUnicode(t *testing.T) {
	// "café" is 5 bytes but 4 runes. Length should count runes.
	s := NewString("café")
	result, err := s.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	length := result.(*NtInteger).Value
	if length != 4 {
		t.Errorf("expected 4 runes, got %d", length)
	}
}

func TestStringEquality(t *testing.T) {
	a1 := NewString("a")
	a2 := NewString("a")
	b := NewString("b")

	result, err := a1.Send("==", []Object{a2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected \"a\" == \"a\" to be true")
	}

	result, err = a1.Send("==", []Object{b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected \"a\" == \"b\" to be false")
	}
}

func TestStringNotEqual(t *testing.T) {
	a := NewString("a")
	b := NewString("b")

	result, err := a.Send("!=", []Object{b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected \"a\" != \"b\" to be true")
	}
}

func TestBoolNot(t *testing.T) {
	result, err := NtTrue.Send("!", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected !true to be false")
	}

	result, err = NtFalse.Send("!", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected !false to be true")
	}
}

func TestBoolAnd(t *testing.T) {
	result, err := NtTrue.Send("&&", []Object{NtFalse})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected true && false to be false")
	}

	result, err = NtTrue.Send("&&", []Object{NtTrue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected true && true to be true")
	}
}

func TestBoolOr(t *testing.T) {
	result, err := NtFalse.Send("||", []Object{NtTrue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected false || true to be true")
	}

	result, err = NtFalse.Send("||", []Object{NtFalse})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected false || false to be false")
	}
}

func TestBoolEquality(t *testing.T) {
	result, err := NtTrue.Send("==", []Object{NtTrue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected true == true to be true")
	}

	result, err = NtTrue.Send("!=", []Object{NtFalse})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected true != false to be true")
	}
}

func TestBoolSingletons(t *testing.T) {
	if NewBool(true) != NtTrue {
		t.Error("NewBool(true) should return NtTrue singleton")
	}
	if NewBool(false) != NtFalse {
		t.Error("NewBool(false) should return NtFalse singleton")
	}
}

func TestNilEquality(t *testing.T) {
	result, err := NtNilValue.Send("==", []Object{NtNilValue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected nil == nil to be true")
	}

	result, err = NtNilValue.Send("==", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected nil == 1 to be false")
	}
}

func TestNilNotEqual(t *testing.T) {
	result, err := NtNilValue.Send("!=", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected nil != 1 to be true")
	}

	result, err = NtNilValue.Send("!=", []Object{NtNilValue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected nil != nil to be false")
	}
}

func TestSymbolEquality(t *testing.T) {
	foo1 := NewSymbol("foo")
	foo2 := NewSymbol("foo")
	bar := NewSymbol("bar")

	result, err := foo1.Send("==", []Object{foo2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected :foo == :foo to be true")
	}

	result, err = foo1.Send("==", []Object{bar})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected :foo == :bar to be false")
	}
}

func TestSymbolNotEqual(t *testing.T) {
	foo := NewSymbol("foo")
	bar := NewSymbol("bar")

	result, err := foo.Send("!=", []Object{bar})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected :foo != :bar to be true")
	}
}

func TestStringOutput(t *testing.T) {
	tests := []struct {
		name string
		obj  Object
		want string
	}{
		{"integer", NewInteger(42), "42"},
		{"negative integer", NewInteger(-7), "-7"},
		{"float", NewFloat(3.14), "3.14"},
		{"string", NewString("hello"), "hello"},
		{"bool true", NtTrue, "true"},
		{"bool false", NtFalse, "false"},
		{"nil", NtNilValue, "nil"},
		{"symbol", NewSymbol("foo"), ":foo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.obj.String()
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestNilUnknownMessage(t *testing.T) {
	_, err := NtNilValue.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on nil, got nil")
	}
}

func TestSymbolUnknownMessage(t *testing.T) {
	_, err := NewSymbol("foo").Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on symbol, got nil")
	}
}

func TestFloatUnknownMessage(t *testing.T) {
	_, err := NewFloat(1.0).Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on float, got nil")
	}
}

func TestStringUnknownMessage(t *testing.T) {
	_, err := NewString("hello").Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on string, got nil")
	}
}

func TestBoolUnknownMessage(t *testing.T) {
	_, err := NtTrue.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on bool, got nil")
	}
}

// ---------------------------------------------------------------------------
// Mutation testing: arity and type validation on Send
// ---------------------------------------------------------------------------

func TestIntegerWrongArity(t *testing.T) {
	_, err := NewInteger(1).Send("+", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestIntegerWrongArgType(t *testing.T) {
	_, err := NewInteger(1).Send("+", []Object{NewString("x")})
	if err == nil {
		t.Fatal("expected error for wrong arg type")
	}
}

func TestFloatWrongArity(t *testing.T) {
	_, err := NewFloat(1.0).Send("+", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestFloatWrongArgType(t *testing.T) {
	_, err := NewFloat(1.0).Send("+", []Object{NewString("x")})
	if err == nil {
		t.Fatal("expected error for wrong arg type")
	}
}

func TestStringWrongArity(t *testing.T) {
	_, err := NewString("x").Send("++", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestStringEqualityWrongArity(t *testing.T) {
	_, err := NewString("x").Send("==", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestBoolAndWrongArity(t *testing.T) {
	_, err := NtTrue.Send("&&", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestBoolOrWrongArity(t *testing.T) {
	_, err := NtTrue.Send("||", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestBoolAndWrongType(t *testing.T) {
	_, err := NtTrue.Send("&&", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for wrong arg type")
	}
}

func TestBoolOrWrongType(t *testing.T) {
	_, err := NtFalse.Send("||", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for wrong arg type")
	}
}

func TestBoolEqualityWrongArity(t *testing.T) {
	_, err := NtTrue.Send("==", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestNilEqualityWrongArity(t *testing.T) {
	_, err := NtNilValue.Send("==", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

func TestSymbolEqualityWrongArity(t *testing.T) {
	_, err := NewSymbol("x").Send("==", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity")
	}
}

// Mutation testing: missing && / || cases with left=false and left=true

func TestBoolFalseAndTrue(t *testing.T) {
	result, err := NtFalse.Send("&&", []Object{NtTrue})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtBool).Value != false {
		t.Error("expected false && true to be false")
	}
}

func TestBoolTrueOrFalse(t *testing.T) {
	result, err := NtTrue.Send("||", []Object{NtFalse})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtBool).Value != true {
		t.Error("expected true || false to be true")
	}
}

// ---------------------------------------------------------------------------
// NtString: split, contains, trim, toUpper, toLower, substring
// ---------------------------------------------------------------------------

func TestStringSplit(t *testing.T) {
	s := NewString("a,b,c")
	result, err := s.Send("split", []Object{NewString(",")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(arr.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(arr.Elements))
	}

	want := []string{"a", "b", "c"}
	for i, w := range want {
		str, ok := arr.Elements[i].(*NtString)
		if !ok {
			t.Fatalf("element %d: expected *NtString, got %T", i, arr.Elements[i])
		}
		if str.Value != w {
			t.Errorf("element %d: expected %q, got %q", i, w, str.Value)
		}
	}
}

func TestStringContainsTrue(t *testing.T) {
	s := NewString("hello world")
	result, err := s.Send("contains", []Object{NewString("world")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected contains(\"world\") to be true")
	}
}

func TestStringContainsFalse(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("contains", []Object{NewString("xyz")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected contains(\"xyz\") to be false")
	}
}

func TestStringTrim(t *testing.T) {
	s := NewString("  hello  ")
	result, err := s.Send("trim", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "hello" {
		t.Errorf("expected %q, got %q", "hello", strResult.Value)
	}
}

func TestStringToUpper(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("toUpper", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "HELLO" {
		t.Errorf("expected %q, got %q", "HELLO", strResult.Value)
	}
}

func TestStringToLower(t *testing.T) {
	s := NewString("HELLO")
	result, err := s.Send("toLower", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "hello" {
		t.Errorf("expected %q, got %q", "hello", strResult.Value)
	}
}

func TestStringSubstring(t *testing.T) {
	s := NewString("hello world")
	result, err := s.Send("substring", []Object{NewInteger(0), NewInteger(5)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "hello" {
		t.Errorf("expected %q, got %q", "hello", strResult.Value)
	}
}

func TestStringSubstringOutOfBounds(t *testing.T) {
	s := NewString("hello")

	_, err := s.Send("substring", []Object{NewInteger(0), NewInteger(100)})
	if err == nil {
		t.Fatal("expected error for out-of-bounds substring, got nil")
	}
	if !strings.Contains(err.Error(), "out of bounds") {
		t.Errorf("expected 'out of bounds' in error, got: %v", err)
	}
}

func TestStringSplitWrongArity(t *testing.T) {
	s := NewString("a,b")

	_, err := s.Send("split", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity on split, got nil")
	}
}

// ---------------------------------------------------------------------------
// NtString: regex methods
// ---------------------------------------------------------------------------

func TestStringMatchesRegexTrue(t *testing.T) {
	s := NewString("hello123")
	result, err := s.Send("matchesRegex", []Object{NewString("[0-9]+")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != true {
		t.Error("expected matchesRegex(\"[0-9]+\") on \"hello123\" to be true")
	}
}

func TestStringMatchesRegexFalse(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("matchesRegex", []Object{NewString("[0-9]+")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value != false {
		t.Error("expected matchesRegex(\"[0-9]+\") on \"hello\" to be false")
	}
}

func TestStringFindRegex(t *testing.T) {
	s := NewString("hello123world456")
	result, err := s.Send("findRegex", []Object{NewString("[0-9]+")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "123" {
		t.Errorf("expected %q, got %q", "123", strResult.Value)
	}
}

func TestStringFindRegexNoMatch(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("findRegex", []Object{NewString("[0-9]+")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %T (%v)", result, result)
	}
}

func TestStringFindAllRegex(t *testing.T) {
	s := NewString("a1b2c3")
	result, err := s.Send("findAllRegex", []Object{NewString("[0-9]")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(arr.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(arr.Elements))
	}

	want := []string{"1", "2", "3"}
	for i, w := range want {
		str, ok := arr.Elements[i].(*NtString)
		if !ok {
			t.Fatalf("element %d: expected *NtString, got %T", i, arr.Elements[i])
		}
		if str.Value != w {
			t.Errorf("element %d: expected %q, got %q", i, w, str.Value)
		}
	}
}

func TestStringFindAllRegexNoMatch(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("findAllRegex", []Object{NewString("[0-9]")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(arr.Elements) != 0 {
		t.Errorf("expected empty array, got %d elements", len(arr.Elements))
	}
}

func TestStringReplaceRegex(t *testing.T) {
	s := NewString("hello world")
	result, err := s.Send("replaceRegex", []Object{NewString("[aeiou]"), NewString("*")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strResult, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strResult.Value != "h*ll* w*rld" {
		t.Errorf("expected %q, got %q", "h*ll* w*rld", strResult.Value)
	}
}

func TestStringInvalidRegex(t *testing.T) {
	s := NewString("test")

	_, err := s.Send("matchesRegex", []Object{NewString("[invalid")})
	if err == nil {
		t.Fatal("expected error for invalid regex pattern, got nil")
	}
	if !strings.Contains(err.Error(), "invalid pattern") {
		t.Errorf("expected 'invalid pattern' in error, got: %v", err)
	}
}

func TestStringMatchesRegexWrongArity(t *testing.T) {
	s := NewString("test")

	_, err := s.Send("matchesRegex", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity on matchesRegex, got nil")
	}

	_, err = s.Send("matchesRegex", []Object{NewString("a"), NewString("b")})
	if err == nil {
		t.Fatal("expected error for too many args on matchesRegex, got nil")
	}
}

func TestStringReplaceRegexWrongArity(t *testing.T) {
	s := NewString("test")

	_, err := s.Send("replaceRegex", nil)
	if err == nil {
		t.Fatal("expected error for wrong arity on replaceRegex, got nil")
	}

	_, err = s.Send("replaceRegex", []Object{NewString("a")})
	if err == nil {
		t.Fatal("expected error for wrong arity (1 arg) on replaceRegex, got nil")
	}
}

func TestAllTypesClassReturnsNil(t *testing.T) {
	types := []Object{
		NewString("x"),
		NtTrue,
		NtNilValue,
		NewSymbol("x"),
	}

	for _, obj := range types {
		if obj.Class() != nil {
			t.Errorf("expected Class() to return nil for %T, got %v", obj, obj.Class())
		}
	}
}

func TestIntegerClassFallback(t *testing.T) {
	InitBuiltinClasses()
	IntegerClass.Define("double", &NtMethod{
		Name: "double",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewInteger(self.(*NtInteger).Value * 2), nil
		},
	})
	defer delete(IntegerClass.Methods, "double")

	result, err := NewInteger(5).Send("double", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtInteger).Value != 10 {
		t.Errorf("got %d, want 10", result.(*NtInteger).Value)
	}
}

func TestIntegerClassReturnsClass(t *testing.T) {
	InitBuiltinClasses()
	n := NewInteger(42)
	if n.Class() != IntegerClass {
		t.Error("expected IntegerClass")
	}
}

func TestFloatClassFallback(t *testing.T) {
	InitBuiltinClasses()
	FloatClass.Define("negate", &NtMethod{
		Name: "negate",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewFloat(-self.(*NtFloat).Value), nil
		},
	})
	defer delete(FloatClass.Methods, "negate")

	result, err := NewFloat(3.14).Send("negate", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtFloat).Value != -3.14 {
		t.Errorf("got %g, want -3.14", result.(*NtFloat).Value)
	}
}

func TestFloatClassReturnsClass(t *testing.T) {
	InitBuiltinClasses()
	f := NewFloat(1.5)
	if f.Class() != FloatClass {
		t.Error("expected FloatClass")
	}
}

func TestIntegerFallbackStillErrorsForUnknown(t *testing.T) {
	InitBuiltinClasses()
	_, err := NewInteger(1).Send("nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for unknown selector after fallback")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
}

func TestFloatFallbackStillErrorsForUnknown(t *testing.T) {
	InitBuiltinClasses()
	_, err := NewFloat(1.0).Send("nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for unknown selector after fallback")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// NtString.<
// ---------------------------------------------------------------------------

func TestStringLessThan(t *testing.T) {
	tests := []struct {
		name  string
		left  string
		right string
		want  bool
	}{
		{"a less than b", "a", "b", true},
		{"b not less than a", "b", "a", false},
		{"equal strings", "abc", "abc", false},
		{"empty less than non-empty", "", "a", true},
		{"non-empty not less than empty", "a", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left := NewString(tt.left)
			right := NewString(tt.right)

			result, err := left.Send("<", []Object{right})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			b, ok := result.(*NtBool)
			if !ok {
				t.Fatalf("expected *NtBool, got %T", result)
			}
			if b.Value != tt.want {
				t.Errorf("%q < %q: expected %v, got %v", tt.left, tt.right, tt.want, b.Value)
			}
		})
	}
}

func TestStringLessThanWrongArity(t *testing.T) {
	s := NewString("hello")

	_, err := s.Send("<", nil)
	if err == nil {
		t.Fatal("expected error for < with 0 args")
	}
}

func TestStringLessThanWrongType(t *testing.T) {
	s := NewString("hello")

	_, err := s.Send("<", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for < with non-string arg")
	}
}

func TestStringStartsWith(t *testing.T) {
	result, err := NewString("hello world").Send("startsWith", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtTrue {
		t.Error("expected true for matching prefix")
	}
	result, err = NewString("hello").Send("startsWith", []Object{NewString("world")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtFalse {
		t.Error("expected false for non-matching prefix")
	}
}

func TestStringEndsWith(t *testing.T) {
	result, err := NewString("hello world").Send("endsWith", []Object{NewString("world")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtTrue {
		t.Error("expected true for matching suffix")
	}
	result, err = NewString("hello world").Send("endsWith", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtFalse {
		t.Error("expected false for non-matching suffix")
	}
}

func TestStringReplace(t *testing.T) {
	result, err := NewString("hello world").Send("replace", []Object{NewString("world"), NewString("newtalk")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "hello newtalk" {
		t.Errorf("got %q, want %q", s.Value, "hello newtalk")
	}
}

func TestStringReplaceAll(t *testing.T) {
	result, err := NewString("aabbaa").Send("replace", []Object{NewString("a"), NewString("x")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "xxbbxx" {
		t.Errorf("got %q, want %q", s.Value, "xxbbxx")
	}
}

func TestStringRepeat(t *testing.T) {
	result, err := NewString("ha").Send("repeat", []Object{NewInteger(3)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "hahaha" {
		t.Errorf("got %q, want %q", s.Value, "hahaha")
	}
}

func TestStringPadLeft(t *testing.T) {
	result, err := NewString("42").Send("padLeft", []Object{NewInteger(5), NewString("0")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "00042" {
		t.Errorf("got %q, want %q", s.Value, "00042")
	}
}

func TestStringPadLeftAlreadyWide(t *testing.T) {
	result, err := NewString("hello").Send("padLeft", []Object{NewInteger(3), NewString("0")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "hello" {
		t.Errorf("got %q, want %q (no padding when already wide enough)", s.Value, "hello")
	}
}

func TestStringPadRight(t *testing.T) {
	result, err := NewString("hi").Send("padRight", []Object{NewInteger(5), NewString(".")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "hi..." {
		t.Errorf("got %q, want %q", s.Value, "hi...")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: arity checks with >1 args (not just 0 args)
// ---------------------------------------------------------------------------

func TestIntegerEqualityTooManyArgs(t *testing.T) {
	n := NewInteger(5)
	_, err := n.Send("==", []Object{NewInteger(5), NewInteger(5)})
	if err == nil {
		t.Fatal("expected error for == with 2 args")
	}
}

func TestIntegerNotEqualTooManyArgs(t *testing.T) {
	n := NewInteger(5)
	_, err := n.Send("!=", []Object{NewInteger(5), NewInteger(5)})
	if err == nil {
		t.Fatal("expected error for != with 2 args")
	}
}

func TestIntegerLessThanTooManyArgs(t *testing.T) {
	n := NewInteger(5)
	_, err := n.Send("<", []Object{NewInteger(3), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for < with 2 args")
	}
}

func TestIntegerGreaterThanTooManyArgs(t *testing.T) {
	n := NewInteger(5)
	_, err := n.Send(">", []Object{NewInteger(3), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for > with 2 args")
	}
}

func TestIntegerLessOrEqualTooManyArgs(t *testing.T) {
	n := NewInteger(5)
	_, err := n.Send("<=", []Object{NewInteger(3), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for <= with 2 args")
	}
}

func TestIntegerGreaterOrEqualTooManyArgs(t *testing.T) {
	n := NewInteger(5)
	_, err := n.Send(">=", []Object{NewInteger(3), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for >= with 2 args")
	}
}

func TestIntegerComparisonWrongArity(t *testing.T) {
	n := NewInteger(5)
	for _, sel := range []string{"==", "!=", "<", ">", "<=", ">="} {
		_, err := n.Send(sel, nil)
		if err == nil {
			t.Errorf("expected error for %s with 0 args", sel)
		}
	}
}

func TestIntegerComparisonWrongArgType(t *testing.T) {
	n := NewInteger(5)
	for _, sel := range []string{"<", ">", "<=", ">="} {
		_, err := n.Send(sel, []Object{NewString("x")})
		if err == nil {
			t.Errorf("expected error for %s with string arg", sel)
		}
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: Float arity and type checks
// ---------------------------------------------------------------------------

func TestFloatEqualityWrongArity(t *testing.T) {
	f := NewFloat(1.0)
	_, err := f.Send("==", nil)
	if err == nil {
		t.Fatal("expected error for == with 0 args")
	}
	_, err = f.Send("==", []Object{NewFloat(1.0), NewFloat(2.0)})
	if err == nil {
		t.Fatal("expected error for == with 2 args")
	}
}

func TestFloatNotEqualWrongArity(t *testing.T) {
	f := NewFloat(1.0)
	_, err := f.Send("!=", nil)
	if err == nil {
		t.Fatal("expected error for != with 0 args")
	}
}

func TestFloatComparisonWrongArity(t *testing.T) {
	f := NewFloat(1.0)
	for _, sel := range []string{"<", ">", "<=", ">="} {
		_, err := f.Send(sel, nil)
		if err == nil {
			t.Errorf("expected error for %s with 0 args", sel)
		}
		_, err = f.Send(sel, []Object{NewFloat(1.0), NewFloat(2.0)})
		if err == nil {
			t.Errorf("expected error for %s with 2 args", sel)
		}
	}
}

func TestFloatComparisonWrongArgType(t *testing.T) {
	f := NewFloat(1.0)
	for _, sel := range []string{"<", ">", "<=", ">="} {
		_, err := f.Send(sel, []Object{NewString("x")})
		if err == nil {
			t.Errorf("expected error for float %s with string arg", sel)
		}
	}
}

func TestFloatNotEqualCrossType(t *testing.T) {
	f := NewFloat(1.0)
	result, err := f.Send("!=", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtTrue {
		t.Error("expected float != integer to be true (cross-type)")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtString cross-type equality branch
// The mutation replaces the sel=="==" check with a no-op, causing == and !=
// to return the same value for cross-type comparisons.
// ---------------------------------------------------------------------------

func TestStringEqualityCrossTypeEquality(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("==", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtFalse {
		t.Error("expected string == integer to be false")
	}
}

func TestStringNotEqualCrossType(t *testing.T) {
	s := NewString("hello")
	result, err := s.Send("!=", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != NtTrue {
		t.Error("expected string != integer to be true")
	}
}

// These two tests together catch the mutation that replaces the sel=="==" branch
// with a no-op (which would flip cross-type == to return true, or cross-type != to return false).
func TestStringCrossTypeEqualityDistinction(t *testing.T) {
	s := NewString("x")
	eq, err := s.Send("==", []Object{NtNilValue})
	if err != nil {
		t.Fatalf("unexpected error from ==: %v", err)
	}
	ne, err := s.Send("!=", []Object{NtNilValue})
	if err != nil {
		t.Fatalf("unexpected error from !=: %v", err)
	}
	// == must be false, != must be true — they must be opposite
	if eq == ne {
		t.Error("cross-type == and != returned the same value")
	}
	if eq != NtFalse {
		t.Error("expected == to return false for cross-type")
	}
	if ne != NtTrue {
		t.Error("expected != to return true for cross-type")
	}
}

// Same pattern for NtBool and NtSymbol cross-type equality
func TestBoolCrossTypeEqualityDistinction(t *testing.T) {
	b := NtTrue
	eq, err := b.Send("==", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ne, err := b.Send("!=", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eq != NtFalse {
		t.Error("expected bool == integer to be false")
	}
	if ne != NtTrue {
		t.Error("expected bool != integer to be true")
	}
}

func TestSymbolCrossTypeEqualityDistinction(t *testing.T) {
	sym := NewSymbol("foo")
	eq, err := sym.Send("==", []Object{NewString("foo")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ne, err := sym.Send("!=", []Object{NewString("foo")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eq != NtFalse {
		t.Error("expected :foo == \"foo\" to be false")
	}
	if ne != NtTrue {
		t.Error("expected :foo != \"foo\" to be true")
	}
}

func TestIntegerCrossTypeEqualityDistinction(t *testing.T) {
	n := NewInteger(1)
	eq, err := n.Send("==", []Object{NewFloat(1.0)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ne, err := n.Send("!=", []Object{NewFloat(1.0)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if eq != NtFalse {
		t.Error("expected integer == float to be false")
	}
	if ne != NtTrue {
		t.Error("expected integer != float to be true")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtString method second-arg type checks
// ---------------------------------------------------------------------------

func TestStringSubstringSecondArgWrongType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("substring", []Object{NewInteger(0), NewString("5")})
	if err == nil {
		t.Fatal("expected error for substring with string as end arg")
	}
}

func TestStringSubstringFirstArgWrongType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("substring", []Object{NewString("0"), NewInteger(5)})
	if err == nil {
		t.Fatal("expected error for substring with string as start arg")
	}
}

func TestStringSubstringBoundaries(t *testing.T) {
	s := NewString("hello")

	// start == 0 and end == length is valid (full string)
	result, err := s.Send("substring", []Object{NewInteger(0), NewInteger(5)})
	if err != nil {
		t.Fatalf("unexpected error for full substring: %v", err)
	}
	if result.(*NtString).Value != "hello" {
		t.Errorf("expected \"hello\", got %q", result.(*NtString).Value)
	}

	// negative start is invalid
	_, err = s.Send("substring", []Object{NewInteger(-1), NewInteger(3)})
	if err == nil {
		t.Fatal("expected error for negative start")
	}

	// end == start is valid (empty string)
	result, err = s.Send("substring", []Object{NewInteger(2), NewInteger(2)})
	if err != nil {
		t.Fatalf("unexpected error for empty substring: %v", err)
	}
	if result.(*NtString).Value != "" {
		t.Errorf("expected empty string, got %q", result.(*NtString).Value)
	}

	// end < start is invalid
	_, err = s.Send("substring", []Object{NewInteger(3), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for end < start")
	}

	// end > length is invalid
	_, err = s.Send("substring", []Object{NewInteger(0), NewInteger(6)})
	if err == nil {
		t.Fatal("expected error for end > length")
	}
}

func TestStringReplaceRegexSecondArgWrongType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("replaceRegex", []Object{NewString("[a-z]"), NewInteger(42)})
	if err == nil {
		t.Fatal("expected error for replaceRegex with integer as replacement arg")
	}
}

func TestStringReplaceSecondArgWrongType(t *testing.T) {
	s := NewString("hello world")
	_, err := s.Send("replace", []Object{NewString("world"), NewInteger(42)})
	if err == nil {
		t.Fatal("expected error for replace with integer as replacement arg")
	}
}

func TestStringReplaceFirstArgWrongType(t *testing.T) {
	s := NewString("hello world")
	_, err := s.Send("replace", []Object{NewInteger(1), NewString("world")})
	if err == nil {
		t.Fatal("expected error for replace with integer as old arg")
	}
}

func TestStringPadLeftSecondArgWrongType(t *testing.T) {
	s := NewString("42")
	_, err := s.Send("padLeft", []Object{NewInteger(5), NewInteger(0)})
	if err == nil {
		t.Fatal("expected error for padLeft with integer as pad char")
	}
}

func TestStringPadLeftFirstArgWrongType(t *testing.T) {
	s := NewString("42")
	_, err := s.Send("padLeft", []Object{NewString("5"), NewString("0")})
	if err == nil {
		t.Fatal("expected error for padLeft with string as width arg")
	}
}

func TestStringPadRightSecondArgWrongType(t *testing.T) {
	s := NewString("hi")
	_, err := s.Send("padRight", []Object{NewInteger(5), NewInteger(46)})
	if err == nil {
		t.Fatal("expected error for padRight with integer as pad char")
	}
}

func TestStringPadRightFirstArgWrongType(t *testing.T) {
	s := NewString("hi")
	_, err := s.Send("padRight", []Object{NewString("5"), NewString(".")})
	if err == nil {
		t.Fatal("expected error for padRight with string as width arg")
	}
}

func TestStringContainsWrongArgType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("contains", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for contains with non-string arg")
	}
}

func TestStringSplitWrongArgType(t *testing.T) {
	s := NewString("a,b,c")
	_, err := s.Send("split", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for split with non-string separator")
	}
}

func TestStringStartsWithWrongArgType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("startsWith", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for startsWith with non-string arg")
	}
}

func TestStringEndsWithWrongArgType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("endsWith", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for endsWith with non-string arg")
	}
}

func TestStringRepeatWrongArgType(t *testing.T) {
	s := NewString("ha")
	_, err := s.Send("repeat", []Object{NewString("3")})
	if err == nil {
		t.Fatal("expected error for repeat with non-integer arg")
	}
}

func TestStringMatchesRegexWrongArgType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("matchesRegex", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for matchesRegex with non-string pattern")
	}
}

func TestStringFindRegexWrongArgType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("findRegex", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for findRegex with non-string pattern")
	}
}

func TestStringFindAllRegexWrongArgType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("findAllRegex", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for findAllRegex with non-string pattern")
	}
}

func TestStringReplaceRegexFirstArgWrongType(t *testing.T) {
	s := NewString("hello")
	_, err := s.Send("replaceRegex", []Object{NewInteger(1), NewString("x")})
	if err == nil {
		t.Fatal("expected error for replaceRegex with integer pattern")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtString toInteger / toFloat parse-bits mutation
// The mutation changes ParseInt bit size from 64 to 63, or ParseFloat from 64 to 65/63.
// A value that fits in 63 bits but not 63 bits signed would catch the ParseInt mutation.
// For ParseFloat, bit size 64 vs 63/65 affects precision for large float values.
// ---------------------------------------------------------------------------

func TestStringToIntegerMaxInt64(t *testing.T) {
	// Max int64 value: 9223372036854775807
	// If bit size is changed to 63, ParseInt will reject values > 2^62-1
	s := NewString("9223372036854775807")
	result, err := s.Send("toInteger", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if n.Value != 9223372036854775807 {
		t.Errorf("expected 9223372036854775807, got %d", n.Value)
	}
}

func TestStringToFloatBitSize(t *testing.T) {
	// A float64 value that needs full 64-bit precision.
	// If ParseFloat is called with bitSize 63, the result is clamped differently.
	// 1.7976931348623157e+308 is the max float64; parsing with bitSize 32 gives +Inf.
	// Use a value that's representable in float64 but not float32.
	s := NewString("1.7976931348623157e+308")
	result, err := s.Send("toFloat", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", result)
	}
	if f.Value <= 0 {
		t.Errorf("expected positive max float64, got %g", f.Value)
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtInteger compare boundary (< vs <=, > vs >=)
// The mutations change "<" to "<=" and ">" to ">=" in the compare method.
// The existing tests cover equal values for <= and >=, but we need to verify
// that strictly-less and strictly-greater cases work at boundary.
// ---------------------------------------------------------------------------

func TestIntegerLessThanAtBoundary(t *testing.T) {
	// 4 < 5 must be true; 5 < 5 must be false; 6 < 5 must be false
	cases := []struct {
		left, right int64
		want        bool
	}{
		{4, 5, true},
		{5, 5, false},
		{6, 5, false},
	}
	for _, c := range cases {
		result, err := NewInteger(c.left).Send("<", []Object{NewInteger(c.right)})
		if err != nil {
			t.Fatalf("%d < %d: unexpected error: %v", c.left, c.right, err)
		}
		b := result.(*NtBool)
		if b.Value != c.want {
			t.Errorf("%d < %d: expected %v, got %v", c.left, c.right, c.want, b.Value)
		}
	}
}

func TestIntegerGreaterThanAtBoundary(t *testing.T) {
	cases := []struct {
		left, right int64
		want        bool
	}{
		{6, 5, true},
		{5, 5, false},
		{4, 5, false},
	}
	for _, c := range cases {
		result, err := NewInteger(c.left).Send(">", []Object{NewInteger(c.right)})
		if err != nil {
			t.Fatalf("%d > %d: unexpected error: %v", c.left, c.right, err)
		}
		b := result.(*NtBool)
		if b.Value != c.want {
			t.Errorf("%d > %d: expected %v, got %v", c.left, c.right, c.want, b.Value)
		}
	}
}

func TestFloatLessThanAtBoundary(t *testing.T) {
	cases := []struct {
		left, right float64
		want        bool
	}{
		{1.0, 2.0, true},
		{2.0, 2.0, false},
		{3.0, 2.0, false},
	}
	for _, c := range cases {
		result, err := NewFloat(c.left).Send("<", []Object{NewFloat(c.right)})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b := result.(*NtBool)
		if b.Value != c.want {
			t.Errorf("%g < %g: expected %v, got %v", c.left, c.right, c.want, b.Value)
		}
	}
}

func TestFloatGreaterThanAtBoundary(t *testing.T) {
	cases := []struct {
		left, right float64
		want        bool
	}{
		{3.0, 2.0, true},
		{2.0, 2.0, false},
		{1.0, 2.0, false},
	}
	for _, c := range cases {
		result, err := NewFloat(c.left).Send(">", []Object{NewFloat(c.right)})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		b := result.(*NtBool)
		if b.Value != c.want {
			t.Errorf("%g > %g: expected %v, got %v", c.left, c.right, c.want, b.Value)
		}
	}
}

func TestNtIntegerValidationErrorMessages(t *testing.T) {
	_, err := NewInteger(1).Send("+", nil)
	if err == nil {
		t.Fatal("expected error for + with 0 args")
	}
	if err.Error() != `NtInteger "+" expects exactly 1 argument, got 0` {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = NewInteger(1).Send("+", []Object{NewString("x")})
	if err == nil {
		t.Fatal("expected error for + with string arg")
	}
	if err.Error() != `NtInteger "+" expects *NtInteger argument, got *runtime.NtString` {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNtStringValidationErrorMessages(t *testing.T) {
	_, err := NewString("42").Send("padLeft", []Object{NewString("5"), NewString("0")})
	if err == nil {
		t.Fatal("expected error for padLeft with string width")
	}
	if err.Error() != `NtString "padLeft" expects integer width, got *runtime.NtString` {
		t.Fatalf("unexpected error: %v", err)
	}
}
