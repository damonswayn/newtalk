package runtime

import (
	"fmt"
	"sort"
	"strings"
)

// NtTrait represents a trait — a collection of provided methods that can be
// mixed into classes, and required method selectors that the class must define.
// Traits implement Object minimally so they can be stored in environments.
type NtTrait struct {
	Name            string
	ProvidedMethods map[string]*NtMethod
	RequiredMethods []string
}

func (t *NtTrait) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("trait "+t.Name, t, sel, args, func(target string) bool {
		return supportsSelector(target, "toString")
	}); handled {
		return result, err
	}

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
	Name       string
	Source     string
	ParamCount int
	Builtins   *Builtins
	Fn         func(self Object, args []Object) (Object, error)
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
	Protocols  []string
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
	if result, handled, err := handleReflectionSend(c.Name, c, sel, args, func(target string) bool {
		return supportsClassObjectSelector(c, target)
	}); handled {
		return result, err
	}

	switch sel {
	case "name":
		if len(args) != 0 {
			return nil, fmt.Errorf("%s.name expects exactly 0 arguments, got %d", c.Name, len(args))
		}
		return NewString(c.Name), nil
	case "superclass":
		if len(args) != 0 {
			return nil, fmt.Errorf("%s.superclass expects exactly 0 arguments, got %d", c.Name, len(args))
		}
		if c.Superclass == nil {
			return NtNilValue, nil
		}
		return c.Superclass, nil
	case "instanceSelectors":
		if len(args) != 0 {
			return nil, fmt.Errorf("%s.instanceSelectors expects exactly 0 arguments, got %d", c.Name, len(args))
		}
		return selectorArray(instanceSelectorNames(c)), nil
	case "classSelectors":
		if len(args) != 0 {
			return nil, fmt.Errorf("%s.classSelectors expects exactly 0 arguments, got %d", c.Name, len(args))
		}
		return selectorArray(classSelectorNames(c)), nil
	case "protocols":
		if len(args) != 0 {
			return nil, fmt.Errorf("%s.protocols expects exactly 0 arguments, got %d", c.Name, len(args))
		}
		return stringArray(c.Protocols), nil
	case "methodSource":
		if len(args) != 1 {
			return nil, fmt.Errorf("%s.methodSource expects exactly 1 argument, got %d", c.Name, len(args))
		}
		selector, err := selectorNameFromObject(c.Name, "methodSource", args[0])
		if err != nil {
			return nil, err
		}
		method, ok := c.Lookup(selector)
		return methodSourceValue(method, ok), nil
	case "classMethodSource":
		if len(args) != 1 {
			return nil, fmt.Errorf("%s.classMethodSource expects exactly 1 argument, got %d", c.Name, len(args))
		}
		selector, err := selectorNameFromObject(c.Name, "classMethodSource", args[0])
		if err != nil {
			return nil, err
		}
		if c.MetaClass == nil {
			return NtNilValue, nil
		}
		method, ok := c.MetaClass.Lookup(selector)
		return methodSourceValue(method, ok), nil
	case "defines":
		if len(args) != 1 {
			return nil, fmt.Errorf("%s.defines expects exactly 1 argument, got %d", c.Name, len(args))
		}
		selector, err := selectorNameFromObject(c.Name, "defines", args[0])
		if err != nil {
			return nil, err
		}
		_, ok := c.Methods[selector]
		return NewBool(ok), nil
	case "definesClass":
		if len(args) != 1 {
			return nil, fmt.Errorf("%s.definesClass expects exactly 1 argument, got %d", c.Name, len(args))
		}
		selector, err := selectorNameFromObject(c.Name, "definesClass", args[0])
		if err != nil {
			return nil, err
		}
		if c.MetaClass == nil {
			return NtFalse, nil
		}
		_, ok := c.MetaClass.Methods[selector]
		return NewBool(ok), nil
	case "toString":
		return NewString(c.String()), nil
	}
	if c.MetaClass == nil {
		return nil, fmt.Errorf("%s does not understand %q", c.Name, sel)
	}
	m, ok := c.MetaClass.Lookup(sel)
	if !ok {
		if sel != "doesNotUnderstand" {
			dnu, ok := lookupDoesNotUnderstand(c.MetaClass)
			if ok {
				return dnu.Fn(c, doesNotUnderstandArgs(dnu, sel, args))
			}
		}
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
	if result, handled, err := handleReflectionSend(inst.Cls.Name, inst, sel, args, func(target string) bool {
		return supportsInstanceSelector(inst, target)
	}); handled {
		return result, err
	}

	m, ok := inst.Cls.Lookup(sel)
	if ok {
		return m.Fn(inst, args)
	}

	if val, found := inst.Fields[sel]; found {
		return val, nil
	}

	// doesNotUnderstand fallback: pass a Message for modern handlers, but
	// preserve the legacy selector-plus-args calling convention for
	// multi-argument handlers.
	if sel != "doesNotUnderstand" {
		dnu, ok := lookupDoesNotUnderstand(inst.Cls)
		if ok {
			return dnu.Fn(inst, doesNotUnderstandArgs(dnu, sel, args))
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

func doesNotUnderstandArgs(dnu *NtMethod, selector string, args []Object) []Object {
	if dnu != nil && dnu.ParamCount > 1 {
		dnuArgs := make([]Object, 0, len(args)+1)
		dnuArgs = append(dnuArgs, normalizeBuiltins(dnu.Builtins).NewString(selector))
		dnuArgs = append(dnuArgs, args...)
		return dnuArgs
	}
	return []Object{normalizeBuiltins(dnu.Builtins).NewMessage(selector, args)}
}

func lookupDoesNotUnderstand(class *NtClass) (*NtMethod, bool) {
	if class == nil {
		return nil, false
	}
	if method, ok := class.Lookup("doesNotUnderstand"); ok {
		return method, true
	}
	return lookupMethodWithPrefix(class, "doesNotUnderstand:")
}

func lookupMethodWithPrefix(class *NtClass, prefix string) (*NtMethod, bool) {
	for current := class; current != nil; current = current.Superclass {
		names := make([]string, 0, len(current.Methods))
		for selector := range current.Methods {
			if strings.HasPrefix(selector, prefix) {
				names = append(names, selector)
			}
		}
		if len(names) == 0 {
			continue
		}
		sort.Strings(names)
		return current.Methods[names[0]], true
	}
	return nil, false
}

// String returns a string representation of the instance.
func (inst *NtInstance) String() string {
	return fmt.Sprintf("<%s instance>", inst.Cls.Name)
}
