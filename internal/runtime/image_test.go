package runtime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func requireImageValue[T any](t *testing.T, value imageValue) T {
	t.Helper()

	typed, ok := any(value).(T)
	if !ok {
		var zero T
		t.Fatalf("got %T, want %T", value, zero)
	}

	return typed
}

func TestSerializePrimitives(t *testing.T) {
	ser := NewSerializer()

	tests := []struct {
		name  string
		obj   Object
		check func(t *testing.T, value imageValue)
	}{
		{
			name: "integer",
			obj:  NewInteger(42),
			check: func(t *testing.T, value imageValue) {
				intValue := requireImageValue[imageInteger](t, value)
				if intValue.Type != "integer" {
					t.Fatalf("type = %q, want %q", intValue.Type, "integer")
				}
				if intValue.Value != 42 {
					t.Errorf("value = %d, want 42", intValue.Value)
				}
			},
		},
		{
			name: "float",
			obj:  NewFloat(3.14),
			check: func(t *testing.T, value imageValue) {
				floatValue := requireImageValue[imageFloat](t, value)
				if floatValue.Type != "float" {
					t.Fatalf("type = %q, want %q", floatValue.Type, "float")
				}
				if floatValue.Value != 3.14 {
					t.Errorf("value = %f, want 3.14", floatValue.Value)
				}
			},
		},
		{
			name: "string",
			obj:  NewString("hello"),
			check: func(t *testing.T, value imageValue) {
				stringValue := requireImageValue[imageString](t, value)
				if stringValue.Type != "string" {
					t.Fatalf("type = %q, want %q", stringValue.Type, "string")
				}
				if stringValue.Value != "hello" {
					t.Errorf("value = %q, want %q", stringValue.Value, "hello")
				}
			},
		},
		{
			name: "bool true",
			obj:  NtTrue,
			check: func(t *testing.T, value imageValue) {
				boolValue := requireImageValue[imageBool](t, value)
				if boolValue.Type != "bool" {
					t.Fatalf("type = %q, want %q", boolValue.Type, "bool")
				}
				if !boolValue.Value {
					t.Error("value = false, want true")
				}
			},
		},
		{
			name: "bool false",
			obj:  NtFalse,
			check: func(t *testing.T, value imageValue) {
				boolValue := requireImageValue[imageBool](t, value)
				if boolValue.Type != "bool" {
					t.Fatalf("type = %q, want %q", boolValue.Type, "bool")
				}
				if boolValue.Value {
					t.Error("value = true, want false")
				}
			},
		},
		{
			name:  "nil",
			obj:   NtNilValue,
			check: func(t *testing.T, value imageValue) { requireImageValue[imageNil](t, value) },
		},
		{
			name: "symbol",
			obj:  NewSymbol("ok"),
			check: func(t *testing.T, value imageValue) {
				symbolValue := requireImageValue[imageSymbol](t, value)
				if symbolValue.Type != "symbol" {
					t.Fatalf("type = %q, want %q", symbolValue.Type, "symbol")
				}
				if symbolValue.Name != "ok" {
					t.Errorf("name = %q, want %q", symbolValue.Name, "ok")
				}
			},
		},
		{
			name:  "nil Object interface",
			obj:   nil,
			check: func(t *testing.T, value imageValue) { requireImageValue[imageNil](t, value) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ser.Serialize(tt.obj)
			tt.check(t, result)
		})
	}
}

func TestSerializeRange(t *testing.T) {
	ser := NewSerializer()
	result := ser.Serialize(NewRange(1, 10))
	rangeValue := requireImageValue[imageRange](t, result)
	if rangeValue.Type != "range" {
		t.Errorf("type = %v, want 'range'", rangeValue.Type)
	}
	if rangeValue.Start != 1 {
		t.Errorf("start = %v, want 1", rangeValue.Start)
	}
	if rangeValue.End != 10 {
		t.Errorf("end = %v, want 10", rangeValue.End)
	}
}

func TestSerializeBuiltin(t *testing.T) {
	ser := NewSerializer()
	fn := NewBuiltinFunc("print", func(args []Object) (Object, error) { return NtNilValue, nil })
	result := ser.Serialize(fn)
	builtinValue := requireImageValue[imageBuiltin](t, result)
	if builtinValue.Type != "builtin" {
		t.Errorf("type = %v, want 'builtin'", builtinValue.Type)
	}
	if builtinValue.Name != "print" {
		t.Errorf("name = %v, want 'print'", builtinValue.Name)
	}
}

func TestSerializeArray(t *testing.T) {
	ser := NewSerializer()
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result := ser.Serialize(arr)
	arrayValue := requireImageValue[imageArray](t, result)
	if arrayValue.Type != "array" {
		t.Errorf("type = %v, want 'array'", arrayValue.Type)
	}
	if arrayValue.ID == 0 {
		t.Error("missing non-zero id on array")
	}
	if len(arrayValue.Elements) != 2 {
		t.Fatalf("len(elements) = %d, want 2", len(arrayValue.Elements))
	}
	el0 := requireImageValue[imageInteger](t, arrayValue.Elements[0])
	if el0.Type != "integer" {
		t.Errorf("elements[0].type = %v, want 'integer'", el0.Type)
	}
}

