package runtime

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRegisterBuiltinsPrint(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("print call failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "hello" {
		t.Errorf("expected output %q, got %q", "hello", buf.String())
	}
}

func TestRegisterBuiltinsPrintln(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("println")
	if err != nil {
		t.Fatalf("expected println to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{NewString("hello")})
	if err != nil {
		t.Fatalf("println call failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "hello\n" {
		t.Errorf("expected output %q, got %q", "hello\n", buf.String())
	}
}

func TestRegisterBuiltinsPrintMultipleArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	_, err = obj.Send("call", []Object{
		NewString("hello"),
		NewString(" "),
		NewString("world"),
	})
	if err != nil {
		t.Fatalf("print call failed: %v", err)
	}

	if buf.String() != "hello world" {
		t.Errorf("expected output %q, got %q", "hello world", buf.String())
	}
}

func TestRegisterBuiltinsPrintNonStringArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	_, err = obj.Send("call", []Object{
		NewInteger(42),
		NewString(" is "),
		NewBool(true),
	})
	if err != nil {
		t.Fatalf("print call failed: %v", err)
	}

	if buf.String() != "42 is true" {
		t.Errorf("expected output %q, got %q", "42 is true", buf.String())
	}
}

func TestRegisterBuiltinsImmutable(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	err := env.Set("print", NtNilValue)
	if err == nil {
		t.Fatal("expected error when reassigning immutable builtin print")
	}

	err = env.Set("println", NtNilValue)
	if err == nil {
		t.Fatal("expected error when reassigning immutable builtin println")
	}
}

func TestRegisterBuiltinsPrintNoArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("print")
	if err != nil {
		t.Fatalf("expected print to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{})
	if err != nil {
		t.Fatalf("print call with no args failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "" {
		t.Errorf("expected empty output, got %q", buf.String())
	}
}

func TestRegisterBuiltinsPrintlnNoArgs(t *testing.T) {
	var buf bytes.Buffer
	env := NewEnv(nil)
	RegisterBuiltins(env, &buf, strings.NewReader(""))

	obj, err := env.Get("println")
	if err != nil {
		t.Fatalf("expected println to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", []Object{})
	if err != nil {
		t.Fatalf("println call with no args failed: %v", err)
	}

	if result != NtNilValue {
		t.Errorf("expected NtNilValue, got %v", result)
	}

	if buf.String() != "\n" {
		t.Errorf("expected output %q, got %q", "\n", buf.String())
	}
}

// failWriter is an io.Writer that always returns an error.
type failWriter struct{}

func (f *failWriter) Write(p []byte) (int, error) {
	return 0, fmt.Errorf("write failed")
}

type selectiveFailWriter struct {
	buf        bytes.Buffer
	calls      int
	failOnCall int
}

func (w *selectiveFailWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.failOnCall {
		return 0, fmt.Errorf("write failed on call %d", w.calls)
	}
	return w.buf.Write(p)
}

func TestPrintWithFailingWriter(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, &failWriter{}, strings.NewReader(""))
	printFn, err := env.Get("print")
	if err != nil {
		t.Fatalf("print not defined: %v", err)
	}
	_, err = printFn.Send("call", []Object{NewString("hello")})
	if err == nil {
		t.Fatal("expected error from failing writer")
	}
}

func TestPrintlnWithFailingWriter(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, &failWriter{}, strings.NewReader(""))
	printlnFn, err := env.Get("println")
	if err != nil {
		t.Fatalf("println not defined: %v", err)
	}
	_, err = printlnFn.Send("call", []Object{NewString("hello")})
	if err == nil {
		t.Fatal("expected error from failing writer")
	}
}

func TestPrintlnFailsWhenArgumentWriteFails(t *testing.T) {
	writer := &selectiveFailWriter{failOnCall: 1}
	env := NewEnv(nil)
	RegisterBuiltins(env, writer, strings.NewReader(""))

	printlnFn, err := env.Get("println")
	if err != nil {
		t.Fatalf("println not defined: %v", err)
	}

	_, err = printlnFn.Send("call", []Object{NewString("hello")})
	if err == nil {
		t.Fatal("expected error when argument write fails")
	}
	if writer.buf.String() != "" {
		t.Fatalf("buffer = %q, want no bytes written after failed argument write", writer.buf.String())
	}
}

func TestPrintlnFailsWhenNewlineWriteFails(t *testing.T) {
	writer := &selectiveFailWriter{failOnCall: 2}
	env := NewEnv(nil)
	RegisterBuiltins(env, writer, strings.NewReader(""))

	printlnFn, err := env.Get("println")
	if err != nil {
		t.Fatalf("println not defined: %v", err)
	}

	_, err = printlnFn.Send("call", []Object{NewString("hello")})
	if err == nil {
		t.Fatal("expected error when newline write fails")
	}
	if writer.buf.String() != "hello" {
		t.Fatalf("buffer = %q, want only written argument before newline failure", writer.buf.String())
	}
}

type fakeHTTPClient struct {
	response *http.Response
	err      error
	requests []*http.Request
}

func (f *fakeHTTPClient) Do(req *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, req)
	if f.err != nil {
		return nil, f.err
	}
	return f.response, nil
}

type fakeProcessRunner struct {
	result   ProcessResult
	err      error
	commands []string
}

func (f *fakeProcessRunner) Run(command string) (ProcessResult, error) {
	f.commands = append(f.commands, command)
	if f.err != nil {
		return ProcessResult{}, f.err
	}
	return f.result, nil
}

type fakeExit struct {
	codes []int
}

func (f *fakeExit) Exit(code int) {
	f.codes = append(f.codes, code)
}

type errReadCloser struct {
	err error
}

func (r *errReadCloser) Read(p []byte) (int, error) {
	return 0, r.err
}

func (r *errReadCloser) Close() error {
	return nil
}

func mustGetEnvObject(t *testing.T, env *Env, name string) Object {
	t.Helper()

	obj, err := env.Get(name)
	if err != nil {
		t.Fatalf("expected %s to be defined, got error: %v", name, err)
	}
	return obj
}

func mustGetModule(t *testing.T, env *Env, name string) *NtModule {
	t.Helper()

	obj := mustGetEnvObject(t, env, name)
	mod, ok := obj.(*NtModule)
	if !ok {
		t.Fatalf("%s = %T, want *NtModule", name, obj)
	}
	return mod
}

func mustDictEntriesByKey(t *testing.T, obj Object) map[string]Object {
	t.Helper()

	dict, ok := obj.(*NtDict)
	if !ok {
		t.Fatalf("result = %T, want *NtDict", obj)
	}

	found := make(map[string]Object, len(dict.Entries))
	for _, entry := range dict.Entries {
		key, ok := entry.Key.(*NtString)
		if !ok {
			t.Fatalf("dict key = %T, want *NtString", entry.Key)
		}
		found[key.Value] = entry.Value
	}
	return found
}

func assertIntegerValue(t *testing.T, obj Object, want int64) {
	t.Helper()

	got, ok := obj.(*NtInteger)
	if !ok {
		t.Fatalf("result = %T, want *NtInteger", obj)
	}
	if got.Value != want {
		t.Fatalf("value = %d, want %d", got.Value, want)
	}
}

func assertFloatValue(t *testing.T, obj Object, want float64) {
	t.Helper()

	got, ok := obj.(*NtFloat)
	if !ok {
		t.Fatalf("result = %T, want *NtFloat", obj)
	}
	if got.Value != want {
		t.Fatalf("value = %v, want %v", got.Value, want)
	}
}

func assertStringValue(t *testing.T, obj Object, want string) {
	t.Helper()

	got, ok := obj.(*NtString)
	if !ok {
		t.Fatalf("result = %T, want *NtString", obj)
	}
	if got.Value != want {
		t.Fatalf("value = %q, want %q", got.Value, want)
	}
}

func assertSameObject(t *testing.T, got Object, want Object) {
	t.Helper()

	if got != want {
		t.Fatalf("object = %v, want identical object %v", got, want)
	}
}

func TestRegisterBuiltinsClockUsesInjectedNow(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		Now: func() time.Time {
			return time.Unix(123, 500_000_000)
		},
	})

	obj, err := env.Get("clock")
	if err != nil {
		t.Fatalf("expected clock to be defined, got error: %v", err)
	}

	result, err := obj.Send("call", nil)
	if err != nil {
		t.Fatalf("clock call failed: %v", err)
	}

	floatResult, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("clock returned %T, want *NtFloat", result)
	}
	if floatResult.Value != 123.5 {
		t.Fatalf("clock = %v, want 123.5", floatResult.Value)
	}
}

