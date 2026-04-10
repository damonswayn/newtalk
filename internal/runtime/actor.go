package runtime

import (
	"fmt"
	"sync"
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
	id       uint64
	name     string
	mailbox  chan ActorMessage
	methods  map[string]func(self Object, args []Object) (Object, error)
	dead     int32
	deadOnce sync.Once
	deadCh   chan struct{}
	deadErr  error
	Env      *Env
	sendMu   sync.RWMutex
	stateMu  sync.Mutex
	paused   bool
	resumeCh chan struct{} // closed to signal resume after pause
}

// NewActorRef creates a new actor with the given name and method table, then
// starts its message-processing loop in a goroutine.
func NewActorRef(name string, methods map[string]func(self Object, args []Object) (Object, error)) *NtActorRef {
	if methods == nil {
		methods = make(map[string]func(self Object, args []Object) (Object, error))
	}
	ref := &NtActorRef{
		id:      atomic.AddUint64(&actorIDCounter, 1),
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
		id:      atomic.AddUint64(&actorIDCounter, 1),
		name:    name,
		mailbox: make(chan ActorMessage, 256),
		methods: methods,
		deadCh:  make(chan struct{}),
		Env:     env,
	}
	return ref
}

var actorIDCounter uint64

// StartLoop starts the actor's message-processing goroutine. Use this after
// NewActorRefWithState once any pre-queued messages are in place.
func (ref *NtActorRef) StartLoop() {
	go ref.loop()
}

func (ref *NtActorRef) loop() {
	var current *ActorMessage

	defer func() {
		if r := recover(); r != nil {
			ref.markDead(fmt.Errorf("actor %s panicked: %v", ref.name, r))
			if current != nil {
				ref.resolveWithDeadError(*current)
			}
			ref.drainWithError()
		}
	}()

	for {
		msg, ok := <-ref.mailbox
		if !ok {
			ref.drainWithError()
			return
		}
		current = &msg

		if atomic.LoadInt32(&ref.dead) == 1 {
			ref.resolveWithDeadError(msg)
			ref.drainWithError()
			return
		}

		if msg.Selector == "__pause__" {
			msg.Reply.Resolve(NtNilValue, nil)
			ref.stateMu.Lock()
			resumeCh := ref.resumeCh
			ref.stateMu.Unlock()
			if resumeCh != nil {
				<-resumeCh
			}
			if atomic.LoadInt32(&ref.dead) == 1 {
				ref.drainWithError()
				return
			}
			current = nil
			continue
		}

		method, ok := ref.methods[msg.Selector]
		if !ok {
			msg.Reply.Resolve(nil, fmt.Errorf("actor %s does not understand %q", ref.name, msg.Selector))
			current = nil
			continue
		}
		result, err := method(ref, msg.Args)
		msg.Reply.Resolve(result, err)
		current = nil
	}
}

// drainWithError resolves all remaining mailbox messages with the actor's dead error.
// Called internally when the actor panics.
func (ref *NtActorRef) drainWithError() {
	for {
		select {
		case msg, ok := <-ref.mailbox:
			if !ok {
				return
			}
			ref.resolveWithDeadError(msg)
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
func (ref *NtActorRef) Pause() error {
	if atomic.LoadInt32(&ref.dead) == 1 {
		return ref.deadError()
	}

	ref.stateMu.Lock()
	if ref.paused {
		ref.stateMu.Unlock()
		return fmt.Errorf("actor %s is already paused", ref.name)
	}
	resumeCh := make(chan struct{})
	ref.paused = true
	ref.resumeCh = resumeCh
	ref.stateMu.Unlock()

	future := NewFuture()
	if err := ref.enqueueMessage(ActorMessage{Selector: "__pause__", Reply: future}); err != nil {
		ref.clearPause(resumeCh)
		return err
	}

	if _, err := future.Await(); err != nil {
		ref.clearPause(resumeCh)
		return err
	}

	return nil
}

// Resume unblocks a paused actor, allowing it to continue processing messages.
func (ref *NtActorRef) Resume() error {
	if atomic.LoadInt32(&ref.dead) == 1 {
		return ref.deadError()
	}

	ref.stateMu.Lock()
	if !ref.paused || ref.resumeCh == nil {
		ref.stateMu.Unlock()
		return fmt.Errorf("actor %s is not paused", ref.name)
	}
	resumeCh := ref.resumeCh
	ref.paused = false
	ref.resumeCh = nil
	ref.stateMu.Unlock()

	close(resumeCh)
	return nil
}

// SendMessage enqueues a message on the actor's mailbox and returns a future
// that will be resolved when the actor processes it. Returns an error
// immediately if the actor is already dead.
func (ref *NtActorRef) SendMessage(selector string, args []Object) (*NtFuture, error) {
	if atomic.LoadInt32(&ref.dead) == 1 {
		return nil, ref.deadError()
	}
	future := NewFuture()
	msg := ActorMessage{Selector: selector, Args: args, Reply: future}
	if err := ref.enqueueMessage(msg); err != nil {
		return nil, err
	}
	return future, nil
}

// Stop closes the actor's mailbox, causing the loop goroutine to exit after
// draining any remaining messages.
func (ref *NtActorRef) Stop() {
	ref.sendMu.Lock()
	defer ref.sendMu.Unlock()

	if atomic.LoadInt32(&ref.dead) == 1 {
		return
	}

	ref.markDead(fmt.Errorf("actor %s is stopped", ref.name))
	close(ref.mailbox)
}

// Send implements the Object interface.
func (ref *NtActorRef) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("actor "+ref.name, ref, sel, args, func(target string) bool {
		return supportsActorSelector(ref, target)
	}); handled {
		return result, err
	}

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

// ID returns the stable runtime identifier for this actor reference.
func (ref *NtActorRef) ID() uint64 {
	return ref.id
}

// String returns a human-readable representation of the actor reference.
func (ref *NtActorRef) String() string {
	return fmt.Sprintf("<actor:%s>", ref.name)
}

func (ref *NtActorRef) enqueueMessage(msg ActorMessage) error {
	ref.sendMu.RLock()
	defer ref.sendMu.RUnlock()

	if atomic.LoadInt32(&ref.dead) == 1 {
		return ref.deadError()
	}

	select {
	case ref.mailbox <- msg:
		return nil
	case <-ref.deadCh:
		return ref.deadError()
	}
}

func (ref *NtActorRef) clearPause(resumeCh chan struct{}) {
	ref.stateMu.Lock()
	defer ref.stateMu.Unlock()

	if ref.resumeCh != resumeCh {
		return
	}

	ref.paused = false
	ref.resumeCh = nil
}

func (ref *NtActorRef) markDead(err error) {
	ref.stateMu.Lock()
	if ref.deadErr == nil {
		ref.deadErr = err
	}
	resumeCh := ref.resumeCh
	ref.paused = false
	ref.resumeCh = nil
	ref.stateMu.Unlock()

	if resumeCh != nil {
		close(resumeCh)
	}

	ref.deadOnce.Do(func() {
		atomic.StoreInt32(&ref.dead, 1)
		close(ref.deadCh)
	})
}

func (ref *NtActorRef) deadError() error {
	ref.stateMu.Lock()
	defer ref.stateMu.Unlock()

	if ref.deadErr == nil {
		return fmt.Errorf("actor %s is dead", ref.name)
	}

	return fmt.Errorf("actor %s is dead: %v", ref.name, ref.deadErr)
}

func (ref *NtActorRef) resolveWithDeadError(msg ActorMessage) {
	if msg.Reply == nil {
		return
	}
	msg.Reply.Resolve(nil, ref.deadError())
}