func TestSerializeDict(t *testing.T) {
	ser := NewSerializer()
	d := NewDict([]NtDictEntry{
		{Key: NewSymbol("x"), Value: NewInteger(10)},
		{Key: NewSymbol("y"), Value: NewInteger(20)},
	})
	result := ser.Serialize(d)
	dictValue := requireImageValue[imageDict](t, result)
	if dictValue.Type != "dict" {
		t.Errorf("type = %v, want 'dict'", dictValue.Type)
	}
	if len(dictValue.Entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2", len(dictValue.Entries))
	}
}

func TestSerializeClass(t *testing.T) {
	ser := NewSerializer()
	parent := NewClass("Animal", nil, nil)
	parent.Define("speak", &NtMethod{Name: "speak", Source: "func speak() { }"})

	meta := NewClass("DogMeta", nil, nil)
	meta.Define("breed", &NtMethod{Name: "breed", Source: "class func breed() { }"})

	child := NewClass("Dog", parent, meta)
	child.Traits = []string{"Runnable"}
	child.Define("fetch", &NtMethod{Name: "fetch", Source: "func fetch() { }"})

	result := ser.Serialize(child)
	classValue := requireImageValue[imageClass](t, result)
	if classValue.Type != "class" {
		t.Errorf("type = %v, want 'class'", classValue.Type)
	}
	if classValue.Name != "Dog" {
		t.Errorf("name = %v, want 'Dog'", classValue.Name)
	}
	if classValue.Superclass == nil || *classValue.Superclass != "Animal" {
		t.Errorf("superclass = %v, want 'Animal'", classValue.Superclass)
	}
	if len(classValue.Traits) != 1 || classValue.Traits[0] != "Runnable" {
		t.Errorf("traits = %v, want [Runnable]", classValue.Traits)
	}

	if _, ok := classValue.Methods["fetch"]; !ok {
		t.Error("missing 'fetch' in methods")
	}

	if _, ok := classValue.ClassMethods["breed"]; !ok {
		t.Error("missing 'breed' in classMethods")
	}
}

func TestSerializeClassNoSuper(t *testing.T) {
	ser := NewSerializer()
	c := NewClass("Standalone", nil, nil)
	result := ser.Serialize(c)
	classValue := requireImageValue[imageClass](t, result)
	if classValue.Superclass != nil {
		t.Errorf("superclass = %v, want nil", *classValue.Superclass)
	}
}

func TestSerializeTrait(t *testing.T) {
	ser := NewSerializer()
	trait := &NtTrait{
		Name:            "Printable",
		RequiredMethods: []string{"toString"},
		ProvidedMethods: map[string]*NtMethod{
			"print": {Name: "print", Source: "func print() { println(self.toString()) }"},
		},
	}
	result := ser.Serialize(trait)
	traitValue := requireImageValue[imageTrait](t, result)
	if traitValue.Type != "trait" {
		t.Errorf("type = %v, want 'trait'", traitValue.Type)
	}
	if traitValue.Name != "Printable" {
		t.Errorf("name = %v, want 'Printable'", traitValue.Name)
	}
	if len(traitValue.RequiredMethods) != 1 || traitValue.RequiredMethods[0] != "toString" {
		t.Errorf("requiredMethods = %v, want [toString]", traitValue.RequiredMethods)
	}
}

func TestSerializeModule(t *testing.T) {
	ser := NewSerializer()
	mod := NewModule("Config")
	mod.Define("debug", NtTrue)
	mod.Define("version", NewInteger(1))

	result := ser.Serialize(mod)
	moduleValue := requireImageValue[imageModule](t, result)
	if moduleValue.Type != "module" {
		t.Errorf("type = %v, want 'module'", moduleValue.Type)
	}
	if moduleValue.Name != "Config" {
		t.Errorf("name = %v, want 'Config'", moduleValue.Name)
	}
	if len(moduleValue.Members) != 2 {
		t.Errorf("len(members) = %d, want 2", len(moduleValue.Members))
	}
}

func TestSerializeInstance(t *testing.T) {
	ser := NewSerializer()
	cls := NewClass("Point", nil, nil)
	inst := NewInstance(cls)
	inst.Fields["x"] = NewInteger(10)
	inst.Fields["y"] = NewInteger(20)

	result := ser.Serialize(inst)
	instanceValue := requireImageValue[imageInstance](t, result)
	if instanceValue.Type != "instance" {
		t.Errorf("type = %v, want 'instance'", instanceValue.Type)
	}
	if instanceValue.Class != "Point" {
		t.Errorf("class = %v, want 'Point'", instanceValue.Class)
	}
	if len(instanceValue.Fields) != 2 {
		t.Errorf("len(fields) = %d, want 2", len(instanceValue.Fields))
	}
}

