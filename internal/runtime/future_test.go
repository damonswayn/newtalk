package runtime

import (
	"errors"
	"sync"
	"testing"
	"time"
)

func TestFutureAwaitReturnsValue(t *testing.T) {
	f := NewFuture()
	go f.Resolve(NewInteger(42), nil)

	val, err := f.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	intVal, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if intVal.Value != 42 {
		t.Errorf("expected 42, got %d", intVal.Value)
	}
}

func TestFutureAwaitReturnsError(t *testing.T) {
	f := NewFuture()
	sentinel := errors.New("computation failed")
	go f.Resolve(nil, sentinel)

	val, err := f.Await()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
	if val != nil {
		t.Errorf("expected nil value, got %v", val)
	}
}

func TestFutureDoneBeforeResolve(t *testing.T) {
	f := NewFuture()

	result, err := f.Send("done", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolVal, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if boolVal.Value {
		t.Error("expected done to be false before resolution")
	}
}

func TestFutureDoneAfterResolve(t *testing.T) {
	f := NewFuture()
	f.Resolve(NewInteger(1), nil)

	result, err := f.Send("done", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	boolVal, ok := result.(*NtBool)
	if !ok {
		t.Fatalf("expected *NtBool, got %T", result)
	}
	if !boolVal.Value {
		t.Error("expected done to be true after resolution")
	}
}

func TestFutureResolveIsIdempotent(t *testing.T) {
	f := NewFuture()
	f.Resolve(NewInteger(1), nil)

	done := make(chan struct{})
	go func() {
		f.Resolve(NewInteger(2), nil)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("second resolve blocked")
	}

	val, err := f.Await()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	intVal, ok := val.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger, got %T", val)
	}
	if intVal.Value != 1 {
		t.Fatalf("expected first resolved value to win, got %d", intVal.Value)
	}
}

func TestFutureToString(t *testing.T) {
	f := NewFuture()

	result, err := f.Send("toString", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	strVal, ok := result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", result)
	}
	if strVal.Value != "<future>" {
		t.Errorf("expected \"<future>\", got %q", strVal.Value)
	}

	f.Resolve(NewInteger(1), nil)
	f.Await()

	result, err = f.Send("toString", nil)
	if err != nil {
		t.Fatalf("unexpected error after resolve: %v", err)
	}
	strVal, ok = result.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString after resolve, got %T", result)
	}
	if strVal.Value != "<future:resolved>" {
		t.Errorf("expected \"<future:resolved>\", got %q", strVal.Value)
	}
}

func TestFutureConcurrentAwait(t *testing.T) {
	f := NewFuture()
	go f.Resolve(NewInteger(99), nil)

	const goroutines = 10
	results := make([]Object, goroutines)
	errs := make([]error, goroutines)
	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			results[i], errs[i] = f.Await()
		}()
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Errorf("goroutine %d got unexpected error: %v", i, err)
		}
	}
	for i, val := range results {
		intVal, ok := val.(*NtInteger)
		if !ok {
			t.Errorf("goroutine %d: expected *NtInteger, got %T", i, val)
			continue
		}
		if intVal.Value != 99 {
			t.Errorf("goroutine %d: expected 99, got %d", i, intVal.Value)
		}
	}
}

func TestFutureIDsAreUnique(t *testing.T) {
	first := NewFuture()
	second := NewFuture()

	if first.ID() == 0 {
		t.Fatal("expected non-zero future ID")
	}
	if first.ID() == second.ID() {
		t.Fatalf("future IDs should be unique, both were %d", first.ID())
	}
}