func TestRegisterBuiltinsMathRandomUsesInjectedRand(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		RandFloat64: func() float64 { return 0.25 },
	})

	mathObj, err := env.Get("Math")
	if err != nil {
		t.Fatalf("expected Math to be defined, got error: %v", err)
	}
	mathMod := mathObj.(*NtModule)
	randomFn, ok := mathMod.Get("random")
	if !ok {
		t.Fatal("missing Math.random")
	}

	result, err := randomFn.Send("call", nil)
	if err != nil {
		t.Fatalf("Math.random call failed: %v", err)
	}

	floatResult, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("Math.random returned %T, want *NtFloat", result)
	}
	if floatResult.Value != 0.25 {
		t.Fatalf("Math.random = %v, want 0.25", floatResult.Value)
	}
}

func TestRegisterBuiltinsWithServicesNormalizesMissingRandFloat64(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		Now: func() time.Time { return time.Unix(10, 0) },
	})

	mathMod := mustGetModule(t, env, "Math")
	result, err := mathMod.Call("random", nil)
	if err != nil {
		t.Fatalf("Math.random failed with partially populated services: %v", err)
	}

	floatResult, ok := result.(*NtFloat)
	if !ok {
		t.Fatalf("Math.random returned %T, want *NtFloat", result)
	}
	if floatResult.Value < 0 || floatResult.Value >= 1 {
		t.Fatalf("Math.random = %v, want value in [0,1)", floatResult.Value)
	}
}

func TestRegisterBuiltinsExitUsesInjectedExit(t *testing.T) {
	exit := &fakeExit{}
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		Exit: exit.Exit,
	})

	exitFn := mustGetEnvObject(t, env, "exit")

	tests := []struct {
		name     string
		args     []Object
		wantCode int
	}{
		{name: "no args", args: nil, wantCode: 0},
		{name: "integer arg", args: []Object{NewInteger(7)}, wantCode: 7},
		{name: "non integer arg ignored", args: []Object{NewString("bad")}, wantCode: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := len(exit.codes)
			result, err := exitFn.Send("call", tc.args)
			if err != nil {
				t.Fatalf("exit call failed: %v", err)
			}
			if result != NtNilValue {
				t.Fatalf("exit result = %v, want nil", result)
			}
			if len(exit.codes) != before+1 {
				t.Fatalf("exit calls = %d, want %d", len(exit.codes), before+1)
			}
			if got := exit.codes[len(exit.codes)-1]; got != tc.wantCode {
				t.Fatalf("exit code = %d, want %d", got, tc.wantCode)
			}
		})
	}
}

