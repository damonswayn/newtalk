package runtime

import "testing"

func TestArrayIteratorNext(t *testing.T) {
	elements := []Object{NewInteger(1), NewInteger(2), NewInteger(3)}
	it := NewArrayIterator(elements)

	for i, want := range []int64{1, 2, 3} {
		got, err := it.Send("next", nil)
		if err != nil {
			t.Fatalf("step %d: unexpected error: %v", i, err)
		}
		n, ok := got.(*NtInteger)
		if !ok {
			t.Fatalf("step %d: expected *NtInteger, got %T", i, got)
		}
		if n.Value != want {
			t.Errorf("step %d: got %d, want %d", i, n.Value, want)
		}
	}

	got, err := it.Send("next", nil)
	if err != nil {
		t.Fatalf("exhausted: unexpected error: %v", err)
	}
	if _, ok := got.(*NtNil); !ok {
		t.Errorf("exhausted: expected NtNil, got %T (%v)", got, got)
	}
}

func TestArrayIteratorEmpty(t *testing.T) {
	it := NewArrayIterator([]Object{})
	got, err := it.Send("next", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := got.(*NtNil); !ok {
		t.Errorf("expected NtNil from empty iterator, got %T (%v)", got, got)
	}
}

func TestRangeIteratorNext(t *testing.T) {
	it := NewRangeIterator(0, 3)

	for i, want := range []int64{0, 1, 2} {
		got, err := it.Send("next", nil)
		if err != nil {
			t.Fatalf("step %d: unexpected error: %v", i, err)
		}
		n, ok := got.(*NtInteger)
		if !ok {
			t.Fatalf("step %d: expected *NtInteger, got %T", i, got)
		}
		if n.Value != want {
			t.Errorf("step %d: got %d, want %d", i, n.Value, want)
		}
	}

	got, err := it.Send("next", nil)
	if err != nil {
		t.Fatalf("exhausted: unexpected error: %v", err)
	}
	if _, ok := got.(*NtNil); !ok {
		t.Errorf("exhausted: expected NtNil, got %T (%v)", got, got)
	}
}

func TestRangeIteratorEmpty(t *testing.T) {
	it := NewRangeIterator(5, 5)
	got, err := it.Send("next", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := got.(*NtNil); !ok {
		t.Errorf("expected NtNil from empty range iterator, got %T (%v)", got, got)
	}
}
