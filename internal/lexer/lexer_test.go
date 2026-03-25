package lexer

import (
	"testing"
)

func TestSingleTokens(t *testing.T) {
	tests := []struct {
		input    string
		wantType TokenType
		wantLit  string
	}{
		// Operators
		{"+", TokenPlus, "+"},
		{"-", TokenMinus, "-"},
		{"*", TokenStar, "*"},
		{"/", TokenSlash, "/"},
		{"%", TokenPercent, "%"},
		{"==", TokenEq, "=="},
		{"!=", TokenNotEq, "!="},
		{"<", TokenLess, "<"},
		{">", TokenGreater, ">"},
		{"<=", TokenLessEq, "<="},
		{">=", TokenGreaterEq, ">="},
		{"++", TokenConcat, "++"},
		{"&&", TokenAnd, "&&"},
		{"||", TokenOr, "||"},
		{"!", TokenBang, "!"},
		{"=", TokenAssign, "="},

		// Delimiters
		{"(", TokenLParen, "("},
		{")", TokenRParen, ")"},
		{"{", TokenLBrace, "{"},
		{"}", TokenRBrace, "}"},
		{"[", TokenLBracket, "["},
		{"]", TokenRBracket, "]"},
		{"#{", TokenHashBrace, "#{"},
		{",", TokenComma, ","},
		{".", TokenDot, "."},
		{"|", TokenPipe, "|"},
		{":", TokenColon, ":"},
		{"->", TokenArrow, "->"},
		{"=>", TokenFatArrow, "=>"},
		{"..", TokenDotDot, ".."},
		{";", TokenSemicolon, ";"},
	}

	for _, tt := range tests {
		t.Run(tt.wantLit, func(t *testing.T) {
			tokens, err := Tokenize(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(tokens) != 2 {
				t.Fatalf("expected 2 tokens (token + EOF), got %d: %v", len(tokens), tokens)
			}
			tok := tokens[0]
			if tok.Type != tt.wantType {
				t.Errorf("type: got %v, want %v", tok.Type, tt.wantType)
			}
			if tok.Literal != tt.wantLit {
				t.Errorf("literal: got %q, want %q", tok.Literal, tt.wantLit)
			}
		})
	}
}

func TestKeywords(t *testing.T) {
	tests := []struct {
		input    string
		wantType TokenType
	}{
		{"let", TokenLet},
		{"var", TokenVar},
		{"func", TokenFunc},
		{"class", TokenClass},
		{"trait", TokenTrait},
		{"actor", TokenActor},
		{"module", TokenModule},
		{"import", TokenImport},
		{"export", TokenExport},
		{"if", TokenIf},
		{"else", TokenElse},
		{"while", TokenWhile},
		{"for", TokenFor},
		{"in", TokenIn},
		{"match", TokenMatch},
		{"case", TokenCase},
		{"return", TokenReturn},
		{"self", TokenSelf},
		{"nil", TokenNil},
		{"true", TokenTrue},
		{"false", TokenFalse},
		{"require", TokenRequire},
		{"spawn", TokenSpawn},
		{"await", TokenAwait},
		{"receive", TokenReceive},
		{"loop", TokenLoop},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			tokens, err := Tokenize(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tokens[0].Type != tt.wantType {
				t.Errorf("got %v, want %v", tokens[0].Type, tt.wantType)
			}
		})
	}
}

func TestClassFunc(t *testing.T) {
	tokens, err := Tokenize("class func new(x, y)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ TokenType
		lit string
	}{
		{TokenClassFunc, "class func"},
		{TokenIdent, "new"},
		{TokenLParen, "("},
		{TokenIdent, "x"},
		{TokenComma, ","},
		{TokenIdent, "y"},
		{TokenRParen, ")"},
		{TokenEOF, ""},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(tokens), tokens)
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.typ {
			t.Errorf("token[%d] type: got %v, want %v", i, tokens[i].Type, exp.typ)
		}
		if tokens[i].Literal != exp.lit {
			t.Errorf("token[%d] literal: got %q, want %q", i, tokens[i].Literal, exp.lit)
		}
	}
}