func TestRegisterBuiltinsDefinesCoreBindings(t *testing.T) {
	env := NewEnv(nil)
	builtins := RegisterBuiltins(env, io.Discard, strings.NewReader(""))
	if builtins == nil {
		t.Fatal("RegisterBuiltins returned nil")
	}

	classNames := []string{"Integer", "Float", "Array", "Range"}
	for _, name := range classNames {
		obj := mustGetEnvObject(t, env, name)
		if _, ok := obj.(*NtClass); !ok {
			t.Fatalf("%s = %T, want *NtClass", name, obj)
		}
	}

	fileStreamObj := mustGetEnvObject(t, env, "FileStream")
	if _, ok := fileStreamObj.(*NtFileStreamClass); !ok {
		t.Fatalf("FileStream = %T, want *NtFileStreamClass", fileStreamObj)
	}

	moduleNames := []string{"Math", "JSON", "HTTP", "Env", "Process"}
	for _, name := range moduleNames {
		obj := mustGetEnvObject(t, env, name)
		if _, ok := obj.(*NtModule); !ok {
			t.Fatalf("%s = %T, want *NtModule", name, obj)
		}
	}

	builtinNames := []string{"print", "println", "readLine", "clock", "exit"}
	for _, name := range builtinNames {
		obj := mustGetEnvObject(t, env, name)
		if _, ok := obj.(*NtBuiltinFunc); !ok {
			t.Fatalf("%s = %T, want *NtBuiltinFunc", name, obj)
		}
	}
}

func TestRegisterBuiltinsReadLineUsesProvidedReader(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader("first\nsecond\n"))

	readLine := mustGetEnvObject(t, env, "readLine")

	first, err := readLine.Send("call", nil)
	if err != nil {
		t.Fatalf("first readLine call failed: %v", err)
	}
	assertStringValue(t, first, "first")

	second, err := readLine.Send("call", nil)
	if err != nil {
		t.Fatalf("second readLine call failed: %v", err)
	}
	assertStringValue(t, second, "second")

	third, err := readLine.Send("call", nil)
	if err != nil {
		t.Fatalf("third readLine call failed: %v", err)
	}
	if third != NtNilValue {
		t.Fatalf("third readLine result = %v, want nil", third)
	}
}

func TestRegisterBuiltinsMathModuleDirect(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader(""))

	mathMod := mustGetModule(t, env, "Math")

	pi, err := mathMod.Send("pi", nil)
	if err != nil {
		t.Fatalf("Math.pi lookup failed: %v", err)
	}
	assertFloatValue(t, pi, 3.141592653589793)

	eVal, err := mathMod.Send("e", nil)
	if err != nil {
		t.Fatalf("Math.e lookup failed: %v", err)
	}
	assertFloatValue(t, eVal, 2.718281828459045)

	tests := []struct {
		name     string
		selector string
		args     []Object
		assert   func(t *testing.T, obj Object)
	}{
		{
			name:     "floor",
			selector: "floor",
			args:     []Object{NewFloat(3.7)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 3)
			},
		},
		{
			name:     "ceil negative",
			selector: "ceil",
			args:     []Object{NewFloat(-1.5)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, -1)
			},
		},
		{
			name:     "round",
			selector: "round",
			args:     []Object{NewFloat(2.5)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 3)
			},
		},
		{
			name:     "abs integer",
			selector: "abs",
			args:     []Object{NewInteger(-42)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 42)
			},
		},
		{
			name:     "abs negative one",
			selector: "abs",
			args:     []Object{NewInteger(-1)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 1)
			},
		},
		{
			name:     "abs zero",
			selector: "abs",
			args:     []Object{NewInteger(0)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 0)
			},
		},
		{
			name:     "abs float",
			selector: "abs",
			args:     []Object{NewFloat(-3.5)},
			assert: func(t *testing.T, obj Object) {
				assertFloatValue(t, obj, 3.5)
			},
		},
		{
			name:     "min floats",
			selector: "min",
			args:     []Object{NewFloat(1.5), NewFloat(2.5)},
			assert: func(t *testing.T, obj Object) {
				assertFloatValue(t, obj, 1.5)
			},
		},
		{
			name:     "min integers",
			selector: "min",
			args:     []Object{NewInteger(3), NewInteger(7)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 3)
			},
		},
		{
			name:     "max integers first larger",
			selector: "max",
			args:     []Object{NewInteger(9), NewInteger(3)},
			assert: func(t *testing.T, obj Object) {
				assertIntegerValue(t, obj, 9)
			},
		},
		{
			name:     "max floats",
			selector: "max",
			args:     []Object{NewFloat(1.5), NewFloat(2.5)},
			assert: func(t *testing.T, obj Object) {
				assertFloatValue(t, obj, 2.5)
			},
		},
		{
			name:     "pow int and float",
			selector: "pow",
			args:     []Object{NewInteger(2), NewFloat(3)},
			assert: func(t *testing.T, obj Object) {
				assertFloatValue(t, obj, 8)
			},
		},
		{
			name:     "pow float and int",
			selector: "pow",
			args:     []Object{NewFloat(2.5), NewInteger(2)},
			assert: func(t *testing.T, obj Object) {
				assertFloatValue(t, obj, 6.25)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := mathMod.Call(tc.selector, tc.args)
			if err != nil {
				t.Fatalf("Math.%s failed: %v", tc.selector, err)
			}
			tc.assert(t, got)
		})
	}

	t.Run("min integer equal returns second object", func(t *testing.T) {
		first := NewInteger(5)
		second := NewInteger(5)
		got, err := mathMod.Call("min", []Object{first, second})
		if err != nil {
			t.Fatalf("Math.min failed: %v", err)
		}
		assertSameObject(t, got, second)
	})

	t.Run("max integer equal returns second object", func(t *testing.T) {
		first := NewInteger(5)
		second := NewInteger(5)
		got, err := mathMod.Call("max", []Object{first, second})
		if err != nil {
			t.Fatalf("Math.max failed: %v", err)
		}
		assertSameObject(t, got, second)
	})

	t.Run("abs zero returns original object", func(t *testing.T) {
		zero := NewInteger(0)
		got, err := mathMod.Call("abs", []Object{zero})
		if err != nil {
			t.Fatalf("Math.abs failed: %v", err)
		}
		assertSameObject(t, got, zero)
	})
}

