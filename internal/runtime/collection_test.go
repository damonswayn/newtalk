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

func TestRangeClassReturnsNil(t *testing.T) {
	r := NewRange(1, 4)
	if r.Class() != nil {
		t.Error("expected range Class() to return nil")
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

// ---------------------------------------------------------------------------
// NtArray: map, filter, reduce, first, last, isEmpty
// ---------------------------------------------------------------------------

func TestArrayMap(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	doubleBlk := NewBlock([]string{"x"}, func(args []Object, env *Env) (Object, error) {
		n := args[0].(*NtInteger)
		return NewInteger(n.Value * 2), nil
	}, NewEnv(nil))

	result, err := arr.Send("map", []Object{doubleBlk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mapped, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(mapped.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(mapped.Elements))
	}

	want := []int64{2, 4, 6}
	for i, w := range want {
		v := mapped.Elements[i].(*NtInteger).Value
		if v != w {
			t.Errorf("mapped[%d]: got %d, want %d", i, v, w)
		}
	}
}

func TestArrayFilter(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3), NewInteger(4)})
	isEvenBlk := NewBlock([]string{"x"}, func(args []Object, env *Env) (Object, error) {
		n := args[0].(*NtInteger)
		return NewBool(n.Value%2 == 0), nil
	}, NewEnv(nil))

	result, err := arr.Send("filter", []Object{isEvenBlk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	filtered, ok := result.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", result)
	}
	if len(filtered.Elements) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(filtered.Elements))
	}

	want := []int64{2, 4}
	for i, w := range want {
		v := filtered.Elements[i].(*NtInteger).Value
		if v != w {
			t.Errorf("filtered[%d]: got %d, want %d", i, v, w)
		}
	}
}

func TestArrayReduce(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewInteger(2), NewInteger(3)})
	sumBlk := NewBlock([]string{"acc", "x"}, func(args []Object, env *Env) (Object, error) {
		acc := args[0].(*NtInteger)
		x := args[1].(*NtInteger)
		return NewInteger(acc.Value + x.Value), nil
	}, NewEnv(nil))

	result, err := arr.Send("reduce", []Object{NewInteger(0), sumBlk})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 6 {
		t.Errorf("got %d, want 6", intResult.Value)
	}
}

func TestArrayFirst(t *testing.T) {
	arr := NewArray([]Object{NewInteger(10), NewInteger(20)})

	result, err := arr.Send("first", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 10 {
		t.Errorf("got %d, want 10", intResult.Value)
	}
}

func TestArrayFirstEmpty(t *testing.T) {
	arr := NewArray([]Object{})

	result, err := arr.Send("first", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %T (%v)", result, result)
	}
}

func TestArrayLast(t *testing.T) {
	arr := NewArray([]Object{NewInteger(10), NewInteger(20)})

	result, err := arr.Send("last", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", result)
	}
	if intResult.Value != 20 {
		t.Errorf("got %d, want 20", intResult.Value)
	}
}

func TestArrayLastEmpty(t *testing.T) {
	arr := NewArray([]Object{})

	result, err := arr.Send("last", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %T (%v)", result, result)
	}
}

func TestArrayIsEmpty(t *testing.T) {
	empty := NewArray([]Object{})
	result, err := empty.Send("isEmpty", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if !boolResult.Value {
		t.Error("expected true for empty array")
	}

	nonEmpty := NewArray([]Object{NewInteger(1)})
	result, err = nonEmpty.Send("isEmpty", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolResult, ok = result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolResult.Value {
		t.Error("expected false for non-empty array")
	}
}

func TestArrayMapWrongArity(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})
	_, err := arr.Send("map", nil)
	if err == nil {
		t.Fatal("expected error for map with 0 args")
	}
}

func TestArrayFilterNonBoolReturn(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1)})
	badBlk := NewBlock([]string{"x"}, func(args []Object, env *Env) (Object, error) {
		return NewInteger(42), nil // returns int, not bool
	}, NewEnv(nil))

	_, err := arr.Send("filter", []Object{badBlk})
	if err == nil {
		t.Fatal("expected error when filter block returns non-bool")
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
