package runtime

import (
	"fmt"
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

func TestArrayClassReturnsArrayClass(t *testing.T) {
	InitBuiltinClasses()
	arr := NewArray(nil)
	if arr.Class() != ArrayClass {
		t.Errorf("expected array Class() to return ArrayClass, got %v", arr.Class())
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

func TestRangeClassReturnsRangeClass(t *testing.T) {
	InitBuiltinClasses()
	r := NewRange(1, 4)
	if r.Class() != RangeClass {
		t.Errorf("expected range Class() to return RangeClass, got %v", r.Class())
	}
}

func TestRangeReversedLengthClampsToZero(t *testing.T) {
	r := NewRange(10, 5)
	result, err := r.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	length := result.(*NtInteger).Value
	if length != 0 {
		t.Errorf("reversed range length: got %d, want 0", length)
	}
}

func TestRangeZeroLength(t *testing.T) {
	r := NewRange(5, 5)
	result, err := r.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtInteger).Value != 0 {
		t.Errorf("5..5 length: got %d, want 0", result.(*NtInteger).Value)
	}
}

// ---------------------------------------------------------------------------
// Mutation testing: arity validation and edge cases
// ---------------------------------------------------------------------------

func TestArrayAtIndex0(t *testing.T) {
	arr := NewArray([]Object{NewInteger(10), NewInteger(20)})
	result, err := arr.Send("at", []Object{NewInteger(0)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtInteger).Value != 10 {
		t.Errorf("got %d, want 10", result.(*NtInteger).Value)
	}
}

func TestArrayAtWrongArity(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})
	_, err := arr.Send("at", nil)
	if err == nil {
		t.Fatal("expected error for at with 0 args")
	}
}

func TestArrayPushWrongArity(t *testing.T) {
	arr := NewArray([]Object{})
	_, err := arr.Send("push", nil)
	if err == nil {
		t.Fatal("expected error for push with 0 args")
	}
}

func TestArrayEachWrongArity(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})
	_, err := arr.Send("each", nil)
	if err == nil {
		t.Fatal("expected error for each with 0 args")
	}
}

func TestArrayEachWrongType(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})
	_, err := arr.Send("each", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for each with non-block arg")
	}
}

func TestArrayEmptyString(t *testing.T) {
	arr := NewArray([]Object{})
	if arr.String() != "[]" {
		t.Errorf("empty array String(): got %q, want %q", arr.String(), "[]")
	}
}

func TestDictAtWrongArity(t *testing.T) {
	d := NewDict([]NtDictEntry{{Key: NewString("a"), Value: NewInteger(1)}})
	_, err := d.Send("at", nil)
	if err == nil {
		t.Fatal("expected error for at with 0 args")
	}
}

func TestDictEmptyString(t *testing.T) {
	d := NewDict([]NtDictEntry{})
	if d.String() != "#{}" {
		t.Errorf("empty dict String(): got %q, want %q", d.String(), "#{}")
	}
}

func TestNewDictNilNormalization(t *testing.T) {
	d := NewDict(nil)
	if d.Entries == nil {
		t.Error("NewDict(nil) should normalize to empty slice, not nil")
	}
}

func TestRangeEachWrongArity(t *testing.T) {
	r := NewRange(1, 4)
	_, err := r.Send("each", nil)
	if err == nil {
		t.Fatal("expected error for each with 0 args")
	}
}

func TestRangeEachWrongType(t *testing.T) {
	r := NewRange(1, 4)
	_, err := r.Send("each", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for each with non-block arg")
	}
}

func TestArrayEachErrorPropagation(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})
	errBlock := NewBlock([]string{"x"}, func(args []Object, env *Env) (Object, error) {
		return nil, fmt.Errorf("block error")
	}, nil)
	_, err := arr.Send("each", []Object{errBlock})
	if err == nil {
		t.Fatal("expected error propagation from block")
	}
}

func TestRangeEachErrorPropagation(t *testing.T) {
	r := NewRange(1, 3)
	errBlock := NewBlock([]string{"x"}, func(args []Object, env *Env) (Object, error) {
		return nil, fmt.Errorf("block error")
	}, nil)
	_, err := r.Send("each", []Object{errBlock})
	if err == nil {
		t.Fatal("expected error propagation from block")
	}
}