func TestRegisterBuiltinsMathErrorsDirect(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader(""))

	mathMod := mustGetModule(t, env, "Math")

	tests := []struct {
		name     string
		selector string
		args     []Object
		wantErr  string
	}{
		{"floor arity", "floor", nil, "Math.floor expects exactly 1 argument"},
		{"floor type", "floor", []Object{NewString("bad")}, "Math.floor expects NtFloat"},
		{"ceil arity", "ceil", nil, "Math.ceil expects exactly 1 argument"},
		{"ceil type", "ceil", []Object{NewString("bad")}, "Math.ceil expects NtFloat"},
		{"round arity", "round", nil, "Math.round expects exactly 1 argument"},
		{"round type", "round", []Object{NewString("bad")}, "Math.round expects NtFloat"},
		{"abs arity", "abs", nil, "Math.abs expects exactly 1 argument"},
		{"abs type", "abs", []Object{NewString("bad")}, "Math.abs expects a number"},
		{"min arity", "min", []Object{NewInteger(1)}, "Math.min expects exactly 2 arguments"},
		{"min mixed", "min", []Object{NewInteger(1), NewFloat(2)}, "Math.min: both arguments must be the same type"},
		{"min float mixed", "min", []Object{NewFloat(1.5), NewInteger(2)}, "Math.min: both arguments must be the same type"},
		{"max arity", "max", []Object{NewInteger(1)}, "Math.max expects exactly 2 arguments"},
		{"max mixed", "max", []Object{NewInteger(1), NewFloat(2)}, "Math.max: both arguments must be the same type"},
		{"max float mixed", "max", []Object{NewFloat(2.5), NewInteger(2)}, "Math.max: both arguments must be the same type"},
		{"max bad type", "max", []Object{NewString("bad"), NewString("worse")}, "Math.max expects a number"},
		{"pow arity", "pow", []Object{NewInteger(2)}, "Math.pow expects exactly 2 arguments"},
		{"pow bad base", "pow", []Object{NewString("bad"), NewInteger(2)}, "Math.pow expects a number"},
		{"pow bad exponent", "pow", []Object{NewInteger(2), NewString("bad")}, "Math.pow expects a number"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := mathMod.Call(tc.selector, tc.args)
			if err == nil {
				t.Fatalf("Math.%s expected error", tc.selector)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Math.%s error = %q, want substring %q", tc.selector, err.Error(), tc.wantErr)
			}
		})
	}
}

func TestRegisterBuiltinsJSONModuleDirect(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader(""))

	jsonMod := mustGetModule(t, env, "JSON")

	parsed, err := jsonMod.Call("parse", []Object{NewString(`{"name":"newtalk","value":42}`)})
	if err != nil {
		t.Fatalf("JSON.parse failed: %v", err)
	}
	parsedEntries := mustDictEntriesByKey(t, parsed)
	assertStringValue(t, parsedEntries["name"], "newtalk")
	assertIntegerValue(t, parsedEntries["value"], 42)

	stringified, err := jsonMod.Call("stringify", []Object{NewDict([]NtDictEntry{
		{Key: NewString("a"), Value: NewInteger(1)},
	})})
	if err != nil {
		t.Fatalf("JSON.stringify failed: %v", err)
	}
	assertStringValue(t, stringified, `{"a":1}`)
}

func TestRegisterBuiltinsJSONErrorsDirect(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader(""))

	jsonMod := mustGetModule(t, env, "JSON")

	tests := []struct {
		name     string
		selector string
		args     []Object
		wantErr  string
	}{
		{"parse arity", "parse", nil, "JSON.parse expects exactly 1 argument"},
		{"parse type", "parse", []Object{NewInteger(42)}, "JSON.parse expects string"},
		{"parse invalid", "parse", []Object{NewString("not json")}, "JSON.parse:"},
		{"stringify arity", "stringify", nil, "JSON.stringify expects exactly 1 argument"},
		{"stringify too many", "stringify", []Object{NewInteger(1), NewInteger(2)}, "JSON.stringify expects exactly 1 argument"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := jsonMod.Call(tc.selector, tc.args)
			if err == nil {
				t.Fatalf("JSON.%s expected error", tc.selector)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("JSON.%s error = %q, want substring %q", tc.selector, err.Error(), tc.wantErr)
			}
		})
	}

	t.Run("stringify marshal error", func(t *testing.T) {
		_, err := jsonMod.Call("stringify", []Object{NewFloat(math.NaN())})
		if err == nil {
			t.Fatal("JSON.stringify expected marshal error")
		}
		if !strings.Contains(err.Error(), "JSON.stringify:") {
			t.Fatalf("JSON.stringify error = %q, want JSON.stringify prefix", err.Error())
		}
	})
}

func TestRegisterBuiltinsEnvModuleDirect(t *testing.T) {
	t.Setenv("NEWTALK_BUILTINS_GET_KEY", "value-from-env")
	t.Setenv("NEWTALK_BUILTINS_ALL_KEY", "visible-in-all")
	t.Setenv("NEWTALK_BUILTINS_SPLIT_KEY", "left=right")

	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader(""))

	envMod := mustGetModule(t, env, "Env")

	got, err := envMod.Call("get", []Object{NewString("NEWTALK_BUILTINS_GET_KEY")})
	if err != nil {
		t.Fatalf("Env.get failed: %v", err)
	}
	assertStringValue(t, got, "value-from-env")

	missing, err := envMod.Call("get", []Object{NewString("NEWTALK_BUILTINS_MISSING_KEY")})
	if err != nil {
		t.Fatalf("Env.get missing failed: %v", err)
	}
	if missing != NtNilValue {
		t.Fatalf("Env.get missing = %v, want nil", missing)
	}

	_, err = envMod.Call("set", []Object{NewString("NEWTALK_BUILTINS_GET_KEY"), NewString("updated")})
	if err != nil {
		t.Fatalf("Env.set failed: %v", err)
	}

	updated, ok := os.LookupEnv("NEWTALK_BUILTINS_GET_KEY")
	if !ok {
		t.Fatal("expected updated env var to exist")
	}
	if updated != "updated" {
		t.Fatalf("updated env var = %q, want %q", updated, "updated")
	}

	all, err := envMod.Call("all", nil)
	if err != nil {
		t.Fatalf("Env.all failed: %v", err)
	}
	allEntries := mustDictEntriesByKey(t, all)
	assertStringValue(t, allEntries["NEWTALK_BUILTINS_ALL_KEY"], "visible-in-all")
	assertStringValue(t, allEntries["NEWTALK_BUILTINS_SPLIT_KEY"], "left=right")
}

