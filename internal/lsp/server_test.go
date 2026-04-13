package lsp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// --- Handle tests ---

func TestHandle_Initialize(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(1),
		Method:  "initialize",
		Params:  json.RawMessage(`{}`),
	})

	if resp == nil {
		t.Fatal("expected response for initialize")
	}
	if resp.ID != float64(1) {
		t.Errorf("response ID: got %v, want 1", resp.ID)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	result, ok := resp.Result.(InitializeResult)
	if !ok {
		t.Fatalf("result type: got %T, want InitializeResult", resp.Result)
	}
	if result.Capabilities.TextDocumentSync != 1 {
		t.Errorf("TextDocumentSync: got %d, want 1", result.Capabilities.TextDocumentSync)
	}
	if !result.Capabilities.HoverProvider {
		t.Error("expected HoverProvider to be true")
	}
	if !result.Capabilities.DefinitionProvider {
		t.Error("expected DefinitionProvider to be true")
	}
	if !result.Capabilities.DocumentSymbolProvider {
		t.Error("expected DocumentSymbolProvider to be true")
	}
	if !result.Capabilities.CompletionProvider {
		t.Error("expected CompletionProvider to be true")
	}
	if !result.Capabilities.ReferencesProvider {
		t.Error("expected ReferencesProvider to be true")
	}
	if !result.Capabilities.RenameProvider {
		t.Error("expected RenameProvider to be true")
	}
}

func TestHandle_Initialized(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "initialized",
	})
	if resp != nil {
		t.Error("expected nil response for initialized notification")
	}
}

func TestHandle_Shutdown(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(99),
		Method:  "shutdown",
	})

	if resp == nil {
		t.Fatal("expected response for shutdown")
	}
	if resp.ID != float64(99) {
		t.Errorf("response ID: got %v, want 99", resp.ID)
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
}

func TestHandle_Exit(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "exit",
	})
	if resp != nil {
		t.Error("expected nil response for exit notification")
	}
}

func TestHandle_UnknownMethod_Request(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(5),
		Method:  "textDocument/formatting",
	})

	if resp == nil {
		t.Fatal("expected error response for unknown request method")
	}
	if resp.Error == nil {
		t.Fatal("expected Error field to be set")
	}
	if resp.Error.Code != -32601 {
		t.Errorf("error code: got %d, want -32601", resp.Error.Code)
	}
	if !strings.Contains(resp.Error.Message, "textDocument/formatting") {
		t.Errorf("error message should mention the method, got: %q", resp.Error.Message)
	}
}

func TestHandle_UnknownMethod_Notification(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "$/cancelRequest",
	})
	if resp != nil {
		t.Error("expected nil response for unknown notification")
	}
}

// --- Document lifecycle tests ---

func TestHandle_DidOpen_PublishesDiagnostics(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 42"}}`),
	})

	// Valid source should still produce a publishDiagnostics notification (with empty diagnostics).
	output := out.String()
	if !strings.Contains(output, "publishDiagnostics") {
		t.Error("expected publishDiagnostics notification on didOpen")
	}
}

func TestHandle_DidOpen_InvalidSource_PublishesDiagnostics(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///bad.nt","text":"let = bad"}}`),
	})

	output := out.String()
	if !strings.Contains(output, "publishDiagnostics") {
		t.Error("expected publishDiagnostics notification for invalid source")
	}

	// Parse the notification from the output to verify diagnostics content.
	diagNotif := extractNotification(t, output)
	if diagNotif == nil {
		t.Fatal("could not extract diagnostics notification")
	}

	var params PublishDiagnosticsParams
	raw, _ := json.Marshal(diagNotif.Params)
	if err := json.Unmarshal(raw, &params); err != nil {
		t.Fatalf("failed to unmarshal diagnostics params: %v", err)
	}
	if params.URI != "file:///bad.nt" {
		t.Errorf("diagnostics URI: got %q, want %q", params.URI, "file:///bad.nt")
	}
	if len(params.Diagnostics) == 0 {
		t.Error("expected at least one diagnostic for invalid source")
	}
	if len(params.Diagnostics) > 0 && params.Diagnostics[0].Source != "newtalk" {
		t.Errorf("diagnostic source: got %q, want %q", params.Diagnostics[0].Source, "newtalk")
	}
}

