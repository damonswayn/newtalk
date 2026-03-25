package runtime

import "fmt"

type binding struct {
	value   Object
	mutable bool
}

// Env is a variable scope that holds bindings and optionally points to a parent scope.
type Env struct {
	bindings map[string]*binding
	parent   *Env
}

// NewEnv creates a new environment. Pass nil for a top-level scope.
func NewEnv(parent *Env) *Env {
	return &Env{bindings: make(map[string]*binding), parent: parent}
}

// Define creates a new binding in this scope. If mutable is false, the binding
// cannot be reassigned via Set.
func (e *Env) Define(name string, val Object, mutable bool) {
	e.bindings[name] = &binding{value: val, mutable: mutable}
}

// IsDefined reports whether a name is bound in the current scope (not parents).
func (e *Env) IsDefined(name string) bool {
	_, ok := e.bindings[name]
	return ok
}

// Get looks up a variable by name, walking the scope chain toward the root.
func (e *Env) Get(name string) (Object, error) {
	if b, ok := e.bindings[name]; ok {
		return b.value, nil
	}
	if e.parent != nil {
		return e.parent.Get(name)
	}
	return nil, fmt.Errorf("undefined variable %q", name)
}

// AllBindings returns a copy of all bindings in the current scope (not parents).
func (e *Env) AllBindings() map[string]Object {
	result := make(map[string]Object, len(e.bindings))
	for name, b := range e.bindings {
		result[name] = b.value
	}
	return result
}

// Set updates an existing mutable binding, walking the scope chain.
// Returns an error if the variable is undefined or immutable.
func (e *Env) Set(name string, val Object) error {
	if b, ok := e.bindings[name]; ok {
		if !b.mutable {
			return fmt.Errorf("cannot assign to immutable variable %q", name)
		}
		b.value = val
		return nil
	}
	if e.parent != nil {
		return e.parent.Set(name, val)
	}
	return fmt.Errorf("undefined variable %q", name)
}
