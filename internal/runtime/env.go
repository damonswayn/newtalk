package runtime

import (
	"fmt"
	"sync"
)

type binding struct {
	value   Object
	mutable bool
}

// Env is a variable scope that holds bindings and optionally points to a parent scope.
// It is safe for concurrent use.
type Env struct {
	mu       sync.RWMutex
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
	e.mu.Lock()
	defer e.mu.Unlock()
	e.bindings[name] = &binding{value: val, mutable: mutable}
}

// IsDefined reports whether a name is bound in the current scope (not parents).
func (e *Env) IsDefined(name string) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	_, ok := e.bindings[name]
	return ok
}

// Get looks up a variable by name, walking the scope chain toward the root.
// Each scope's mutex is held only while its own bindings map is read; because
// parent pointers are immutable after construction, iterating the chain
// without holding ancestor locks is safe.
func (e *Env) Get(name string) (Object, error) {
	for current := e; current != nil; current = current.parent {
		current.mu.RLock()
		b, ok := current.bindings[name]
		var val Object
		if ok {
			val = b.value
		}
		current.mu.RUnlock()
		if ok {
			return val, nil
		}
	}
	return nil, fmt.Errorf("undefined variable %q", name)
}

// AllBindings returns a copy of all bindings in the current scope (not parents).
func (e *Env) AllBindings() map[string]Object {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make(map[string]Object, len(e.bindings))
	for name, b := range e.bindings {
		result[name] = b.value
	}
	return result
}

// ExportedBinding holds a single binding extracted from an Env for serialization.
type ExportedBinding struct {
	Name    string
	Value   Object
	Mutable bool
}

// ExportBindings returns all bindings in the current scope (not parents) with
// their mutability information. Intended for image persistence.
func (e *Env) ExportBindings() []ExportedBinding {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make([]ExportedBinding, 0, len(e.bindings))
	for name, b := range e.bindings {
		result = append(result, ExportedBinding{Name: name, Value: b.value, Mutable: b.mutable})
	}
	return result
}

// Set updates an existing mutable binding, walking the scope chain.
// Returns an error if the variable is undefined or immutable. Each scope's
// mutex is held only while its own bindings map is inspected or mutated;
// because parent pointers are immutable after construction, iterating the
// chain without holding ancestor locks is safe.
func (e *Env) Set(name string, val Object) error {
	for current := e; current != nil; current = current.parent {
		current.mu.Lock()
		b, ok := current.bindings[name]
		if ok {
			if !b.mutable {
				current.mu.Unlock()
				return fmt.Errorf("cannot assign to immutable variable %q", name)
			}
			b.value = val
			current.mu.Unlock()
			return nil
		}
		current.mu.Unlock()
	}
	return fmt.Errorf("undefined variable %q", name)
}
