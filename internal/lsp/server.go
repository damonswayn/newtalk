package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// --- JSON-RPC types ---

// Request represents an incoming JSON-RPC 2.0 request or notification.
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Response represents an outgoing JSON-RPC 2.0 response.
type Response struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
}

// RPCError represents a JSON-RPC error object.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Notification represents an outgoing JSON-RPC 2.0 notification (no ID).
type Notification struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

// --- LSP parameter types (minimal subset) ---

// InitializeParams is currently empty; we don't inspect any client capabilities.
type InitializeParams struct{}

// InitializeResult is the server's response to the initialize request.
type InitializeResult struct {
	Capabilities ServerCapabilities `json:"capabilities"`
}

// ServerCapabilities advertises what the server can do.
type ServerCapabilities struct {
	TextDocumentSync       int  `json:"textDocumentSync"` // 1 = Full
	HoverProvider          bool `json:"hoverProvider"`
	DefinitionProvider     bool `json:"definitionProvider"`
	DocumentSymbolProvider bool `json:"documentSymbolProvider"`
	CompletionProvider     bool `json:"completionProvider"`
	ReferencesProvider     bool `json:"referencesProvider"`
	RenameProvider         bool `json:"renameProvider"`
}

// DidOpenParams corresponds to textDocument/didOpen.
type DidOpenParams struct {
	TextDocument TextDocumentItem `json:"textDocument"`
}

// DidChangeParams corresponds to textDocument/didChange.
type DidChangeParams struct {
	TextDocument   VersionedTextDocumentIdentifier `json:"textDocument"`
	ContentChanges []ContentChange                 `json:"contentChanges"`
}

// DidCloseParams corresponds to textDocument/didClose.
type DidCloseParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// TextDocumentItem is the full document payload sent on open.
type TextDocumentItem struct {
	URI  string `json:"uri"`
	Text string `json:"text"`
}

// VersionedTextDocumentIdentifier identifies a document version.
type VersionedTextDocumentIdentifier struct {
	URI string `json:"uri"`
}

// TextDocumentIdentifier identifies a document by URI.
type TextDocumentIdentifier struct {
	URI string `json:"uri"`
}

// ContentChange holds the full replacement text (we use sync mode 1 = Full).
type ContentChange struct {
	Text string `json:"text"`
}

// TextDocumentPositionParams identifies a position within a document.
type TextDocumentPositionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// DocumentSymbolParams identifies a document for symbol listing.
type DocumentSymbolParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// CompletionParams identifies a document position for completions.
type CompletionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// ReferenceContext contains reference-specific request context.
type ReferenceContext struct {
	IncludeDeclaration bool `json:"includeDeclaration"`
}

// ReferenceParams identifies a position for finding references.
type ReferenceParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
	Context      ReferenceContext        `json:"context"`
}

// RenameParams identifies a position and new name for renaming.
type RenameParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
	NewName      string                 `json:"newName"`
}

// WorkspaceEdit represents changes to multiple documents.
type WorkspaceEdit struct {
	Changes map[string][]TextEdit `json:"changes"`
}

// TextEdit is a single text replacement within a document.
type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// Position is a 0-based line/character offset, per LSP spec.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Location references a range inside a document.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// SymbolInformation is a flat document symbol result.
type SymbolInformation struct {
	Name          string   `json:"name"`
	Kind          int      `json:"kind"`
	Location      Location `json:"location"`
	ContainerName string   `json:"containerName,omitempty"`
}

// CompletionItem is a single completion candidate.
type CompletionItem struct {
	Label  string `json:"label"`
	Kind   int    `json:"kind,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// Range is a pair of positions.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// LSPDiagnostic is a single diagnostic entry published to the client.
type LSPDiagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"` // 1=Error, 2=Warning
	Message  string `json:"message"`
	Source   string `json:"source,omitempty"`
}

// PublishDiagnosticsParams is the payload for textDocument/publishDiagnostics.
type PublishDiagnosticsParams struct {
	URI         string          `json:"uri"`
	Diagnostics []LSPDiagnostic `json:"diagnostics"`
}

// Hover is returned for textDocument/hover.
type Hover struct {
	Contents MarkupContent `json:"contents"`
}

// MarkupContent holds the hover text.
type MarkupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// --- Server ---

// Server implements a minimal LSP server backed by the Newtalk parser.
type Server struct {
	mu        sync.Mutex
	documents map[string]string
	symbols   map[string]*FileSymbols
	allTokens map[string][]lexer.Token
	writer    io.Writer
}

