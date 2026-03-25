package runtime

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// NtArray
// ---------------------------------------------------------------------------

func TestArrayAt(t *testing.T) {
	arr := NewArray([]Object{NewInteger(10), NewInteger(20), NewInteger(30)})

	result, err := arr.Send("at", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 20 {
		t.Errorf("expected 20, got %d", intResult.Value)
	}
}

func TestArrayAtOutOfBounds(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})

	tests := []struct {
		name  string
		index int64
	}{
		{"negative index", -1},
		{"equal to length", 1},
		{"beyond length", 99},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := arr.Send("at", []Object{NewInteger(tt.index)})
			if err == nil {
				t.Fatal("expected error for out of bounds index, got nil")
			}
		})
	}
}

func TestArrayAtNonIntegerIndex(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})

	_, err := arr.Send("at", []Object{NewString("zero")})
	if err == nil {
		t.Fatal("expected error for non-integer index, got nil")
	}
}

func TestArrayLength(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})

	result, err := arr.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 2 {
		t.Errorf("expected 2, got %d", intResult.Value)
	}
}

func TestArrayPush(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})

	result, err := arr.Send("push", []Object{NewInteger(99)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// push returns the array itself
	if result != arr {
		t.Fatal("expected push to return the same array")
	}

	lenResult, err := arr.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intLen, ok := lenResult.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", lenResult)
	}
	if intLen.Value != 2 {
		t.Errorf("expected length 2 after push, got %d", intLen.Value)
	}

	// verify the pushed element is accessible
	atResult, err := arr.Send("at", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intAt, ok := atResult.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", atResult)
	}
	if intAt.Value != 99 {
		t.Errorf("expected 99 at index 1, got %d", intAt.Value)
	}
}

func TestArrayEach(t *testing.T) {
	arr := NewArray([]Object{NewInteger(10), NewInteger(20), NewInteger(30)})

	var collected []int64
	blk := NewBlock(
		[]string{"el"},
		func(args []Object, closureEnv *Env) (Object, error) {
			n := args[0].(*NtInteger)
			collected = append(collected, n.Value)
			return NtNilValue, nil
		},
		NewEnv(nil),
	)

	result, err := arr.Send("each", []Object{blk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue from each, got %T", result)
	}

	if len(collected) != 3 {
		t.Fatalf("expected 3 elements collected, got %d", len(collected))
	}
	want := []int64{10, 20, 30}
	for i, v := range want {
		if collected[i] != v {
			t.Errorf("collected[%d]: expected %d, got %d", i, v, collected[i])
		}
	}
}

func TestArrayEachNonBlock(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})

	_, err := arr.Send("each", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error when passing non-block to each, got nil")
	}
}

func TestArrayString(t *testing.T) {
	tests := []struct {
		name     string
		elements []Object
		want     string
	}{
		{"integers", []Object{NewInteger(1), NewInteger(2), NewInteger(3)}, "[1, 2, 3]"},
		{"mixed", []Object{NewString("a"), NewInteger(1)}, "[a, 1]"},
		{"empty", []Object{}, "[]"},
		{"single", []Object{NtTrue}, "[true]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			arr := NewArray(tt.elements)
			got := arr.String()
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestArrayUnknownMessage(t *testing.T) {
	arr := NewArray(nil)

	_, err := arr.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on array, got nil")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("expected 'bogus' in error, got: %v", err)
	}
}

func TestArrayClassReturnsNil(t *testing.T) {
	arr := NewArray(nil)
	if arr.Class() != nil {
		t.Error("expected array Class() to return nil")
	}
}

// ---------------------------------------------------------------------------
// NtDict
// ---------------------------------------------------------------------------

func TestDictAt(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})

	result, err := d.Send("at", []Object{NewString("b")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 2 {
		t.Errorf("expected 2, got %d", intResult.Value)
	}
}

func TestDictAtMissing(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})

	result, err := d.Send("at", []Object{NewString("z")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue for missing key, got %T (%v)", result, result)
	}
}

func TestDictLength(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("x"), Value: NewInteger(10)},
		{Key: NewString("y"), Value: NewInteger(20)},
	})

	result, err := d.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 2 {
		t.Errorf("expected 2, got %d", intResult.Value)
	}
}

func TestDictKeyComparison(t *testing.T) {
	// Two separately created NtStrings with the same content must match
	// via Send("==", ...), not Go pointer equality.
	key1 := NewString("hello")
	key2 := NewString("hello")

	if key1 == key2 {
		t.Fatal("test setup error: key1 and key2 should be different pointers")
	}

	d := NewDict([]NtDictEntry{
		{Key: key1, Value: NewInteger(42)},
	})

	result, err := d.Send("at", []Object{key2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T (value: %v)", result, result)
	}
	if intResult.Value != 42 {
		t.Errorf("expected 42, got %d", intResult.Value)
	}
}

func TestDictString(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})

	got := d.String()
	if got != "#{a: 1}" {
		t.Errorf("expected %q, got %q", "#{a: 1}", got)
	}
}

func TestDictStringEmpty(t *testing.T) {
	d := NewDict(nil)

	got := d.String()
	if got != "#{}" {
		t.Errorf("expected %q, got %q", "#{}", got)
	}
}

func TestDictUnknownMessage(t *testing.T) {
	d := NewDict(nil)

	_, err := d.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on dict, got nil")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
}

func TestDictClassReturnsNil(t *testing.T) {
	d := NewDict(nil)
	if d.Class() != nil {
		t.Error("expected dict Class() to return nil")
	}
}

// ---------------------------------------------------------------------------
// NtRange
// ---------------------------------------------------------------------------

func TestRangeEach(t *testing.T) {
	r := NewRange(1, 4)

	var collected []int64
	blk := NewBlock(
		[]string{"i"},
		func(args []Object, closureEnv *Env) (Object, error) {
			n := args[0].(*NtInteger)
			collected = append(collected, n.Value)
			return NtNilValue, nil
		},
		NewEnv(nil),
	)

	result, err := r.Send("each", []Object{blk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue from each, got %T", result)
	}

	want := []int64{1, 2, 3}
	if len(collected) != len(want) {
		t.Fatalf("expected %d elements, got %d", len(want), len(collected))
	}
	for i, v := range want {
		if collected[i] != v {
			t.Errorf("collected[%d]: expected %d, got %d", i, v, collected[i])
		}
	}
}

func TestRangeEachNonBlock(t *testing.T) {
	r := NewRange(1, 4)

	_, err := r.Send("each", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error when passing non-block to each, got nil")
	}
}

func TestRangeLength(t *testing.T) {
	r := NewRange(1, 4)

	result, err := r.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 3 {
		t.Errorf("expected 3, got %d", intResult.Value)
	}
}

func TestRangeString(t *testing.T) {
	r := NewRange(1, 4)

	got := r.String()
	if got != "1..4" {
		t.Errorf("expected %q, got %q", "1..4", got)
	}
}

func TestRangeUnknownMessage(t *testing.T) {
	r := NewRange(1, 4)

	_, err := r.Send("bogus", nil)
	if err == nil {
		t.Fatal("expected error for unknown message on range, got nil")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
}

func TestRangeClassReturnsNil(t *testing.T) {
	r := NewRange(1, 4)
	if r.Class() != nil {
		t.Error("expected range Class() to return nil")
	}
}
