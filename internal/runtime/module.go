package runtime

import "fmt"

// NtModule represents a module in the Newtalk runtime. A module holds a name
// and a dictionary of members that can be looked up via Send.
type NtModule struct {
	Name    string
	Members map[string]Object
}

// NewModule creates a new NtModule with the given name and an empty members map.
func NewModule(name string) *NtModule {
	return &NtModule{
		Name:    name,
		Members: make(map[string]Object),
	}
}

// Define adds or replaces a member in this module.
func (m *NtModule) Define(name string, val Object) {
	m.Members[name] = val
}

// Get retrieves a member by name. Returns the value and whether it was found.
func (m *NtModule) Get(name string) (Object, bool) {
	val, ok := m.Members[name]
	return val, ok
}

// Send looks up a member by selector. When args are provided and the member is
// callable (*NtBuiltinFunc or *NtBlock), it invokes the member with
// member.Send("call", args). Otherwise it returns the member as-is.
func (m *NtModule) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "name":
		if len(args) != 0 {
			return nil, fmt.Errorf("module %s.name expects exactly 0 arguments, got %d", m.Name, len(args))
		}
		return NewString(m.Name), nil
	case "className":
		if len(args) != 0 {
			return nil, fmt.Errorf("module %s.className expects exactly 0 arguments, got %d", m.Name, len(args))
		}
		return NewString(reflectionClassName(m)), nil
	case "selectors":
		if len(args) != 0 {
			return nil, fmt.Errorf("module %s.selectors expects exactly 0 arguments, got %d", m.Name, len(args))
		}
		return selectorArray(reflectionSelectorNames(m)), nil
	case "respondsTo":
		if len(args) != 1 {
			return nil, fmt.Errorf("module %s.respondsTo expects exactly 1 argument, got %d", m.Name, len(args))
		}
		target, err := selectorNameFromObject("module "+m.Name, "respondsTo", args[0])
		if err != nil {
			return nil, err
		}
		return NewBool(supportsModuleSelector(m, target)), nil
	case "perform":
		if len(args) == 0 {
			return nil, fmt.Errorf("module %s.perform expects at least 1 argument, got %d", m.Name, len(args))
		}
		target, err := selectorNameFromObject("module "+m.Name, "perform", args[0])
		if err != nil {
			return nil, err
		}
		if len(args) == 1 {
			val, ok := m.Members[target]
			if !ok {
				return nil, fmt.Errorf("module %s has no member %q", m.Name, target)
			}
			switch val.(type) {
			case *NtBuiltinFunc, *NtBlock:
				return val.Send("call", nil)
			default:
				return val, nil
			}
		}
		return m.Call(target, args[1:])
	case "performWithArguments":
		if len(args) != 2 {
			return nil, fmt.Errorf("module %s.performWithArguments expects exactly 2 arguments, got %d", m.Name, len(args))
		}
		target, err := selectorNameFromObject("module "+m.Name, "performWithArguments", args[0])
		if err != nil {
			return nil, err
		}
		targetArgs, err := selectorArgsFromObject("module "+m.Name, "performWithArguments", args[1])
		if err != nil {
			return nil, err
		}
		return m.Call(target, targetArgs)
	}

	if sel == "toString" {
		return NewString(m.String()), nil
	}
	val, ok := m.Members[sel]
	if !ok {
		return nil, fmt.Errorf("module %s has no member %q", m.Name, sel)
	}
	if len(args) > 0 {
		return val.Send("call", args)
	}
	return val, nil
}

// Call looks up a callable member by selector and invokes it with the given
// args, even when args is empty. Use this for explicit zero-arg calls like
// Module.method() as opposed to property-style access like Module.value.
func (m *NtModule) Call(sel string, args []Object) (Object, error) {
	val, ok := m.Members[sel]
	if !ok {
		return nil, fmt.Errorf("module %s has no member %q", m.Name, sel)
	}
	return val.Send("call", args)
}

// Class returns nil. Modules do not belong to a class.
func (m *NtModule) Class() *NtClass { return nil }

// String returns a string representation of the module.
func (m *NtModule) String() string {
	return fmt.Sprintf("<module %s>", m.Name)
}