// NewServer creates a new LSP server that writes responses and notifications
// to the provided writer using Content-Length framing.
func NewServer(w io.Writer) *Server {
	return &Server{
		documents: make(map[string]string),
		symbols:   make(map[string]*FileSymbols),
		allTokens: make(map[string][]lexer.Token),
		writer:    w,
	}
}

// Handle dispatches a single JSON-RPC request to the appropriate handler.
// It returns a Response for requests (those with an ID) and nil for
// notifications.
// lspMethod is a handler that produces a JSON-RPC response (or nil for
// notifications). Handlers own their own params unmarshalling via
// Server.unmarshalParams.
type lspMethod func(s *Server, req *Request) *Response

// lspMethods is the dispatch table walked by Handle. Adding a new LSP
// request or notification is a matter of adding one entry here.
var lspMethods = map[string]lspMethod{
	"initialize": func(s *Server, req *Request) *Response {
		return s.respond(req.ID, InitializeResult{
			Capabilities: ServerCapabilities{
				TextDocumentSync:       1,
				HoverProvider:          true,
				DefinitionProvider:     true,
				DocumentSymbolProvider: true,
				CompletionProvider:     true,
				ReferencesProvider:     true,
				RenameProvider:         true,
			},
		})
	},
	"initialized": func(s *Server, req *Request) *Response { return nil },
	"shutdown":    func(s *Server, req *Request) *Response { return s.respond(req.ID, nil) },
	"exit":        func(s *Server, req *Request) *Response { return nil },
	"textDocument/didOpen": func(s *Server, req *Request) *Response {
		var params DidOpenParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		s.updateDocument(params.TextDocument.URI, params.TextDocument.Text)
		return nil
	},
	"textDocument/didChange": func(s *Server, req *Request) *Response {
		var params DidChangeParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		if len(params.ContentChanges) > 0 {
			s.updateDocument(params.TextDocument.URI, params.ContentChanges[len(params.ContentChanges)-1].Text)
		}
		return nil
	},
	"textDocument/didClose": func(s *Server, req *Request) *Response {
		var params DidCloseParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		s.mu.Lock()
		delete(s.documents, params.TextDocument.URI)
		delete(s.symbols, params.TextDocument.URI)
		delete(s.allTokens, params.TextDocument.URI)
		s.mu.Unlock()
		return nil
	},
	"textDocument/hover": func(s *Server, req *Request) *Response {
		var params TextDocumentPositionParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		return s.handleHover(req.ID, &params)
	},
	"textDocument/definition": func(s *Server, req *Request) *Response {
		var params TextDocumentPositionParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		return s.handleDefinition(req.ID, &params)
	},
	"textDocument/documentSymbol": func(s *Server, req *Request) *Response {
		var params DocumentSymbolParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		return s.handleDocumentSymbol(req.ID, &params)
	},
	"textDocument/completion": func(s *Server, req *Request) *Response {
		var params CompletionParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		return s.handleCompletion(req.ID, &params)
	},
	"textDocument/references": func(s *Server, req *Request) *Response {
		var params ReferenceParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		return s.handleReferences(req.ID, &params)
	},
	"textDocument/rename": func(s *Server, req *Request) *Response {
		var params RenameParams
		if resp, bail := s.unmarshalParams(req, &params); bail {
			return resp
		}
		return s.handleRename(req.ID, &params)
	},
}

func (s *Server) Handle(req *Request) *Response {
	if handler, ok := lspMethods[req.Method]; ok {
		return handler(s, req)
	}
	if req.ID != nil {
		return &Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: -32601, Message: "method not found: " + req.Method}}
	}
	return nil
}

func (s *Server) respond(id interface{}, result interface{}) *Response {
	return &Response{JSONRPC: "2.0", ID: id, Result: result}
}

// unmarshalParams decodes req.Params into dst. When decoding fails it
// returns (resp, true) — resp is an invalid-params error Response for
// requests, or nil for notifications. Callers must return resp immediately
// when the boolean is true. On success it returns (nil, false).
func (s *Server) unmarshalParams(req *Request, dst any) (*Response, bool) {
	if err := json.Unmarshal(req.Params, dst); err != nil {
		if req.ID != nil {
			return &Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: -32602, Message: "invalid params"}}, true
		}
		return nil, true
	}
	return nil, false
}

