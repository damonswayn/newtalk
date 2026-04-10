package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

func TestRunMainDoesNotExitOnSuccess(t *testing.T) {
	exitCalled := false
	input := strings.NewReader("")

	runMain(
		func(code int) {
			exitCalled = true
		},
		func(stdin io.Reader, stdout io.Writer) error {
			if stdin != input {
				t.Fatal("runMain passed unexpected stdin")
			}
			if stdout != io.Discard {
				t.Fatal("runMain passed unexpected stdout")
			}
			return nil
		},
		input,
		io.Discard,
	)

	if exitCalled {
		t.Fatal("expected exit not to be called")
	}
}

func TestRunMainExitsOnError(t *testing.T) {
	exitCalled := false
	exitCode := 0

	runMain(
		func(code int) {
			exitCalled = true
			exitCode = code
		},
		func(stdin io.Reader, stdout io.Writer) error {
			return errors.New("boom")
		},
		strings.NewReader(""),
		io.Discard,
	)

	if !exitCalled {
		t.Fatal("expected exit to be called")
	}
	if exitCode != 1 {
		t.Fatalf("exit code = %d, want 1", exitCode)
	}
}
