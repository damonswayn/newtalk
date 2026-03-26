package runtime

import (
	"encoding/json"
	"testing"
)

func TestSerializePrimitives(t *testing.T) {
	ser := NewSerializer()

	tests := []struct {
		name     string
		obj      Object
		wantType string
		check    func(t *testing.T, m map[string]interface{})
	}{
		{
			name:     "integer",
			obj:      NewInteger(42),
			wantType: "integer",
			check: func(t *testing.T, m map[string]interface{}) {
				// json.Marshal turns int64 into float64 after round-trip,
				// but the raw map should have int64 directly.
				val, ok := m["value"]
				if !ok {
					t.Fatal("missing 'value' key")
				}
				if v, ok := val.(int64); ok {
					if v != 42 {
						t.Errorf("value = %d, want 42", v)
					}
				} else if v, ok := val.(float64); ok {
					if v != 42.0 {
						t.Errorf("value = %f, want 42", v)
					}
				} else {
					t.Errorf("unexpected value type %T", val)
				}
			},
		},
		{
			name:     "float",
			obj:      NewFloat(3.14),
			wantType: "float",
			check: func(t *testing.T, m map[string]interface{}) {
				val, ok := m["value"].(float64)
				if !ok {
					t.Fatalf("value is %T, want float64", m["value"])
				}
				if val != 3.14 {
					t.Errorf("value = %f, want 3.14", val)
				}
			},
		},
		{
			name:     "string",
			obj:      NewString("hello"),
			wantType: "string",
			check: func(t *testing.T, m map[string]interface{}) {
				val, ok := m["value"].(string)
				if !ok {
					t.Fatalf("value is %T, want string", m["value"])
				}
				if val != "hello" {
					t.Errorf("value = %q, want %q", val, "hello")
				}
			},
		},
		{
			name:     "bool true",
			obj:      NtTrue,
			wantType: "bool",
			check: func(t *testing.T, m map[string]interface{}) {
				val, ok := m["value"].(bool)
				if !ok {
					t.Fatalf("value is %T, want bool", m["value"])
				}
				if !val {
					t.Error("value = false, want true")
				}
			},
		},
		{
			name:     "bool false",
			obj:      NtFalse,
			wantType: "bool",
			check: func(t *testing.T, m map[string]interface{}) {
				val, ok := m["value"].(bool)
				if !ok {
					t.Fatalf("value is %T, want bool", m["value"])
				}
				if val {
					t.Error("value = true, want false")
				}
			},
		},
		{
			name:     "nil",
			obj:      NtNilValue,
			wantType: "nil",
			check:    func(t *testing.T, m map[string]interface{}) {},
		},
		{
			name:     "symbol",
			obj:      NewSymbol("ok"),
			wantType: "symbol",
			check: func(t *testing.T, m map[string]interface{}) {
				val, ok := m["name"].(string)
				if !ok {
					t.Fatalf("name is %T, want string", m["name"])
				}
				if val != "ok" {
					t.Errorf("name = %q, want %q", val, "ok")
				}
			},
		},
		{
			name:     "nil Object interface",
			obj:      nil,
			wantType: "nil",
			check:    func(t *testing.T, m map[string]interface{}) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ser.Serialize(tt.obj)
			m, ok := result.(map[string]interface{})
			if !ok {
				t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
			}
			gotType, ok := m["type"].(string)
			if !ok {
				t.Fatalf("type is %T, want string", m["type"])
			}
			if gotType != tt.wantType {
				t.Errorf("type = %q, want %q", gotType, tt.wantType)
			}
			tt.check(t, m)
		})
	}
}

func TestSerializeRange(t *testing.T) {
	ser := NewSerializer()
	result := ser.Serialize(NewRange(1, 10))
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "range" {
		t.Errorf("type = %v, want 'range'", m["type"])
	}
	if m["start"] != int64(1) {
		t.Errorf("start = %v, want 1", m["start"])
	}
	if m["end"] != int64(10) {
		t.Errorf("end = %v, want 10", m["end"])
	}
}

func TestSerializeBuiltin(t *testing.T) {
	ser := NewSerializer()
	fn := NewBuiltinFunc("print", func(args []Object) (Object, error) { return NtNilValue, nil })
	result := ser.Serialize(fn)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "builtin" {
		t.Errorf("type = %v, want 'builtin'", m["type"])
	}
	if m["name"] != "print" {
		t.Errorf("name = %v, want 'print'", m["name"])
	}
}

