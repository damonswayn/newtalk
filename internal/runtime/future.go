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
	ch       chan FutureResult
	once     sync.Once
	val      Object
	err      error
	resolved int32 // atomic
}

// NewFuture creates a new unresolved future.
func NewFuture() *NtFuture {
	return &NtFuture{ch: make(chan FutureResult, 1)}
}

// Resolve sets the future's value. Safe to call from any goroutine.
func (f *NtFuture) Resolve(val Object, err error) {
	f.ch <- FutureResult{Value: val, Err: err}
}

// Await blocks until the future is resolved and returns its value and error.
// Subsequent calls return the cached result without blocking.
func (f *NtFuture) Await() (Object, error) {
	f.once.Do(func() {
		r := <-f.ch
		f.val = r.Value
		f.err = r.Err
		atomic.StoreInt32(&f.resolved, 1)
	})
	return f.val, f.err
}

// Send implements the Object interface for message passing.
func (f *NtFuture) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "done":
		return NewBool(atomic.LoadInt32(&f.resolved) == 1), nil
	case "toString":
		return NewString(f.String()), nil
	default:
		return nil, fmt.Errorf("future does not understand %q", sel)
	}
}

// Class implements Object. Futures have no class in the runtime.
func (f *NtFuture) Class() *NtClass { return nil }

// IsResolved reports whether the future has been resolved.
func (f *NtFuture) IsResolved() bool {
	return atomic.LoadInt32(&f.resolved) == 1
}

// Value returns the resolved value, or nil if not yet resolved.
func (f *NtFuture) Value() Object {
	return f.val
}

// Err returns the resolved error, or nil if not yet resolved or no error occurred.
func (f *NtFuture) Err() error {
	return f.err
}

// String returns a human-readable representation of the future's state.
func (f *NtFuture) String() string {
	if atomic.LoadInt32(&f.resolved) == 1 {
		return "<future:resolved>"
	}
	return "<future>"
}