func TestHandle_DidChange_UpdatesDiagnostics(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	// Open a valid file first.
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 1"}}`),
	})

	out.Reset()

	// Change to invalid content.
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didChange",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"contentChanges":[{"text":"let = oops"}]}`),
	})

	output := out.String()
	if !strings.Contains(output, "publishDiagnostics") {
		t.Error("expected publishDiagnostics after didChange")
	}
}

func TestHandle_DidClose_CleansUp(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 42"}}`),
	})

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didClose",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"}}`),
	})

	server.mu.Lock()
	_, hasDoc := server.documents["file:///test.nt"]
	_, hasSym := server.symbols["file:///test.nt"]
	_, hasTok := server.allTokens["file:///test.nt"]
	server.mu.Unlock()

	if hasDoc {
		t.Error("document should have been removed on close")
	}
	if hasSym {
		t.Error("symbols should have been removed on close")
	}
	if hasTok {
		t.Error("tokens should have been removed on close")
	}
}

// --- Hover tests ---

func TestHandle_Hover_Found(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"func greet(name) { }"}}`),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(2),
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":5}}`),
	})

	if resp == nil {
		t.Fatal("expected hover response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	if resp.Result == nil {
		t.Fatal("expected hover result")
	}

	// Marshal/unmarshal to get the concrete type.
	raw, _ := json.Marshal(resp.Result)
	var hover Hover
	if err := json.Unmarshal(raw, &hover); err != nil {
		t.Fatalf("failed to unmarshal hover: %v", err)
	}
	if !strings.Contains(hover.Contents.Value, "func greet(name)") {
		t.Errorf("hover value: got %q, want it to contain %q", hover.Contents.Value, "func greet(name)")
	}
}

func TestHandle_Hover_NotFound(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 42"}}`),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(3),
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":99,"character":0}}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	// Null result means "no hover info" per LSP spec.
	if resp.Result != nil {
		raw, _ := json.Marshal(resp.Result)
		if string(raw) != "null" {
			t.Errorf("expected null result for no hover, got: %s", raw)
		}
	}
}

func TestHandle_Hover_UnknownDocument(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(4),
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///unknown.nt"},"position":{"line":0,"character":0}}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.Error != nil {
		t.Errorf("expected no error for unknown document, got: %v", resp.Error)
	}
}

func TestHandle_Hover_MethodWithOwner(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `class Point {
    func init(x, y) { }
}`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	// "init" starts at line 2 (0-based: 1), some character offset.
	// We need to find the exact column. "init" is after "    func ".
	// "    func init" -- "init" starts at col 9 (0-based) = character 9.
	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(5),
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":1,"character":9}}`),
	})

	if resp == nil || resp.Result == nil {
		t.Fatal("expected hover response for method")
	}

	raw, _ := json.Marshal(resp.Result)
	var hover Hover
	json.Unmarshal(raw, &hover)

	if !strings.Contains(hover.Contents.Value, "Point") {
		t.Errorf("hover for method should mention owner 'Point', got: %q", hover.Contents.Value)
	}
}

func TestHandle_Hover_BuiltinModule(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `let value = Math.pi`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(6),
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":12}}`),
	})

	if resp == nil || resp.Result == nil {
		t.Fatal("expected builtin module hover response")
	}

	raw, _ := json.Marshal(resp.Result)
	var hover Hover
	if err := json.Unmarshal(raw, &hover); err != nil {
		t.Fatalf("failed to unmarshal hover: %v", err)
	}
	if !strings.Contains(hover.Contents.Value, "module Math") {
		t.Errorf("hover value: got %q, want it to contain %q", hover.Contents.Value, "module Math")
	}
}

