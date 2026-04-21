package runtime

import (
	"os"
	"path/filepath"
	"strings"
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

// TestFileStreamClassBrowserMethods exercises the class-browser reflection
// methods on the NtFileStreamClass — name, superclass, instanceSelectors,
// classSelectors, protocols, methodSource, classMethodSource, defines,
// definesClass. These cover filestream.go lines 31-83 which showed up as
// "not covered" in the mutation run.
func TestFileStreamClassBrowserMethods(t *testing.T) {
	c := NewFileStreamClass()

	t.Run("name", func(t *testing.T) {
		obj, err := c.Send("name", nil)
		if err != nil {
			t.Fatalf("name: %v", err)
		}
		s, ok := obj.(*NtString)
		if !ok || s.Value != "FileStream" {
			t.Errorf("name = %v (%T), want FileStream", obj, obj)
		}
	})

	t.Run("superclass_is_nil", func(t *testing.T) {
		obj, err := c.Send("superclass", nil)
		if err != nil {
			t.Fatalf("superclass: %v", err)
		}
		if _, ok := obj.(*NtNil); !ok {
			t.Errorf("superclass returned %T, want *NtNil", obj)
		}
	})

	t.Run("instanceSelectors", func(t *testing.T) {
		obj, err := c.Send("instanceSelectors", nil)
		if err != nil {
			t.Fatalf("instanceSelectors: %v", err)
		}
		arr, ok := obj.(*NtArray)
		if !ok {
			t.Fatalf("instanceSelectors did not return *NtArray, got %T", obj)
		}
		if len(arr.Elements) == 0 {
			t.Errorf("expected non-empty instanceSelectors array")
		}
	})

	t.Run("classSelectors", func(t *testing.T) {
		obj, err := c.Send("classSelectors", nil)
		if err != nil {
			t.Fatalf("classSelectors: %v", err)
		}
		arr, ok := obj.(*NtArray)
		if !ok {
			t.Fatalf("classSelectors did not return *NtArray, got %T", obj)
		}
		if len(arr.Elements) == 0 {
			t.Errorf("expected non-empty classSelectors array")
		}
	})

	t.Run("protocols_is_empty", func(t *testing.T) {
		obj, err := c.Send("protocols", nil)
		if err != nil {
			t.Fatalf("protocols: %v", err)
		}
		arr, ok := obj.(*NtArray)
		if !ok {
			t.Fatalf("protocols did not return *NtArray, got %T", obj)
		}
		if len(arr.Elements) != 0 {
			t.Errorf("expected empty protocols array, got %d entries", len(arr.Elements))
		}
	})

	t.Run("methodSource_returns_nil", func(t *testing.T) {
		obj, err := c.Send("methodSource", []Object{NewSymbol("contents")})
		if err != nil {
			t.Fatalf("methodSource: %v", err)
		}
		if _, ok := obj.(*NtNil); !ok {
			t.Errorf("methodSource returned %T, want *NtNil", obj)
		}
	})

	t.Run("classMethodSource_returns_nil", func(t *testing.T) {
		obj, err := c.Send("classMethodSource", []Object{NewSymbol("open")})
		if err != nil {
			t.Fatalf("classMethodSource: %v", err)
		}
		if _, ok := obj.(*NtNil); !ok {
			t.Errorf("classMethodSource returned %T, want *NtNil", obj)
		}
	})

	defines := []struct {
		sel  string
		want bool
	}{
		{"contents", true},
		{"nextLine", true},
		{"write", true},
		{"writeLine", true},
		{"close", true},
		{"toString", true},
		{"open", false},
		{"nonsense", false},
	}
	for _, tc := range defines {
		t.Run("defines_"+tc.sel, func(t *testing.T) {
			obj, err := c.Send("defines", []Object{NewSymbol(tc.sel)})
			if err != nil {
				t.Fatalf("defines: %v", err)
			}
			b, ok := obj.(*NtBool)
			if !ok || b.Value != tc.want {
				t.Errorf("defines(%q) = %v, want %v", tc.sel, obj, tc.want)
			}
		})
	}

	definesClass := []struct {
		sel  string
		want bool
	}{
		{"open", true},
		{"create", true},
		{"exists", true},
		{"toString", true},
		{"contents", false},
		{"nonsense", false},
	}
	for _, tc := range definesClass {
		t.Run("definesClass_"+tc.sel, func(t *testing.T) {
			obj, err := c.Send("definesClass", []Object{NewSymbol(tc.sel)})
			if err != nil {
				t.Fatalf("definesClass: %v", err)
			}
			b, ok := obj.(*NtBool)
			if !ok || b.Value != tc.want {
				t.Errorf("definesClass(%q) = %v, want %v", tc.sel, obj, tc.want)
			}
		})
	}
}

// TestFileStreamClassBrowserArityErrors covers the arg-count guards on
// every class-browser method (filestream.go lines 32-77).
func TestFileStreamClassBrowserArityErrors(t *testing.T) {
	c := NewFileStreamClass()
	cases := []struct {
		name     string
		selector string
		args     []Object
	}{
		{"name_with_arg", "name", []Object{NewInteger(1)}},
		{"superclass_with_arg", "superclass", []Object{NewInteger(1)}},
		{"instanceSelectors_with_arg", "instanceSelectors", []Object{NewInteger(1)}},
		{"classSelectors_with_arg", "classSelectors", []Object{NewInteger(1)}},
		{"protocols_with_arg", "protocols", []Object{NewInteger(1)}},
		{"methodSource_no_arg", "methodSource", nil},
		{"methodSource_two_args", "methodSource", []Object{NewSymbol("a"), NewSymbol("b")}},
		{"classMethodSource_no_arg", "classMethodSource", nil},
		{"defines_no_arg", "defines", nil},
		{"definesClass_no_arg", "definesClass", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.Send(tc.selector, tc.args)
			if err == nil {
				t.Fatalf("expected error for %s with wrong arg count", tc.selector)
			}
		})
	}
}

