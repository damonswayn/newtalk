package runtime

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func awaitFutureWithTimeout(t *testing.T, future *NtFuture) (Object, error) {
	t.Helper()

	done := make(chan struct {
		value Object
		err   error
	}, 1)

	go func() {
		value, err := future.Await()
		done <- struct {
			value Object
			err   error
		}{value: value, err: err}
	}()

	select {
	case result := <-done:
		return result.value, result.err
	case <-time.After(2 * time.Second):
		t.Fatal("timed out awaiting future")
		return nil, nil
	}
}

func TestActorRefSendAndAwait(t *testing.T) {
	methods := map[string]func(self Object, args []Object) (Object, error){
		"echo": func(self Object, args []Object) (Object, error) {
			if len(args) > 0 {
				return args[0], nil
			}
			return NtNilValue, nil
		},
	}
	ref := NewActorRef("TestActor", methods)
	future, err := ref.SendMessage("echo", []Object{NewInteger(42)})
	if err != nil {
		t.Fatal(err)
	}
	val, err := future.Await()
	if err != nil {
		t.Fatal(err)
	}
	if val.(*NtInteger).Value != 42 {
		t.Errorf("expected 42, got %v", val)
	}
	ref.Stop()
}

func TestActorRefToString(t *testing.T) {
	ref := NewActorRef("Counter", nil)
	result, err := ref.Send("toString", nil)
	if err != nil {
		t.Fatal(err)
	}
	s := result.(*NtString)
	if s.Value != "<actor:Counter>" {
		t.Errorf("expected '<actor:Counter>', got %q", s.Value)
	}
	ref.Stop()
}

func TestActorRefIDsAreUnique(t *testing.T) {
	first := NewActorRef("One", nil)
	second := NewActorRef("Two", nil)
	defer first.Stop()
	defer second.Stop()

	if first.ID() == 0 {
		t.Fatal("expected non-zero actor ID")
	}
	if first.ID() == second.ID() {
		t.Fatalf("actor IDs should be unique, both were %d", first.ID())
	}
}

func TestActorRefSequentialProcessing(t *testing.T) {
	var count int64
	methods := map[string]func(self Object, args []Object) (Object, error){
		"increment": func(self Object, args []Object) (Object, error) {
			count++
			return NewInteger(count), nil
		},
	}
	ref := NewActorRef("Counter", methods)

	var futures []*NtFuture
	for i := 0; i < 100; i++ {
		f, err := ref.SendMessage("increment", nil)
		if err != nil {
			t.Fatal(err)
		}
		futures = append(futures, f)
	}
	val, err := futures[len(futures)-1].Await()
	if err != nil {
		t.Fatal(err)
	}
	if val.(*NtInteger).Value != 100 {
		t.Errorf("expected 100, got %v", val)
	}
	ref.Stop()
}

