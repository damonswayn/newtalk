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
	TextDocumentSync   int  `json:"textDocumentSync"` // 1 = Full
	HoverProvider      bool `json:"hoverProvider"`
	DefinitionProvider bool `json:"definitionProvider"`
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
func (s *Server) Handle(req *Request) *Response {
	switch req.Method {
	case "initialize":
		return s.respond(req.ID, InitializeResult{
			Capabilities: ServerCapabilities{
				TextDocumentSync:   1,
				HoverProvider:      true,
				DefinitionProvider: true,
			},
		})

	case "initialized":
		return nil

	case "shutdown":
		return s.respond(req.ID, nil)

	case "exit":
		return nil

	case "textDocument/didOpen":
		var params DidOpenParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil
		}
		s.updateDocument(params.TextDocument.URI, params.TextDocument.Text)
		return nil

	case "textDocument/didChange":
		var params DidChangeParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil
		}
		if len(params.ContentChanges) > 0 {
			s.updateDocument(params.TextDocument.URI, params.ContentChanges[len(params.ContentChanges)-1].Text)
		}
		return nil

	case "textDocument/didClose":
		var params DidCloseParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil
		}
		s.mu.Lock()
		delete(s.documents, params.TextDocument.URI)
		delete(s.symbols, params.TextDocument.URI)
		delete(s.allTokens, params.TextDocument.URI)
		s.mu.Unlock()
		return nil

	case "textDocument/hover":
		var params TextDocumentPositionParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			if req.ID != nil {
				return &Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: -32602, Message: "invalid params"}}
			}
			return nil
		}
		return s.handleHover(req.ID, &params)

	case "textDocument/definition":
		var params TextDocumentPositionParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			if req.ID != nil {
				return &Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: -32602, Message: "invalid params"}}
			}
			return nil
		}
		return s.handleDefinition(req.ID, &params)

	default:
		if req.ID != nil {
			return &Response{JSONRPC: "2.0", ID: req.ID, Error: &RPCError{Code: -32601, Message: "method not found: " + req.Method}}
		}
		return nil
	}
}

func (s *Server) respond(id interface{}, result interface{}) *Response {
	return &Response{JSONRPC: "2.0", ID: id, Result: result}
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
		lspDiags = append(lspDiags, LSPDiagnostic{
			Range: Range{
				Start: Position{Line: d.Line, Character: d.Col},
				End:   Position{Line: d.Line, Character: d.Col + 1},
			},
			Severity: 1,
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
	s.mu.Lock()
	tokens := s.allTokens[params.TextDocument.URI]
	syms := s.symbols[params.TextDocument.URI]
	s.mu.Unlock()

	if syms == nil {
		return s.respond(id, nil)
	}

	line := params.Position.Line + 1
	col := params.Position.Character + 1

	sym := FindSymbolAt(tokens, syms, line, col)
	if sym == nil {
		return s.respond(id, nil)
	}

	value := sym.Signature
	if sym.Owner != "" {
		value += " (" + sym.Owner + ")"
	}

	return s.respond(id, Hover{
		Contents: MarkupContent{Kind: "plaintext", Value: value},
	})
}

func (s *Server) handleDefinition(id interface{}, params *TextDocumentPositionParams) *Response {
	s.mu.Lock()
	tokens := s.allTokens[params.TextDocument.URI]
	syms := s.symbols[params.TextDocument.URI]
	s.mu.Unlock()

	if syms == nil {
		return s.respond(id, nil)
	}

	line := params.Position.Line + 1
	col := params.Position.Character + 1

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