func TestRegisterBuiltinsEnvErrorsDirect(t *testing.T) {
	env := NewEnv(nil)
	RegisterBuiltins(env, io.Discard, strings.NewReader(""))

	envMod := mustGetModule(t, env, "Env")

	tests := []struct {
		name     string
		selector string
		args     []Object
		wantErr  string
	}{
		{"get arity", "get", nil, "Env.get expects exactly 1 argument"},
		{"get type", "get", []Object{NewInteger(42)}, "Env.get expects string"},
		{"set arity", "set", []Object{NewString("X")}, "Env.set expects exactly 2 arguments"},
		{"set bad name", "set", []Object{NewInteger(42), NewString("value")}, "Env.set expects string name"},
		{"set bad value", "set", []Object{NewString("X"), NewInteger(42)}, "Env.set expects string value"},
		{"set invalid env name", "set", []Object{NewString("A=B"), NewString("value")}, "Env.set:"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := envMod.Call(tc.selector, tc.args)
			if err == nil {
				t.Fatalf("Env.%s expected error", tc.selector)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Env.%s error = %q, want substring %q", tc.selector, err.Error(), tc.wantErr)
			}
		})
	}
}

func TestRegisterBuiltinsHTTPGetUsesInjectedClient(t *testing.T) {
	client := &fakeHTTPClient{
		response: &http.Response{
			StatusCode: 201,
			Body:       io.NopCloser(strings.NewReader("payload")),
		},
	}
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		HTTPClient: client,
	})

	httpObj, err := env.Get("HTTP")
	if err != nil {
		t.Fatalf("expected HTTP to be defined, got error: %v", err)
	}
	httpMod := httpObj.(*NtModule)
	getFn, ok := httpMod.Get("get")
	if !ok {
		t.Fatal("missing HTTP.get")
	}

	result, err := getFn.Send("call", []Object{NewString("https://example.com/test")})
	if err != nil {
		t.Fatalf("HTTP.get call failed: %v", err)
	}

	if len(client.requests) != 1 {
		t.Fatalf("len(requests) = %d, want 1", len(client.requests))
	}
	if client.requests[0].Method != http.MethodGet {
		t.Fatalf("method = %q, want %q", client.requests[0].Method, http.MethodGet)
	}
	if client.requests[0].URL.String() != "https://example.com/test" {
		t.Fatalf("url = %q, want %q", client.requests[0].URL.String(), "https://example.com/test")
	}

	dictResult, ok := result.(*NtDict)
	if !ok {
		t.Fatalf("HTTP.get returned %T, want *NtDict", result)
	}
	found := map[string]Object{}
	for _, entry := range dictResult.Entries {
		found[entry.Key.(*NtString).Value] = entry.Value
	}
	if found["status"].(*NtInteger).Value != 201 {
		t.Fatalf("status = %v, want 201", found["status"])
	}
	if found["body"].(*NtString).Value != "payload" {
		t.Fatalf("body = %q, want %q", found["body"].(*NtString).Value, "payload")
	}
}

func TestRegisterBuiltinsHTTPPostUsesInjectedClient(t *testing.T) {
	client := &fakeHTTPClient{
		response: &http.Response{
			StatusCode: 202,
			Body:       io.NopCloser(strings.NewReader("created")),
		},
	}
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		HTTPClient: client,
	})

	httpObj, err := env.Get("HTTP")
	if err != nil {
		t.Fatalf("expected HTTP to be defined, got error: %v", err)
	}
	httpMod := httpObj.(*NtModule)
	postFn, ok := httpMod.Get("post")
	if !ok {
		t.Fatal("missing HTTP.post")
	}

	result, err := postFn.Send("call", []Object{
		NewString("https://example.com/create"),
		NewString("{\"name\":\"newtalk\"}"),
		NewString("application/custom+json"),
	})
	if err != nil {
		t.Fatalf("HTTP.post call failed: %v", err)
	}

	if len(client.requests) != 1 {
		t.Fatalf("len(requests) = %d, want 1", len(client.requests))
	}
	if client.requests[0].Method != http.MethodPost {
		t.Fatalf("method = %q, want %q", client.requests[0].Method, http.MethodPost)
	}
	if client.requests[0].URL.String() != "https://example.com/create" {
		t.Fatalf("url = %q, want %q", client.requests[0].URL.String(), "https://example.com/create")
	}
	if client.requests[0].Header.Get("Content-Type") != "application/custom+json" {
		t.Fatalf("content type = %q, want %q", client.requests[0].Header.Get("Content-Type"), "application/custom+json")
	}
	body, err := io.ReadAll(client.requests[0].Body)
	if err != nil {
		t.Fatalf("reading request body: %v", err)
	}
	if string(body) != "{\"name\":\"newtalk\"}" {
		t.Fatalf("body = %q, want %q", string(body), "{\"name\":\"newtalk\"}")
	}

	dictResult, ok := result.(*NtDict)
	if !ok {
		t.Fatalf("HTTP.post returned %T, want *NtDict", result)
	}
	found := map[string]Object{}
	for _, entry := range dictResult.Entries {
		found[entry.Key.(*NtString).Value] = entry.Value
	}
	if found["status"].(*NtInteger).Value != 202 {
		t.Fatalf("status = %v, want 202", found["status"])
	}
	if found["body"].(*NtString).Value != "created" {
		t.Fatalf("body = %q, want %q", found["body"].(*NtString).Value, "created")
	}
}