func TestFileStreamClassArgumentValidation(t *testing.T) {
	cls := NewFileStreamClass()

	tests := []struct {
		name string
		sel  string
		args []Object
		want string
	}{
		{name: "open", sel: "open", args: nil, want: "FileStream.open expects exactly 1 argument"},
		{name: "create", sel: "create", args: nil, want: "FileStream.create expects exactly 1 argument"},
		{name: "exists", sel: "exists", args: nil, want: "FileStream.exists expects exactly 1 argument"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := cls.Send(test.sel, test.args)
			if err == nil {
				t.Fatalf("%s: expected error", test.sel)
			}
			if got := err.Error(); !strings.HasPrefix(got, test.want) {
				t.Fatalf("%s error = %q, want prefix %q", test.sel, got, test.want)
			}
		})
	}
}

func TestFileStreamCreateReturnsWrappedError(t *testing.T) {
	cls := NewFileStreamClass()
	path := filepath.Join(t.TempDir(), "missing", "child.txt")

	_, err := cls.Send("create", []Object{NewString(path)})
	if err == nil {
		t.Fatal("expected create to fail for missing directory")
	}
	if got := err.Error(); !strings.HasPrefix(got, "FileStream.create:") {
		t.Fatalf("create error = %q", got)
	}
}

func TestFileStreamNextLineErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	writer := result.(*NtFileStream)
	defer func() {
		_, _ = writer.Send("close", nil)
	}()

	if _, err := writer.Send("nextLine", nil); err == nil {
		t.Fatal("expected nextLine on write stream to fail")
	}

	if _, err := writer.Send("writeLine", []Object{NewString("alpha")}); err != nil {
		t.Fatalf("writeLine: %v", err)
	}
	if _, err := writer.Send("close", nil); err != nil {
		t.Fatalf("close writer: %v", err)
	}

	result, err = cls.Send("open", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	reader := result.(*NtFileStream)
	defer func() {
		_, _ = reader.Send("close", nil)
	}()

	if err := reader.file.Close(); err != nil {
		t.Fatalf("close raw reader file: %v", err)
	}

	if _, err := reader.Send("nextLine", nil); err == nil {
		t.Fatal("expected nextLine on closed reader to fail")
	}
}

func TestFileStreamWriteAndCloseErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "write.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream := result.(*NtFileStream)

	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "write wrong arity",
			run: func() error {
				_, err := stream.Send("write", nil)
				return err
			},
		},
		{
			name: "writeLine wrong arity",
			run: func() error {
				_, err := stream.Send("writeLine", nil)
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); err == nil {
				t.Fatalf("%s: expected error", test.name)
			}
		})
	}

	if _, err := stream.Send("close", nil); err != nil {
		t.Fatalf("close: %v", err)
	}

	if _, err := stream.Send("write", []Object{NewString("x")}); err == nil {
		t.Fatal("expected write on closed stream to fail")
	}
	if _, err := stream.Send("writeLine", []Object{NewString("x")}); err == nil {
		t.Fatal("expected writeLine on closed stream to fail")
	}
	if _, err := stream.Send("close", nil); err == nil {
		t.Fatal("expected second close to fail")
	}
}

func TestFileStreamContentsErrorOnClosedFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "closed.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stream := result.(*NtFileStream)

	if _, err := stream.Send("write", []Object{NewString("hello")}); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := stream.Send("close", nil); err != nil {
		t.Fatalf("close: %v", err)
	}

	if _, err := stream.Send("contents", nil); err == nil {
		t.Fatal("expected contents on closed file to fail")
	}
}

func TestFileStreamModeAndOffset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "offset.txt")
	cls := NewFileStreamClass()

	result, err := cls.Send("create", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	writer := result.(*NtFileStream)

	if writer.Mode() != "write" {
		t.Fatalf("writer mode = %q, want write", writer.Mode())
	}
	if writer.Offset() != 0 {
		t.Fatalf("initial writer offset = %d, want 0", writer.Offset())
	}
	if _, err := writer.Send("write", []Object{NewString("abcdef")}); err != nil {
		t.Fatalf("write: %v", err)
	}
	if writer.Offset() != 6 {
		t.Fatalf("writer offset after write = %d, want 6", writer.Offset())
	}
	if _, err := writer.Send("close", nil); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	if writer.Offset() != -1 {
		t.Fatalf("closed writer offset = %d, want -1", writer.Offset())
	}

	result, err = cls.Send("open", []Object{NewString(path)})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	reader := result.(*NtFileStream)
	defer func() {
		_, _ = reader.Send("close", nil)
	}()

	if reader.Mode() != "read" {
		t.Fatalf("reader mode = %q, want read", reader.Mode())
	}
	if _, err := reader.file.Seek(2, 0); err != nil {
		t.Fatalf("seek: %v", err)
	}
	if reader.Offset() != 2 {
		t.Fatalf("reader offset = %d, want 2", reader.Offset())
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