func TestSerializeBlock(t *testing.T) {
	ser := NewSerializer()
	closureEnv := NewEnv(nil)
	closureEnv.Define("captured", NewInteger(99), false)
	blk := &NtBlock{
		Params:  []string{"x"},
		Source:  "{ |x| x + captured }",
		Closure: closureEnv,
	}

	result := ser.Serialize(blk)
	blockValue := requireImageValue[imageBlock](t, result)
	if blockValue.Type != "block" {
		t.Errorf("type = %v, want 'block'", blockValue.Type)
	}
	if blockValue.Source != "{ |x| x + captured }" {
		t.Errorf("source = %v, want '{ |x| x + captured }'", blockValue.Source)
	}
	if _, ok := blockValue.Captures["captured"]; !ok {
		t.Error("missing 'captured' in captures")
	}
}

func TestSerializeBlockWithMultipleCaptures(t *testing.T) {
	ser := NewSerializer()
	closureEnv := NewEnv(nil)
	closureEnv.Define("b", NewInteger(2), false)
	closureEnv.Define("a", NewInteger(1), false)
	blk := &NtBlock{
		Source:  "{ a + b }",
		Closure: closureEnv,
	}

	result := ser.Serialize(blk)
	blockValue := requireImageValue[imageBlock](t, result)
	if len(blockValue.Captures) != 2 {
		t.Fatalf("len(captures) = %d, want 2", len(blockValue.Captures))
	}
	if _, ok := blockValue.Captures["a"]; !ok {
		t.Fatal("missing capture a")
	}
	if _, ok := blockValue.Captures["b"]; !ok {
		t.Fatal("missing capture b")
	}
}

func TestSerializeCircularReference(t *testing.T) {
	ser := NewSerializer()

	cls := NewClass("Node", nil, nil)
	inst := NewInstance(cls)
	// Self-reference: the instance points to itself.
	inst.Fields["self"] = inst

	result := ser.Serialize(inst)
	instanceValue := requireImageValue[imageInstance](t, result)
	selfRef := requireImageValue[imageRef](t, instanceValue.Fields["self"])

	if selfRef.Ref != instanceValue.ID {
		t.Errorf("ref = %v, want %v (same as instance id)", selfRef.Ref, instanceValue.ID)
	}
}

func TestSerializeCircularArray(t *testing.T) {
	ser := NewSerializer()

	arr := NewArray([]Object{NewInteger(1)})
	// Array contains itself.
	arr.Elements = append(arr.Elements, arr)

	result := ser.Serialize(arr)
	arrayValue := requireImageValue[imageArray](t, result)
	if len(arrayValue.Elements) != 2 {
		t.Fatalf("len(elements) = %d, want 2", len(arrayValue.Elements))
	}

	selfRef := requireImageValue[imageRef](t, arrayValue.Elements[1])
	if selfRef.Ref != arrayValue.ID {
		t.Errorf("ref = %d, want %d", selfRef.Ref, arrayValue.ID)
	}
}

func TestSerializeFutureResolved(t *testing.T) {
	ser := NewSerializer()
	f := NewFuture()
	f.Resolve(NewInteger(42), nil)
	// Force the future to read the result so IsResolved returns true.
	f.Await()

	result := ser.Serialize(f)
	futureValue := requireImageValue[imageFuture](t, result)
	if futureValue.Type != "future" {
		t.Errorf("type = %v, want 'future'", futureValue.Type)
	}
	if futureValue.Resolved != true {
		t.Errorf("resolved = %v, want true", futureValue.Resolved)
	}
	intValue := requireImageValue[imageInteger](t, futureValue.Value)
	if intValue.Type != "integer" {
		t.Errorf("value.type = %v, want 'integer'", intValue.Type)
	}
	if futureValue.Error != nil {
		t.Errorf("error = %v, want nil", *futureValue.Error)
	}
}

func TestSerializeFuturePending(t *testing.T) {
	ser := NewSerializer()
	f := NewFuture()

	result := ser.Serialize(f)
	futureValue := requireImageValue[imageFuture](t, result)
	if futureValue.Type != "future" {
		t.Errorf("type = %v, want 'future'", futureValue.Type)
	}
	if futureValue.Resolved != false {
		t.Errorf("resolved = %v, want false", futureValue.Resolved)
	}
	if futureValue.Value != nil {
		t.Errorf("value = %v, want nil", futureValue.Value)
	}
	if futureValue.Error != nil {
		t.Errorf("error = %v, want nil", *futureValue.Error)
	}
}

