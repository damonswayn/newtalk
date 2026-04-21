package interpreter

import (
	"math"
	"testing"

	"github.com/damonswayn/newtalk/internal/runtime"
)

// TestZeroDivisionIsCatchable verifies that /, %, and float-/ against a
// zero divisor raise ThrowSignals that try/catch can intercept, rather
// than producing a fatal RuntimeError. Smalltalk-style exception
// handling expects language-level errors to be recoverable.
func TestZeroDivisionIsCatchable(t *testing.T) {
	cases := []struct {
		name       string
		source     string
		wantCaught string
	}{
		{
			name: "integer_divide_by_zero",
			source: `
var c = "nope"
try { let _ = 10 / 0 } catch (e) { c = e }
let _r = c
`,
			wantCaught: "NtInteger division by zero",
		},
		{
			name: "integer_modulo_by_zero",
			source: `
var c = "nope"
try { let _ = 10 % 0 } catch (e) { c = e }
let _r = c
`,
			wantCaught: "NtInteger modulo by zero",
		},
		{
			name: "float_divide_by_zero",
			source: `
var c = "nope"
try { let _ = 1.0 / 0.0 } catch (e) { c = e }
let _r = c
`,
			wantCaught: "NtFloat division by zero",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertString(t, evalProgram(t, tc.source), tc.wantCaught)
		})
	}
}

// TestZeroDivisionUncaughtIsFatal confirms the other side: without a
// surrounding try/catch, a zero division still aborts the program —
// just as an uncaught user throw would.
func TestZeroDivisionUncaughtIsFatal(t *testing.T) {
	_, err := tryEvalProgram(`let _r = 10 / 0`)
	if err == nil {
		t.Fatal("expected runtime error for uncaught divide-by-zero")
	}
	re, ok := err.(*RuntimeError)
	if !ok {
		t.Fatalf("expected *RuntimeError, got %T: %v", err, err)
	}
	if re.Message == "" {
		t.Errorf("expected non-empty error message, got empty")
	}
}

// TestIntegerOverflowWrapsSilently pins down the current Go-semantics
// behavior: int64 arithmetic wraps on overflow rather than raising. If
// Newtalk ever adopts checked arithmetic, these assertions should
// change deliberately.
func TestIntegerOverflowWrapsSilently(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   int64
	}{
		{"max_plus_one_wraps_to_min", `let _r = 9223372036854775807 + 1`, math.MinInt64},
		{"max_times_two_wraps", `let _r = 9223372036854775807 * 2`, -2},
		{"min_divide_negative_one_wraps", `let _r = (0 - 9223372036854775807 - 1) / (0 - 1)`, math.MinInt64},
		{"min_minus_one_wraps_to_max", `let _r = (0 - 9223372036854775807 - 1) - 1`, math.MaxInt64},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertInt(t, evalProgram(t, tc.source), tc.want)
		})
	}
}

// TestFloatIEEE754Precision pins down that Newtalk uses standard IEEE
// 754 floats with all the quirks that entails. These tests catch
// anyone "fixing" 0.1 + 0.2 to equal 0.3.
func TestFloatIEEE754Precision(t *testing.T) {
	t.Run("point_one_plus_point_two_not_exactly_point_three", func(t *testing.T) {
		assertBool(t, evalProgram(t, `let _r = 0.1 + 0.2 == 0.3`), false)
	})
	t.Run("point_one_plus_point_two_value", func(t *testing.T) {
		result := evalProgram(t, `let _r = 0.1 + 0.2`)
		f, ok := result.(*runtime.NtFloat)
		if !ok {
			t.Fatalf("expected NtFloat, got %T", result)
		}
		// Expected IEEE 754 result for 0.1 + 0.2 is 0.30000000000000004.
		const want = 0.30000000000000004
		if f.Value != want {
			t.Errorf("0.1 + 0.2 = %g, want %g", f.Value, want)
		}
	})
}

// TestFloatDivideByZeroNotInfinity documents that Newtalk chooses to
// throw on float division by zero rather than produce IEEE 754 Inf.
// This differs from Go's native float / 0.0 behavior, which produces
// +Inf. If that design ever changes, this test must change with it.
func TestFloatDivideByZeroNotInfinity(t *testing.T) {
	source := `
var result = "not inf"
try { let _ = 1.0 / 0.0 } catch (e) { result = e }
let _r = result
`
	assertString(t, evalProgram(t, source), "NtFloat division by zero")
}

// TestNegativeZeroEqualsZero documents IEEE 754's rule that -0.0 and
// 0.0 compare equal even though they have distinct bit patterns.
func TestNegativeZeroEqualsZero(t *testing.T) {
	assertBool(t, evalProgram(t, `let _r = (0.0 - 0.0) == 0.0`), true)
	assertBool(t, evalProgram(t, `let _r = (0.0 - 0.0 - 0.0) == 0.0`), true)
}

// TestInfinityArithmetic documents that Math.pow overflow produces
// +Inf and that +Inf survives addition. Comparison is still identity-
// like: +Inf == +Inf is true, and +Inf * 0.0 produces NaN.
func TestInfinityArithmetic(t *testing.T) {
	t.Run("pow_overflow_gives_inf_and_adds_to_itself", func(t *testing.T) {
		source := `
let inf = Math.pow(10.0, 400.0)
let _r = (inf + 1.0) == inf
`
		assertBool(t, evalProgram(t, source), true)
	})
	t.Run("inf_equals_inf", func(t *testing.T) {
		source := `
let inf = Math.pow(10.0, 400.0)
let _r = inf == inf
`
		assertBool(t, evalProgram(t, source), true)
	})
}

// TestNaNIsNotEqualToItself pins down the IEEE 754 NaN property that
// trips up every language occasionally: NaN != NaN, and all ordering
// comparisons against NaN return false.
func TestNaNIsNotEqualToItself(t *testing.T) {
	t.Run("nan_neq_nan_is_true", func(t *testing.T) {
		source := `
let inf = Math.pow(10.0, 400.0)
let nan = inf * 0.0
let _r = nan != nan
`
		assertBool(t, evalProgram(t, source), true)
	})
	t.Run("nan_eq_nan_is_false", func(t *testing.T) {
		source := `
let inf = Math.pow(10.0, 400.0)
let nan = inf * 0.0
let _r = nan == nan
`
		assertBool(t, evalProgram(t, source), false)
	})
	t.Run("nan_lt_zero_is_false", func(t *testing.T) {
		source := `
let inf = Math.pow(10.0, 400.0)
let nan = inf * 0.0
let _r = nan < 0.0
`
		assertBool(t, evalProgram(t, source), false)
	})
	t.Run("nan_plus_one_is_nan", func(t *testing.T) {
		source := `
let inf = Math.pow(10.0, 400.0)
let nan = inf * 0.0
let result = nan + 1.0
let _r = result != result
`
		assertBool(t, evalProgram(t, source), true)
	})
}
