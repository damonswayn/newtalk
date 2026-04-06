package runtime

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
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