func TestSerializeArray(t *testing.T) {
	ser := NewSerializer()
	arr := NewArray([]Object{NewInteger(1), NewInteger(2)})
	result := ser.Serialize(arr)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "array" {
		t.Errorf("type = %v, want 'array'", m["type"])
	}
	if _, ok := m["id"]; !ok {
		t.Error("missing 'id' key on array")
	}
	elements, ok := m["elements"].([]interface{})
	if !ok {
		t.Fatalf("elements is %T, want []interface{}", m["elements"])
	}
	if len(elements) != 2 {
		t.Fatalf("len(elements) = %d, want 2", len(elements))
	}
	el0, ok := elements[0].(map[string]interface{})
	if !ok {
		t.Fatalf("elements[0] is %T, want map[string]interface{}", elements[0])
	}
	if el0["type"] != "integer" {
		t.Errorf("elements[0].type = %v, want 'integer'", el0["type"])
	}
}

func TestSerializeDict(t *testing.T) {
	ser := NewSerializer()
	d := NewDict([]NtDictEntry{
		{Key: NewSymbol("x"), Value: NewInteger(10)},
		{Key: NewSymbol("y"), Value: NewInteger(20)},
	})
	result := ser.Serialize(d)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "dict" {
		t.Errorf("type = %v, want 'dict'", m["type"])
	}
	entries, ok := m["entries"].([]interface{})
	if !ok {
		t.Fatalf("entries is %T, want []interface{}", m["entries"])
	}
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2", len(entries))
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
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "class" {
		t.Errorf("type = %v, want 'class'", m["type"])
	}
	if m["name"] != "Dog" {
		t.Errorf("name = %v, want 'Dog'", m["name"])
	}
	if m["superclass"] != "Animal" {
		t.Errorf("superclass = %v, want 'Animal'", m["superclass"])
	}
	traits, ok := m["traits"].([]interface{})
	if !ok {
		t.Fatalf("traits is %T, want []interface{}", m["traits"])
	}
	if len(traits) != 1 || traits[0] != "Runnable" {
		t.Errorf("traits = %v, want [Runnable]", traits)
	}

	methods, ok := m["methods"].(map[string]interface{})
	if !ok {
		t.Fatalf("methods is %T, want map[string]interface{}", m["methods"])
	}
	if _, ok := methods["fetch"]; !ok {
		t.Error("missing 'fetch' in methods")
	}

	classMethods, ok := m["classMethods"].(map[string]interface{})
	if !ok {
		t.Fatalf("classMethods is %T, want map[string]interface{}", m["classMethods"])
	}
	if _, ok := classMethods["breed"]; !ok {
		t.Error("missing 'breed' in classMethods")
	}
}

