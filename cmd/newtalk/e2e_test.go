package main

import (
	"bytes"
	"fmt"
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
	// No arguments launches the REPL; it should exit cleanly on EOF.
	bin := buildBinary(t)
	cmd := exec.Command(bin)
	cmd.Stdin = strings.NewReader("")
	err := cmd.Run()
	if err != nil {
		t.Fatalf("expected clean exit when REPL receives EOF, got: %v", err)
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
	if !strings.Contains(stderr.String(), "1 | let x = (") {
		t.Fatalf("expected source snippet in stderr, got:\n%s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "^") {
		t.Fatalf("expected caret in stderr, got:\n%s", stderr.String())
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
	if !strings.Contains(stderr.String(), "1 | let x = y") {
		t.Fatalf("expected source snippet in stderr, got:\n%s", stderr.String())
	}
}

func TestE2ERuntimeErrorIncludesStackTrace(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "stack.nt")
	// Use a non-tail call (0 + inner(1)) so that outer's frame is preserved
	// in the stack trace. A bare "return inner(1)" would be optimized by TCO
	// and outer's frame would be replaced.
	source := `
func inner(x) {
    return x + badVar
}
func outer() {
    return 0 + inner(1)
}
outer()
`
	if err := os.WriteFile(tmpFile, []byte(source), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cmd := exec.Command(bin, tmpFile)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if !strings.Contains(stderr.String(), "at inner") {
		t.Fatalf("expected stack trace to contain inner, got:\n%s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "at outer") {
		t.Fatalf("expected stack trace to contain outer, got:\n%s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "stack.nt:") {
		t.Fatalf("expected file-aware positions, got:\n%s", stderr.String())
	}
	if !strings.Contains(stderr.String(), "^") {
		t.Fatalf("expected caret snippet, got:\n%s", stderr.String())
	}
}

func TestE2EDebugTraceFlag(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "debug.nt")
	source := `
func inc(x) {
    return x + 1
}
println(inc(2))
`
	if err := os.WriteFile(tmpFile, []byte(source), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cmd := exec.Command(bin, "--debug", tmpFile)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("debug run failed: %v\nstderr: %s", err, stderr.String())
	}
	if stdout.String() != "3\n" {
		t.Fatalf("stdout = %q, want %q", stdout.String(), "3\n")
	}
	if !strings.Contains(stderr.String(), "debug[call]: call inc") {
		t.Fatalf("expected debug trace in stderr, got:\n%s", stderr.String())
	}
}

func TestE2ETraceFlagFiltersCategories(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "trace.nt")
	source := `
func inc(x) {
    return x + 1
}
println(inc(2))
`
	if err := os.WriteFile(tmpFile, []byte(source), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cmd := exec.Command(bin, "--trace", "call", tmpFile)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("trace run failed: %v\nstderr: %s", err, stderr.String())
	}
	if !strings.Contains(stderr.String(), "debug[call]: call inc") {
		t.Fatalf("expected call trace in stderr, got:\n%s", stderr.String())
	}
	if strings.Contains(stderr.String(), "debug[send]:") {
		t.Fatalf("did not expect send trace in stderr, got:\n%s", stderr.String())
	}
}

func TestE2EDumpASTFlag(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "ast.nt")
	if err := os.WriteFile(tmpFile, []byte("let x = 42\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cmd := exec.Command(bin, "--dump-ast", tmpFile)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("dump-ast run failed: %v\nstderr: %s", err, stderr.String())
	}
	if !strings.Contains(stderr.String(), "debug: AST") {
		t.Fatalf("expected AST header in stderr, got:\n%s", stderr.String())
	}
	if !strings.Contains(stderr.String(), `"type": "Program"`) {
		t.Fatalf("expected AST dump in stderr, got:\n%s", stderr.String())
	}
}

func TestREPLExpressionResult(t *testing.T) {
	output := runREPLWithInput(t, "2 + 3\n:quit\n")
	if !strings.Contains(output, "5") {
		t.Errorf("expected '5' in output, got: %s", output)
	}
}

func TestREPLLetBinding(t *testing.T) {
	output := runREPLWithInput(t, "let x = 42\nx + 8\n:quit\n")
	if !strings.Contains(output, "50") {
		t.Errorf("expected '50' in output, got: %s", output)
	}
}

func TestREPLErrorRecovery(t *testing.T) {
	output := runREPLWithInput(t, "1 + true\n2 + 3\n:quit\n")
	if !strings.Contains(output, "error") {
		t.Errorf("expected 'error' in output, got: %s", output)
	}
	if !strings.Contains(output, "5") {
		t.Errorf("expected '5' after recovery, got: %s", output)
	}
}

func TestREPLASTCommand(t *testing.T) {
	output := runREPLWithInput(t, ":ast let x = 42\n:quit\n")
	if !strings.Contains(output, "debug: AST") {
		t.Fatalf("expected AST header, got:\n%s", output)
	}
	if !strings.Contains(output, `"type": "Program"`) {
		t.Fatalf("expected AST dump, got:\n%s", output)
	}
}

func TestREPLTokensCommand(t *testing.T) {
	output := runREPLWithInput(t, ":tokens let x = 42\n:quit\n")
	if !strings.Contains(output, `let let at <repl>:1:1`) {
		t.Fatalf("expected token dump, got:\n%s", output)
	}
}

func TestREPLTraceCommand(t *testing.T) {
	input := ":trace call\nfunc inc(x) { return x + 1 }\ninc(1)\n:quit\n"
	output := runREPLWithInput(t, input)
	if !strings.Contains(output, "trace: call") {
		t.Fatalf("expected trace confirmation, got:\n%s", output)
	}
	if !strings.Contains(output, "debug[call]: call inc") {
		t.Fatalf("expected call trace, got:\n%s", output)
	}
	if strings.Contains(output, "debug[send]:") {
		t.Fatalf("did not expect send trace, got:\n%s", output)
	}
}

func TestREPLStackCommand(t *testing.T) {
	input := "func inner(x) { return x + badVar }\nfunc outer() { return inner(1) }\nouter()\n:stack\n:quit\n"
	output := runREPLWithInput(t, input)
	if !strings.Contains(output, "at inner") {
		t.Fatalf("expected stack trace to contain inner, got:\n%s", output)
	}
	if !strings.Contains(output, "stack: <repl>:") {
		t.Fatalf("expected stack command output, got:\n%s", output)
	}
}

func TestREPLFrameInspectionCommands(t *testing.T) {
	input := `
class Counter {
    class func new(start) { return self.alloc().init(start) }
    func init(start) {
        self.count = start
        return self
    }
    func explode(delta) {
        let total = self.count + delta
        return total + badVar
    }
}
Counter.new(2).explode(3)
:frames
:frame 0
:locals 0
:quit
`
	output := runREPLWithInput(t, input)
	if !strings.Contains(output, "0: Counter.explode (<repl>:") {
		t.Fatalf("expected frame summary, got:\n%s", output)
	}
	if !strings.Contains(output, "self = <Counter instance>") {
		t.Fatalf("expected frame self detail, got:\n%s", output)
	}
	if !strings.Contains(output, "delta = 3") {
		t.Fatalf("expected frame local delta, got:\n%s", output)
	}
	if !strings.Contains(output, "total = 5") {
		t.Fatalf("expected frame local total, got:\n%s", output)
	}
}

func TestCLITestSubcommand(t *testing.T) {
	root := projectRoot(t)
	testFile := filepath.Join(root, "examples", "calculator_test.nt")
	cmd := exec.Command("go", "run", ".", "test", testFile)
	cmd.Dir = filepath.Join(root, "cmd", "newtalk")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	output := out.String()
	if err != nil {
		t.Fatalf("test command failed: %v\noutput: %s", err, output)
	}
	if !strings.Contains(output, "passed") {
		t.Errorf("expected 'passed' in output: %s", output)
	}
}

func TestCLITestVerbose(t *testing.T) {
	root := projectRoot(t)
	testFile := filepath.Join(root, "examples", "calculator_test.nt")
	cmd := exec.Command("go", "run", ".", "test", testFile, "-v")
	cmd.Dir = filepath.Join(root, "cmd", "newtalk")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.Run()
	output := out.String()
	if !strings.Contains(output, "PASS") {
		t.Errorf("expected PASS in verbose output: %s", output)
	}
}

func TestCLICheckSemanticError(t *testing.T) {
	bin := buildBinary(t)
	tmpFile := filepath.Join(t.TempDir(), "typed-bad.nt")
	if err := os.WriteFile(tmpFile, []byte(`let x: Integer = "no"`), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cmd := exec.Command(bin, "check", tmpFile)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if err == nil {
		t.Fatal("expected semantic check failure")
	}
	if !strings.Contains(out.String(), "cannot assign String to Integer") {
		t.Fatalf("unexpected output: %s", out.String())
	}
}

func runREPLWithInput(t *testing.T, input string) string {
	t.Helper()
	return runREPLWithInputAndFlags(t, input)
}

func runREPLWithInputAndFlags(t *testing.T, input string, flags ...string) string {
	t.Helper()
	bin := buildBinary(t)
	cmd := exec.Command(bin, flags...)
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run() // REPL exits on :quit or EOF
	return out.String()
}

func TestREPLSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "test.json")

	// Session 1: define state and save.
	input1 := fmt.Sprintf("let x = 42\n:save %s\n:quit\n", imgPath)
	output1 := runREPLWithInputAndFlags(t, input1, "--no-image")
	if !strings.Contains(output1, "Saved") {
		t.Errorf("expected 'Saved' in output: %s", output1)
	}

	// Verify file was created.
	if _, err := os.Stat(imgPath); os.IsNotExist(err) {
		t.Fatal("image file was not created")
	}

	// Session 2: load and verify the value is available.
	input2 := fmt.Sprintf(":load %s\nx\n:quit\n", imgPath)
	output2 := runREPLWithInputAndFlags(t, input2, "--no-image")
	if !strings.Contains(output2, "42") {
		t.Errorf("expected '42' after load: %s", output2)
	}
}

func TestREPLClear(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "clear-test.json")

	// Create a file to clear.
	os.WriteFile(imgPath, []byte("{}"), 0644)

	// Run :clear (it removes the image file at imagePath, which defaults to
	// ~/.newtalk/image.json unless --image is set). We use --image to point
	// it at our temp file.
	input := ":clear\n:quit\n"
	output := runREPLWithInputAndFlags(t, input, "--image", imgPath)
	if !strings.Contains(output, "Image cleared") {
		t.Errorf("expected 'Image cleared' in output: %s", output)
	}
}

func TestREPLNoImage(t *testing.T) {
	// With --no-image, the REPL should not attempt to load or save images.
	input := "let x = 99\nx\n:quit\n"
	output := runREPLWithInputAndFlags(t, input, "--no-image")
	if !strings.Contains(output, "99") {
		t.Errorf("expected '99' in output: %s", output)
	}
	// Should not contain "Saved image" since --no-image is set.
	if strings.Contains(output, "Saved image") {
		t.Errorf("did not expect 'Saved image' with --no-image: %s", output)
	}
}
