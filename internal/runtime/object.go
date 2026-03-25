package runtime

import "fmt"

// Object is the interface that all Newtalk runtime values implement.
type Object interface {
	Send(selector string, args []Object) (Object, error)
	Class() *NtClass
	String() string
}

// NtClass represents a Newtalk class. Stub for now; replaced in later tasks.
type NtClass struct {
	Name string
}

// NtInteger is a minimal integer object. Stub for now; replaced in Task 2.
type NtInteger struct {
	Value int64
}

func (n *NtInteger) Send(sel string, args []Object) (Object, error) {
	return nil, fmt.Errorf("NtInteger does not yet handle selector %q", sel)
}

func (n *NtInteger) Class() *NtClass {
	return nil
}

func (n *NtInteger) String() string {
	return fmt.Sprintf("%d", n.Value)
}

// NewInteger creates a new NtInteger with the given value.
func NewInteger(v int64) *NtInteger {
	return &NtInteger{Value: v}
}