func TestRegisterBuiltinsHTTPPostUsesDefaultContentTypeWithTwoArgs(t *testing.T) {
	client := &fakeHTTPClient{
		response: &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader("ok")),
		},
	}
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		HTTPClient: client,
	})

	httpMod := mustGetModule(t, env, "HTTP")
	result, err := httpMod.Call("post", []Object{
		NewString("https://example.com/default"),
		NewString("{}"),
	})
	if err != nil {
		t.Fatalf("HTTP.post with default content type failed: %v", err)
	}

	if len(client.requests) != 1 {
		t.Fatalf("len(requests) = %d, want 1", len(client.requests))
	}
	if client.requests[0].Header.Get("Content-Type") != "application/json" {
		t.Fatalf("content type = %q, want %q", client.requests[0].Header.Get("Content-Type"), "application/json")
	}
	entries := mustDictEntriesByKey(t, result)
	assertIntegerValue(t, entries["status"], 200)
	assertStringValue(t, entries["body"], "ok")
}

func TestRegisterBuiltinsHTTPErrorsDirect(t *testing.T) {
	t.Run("get errors", func(t *testing.T) {
		tests := []struct {
			name    string
			client  *fakeHTTPClient
			args    []Object
			wantErr string
		}{
			{name: "no args", args: nil, wantErr: "HTTP.get expects at least 1 argument"},
			{name: "bad type", args: []Object{NewInteger(1)}, wantErr: "HTTP.get expects string url"},
			{name: "invalid url", args: []Object{NewString("://bad-url")}, wantErr: "HTTP.get:"},
			{name: "client error", client: &fakeHTTPClient{err: fmt.Errorf("boom")}, args: []Object{NewString("https://example.com")}, wantErr: "HTTP.get: boom"},
			{
				name:    "body read error",
				client:  &fakeHTTPClient{response: &http.Response{StatusCode: 200, Body: &errReadCloser{err: fmt.Errorf("body read failed")}}},
				args:    []Object{NewString("https://example.com")},
				wantErr: "HTTP.get: reading body: body read failed",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				env := NewEnv(nil)
				RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
					HTTPClient: tc.client,
				})
				httpMod := mustGetModule(t, env, "HTTP")
				_, err := httpMod.Call("get", tc.args)
				if err == nil {
					t.Fatal("HTTP.get expected error")
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("HTTP.get error = %q, want substring %q", err.Error(), tc.wantErr)
				}
			})
		}
	})

	t.Run("post errors", func(t *testing.T) {
		tests := []struct {
			name    string
			client  *fakeHTTPClient
			args    []Object
			wantErr string
		}{
			{name: "no args", args: nil, wantErr: "HTTP.post expects at least 2 arguments"},
			{name: "one arg", args: []Object{NewString("https://example.com")}, wantErr: "HTTP.post expects at least 2 arguments"},
			{name: "bad url type", args: []Object{NewInteger(1), NewString("{}")}, wantErr: "HTTP.post expects string url"},
			{name: "bad body type", args: []Object{NewString("https://example.com"), NewInteger(1)}, wantErr: "HTTP.post expects string body"},
			{name: "invalid url", args: []Object{NewString("://bad-url"), NewString("{}")}, wantErr: "HTTP.post:"},
			{name: "client error", client: &fakeHTTPClient{err: fmt.Errorf("boom")}, args: []Object{NewString("https://example.com"), NewString("{}")}, wantErr: "HTTP.post: boom"},
			{
				name:    "body read error",
				client:  &fakeHTTPClient{response: &http.Response{StatusCode: 200, Body: &errReadCloser{err: fmt.Errorf("body read failed")}}},
				args:    []Object{NewString("https://example.com"), NewString("{}")},
				wantErr: "HTTP.post: reading body: body read failed",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				env := NewEnv(nil)
				RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
					HTTPClient: tc.client,
				})
				httpMod := mustGetModule(t, env, "HTTP")
				_, err := httpMod.Call("post", tc.args)
				if err == nil {
					t.Fatal("HTTP.post expected error")
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("HTTP.post error = %q, want substring %q", err.Error(), tc.wantErr)
				}
			})
		}
	})
}

func TestRegisterBuiltinsProcessExecUsesInjectedRunner(t *testing.T) {
	runner := &fakeProcessRunner{
		result: ProcessResult{
			Stdout:   "out",
			Stderr:   "err",
			ExitCode: 7,
		},
	}
	env := NewEnv(nil)
	RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
		ProcessRunner: runner,
	})

	processObj, err := env.Get("Process")
	if err != nil {
		t.Fatalf("expected Process to be defined, got error: %v", err)
	}
	processMod := processObj.(*NtModule)
	execFn, ok := processMod.Get("exec")
	if !ok {
		t.Fatal("missing Process.exec")
	}

	result, err := execFn.Send("call", []Object{NewString("echo hello")})
	if err != nil {
		t.Fatalf("Process.exec call failed: %v", err)
	}

	if len(runner.commands) != 1 {
		t.Fatalf("len(commands) = %d, want 1", len(runner.commands))
	}
	if runner.commands[0] != "echo hello" {
		t.Fatalf("command = %q, want %q", runner.commands[0], "echo hello")
	}

	dictResult, ok := result.(*NtDict)
	if !ok {
		t.Fatalf("Process.exec returned %T, want *NtDict", result)
	}
	found := map[string]Object{}
	for _, entry := range dictResult.Entries {
		found[entry.Key.(*NtString).Value] = entry.Value
	}
	if found["stdout"].(*NtString).Value != "out" {
		t.Fatalf("stdout = %q, want %q", found["stdout"].(*NtString).Value, "out")
	}
	if found["stderr"].(*NtString).Value != "err" {
		t.Fatalf("stderr = %q, want %q", found["stderr"].(*NtString).Value, "err")
	}
	if found["exitCode"].(*NtInteger).Value != 7 {
		t.Fatalf("exitCode = %v, want 7", found["exitCode"])
	}
}

