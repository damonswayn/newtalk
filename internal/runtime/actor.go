package runtime

import (
	"fmt"
	"sync/atomic"
)

type actorMessage struct {
	selector string
	args     []Object
	reply    *NtFuture
}

// NtActorRef is a reference to an actor. Messages are sent to its mailbox
// and processed sequentially by a background goroutine.
type NtActorRef struct {
	name    string
	mailbox chan actorMessage
	methods map[string]func(self Object, args []Object) (Object, error)
	dead    int32
	deadCh  chan struct{}
	deadErr error
	Env     *Env
}

// NewActorRef creates a new actor with the given name and method table, then
// starts its message-processing loop in a goroutine.
func NewActorRef(name string, methods map[string]func(self Object, args []Object) (Object, error)) *NtActorRef {
	if methods == nil {
		methods = make(map[string]func(self Object, args []Object) (Object, error))
	}
	ref := &NtActorRef{
		name:    name,
		mailbox: make(chan actorMessage, 256),
		methods: methods,
		deadCh:  make(chan struct{}),
	}
	go ref.loop()
	return ref
}

func (ref *NtActorRef) loop() {
	defer func() {
		if r := recover(); r != nil {
			ref.deadErr = fmt.Errorf("actor %s panicked: %v", ref.name, r)
			atomic.StoreInt32(&ref.dead, 1)
			close(ref.deadCh)
			ref.drainMailbox()
		}
	}()

	for msg := range ref.mailbox {
		method, ok := ref.methods[msg.selector]
		if !ok {
			msg.reply.Resolve(nil, fmt.Errorf("actor %s does not understand %q", ref.name, msg.selector))
			continue
		}
		result, err := method(ref, msg.args)
		msg.reply.Resolve(result, err)
	}
}

func (ref *NtActorRef) drainMailbox() {
	for {
		select {
		case msg := <-ref.mailbox:
			msg.reply.Resolve(nil, fmt.Errorf("actor %s is dead: %v", ref.name, ref.deadErr))
		default:
			return
		}
	}
}

// SendMessage enqueues a message on the actor's mailbox and returns a future
// that will be resolved when the actor processes it. Returns an error
// immediately if the actor is already dead.
func (ref *NtActorRef) SendMessage(selector string, args []Object) (*NtFuture, error) {
	if atomic.LoadInt32(&ref.dead) == 1 {
		return nil, fmt.Errorf("actor %s is dead: %v", ref.name, ref.deadErr)
	}
	future := NewFuture()
	msg := actorMessage{selector: selector, args: args, reply: future}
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
