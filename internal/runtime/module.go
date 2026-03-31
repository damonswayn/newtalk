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