func TestSerializeActorRef(t *testing.T) {
	ser := NewSerializer()
	actorEnv := NewEnv(nil)
	actorEnv.Define("count", NewInteger(5), true)

	ref := NewActorRef("Counter", nil)
	ref.Env = actorEnv
	defer ref.Stop()

	result := ser.Serialize(ref)
	actorValue := requireImageValue[imageActor](t, result)
	if actorValue.Type != "actorInstance" {
		t.Errorf("type = %v, want 'actorInstance'", actorValue.Type)
	}
	if actorValue.Name != "Counter" {
		t.Errorf("name = %v, want 'Counter'", actorValue.Name)
	}
	if _, ok := actorValue.State["count"]; !ok {
		t.Error("missing 'count' in actor state")
	}
}

func TestSerializeActorRefWithMultipleBindings(t *testing.T) {
	ser := NewSerializer()
	actorEnv := NewEnv(nil)
	actorEnv.Define("b", NewInteger(2), true)
	actorEnv.Define("a", NewInteger(1), true)

	ref := NewActorRef("Counter", nil)
	ref.Env = actorEnv
	defer ref.Stop()

	result := ser.Serialize(ref)
	actorValue := requireImageValue[imageActor](t, result)
	if len(actorValue.State) != 2 {
		t.Fatalf("len(state) = %d, want 2", len(actorValue.State))
	}
	if _, ok := actorValue.State["a"]; !ok {
		t.Fatal("missing state a")
	}
	if _, ok := actorValue.State["b"]; !ok {
		t.Fatal("missing state b")
	}
}

func TestSerializeGlobalsJSON(t *testing.T) {
	env := NewEnv(nil)
	env.Define("x", NewInteger(42), false)
	env.Define("name", NewString("test"), true)
	env.Define("print", NewBuiltinFunc("print", nil), false)

	builtins := map[string]bool{"print": true}

	data, err := SerializeGlobals(env, builtins)
	if err != nil {
		t.Fatalf("SerializeGlobals failed: %v", err)
	}

	var doc rawImageDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if doc.Version != 1 {
		t.Errorf("version = %v, want 1", doc.Version)
	}

	// "print" should be excluded because it's a builtin.
	if len(doc.Globals) != 2 {
		t.Fatalf("len(globals) = %d, want 2", len(doc.Globals))
	}

	// Globals are sorted by name, so "name" comes before "x".
	g0 := doc.Globals[0]
	if g0.Name != "name" {
		t.Errorf("globals[0].name = %v, want 'name'", g0.Name)
	}
	if g0.Mutable != true {
		t.Errorf("globals[0].mutable = %v, want true", g0.Mutable)
	}

	g1 := doc.Globals[1]
	if g1.Name != "x" {
		t.Errorf("globals[1].name = %v, want 'x'", g1.Name)
	}
	if g1.Mutable != false {
		t.Errorf("globals[1].mutable = %v, want false", g1.Mutable)
	}
}

func TestSerializeGlobalsEmptyEnv(t *testing.T) {
	env := NewEnv(nil)
	data, err := SerializeGlobals(env, nil)
	if err != nil {
		t.Fatalf("SerializeGlobals failed: %v", err)
	}

	var doc rawImageDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if len(doc.Globals) != 0 {
		t.Errorf("len(globals) = %d, want 0", len(doc.Globals))
	}
}

func TestSerializeUnknownType(t *testing.T) {
	ser := NewSerializer()

	// NtArrayIterator is not explicitly handled, so it falls to the unknown case.
	iter := NewArrayIterator([]Object{NewInteger(1)})
	result := ser.Serialize(iter)
	unknownValue := requireImageValue[imageUnknown](t, result)
	if unknownValue.Type != "unknown" {
		t.Errorf("type = %v, want 'unknown'", unknownValue.Type)
	}
	if unknownValue.String == "" {
		t.Error("missing string for unknown type")
	}
}

func TestSerializeIDsAreUnique(t *testing.T) {
	ser := NewSerializer()

	arr1 := NewArray([]Object{})
	arr2 := NewArray([]Object{})

	r1 := ser.Serialize(arr1)
	r2 := ser.Serialize(arr2)

	m1 := requireImageValue[imageArray](t, r1)
	m2 := requireImageValue[imageArray](t, r2)

	if m1.ID == m2.ID {
		t.Errorf("two different arrays got the same id: %v", m1.ID)
	}
}

// ---------------------------------------------------------------------------
// Deserialization tests
// ---------------------------------------------------------------------------

func TestDeserializePrimitives(t *testing.T) {
	objects := []Object{
		NewInteger(42), NewFloat(3.14), NewString("hello"),
		NtTrue, NtFalse, NtNilValue, NewSymbol("ok"),
	}
	for _, obj := range objects {
		s := NewSerializer()
		data := s.Serialize(obj)
		d := NewDeserializer(nil, nil, NewEnv(nil))
		result, err := d.DeserializeObject(data)
		if err != nil {
			t.Fatalf("round-trip failed for %v: %v", obj, err)
		}
		if result.String() != obj.String() {
			t.Errorf("mismatch: got %v, want %v", result, obj)
		}
	}
}

