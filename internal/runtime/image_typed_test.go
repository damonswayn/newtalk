package runtime

import (
	"strings"
	"testing"
)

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

func TestDecodeImageValueJSONTypeSpecificDecodeErrors(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "float", data: `{"type":"float","value":"oops"}`},
		{name: "string", data: `{"type":"string","value":1}`},
		{name: "bool", data: `{"type":"bool","value":"oops"}`},
		{name: "symbol", data: `{"type":"symbol","name":1}`},
		{name: "range", data: `{"type":"range","start":"oops","end":2}`},
		{name: "builtin", data: `{"type":"builtin","name":1}`},
		{name: "unknown", data: `{"type":"unknown","string":1}`},
		{name: "array", data: `{"type":"array","elements":{}}`},
		{name: "dict", data: `{"type":"dict","entries":{}}`},
		{name: "trait", data: `{"type":"trait","requiredMethods":{}}`},
		{name: "module", data: `{"type":"module","members":[]}`},
		{name: "block", data: `{"type":"block","captures":[]}`},
		{name: "future", data: `{"type":"future","resolved":"oops","value":null}`},
		{name: "actor", data: `{"type":"actorInstance","state":[]}`},
		{name: "filestream", data: `{"type":"filestream","path":1}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeImageValueJSON([]byte(tt.data))
			if err == nil {
				t.Fatal("expected decode error")
			}
			if !strings.Contains(err.Error(), "cannot unmarshal") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestDecodeImageValueJSONNestedDecodeErrors(t *testing.T) {
	tests := []struct {
		name       string
		data       string
		wantSubstr string
	}{
		{
			name:       "array element",
			data:       `{"type":"array","id":1,"elements":[{"type":"bogus"}]}`,
			wantSubstr: `decode array element 0: unknown type "bogus"`,
		},
		{
			name:       "dict key",
			data:       `{"type":"dict","id":1,"entries":[{"key":{"type":"bogus"},"value":{"type":"integer","value":1}}]}`,
			wantSubstr: `decode dict entry 0 key: unknown type "bogus"`,
		},
		{
			name:       "dict value",
			data:       `{"type":"dict","id":1,"entries":[{"key":{"type":"integer","value":1},"value":{"type":"bogus"}}]}`,
			wantSubstr: `decode dict entry 0 value: unknown type "bogus"`,
		},
		{
			name:       "module member",
			data:       `{"type":"module","id":1,"name":"Config","members":{"bad":{"type":"bogus"}}}`,
			wantSubstr: `decode module member "bad": unknown type "bogus"`,
		},
		{
			name:       "block capture",
			data:       `{"type":"block","id":1,"source":"{ }","captures":{"bad":{"type":"bogus"}}}`,
			wantSubstr: `decode block capture "bad": unknown type "bogus"`,
		},
		{
			name:       "future value",
			data:       `{"type":"future","id":1,"resolved":true,"value":{"type":"bogus"}}`,
			wantSubstr: `decode future value: unknown type "bogus"`,
		},
		{
			name:       "actor state",
			data:       `{"type":"actorInstance","id":1,"name":"Counter","state":{"bad":{"type":"bogus"}}}`,
			wantSubstr: `decode actor state "bad": unknown type "bogus"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeImageValueJSON([]byte(tt.data))
			if err == nil {
				t.Fatal("expected decode error")
			}
			if !strings.Contains(err.Error(), tt.wantSubstr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.wantSubstr)
			}
		})
	}
}

func TestDecodeImageValueJSONFutureValueSuccess(t *testing.T) {
	value, err := decodeImageValueJSON([]byte(`{"type":"future","id":1,"resolved":true,"value":{"type":"integer","value":42}}`))
	if err != nil {
		t.Fatalf("decodeImageValueJSON failed: %v", err)
	}

	futureValue := requireImageValue[imageFuture](t, value)
	if !futureValue.Resolved {
		t.Fatal("expected resolved future")
	}

	intValue := requireImageValue[imageInteger](t, futureValue.Value)
	if intValue.Value != 42 {
		t.Fatalf("future value = %d, want 42", intValue.Value)
	}
}
