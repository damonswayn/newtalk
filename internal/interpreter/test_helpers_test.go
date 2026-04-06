package interpreter

import (
	"io"
	"testing"
)

func newTestInterpreter(t testing.TB, w io.Writer, r io.Reader) *Interpreter {
	t.Helper()

	interp, err := New(w, r)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	return interp
}
