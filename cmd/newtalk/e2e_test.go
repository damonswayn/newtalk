package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildBinary compiles the newtalk binary into a temp directory and returns its path.
func buildBinary(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "newtalk")
	cmd := exec.Command("go", "build", "-o", binPath, "./cmd/newtalk")
	cmd.Dir = projectRoot(t)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build binary: %v", err)
	}
	return binPath
}

func projectRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find project root")
		}
		dir = parent
	}
}

func runNewtalk(t *testing.T, bin string, ntFile string) (string, string, error) {
	t.Helper()
	root := projectRoot(t)
	cmd := exec.Command(bin, filepath.Join(root, "examples", ntFile))
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func TestE2EHello(t *testing.T) {
	bin := buildBinary(t)
	stdout, stderr, err := runNewtalk(t, bin, "hello.nt")
	if err != nil {
		t.Fatalf("hello.nt failed: %v\nstderr: %s", err, stderr)
	}
	if stdout != "" {
		t.Errorf("hello.nt should produce no output, got %q", stdout)
	}
}

func TestE2EPoint(t *testing.T) {
	bin := buildBinary(t)
	_, stderr, err := runNewtalk(t, bin, "point.nt")
	if err != nil {
		t.Fatalf("point.nt failed: %v\nstderr: %s", err, stderr)
	}
}

func TestE2EFibonacci(t *testing.T) {
	bin := buildBinary(t)
	_, stderr, err := runNewtalk(t, bin, "fibonacci.nt")
	if err != nil {
		t.Fatalf("fibonacci.nt failed: %v\nstderr: %s", err, stderr)
	}
}

func TestE2EAnimals(t *testing.T) {
	bin := buildBinary(t)
	_, stderr, err := runNewtalk(t, bin, "animals.nt")
	if err != nil {
		t.Fatalf("animals.nt failed: %v\nstderr: %s", err, stderr)
	}
}

func TestE2EControlFlow(t *testing.T) {
	bin := buildBinary(t)
	_, stderr, err := runNewtalk(t, bin, "control_flow.nt")
	if err != nil {
		t.Fatalf("control_flow.nt failed: %v\nstderr: %s", err, stderr)
	}
}

func TestE2ECollections(t *testing.T) {
	bin := buildBinary(t)
	_, stderr, err := runNewtalk(t, bin, "collections.nt")
	if err != nil {
		t.Fatalf("collections.nt failed: %v\nstderr: %s", err, stderr)
	}
}

func TestE2EPrintDemo(t *testing.T) {
	bin := buildBinary(t)
	stdout, stderr, err := runNewtalk(t, bin, "print_demo.nt")
	if err != nil {
		t.Fatalf("print_demo.nt failed: %v\nstderr: %s", err, stderr)
	}
	want := "Hello from Newtalk!\none two three\n42\ntrue\nnil\n"
	if stdout != want {
		t.Errorf("print_demo.nt output:\ngot:  %q\nwant: %q", stdout, want)
	}
}

func TestE2EMissingFile(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin, "nonexistent.nt")
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestE2ENoArgs(t *testing.T) {
	bin := buildBinary(t)
	cmd := exec.Command(bin)
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for no arguments")
	}
}

func TestE2ESyntaxError(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "bad.nt")
	os.WriteFile(tmpFile, []byte("let x = ("), 0644)
	cmd := exec.Command(bin, tmpFile)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for syntax error")
	}
	if !strings.Contains(stderr.String(), "parser error") {
		t.Errorf("expected 'parser error' in stderr, got: %q", stderr.String())
	}
}

func TestE2ERuntimeError(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "bad.nt")
	os.WriteFile(tmpFile, []byte("let x = y"), 0644)
	cmd := exec.Command(bin, tmpFile)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected error for runtime error")
	}
	if !strings.Contains(stderr.String(), "runtime error") {
		t.Errorf("expected 'runtime error' in stderr, got: %q", stderr.String())
	}
}
