package interpreter

import (
	"strings"
	"testing"
)

// TestSendErrorsAreCatchable documents the post-wrapSendError contract:
// any plain error out of a Send call becomes a ThrowSignal so try/catch
// can intercept it. That includes "does not understand", "wrong arg
// type", index-out-of-bounds, and reflection selector errors.
func TestSendErrorsAreCatchable(t *testing.T) {
	cases := []struct {
		name   string
		source string
		wantIn string // substring the caught value must contain
	}{
		{
			name: "does_not_understand",
			source: `
var c = "nope"
try { let _ = (5).frobnicate } catch (e) { c = e }
let _r = c
`,
			wantIn: "does not understand",
		},
		{
			name: "perform_unknown_selector",
			source: `
var c = "nope"
try { let _ = (5).perform(:doesNotExist) } catch (e) { c = e }
let _r = c
`,
			wantIn: "does not understand",
		},
		{
			name: "array_index_out_of_bounds",
			source: `
var c = "nope"
try { let _ = [1, 2, 3].at(100) } catch (e) { c = e }
let _r = c
`,
			wantIn: "out of bounds",
		},
		{
			name: "wrong_arg_type_arithmetic",
			source: `
var c = "nope"
try { let _ = 5 + "str" } catch (e) { c = e }
let _r = c
`,
			wantIn: "*NtInteger",
		},
		{
			name: "respondsTo_with_non_selector_arg",
			source: `
var c = "nope"
try { let _ = (5).respondsTo(42) } catch (e) { c = e }
let _r = c
`,
			wantIn: "must be a Symbol or String",
		},
		{
			name: "performWithArguments_non_array",
			source: `
var c = "nope"
try { let _ = (5).performWithArguments(:add, nil) } catch (e) { c = e }
let _r = c
`,
			wantIn: "must be an Array",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := evalProgram(t, tc.source)
			if s := result.String(); !strings.Contains(s, tc.wantIn) {
				t.Errorf("caught message %q does not contain %q", s, tc.wantIn)
			}
		})
	}
}

// TestRespondsToReturnsFalseForMissing confirms respondsTo surfaces a
// boolean false for unknown selectors rather than throwing. This is the
// usual dynamic-dispatch predicate flow.
func TestRespondsToReturnsFalseForMissing(t *testing.T) {
	assertBool(t, evalProgram(t, `let _r = (5).respondsTo("zzzz")`), false)
}

// TestRespondsToReturnsTrueForKnown rounds out the happy path.
func TestRespondsToReturnsTrueForKnown(t *testing.T) {
	assertBool(t, evalProgram(t, `let _r = (5).respondsTo("+")`), true)
}

// TestClassNameOnBuiltinsAndClasses pins down reflection className for
// a nil, a class object, and a plain scalar.
func TestClassNameOnBuiltinsAndClasses(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"nil_className", `let _r = nil.className`, "Nil"},
		{"integer_class_object", `let _r = Integer.className`, "Class"},
		{"array_instance", `let _r = [1, 2].className`, "Array"},
		{"string_instance", `let _r = "hello".className`, "String"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertString(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

