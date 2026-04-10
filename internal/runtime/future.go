package runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// FutureResult holds the resolved value or error from an async computation.
type FutureResult struct {
	Value Object
	Err   error
}

// NtFuture represents a value that will be available asynchronously.
type NtFuture struct {
	id   uint64
	done chan struct{}
	once sync.Once
	mu   sync.RWMutex
	val  Object
	err  error
}

// NewFuture creates a new unresolved future.
func NewFuture() *NtFuture {
	return &NtFuture{
		id:   atomic.AddUint64(&futureIDCounter, 1),
		done: make(chan struct{}),
	}
}

var futureIDCounter uint64

// Resolve sets the future's value. Safe to call from any goroutine.
func (f *NtFuture) Resolve(val Object, err error) {
	f.once.Do(func() {
		f.mu.Lock()
		f.val = val
		f.err = err
		f.mu.Unlock()
		close(f.done)
	})
}

// Await blocks until the future is resolved and returns its value and error.
// Subsequent calls return the cached result without blocking.
func (f *NtFuture) Await() (Object, error) {
	<-f.done
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.val, f.err
}

// Send implements the Object interface for message passing.
func (f *NtFuture) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("future", f, sel, args, func(target string) bool {
		return supportsSelector(target, "done", "toString")
	}); handled {
		return result, err
	}

	switch sel {
	case "done":
		return NewBool(f.IsResolved()), nil
	case "toString":
		return NewString(f.String()), nil
	default:
		return nil, fmt.Errorf("future does not understand %q", sel)
	}
}

// Class implements Object. Futures have no class in the runtime.
func (f *NtFuture) Class() *NtClass { return nil }

// ID returns the stable runtime identifier for this future.
func (f *NtFuture) ID() uint64 { return f.id }

// IsResolved reports whether the future has been resolved.
func (f *NtFuture) IsResolved() bool {
	select {
	case <-f.done:
		return true
	default:
		return false
	}
}

// Value returns the resolved value, or nil if not yet resolved.
func (f *NtFuture) Value() Object {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.val
}

// Err returns the resolved error, or nil if not yet resolved or no error occurred.
func (f *NtFuture) Err() error {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.err
}

// String returns a human-readable representation of the future's state.
func (f *NtFuture) String() string {
	if f.IsResolved() {
		return "<future:resolved>"
	}
	return "<future>"
}
