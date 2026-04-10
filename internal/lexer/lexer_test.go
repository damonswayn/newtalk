package lexer

import (
	"testing"
)

func TestNextTokenIncludesNewlineAndEOF(t *testing.T) {
	l := New("+\n-")

	tests := []struct {
		wantType TokenType
		wantLit  string
	}{
		{TokenPlus, "+"},
		{TokenNewline, "\n"},
		{TokenMinus, "-"},
		{TokenEOF, ""},
	}

	for i, tt := range tests {
		tok, err := l.NextToken()
		if err != nil {
			t.Fatalf("token %d unexpected error: %v", i, err)
		}
		if tok.Type != tt.wantType {
			t.Fatalf("token %d type: got %v, want %v", i, tok.Type, tt.wantType)
		}
		if tok.Literal != tt.wantLit {
			t.Fatalf("token %d literal: got %q, want %q", i, tok.Literal, tt.wantLit)
		}
	}
}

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
		{"|>", TokenPipeArrow, "|>"},
		{":", TokenColon, ":"},
		{"->", TokenArrow, "->"},
		{"=>", TokenFatArrow, "=>"},
		{"..", TokenDotDot, ".."},
		{"?.", TokenQuestionDot, "?."},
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
		{"protocol", TokenProtocol},
		{"actor", TokenActor},
		{"module", TokenModule},
		{"import", TokenImport},
		{"export", TokenExport},
		{"implements", TokenImplements},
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

