package runtime

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileStreamWriteAndRead(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	cls := NewFileStreamClass()

	// Create the file.
	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream, ok := result.(*NtFileStream)
	if !ok {
		t.Fatalf("create returned %T, want *NtFileStream", result)
	}

	// Write some content.
	_, err = stream.Send("write", []Object{NewString("hello world")})
	if err != nil {
		t.Fatalf("write: %v", err)
	}

	// Close the file.
	_, err = stream.Send("close", nil)
	if err != nil {
		t.Fatalf("close: %v", err)
	}

	// Open and read contents.
	result, err = cls.Send("open", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	reader, ok := result.(*NtFileStream)
	if !ok {
		t.Fatalf("open returned %T, want *NtFileStream", result)
	}

	contents, err := reader.Send("contents", nil)
	if err != nil {
		t.Fatalf("contents: %v", err)
	}
	got := contents.String()
	if got != "hello world" {
		t.Fatalf("contents = %q, want %q", got, "hello world")
	}

	_, err = reader.Send("close", nil)
	if err != nil {
		t.Fatalf("close reader: %v", err)
	}
}

func TestFileStreamContentsUsesOpenHandle(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "handle.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream := result.(*NtFileStream)

	if _, err := stream.Send("write", []Object{NewString("still readable")}); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := stream.Send("close", nil); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	result, err = cls.Send("open", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	reader := result.(*NtFileStream)
	defer func() {
		if _, err := reader.Send("close", nil); err != nil {
			t.Fatalf("close reader: %v", err)
		}
	}()

	if err := os.Remove(path); err != nil {
		t.Fatalf("remove: %v", err)
	}

	contents, err := reader.Send("contents", nil)
	if err != nil {
		t.Fatalf("contents: %v", err)
	}
	if got := contents.String(); got != "still readable" {
		t.Fatalf("contents = %q, want %q", got, "still readable")
	}
}

func TestFileStreamNextLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")
	cls := NewFileStreamClass()

	// Write 3 lines.
	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream := result.(*NtFileStream)

	for _, line := range []string{"alpha", "beta", "gamma"} {
		_, err = stream.Send("writeLine", []Object{NewString(line)})
		if err != nil {
			t.Fatalf("writeLine %q: %v", line, err)
		}
	}
	_, _ = stream.Send("close", nil)

	// Open and read line by line.
	result, err = cls.Send("open", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	reader := result.(*NtFileStream)

	expected := []string{"alpha", "beta", "gamma"}
	for _, want := range expected {
		line, err := reader.Send("nextLine", nil)
		if err != nil {
			t.Fatalf("nextLine: %v", err)
		}
		if line.String() != want {
			t.Fatalf("nextLine = %q, want %q", line.String(), want)
		}
	}

	_, _ = reader.Send("close", nil)
}

func TestFileStreamNextLineEOF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")
	cls := NewFileStreamClass()

	// Create an empty file.
	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, _ = result.(*NtFileStream).Send("close", nil)

	// Open and attempt to read a line.
	result, err = cls.Send("open", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	reader := result.(*NtFileStream)

	line, err := reader.Send("nextLine", nil)
	if err != nil {
		t.Fatalf("nextLine: %v", err)
	}
	if line != NtNilValue {
		t.Fatalf("nextLine at EOF = %v (%T), want NtNilValue", line, line)
	}

	_, _ = reader.Send("close", nil)
}

func TestFileStreamExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "check.txt")
	cls := NewFileStreamClass()

	// Should not exist yet.
	result, err := cls.Send("exists", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if result != NtFalse {
		t.Fatalf("exists before create = %v, want false", result)
	}

	// Create it.
	stream, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, _ = stream.(*NtFileStream).Send("close", nil)

	// Should exist now.
	result, err = cls.Send("exists", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if result != NtTrue {
		t.Fatalf("exists after create = %v, want true", result)
	}
}

func TestFileStreamWriteLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "newline.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream := result.(*NtFileStream)

	_, err = stream.Send("writeLine", []Object{NewString("line1")})
	if err != nil {
		t.Fatalf("writeLine: %v", err)
	}
	_, _ = stream.Send("close", nil)

	// Verify the raw bytes include the newline.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "line1\n" {
		t.Fatalf("file contents = %q, want %q", string(data), "line1\n")
	}
}

func TestFileStreamOpenMissing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "does_not_exist.txt")
	cls := NewFileStreamClass()

	_, err := cls.Send("open", []Object{NewString(path)})
	if err == nil {
		t.Fatal("expected error opening nonexistent file, got nil")
	}
}

func TestFileStreamClassString(t *testing.T) {
	cls := NewFileStreamClass()
	if cls.String() != "FileStream" {
		t.Fatalf("String() = %q, want %q", cls.String(), "FileStream")
	}
}

func TestFileStreamInstanceString(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "named.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream := result.(*NtFileStream)

	got := stream.String()
	want := "<FileStream: " + path + ">"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}

	_, _ = stream.Send("close", nil)
}