func TestRegisterBuiltinsProcessErrorsDirect(t *testing.T) {
	t.Run("exec errors", func(t *testing.T) {
		tests := []struct {
			name    string
			runner  *fakeProcessRunner
			args    []Object
			wantErr string
		}{
			{name: "no args", args: nil, wantErr: "Process.exec expects exactly 1 argument"},
			{name: "bad type", args: []Object{NewInteger(1)}, wantErr: "Process.exec expects string command"},
			{name: "runner error", runner: &fakeProcessRunner{err: fmt.Errorf("boom")}, args: []Object{NewString("echo hello")}, wantErr: "Process.exec: boom"},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				env := NewEnv(nil)
				RegisterBuiltinsWithServices(env, io.Discard, strings.NewReader(""), RuntimeServices{
					ProcessRunner: tc.runner,
				})
				processMod := mustGetModule(t, env, "Process")
				_, err := processMod.Call("exec", tc.args)
				if err == nil {
					t.Fatal("Process.exec expected error")
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Process.exec error = %q, want substring %q", err.Error(), tc.wantErr)
				}
			})
		}
	})

	t.Run("args mirrors os.Args", func(t *testing.T) {
		oldArgs := os.Args
		t.Cleanup(func() {
			os.Args = oldArgs
		})
		os.Args = []string{"newtalk", "script.nt", "--flag"}

		env := NewEnv(nil)
		RegisterBuiltins(env, io.Discard, strings.NewReader(""))
		processMod := mustGetModule(t, env, "Process")

		result, err := processMod.Call("args", nil)
		if err != nil {
			t.Fatalf("Process.args failed: %v", err)
		}

		arr, ok := result.(*NtArray)
		if !ok {
			t.Fatalf("Process.args returned %T, want *NtArray", result)
		}
		if len(arr.Elements) != 3 {
			t.Fatalf("len(args) = %d, want 3", len(arr.Elements))
		}
		assertStringValue(t, arr.Elements[0], "newtalk")
		assertStringValue(t, arr.Elements[1], "script.nt")
		assertStringValue(t, arr.Elements[2], "--flag")
	})
}

// ---------------------------------------------------------------------------
// jsonToNewtalk tests
// ---------------------------------------------------------------------------

func TestJsonToNewtalkNil(t *testing.T) {
	obj, err := jsonToNewtalk(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if obj != NtNilValue {
		t.Errorf("expected NtNilValue, got %T (%v)", obj, obj)
	}
}

func TestJsonToNewtalkBool(t *testing.T) {
	tests := []struct {
		input bool
		want  bool
	}{
		{true, true},
		{false, false},
	}
	for _, tc := range tests {
		obj, err := jsonToNewtalk(tc.input)
		if err != nil {
			t.Fatalf("unexpected error for %v: %v", tc.input, err)
		}
		b, ok := obj.(*NtBool)
		if !ok {
			t.Fatalf("expected *NtBool, got %T", obj)
		}
		if b.Value != tc.want {
			t.Errorf("got %v, want %v", b.Value, tc.want)
		}
	}
}

func TestJsonToNewtalkIntegerLikeFloat(t *testing.T) {
	obj, err := jsonToNewtalk(float64(42))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	n, ok := obj.(*NtInteger)
	if !ok {
		t.Fatalf("expected *NtInteger for integer-like float64, got %T", obj)
	}
	if n.Value != 42 {
		t.Errorf("got %d, want 42", n.Value)
	}
}

func TestJsonToNewtalkFloat(t *testing.T) {
	obj, err := jsonToNewtalk(float64(3.14))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	f, ok := obj.(*NtFloat)
	if !ok {
		t.Fatalf("expected *NtFloat, got %T", obj)
	}
	if f.Value != 3.14 {
		t.Errorf("got %g, want 3.14", f.Value)
	}
}

func TestJsonToNewtalkString(t *testing.T) {
	obj, err := jsonToNewtalk("hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := obj.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString, got %T", obj)
	}
	if s.Value != "hello" {
		t.Errorf("got %q, want %q", s.Value, "hello")
	}
}

func TestJsonToNewtalkArray(t *testing.T) {
	input := []interface{}{float64(1), "two", true}
	obj, err := jsonToNewtalk(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	arr, ok := obj.(*NtArray)
	if !ok {
		t.Fatalf("expected *NtArray, got %T", obj)
	}
	if len(arr.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(arr.Elements))
	}
	if arr.Elements[0].(*NtInteger).Value != 1 {
		t.Errorf("element 0: got %v, want 1", arr.Elements[0])
	}
	if arr.Elements[1].(*NtString).Value != "two" {
		t.Errorf("element 1: got %v, want \"two\"", arr.Elements[1])
	}
	if arr.Elements[2].(*NtBool).Value != true {
		t.Errorf("element 2: got %v, want true", arr.Elements[2])
	}
}