func TestSerializeClassNoSuper(t *testing.T) {
	ser := NewSerializer()
	c := NewClass("Standalone", nil, nil)
	result := ser.Serialize(c)
	m := result.(map[string]interface{})
	if m["superclass"] != nil {
		t.Errorf("superclass = %v, want nil", m["superclass"])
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
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "trait" {
		t.Errorf("type = %v, want 'trait'", m["type"])
	}
	if m["name"] != "Printable" {
		t.Errorf("name = %v, want 'Printable'", m["name"])
	}
	required, ok := m["requiredMethods"].([]interface{})
	if !ok {
		t.Fatalf("requiredMethods is %T, want []interface{}", m["requiredMethods"])
	}
	if len(required) != 1 || required[0] != "toString" {
		t.Errorf("requiredMethods = %v, want [toString]", required)
	}
}

func TestSerializeModule(t *testing.T) {
	ser := NewSerializer()
	mod := NewModule("Config")
	mod.Define("debug", NtTrue)
	mod.Define("version", NewInteger(1))

	result := ser.Serialize(mod)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "module" {
		t.Errorf("type = %v, want 'module'", m["type"])
	}
	if m["name"] != "Config" {
		t.Errorf("name = %v, want 'Config'", m["name"])
	}
	members, ok := m["members"].(map[string]interface{})
	if !ok {
		t.Fatalf("members is %T, want map[string]interface{}", m["members"])
	}
	if len(members) != 2 {
		t.Errorf("len(members) = %d, want 2", len(members))
	}
}

func TestSerializeInstance(t *testing.T) {
	ser := NewSerializer()
	cls := NewClass("Point", nil, nil)
	inst := NewInstance(cls)
	inst.Fields["x"] = NewInteger(10)
	inst.Fields["y"] = NewInteger(20)

	result := ser.Serialize(inst)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "instance" {
		t.Errorf("type = %v, want 'instance'", m["type"])
	}
	if m["class"] != "Point" {
		t.Errorf("class = %v, want 'Point'", m["class"])
	}
	fields, ok := m["fields"].(map[string]interface{})
	if !ok {
		t.Fatalf("fields is %T, want map[string]interface{}", m["fields"])
	}
	if len(fields) != 2 {
		t.Errorf("len(fields) = %d, want 2", len(fields))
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
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "block" {
		t.Errorf("type = %v, want 'block'", m["type"])
	}
	if m["source"] != "{ |x| x + captured }" {
		t.Errorf("source = %v, want '{ |x| x + captured }'", m["source"])
	}
	captures, ok := m["captures"].(map[string]interface{})
	if !ok {
		t.Fatalf("captures is %T, want map[string]interface{}", m["captures"])
	}
	if _, ok := captures["captured"]; !ok {
		t.Error("missing 'captured' in captures")
	}
}

func TestSerializeCircularReference(t *testing.T) {
	ser := NewSerializer()

	cls := NewClass("Node", nil, nil)
	inst := NewInstance(cls)
	// Self-reference: the instance points to itself.
	inst.Fields["self"] = inst

	result := ser.Serialize(inst)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "instance" {
		t.Errorf("type = %v, want 'instance'", m["type"])
	}

	fields, ok := m["fields"].(map[string]interface{})
	if !ok {
		t.Fatalf("fields is %T, want map[string]interface{}", m["fields"])
	}

	selfRef, ok := fields["self"].(map[string]interface{})
	if !ok {
		t.Fatalf("fields[self] is %T, want map[string]interface{}", fields["self"])
	}

	refID, ok := selfRef["ref"]
	if !ok {
		t.Fatal("circular reference should produce a 'ref' key")
	}

	// The ref ID should match the instance's own ID.
	instID := m["id"]
	if refID != instID {
		t.Errorf("ref = %v, want %v (same as instance id)", refID, instID)
	}
}

func TestSerializeCircularArray(t *testing.T) {
	ser := NewSerializer()

	arr := NewArray([]Object{NewInteger(1)})
	// Array contains itself.
	arr.Elements = append(arr.Elements, arr)

	result := ser.Serialize(arr)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}

	elements, ok := m["elements"].([]interface{})
	if !ok {
		t.Fatalf("elements is %T, want []interface{}", m["elements"])
	}
	if len(elements) != 2 {
		t.Fatalf("len(elements) = %d, want 2", len(elements))
	}

	selfRef, ok := elements[1].(map[string]interface{})
	if !ok {
		t.Fatalf("elements[1] is %T, want map[string]interface{}", elements[1])
	}
	if _, ok := selfRef["ref"]; !ok {
		t.Error("circular array element should produce a 'ref' key")
	}
}

func TestSerializeFutureResolved(t *testing.T) {
	ser := NewSerializer()
	f := NewFuture()
	f.Resolve(NewInteger(42), nil)
	// Force the future to read the result so IsResolved returns true.
	f.Await()

	result := ser.Serialize(f)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "future" {
		t.Errorf("type = %v, want 'future'", m["type"])
	}
	if m["resolved"] != true {
		t.Errorf("resolved = %v, want true", m["resolved"])
	}
	valMap, ok := m["value"].(map[string]interface{})
	if !ok {
		t.Fatalf("value is %T, want map[string]interface{}", m["value"])
	}
	if valMap["type"] != "integer" {
		t.Errorf("value.type = %v, want 'integer'", valMap["type"])
	}
	if m["error"] != nil {
		t.Errorf("error = %v, want nil", m["error"])
	}
}

func TestSerializeFuturePending(t *testing.T) {
	ser := NewSerializer()
	f := NewFuture()

	result := ser.Serialize(f)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "future" {
		t.Errorf("type = %v, want 'future'", m["type"])
	}
	if m["resolved"] != false {
		t.Errorf("resolved = %v, want false", m["resolved"])
	}
	if m["value"] != nil {
		t.Errorf("value = %v, want nil", m["value"])
	}
	if m["error"] != nil {
		t.Errorf("error = %v, want nil", m["error"])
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
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "actorInstance" {
		t.Errorf("type = %v, want 'actorInstance'", m["type"])
	}
	if m["name"] != "Counter" {
		t.Errorf("name = %v, want 'Counter'", m["name"])
	}
	state, ok := m["state"].(map[string]interface{})
	if !ok {
		t.Fatalf("state is %T, want map[string]interface{}", m["state"])
	}
	if _, ok := state["count"]; !ok {
		t.Error("missing 'count' in actor state")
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

	var doc map[string]interface{}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	version, ok := doc["version"].(float64) // JSON numbers decode as float64
	if !ok {
		t.Fatalf("version is %T, want float64", doc["version"])
	}
	if version != 1 {
		t.Errorf("version = %v, want 1", version)
	}

	globals, ok := doc["globals"].([]interface{})
	if !ok {
		t.Fatalf("globals is %T, want []interface{}", doc["globals"])
	}

	// "print" should be excluded because it's a builtin.
	if len(globals) != 2 {
		t.Fatalf("len(globals) = %d, want 2", len(globals))
	}

	// Globals are sorted by name, so "name" comes before "x".
	g0, ok := globals[0].(map[string]interface{})
	if !ok {
		t.Fatalf("globals[0] is %T, want map[string]interface{}", globals[0])
	}
	if g0["name"] != "name" {
		t.Errorf("globals[0].name = %v, want 'name'", g0["name"])
	}
	if g0["mutable"] != true {
		t.Errorf("globals[0].mutable = %v, want true", g0["mutable"])
	}

	g1, ok := globals[1].(map[string]interface{})
	if !ok {
		t.Fatalf("globals[1] is %T, want map[string]interface{}", globals[1])
	}
	if g1["name"] != "x" {
		t.Errorf("globals[1].name = %v, want 'x'", g1["name"])
	}
	if g1["mutable"] != false {
		t.Errorf("globals[1].mutable = %v, want false", g1["mutable"])
	}
}

func TestSerializeGlobalsEmptyEnv(t *testing.T) {
	env := NewEnv(nil)
	data, err := SerializeGlobals(env, nil)
	if err != nil {
		t.Fatalf("SerializeGlobals failed: %v", err)
	}

	var doc map[string]interface{}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	globals, ok := doc["globals"].([]interface{})
	if !ok {
		t.Fatalf("globals is %T, want []interface{}", doc["globals"])
	}
	if len(globals) != 0 {
		t.Errorf("len(globals) = %d, want 0", len(globals))
	}
}

func TestSerializeUnknownType(t *testing.T) {
	ser := NewSerializer()

	// NtArrayIterator is not explicitly handled, so it falls to the unknown case.
	iter := NewArrayIterator([]Object{NewInteger(1)})
	result := ser.Serialize(iter)
	m, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Serialize returned %T, want map[string]interface{}", result)
	}
	if m["type"] != "unknown" {
		t.Errorf("type = %v, want 'unknown'", m["type"])
	}
	if _, ok := m["string"]; !ok {
		t.Error("missing 'string' key for unknown type")
	}
}

func TestSerializeIDsAreUnique(t *testing.T) {
	ser := NewSerializer()

	arr1 := NewArray([]Object{})
	arr2 := NewArray([]Object{})

	r1 := ser.Serialize(arr1)
	r2 := ser.Serialize(arr2)

	m1 := r1.(map[string]interface{})
	m2 := r2.(map[string]interface{})

	if m1["id"] == m2["id"] {
		t.Errorf("two different arrays got the same id: %v", m1["id"])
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

	data := map[string]interface{}{"type": "builtin", "name": "print"}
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
	data := map[string]interface{}{"type": "builtin", "name": "noSuchFn"}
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
	data := map[string]interface{}{
		"type":     "future",
		"id":       1,
		"resolved": false,
		"value":    nil,
		"error":    nil,
	}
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
	data := map[string]interface{}{"type": "bogus"}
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

	data := map[string]interface{}{"ref": 7}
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
	data := map[string]interface{}{"ref": 999}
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
	m1, ok := r1.(map[string]interface{})
	if !ok {
		t.Fatalf("first Serialize returned %T, want map[string]interface{}", r1)
	}
	if m1["type"] != "array" {
		t.Errorf("first type = %v, want 'array'", m1["type"])
	}
	firstID := m1["id"]

	// Second serialization of the same object: should be a ref.
	r2 := ser.Serialize(arr)
	m2, ok := r2.(map[string]interface{})
	if !ok {
		t.Fatalf("second Serialize returned %T, want map[string]interface{}", r2)
	}
	refID, ok := m2["ref"]
	if !ok {
		t.Fatal("second serialization should produce a 'ref' key")
	}
	if refID != firstID {
		t.Errorf("ref = %v, want %v", refID, firstID)
	}
}
