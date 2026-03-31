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
// NtArray new methods: take, drop, unique, chunk, join
// ---------------------------------------------------------------------------

func TestArrayTake(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	result, err := a.Send("take", []Object{NewInteger(2)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	arr := result.(*NtArray)
	if len(arr.Elements) != 2 {
		t.Errorf("expected length 2, got %d", len(arr.Elements))
	}
	if arr.Elements[1].(*NtInteger).Value != 2 {
		t.Errorf("expected second element 2, got %v", arr.Elements[1])
	}
}

func TestArrayTakeMoreThanLength(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result, err := a.Send("take", []Object{NewInteger(10)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 2 {
		t.Errorf("expected 2, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayTakeZero(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result, err := a.Send("take", []Object{NewInteger(0)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 0 {
		t.Errorf("expected 0, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayTakeWrongArity(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("take", nil)
	if err == nil {
		t.Fatal("expected error for take with 0 args")
	}
}

func TestArrayTakeWrongType(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("take", []Object{NewString("two")})
	if err == nil {
		t.Fatal("expected error for take with non-integer arg")
	}
}

func TestArrayDrop(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	result, err := a.Send("drop", []Object{NewInteger(1)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	arr := result.(*NtArray)
	if len(arr.Elements) != 2 {
		t.Errorf("expected 2, got %d", len(arr.Elements))
	}
	if arr.Elements[0].(*NtInteger).Value != 2 {
		t.Errorf("expected first element 2, got %v", arr.Elements[0])
	}
}

func TestArrayDropMoreThanLength(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result, err := a.Send("drop", []Object{NewInteger(10)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 0 {
		t.Errorf("expected 0, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayDropZero(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result, err := a.Send("drop", []Object{NewInteger(0)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 2 {
		t.Errorf("expected 2, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayDropWrongArity(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("drop", nil)
	if err == nil {
		t.Fatal("expected error for drop with 0 args")
	}
}

func TestArrayDropWrongType(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("drop", []Object{NewString("one")})
	if err == nil {
		t.Fatal("expected error for drop with non-integer arg")
	}
}

func TestArrayUnique(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(1), NewInteger(3)})
	result, err := a.Send("unique", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 3 {
		t.Errorf("expected 3 unique elements, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayUniquePreservesOrder(t *testing.T) {
	a := NewArray([]Object{NewInteger(3), NewInteger(1), NewInteger(3), NewInteger(2)})
	result, err := a.Send("unique", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	arr := result.(*NtArray)
	if len(arr.Elements) != 3 {
		t.Fatalf("expected 3, got %d", len(arr.Elements))
	}
	if arr.Elements[0].(*NtInteger).Value != 3 {
		t.Errorf("expected first=3, got %v", arr.Elements[0])
	}
	if arr.Elements[1].(*NtInteger).Value != 1 {
		t.Errorf("expected second=1, got %v", arr.Elements[1])
	}
	if arr.Elements[2].(*NtInteger).Value != 2 {
		t.Errorf("expected third=2, got %v", arr.Elements[2])
	}
}

func TestArrayUniqueEmpty(t *testing.T) {
	a := NewArray([]Object{})
	result, err := a.Send("unique", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayChunk(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3), NewInteger(4), NewInteger(5)})
	result, err := a.Send("chunk", []Object{NewInteger(2)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	chunks := result.(*NtArray)
	if len(chunks.Elements) != 3 {
		t.Errorf("expected 3 chunks, got %d", len(chunks.Elements))
	}
	// Last chunk should have 1 element
	last := chunks.Elements[2].(*NtArray)
	if len(last.Elements) != 1 {
		t.Errorf("expected last chunk to have 1 element, got %d", len(last.Elements))
	}
}

func TestArrayChunkEvenSplit(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3), NewInteger(4)})
	result, err := a.Send("chunk", []Object{NewInteger(2)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	chunks := result.(*NtArray)
	if len(chunks.Elements) != 2 {
		t.Errorf("expected 2 chunks, got %d", len(chunks.Elements))
	}
}

func TestArrayChunkEmpty(t *testing.T) {
	a := NewArray([]Object{})
	result, err := a.Send("chunk", []Object{NewInteger(3)})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.(*NtArray).Elements) != 0 {
		t.Errorf("expected 0 chunks, got %d", len(result.(*NtArray).Elements))
	}
}

func TestArrayChunkZeroSizeError(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("chunk", []Object{NewInteger(0)})
	if err == nil {
		t.Fatal("expected error for chunk size 0")
	}
}

func TestArrayChunkNegativeSizeError(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("chunk", []Object{NewInteger(-1)})
	if err == nil {
		t.Fatal("expected error for chunk size -1")
	}
}

func TestArrayChunkWrongArity(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("chunk", nil)
	if err == nil {
		t.Fatal("expected error for chunk with 0 args")
	}
}

func TestArrayChunkWrongType(t *testing.T) {
	a := NewArray([]Object{NewInteger(1)})
	_, err := a.Send("chunk", []Object{NewString("two")})
	if err == nil {
		t.Fatal("expected error for chunk with non-integer arg")
	}
}

func TestArrayJoin(t *testing.T) {
	a := NewArray([]Object{NewString("a"), NewString("b"), NewString("c")})
	result, err := a.Send("join", []Object{NewString(", ")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if s.Value != "a, b, c" {
		t.Errorf("expected \"a, b, c\", got %q", s.Value)
	}
}

func TestArrayJoinEmpty(t *testing.T) {
	a := NewArray([]Object{})
	result, err := a.Send("join", []Object{NewString(", ")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtString).Value != "" {
		t.Errorf("expected empty string, got %q", result.(*NtString).Value)
	}
}

func TestArrayJoinIntegers(t *testing.T) {
	a := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	result, err := a.Send("join", []Object{NewString("-")})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.(*NtString).Value != "1-2-3" {
		t.Errorf("expected \"1-2-3\", got %q", result.(*NtString).Value)
	}
}

func TestArrayJoinWrongArity(t *testing.T) {
	a := NewArray([]Object{NewString("a")})
	_, err := a.Send("join", nil)
	if err == nil {
		t.Fatal("expected error for join with 0 args")
	}
}

func TestArrayJoinWrongType(t *testing.T) {
	a := NewArray([]Object{NewString("a")})
	_, err := a.Send("join", []Object{NewInteger(1)})
	if err == nil {
		t.Fatal("expected error for join with non-string separator")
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