func TestArrowFuncSyntax(t *testing.T) {
	tokens, err := Tokenize("(x, y) => x + y")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []TokenType{
		TokenLParen, TokenIdent, TokenComma, TokenIdent, TokenRParen,
		TokenFatArrow, TokenIdent, TokenPlus, TokenIdent, TokenEOF,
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

func TestLoneHash(t *testing.T) {
	_, err := Tokenize("#")
	if err == nil {
		t.Fatal("expected error for lone '#'")
	}
}

func TestLoneQuestionMark(t *testing.T) {
	_, err := Tokenize("?")
	if err == nil {
		t.Fatal("expected error for lone '?'")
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

func TestNullEscapeInString(t *testing.T) {
	tokens, err := Tokenize(`"null\0byte"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Literal != "null\x00byte" {
		t.Errorf("literal: got %q, want %q", tokens[0].Literal, "null\x00byte")
	}
}

func TestUnicodeIdentifier(t *testing.T) {
	tokens, err := Tokenize("let café = 42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[1].Type != TokenIdent || tokens[1].Literal != "café" {
		t.Errorf("got %v %q, want IDENT café", tokens[1].Type, tokens[1].Literal)
	}
}

func TestColumnTracking(t *testing.T) {
	tokens, err := Tokenize("let x = 42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		col int
		lit string
	}{
		{1, "let"},
		{5, "x"},
		{7, "="},
		{9, "42"},
	}
	for i, exp := range expected {
		if tokens[i].Pos.Column != exp.col {
			t.Errorf("token %q: column got %d, want %d", exp.lit, tokens[i].Pos.Column, exp.col)
		}
	}
}

func TestColumnTrackingAcrossNewlines(t *testing.T) {
	// Kills mutant: l.column = 0 → l.column = 1 in newline()
	tokens, err := Tokenize("ab\ncd")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "ab" at 1:1, "cd" at 2:1
	if tokens[0].Pos.Line != 1 || tokens[0].Pos.Column != 1 {
		t.Errorf("token 'ab': got %d:%d, want 1:1", tokens[0].Pos.Line, tokens[0].Pos.Column)
	}
	if tokens[1].Pos.Line != 2 || tokens[1].Pos.Column != 1 {
		t.Errorf("token 'cd': got %d:%d, want 2:1", tokens[1].Pos.Line, tokens[1].Pos.Column)
	}
}

func TestEOFTokenColumn(t *testing.T) {
	// Kills mutant: l.column++ → _ = l.column in advance() EOF path
	tokens, err := Tokenize("x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// "x" is at column 1, EOF should be at column 2
	eof := tokens[len(tokens)-1]
	if eof.Type != TokenEOF {
		t.Fatalf("last token: got %v, want EOF", eof.Type)
	}
	if eof.Pos.Column != 2 {
		t.Errorf("EOF column: got %d, want 2", eof.Pos.Column)
	}
}

func TestAdvancePastEOFDoesNotOverflow(t *testing.T) {
	l := New("")
	// Advance many times past EOF — should not panic or keep incrementing.
	colAfterFirst := l.column
	for range 100 {
		l.advance()
	}
	if l.ch != 0 {
		t.Errorf("expected ch=0 at EOF, got %d", l.ch)
	}
	// Kills mutant: l.ch == 0 → l.ch == 1 in advance() guard.
	// If the guard doesn't fire, column keeps incrementing.
	if l.column != colAfterFirst {
		t.Errorf("column should not change after repeated advance at EOF: got %d, want %d",
			l.column, colAfterFirst)
	}
}

func TestClassFuncLookaheadRestoresPosition(t *testing.T) {
	// Kills mutants: restoreState field assignments removed (pos, line, column)
	// "class\nPoint" — class is on line 1, Point on line 2.
	// The lookahead reads "Point", sees it's not "func", and restores.
	// Point must still appear at line 2 col 1.
	tokens, err := Tokenize("class\nPoint")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenClass {
		t.Fatalf("token[0]: got %v, want class", tokens[0].Type)
	}
	point := tokens[1]
	if point.Type != TokenIdent || point.Literal != "Point" {
		t.Fatalf("token[1]: got %v %q, want IDENT Point", point.Type, point.Literal)
	}
	if point.Pos.Line != 2 {
		t.Errorf("Point line: got %d, want 2", point.Pos.Line)
	}
	if point.Pos.Column != 1 {
		t.Errorf("Point column: got %d, want 1", point.Pos.Column)
	}
}

func TestCommentAtEndOfFile(t *testing.T) {
	tokens, err := Tokenize("42 // comment with no trailing newline")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tokens) != 2 || tokens[0].Type != TokenInt {
		t.Errorf("expected [INT, EOF], got %v", tokens)
	}
}

func TestMultipleConsecutiveComments(t *testing.T) {
	tokens, err := Tokenize("// comment 1\n// comment 2\n42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenInt || tokens[0].Literal != "42" {
		t.Errorf("expected INT 42 after comments, got %v %q", tokens[0].Type, tokens[0].Literal)
	}
}

func TestClassAtEndOfInput(t *testing.T) {
	// "class" at EOF should not panic during class func lookahead.
	tokens, err := Tokenize("class")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenClass {
		t.Errorf("expected TokenClass, got %v", tokens[0].Type)
	}
}

func TestClassFollowedByNonFunc(t *testing.T) {
	// "class 42" — class lookahead sees a non-identifier, restores state.
	tokens, err := Tokenize("class 42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenClass {
		t.Errorf("expected TokenClass, got %v", tokens[0].Type)
	}
	if tokens[1].Type != TokenInt {
		t.Errorf("expected TokenInt, got %v", tokens[1].Type)
	}
}

func TestSymbolWithDigits(t *testing.T) {
	tokens, err := Tokenize(":foo123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenSymbol || tokens[0].Literal != "foo123" {
		t.Errorf("got %v %q, want SYMBOL foo123", tokens[0].Type, tokens[0].Literal)
	}
}

func TestStringMultipleEscapes(t *testing.T) {
	tokens, err := Tokenize(`"a\tb\nc\\"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Literal != "a\tb\nc\\" {
		t.Errorf("literal: got %q, want %q", tokens[0].Literal, "a\tb\nc\\")
	}
}

func TestStringNewlineTerminates(t *testing.T) {
	_, err := Tokenize("\"unterminated\n\"")
	if err == nil {
		t.Fatal("expected error for string containing raw newline")
	}
}

func TestConsecutiveOperators(t *testing.T) {
	tokens, err := Tokenize("+-")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Type != TokenPlus || tokens[1].Type != TokenMinus {
		t.Errorf("expected PLUS MINUS, got %v %v", tokens[0].Type, tokens[1].Type)
	}
}

func TestSemicolon(t *testing.T) {
	tokens, err := Tokenize("a ; b")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[1].Type != TokenSemicolon {
		t.Errorf("expected SEMICOLON, got %v", tokens[1].Type)
	}
}

func TestTokenTypeStringFallback(t *testing.T) {
	unknown := TokenType(9999)
	s := unknown.String()
	if s != "TokenType(9999)" {
		t.Errorf("got %q, want %q", s, "TokenType(9999)")
	}
}

func TestPositionString(t *testing.T) {
	p := Position{Line: 3, Column: 7}
	if p.String() != "3:7" {
		t.Errorf("got %q, want %q", p.String(), "3:7")
	}
}

func TestPositionStringWithFile(t *testing.T) {
	p := Position{File: "examples/hello.nt", Line: 3, Column: 7}
	if p.String() != "examples/hello.nt:3:7" {
		t.Errorf("got %q, want %q", p.String(), "examples/hello.nt:3:7")
	}
}

func TestTokenizeFileSetsTokenFilename(t *testing.T) {
	tokens, err := TokenizeFile("examples/hello.nt", "let x = 42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tokens[0].Pos.File != "examples/hello.nt" {
		t.Fatalf("token file = %q, want %q", tokens[0].Pos.File, "examples/hello.nt")
	}
}

func TestStringInterpolation(t *testing.T) {
	tokens, err := Tokenize(`"Hello, #{name}!"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ TokenType
		lit string
	}{
		{TokenStringStart, "Hello, "},
		{TokenIdent, "name"},
		{TokenStringEnd, "!"},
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

func TestStringInterpolationMultiple(t *testing.T) {
	tokens, err := Tokenize(`"#{a} and #{b}"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ TokenType
		lit string
	}{
		{TokenStringStart, ""},
		{TokenIdent, "a"},
		{TokenStringPart, " and "},
		{TokenIdent, "b"},
		{TokenStringEnd, ""},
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

func TestStringInterpolationEscape(t *testing.T) {
	tokens, err := Tokenize(`"\#{not interpolated}"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[0].Type != TokenString {
		t.Errorf("type: got %v, want STRING", tokens[0].Type)
	}
	if tokens[0].Literal != "#{not interpolated}" {
		t.Errorf("literal: got %q, want %q", tokens[0].Literal, "#{not interpolated}")
	}
}

func TestStringNoInterpolation(t *testing.T) {
	tokens, err := Tokenize(`"plain string"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d: %v", len(tokens), tokens)
	}
	if tokens[0].Type != TokenString {
		t.Errorf("type: got %v, want STRING", tokens[0].Type)
	}
	if tokens[0].Literal != "plain string" {
		t.Errorf("literal: got %q, want %q", tokens[0].Literal, "plain string")
	}
}

func TestStringInterpolationWithExpression(t *testing.T) {
	tokens, err := Tokenize(`"result: #{2 + 2}"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []struct {
		typ TokenType
		lit string
	}{
		{TokenStringStart, "result: "},
		{TokenInt, "2"},
		{TokenPlus, "+"},
		{TokenInt, "2"},
		{TokenStringEnd, ""},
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

func TestStringInterpolationNestedBraces(t *testing.T) {
	// Test that braces inside the interpolation expression are tracked correctly.
	tokens, err := Tokenize(`"#{ { 1 + 2 } }"`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// STRING_START(""), LBRACE, INT, PLUS, INT, RBRACE, STRING_END("")
	if tokens[0].Type != TokenStringStart {
		t.Errorf("token[0]: got %v, want STRING_START", tokens[0].Type)
	}
	last := tokens[len(tokens)-2] // last before EOF
	if last.Type != TokenStringEnd {
		t.Errorf("last non-EOF token: got %v, want STRING_END", last.Type)
	}
}

func TestTokenString(t *testing.T) {
	tok := Token{Type: TokenInt, Literal: "42", Pos: Position{Line: 1, Column: 1}}
	s := tok.String()
	if s != "INT 42 at 1:1" {
		t.Errorf("got %q, want %q", s, "INT 42 at 1:1")
	}
}

func TestTokenStringWithFile(t *testing.T) {
	tok := Token{Type: TokenInt, Literal: "42", Pos: Position{File: "examples/hello.nt", Line: 1, Column: 1}}
	s := tok.String()
	if s != "INT 42 at examples/hello.nt:1:1" {
		t.Errorf("got %q, want %q", s, "INT 42 at examples/hello.nt:1:1")
	}
}