func TestDeserializeArray(t *testing.T) {
	s := NewSerializer()
	arr := NewArray([]Object{NewInteger(1), NewString("two")})
	data := s.Serialize(arr)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtArray)
	if len(restored.Elements) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(restored.Elements))
	}
	if restored.Elements[0].(*NtInteger).Value != 1 {
		t.Errorf("first element: got %v", restored.Elements[0])
	}
	if restored.Elements[1].(*NtString).Value != "two" {
		t.Errorf("second element: got %v", restored.Elements[1])
	}
}

func TestDeserializeDict(t *testing.T) {
	s := NewSerializer()
	dict := NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})
	data := s.Serialize(dict)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtDict)
	if len(restored.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(restored.Entries))
	}
	if restored.Entries[0].Key.(*NtString).Value != "a" {
		t.Errorf("key: got %v", restored.Entries[0].Key)
	}
	if restored.Entries[0].Value.(*NtInteger).Value != 1 {
		t.Errorf("value: got %v", restored.Entries[0].Value)
	}
}

func TestDeserializeRange(t *testing.T) {
	s := NewSerializer()
	data := s.Serialize(NewRange(1, 10))
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	r := result.(*NtRange)
	if r.Start != 1 {
		t.Errorf("start = %d, want 1", r.Start)
	}
	if r.End != 10 {
		t.Errorf("end = %d, want 10", r.End)
	}
}

func TestDeserializeModule(t *testing.T) {
	s := NewSerializer()
	mod := NewModule("Config")
	mod.Define("debug", NtTrue)
	mod.Define("version", NewInteger(1))

	data := s.Serialize(mod)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtModule)
	if restored.Name != "Config" {
		t.Errorf("name = %q, want %q", restored.Name, "Config")
	}
	if len(restored.Members) != 2 {
		t.Errorf("len(members) = %d, want 2", len(restored.Members))
	}
	debug, ok := restored.Members["debug"]
	if !ok {
		t.Fatal("missing member 'debug'")
	}
	if debug.(*NtBool).Value != true {
		t.Errorf("debug = %v, want true", debug)
	}
}

func TestDeserializeClassStubMethods(t *testing.T) {
	// Without a MethodRebuilder, methods are restored as stubs preserving source.
	s := NewSerializer()
	cls := NewClass("Dog", nil, nil)
	cls.Define("fetch", &NtMethod{Name: "fetch", Source: "func fetch() { }"})

	data := s.Serialize(cls)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtClass)
	if restored.Name != "Dog" {
		t.Errorf("name = %q, want %q", restored.Name, "Dog")
	}
	m, ok := restored.Methods["fetch"]
	if !ok {
		t.Fatal("missing method 'fetch'")
	}
	if m.Source != "func fetch() { }" {
		t.Errorf("source = %q, want %q", m.Source, "func fetch() { }")
	}
}

func TestDeserializeTraitStubMethods(t *testing.T) {
	s := NewSerializer()
	trait := &NtTrait{
		Name:            "Printable",
		RequiredMethods: []string{"toString"},
		ProvidedMethods: map[string]*NtMethod{
			"print": {Name: "print", Source: "func print() { println(self.toString()) }"},
		},
	}
	data := s.Serialize(trait)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtTrait)
	if restored.Name != "Printable" {
		t.Errorf("name = %q, want %q", restored.Name, "Printable")
	}
	if len(restored.RequiredMethods) != 1 || restored.RequiredMethods[0] != "toString" {
		t.Errorf("requiredMethods = %v, want [toString]", restored.RequiredMethods)
	}
	pm, ok := restored.ProvidedMethods["print"]
	if !ok {
		t.Fatal("missing provided method 'print'")
	}
	if pm.Source != "func print() { println(self.toString()) }" {
		t.Errorf("source = %q", pm.Source)
	}
}

func TestDeserializeInstance(t *testing.T) {
	env := NewEnv(nil)
	cls := NewClass("Point", nil, nil)
	env.Define("Point", cls, false)

	s := NewSerializer()
	inst := NewInstance(cls)
	inst.Fields["x"] = NewInteger(10)
	inst.Fields["y"] = NewInteger(20)

	data := s.Serialize(inst)
	d := NewDeserializer(nil, nil, env)
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtInstance)
	if restored.Cls.Name != "Point" {
		t.Errorf("class = %q, want %q", restored.Cls.Name, "Point")
	}
	// The restored instance's class should be the same object from globals.
	if restored.Cls != cls {
		t.Error("restored class is not the same pointer as the original")
	}
	xVal := restored.Fields["x"].(*NtInteger).Value
	if xVal != 10 {
		t.Errorf("x = %d, want 10", xVal)
	}
	yVal := restored.Fields["y"].(*NtInteger).Value
	if yVal != 20 {
		t.Errorf("y = %d, want 20", yVal)
	}
}

