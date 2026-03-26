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
	ref.Pause()

	if count != 2 {
		t.Errorf("expected 2 after pause, got %d", count)
	}

	ref.Resume()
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

func TestActorDrainMailbox(t *testing.T) {
	methods := map[string]func(self Object, args []Object) (Object, error){
		"work": func(self Object, args []Object) (Object, error) {
			return NtNilValue, nil
		},
	}
	ref := NewActorRef("Worker", methods)
	ref.Pause() // process any pending messages, then block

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

	ref.Resume()
	ref.Stop()
}
