package runtime

import (
	"testing"
)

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