func TestActorRefUnknownMethod(t *testing.T) {
	ref := NewActorRef("Foo", nil)
	f, err := ref.SendMessage("nonexistent", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Await()
	if err == nil {
		t.Fatal("expected error for unknown method")
	}
	ref.Stop()
}

func TestActorUnknownMethodDoesNotBreakLoop(t *testing.T) {
	methods := map[string]func(self Object, args []Object) (Object, error){
		"echo": func(self Object, args []Object) (Object, error) {
			return args[0], nil
		},
	}
	ref := NewActorRef("Foo", methods)
	defer ref.Stop()

	unknownFuture, err := ref.SendMessage("nonexistent", nil)
	if err != nil {
		t.Fatalf("SendMessage nonexistent: %v", err)
	}
	echoFuture, err := ref.SendMessage("echo", []Object{NewInteger(7)})
	if err != nil {
		t.Fatalf("SendMessage echo: %v", err)
	}

	if _, err := awaitFutureWithTimeout(t, unknownFuture); err == nil {
		t.Fatal("expected unknown method error")
	}

	value, err := awaitFutureWithTimeout(t, echoFuture)
	if err != nil {
		t.Fatalf("Await echo: %v", err)
	}
	if value.(*NtInteger).Value != 7 {
		t.Fatalf("expected 7, got %v", value)
	}
}

func TestActorPauseResume(t *testing.T) {
	var count int64
	methods := map[string]func(self Object, args []Object) (Object, error){
		"inc": func(self Object, args []Object) (Object, error) {
			count++
			return NewInteger(count), nil
		},
	}
	ref := NewActorRef("Counter", methods)

	ref.SendMessage("inc", nil)
	ref.SendMessage("inc", nil)
	if err := ref.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	if count != 2 {
		t.Errorf("expected 2 after pause, got %d", count)
	}

	if err := ref.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	f, err := ref.SendMessage("inc", nil)
	if err != nil {
		t.Fatal(err)
	}
	val, err := f.Await()
	if err != nil {
		t.Fatal(err)
	}
	if val.(*NtInteger).Value != 3 {
		t.Errorf("expected 3 after resume, got %v", val)
	}
	ref.Stop()
}

func TestActorSendAfterStopReturnsError(t *testing.T) {
	ref := NewActorRef("Stopped", nil)
	ref.Stop()

	if _, err := ref.SendMessage("work", nil); err == nil {
		t.Fatal("expected send after stop to return an error")
	}
}

func TestActorResumeWithoutPauseReturnsError(t *testing.T) {
	ref := NewActorRef("Counter", nil)
	defer ref.Stop()

	if err := ref.Resume(); err == nil {
		t.Fatal("expected resume without pause to return an error")
	}
}

func TestActorPauseTwiceReturnsError(t *testing.T) {
	ref := NewActorRef("Counter", nil)
	defer ref.Stop()

	if err := ref.Pause(); err != nil {
		t.Fatalf("first pause failed: %v", err)
	}
	if err := ref.Pause(); err == nil {
		t.Fatal("expected second pause to return an error")
	}
	if err := ref.Resume(); err != nil {
		t.Fatalf("resume failed: %v", err)
	}
}

func TestActorPauseAfterStopReturnsDeadError(t *testing.T) {
	ref := NewActorRef("Stopped", nil)
	ref.Stop()

	err := ref.Pause()
	if err == nil {
		t.Fatal("expected pause after stop to return an error")
	}
	if !strings.Contains(err.Error(), "actor Stopped is dead") {
		t.Fatalf("pause error = %q", err.Error())
	}
}

func TestActorResumeAfterStopWhilePausedReturnsDeadError(t *testing.T) {
	ref := NewActorRef("Paused", nil)
	if err := ref.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	ref.Stop()

	if ref.paused {
		t.Fatal("expected stop to clear paused state")
	}
	if ref.resumeCh != nil {
		t.Fatal("expected stop to clear resume channel")
	}

	err := ref.Resume()
	if err == nil {
		t.Fatal("expected resume on dead actor to return an error")
	}
	if !strings.Contains(err.Error(), "actor Paused is dead") {
		t.Fatalf("resume error = %q", err.Error())
	}
}

func TestActorDrainMailbox(t *testing.T) {
	methods := map[string]func(self Object, args []Object) (Object, error){
		"work": func(self Object, args []Object) (Object, error) {
			return NtNilValue, nil
		},
	}
	ref := NewActorRef("Worker", methods)
	if err := ref.Pause(); err != nil { // process any pending messages, then block
		t.Fatalf("Pause: %v", err)
	}

	// Send messages while paused — they queue in mailbox
	ref.SendMessage("work", nil)
	ref.SendMessage("work", nil)

	msgs := ref.DrainMailbox()
	if len(msgs) != 2 {
		t.Errorf("expected 2 drained messages, got %d", len(msgs))
	}
	if msgs[0].Selector != "work" {
		t.Errorf("expected 'work', got %q", msgs[0].Selector)
	}

	if err := ref.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	ref.Stop()
}

func TestActorStopTwiceIsSafe(t *testing.T) {
	ref := NewActorRef("Stopped", nil)
	ref.Stop()
	ref.Stop()
}

func TestActorMailboxCapacity(t *testing.T) {
	ref := NewActorRef("Capacity", nil)
	if cap(ref.mailbox) != 256 {
		t.Fatalf("NewActorRef mailbox capacity = %d, want 256", cap(ref.mailbox))
	}
	ref.Stop()

	refWithState := NewActorRefWithState("CapacityState", nil, NewEnv(nil))
	if cap(refWithState.mailbox) != 256 {
		t.Fatalf("NewActorRefWithState mailbox capacity = %d, want 256", cap(refWithState.mailbox))
	}
	refWithState.Stop()
}

func TestActorNewWithStateAndStartLoop(t *testing.T) {
	env := NewEnv(nil)
	env.Define("count", NewInteger(10), true)

	methods := map[string]func(self Object, args []Object) (Object, error){
		"get": func(self Object, args []Object) (Object, error) {
			val, _ := env.Get("count")
			return val, nil
		},
		"inc": func(self Object, args []Object) (Object, error) {
			val, _ := env.Get("count")
			n := val.(*NtInteger).Value
			env.Set("count", NewInteger(n+1))
			return NtNilValue, nil
		},
	}

	ref := NewActorRefWithState("Counter", methods, env)
	ref.StartLoop()

	f, err := ref.SendMessage("inc", nil)
	if err != nil {
		t.Fatalf("SendMessage inc: %v", err)
	}
	_, err = f.Await()
	if err != nil {
		t.Fatalf("Await inc: %v", err)
	}

	f2, err := ref.SendMessage("get", nil)
	if err != nil {
		t.Fatalf("SendMessage get: %v", err)
	}
	val, err := f2.Await()
	if err != nil {
		t.Fatalf("Await get: %v", err)
	}
	if val.(*NtInteger).Value != 11 {
		t.Errorf("expected 11, got %v", val)
	}
	ref.Stop()
}

func TestActorPanicMarksDeadAndResolvesCurrentAndQueuedFutures(t *testing.T) {
	methods := map[string]func(self Object, args []Object) (Object, error){
		"panic": func(self Object, args []Object) (Object, error) {
			panic("boom")
		},
		"echo": func(self Object, args []Object) (Object, error) {
			if len(args) == 0 {
				return NtNilValue, nil
			}
			return args[0], nil
		},
	}
	ref := NewActorRef("PanicActor", methods)

	panicFuture, err := ref.SendMessage("panic", nil)
	if err != nil {
		t.Fatalf("SendMessage panic: %v", err)
	}
	queuedFuture, err := ref.SendMessage("echo", []Object{NewInteger(9)})
	if err != nil {
		t.Fatalf("SendMessage echo: %v", err)
	}

	if _, err := awaitFutureWithTimeout(t, panicFuture); err == nil || !strings.Contains(err.Error(), "panicked") {
		t.Fatalf("panic future error = %v, want panic error", err)
	}
	if _, err := awaitFutureWithTimeout(t, queuedFuture); err == nil || !strings.Contains(err.Error(), "panicked") {
		t.Fatalf("queued future error = %v, want panic error", err)
	}
	if _, err := ref.SendMessage("echo", nil); err == nil || !strings.Contains(err.Error(), "panicked") {
		t.Fatalf("send after panic error = %v, want panic error", err)
	}
}

func TestActorPauseReturnsErrorAndClearsStateWhenPriorMessagePanics(t *testing.T) {
	methods := map[string]func(self Object, args []Object) (Object, error){
		"panic": func(self Object, args []Object) (Object, error) {
			panic("boom")
		},
	}
	ref := NewActorRef("PausePanic", methods)

	panicFuture, err := ref.SendMessage("panic", nil)
	if err != nil {
		t.Fatalf("SendMessage panic: %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- ref.Pause()
	}()

	var pauseErr error
	select {
	case pauseErr = <-errCh:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for pause to fail")
	}

	if pauseErr == nil || !strings.Contains(pauseErr.Error(), "panicked") {
		t.Fatalf("Pause error = %v, want panic error", pauseErr)
	}
	if ref.paused {
		t.Fatal("expected pause state to be cleared after failure")
	}
	if ref.resumeCh != nil {
		t.Fatal("expected resume channel to be cleared after failure")
	}
	if _, err := awaitFutureWithTimeout(t, panicFuture); err == nil || !strings.Contains(err.Error(), "panicked") {
		t.Fatalf("panic future error = %v, want panic error", err)
	}
}

func TestActorQueuedMessagesResolveWithDeadErrorWhenLoopStartsStopped(t *testing.T) {
	ref := NewActorRefWithState("QueuedStop", nil, NewEnv(nil))

	firstFuture, err := ref.SendMessage("first", nil)
	if err != nil {
		t.Fatalf("SendMessage first: %v", err)
	}
	secondFuture, err := ref.SendMessage("second", nil)
	if err != nil {
		t.Fatalf("SendMessage second: %v", err)
	}

	ref.Stop()
	ref.StartLoop()

	if _, err := awaitFutureWithTimeout(t, firstFuture); err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Fatalf("first future error = %v, want stopped error", err)
	}
	if _, err := awaitFutureWithTimeout(t, secondFuture); err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Fatalf("second future error = %v, want stopped error", err)
	}
}