func TestClassNotFollowedByFunc(t *testing.T) {
	tokens, err := Tokenize("class Point")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenClass {
		t.Errorf("expected TokenClass, got %v", tokens[0].Type)
	}
	if tokens[1].Type != TokenIdent {
		t.Errorf("expected TokenIdent, got %v", tokens[1].Type)
	}
}

func TestNumberLiterals(t *testing.T) {
	tests := []struct {
		input    string
		wantType TokenType
		wantLit  string
	}{
		{"42", TokenInt, "42"},
		{"0", TokenInt, "0"},
		{"3.14", TokenFloat, "3.14"},
		{"100.0", TokenFloat, "100.0"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			tokens, err := Tokenize(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tok := tokens[0]
			if tok.Type != tt.wantType {
				t.Errorf("type: got %v, want %v", tok.Type, tt.wantType)
			}
			if tok.Literal != tt.wantLit {
				t.Errorf("literal: got %q, want %q", tok.Literal, tt.wantLit)
			}
		})
	}
}

func TestDotAfterInt(t *testing.T) {
	// 42.sqrt should be INT DOT IDENT, not FLOAT
	tokens, err := Tokenize("42.sqrt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenInt || tokens[0].Literal != "42" {
		t.Errorf("token[0]: got %v %q, want INT 42", tokens[0].Type, tokens[0].Literal)
	}
	if tokens[1].Type != TokenDot {
		t.Errorf("token[1]: got %v, want DOT", tokens[1].Type)
	}
	if tokens[2].Type != TokenIdent || tokens[2].Literal != "sqrt" {
		t.Errorf("token[2]: got %v %q, want IDENT sqrt", tokens[2].Type, tokens[2].Literal)
	}
}

func TestStringLiterals(t *testing.T) {
	tests := []struct {
		input   string
		wantLit string
	}{
		{`"hello"`, "hello"},
		{`""`, ""},
		{`"hello world"`, "hello world"},
		{`"tab\there"`, "tab\there"},
		{`"new\nline"`, "new\nline"},
		{`"escaped\"quote"`, "escaped\"quote"},
		{`"back\\slash"`, "back\\slash"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			tokens, err := Tokenize(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tok := tokens[0]
			if tok.Type != TokenString {
				t.Errorf("type: got %v, want STRING", tok.Type)
			}
			if tok.Literal != tt.wantLit {
				t.Errorf("literal: got %q, want %q", tok.Literal, tt.wantLit)
			}
		})
	}
}

func TestUnterminatedString(t *testing.T) {
	_, err := Tokenize(`"unterminated`)
	if err == nil {
		t.Fatal("expected error for unterminated string")
	}
}

func TestSymbolLiterals(t *testing.T) {
	tokens, err := Tokenize(":foo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenSymbol {
		t.Errorf("type: got %v, want SYMBOL", tokens[0].Type)
	}
	if tokens[0].Literal != "foo" {
		t.Errorf("literal: got %q, want %q", tokens[0].Literal, "foo")
	}
}

func TestColonNotSymbol(t *testing.T) {
	// ": Number" should be COLON IDENT, not a symbol
	tokens, err := Tokenize(": Number")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenColon {
		t.Errorf("token[0]: got %v, want COLON", tokens[0].Type)
	}
	if tokens[1].Type != TokenIdent {
		t.Errorf("token[1]: got %v, want IDENT", tokens[1].Type)
	}
}

func TestComments(t *testing.T) {
	tokens, err := Tokenize("let x = 42 // this is a comment\nlet y = 10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []TokenType{
		TokenLet, TokenIdent, TokenAssign, TokenInt,
		TokenLet, TokenIdent, TokenAssign, TokenInt,
		TokenEOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(tokens), tokens)
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token[%d]: got %v, want %v", i, tokens[i].Type, exp)
		}
	}
}

