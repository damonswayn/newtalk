package runtime

import "fmt"

// NtMessage represents a late-bound message send. It is passed to
// doesNotUnderstand handlers so they can inspect or forward the original send.
type NtMessage struct {
	Selector string
	Args     []Object
	builtins *Builtins
}

// NewMessage creates a runtime message value using the default builtin set.
func NewMessage(selector string, args []Object) *NtMessage {
	return DefaultBuiltins().NewMessage(selector, args)
}

func (m *NtMessage) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("Message", m, sel, args, func(target string) bool {
		return supportsSelector(target, "selector", "selectorString", "arguments", "argumentCount", "sendTo", "==", "!=", "toString")
	}); handled {
		return result, err
	}

	builtins := BuiltinsFor(m)
	switch sel {
	case "selector":
		if len(args) != 0 {
			return nil, fmt.Errorf("Message.selector expects exactly 0 arguments, got %d", len(args))
		}
		return NewSymbol(m.Selector), nil
	case "selectorString":
		if len(args) != 0 {
			return nil, fmt.Errorf("Message.selectorString expects exactly 0 arguments, got %d", len(args))
		}
		return builtins.NewString(m.Selector), nil
	case "arguments":
		if len(args) != 0 {
			return nil, fmt.Errorf("Message.arguments expects exactly 0 arguments, got %d", len(args))
		}
		return builtins.NewArray(append([]Object(nil), m.Args...)), nil
	case "argumentCount":
		if len(args) != 0 {
			return nil, fmt.Errorf("Message.argumentCount expects exactly 0 arguments, got %d", len(args))
		}
		return builtins.NewInteger(int64(len(m.Args))), nil
	case "sendTo":
		if len(args) != 1 {
			return nil, fmt.Errorf("Message.sendTo expects exactly 1 argument, got %d", len(args))
		}
		return args[0].Send(m.Selector, append([]Object(nil), m.Args...))
	case "==", "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("Message.%s expects exactly 1 argument, got %d", sel, len(args))
		}
		match := m.matches(args[0])
		if sel == "==" {
			return NewBool(match), nil
		}
		return NewBool(!match), nil
	case "toString":
		if len(args) != 0 {
			return nil, fmt.Errorf("Message.toString expects exactly 0 arguments, got %d", len(args))
		}
		return builtins.NewString(m.String()), nil
	default:
		// Compatibility bridge: legacy single-argument doesNotUnderstand
		// handlers often treated the first parameter like a selector string.
		return builtins.NewString(m.Selector).Send(sel, args)
	}
}

func (m *NtMessage) matches(other Object) bool {
	switch v := other.(type) {
	case *NtMessage:
		if m.Selector != v.Selector || len(m.Args) != len(v.Args) {
			return false
		}
		for i := range m.Args {
			equal, err := m.Args[i].Send("==", []Object{v.Args[i]})
			if err != nil {
				return false
			}
			boolVal, ok := equal.(*NtBool)
			if !ok || !boolVal.Value {
				return false
			}
		}
		return true
	case *NtString:
		return m.Selector == v.Value
	case *NtSymbol:
		return m.Selector == v.Name
	default:
		return false
	}
}

func (m *NtMessage) Class() *NtClass { return nil }

func (m *NtMessage) String() string { return m.Selector }