func TestHandle_Hover_ReflectionSelector(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `let ok = "hello".respondsTo(:toUpper)`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(7),
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":18}}`),
	})

	if resp == nil || resp.Result == nil {
		t.Fatal("expected reflection selector hover response")
	}

	raw, _ := json.Marshal(resp.Result)
	var hover Hover
	if err := json.Unmarshal(raw, &hover); err != nil {
		t.Fatalf("failed to unmarshal hover: %v", err)
	}
	if !strings.Contains(hover.Contents.Value, "reflection respondsTo(selector) -> Bool") {
		t.Errorf("hover value: got %q, want it to contain reflection signature", hover.Contents.Value)
	}
}

// --- Definition tests ---

func TestHandle_Definition_Found(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"func greet(name) { }"}}`),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(10),
		Method:  "textDocument/definition",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":5}}`),
	})

	if resp == nil {
		t.Fatal("expected definition response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}
	if resp.Result == nil {
		t.Fatal("expected definition result")
	}

	raw, _ := json.Marshal(resp.Result)
	var loc Location
	if err := json.Unmarshal(raw, &loc); err != nil {
		t.Fatalf("failed to unmarshal location: %v", err)
	}
	if loc.URI != "file:///test.nt" {
		t.Errorf("location URI: got %q, want %q", loc.URI, "file:///test.nt")
	}
	// "func greet..." on line 1 (1-based), so LSP line 0.
	if loc.Range.Start.Line != 0 {
		t.Errorf("definition start line: got %d, want 0", loc.Range.Start.Line)
	}
}

func TestHandle_Definition_NotFound(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 42"}}`),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(11),
		Method:  "textDocument/definition",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":99,"character":0}}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
}

func TestHandle_Definition_ClassMethodUsesReceiverContext(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `class Point {
    class func new(x, y) { }
}
let point = Point.new(1, 2)`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(18),
		Method:  "textDocument/definition",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":3,"character":18}}`),
	})

	if resp == nil || resp.Error != nil || resp.Result == nil {
		t.Fatalf("expected definition response, got %+v", resp)
	}

	raw, _ := json.Marshal(resp.Result)
	var loc Location
	if err := json.Unmarshal(raw, &loc); err != nil {
		t.Fatalf("failed to unmarshal location: %v", err)
	}
	if loc.Range.Start.Line != 1 {
		t.Fatalf("definition line: got %d, want 1", loc.Range.Start.Line)
	}
}

func TestHandle_Definition_ModuleMemberUsesReceiverContext(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `module Geometry {
    func origin() { }
}
let point = Geometry.origin()`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(19),
		Method:  "textDocument/definition",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":3,"character":22}}`),
	})

	if resp == nil || resp.Error != nil || resp.Result == nil {
		t.Fatalf("expected definition response, got %+v", resp)
	}

	raw, _ := json.Marshal(resp.Result)
	var loc Location
	if err := json.Unmarshal(raw, &loc); err != nil {
		t.Fatalf("failed to unmarshal location: %v", err)
	}
	if loc.Range.Start.Line != 1 {
		t.Fatalf("definition line: got %d, want 1", loc.Range.Start.Line)
	}
}

