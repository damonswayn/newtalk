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