func TestActorSendMessageReturnsNilFutureWhenActorDiesBeforeEnqueue(t *testing.T) {
	ref := NewActorRef("Locked", nil)
	ref.sendMu.Lock()

	done := make(chan struct {
		future *NtFuture
		err    error
	}, 1)
	go func() {
		future, err := ref.SendMessage("work", nil)
		done <- struct {
			future *NtFuture
			err    error
		}{future: future, err: err}
	}()

	ref.markDead(fmt.Errorf("actor Locked died before enqueue"))
	ref.sendMu.Unlock()

	select {
	case result := <-done:
		if result.err == nil {
			t.Fatal("expected SendMessage to return an error")
		}
		if result.future != nil {
			t.Fatalf("future = %v, want nil", result.future)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for SendMessage result")
	}
}

func TestActorDrainMailboxOnPausedWithQueuedMessages(t *testing.T) {
	env := NewEnv(nil)
	env.Define("count", NewInteger(0), true)

	methods := map[string]func(self Object, args []Object) (Object, error){
		"inc": func(self Object, args []Object) (Object, error) {
			val, _ := env.Get("count")
			n := val.(*NtInteger).Value
			env.Set("count", NewInteger(n+1))
			return NtNilValue, nil
		},
		"get": func(self Object, args []Object) (Object, error) {
			val, _ := env.Get("count")
			return val, nil
		},
	}

	ref := NewActorRef("Drainer", methods)

	// Process some messages first, then pause.
	f, _ := ref.SendMessage("inc", nil)
	f.Await()
	f, _ = ref.SendMessage("inc", nil)
	f.Await()
	if err := ref.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	// Queue messages while paused.
	ref.SendMessage("inc", nil)
	ref.SendMessage("inc", nil)
	ref.SendMessage("inc", nil)

	// Drain should pull all queued messages.
	drained := ref.DrainMailbox()
	if len(drained) != 3 {
		t.Errorf("expected 3 drained messages, got %d", len(drained))
	}
	for i, msg := range drained {
		if msg.Selector != "inc" {
			t.Errorf("drained[%d]: expected 'inc', got %q", i, msg.Selector)
		}
	}

	// Count should still be 2 because drained messages were not processed.
	if err := ref.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	f, _ = ref.SendMessage("get", nil)
	val, _ := f.Await()
	if val.(*NtInteger).Value != 2 {
		t.Errorf("expected count=2 after draining, got %v", val)
	}
	ref.Stop()
}

func TestActorClassReturnsNil(t *testing.T) {
	ref := NewActorRef("Test", nil)
	if ref.Class() != nil {
		t.Error("expected nil class")
	}
	ref.Stop()
}

func TestActorClearPauseOnlyClearsMatchingChannel(t *testing.T) {
	resumeCh := make(chan struct{})
	ref := &NtActorRef{
		paused:   true,
		resumeCh: resumeCh,
	}

	ref.clearPause(make(chan struct{}))
	if !ref.paused {
		t.Fatal("expected mismatched clearPause to preserve paused state")
	}
	if ref.resumeCh != resumeCh {
		t.Fatal("expected mismatched clearPause to preserve resume channel")
	}

	ref.clearPause(resumeCh)
	if ref.paused {
		t.Fatal("expected matching clearPause to clear paused state")
	}
	if ref.resumeCh != nil {
		t.Fatal("expected matching clearPause to clear resume channel")
	}
}

func TestActorMarkDeadPreservesFirstErrorAndClearsPauseState(t *testing.T) {
	resumeCh := make(chan struct{})
	ref := &NtActorRef{
		name:     "DeadActor",
		deadCh:   make(chan struct{}),
		paused:   true,
		resumeCh: resumeCh,
	}

	ref.markDead(fmt.Errorf("first"))

	select {
	case <-resumeCh:
	default:
		t.Fatal("expected markDead to close resume channel")
	}
	select {
	case <-ref.deadCh:
	default:
		t.Fatal("expected markDead to close deadCh")
	}
	if atomic.LoadInt32(&ref.dead) != 1 {
		t.Fatalf("dead flag = %d, want 1", atomic.LoadInt32(&ref.dead))
	}
	if ref.paused {
		t.Fatal("expected markDead to clear paused state")
	}
	if ref.resumeCh != nil {
		t.Fatal("expected markDead to clear resume channel")
	}
	if err := ref.deadError(); err == nil || !strings.Contains(err.Error(), "first") {
		t.Fatalf("dead error = %v, want first error", err)
	}

	ref.markDead(fmt.Errorf("second"))
	if err := ref.deadError(); err == nil || !strings.Contains(err.Error(), "first") {
		t.Fatalf("dead error after second mark = %v, want first error preserved", err)
	}
}

func TestActorDeadErrorWithoutStoredError(t *testing.T) {
	ref := &NtActorRef{name: "Nameless"}
	err := ref.deadError()
	if err == nil {
		t.Fatal("expected deadError to return an error")
	}
	if got := err.Error(); got != "actor Nameless is dead" {
		t.Fatalf("deadError = %q", got)
	}
}

func TestActorResolveWithDeadError(t *testing.T) {
	ref := &NtActorRef{
		name:   "Resolver",
		deadCh: make(chan struct{}),
	}
	ref.markDead(fmt.Errorf("boom"))

	future := NewFuture()
	ref.resolveWithDeadError(ActorMessage{Reply: future})

	if _, err := awaitFutureWithTimeout(t, future); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("future error = %v, want dead error", err)
	}

	ref.resolveWithDeadError(ActorMessage{})
}