func TestHandle_DocumentSymbol_Found(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `module Geometry {
    class Point {
        func init(x, y) { }
    }
    func origin() { }
}`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(12),
		Method:  "textDocument/documentSymbol",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"}}`),
	})

	if resp == nil {
		t.Fatal("expected documentSymbol response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	raw, _ := json.Marshal(resp.Result)
	var symbols []SymbolInformation
	if err := json.Unmarshal(raw, &symbols); err != nil {
		t.Fatalf("failed to unmarshal symbols: %v", err)
	}
	if len(symbols) == 0 {
		t.Fatal("expected at least one symbol")
	}

	var foundModule, foundClassMethod bool
	for _, sym := range symbols {
		if sym.Name == "Geometry" && sym.Kind == 2 {
			foundModule = true
		}
		if sym.Name == "init" && sym.ContainerName == "Point" && sym.Kind == 6 {
			foundClassMethod = true
		}
	}
	if !foundModule {
		t.Fatal("expected module symbol for Geometry")
	}
	if !foundClassMethod {
		t.Fatal("expected init method symbol owned by Point")
	}
}

func TestHandle_DocumentSymbol_UnknownDocument(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(13),
		Method:  "textDocument/documentSymbol",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///unknown.nt"}}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	raw, _ := json.Marshal(resp.Result)
	var symbols []SymbolInformation
	if err := json.Unmarshal(raw, &symbols); err != nil {
		t.Fatalf("failed to unmarshal symbols: %v", err)
	}
	if len(symbols) != 0 {
		t.Fatalf("expected no symbols, got %d", len(symbols))
	}
}

func TestHandle_Completion_BuiltinModule(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `let value = Mat`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(14),
		Method:  "textDocument/completion",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":14}}`),
	})

	if resp == nil || resp.Error != nil {
		t.Fatalf("expected completion response, got %+v", resp)
	}

	raw, _ := json.Marshal(resp.Result)
	var items []CompletionItem
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("failed to unmarshal completion items: %v", err)
	}

	for _, item := range items {
		if item.Label == "Math" {
			if item.Kind != 9 {
				t.Fatalf("Math kind: got %d, want 9", item.Kind)
			}
			if !strings.Contains(item.Detail, "module Math") {
				t.Fatalf("Math detail: got %q", item.Detail)
			}
			return
		}
	}
	t.Fatal("expected Math completion item")
}

func TestHandle_Completion_DocumentSymbol(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `func greet(name) { }
let value = gre`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(15),
		Method:  "textDocument/completion",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":1,"character":14}}`),
	})

	if resp == nil || resp.Error != nil {
		t.Fatalf("expected completion response, got %+v", resp)
	}

	raw, _ := json.Marshal(resp.Result)
	var items []CompletionItem
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("failed to unmarshal completion items: %v", err)
	}

	for _, item := range items {
		if item.Label == "greet" {
			if item.Kind != 3 {
				t.Fatalf("greet kind: got %d, want 3", item.Kind)
			}
			if !strings.Contains(item.Detail, "func greet(name)") {
				t.Fatalf("greet detail: got %q", item.Detail)
			}
			return
		}
	}
	t.Fatal("expected greet completion item")
}

func TestHandle_Completion_MemberBuiltinModule(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `let value = Math.ab`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(16),
		Method:  "textDocument/completion",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":18}}`),
	})

	if resp == nil || resp.Error != nil {
		t.Fatalf("expected completion response, got %+v", resp)
	}

	raw, _ := json.Marshal(resp.Result)
	var items []CompletionItem
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("failed to unmarshal completion items: %v", err)
	}

	for _, item := range items {
		if item.Label == "abs" {
			if !strings.Contains(item.Detail, "Math.abs") {
				t.Fatalf("abs detail: got %q", item.Detail)
			}
			return
		}
	}
	t.Fatal("expected abs completion item")
}

func TestHandle_Completion_MemberClassObject(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `class Point {
    class func new(x, y) { }
}
let point = Point.met`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(17),
		Method:  "textDocument/completion",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":3,"character":21}}`),
	})

	if resp == nil || resp.Error != nil {
		t.Fatalf("expected completion response, got %+v", resp)
	}

	raw, _ := json.Marshal(resp.Result)
	var items []CompletionItem
	if err := json.Unmarshal(raw, &items); err != nil {
		t.Fatalf("failed to unmarshal completion items: %v", err)
	}

	for _, item := range items {
		if item.Label == "methodSource" {
			return
		}
	}
	t.Fatal("expected methodSource completion item")
}

// --- References tests ---

func TestHandle_References_Found(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `let x = 1
let y = x + 2
println(x)`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(30),
		Method:  "textDocument/references",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":4},"context":{"includeDeclaration":true}}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	raw, _ := json.Marshal(resp.Result)
	var locs []Location
	if err := json.Unmarshal(raw, &locs); err != nil {
		t.Fatalf("failed to unmarshal locations: %v", err)
	}
	if len(locs) != 3 {
		t.Fatalf("expected 3 references, got %d", len(locs))
	}
}