func TestArrayClassFallback(t *testing.T) {
	InitBuiltinClasses()
	ArrayClass.Define("size", &NtMethod{
		Name: "size",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewInteger(int64(len(self.(*NtArray).Elements))), nil
		},
	})
	defer delete(ArrayClass.Methods, "size")

	result, err := NewArray([]Object{NewInteger(1), NewInteger(2)}).Send("size", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtInteger).Value != 2 {
		t.Errorf("got %d, want 2", result.(*NtInteger).Value)
	}
}

func TestArrayFallbackStillErrorsForUnknown(t *testing.T) {
	InitBuiltinClasses()
	_, err := NewArray(nil).Send("nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for unknown selector after fallback")
	}
	if !strings.Contains(err.Error(), "does not understand") {
		t.Errorf("expected 'does not understand' in error, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// toString for collection types
// ---------------------------------------------------------------------------

func TestArrayToString(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result, err := arr.Send("toString", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "[1, 2]" {
		t.Errorf("expected \"[1, 2]\", got %q", s.Value)
	}
}

func TestDictToString(t *testing.T) {
	d := NewDict([]NtDictEntry{{Key: NewString("x"), Value: NewInteger(10)}})
	result, err := d.Send("toString", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "#{x: 10}" {
		t.Errorf("expected \"#{x: 10}\", got %q", s.Value)
	}
}

func TestRangeToString(t *testing.T) {
	r := NewRange(1, 5)
	result, err := r.Send("toString", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "1..5" {
		t.Errorf("expected \"1..5\", got %q", s.Value)
	}
}

// ---------------------------------------------------------------------------
// NtDict new methods
// ---------------------------------------------------------------------------

func TestDictKeys(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})

	result, err := d.Send("keys", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(arr.Elements) != 2 {
		t.Errorf("expected 2 keys, got %d", len(arr.Elements))
	}
}

func TestDictValues(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(10)},
		{Key: NewString("b"), Value: NewInteger(20)},
	})

	result, err := d.Send("values", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	arr, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(arr.Elements) != 2 {
		t.Errorf("expected 2 values, got %d", len(arr.Elements))
	}
}

func TestDictContainsKey(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("x"), Value: NewInteger(1)},
	})

	present, err := d.Send("containsKey", []Object{NewString("x")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if present != NtTrue {
		t.Errorf("expected true for present key, got %v", present)
	}

	absent, err := d.Send("containsKey", []Object{NewString("z")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if absent != NtFalse {
		t.Errorf("expected false for absent key, got %v", absent)
	}
}

func TestDictContainsKeyWrongArity(t *testing.T) {
	d := NewDict(nil)
	_, err := d.Send("containsKey", nil)
	if err == nil {
		t.Fatal("expected error for containsKey with 0 args")
	}
}

func TestDictMerge(t *testing.T) {
	d1 := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})
	d2 := NewDict([]NtDictEntry{
		{Key: NewString("b"), Value: NewInteger(99)},
		{Key: NewString("c"), Value: NewInteger(3)},
	})

	result, err := d1.Send("merge", []Object{d2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	merged, ok := result.(*NtDict)
	if !ok {
		t.Fatalf("expected *NtDict, got %T", result)
	}

	// 3 distinct keys: a, b, c
	if len(merged.Entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(merged.Entries))
	}

	// d2's value should win on conflict for key "b"
	bVal, err := merged.Send("at", []Object{NewString("b")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intVal, ok := bVal.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger for key 'b', got %T", bVal)
	}
	if intVal.Value != 99 {
		t.Errorf("expected b=99 after merge, got %d", intVal.Value)
	}
}

func TestDictMergeWrongArity(t *testing.T) {
	d := NewDict(nil)
	_, err := d.Send("merge", nil)
	if err == nil {
		t.Fatal("expected error for merge with 0 args")
	}
}

func TestDictMergeWrongType(t *testing.T) {
	d := NewDict(nil)
	_, err := d.Send("merge", []Object{NewString("not a dict")})
	if err == nil {
		t.Fatal("expected error for merge with non-dict arg")
	}
}

func TestDictRemove(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})

	result, err := d.Send("remove", []Object{NewString("a")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	removed, ok := result.(*NtDict)
	if !ok {
		t.Fatalf("expected *NtDict, got %T", result)
	}
	if len(removed.Entries) != 1 {
		t.Errorf("expected 1 entry after remove, got %d", len(removed.Entries))
	}

	// remaining key should be "b"
	bVal, err := removed.Send("at", []Object{NewString("b")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intVal, ok := bVal.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", bVal)
	}
	if intVal.Value != 2 {
		t.Errorf("expected b=2, got %d", intVal.Value)
	}
}

func TestDictRemoveMissingKey(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})

	result, err := d.Send("remove", []Object{NewString("z")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	removed, ok := result.(*NtDict)
	if !ok {
		t.Fatalf("expected *NtDict, got %T", result)
	}
	if len(removed.Entries) != 1 {
		t.Errorf("expected 1 entry when removing missing key, got %d", len(removed.Entries))
	}
}

func TestDictRemoveWrongArity(t *testing.T) {
	d := NewDict(nil)
	_, err := d.Send("remove", nil)
	if err == nil {
		t.Fatal("expected error for remove with 0 args")
	}
}

// ---------------------------------------------------------------------------
// NtArray.sort
// ---------------------------------------------------------------------------

func TestArraySortNatural(t *testing.T) {
	arr := NewArray([]Object{NewInteger(3), NewInteger(1), NewInteger(2)})

	result, err := arr.Send("sort", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sorted, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(sorted.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(sorted.Elements))
	}

	want := []int64{1, 2, 3}
	for i, w := range want {
		v, ok := sorted.Elements[i].(*NtInteger)
		if !ok {
			t.Fatalf("sorted[%d]: expected *NtInteger, got %T", i, sorted.Elements[i])
		}
		if v.Value != w {
			t.Errorf("sorted[%d]: expected %d, got %d", i, w, v.Value)
		}
	}
}

func TestArraySortStrings(t *testing.T) {
	arr := NewArray([]Object{NewString("c"), NewString("a"), NewString("b")})

	result, err := arr.Send("sort", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sorted, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(sorted.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(sorted.Elements))
	}

	first, ok := sorted.Elements[0].(*NtString)
	if !ok {
		t.Fatalf("sorted[0]: expected *NtString, got %T", sorted.Elements[0])
	}
	if first.Value != "a" {
		t.Errorf("sorted[0]: expected \"a\", got %q", first.Value)
	}
}

func TestArraySortMixedTypeError(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewString("a"), NewInteger(2)})

	_, err := arr.Send("sort", nil)
	if err == nil {
		t.Fatal("expected error when sorting mixed types, got nil")
	}
}

func TestArraySortDoesNotMutateOriginal(t *testing.T) {
	arr := NewArray([]Object{NewInteger(3), NewInteger(1), NewInteger(2)})

	_, err := arr.Send("sort", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// original should be unchanged
	first, ok := arr.Elements[0].(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", arr.Elements[0])
	}
	if first.Value != 3 {
		t.Errorf("original array was mutated: arr[0] = %d, want 3", first.Value)
	}
}

func TestArraySortTooManyArgs(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})

	_, err := arr.Send("sort", []Object{NewInteger(1), NewInteger(2)})
	if err == nil {
		t.Fatal("expected error for sort with 2 args")
	}
}

func TestArraySortCustomComparator(t *testing.T) {
	// Sort descending using a block comparator
	arr := NewArray([]Object{NewInteger(1), NewInteger(3), NewInteger(2)})

	// Comparator block: (a, b) => b < a  (descending order)
	blk := NewBlock(
		[]string{"a", "b"},
		func(args []Object, closureEnv *Env) (Object, error) {
			a := args[0].(*NtInteger)
			b := args[1].(*NtInteger)
			return NewBool(b.Value < a.Value), nil
		},
		NewEnv(nil),
	)

	result, err := arr.Send("sort", []Object{blk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sorted, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}

	want := []int64{3, 2, 1}
	for i, w := range want {
		v, ok := sorted.Elements[i].(*NtInteger)
		if !ok {
			t.Fatalf("sorted[%d]: expected *NtInteger, got %T", i, sorted.Elements[i])
		}
		if v.Value != w {
			t.Errorf("sorted[%d]: expected %d, got %d", i, w, v.Value)
		}
	}
}

// ---------------------------------------------------------------------------
// NtDict new methods: each, iterator
// ---------------------------------------------------------------------------

func TestDictEach(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})
	var count int
	fn := NewBuiltinFunc("test", func(args []Object) (Object, error) {
		count++
		return NtNilValue, nil
	})
	_, err := d.Send("each", []Object{fn})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 calls, got %d", count)
	}
}

