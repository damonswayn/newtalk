package lsp

import (
	"encoding/json"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

// TestBuildSymbols_TopLevelLetAndVar covers the StmtDecl branch of
// walkDecl (symbols.go:170-188) where a LetDecl or VarDecl is wrapped
// inside a StmtDecl. The parser doesn't produce this shape at the top
// level today, but the branch exists for defensiveness.
func TestBuildSymbols_StmtDeclWrappedLetAndVar(t *testing.T) {
	letDecl := &parser.LetDecl{
		Name:    "topAlpha",
		DeclPos: lexer.Position{Line: 1, Column: 1},
	}
	varDecl := &parser.VarDecl{
		Name:    "topBeta",
		DeclPos: lexer.Position{Line: 2, Column: 1},
	}
	prog := &parser.Program{
		Decls: []parser.Decl{
			&parser.StmtDecl{Stmt: letDecl, DeclPos: letDecl.DeclPos},
			&parser.StmtDecl{Stmt: varDecl, DeclPos: varDecl.DeclPos},
		},
	}
	fs := BuildSymbols(prog)

	if sym := findSymbol(fs, "topAlpha", "let"); sym == nil {
		t.Errorf("expected 'topAlpha' let symbol; got %v", fs.Symbols)
	} else if sym.Signature != "let topAlpha" {
		t.Errorf("signature = %q, want %q", sym.Signature, "let topAlpha")
	}

	if sym := findSymbol(fs, "topBeta", "var"); sym == nil {
		t.Errorf("expected 'topBeta' var symbol; got %v", fs.Symbols)
	} else if sym.Signature != "var topBeta" {
		t.Errorf("signature = %q, want %q", sym.Signature, "var topBeta")
	}
}

// TestBuildClassSignatureCombinations exercises the three branches of
// buildClassSignature (symbols.go:204-220): no superclass with traits,
// superclass with traits, and protocols-only.
func TestBuildClassSignatureCombinations(t *testing.T) {
	cases := []struct {
		name string
		decl *parser.ClassDecl
		want string
	}{
		{
			name: "plain_class",
			decl: &parser.ClassDecl{Name: "Foo"},
			want: "class Foo",
		},
		{
			name: "superclass_only",
			decl: &parser.ClassDecl{Name: "Bar", Superclass: "Foo"},
			want: "class Bar : Foo",
		},
		{
			name: "traits_only",
			decl: &parser.ClassDecl{Name: "Bar", Traits: []string{"T1", "T2"}},
			want: "class Bar : T1, T2",
		},
		{
			name: "superclass_and_traits",
			decl: &parser.ClassDecl{Name: "Bar", Superclass: "Foo", Traits: []string{"T1", "T2"}},
			want: "class Bar : Foo, T1, T2",
		},
		{
			name: "with_protocols",
			decl: &parser.ClassDecl{Name: "Bar", Protocols: []string{"P1", "P2"}},
			want: "class Bar implements P1, P2",
		},
		{
			name: "superclass_and_protocols",
			decl: &parser.ClassDecl{Name: "Bar", Superclass: "Foo", Protocols: []string{"P1"}},
			want: "class Bar : Foo implements P1",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildClassSignature(tc.decl)
			if got != tc.want {
				t.Errorf("buildClassSignature = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestFindMemberAccessAt_EdgeCursors covers the three-way branching in
// FindMemberAccessAt when the cursor sits in the whitespace between the
// dot and the member identifier, or right at the end of the identifier
// (symbols.go:315-323). The base test covers mid-identifier.
func TestFindMemberAccessAt_EdgeCursors(t *testing.T) {
	src := `let x = Math.abs`
	_, tokens := mustTokenizeAndParse(t, src)

	// The identifier "Math" starts at col 9 with length 4, so dot is at
	// col 13, "abs" starts at col 14 and ends at col 16. Col 17 is one
	// past the identifier's end.
	t.Run("cursor_mid_member", func(t *testing.T) {
		access := FindMemberAccessAt(tokens, 1, 15)
		if access == nil || access.Member != "abs" {
			t.Fatalf("got %+v", access)
		}
		if access.Prefix != "a" {
			t.Errorf("prefix = %q, want 'a'", access.Prefix)
		}
	})

	t.Run("cursor_at_end_of_member", func(t *testing.T) {
		access := FindMemberAccessAt(tokens, 1, 17)
		if access == nil || access.Member != "abs" {
			t.Fatalf("got %+v", access)
		}
		if access.Prefix != "abs" {
			t.Errorf("prefix = %q, want 'abs'", access.Prefix)
		}
	})

	// With whitespace between the dot and the member, cursor between the
	// two should find the member but produce no prefix.
	srcWithSpace := `let x = Math. abs`
	_, tokensSp := mustTokenizeAndParse(t, srcWithSpace)
	t.Run("cursor_in_whitespace_after_dot", func(t *testing.T) {
		// Dot ends at col 14; "abs" starts at col 15.
		access := FindMemberAccessAt(tokensSp, 1, 14)
		if access == nil {
			t.Fatalf("expected member access, got nil")
		}
		if access.Member != "abs" {
			t.Errorf("member = %q, want 'abs'", access.Member)
		}
		if access.Prefix != "" {
			t.Errorf("prefix = %q, want empty", access.Prefix)
		}
	})
}

// TestCompletionPrefix_CursorAfterToken covers the fallback path in
// completionPrefix (server.go:617-625) where FindTokenAt returns nil but
// the cursor sits exactly at the end of a previous token on the same
// line.
func TestCompletionPrefix_CursorAfterToken(t *testing.T) {
	// "foo" at col 1, length 3, ends at col 4. Cursor at col 4 is past
	// the token, so FindTokenAt returns nil. The fallback loop finds
	// "foo" and returns it as the prefix.
	tokens := []lexer.Token{
		{Type: lexer.TokenIdent, Literal: "foo", Pos: lexer.Position{Line: 1, Column: 1}},
		{Type: lexer.TokenEOF, Pos: lexer.Position{Line: 1, Column: 4}},
	}
	got := completionPrefix(tokens, 1, 4)
	if got != "foo" {
		t.Errorf("completionPrefix at end-of-token returned %q, want 'foo'", got)
	}

	// Cursor on a line that has no tokens returns empty.
	gotEmpty := completionPrefix(tokens, 2, 1)
	if gotEmpty != "" {
		t.Errorf("completionPrefix on empty line = %q, want empty", gotEmpty)
	}
}

// TestUnmarshalParams_Notification covers server.go:352-353 — when a
// request with no ID contains bad JSON, unmarshalParams returns (nil,
// true), not an error response. This is the "notification" path.
func TestUnmarshalParams_Notification(t *testing.T) {
	s := NewServer(nil)
	req := &Request{
		JSONRPC: "2.0",
		Method:  "textDocument/didChange",
		Params:  json.RawMessage(`{not valid json`),
		ID:      nil,
	}
	var params DidChangeParams
	resp, bail := s.unmarshalParams(req, &params)
	if !bail {
		t.Fatal("expected bail=true for bad JSON")
	}
	if resp != nil {
		t.Errorf("expected nil response for notification, got %+v", resp)
	}
}

// TestUnmarshalParams_RequestReturnsError covers the other arm of
// server.go:352-353 — a request WITH an ID and bad params should get an
// invalid-params error response.
func TestUnmarshalParams_RequestReturnsError(t *testing.T) {
	s := NewServer(nil)
	req := &Request{
		JSONRPC: "2.0",
		Method:  "textDocument/hover",
		Params:  json.RawMessage(`{not valid json`),
		ID:      float64(1),
	}
	var params TextDocumentPositionParams
	resp, bail := s.unmarshalParams(req, &params)
	if !bail {
		t.Fatal("expected bail=true for bad JSON")
	}
	if resp == nil {
		t.Fatal("expected error response for request, got nil")
	}
	if resp.Error == nil || resp.Error.Code != -32602 {
		t.Errorf("expected invalid-params error (-32602), got %+v", resp.Error)
	}
}