func TestHandle_References_NotFound(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 1"}}`),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(31),
		Method:  "textDocument/references",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":99,"character":0},"context":{"includeDeclaration":true}}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	raw, _ := json.Marshal(resp.Result)
	var locs []Location
	json.Unmarshal(raw, &locs)
	if len(locs) != 0 {
		t.Fatalf("expected 0 references, got %d", len(locs))
	}
}

// --- Rename tests ---

func TestHandle_Rename_Found(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `let x = 1
let y = x + 2`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(40),
		Method:  "textDocument/rename",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":4},"newName":"count"}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.Error != nil {
		t.Fatalf("unexpected error: %v", resp.Error)
	}

	raw, _ := json.Marshal(resp.Result)
	var edit WorkspaceEdit
	if err := json.Unmarshal(raw, &edit); err != nil {
		t.Fatalf("failed to unmarshal workspace edit: %v", err)
	}
	edits, ok := edit.Changes["file:///test.nt"]
	if !ok {
		t.Fatal("expected edits for file:///test.nt")
	}
	if len(edits) != 2 {
		t.Fatalf("expected 2 text edits, got %d", len(edits))
	}
	for _, e := range edits {
		if e.NewText != "count" {
			t.Errorf("expected newText 'count', got %q", e.NewText)
		}
	}
}

func TestHandle_Rename_Builtin(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	src := `println("hello")`
	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(fmt.Sprintf(`{"textDocument":{"uri":"file:///test.nt","text":%s}}`, jsonStr(src))),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(41),
		Method:  "textDocument/rename",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":3},"newName":"myPrint"}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.Error == nil {
		t.Fatal("expected error for renaming builtin")
	}
}

func TestHandle_Rename_NotFound(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 1"}}`),
	})

	resp := server.Handle(&Request{
		JSONRPC: "2.0",
		ID:      float64(42),
		Method:  "textDocument/rename",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":99,"character":0},"newName":"z"}`),
	})

	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.Result != nil {
		t.Fatal("expected nil result for rename at invalid position")
	}
}

// --- JSON-RPC transport (Run) tests ---