func TestActorName(t *testing.T) {
	ref := NewActorRef("MyActor", nil)
	if ref.Name() != "MyActor" {
		t.Errorf("expected 'MyActor', got %q", ref.Name())
	}
	ref.Stop()
}

func TestActorStringRepresentation(t *testing.T) {
	ref := NewActorRef("Greeter", nil)
	if ref.String() != "<actor:Greeter>" {
		t.Errorf("expected '<actor:Greeter>', got %q", ref.String())
	}
	ref.Stop()
}

func TestActorNewWithStateNilMethods(t *testing.T) {
	env := NewEnv(nil)
	ref := NewActorRefWithState("Empty", nil, env)
	ref.StartLoop()

	f, err := ref.SendMessage("anything", nil)
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	_, err = f.Await()
	if err == nil {
		t.Error("expected error for unknown method on actor created with nil methods")
	}
	ref.Stop()
}

func TestActorPauseResumeFullCycle(t *testing.T) {
	env := NewEnv(nil)
	env.Define("state", NewString("initial"), true)

	methods := map[string]func(self Object, args []Object) (Object, error){
		"set": func(self Object, args []Object) (Object, error) {
			if len(args) > 0 {
				env.Set("state", args[0])
			}
			return NtNilValue, nil
		},
		"get": func(self Object, args []Object) (Object, error) {
			val, _ := env.Get("state")
			return val, nil
		},
	}

	ref := NewActorRef("StateMachine", methods)

	// Set state, pause, read state, drain, resume.
	f, _ := ref.SendMessage("set", []Object{NewString("running")})
	f.Await()
	if err := ref.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	// Read state while paused (via env directly).
	val, _ := env.Get("state")
	if val.(*NtString).Value != "running" {
		t.Errorf("expected 'running', got %v", val)
	}

	// Queue a message, drain it.
	ref.SendMessage("set", []Object{NewString("should-not-apply")})
	drained := ref.DrainMailbox()
	if len(drained) != 1 {
		t.Errorf("expected 1 drained message, got %d", len(drained))
	}

	// Resume and verify state didn't change from the drained message.
	if err := ref.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}
	f, _ = ref.SendMessage("get", nil)
	result, _ := f.Await()
	if result.(*NtString).Value != "running" {
		t.Errorf("expected state to remain 'running', got %v", result)
	}
	ref.Stop()
}