func TestJsonToNewtalkDict(t *testing.T) {
	input := map[string]interface{}{
		"name": "Alice",
		"age":  float64(30),
	}
	obj, err := jsonToNewtalk(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	d, ok := obj.(*NtDict)
	if !ok {
		t.Fatalf("expected *NtDict, got %T", obj)
	}
	if len(d.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(d.Entries))
	}
	// Dict entry order is not guaranteed by map iteration,
	// so check by looking up keys.
	found := map[string]Object{}
	for _, e := range d.Entries {
		found[e.Key.(*NtString).Value] = e.Value
	}
	if found["name"].(*NtString).Value != "Alice" {
		t.Errorf("name: got %v, want Alice", found["name"])
	}
	if found["age"].(*NtInteger).Value != 30 {
		t.Errorf("age: got %v, want 30", found["age"])
	}
}

func TestJsonToNewtalkNestedStructure(t *testing.T) {
	input := map[string]interface{}{
		"items": []interface{}{
			map[string]interface{}{"id": float64(1), "name": "first"},
			map[string]interface{}{"id": float64(2), "name": "second"},
		},
		"total": float64(2),
	}
	obj, err := jsonToNewtalk(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	d, ok := obj.(*NtDict)
	if !ok {
		t.Fatalf("expected *NtDict, got %T", obj)
	}

	found := map[string]Object{}
	for _, e := range d.Entries {
		found[e.Key.(*NtString).Value] = e.Value
	}

	items, ok := found["items"].(*NtArray)
	if !ok {
		t.Fatalf("expected items to be *NtArray, got %T", found["items"])
	}
	if len(items.Elements) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items.Elements))
	}

	first, ok := items.Elements[0].(*NtDict)
	if !ok {
		t.Fatalf("expected first item to be *NtDict, got %T", items.Elements[0])
	}
	firstEntries := map[string]Object{}
	for _, e := range first.Entries {
		firstEntries[e.Key.(*NtString).Value] = e.Value
	}
	if firstEntries["id"].(*NtInteger).Value != 1 {
		t.Errorf("first.id: got %v, want 1", firstEntries["id"])
	}
	if firstEntries["name"].(*NtString).Value != "first" {
		t.Errorf("first.name: got %v, want \"first\"", firstEntries["name"])
	}
}

func TestJsonToNewtalkUnknownTypeFallback(t *testing.T) {
	// Passing a type not handled by the switch (e.g., int) should
	// produce a string representation via the default case.
	obj, err := jsonToNewtalk(42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s, ok := obj.(*NtString)
	if !ok {
		t.Fatalf("expected *NtString for unknown type, got %T", obj)
	}
	if s.Value != "42" {
		t.Errorf("got %q, want \"42\"", s.Value)
	}
}

// ---------------------------------------------------------------------------
// newtalkToGo tests
// ---------------------------------------------------------------------------

func TestNewtalkToGoNil(t *testing.T) {
	result := newtalkToGo(NtNilValue)
	if result != nil {
		t.Errorf("expected nil, got %v", result)
	}
}

func TestNewtalkToGoBool(t *testing.T) {
	tests := []struct {
		input *NtBool
		want  bool
	}{
		{NewBool(true), true},
		{NewBool(false), false},
	}
	for _, tc := range tests {
		result := newtalkToGo(tc.input)
		b, ok := result.(bool)
		if !ok {
			t.Fatalf("expected bool, got %T", result)
		}
		if b != tc.want {
			t.Errorf("got %v, want %v", b, tc.want)
		}
	}
}

func TestNewtalkToGoInteger(t *testing.T) {
	result := newtalkToGo(NewInteger(42))
	n, ok := result.(int64)
	if !ok {
		t.Fatalf("expected int64, got %T", result)
	}
	if n != 42 {
		t.Errorf("got %d, want 42", n)
	}
}

func TestNewtalkToGoFloat(t *testing.T) {
	result := newtalkToGo(NewFloat(3.14))
	f, ok := result.(float64)
	if !ok {
		t.Fatalf("expected float64, got %T", result)
	}
	if f != 3.14 {
		t.Errorf("got %g, want 3.14", f)
	}
}

func TestNewtalkToGoString(t *testing.T) {
	result := newtalkToGo(NewString("hello"))
	s, ok := result.(string)
	if !ok {
		t.Fatalf("expected string, got %T", result)
	}
	if s != "hello" {
		t.Errorf("got %q, want %q", s, "hello")
	}
}

func TestNewtalkToGoArray(t *testing.T) {
	arr := NewArray([]Object{NewInteger(1), NewString("two"), NewBool(true)})
	result := newtalkToGo(arr)
	goArr, ok := result.([]interface{})
	if !ok {
		t.Fatalf("expected []interface{}, got %T", result)
	}
	if len(goArr) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(goArr))
	}
	if goArr[0].(int64) != 1 {
		t.Errorf("element 0: got %v, want 1", goArr[0])
	}
	if goArr[1].(string) != "two" {
		t.Errorf("element 1: got %v, want \"two\"", goArr[1])
	}
	if goArr[2].(bool) != true {
		t.Errorf("element 2: got %v, want true", goArr[2])
	}
}

func TestNewtalkToGoDict(t *testing.T) {
	d := NewDict([]NtDictEntry{
		{Key: NewString("name"), Value: NewString("Alice")},
		{Key: NewString("age"), Value: NewInteger(30)},
	})
	result := newtalkToGo(d)
	goMap, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map[string]interface{}, got %T", result)
	}
	if goMap["name"].(string) != "Alice" {
		t.Errorf("name: got %v, want Alice", goMap["name"])
	}
	if goMap["age"].(int64) != 30 {
		t.Errorf("age: got %v, want 30", goMap["age"])
	}
}

func TestNewtalkToGoUnknownType(t *testing.T) {
	// Types not explicitly handled should fall through to .String()
	sym := &NtSymbol{Name: "test"}
	result := newtalkToGo(sym)
	s, ok := result.(string)
	if !ok {
		t.Fatalf("expected string for unknown type, got %T", result)
	}
	if s != ":test" {
		t.Errorf("got %q, want \":test\"", s)
	}
}