// documentSnapshot returns the lexed tokens and symbol table cached for
// the given document URI. Holds s.mu for the minimum time needed to read
// both maps so handler methods do not have to open-code the locking.
func (s *Server) documentSnapshot(uri string) ([]lexer.Token, *FileSymbols) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.allTokens[uri], s.symbols[uri]
}

func (s *Server) updateDocument(uri, content string) {
	s.mu.Lock()
	s.documents[uri] = content
	s.mu.Unlock()

	diags, prog := ParseAndDiagnoseFile(uri, content)
	tokens, _ := lexer.TokenizeFile(uri, content)

	s.mu.Lock()
	s.allTokens[uri] = tokens
	if prog != nil {
		s.symbols[uri] = BuildSymbols(prog)
	} else {
		s.symbols[uri] = &FileSymbols{ByName: make(map[string][]Symbol)}
	}
	s.mu.Unlock()

	var lspDiags []LSPDiagnostic
	for _, d := range diags {
		severity := d.Severity
		if severity == 0 {
			severity = 1
		}
		lspDiags = append(lspDiags, LSPDiagnostic{
			Range: Range{
				Start: Position{Line: d.Line, Character: d.Col},
				End:   Position{Line: d.Line, Character: d.Col + 1},
			},
			Severity: severity,
			Message:  d.Message,
			Source:   "newtalk",
		})
	}
	if lspDiags == nil {
		lspDiags = []LSPDiagnostic{}
	}

	s.notify("textDocument/publishDiagnostics", PublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: lspDiags,
	})
}

func (s *Server) handleHover(id interface{}, params *TextDocumentPositionParams) *Response {
	tokens, syms := s.documentSnapshot(params.TextDocument.URI)

	if syms == nil {
		return s.respond(id, nil)
	}

	line := params.Position.Line + 1
	col := params.Position.Character + 1

	sym := FindSymbolAt(tokens, syms, line, col)
	if sym != nil {
		value := sym.Signature
		if sym.Owner != "" {
			value += " (" + sym.Owner + ")"
		}

		return s.respond(id, Hover{
			Contents: MarkupContent{Kind: "plaintext", Value: value},
		})
	}

	tok := FindTokenAt(tokens, line, col)
	if tok == nil {
		return s.respond(id, nil)
	}

	info, ok := builtinHover(tok.Literal)
	if !ok {
		return s.respond(id, nil)
	}

	return s.respond(id, Hover{
		Contents: MarkupContent{Kind: "plaintext", Value: info},
	})
}

func (s *Server) handleDefinition(id interface{}, params *TextDocumentPositionParams) *Response {
	tokens, syms := s.documentSnapshot(params.TextDocument.URI)

	if syms == nil {
		return s.respond(id, nil)
	}

	line := params.Position.Line + 1
	col := params.Position.Character + 1

	if access := FindMemberAccessAt(tokens, line, col); access != nil && access.Member != "" {
		sym := FindMemberSymbolAt(tokens, syms, line, col)
		if sym == nil {
			return s.respond(id, nil)
		}
		return s.respond(id, Location{
			URI: params.TextDocument.URI,
			Range: Range{
				Start: Position{Line: sym.Pos.Line - 1, Character: sym.Pos.Column - 1},
				End:   Position{Line: sym.Pos.Line - 1, Character: sym.Pos.Column - 1 + len(sym.Name)},
			},
		})
	}

	sym := FindSymbolAt(tokens, syms, line, col)
	if sym == nil {
		return s.respond(id, nil)
	}

	return s.respond(id, Location{
		URI: params.TextDocument.URI,
		Range: Range{
			Start: Position{Line: sym.Pos.Line - 1, Character: sym.Pos.Column - 1},
			End:   Position{Line: sym.Pos.Line - 1, Character: sym.Pos.Column - 1 + len(sym.Name)},
		},
	})
}

func (s *Server) handleDocumentSymbol(id interface{}, params *DocumentSymbolParams) *Response {
	_, syms := s.documentSnapshot(params.TextDocument.URI)

	if syms == nil {
		return s.respond(id, []SymbolInformation{})
	}

	result := make([]SymbolInformation, 0, len(syms.Symbols))
	for _, sym := range syms.Symbols {
		result = append(result, SymbolInformation{
			Name:          sym.Name,
			Kind:          lspSymbolKind(sym.Kind),
			Location:      symbolLocation(params.TextDocument.URI, sym),
			ContainerName: sym.Owner,
		})
	}
	return s.respond(id, result)
}

