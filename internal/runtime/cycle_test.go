package runtime

import (
	"strings"
	"testing"
)

// TestArrayCircularStringSelfRef confirms that a self-referential array
// renders without stack-overflowing. Without cycle detection NtArray.String
// recursed until Go killed the goroutine.
func TestArrayCircularStringSelfRef(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2)})
	a.Elements = append(a.Elements, a)

	got := a.String()
	if !strings.Contains(got, "[...]") {
		t.Errorf("expected [...] marker for self-reference, got %q", got)
	}
	if !strings.HasPrefix(got, "[1, 2,") {
		t.Errorf("expected leading original elements preserved, got %q", got)
	}
}

// TestDictCircularStringSelfRef is the dict counterpart.
func TestDictCircularStringSelfRef(t *testing.T) {
	d := NewDict([]NtDictEntry{{Key: NewString("key"), Value: NewInteger(1)}})
	d.Entries = append(d.Entries, NtDictEntry{Key: NewString("self"), Value: d})

	got := d.String()
	if !strings.Contains(got, "#{...}") {
		t.Errorf("expected #{...} marker for self-reference, got %q", got)
	}
}

// TestArrayCircularIndirectStringRenders covers mutual recursion between
// two arrays.
func TestArrayCircularIndirectStringRenders(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	b := NewArray([]Object{NewInteger(2)})
	a.Elements = append(a.Elements, b)
	b.Elements = append(b.Elements, a)

	got := a.String()
	if !strings.Contains(got, "[...]") {
		t.Errorf("expected [...] marker for mutual reference, got %q", got)
	}
	if strings.Count(got, "[") != strings.Count(got, "]") {
		t.Errorf("unbalanced brackets in %q", got)
	}
}

// TestArrayNonCircularStringUnchanged verifies that ordinary arrays keep
// their existing rendering — the cycle fix must not change normal paths.
func TestArrayNonCircularStringUnchanged(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewString("two"), NewInteger(3)})
	got := a.String()
	if got != `[1, two, 3]` {
		t.Errorf("got %q, want %q", got, `[1, two, 3]`)
	}
}

// TestDictNonCircularStringUnchanged confirms normal dict rendering
// survives the change.
func TestDictNonCircularStringUnchanged(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})
	got := d.String()
	if got != `#{a: 1, b: 2}` {
		t.Errorf("got %q, want %q", got, `#{a: 1, b: 2}`)
	}
}

// TestArrayNestedInsideDictCycleRenders combines the two — a dict value
// pointing to an array pointing back into the dict. Both stringify
// paths must share the same seen map.
func TestArrayNestedInsideDictCycleRenders(t *testing.T) {
	d := NewDict(nil)
	a := NewArray([]Object{d})
	d.Entries = append(d.Entries, NtDictEntry{Key: NewString("arr"), Value: a})

	got := d.String()
	if !strings.Contains(got, "#{...}") {
		t.Errorf("expected #{...} cycle marker in nested case, got %q", got)
	}
}
