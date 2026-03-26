package runtime

import (
	"fmt"
	"sync/atomic"
)

// ActorMessage is a message queued in an actor's mailbox.
// Fields are exported so serializers can read selector and arguments.
type ActorMessage struct {
	Selector string
	Args     []Object
	Reply    *NtFuture
}

// NtActorRef is a reference to an actor. Messages are sent to its mailbox
// and processed sequentially by a background goroutine.
type NtActorRef struct {
	name     string
	mailbox  chan ActorMessage
	methods  map[string]func(self Object, args []Object) (Object, error)
	dead     int32
	deadCh   chan struct{}
	deadErr  error
	Env      *Env
	resumeCh chan struct{} // closed to signal resume after pause
}

// NewActorRef creates a new actor with the given name and method table, then
// starts its message-processing loop in a goroutine.
func NewActorRef(name string, methods map[string]func(self Object, args []Object) (Object, error)) *NtActorRef {
	if methods == nil {
		methods = make(map[string]func(self Object, args []Object) (Object, error))
	}
	ref := &NtActorRef{
		name:    name,
		mailbox: make(chan ActorMessage, 256),
		methods: methods,
		deadCh:  make(chan struct{}),
	}
	go ref.loop()
	return ref
}

// NewActorRefWithState creates an actor with the given name, method table, and
// environment but does not start the processing loop. The caller can enqueue
// messages first and then call StartLoop to begin processing.
func NewActorRefWithState(name string, methods map[string]func(self Object, args []Object) (Object, error), env *Env) *NtActorRef {
	if methods == nil {
		methods = make(map[string]func(self Object, args []Object) (Object, error))
	}
	ref := &NtActorRef{
		name:    name,
		mailbox: make(chan ActorMessage, 256),
		methods: methods,
		deadCh:  make(chan struct{}),
		Env:     env,
	}
	return ref
}

// StartLoop starts the actor's message-processing goroutine. Use this after
// NewActorRefWithState once any pre-queued messages are in place.
func (ref *NtActorRef) StartLoop() {
	go ref.loop()
}

func (ref *NtActorRef) loop() {
	defer func() {
		if r := recover(); r != nil {
			ref.deadErr = fmt.Errorf("actor %s panicked: %v", ref.name, r)
			atomic.StoreInt32(&ref.dead, 1)
			close(ref.deadCh)
			ref.drainWithError()
		}
	}()

	for msg := range ref.mailbox {
		if msg.Selector == "__pause__" {
			msg.Reply.Resolve(NtNilValue, nil)
			<-ref.resumeCh // block until resumed
			continue
		}

		method, ok := ref.methods[msg.Selector]
		if !ok {
			msg.Reply.Resolve(nil, fmt.Errorf("actor %s does not understand %q", ref.name, msg.Selector))
			continue
		}
		result, err := method(ref, msg.Args)
		msg.Reply.Resolve(result, err)
	}
}

// drainWithError resolves all remaining mailbox messages with the actor's dead error.
// Called internally when the actor panics.
func (ref *NtActorRef) drainWithError() {
	for {
		select {
		case msg := <-ref.mailbox:
			msg.Reply.Resolve(nil, fmt.Errorf("actor %s is dead: %v", ref.name, ref.deadErr))
		default:
			return
		}
	}
}

// DrainMailbox removes and returns all messages currently queued in the
// mailbox without processing them. Intended for use while the actor is paused.
func (ref *NtActorRef) DrainMailbox() []ActorMessage {
	var messages []ActorMessage
	for {
		select {
		case msg := <-ref.mailbox:
			messages = append(messages, msg)
		default:
			return messages
		}
	}
}

// Pause enqueues a pause sentinel and blocks until the actor processes all
// prior messages and enters its paused state.
func (ref *NtActorRef) Pause() {
	ref.resumeCh = make(chan struct{})
	future := NewFuture()
	ref.mailbox <- ActorMessage{Selector: "__pause__", Reply: future}
	future.Await() // blocks until the actor hits the pause point
}

// Resume unblocks a paused actor, allowing it to continue processing messages.
func (ref *NtActorRef) Resume() {
	close(ref.resumeCh)
}

// SendMessage enqueues a message on the actor's mailbox and returns a future
// that will be resolved when the actor processes it. Returns an error
// immediately if the actor is already dead.
func (ref *NtActorRef) SendMessage(selector string, args []Object) (*NtFuture, error) {
	if atomic.LoadInt32(&ref.dead) == 1 {
		return nil, fmt.Errorf("actor %s is dead: %v", ref.name, ref.deadErr)
	}
	future := NewFuture()
	msg := ActorMessage{Selector: selector, Args: args, Reply: future}
	select {
	case ref.mailbox <- msg:
		return future, nil
	case <-ref.deadCh:
		return nil, fmt.Errorf("actor %s is dead: %v", ref.name, ref.deadErr)
	}
}

// Stop closes the actor's mailbox, causing the loop goroutine to exit after
// draining any remaining messages.
func (ref *NtActorRef) Stop() {
	close(ref.mailbox)
}

// Send implements the Object interface.
func (ref *NtActorRef) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "toString":
		return NewString(ref.String()), nil
	default:
		return ref.SendMessage(sel, args)
	}
}

// Class implements Object. Actors have no class in the runtime.
func (ref *NtActorRef) Class() *NtClass { return nil }

// Name returns the actor's name.
func (ref *NtActorRef) Name() string {
	return ref.name
}

// String returns a human-readable representation of the actor reference.
func (ref *NtActorRef) String() string {
	return fmt.Sprintf("<actor:%s>", ref.name)
}