func (s *Server) handleCompletion(id interface{}, params *CompletionParams) *Response {
	tokens, syms := s.documentSnapshot(params.TextDocument.URI)

	line := params.Position.Line + 1
	col := params.Position.Character + 1
	if access := FindMemberAccessAt(tokens, line, col); access != nil {
		return s.respond(id, collectMemberCompletionItems(syms, access))
	}

	prefix := completionPrefix(tokens, line, col)
	return s.respond(id, collectCompletionItems(syms, prefix))
}

func (s *Server) handleReferences(id interface{}, params *ReferenceParams) *Response {
	tokens, _ := s.documentSnapshot(params.TextDocument.URI)

	line := params.Position.Line + 1
	col := params.Position.Character + 1

	tok := FindTokenAt(tokens, line, col)
	if tok == nil || tok.Type != lexer.TokenIdent {
		return s.respond(id, []Location{})
	}

	positions := FindIdentifierOccurrences(tokens, tok.Literal)
	locs := make([]Location, 0, len(positions))
	for _, pos := range positions {
		locs = append(locs, Location{
			URI: params.TextDocument.URI,
			Range: Range{
				Start: Position{Line: pos.Line - 1, Character: pos.Column - 1},
				End:   Position{Line: pos.Line - 1, Character: pos.Column - 1 + len(tok.Literal)},
			},
		})
	}
	return s.respond(id, locs)
}

func (s *Server) handleRename(id interface{}, params *RenameParams) *Response {
	tokens, _ := s.documentSnapshot(params.TextDocument.URI)

	line := params.Position.Line + 1
	col := params.Position.Character + 1

	tok := FindTokenAt(tokens, line, col)
	if tok == nil || tok.Type != lexer.TokenIdent {
		return s.respond(id, nil)
	}

	if IsBuiltinName(tok.Literal) {
		return &Response{
			JSONRPC: "2.0",
			ID:      id,
			Error:   &RPCError{Code: -32600, Message: "cannot rename builtin " + tok.Literal},
		}
	}

	positions := FindIdentifierOccurrences(tokens, tok.Literal)
	edits := make([]TextEdit, 0, len(positions))
	for _, pos := range positions {
		edits = append(edits, TextEdit{
			Range: Range{
				Start: Position{Line: pos.Line - 1, Character: pos.Column - 1},
				End:   Position{Line: pos.Line - 1, Character: pos.Column - 1 + len(tok.Literal)},
			},
			NewText: params.NewName,
		})
	}

	return s.respond(id, WorkspaceEdit{
		Changes: map[string][]TextEdit{
			params.TextDocument.URI: edits,
		},
	})
}

func symbolLocation(uri string, sym Symbol) Location {
	start := Position{Line: sym.Pos.Line - 1, Character: sym.Pos.Column - 1}
	end := Position{Line: sym.Pos.Line - 1, Character: sym.Pos.Column - 1 + len(sym.Name)}
	return Location{
		URI:   uri,
		Range: Range{Start: start, End: end},
	}
}

func lspSymbolKind(kind string) int {
	switch kind {
	case "module":
		return 2
	case "class":
		return 5
	case "method", "classMethod":
		return 6
	case "trait", "protocol":
		return 11
	case "func":
		return 12
	case "var":
		return 13
	case "let":
		return 14
	case "actor":
		return 5
	default:
		return 13
	}
}

func completionPrefix(tokens []lexer.Token, line, col int) string {
	tok := FindTokenAt(tokens, line, col)
	if tok == nil {
		for i := range tokens {
			t := &tokens[i]
			if t.Pos.Line != line {
				continue
			}
			if t.Pos.Column+len(t.Literal) == col {
				return t.Literal
			}
		}
		return ""
	}

	offset := col - tok.Pos.Column
	if offset < 0 {
		offset = 0
	}
	if offset > len(tok.Literal) {
		offset = len(tok.Literal)
	}
	return tok.Literal[:offset]
}

func collectCompletionItems(syms *FileSymbols, prefix string) []CompletionItem {
	items := builtinCompletionItems(prefix)
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		seen[item.Label] = struct{}{}
	}

	if syms == nil {
		return items
	}

	for _, sym := range syms.Symbols {
		if prefix != "" && !strings.HasPrefix(sym.Name, prefix) {
			continue
		}
		if _, ok := seen[sym.Name]; ok {
			continue
		}
		items = append(items, CompletionItem{
			Label:  sym.Name,
			Kind:   completionItemKind(sym.Kind),
			Detail: sym.Signature,
		})
		seen[sym.Name] = struct{}{}
	}

	return items
}

