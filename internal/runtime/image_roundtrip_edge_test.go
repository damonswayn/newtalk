package runtime

import "testing"

// TestRoundTripCircularArrayRestoresIdentity verifies that after
// serializing and then deserializing a self-referential array, the
// restored element at the self-reference slot is the *same* array
// object, not a detached copy.
func TestRoundTripCircularArrayRestoresIdentity(t *testing.T) {
	env := NewEnv(nil)
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})
	arr.Elements = append(arr.Elements, arr) // arr[2] == arr
	env.Define("cyclic", arr, true)

	data, err := SerializeGlobals(env, map[string]bool{})
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	env2 := NewEnv(nil)
	if err := DeserializeGlobals(data, env2, nil, nil); err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	restored, err := env2.Get("cyclic")
	if err != nil {
		t.Fatalf("get cyclic: %v", err)
	}
	arr2 := restored.(*NtArray)

	if len(arr2.Elements) != 3 {
		t.Fatalf("elements = %d, want 3", len(arr2.Elements))
	}
	if arr2.Elements[2] != arr2 {
		t.Errorf("restored cycle: arr2[2] should be arr2 itself, got %p vs %p", arr2.Elements[2], arr2)
	}
}

// TestRoundTripMutuallyReferentialArrays covers the two-array cycle via
// save/load: a[1] == b, b[1] == a must survive as the same pointer
// identities after deserialization.
func TestRoundTripMutuallyReferentialArrays(t *testing.T) {
	env := NewEnv(nil)
	a := NewArray([]Object{NewInteger(1)})
	b := NewArray([]Object{NewInteger(2)})
	a.Elements = append(a.Elements, b)
	b.Elements = append(b.Elements, a)
	env.Define("a", a, true)
	env.Define("b", b, true)

	data, err := SerializeGlobals(env, map[string]bool{})
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	env2 := NewEnv(nil)
	if err := DeserializeGlobals(data, env2, nil, nil); err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	ra, _ := env2.Get("a")
	rb, _ := env2.Get("b")
	arrA := ra.(*NtArray)
	arrB := rb.(*NtArray)

	if arrA.Elements[1] != arrB {
		t.Errorf("a[1] should point to restored b")
	}
	if arrB.Elements[1] != arrA {
		t.Errorf("b[1] should point to restored a")
	}
}

// TestRoundTripDictSelfReference covers the same cycle pattern for
// NtDict — saving a dict that holds itself as a value, and confirming
// the restored dict is the self-reference target.
func TestRoundTripDictSelfReference(t *testing.T) {
	env := NewEnv(nil)
	d := NewDict([]NtDictEntry{
		{Key: NewString("count"), Value: NewInteger(1)},
	})
	d.Entries = append(d.Entries, NtDictEntry{Key: NewString("self"), Value: d})
	env.Define("d", d, true)

	data, err := SerializeGlobals(env, map[string]bool{})
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	env2 := NewEnv(nil)
	if err := DeserializeGlobals(data, env2, nil, nil); err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	restored, err := env2.Get("d")
	if err != nil {
		t.Fatalf("get d: %v", err)
	}
	d2 := restored.(*NtDict)
	if len(d2.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(d2.Entries))
	}
	if d2.Entries[1].Value != d2 {
		t.Errorf("restored cycle broken: self-entry should be d2 itself")
	}
}

// TestRoundTripSharedNestedReference confirms that a value referenced
// from two globals ends up being the *same* object after restore, not
// two separate copies.
func TestRoundTripSharedNestedReference(t *testing.T) {
	env := NewEnv(nil)
	shared := NewArray([]Object{NewInteger(99)})
	holder1 := NewArray([]Object{shared, NewString("one")})
	holder2 := NewArray([]Object{NewString("two"), shared})
	env.Define("h1", holder1, true)
	env.Define("h2", holder2, true)

	data, err := SerializeGlobals(env, map[string]bool{})
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}

	env2 := NewEnv(nil)
	if err := DeserializeGlobals(data, env2, nil, nil); err != nil {
		t.Fatalf("deserialize: %v", err)
	}

	r1, _ := env2.Get("h1")
	r2, _ := env2.Get("h2")
	arr1 := r1.(*NtArray)
	arr2 := r2.(*NtArray)

	// The shared[0] element of h1 should be the same object as shared[1] of h2.
	shared1 := arr1.Elements[0].(*NtArray)
	shared2 := arr2.Elements[1].(*NtArray)
	if shared1 != shared2 {
		t.Errorf("shared ref lost: arr1[0] (%p) != arr2[1] (%p)", shared1, shared2)
	}
}
