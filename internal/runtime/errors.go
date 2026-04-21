package runtime

import "fmt"

// ZeroDivisionError is returned by arithmetic Send handlers when / or %
// is invoked with a zero divisor. The interpreter's Send-wrapping path
// converts this into a catchable ThrowSignal rather than a fatal
// RuntimeError, matching Smalltalk-style "everything is a throwable
// exception" semantics.
type ZeroDivisionError struct {
	TypeName string // "NtInteger" or "NtFloat"
	Op       string // "/" or "%"
}

func (e *ZeroDivisionError) Error() string {
	name := "division"
	if e.Op == "%" {
		name = "modulo"
	}
	return fmt.Sprintf("%s %s by zero", e.TypeName, name)
}