func TestDictEachReceivesKeyAndValue(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("x"), Value: NewInteger(42)},
	})
	var gotKey, gotVal Object
	fn := NewBuiltinFunc("test", func(args []Object) (Object, error) {
		gotKey = args[0]
		gotVal = args[1]
		return NtNilValue, nil
	})
	_, err := d.Send("each", []Object{fn})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotKey.(*NtString).Value != "x" {
		t.Errorf("expected key \"x\", got %v", gotKey)
	}
	if gotVal.(*NtInteger).Value != 42 {
		t.Errorf("expected value 42, got %v", gotVal)
	}
}

func TestDictEachWrongArity(t *testing.T) {
	d := NewDict(nil)
	_, err := d.Send("each", nil)
	if err == nil {
		t.Fatal("expected error for each with 0 args")
	}
}

func TestDictEachErrorPropagation(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})
	fn := NewBuiltinFunc("failing", func(args []Object) (Object, error) {
		return nil, fmt.Errorf("block error")
	})
	_, err := d.Send("each", []Object{fn})
	if err == nil {
		t.Fatal("expected error propagation from callback")
	}
}

func TestDictIterator(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("x"), Value: NewInteger(1)},
	})
	iter, err := d.Send("iterator", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	item, err := iter.Send("next", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	pair, ok := item.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray pair, got %T", item)
	}
	if pair.Elements[0].(*NtString).Value != "x" {
		t.Errorf("expected key \"x\", got %v", pair.Elements[0])
	}
	if pair.Elements[1].(*NtInteger).Value != 1 {
		t.Errorf("expected value 1, got %v", pair.Elements[1])
	}
}

