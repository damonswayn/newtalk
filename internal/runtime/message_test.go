package runtime

import "testing"

// TestMessageSelectorAndSelectorString covers Message.selector (returns a
// Symbol) and Message.selectorString (returns a String) against the
// arity-0 paths in NtMessage.Send.
func TestMessageSelectorAndSelectorString(t *testing.T) {
	m := NewMessage("greet", []Object{NewString("world")})

	selObj, err := m.Send("selector", nil)
	if err != nil {
		t.Fatalf("selector: %v", err)
	}
	sym, ok := selObj.(*NtSymbol)
	if !ok {
		t.Fatalf("selector did not return *NtSymbol, got %T", selObj)
	}
	if sym.Name != "greet" {
		t.Errorf("selector.Name = %q, want %q", sym.Name, "greet")
	}

	strObj, err := m.Send("selectorString", nil)
	if err != nil {
		t.Fatalf("selectorString: %v", err)
	}
	s, ok := strObj.(*NtString)
	if !ok {
		t.Fatalf("selectorString did not return *NtString, got %T", strObj)
	}
	if s.Value != "greet" {
		t.Errorf("selectorString.Value = %q, want %q", s.Value, "greet")
	}
}

// TestMessageArgumentsAndCount exercises Message.arguments (returns an
// Array copy) and Message.argumentCount (returns Integer).
func TestMessageArgumentsAndCount(t *testing.T) {
	m := NewMessage("op", []Object{NewInteger(1), NewInteger(2), NewInteger(3)})

	argsObj, err := m.Send("arguments", nil)
	if err != nil {
		t.Fatalf("arguments: %v", err)
	}
	arr, ok := argsObj.(*NtArray)
	if !ok {
		t.Fatalf("arguments did not return *NtArray, got %T", argsObj)
	}
	if len(arr.Elements) != 3 {
		t.Errorf("arguments length = %d, want 3", len(arr.Elements))
	}

	countObj, err := m.Send("argumentCount", nil)
	if err != nil {
		t.Fatalf("argumentCount: %v", err)
	}
	n, ok := countObj.(*NtInteger)
	if !ok {
		t.Fatalf("argumentCount did not return *NtInteger, got %T", countObj)
	}
	if n.Value != 3 {
		t.Errorf("argumentCount = %d, want 3", n.Value)
	}
}

// TestMessageEquality exercises the == and != operators on messages,
// plus the matches helper which compares selector + arg equality.
func TestMessageEquality(t *testing.T) {
	m := NewMessage("add", []Object{NewInteger(1), NewInteger(2)})
	same := NewMessage("add", []Object{NewInteger(1), NewInteger(2)})
	different := NewMessage("add", []Object{NewInteger(1), NewInteger(3)})
	wrongSel := NewMessage("sub", []Object{NewInteger(1), NewInteger(2)})

	cases := []struct {
		name  string
		other Object
		want  bool
	}{
		{"equal_messages", same, true},
		{"different_args", different, false},
		{"different_selector", wrongSel, false},
		{"string_matches_selector", NewString("add"), true},
		{"string_does_not_match", NewString("sub"), false},
		{"symbol_matches_selector", NewSymbol("add"), true},
		{"symbol_does_not_match", NewSymbol("other"), false},
		{"integer_does_not_match", NewInteger(42), false},
	}
	for _, tc := range cases {
		t.Run(tc.name+"_eq", func(t *testing.T) {
			got, err := m.Send("==", []Object{tc.other})
			if err != nil {
				t.Fatalf("==: %v", err)
			}
			b, ok := got.(*NtBool)
			if !ok {
				t.Fatalf("== did not return *NtBool, got %T", got)
			}
			if b.Value != tc.want {
				t.Errorf("== = %v, want %v", b.Value, tc.want)
			}
		})
		t.Run(tc.name+"_neq", func(t *testing.T) {
			got, err := m.Send("!=", []Object{tc.other})
			if err != nil {
				t.Fatalf("!=: %v", err)
			}
			b, ok := got.(*NtBool)
			if !ok {
				t.Fatalf("!= did not return *NtBool, got %T", got)
			}
			if b.Value != !tc.want {
				t.Errorf("!= = %v, want %v", b.Value, !tc.want)
			}
		})
	}
}

// TestMessageToString covers the toString branch and the message's
// String() method that feeds it.
func TestMessageToString(t *testing.T) {
	m := NewMessage("foo:bar:", []Object{NewInteger(1), NewInteger(2)})
	obj, err := m.Send("toString", nil)
	if err != nil {
		t.Fatalf("toString: %v", err)
	}
	s, ok := obj.(*NtString)
	if !ok {
		t.Fatalf("toString did not return *NtString, got %T", obj)
	}
	if s.Value != "foo:bar:" {
		t.Errorf("toString = %q, want %q", s.Value, "foo:bar:")
	}
}

// TestMessageArityErrors covers the arg-count guards on each message
// method.
func TestMessageArityErrors(t *testing.T) {
	m := NewMessage("anything", nil)

	cases := []struct {
		name     string
		selector string
		args     []Object
	}{
		{"selector_with_arg", "selector", []Object{NewInteger(1)}},
		{"selectorString_with_arg", "selectorString", []Object{NewInteger(1)}},
		{"arguments_with_arg", "arguments", []Object{NewInteger(1)}},
		{"argumentCount_with_arg", "argumentCount", []Object{NewInteger(1)}},
		{"sendTo_zero_args", "sendTo", nil},
		{"sendTo_two_args", "sendTo", []Object{NewInteger(1), NewInteger(2)}},
		{"eq_zero_args", "==", nil},
		{"neq_zero_args", "!=", nil},
		{"toString_with_arg", "toString", []Object{NewInteger(1)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := m.Send(tc.selector, tc.args)
			if err == nil {
				t.Fatalf("expected error for %s with wrong arg count", tc.selector)
			}
		})
	}
}

// TestMessageSendToForwardsCall covers sendTo's forwarding behaviour via
// a concrete receiver. The message "length" applied to a string should
// produce that string's length.
func TestMessageSendToForwardsCall(t *testing.T) {
	m := NewMessage("length", nil)
	result, err := m.Send("sendTo", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("sendTo: %v", err)
	}
	n, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("sendTo did not return *NtInteger, got %T", result)
	}
	if n.Value != 5 {
		t.Errorf("length of 'hello' = %d, want 5", n.Value)
	}
}

// TestMessageLegacyStringBridge covers the default branch that routes
// unknown selectors to the selector string, preserving back-compat with
// single-argument doesNotUnderstand handlers that treat the first
// argument as a string.
func TestMessageLegacyStringBridge(t *testing.T) {
	m := NewMessage("greet", nil)
	// "length" of the string "greet" is 5.
	result, err := m.Send("length", nil)
	if err != nil {
		t.Fatalf("length via bridge: %v", err)
	}
	n, ok := result.(*NtInteger)
	if !ok {
		t.Fatalf("bridge did not return *NtInteger, got %T", result)
	}
	if n.Value != 5 {
		t.Errorf("length = %d, want 5", n.Value)
	}
}