func collectMemberCompletionItems(syms *FileSymbols, access *memberAccess) []CompletionItem {
	items := builtinMemberCompletionItems(access.Receiver, access.Prefix)
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		seen[item.Label] = struct{}{}
	}

	if syms == nil {
		return items
	}

	receiverSymbols := syms.ByName[access.Receiver]
	for i := range receiverSymbols {
		receiver := receiverSymbols[i]
		switch receiver.Kind {
		case "module":
			appendOwnedCompletionItems(&items, seen, syms, access.Prefix, access.Receiver, "func", "let", "var", "class", "actor", "trait", "protocol")
			return items
		case "class":
			appendUniqueCompletionItems(&items, seen, classBrowserMembers, access.Prefix)
			appendOwnedCompletionItems(&items, seen, syms, access.Prefix, access.Receiver, "classMethod")
			return items
		}
	}

	return items
}

func appendOwnedCompletionItems(items *[]CompletionItem, seen map[string]struct{}, syms *FileSymbols, prefix, owner string, kinds ...string) {
	allowed := make(map[string]struct{}, len(kinds))
	for _, kind := range kinds {
		allowed[kind] = struct{}{}
	}
	for _, sym := range syms.Symbols {
		if sym.Owner != owner {
			continue
		}
		if _, ok := allowed[sym.Kind]; !ok {
			continue
		}
		if prefix != "" && !strings.HasPrefix(sym.Name, prefix) {
			continue
		}
		if _, ok := seen[sym.Name]; ok {
			continue
		}
		*items = append(*items, CompletionItem{
			Label:  sym.Name,
			Kind:   completionItemKind(sym.Kind),
			Detail: sym.Signature,
		})
		seen[sym.Name] = struct{}{}
	}
}

func appendUniqueCompletionItems(items *[]CompletionItem, seen map[string]struct{}, candidates []CompletionItem, prefix string) {
	for _, item := range candidates {
		if prefix != "" && !strings.HasPrefix(item.Label, prefix) {
			continue
		}
		if _, ok := seen[item.Label]; ok {
			continue
		}
		*items = append(*items, item)
		seen[item.Label] = struct{}{}
	}
}

func completionItemKind(kind string) int {
	switch kind {
	case "module":
		return 9
	case "class", "actor":
		return 7
	case "classMethod":
		return 3
	case "trait", "protocol":
		return 8
	case "func", "method":
		return 3
	case "let", "var":
		return 6
	default:
		return 1
	}
}

func (s *Server) notify(method string, params interface{}) {
	msg := Notification{JSONRPC: "2.0", Method: method, Params: params}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	fmt.Fprintf(s.writer, "Content-Length: %d\r\n\r\n%s", len(data), data)
}

// --- JSON-RPC transport ---

// Run starts the LSP server, reading JSON-RPC messages from r and writing
// responses to w. It blocks until the "exit" notification is received or
// the reader returns an error.
func Run(r io.Reader, w io.Writer) error {
	server := NewServer(w)
	reader := bufio.NewReader(r)

	for {
		contentLength, err := readHeader(reader)
		if err != nil {
			return err
		}
		if contentLength == 0 {
			continue
		}

		body := make([]byte, contentLength)
		_, err = io.ReadFull(reader, body)
		if err != nil {
			return err
		}

		var req Request
		if err := json.Unmarshal(body, &req); err != nil {
			continue
		}

		if req.Method == "exit" {
			return nil
		}

		resp := server.Handle(&req)
		if resp != nil {
			data, err := json.Marshal(resp)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(data), data)
		}
	}
}

// readHeader reads LSP Content-Length headers until the blank line separator.
// Returns the content length value, or 0 if no Content-Length header was found.
func readHeader(reader *bufio.Reader) (int, error) {
	var contentLength int
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return 0, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(line, "Content-Length: ") {
			val, err := strconv.Atoi(strings.TrimPrefix(line, "Content-Length: "))
			if err != nil {
				return 0, fmt.Errorf("bad Content-Length value: %w", err)
			}
			contentLength = val
		}
	}
	return contentLength, nil
}