func TestDictIteratorExhausted(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})
	iter, _ := d.Send("iterator", nil)
	iter.Send("next", nil) // consume the one entry
	item, err := iter.Send("next", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item != NtNilValue {
		t.Errorf("expected NtNilValue after exhaustion, got %T", item)
	}
}

func TestDictIteratorEmpty(t *testing.T) {
	d := NewDict(nil)
	iter, _ := d.Send("iterator", nil)
	item, err := iter.Send("next", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item != NtNilValue {
		t.Errorf("expected NtNilValue from empty dict iterator, got %T", item)
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtArray.at boundary conditions
// Mutations change `idx.Value < 0` to `idx.Value <= 0` (blocking index 0),
// or `idx.Value >= len` to `idx.Value > len` (allowing out-of-bounds).
// ---------------------------------------------------------------------------

func TestArrayAtIndex0IsValid(t *testing.T) {
	// A mutation changing `< 0` to `<= 0` would reject index 0.
	arr := NewArray([]Object{NewInteger(99)})
	result, err := arr.Send("at", []Object{NewInteger(0)})
	if err != nil {
		t.Fatalf("index 0 should be valid, got error: %v", err)
	}
	if result.(*NtInteger).Value != 99 {
		t.Errorf("expected 99, got %d", result.(*NtInteger).Value)
	}
}

func TestArrayAtLastIndexIsValid(t *testing.T) {
	// A mutation changing `>= len` to `> len` would allow len as a valid index.
	arr := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	// last valid index is 2
	result, err := arr.Send("at", []Object{NewInteger(2)})
	if err != nil {
		t.Fatalf("last index should be valid, got error: %v", err)
	}
	if result.(*NtInteger).Value != 3 {
		t.Errorf("expected 3, got %d", result.(*NtInteger).Value)
	}
	// index == length is out of bounds
	_, err = arr.Send("at", []Object{NewInteger(3)})
	if err == nil {
		t.Fatal("index equal to length should be out of bounds")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtArray.atPut validation and return value
// Mutations change return value from args[1] to args[0] or args[2],
// or change arity check from 2 to 1 or 3.
// ---------------------------------------------------------------------------

func TestArrayAtPutReturnsValue(t *testing.T) {
	arr := NewArray([]Object{NewInteger(0), NewInteger(0)})
	val := NewInteger(42)
	result, err := arr.Send("atPut", []Object{NewInteger(1), val})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// must return the value that was stored (args[1]), not the index (args[0])
	n, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if n.Value != 42 {
		t.Errorf("atPut should return stored value 42, got %d", n.Value)
	}
}

func TestArrayAtPutWrongArity(t *testing.T) {
	arr := NewArray([]Object{NewInteger(0)})
	_, err := arr.Send("atPut", nil)
	if err == nil {
		t.Fatal("expected error for atPut with 0 args")
	}
	_, err = arr.Send("atPut", []Object{NewInteger(0)})
	if err == nil {
		t.Fatal("expected error for atPut with 1 arg")
	}
	_, err = arr.Send("atPut", []Object{NewInteger(0), NewInteger(1), NewInteger(2)})
	if err == nil {
		t.Fatal("expected error for atPut with 3 args")
	}
}

func TestArrayAtPutIndexWrongType(t *testing.T) {
	arr := NewArray([]Object{NewInteger(0)})
	_, err := arr.Send("atPut", []Object{NewString("0"), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for atPut with string index")
	}
}

func TestArrayAtPutBoundsCheck(t *testing.T) {
	arr := NewArray([]Object{NewInteger(0), NewInteger(0)})
	_, err := arr.Send("atPut", []Object{NewInteger(-1), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for atPut with negative index")
	}
	_, err = arr.Send("atPut", []Object{NewInteger(2), NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for atPut with index equal to length")
	}
}

func TestArrayAtPutBoundaryIndex0(t *testing.T) {
	// A mutation changing `< 0` to `<= 0` would block index 0.
	arr := NewArray([]Object{NewInteger(0)})
	result, err := arr.Send("atPut", []Object{NewInteger(0), NewInteger(99)})
	if err != nil {
		t.Fatalf("atPut at index 0 should be valid, got error: %v", err)
	}
	if result.(*NtInteger).Value != 99 {
		t.Errorf("expected 99 returned from atPut, got %d", result.(*NtInteger).Value)
	}
	got, _ := arr.Send("at", []Object{NewInteger(0)})
	if got.(*NtInteger).Value != 99 {
		t.Errorf("atPut did not store value: expected 99, got %d", got.(*NtInteger).Value)
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtDict.atPut validation and return value
// Mutations change args[1] (the value) to args[0] (the key) or args[2] (nonexistent).
// Also test that the new entry appended on miss uses the right key and value.
// ---------------------------------------------------------------------------

func TestDictAtPutReturnsValue(t *testing.T) {
	d := NewDict([]NtDictEntry{{Key: NewString("a"), Value: NewInteger(0)}})
	result, err := d.Send("atPut", []Object{NewString("a"), NewInteger(99)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if n.Value != 99 {
		t.Errorf("atPut should return the stored value 99, got %d", n.Value)
	}
}

func TestDictAtPutNewKeyReturnsValue(t *testing.T) {
	// When atPut creates a new entry, it should still return the value (args[1])
	d := NewDict(nil)
	result, err := d.Send("atPut", []Object{NewString("x"), NewInteger(7)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger from new-key atPut, got %T", result)
	}
	if n.Value != 7 {
		t.Errorf("new-key atPut should return 7, got %d", n.Value)
	}
}

func TestDictAtPutNewKeyStoresCorrectValue(t *testing.T) {
	// After atPut on a new key, the dict should store key=args[0], value=args[1].
	// A mutation that swaps key and value (key: args[1], value: args[0]) would break this.
	d := NewDict(nil)
	_, err := d.Send("atPut", []Object{NewString("mykey"), NewInteger(42)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	val, err := d.Send("at", []Object{NewString("mykey")})
	if err != nil {
		t.Fatalf("unexpected error fetching after atPut: %v", err)
	}
	n, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T (%v)", val, val)
	}
	if n.Value != 42 {
		t.Errorf("expected stored value 42, got %d", n.Value)
	}
}

func TestDictAtPutUpdateStoresCorrectValue(t *testing.T) {
	// Verify that updating an existing key stores args[1] (value), not args[0] (key).
	d := NewDict([]NtDictEntry{{Key: NewString("k"), Value: NewInteger(1)}})
	_, err := d.Send("atPut", []Object{NewString("k"), NewInteger(99)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	val, err := d.Send("at", []Object{NewString("k")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if n.Value != 99 {
		t.Errorf("expected updated value 99, got %d", n.Value)
	}
}

func TestDictAtPutWrongArity(t *testing.T) {
	d := NewDict(nil)
	_, err := d.Send("atPut", nil)
	if err == nil {
		t.Fatal("expected error for atPut with 0 args")
	}
	_, err = d.Send("atPut", []Object{NewString("k")})
	if err == nil {
		t.Fatal("expected error for atPut with 1 arg")
	}
	_, err = d.Send("atPut", []Object{NewString("k"), NewInteger(1), NewInteger(2)})
	if err == nil {
		t.Fatal("expected error for atPut with 3 args")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtRange.length boundary (length < 0 vs length <= 0)
// A mutation changing `< 0` to `<= 0` would return 0 for a range of length 1
// (e.g., NewRange(5, 6) has length 1, but mutation returns 0).
// A mutation changing `< 0` to `< 1` would return 0 for length 1 as well.
// ---------------------------------------------------------------------------

func TestRangeLengthOne(t *testing.T) {
	// Start+1 == End gives length 1. Must NOT be clamped to 0.
	r := NewRange(5, 6)
	result, err := r.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n := result.(*NtInteger).Value
	if n != 1 {
		t.Errorf("range 5..6 length: expected 1, got %d", n)
	}
}

func TestRangeLengthPositive(t *testing.T) {
	// Normal case: length = end - start
	r := NewRange(3, 8)
	result, err := r.Send("length", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n := result.(*NtInteger).Value
	if n != 5 {
		t.Errorf("range 3..8 length: expected 5, got %d", n)
	}
}

func TestRangeEachStopsBeforeEnd(t *testing.T) {
	// A mutation changing `i < r.End` to `i <= r.End` would iterate one extra time.
	r := NewRange(1, 4)
	var count int
	blk := NewBlock(
		[]string{"i"},
		func(args []Object, env *Env) (Object, error) {
			count++
			return NtNilValue, nil
		},
		NewEnv(nil),
	)
	_, err := r.Send("each", []Object{blk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("range 1..4 each: expected 3 iterations, got %d", count)
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtArray.sort error propagation
// Mutations suppress sortErr assignment or the final error check.
// ---------------------------------------------------------------------------

func TestArraySortComparatorErrorPropagates(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	errBlk := NewBlock(
		[]string{"a", "b"},
		func(args []Object, env *Env) (Object, error) {
			return nil, fmt.Errorf("comparator failure")
		},
		NewEnv(nil),
	)
	_, err := arr.Send("sort", []Object{errBlk})
	if err == nil {
		t.Fatal("expected error when custom comparator returns an error")
	}
}

func TestArraySortComparatorNonBoolError(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	nonBoolBlk := NewBlock(
		[]string{"a", "b"},
		func(args []Object, env *Env) (Object, error) {
			return NewString("not a bool"), nil
		},
		NewEnv(nil),
	)
	_, err := arr.Send("sort", []Object{nonBoolBlk})
	if err == nil {
		t.Fatal("expected error when comparator returns non-bool")
	}
}

// The natural sort (no block) also propagates errors when < fails.
// This is already tested by TestArraySortMixedTypeError, but add a more
// specific check that the error mentions the failure (not just any error).
func TestArrayNaturalSortNonBoolCompare(t *testing.T) {
	// NtBool does not implement "<", so sorting bools naturally should fail.
	arr := NewArray([]Object{NtTrue, NtFalse})
	_, err := arr.Send("sort", nil)
	if err == nil {
		t.Fatal("expected error when natural sort comparator returns non-bool or errors")
	}
}

// ---------------------------------------------------------------------------
// Mutation survivors: NtDict.at and NtArray.at empty-collection checks
// Mutations change `len(...) == 0` branch to never trigger (using len == -1).
// ---------------------------------------------------------------------------

func TestArrayStringNonEmpty(t *testing.T) {
	// Verifies the non-empty branch of String() runs correctly.
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})
	got := arr.String()
	if got != "[1, 2]" {
		t.Errorf("expected \"[1, 2]\", got %q", got)
	}
}

func TestDictStringNonEmpty(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
		{Key: NewString("b"), Value: NewInteger(2)},
	})
	got := d.String()
	if got != "#{a: 1, b: 2}" {
		t.Errorf("expected \"#{a: 1, b: 2}\", got %q", got)
	}
}

func TestNtArrayValidationErrorMessages(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})

	_, err := arr.Send("at", []Object{NewString("0")})
	if err == nil {
		t.Fatal("expected error for at with string index")
	}
	if err.Error() != `NtArray "at" expects *NtInteger index, got *runtime.NtString` {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNtDictValidationErrorMessages(t *testing.T) {
	d := NewDict(nil)

	_, err := d.Send("merge", []Object{NewString("nope")})
	if err == nil {
		t.Fatal("expected error for merge with non-dict arg")
	}
	if err.Error() != `NtDict "merge" expects *NtDict argument, got *runtime.NtString` {
		t.Fatalf("unexpected error: %v", err)
	}
}