func TestPositionTracking(t *testing.T) {
	tokens, err := Tokenize("let x\nlet y")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// "let" on line 1
	if tokens[0].Pos.Line != 1 {
		t.Errorf("token[0] line: got %d, want 1", tokens[0].Pos.Line)
	}

	// "let" on line 2
	if tokens[2].Pos.Line != 2 {
		t.Errorf("token[2] line: got %d, want 2", tokens[2].Pos.Line)
	}
}

func TestIdentifiers(t *testing.T) {
	tests := []struct {
		input   string
		wantLit string
	}{
		{"foo", "foo"},
		{"_bar", "_bar"},
		{"camelCase", "camelCase"},
		{"with123", "with123"},
		{"_", "_"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			tokens, err := Tokenize(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tokens[0].Type != TokenIdent {
				t.Errorf("type: got %v, want IDENT", tokens[0].Type)
			}
			if tokens[0].Literal != tt.wantLit {
				t.Errorf("literal: got %q, want %q", tokens[0].Literal, tt.wantLit)
			}
		})
	}
}

func TestFullExpression(t *testing.T) {
	tokens, err := Tokenize("let x = 3 + 4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ TokenType
		lit string
	}{
		{TokenLet, "let"},
		{TokenIdent, "x"},
		{TokenAssign, "="},
		{TokenInt, "3"},
		{TokenPlus, "+"},
		{TokenInt, "4"},
		{TokenEOF, ""},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}

	for i, exp := range expected {
		if tokens[i].Type != exp.typ || tokens[i].Literal != exp.lit {
			t.Errorf("token[%d]: got {%v, %q}, want {%v, %q}",
				i, tokens[i].Type, tokens[i].Literal, exp.typ, exp.lit)
		}
	}
}

func TestBlockSyntax(t *testing.T) {
	tokens, err := Tokenize("{ |x, y| x + y }")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []TokenType{
		TokenLBrace, TokenPipe, TokenIdent, TokenComma, TokenIdent, TokenPipe,
		TokenIdent, TokenPlus, TokenIdent, TokenRBrace, TokenEOF,
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d: %v", len(expected), len(tokens), tokens)
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token[%d]: got %v, want %v", i, tokens[i].Type, exp)
		}
	}
}

func TestRangeSyntax(t *testing.T) {
	tokens, err := Tokenize("1..10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []TokenType{TokenInt, TokenDotDot, TokenInt, TokenEOF}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token[%d]: got %v, want %v", i, tokens[i].Type, exp)
		}
	}
}

func TestInvalidEscape(t *testing.T) {
	_, err := Tokenize(`"bad\x"`)
	if err == nil {
		t.Fatal("expected error for invalid escape sequence")
	}
}

func TestUnexpectedCharacter(t *testing.T) {
	_, err := Tokenize("@")
	if err == nil {
		t.Fatal("expected error for unexpected character")
	}
}

func TestLoneAmpersand(t *testing.T) {
	_, err := Tokenize("&")
	if err == nil {
		t.Fatal("expected error for lone '&'")
	}
}

func TestMatchArm(t *testing.T) {
	tokens, err := Tokenize(`case 0 => "zero"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []TokenType{
		TokenCase, TokenInt, TokenFatArrow, TokenString, TokenEOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Type != exp {
			t.Errorf("token[%d]: got %v, want %v", i, tokens[i].Type, exp)
		}
	}
}

func TestWhitespaceHandling(t *testing.T) {
	tokens, err := Tokenize("  \t  42  \t  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	if tokens[0].Type != TokenInt || tokens[0].Literal != "42" {
		t.Errorf("got %v %q, want INT 42", tokens[0].Type, tokens[0].Literal)
	}
}

func TestEmptyInput(t *testing.T) {
	tokens, err := Tokenize("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 1 || tokens[0].Type != TokenEOF {
		t.Errorf("expected single EOF token, got %v", tokens)
	}
}
