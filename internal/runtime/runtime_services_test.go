package runtime

import "testing"

func TestShellProcessRunnerRunSuccess(t *testing.T) {
	runner := shellProcessRunner{}

	result, err := runner.Run("printf 'stdout'; printf 'stderr' >&2")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Stdout != "stdout" {
		t.Fatalf("stdout = %q, want %q", result.Stdout, "stdout")
	}
	if result.Stderr != "stderr" {
		t.Fatalf("stderr = %q, want %q", result.Stderr, "stderr")
	}
	if result.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0", result.ExitCode)
	}
}

func TestShellProcessRunnerRunExitError(t *testing.T) {
	runner := shellProcessRunner{}

	result, err := runner.Run("printf 'stdout'; printf 'stderr' >&2; exit 7")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Stdout != "stdout" {
		t.Fatalf("stdout = %q, want %q", result.Stdout, "stdout")
	}
	if result.Stderr != "stderr" {
		t.Fatalf("stderr = %q, want %q", result.Stderr, "stderr")
	}
	if result.ExitCode != 7 {
		t.Fatalf("exit code = %d, want 7", result.ExitCode)
	}
}