func TestRun_InitializeShutdownExit(t *testing.T) {
	initMsg := makeRPCMessage(t, Request{
		JSONRPC: "2.0",
		ID:      float64(1),
		Method:  "initialize",
		Params:  json.RawMessage(`{}`),
	})
	shutdownMsg := makeRPCMessage(t, Request{
		JSONRPC: "2.0",
		ID:      float64(2),
		Method:  "shutdown",
	})
	exitMsg := makeRPCMessage(t, Request{
		JSONRPC: "2.0",
		Method:  "exit",
	})

	input := initMsg + shutdownMsg + exitMsg
	var out bytes.Buffer

	err := Run(strings.NewReader(input), &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := out.String()
	if !strings.Contains(output, `"hoverProvider":true`) {
		t.Error("expected initialize response with hover capability")
	}
	if !strings.Contains(output, `"documentSymbolProvider":true`) {
		t.Error("expected initialize response with documentSymbol capability")
	}
	if !strings.Contains(output, `"completionProvider":true`) {
		t.Error("expected initialize response with completion capability")
	}
}

func TestRun_FullCycle(t *testing.T) {
	messages := []Request{
		{JSONRPC: "2.0", ID: float64(1), Method: "initialize", Params: json.RawMessage(`{}`)},
		{JSONRPC: "2.0", Method: "initialized"},
		{JSONRPC: "2.0", Method: "textDocument/didOpen", Params: json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"func hello() { }"}}`)},
		{JSONRPC: "2.0", ID: float64(2), Method: "textDocument/hover", Params: json.RawMessage(`{"textDocument":{"uri":"file:///test.nt"},"position":{"line":0,"character":5}}`)},
		{JSONRPC: "2.0", ID: float64(3), Method: "shutdown"},
		{JSONRPC: "2.0", Method: "exit"},
	}

	var input strings.Builder
	for _, msg := range messages {
		input.WriteString(makeRPCMessage(t, msg))
	}

	var out bytes.Buffer
	err := Run(strings.NewReader(input.String()), &out)
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	output := out.String()
	// Should contain initialize response.
	if !strings.Contains(output, `"textDocumentSync":1`) {
		t.Error("expected initialize result in output")
	}
	// Should contain diagnostics from didOpen.
	if !strings.Contains(output, "publishDiagnostics") {
		t.Error("expected publishDiagnostics in output")
	}
	// Should contain hover response.
	if !strings.Contains(output, "func hello()") {
		t.Error("expected hover result containing 'func hello()' in output")
	}
}

func TestRun_InvalidJSON_Skipped(t *testing.T) {
	// Send garbage followed by a valid exit.
	garbage := "Content-Length: 5\r\n\r\nXXXXX"
	exitMsg := makeRPCMessage(t, Request{
		JSONRPC: "2.0",
		Method:  "exit",
	})

	var out bytes.Buffer
	err := Run(strings.NewReader(garbage+exitMsg), &out)
	if err != nil {
		t.Fatalf("Run should not error on bad JSON, got: %v", err)
	}
}

// --- Diagnostics clearing test ---

func TestHandle_ValidSource_ClearsDiagnostics(t *testing.T) {
	var out bytes.Buffer
	server := NewServer(&out)

	server.Handle(&Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didOpen",
		Params:  json.RawMessage(`{"textDocument":{"uri":"file:///test.nt","text":"let x = 42"}}`),
	})

	output := out.String()
	if !strings.Contains(output, "publishDiagnostics") {
		t.Fatal("expected publishDiagnostics notification")
	}

	// Parse the notification and verify it has an empty diagnostics array.
	diagNotif := extractNotification(t, output)
	if diagNotif == nil {
		t.Fatal("could not extract notification")
	}

	var params PublishDiagnosticsParams
	raw, _ := json.Marshal(diagNotif.Params)
	json.Unmarshal(raw, &params)

	if len(params.Diagnostics) != 0 {
		t.Errorf("expected 0 diagnostics for valid source, got %d", len(params.Diagnostics))
	}
}

// --- Helpers ---

// makeRPCMessage frames a request as a Content-Length delimited message.
func makeRPCMessage(t *testing.T, req Request) string {
	t.Helper()
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}
	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(data), data)
}

// extractNotification parses the first LSP notification from raw output.
// The output format is "Content-Length: N\r\n\r\n{...}".
func extractNotification(t *testing.T, raw string) *Notification {
	t.Helper()
	idx := strings.Index(raw, "{")
	if idx < 0 {
		return nil
	}
	body := raw[idx:]

	// Find the end of the JSON object by attempting to decode.
	dec := json.NewDecoder(strings.NewReader(body))
	var notif Notification
	if err := dec.Decode(&notif); err != nil {
		t.Logf("failed to decode notification: %v (body: %s)", err, body)
		return nil
	}
	return &notif
}

// jsonStr returns s as a JSON-encoded string value (with quotes and escaping).
func jsonStr(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

// --- readHeader tests ---

func TestReadHeader_ValidHeader(t *testing.T) {
	input := "Content-Length: 42\r\n\r\n"
	reader := bufio.NewReader(strings.NewReader(input))

	length, err := readHeader(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if length != 42 {
		t.Errorf("content length: got %d, want 42", length)
	}
}

func TestReadHeader_MultipleHeaders(t *testing.T) {
	input := "Content-Length: 100\r\nContent-Type: application/json\r\n\r\n"
	reader := bufio.NewReader(strings.NewReader(input))

	length, err := readHeader(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if length != 100 {
		t.Errorf("content length: got %d, want 100", length)
	}
}

func TestReadHeader_NoContentLength(t *testing.T) {
	input := "Content-Type: application/json\r\n\r\n"
	reader := bufio.NewReader(strings.NewReader(input))

	length, err := readHeader(reader)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if length != 0 {
		t.Errorf("content length: got %d, want 0", length)
	}
}
