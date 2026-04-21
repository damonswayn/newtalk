package runtime

import "testing"

// TestPadLeftMultiCharPad covers the bug where a multi-rune pad string
// caused the loop to overshoot the requested width. After the fix, pad
// runes are cycled exactly enough to reach the width.
func TestPadLeftMultiCharPad(t *testing.T) {
	cases := []struct {
		name   string
		value  string
		width  int64
		pad    string
		method string
		want   string
	}{
		{"two_char_pad_exact_fit", "abc", 5, "xy", "padLeft", "xyabc"},
		{"two_char_pad_odd_fit", "abc", 6, "xy", "padLeft", "xyxabc"},
		{"three_char_pad_odd_fit", "abc", 7, "xyz", "padLeft", "xyzxabc"},
		{"pad_exact_single_rune", "abc", 5, "x", "padLeft", "xxabc"},
		{"multibyte_pad_emoji", "abc", 6, "👋", "padLeft", "👋👋👋abc"},
		{"multibyte_pad_emoji_right", "abc", 6, "👋", "padRight", "abc👋👋👋"},
		{"two_char_pad_right", "abc", 7, "xy", "padRight", "abcxyxy"},
		{"two_char_pad_right_odd", "abc", 6, "xy", "padRight", "abcxyx"},
		{"no_padding_needed", "hello", 3, "x", "padLeft", "hello"},
		{"exact_width", "hello", 5, "x", "padLeft", "hello"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewString(tc.value).Send(tc.method, []Object{NewInteger(tc.width), NewString(tc.pad)})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			s, ok := result.(*NtString)
			if !ok {
				t.Fatalf("expected *NtString, got %T", result)
			}
			if s.Value != tc.want {
				t.Errorf("%s(%q, %d, %q) = %q, want %q", tc.method, tc.value, tc.width, tc.pad, s.Value, tc.want)
			}
		})
	}
}

// TestPadEmptyPadStringIsError verifies that the previously-infinite-
// looping case of an empty pad string now surfaces a typed error rather
// than hanging the interpreter.
func TestPadEmptyPadStringIsError(t *testing.T) {
	cases := []struct {
		name   string
		method string
	}{
		{"padLeft", "padLeft"},
		{"padRight", "padRight"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewString("abc").Send(tc.method, []Object{NewInteger(6), NewString("")})
			if err == nil {
				t.Fatalf("expected error for empty pad string on %s", tc.method)
			}
		})
	}
}

// TestStringLengthCountsRunes documents that .length counts runes, not
// bytes, so multi-byte UTF-8 sequences (emoji, accented characters)
// report the visually-expected character count.
func TestStringLengthCountsRunes(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  int64
	}{
		{"ascii", "hello", 5},
		{"with_emoji", "hello 👋", 7},
		{"all_emoji", "👋👋👋", 3},
		{"precomposed_cafe", "café", 4},
		{"with_null_byte", "a\x00b", 3},
		{"empty", "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewString(tc.value).Send("length", nil)
			if err != nil {
				t.Fatalf("length: %v", err)
			}
			n, ok := result.(*NtInteger)
			if !ok {
				t.Fatalf("expected *NtInteger, got %T", result)
			}
			if n.Value != tc.want {
				t.Errorf("length(%q) = %d, want %d", tc.value, n.Value, tc.want)
			}
		})
	}
}

// TestStringSubstringRuneAligned confirms that substring ranges refer to
// rune positions, not byte offsets, and that a range ending at
// rune-count boundary returns the full multibyte tail.
func TestStringSubstringRuneAligned(t *testing.T) {
	cases := []struct {
		name       string
		value      string
		start, end int64
		want       string
	}{
		{"ascii_prefix", "hello 👋", 0, 5, "hello"},
		{"ascii_and_emoji", "hello 👋", 0, 7, "hello 👋"},
		{"emoji_only", "hello 👋", 6, 7, "👋"},
		{"middle_emoji", "a👋b", 1, 2, "👋"},
		{"null_byte_included", "a\x00b", 0, 3, "a\x00b"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewString(tc.value).Send("substring", []Object{NewInteger(tc.start), NewInteger(tc.end)})
			if err != nil {
				t.Fatalf("substring: %v", err)
			}
			s, ok := result.(*NtString)
			if !ok {
				t.Fatalf("expected *NtString, got %T", result)
			}
			if s.Value != tc.want {
				t.Errorf("substring(%q, %d, %d) = %q, want %q", tc.value, tc.start, tc.end, s.Value, tc.want)
			}
		})
	}
}

// TestStringContainsNullByte confirms that null bytes inside a string
// are real characters, not terminators — contains, length, and
// iteration all treat them normally.
func TestStringContainsNullByte(t *testing.T) {
	s := NewString("a\x00b")
	cases := []struct {
		needle string
		want   bool
	}{
		{"a", true},
		{"\x00", true},
		{"b", true},
		{"a\x00", true},
		{"\x00b", true},
		{"ab", false},
	}
	for _, tc := range cases {
		t.Run(tc.needle, func(t *testing.T) {
			result, err := s.Send("contains", []Object{NewString(tc.needle)})
			if err != nil {
				t.Fatalf("contains: %v", err)
			}
			b, ok := result.(*NtBool)
			if !ok {
				t.Fatalf("expected *NtBool, got %T", result)
			}
			if b.Value != tc.want {
				t.Errorf("contains(%q) = %v, want %v", tc.needle, b.Value, tc.want)
			}
		})
	}
}