func TestDeserializeClassWithNilGlobalsFallsBackToNilSuperclass(t *testing.T) {
	d := NewDeserializer(nil, nil, nil)

	result, err := d.DeserializeObject(imageClass{
		Type:       "class",
		ID:         1,
		Name:       "Dog",
		Superclass: ptr("Animal"),
	})
	if err != nil {
		t.Fatal(err)
	}

	restored := result.(*NtClass)
	if restored.Superclass != nil {
		t.Fatalf("superclass = %v, want nil", restored.Superclass)
	}
}

func TestDeserializeClassWithMissingSuperclassFallsBackToNilSuperclass(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))

	result, err := d.DeserializeObject(imageClass{
		Type:       "class",
		ID:         1,
		Name:       "Dog",
		Superclass: ptr("Animal"),
	})
	if err != nil {
		t.Fatal(err)
	}

	restored := result.(*NtClass)
	if restored.Superclass != nil {
		t.Fatalf("superclass = %v, want nil", restored.Superclass)
	}
}

func TestDeserializeClassClassMethodRebuildError(t *testing.T) {
	mr := func(source string, env *Env) (*NtMethod, error) {
		return nil, errSentinel("class method rebuild failed")
	}
	d := NewDeserializer(mr, nil, NewEnv(nil))

	_, err := d.DeserializeObject(imageClass{
		Type: "class",
		ID:   1,
		Name: "Dog",
		ClassMethods: map[string]imageMethod{
			"breed": {Source: "class func breed() { }"},
		},
	})
	if err == nil {
		t.Fatal("expected error for class method rebuild failure")
	}
	if !strings.Contains(err.Error(), `deserialize class Dog classMethods`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeserializeBlockWithoutRebuilder(t *testing.T) {
	s := NewSerializer()
	closureEnv := NewEnv(nil)
	closureEnv.Define("captured", NewInteger(99), false)
	blk := &NtBlock{
		Params:  []string{"x"},
		Source:  "{ |x| x + captured }",
		Closure: closureEnv,
	}

	data := s.Serialize(blk)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtBlock)
	if restored.Source != "{ |x| x + captured }" {
		t.Errorf("source = %q, want %q", restored.Source, "{ |x| x + captured }")
	}
	// The capture should be restored in the closure env.
	capturedVal, err := restored.Closure.Get("captured")
	if err != nil {
		t.Fatalf("getting capture: %v", err)
	}
	if capturedVal.(*NtInteger).Value != 99 {
		t.Errorf("captured = %v, want 99", capturedVal)
	}
}

func TestDeserializeBuiltinFromGlobals(t *testing.T) {
	env := NewEnv(nil)
	printFn := NewBuiltinFunc("print", func(args []Object) (Object, error) { return NtNilValue, nil })
	env.Define("print", printFn, false)

	data := imageBuiltin{Type: "builtin", Name: "print"}
	d := NewDeserializer(nil, nil, env)
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	if result != printFn {
		t.Error("expected the same builtin object from globals")
	}
}

func TestDeserializeBuiltinMissing(t *testing.T) {
	// When the builtin is not in globals, a stub is returned.
	data := imageBuiltin{Type: "builtin", Name: "noSuchFn"}
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	bf := result.(*NtBuiltinFunc)
	if bf.Name != "noSuchFn" {
		t.Errorf("name = %q, want %q", bf.Name, "noSuchFn")
	}
}

func TestDeserializeActorInstanceStateError(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	_, err := d.DeserializeObject(imageActor{
		Type: "actorInstance",
		ID:   1,
		Name: "Counter",
		State: map[string]imageValue{
			"bad": imageUnknown{Type: "bogus", String: "bad"},
		},
	})
	if err == nil {
		t.Fatal("expected error for invalid actor state")
	}
	if !strings.Contains(err.Error(), `deserialize actorInstance Counter state "bad"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeserializeFutureResolved(t *testing.T) {
	s := NewSerializer()
	f := NewFuture()
	f.Resolve(NewInteger(42), nil)
	f.Await()

	data := s.Serialize(f)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtFuture)
	if !restored.IsResolved() {
		t.Error("expected future to be resolved")
	}
	val := restored.Value()
	if val == nil {
		t.Fatal("expected non-nil value")
	}
	if val.(*NtInteger).Value != 42 {
		t.Errorf("value = %v, want 42", val)
	}
}

func TestDeserializeFuturePending(t *testing.T) {
	// A pending future serializes as resolved=false with nil value.
	data := imageFuture{Type: "future", ID: 1, Resolved: false}
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtFuture)
	if restored.IsResolved() {
		t.Error("expected future to be unresolved")
	}
}

func TestDeserializeCircularReference(t *testing.T) {
	s := NewSerializer()

	env := NewEnv(nil)
	cls := NewClass("Node", nil, nil)
	env.Define("Node", cls, false)

	inst := NewInstance(cls)
	inst.Fields["self"] = inst

	data := s.Serialize(inst)
	d := NewDeserializer(nil, nil, env)
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtInstance)
	selfField := restored.Fields["self"]
	if selfField != restored {
		t.Error("expected circular self-reference to point to the same instance")
	}
}

func TestDeserializeCircularArray(t *testing.T) {
	s := NewSerializer()
	arr := NewArray([]Object{NewInteger(1)})
	arr.Elements = append(arr.Elements, arr)

	data := s.Serialize(arr)
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	restored := result.(*NtArray)
	if len(restored.Elements) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(restored.Elements))
	}
	if restored.Elements[1] != restored {
		t.Error("expected circular array reference to point to the same array")
	}
}

func TestDeserializeNilData(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.DeserializeObject(nil)
	if err != nil {
		t.Fatal(err)
	}
	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}
}

func TestDeserializeUnknownType(t *testing.T) {
	data := imageUnknown{Type: "bogus", String: "bogus"}
	d := NewDeserializer(nil, nil, NewEnv(nil))
	_, err := d.DeserializeObject(data)
	if err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestDeserializeRef(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	expected := NewInteger(42)
	d.refs[7] = expected

	data := imageRef{Ref: 7}
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	if result != expected {
		t.Errorf("ref lookup: got %v, want %v", result, expected)
	}
}

func TestDeserializeRefUnknownID(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	data := imageRef{Ref: 999}
	_, err := d.DeserializeObject(data)
	if err == nil {
		t.Fatal("expected error for unknown ref id")
	}
}

func TestRoundTripGlobals(t *testing.T) {
	env := NewEnv(nil)
	env.Define("x", NewInteger(42), false)
	env.Define("name", NewString("test"), true)

	data, err := SerializeGlobals(env, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}

	env2 := NewEnv(nil)
	err = DeserializeGlobals(data, env2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	xVal, err := env2.Get("x")
	if err != nil {
		t.Fatalf("getting x: %v", err)
	}
	if xVal.(*NtInteger).Value != 42 {
		t.Errorf("x: got %v", xVal)
	}
	nameVal, err := env2.Get("name")
	if err != nil {
		t.Fatalf("getting name: %v", err)
	}
	if nameVal.(*NtString).Value != "test" {
		t.Errorf("name: got %v", nameVal)
	}
}

func TestRoundTripGlobalsWithClassAndInstance(t *testing.T) {
	env := NewEnv(nil)
	cls := NewClass("Point", nil, nil)
	cls.Define("getX", &NtMethod{Name: "getX", Source: "func getX() { self.x }"})
	env.Define("Point", cls, false)

	inst := NewInstance(cls)
	inst.Fields["x"] = NewInteger(10)
	inst.Fields["y"] = NewInteger(20)
	env.Define("origin", inst, false)

	data, err := SerializeGlobals(env, map[string]bool{})
	if err != nil {
		t.Fatal(err)
	}

	env2 := NewEnv(nil)
	err = DeserializeGlobals(data, env2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	// The class should be defined in pass 1.
	clsVal, err := env2.Get("Point")
	if err != nil {
		t.Fatalf("getting Point: %v", err)
	}
	restoredCls := clsVal.(*NtClass)
	if restoredCls.Name != "Point" {
		t.Errorf("class name = %q, want %q", restoredCls.Name, "Point")
	}

	// The instance should reference the class from globals.
	instVal, err := env2.Get("origin")
	if err != nil {
		t.Fatalf("getting origin: %v", err)
	}
	restoredInst := instVal.(*NtInstance)
	if restoredInst.Cls != restoredCls {
		t.Error("restored instance class should point to the restored class object")
	}
	if restoredInst.Fields["x"].(*NtInteger).Value != 10 {
		t.Errorf("origin.x = %v, want 10", restoredInst.Fields["x"])
	}
}

func TestRoundTripGlobalsEmpty(t *testing.T) {
	env := NewEnv(nil)
	data, err := SerializeGlobals(env, nil)
	if err != nil {
		t.Fatal(err)
	}

	env2 := NewEnv(nil)
	err = DeserializeGlobals(data, env2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	bindings := env2.ExportBindings()
	if len(bindings) != 0 {
		t.Errorf("expected 0 bindings, got %d", len(bindings))
	}
}

func TestDeserializeGlobalsInvalidJSON(t *testing.T) {
	err := DeserializeGlobals([]byte("not json"), NewEnv(nil), nil, nil)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestDeserializeGlobalsWrongVersion(t *testing.T) {
	data := []byte(`{"version": 99, "globals": []}`)
	err := DeserializeGlobals(data, NewEnv(nil), nil, nil)
	if err == nil {
		t.Fatal("expected error for wrong version")
	}
}

func TestDeserializeBlockWithRebuilder(t *testing.T) {
	rebuilderCalled := false
	br := func(source string, captures map[string]Object) (*NtBlock, error) {
		rebuilderCalled = true
		env := NewEnv(nil)
		for k, v := range captures {
			env.Define(k, v, true)
		}
		return &NtBlock{
			Source:  source,
			Closure: env,
			Fn: func(args []Object, closureEnv *Env) (Object, error) {
				return NtNilValue, nil
			},
		}, nil
	}

	s := NewSerializer()
	closureEnv := NewEnv(nil)
	closureEnv.Define("captured", NewInteger(99), false)
	blk := &NtBlock{
		Params:  []string{"x"},
		Source:  "{ |x| x + captured }",
		Closure: closureEnv,
	}

	data := s.Serialize(blk)
	d := NewDeserializer(nil, br, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	if !rebuilderCalled {
		t.Error("block rebuilder was not called")
	}
	restored := result.(*NtBlock)
	if restored.Fn == nil {
		t.Error("expected restored block to have a non-nil Fn")
	}
}

func TestDeserializeFileStreamEmptyPath(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.deserializeFileStream(imageFileStream{Type: "filestream", Mode: "read"})
	if err != nil {
		t.Fatal(err)
	}
	if result != NtNilValue {
		t.Fatalf("result = %v, want NtNilValue", result)
	}
}

func TestDeserializeFileStreamReadMissingPath(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.deserializeFileStream(imageFileStream{
		Type: "filestream",
		Path: filepath.Join(t.TempDir(), "missing.txt"),
		Mode: "read",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result != NtNilValue {
		t.Fatalf("result = %v, want NtNilValue", result)
	}
}

func TestDeserializeFileStreamReadWithOffset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("abcdef"), 0644); err != nil {
		t.Fatal(err)
	}

	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.deserializeFileStream(imageFileStream{
		Type:   "filestream",
		Path:   path,
		Mode:   "read",
		Offset: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	stream := result.(*NtFileStream)
	defer stream.file.Close()
	if stream.Mode() != "read" {
		t.Fatalf("mode = %q, want %q", stream.Mode(), "read")
	}
	if stream.Offset() != 2 {
		t.Fatalf("offset = %d, want 2", stream.Offset())
	}
}

func TestDeserializeFileStreamWriteMissingDirectory(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.deserializeFileStream(imageFileStream{
		Type: "filestream",
		Path: filepath.Join(t.TempDir(), "missing", "out.txt"),
		Mode: "write",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result != NtNilValue {
		t.Fatalf("result = %v, want NtNilValue", result)
	}
}

func TestDeserializeFileStreamUnknownMode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("abc"), 0644); err != nil {
		t.Fatal(err)
	}

	d := NewDeserializer(nil, nil, NewEnv(nil))
	result, err := d.deserializeFileStream(imageFileStream{
		Type: "filestream",
		Path: path,
		Mode: "bogus",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result != NtNilValue {
		t.Fatalf("result = %v, want NtNilValue", result)
	}
}

type sentinelError string

func (e sentinelError) Error() string { return string(e) }

func errSentinel(msg string) error { return sentinelError(msg) }

func ptr[T any](value T) *T { return &value }

func TestDeserializeMethodWithRebuilder(t *testing.T) {
	rebuilderCalled := false
	mr := func(source string, env *Env) (*NtMethod, error) {
		rebuilderCalled = true
		return &NtMethod{
			Name:   "fetch",
			Source: source,
			Fn: func(self Object, args []Object) (Object, error) {
				return NtNilValue, nil
			},
		}, nil
	}

	s := NewSerializer()
	cls := NewClass("Dog", nil, nil)
	cls.Define("fetch", &NtMethod{Name: "fetch", Source: "func fetch() { }"})

	data := s.Serialize(cls)
	d := NewDeserializer(mr, nil, NewEnv(nil))
	result, err := d.DeserializeObject(data)
	if err != nil {
		t.Fatal(err)
	}
	if !rebuilderCalled {
		t.Error("method rebuilder was not called")
	}
	restored := result.(*NtClass)
	m, ok := restored.Methods["fetch"]
	if !ok {
		t.Fatal("missing method 'fetch'")
	}
	if m.Fn == nil {
		t.Error("expected restored method to have a non-nil Fn")
	}
}

func TestSerializeSameObjectTwice(t *testing.T) {
	ser := NewSerializer()

	arr := NewArray([]Object{NewInteger(1)})

	// First serialization: full form with id.
	r1 := ser.Serialize(arr)
	m1 := requireImageValue[imageArray](t, r1)
	if m1.Type != "array" {
		t.Errorf("first type = %v, want 'array'", m1.Type)
	}
	firstID := m1.ID

	// Second serialization of the same object: should be a ref.
	r2 := ser.Serialize(arr)
	m2 := requireImageValue[imageRef](t, r2)
	refID := m2.Ref
	if refID != firstID {
		t.Errorf("ref = %v, want %v", refID, firstID)
	}
}
