package runtime

import "fmt"

// NtTrait represents a trait — a collection of provided methods that can be
// mixed into classes, and required method selectors that the class must define.
// Traits implement Object minimally so they can be stored in environments.
type NtTrait struct {
	Name            string
	ProvidedMethods map[string]*NtMethod
	RequiredMethods []string
}

func (t *NtTrait) Send(sel string, args []Object) (Object, error) {
	if sel == "toString" {
		return NewString(t.String()), nil
	}
	return nil, fmt.Errorf("trait %s is not callable", t.Name)
}

func (t *NtTrait) Class() *NtClass { return nil }
func (t *NtTrait) String() string  { return "<trait " + t.Name + ">" }

// NtMethod represents a method that can be invoked on an object.
// The Fn closure captures its defining environment via Go closure semantics.
type NtMethod struct {
	Name   string
	Source string
	Fn     func(self Object, args []Object) (Object, error)
}

// NtClass represents a class in the Newtalk runtime. It holds an instance-side
// method table, an optional superclass for inheritance, and an optional metaclass
// that holds class-side methods.
type NtClass struct {
	Name       string
	Superclass *NtClass
	MetaClass  *NtClass
	Methods    map[string]*NtMethod
	Traits     []string
}

// NewClass creates a new NtClass with initialized method table.
func NewClass(name string, super *NtClass, meta *NtClass) *NtClass {
	return &NtClass{
		Name:       name,
		Superclass: super,
		Methods:    make(map[string]*NtMethod),
		MetaClass:  meta,
	}
}

// Define adds a method to this class's method table.
func (c *NtClass) Define(selector string, method *NtMethod) {
	c.Methods[selector] = method
}

// Lookup searches for a method by selector, first in this class's method table,
// then walking up the superclass chain. Returns the method and whether it was found.
func (c *NtClass) Lookup(selector string) (*NtMethod, bool) {
	if m, ok := c.Methods[selector]; ok {
		return m, true
	}
	if c.Superclass != nil {
		return c.Superclass.Lookup(selector)
	}
	return nil, false
}

// Send dispatches a message to this class object. Class-side messages are looked
// up in the metaclass.
func (c *NtClass) Send(sel string, args []Object) (Object, error) {
	if sel == "toString" {
		return NewString(c.String()), nil
	}
	if c.MetaClass == nil {
		return nil, fmt.Errorf("%s does not understand %q", c.Name, sel)
	}
	m, ok := c.MetaClass.Lookup(sel)
	if !ok {
		return nil, fmt.Errorf("%s does not understand %q", c.Name, sel)
	}
	return m.Fn(c, args)
}

// Class returns the metaclass of this class.
func (c *NtClass) Class() *NtClass {
	return c.MetaClass
}

// String returns the class name.
func (c *NtClass) String() string {
	return c.Name
}

// NtInstance represents an instance of a Newtalk class.
type NtInstance struct {
	Cls    *NtClass
	Fields map[string]Object
}

// NewInstance creates a new instance of the given class with an empty fields map.
func NewInstance(cls *NtClass) *NtInstance {
	return &NtInstance{
		Cls:    cls,
		Fields: make(map[string]Object),
	}
}

// Send dispatches a message to this instance. It checks the class method
// table (walking the inheritance chain), falls back to field access, then
// tries doesNotUnderstand before returning an error.
func (inst *NtInstance) Send(sel string, args []Object) (Object, error) {
	m, ok := inst.Cls.Lookup(sel)
	if ok {
		return m.Fn(inst, args)
	}

	if val, found := inst.Fields[sel]; found {
		return val, nil
	}

	// doesNotUnderstand fallback: pass selector as first arg, then original args.
	if sel != "doesNotUnderstand" {
		dnu, ok := inst.Cls.Lookup("doesNotUnderstand")
		if ok {
			dnuArgs := make([]Object, 0, len(args)+1)
			dnuArgs = append(dnuArgs, NewString(sel))
			dnuArgs = append(dnuArgs, args...)
			return dnu.Fn(inst, dnuArgs)
		}
	}

	// Built-in toString as a last resort when no user-defined method exists.
	if sel == "toString" {
		return NewString(inst.String()), nil
	}

	return nil, fmt.Errorf("%s does not understand %q", inst.Cls.Name, sel)
}

// Class returns the class of this instance.
func (inst *NtInstance) Class() *NtClass {
	return inst.Cls
}

// String returns a string representation of the instance.
func (inst *NtInstance) String() string {
	return fmt.Sprintf("<%s instance>", inst.Cls.Name)
}
