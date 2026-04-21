package interpreter

import (
	"strings"
	"testing"
)

// TestIsValidTraceCategory covers the loop in isValidTraceCategory,
// including the match and no-match paths.
func TestIsValidTraceCategory(t *testing.T) {
	cases := []struct {
		name     string
		category string
		want     bool
	}{
		{"exec_is_valid", "exec", true},
		{"call_is_valid", "call", true},
		{"send_is_valid", "send", true},
		{"require_is_valid", "require", true},
		{"actor_is_valid", "actor", true},
		{"future_is_valid", "future", true},
		{"unknown_rejected", "bogus", false},
		{"empty_rejected", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := isValidTraceCategory(tc.category)
			if got != tc.want {
				t.Errorf("isValidTraceCategory(%q) = %v, want %v", tc.category, got, tc.want)
			}
		})
	}
}

// TestValidateTraceSpec exercises every branch of ValidateTraceSpec:
// empty input, comma-separated known categories, "all", unknown
// category, and whitespace-only entries.
func TestValidateTraceSpec(t *testing.T) {
	cases := []struct {
		name    string
		spec    string
		wantErr string // substring; empty means no error
	}{
		{"empty_ok", "", ""},
		{"whitespace_only_ok", "   ", ""},
		{"all_ok", "all", ""},
		{"single_valid", "exec", ""},
		{"multiple_valid", "exec,call,send", ""},
		{"with_whitespace", "  exec  ,  call  ", ""},
		{"with_all_mixed", "all,exec", ""},
		{"empty_segment_skipped", "exec,,call", ""},
		{"unknown_rejects", "exec,bogus", `unknown trace category "bogus"`},
		{"only_unknown_rejects", "nope", `unknown trace category "nope"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTraceSpec(tc.spec)
			if tc.wantErr == "" {
				if err != nil {
					t.Errorf("ValidateTraceSpec(%q) = %v, want nil", tc.spec, err)
				}
			} else {
				if err == nil {
					t.Fatalf("ValidateTraceSpec(%q) = nil, want error containing %q", tc.spec, tc.wantErr)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("ValidateTraceSpec(%q) error = %q, want substring %q", tc.spec, err.Error(), tc.wantErr)
				}
			}
		})
	}
}
