package runtime

import "testing"

func TestSerializeReturnsTypedImageValue(t *testing.T) {
	ser := NewSerializer()

	value := ser.Serialize(NewInteger(42))
	intValue, ok := value.(imageInteger)
	if !ok {
		t.Fatalf("Serialize returned %T, want imageInteger", value)
	}
	if intValue.Type != "integer" {
		t.Fatalf("type = %q, want %q", intValue.Type, "integer")
	}
	if intValue.Value != 42 {
		t.Fatalf("value = %d, want 42", intValue.Value)
	}
}

func TestDeserializeAcceptsTypedImageValue(t *testing.T) {
	d := NewDeserializer(nil, nil, NewEnv(nil))

	result, err := d.DeserializeObject(imageInteger{Type: "integer", Value: 42})
	if err != nil {
		t.Fatalf("DeserializeObject failed: %v", err)
	}

	intResult, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("DeserializeObject returned %T, want *NtInteger", result)
	}
	if intResult.Value != 42 {
		t.Fatalf("value = %d, want 42", intResult.Value)
	}
}

func TestDeserializeGlobalsMissingValueType(t *testing.T) {
	data := []byte(`{"version":1,"globals":[{"name":"x","mutable":false,"value":{"id":1}}]}`)

	err := DeserializeGlobals(data, NewEnv(nil), nil, nil)
	if err == nil {
		t.Fatal("expected error for missing image value type")
	}
}

func TestDeserializeGlobalsMalformedMethodPayload(t *testing.T) {
	data := []byte(`{"version":1,"globals":[{"name":"Dog","mutable":false,"value":{"type":"class","id":1,"name":"Dog","superclass":null,"traits":[],"methods":{"fetch":1},"classMethods":{}}}]}`)

	err := DeserializeGlobals(data, NewEnv(nil), nil, nil)
	if err == nil {
		t.Fatal("expected error for malformed method payload")
	}
}
