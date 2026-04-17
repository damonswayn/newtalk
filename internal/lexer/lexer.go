package lexer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lexer produces tokens from Newtalk source code.
type Lexer struct {
	file            string
	input           string
	pos             int  // current position in input (points to current char)
	readPos         int  // current reading position (after current char)
	ch              rune // current character under examination
	line            int
	column          int
	inInterpolation bool
	braceDepth      int
}

// New creates a new Lexer for the given input.
func New(input string) *Lexer {
	return NewWithFile("", input)
}

// NewWithFile creates a new Lexer for the given input and source filename.
func NewWithFile(file string, input string) *Lexer {
	l := &Lexer{
		file:   file,
		input:  input,
		line:   1,
		column: 0,
	}
	l.advance()
	return l
}

// Tokenize lexes the entire input and returns all tokens.
// Newline tokens are stripped from the output since the parser
// currently treats newlines as insignificant whitespace.
func Tokenize(input string) ([]Token, error) {
	return TokenizeFile("", input)
}

// TokenizeFile lexes the entire input and records the source filename on token positions.
func TokenizeFile(file string, input string) ([]Token, error) {
	l := NewWithFile(file, input)
	var tokens []Token
	for {
		tok, err := l.NextToken()
		if err != nil {
			return nil, err
		}
		if tok.Type == TokenNewline {
			continue
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			break
		}
	}
	return tokens, nil
}

func (l *Lexer) advance() {
	if l.readPos >= len(l.input) {
		if l.ch == 0 {
			return // already at EOF, don't keep incrementing
		}
		l.ch = 0
		l.pos = l.readPos
		l.column++
		return
	}
	r, size := utf8.DecodeRuneInString(l.input[l.readPos:])
	l.pos = l.readPos
	l.readPos += size
	l.ch = r
	l.column++
}

func (l *Lexer) peek() rune {
	if l.readPos >= len(l.input) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(l.input[l.readPos:])
	return r
}

func (l *Lexer) currentPos() Position {
	return Position{File: l.file, Line: l.line, Column: l.column}
}

func (l *Lexer) newline() {
	l.line++
	// Column is 1 because advance() has already read the first
	// character on the new line before newline() is called.
	l.column = 1
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\r' {
		l.advance()
	}
}

func (l *Lexer) skipLineComment() {
	for l.ch != '\n' && l.ch != 0 {
		l.advance()
	}
}

// NextToken returns the next token from the input.
func (l *Lexer) NextToken() (Token, error) {
	l.skipWhitespace()

	pos := l.currentPos()

	// If inside a string interpolation, check for closing brace.
	if l.inInterpolation {
		if l.ch == '}' {
			l.braceDepth--
			if l.braceDepth == 0 {
				l.inInterpolation = false
				l.advance() // consume '}'
				return l.readStringContinuation(l.currentPos())
			}
		}
	}

	if l.ch == '/' && l.peek() == '/' {
		l.skipLineComment()
		return l.NextToken()
	}

	if l.ch == 0 {
		return Token{Type: TokenEOF, Literal: "", Pos: pos}, nil
	}

	if l.ch == '\n' {
		l.advance()
		l.newline()
		return Token{Type: TokenNewline, Literal: "\n", Pos: pos}, nil
	}

	if tok, ok, err := l.readOperatorToken(pos); ok {
		return tok, err
	}

	if tok, ok, err := l.readDelimiterToken(pos); ok {
		return tok, err
	}

	if l.ch == '"' {
		return l.readString(pos)
	}

	if isDigit(l.ch) {
		return l.readNumber(pos), nil
	}

	if isLetter(l.ch) {
		return l.readIdentOrKeyword(pos), nil
	}

	ch := l.ch
	l.advance()
	return Token{}, l.errorf(pos, "unexpected character %q", ch)
}

func (l *Lexer) readOperatorToken(pos Position) (Token, bool, error) {
	if l.ch == '+' {
		if l.peek() == '+' {
			l.advance()
			l.advance()
			return Token{Type: TokenConcat, Literal: "++", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenPlus, Literal: "+", Pos: pos}, true, nil
	}

	if l.ch == '-' {
		if l.peek() == '>' {
			l.advance()
			l.advance()
			return Token{Type: TokenArrow, Literal: "->", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenMinus, Literal: "-", Pos: pos}, true, nil
	}

	if l.ch == '*' {
		l.advance()
		return Token{Type: TokenStar, Literal: "*", Pos: pos}, true, nil
	}

	if l.ch == '/' {
		l.advance()
		return Token{Type: TokenSlash, Literal: "/", Pos: pos}, true, nil
	}

	if l.ch == '%' {
		l.advance()
		return Token{Type: TokenPercent, Literal: "%", Pos: pos}, true, nil
	}

	if l.ch == '=' {
		if l.peek() == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenEq, Literal: "==", Pos: pos}, true, nil
		}
		if l.peek() == '>' {
			l.advance()
			l.advance()
			return Token{Type: TokenFatArrow, Literal: "=>", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenAssign, Literal: "=", Pos: pos}, true, nil
	}

	if l.ch == '!' {
		if l.peek() == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenNotEq, Literal: "!=", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenBang, Literal: "!", Pos: pos}, true, nil
	}

	if l.ch == '<' {
		if l.peek() == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenLessEq, Literal: "<=", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenLess, Literal: "<", Pos: pos}, true, nil
	}

	if l.ch == '>' {
		if l.peek() == '=' {
			l.advance()
			l.advance()
			return Token{Type: TokenGreaterEq, Literal: ">=", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenGreater, Literal: ">", Pos: pos}, true, nil
	}

	if l.ch == '&' {
		if l.peek() == '&' {
			l.advance()
			l.advance()
			return Token{Type: TokenAnd, Literal: "&&", Pos: pos}, true, nil
		}
		l.advance()
		return Token{}, true, l.errorf(pos, "unexpected character '&', did you mean '&&'?")
	}

	if l.ch == '|' {
		if l.peek() == '|' {
			l.advance()
			l.advance()
			return Token{Type: TokenOr, Literal: "||", Pos: pos}, true, nil
		}
		if l.peek() == '>' {
			l.advance()
			l.advance()
			return Token{Type: TokenPipeArrow, Literal: "|>", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenPipe, Literal: "|", Pos: pos}, true, nil
	}

	return Token{}, false, nil
}

func (l *Lexer) readDelimiterToken(pos Position) (Token, bool, error) {
	if l.ch == '(' {
		l.advance()
		return Token{Type: TokenLParen, Literal: "(", Pos: pos}, true, nil
	}

	if l.ch == ')' {
		l.advance()
		return Token{Type: TokenRParen, Literal: ")", Pos: pos}, true, nil
	}

	if l.ch == '{' {
		if l.inInterpolation {
			l.braceDepth++
		}
		l.advance()
		return Token{Type: TokenLBrace, Literal: "{", Pos: pos}, true, nil
	}

	if l.ch == '}' {
		l.advance()
		return Token{Type: TokenRBrace, Literal: "}", Pos: pos}, true, nil
	}

	if l.ch == '[' {
		l.advance()
		return Token{Type: TokenLBracket, Literal: "[", Pos: pos}, true, nil
	}

	if l.ch == ']' {
		l.advance()
		return Token{Type: TokenRBracket, Literal: "]", Pos: pos}, true, nil
	}

	if l.ch == '#' {
		if l.peek() == '{' {
			l.advance()
			l.advance()
			return Token{Type: TokenHashBrace, Literal: "#{", Pos: pos}, true, nil
		}
		l.advance()
		return Token{}, true, l.errorf(pos, "unexpected character '#'")
	}

	if l.ch == ',' {
		l.advance()
		return Token{Type: TokenComma, Literal: ",", Pos: pos}, true, nil
	}

	if l.ch == '.' {
		if l.peek() == '.' {
			l.advance()
			l.advance()
			return Token{Type: TokenDotDot, Literal: "..", Pos: pos}, true, nil
		}
		l.advance()
		return Token{Type: TokenDot, Literal: ".", Pos: pos}, true, nil
	}

	if l.ch == ':' {
		if isLetter(l.peek()) {
			tok, err := l.readSymbol(pos)
			return tok, true, err
		}
		l.advance()
		return Token{Type: TokenColon, Literal: ":", Pos: pos}, true, nil
	}

	if l.ch == '?' {
		if l.peek() == '.' {
			l.advance()
			l.advance()
			return Token{Type: TokenQuestionDot, Literal: "?.", Pos: pos}, true, nil
		}
		l.advance()
		return Token{}, true, l.errorf(pos, "unexpected character '?'")
	}

	if l.ch == ';' {
		l.advance()
		return Token{Type: TokenSemicolon, Literal: ";", Pos: pos}, true, nil
	}

	return Token{}, false, nil
}

func (l *Lexer) readIdentOrKeyword(pos Position) Token {
	start := l.pos
	for isLetter(l.ch) || isDigit(l.ch) {
		l.advance()
	}
	literal := l.input[start:l.pos]
	tokType := lookupIdent(literal)

	// Handle "class func" as a single token.
	if tokType == TokenClass {
		saved := l.saveState()
		l.skipWhitespace()
		if l.ch != 0 && isLetter(l.ch) {
			wordStart := l.pos
			for isLetter(l.ch) || isDigit(l.ch) {
				l.advance()
			}
			word := l.input[wordStart:l.pos]
			if word == "func" {
				return Token{Type: TokenClassFunc, Literal: "class func", Pos: pos}
			}
		}
		l.restoreState(saved)
	}

	return Token{Type: tokType, Literal: literal, Pos: pos}
}

func (l *Lexer) readNumber(pos Position) Token {
	start := l.pos
	isFloat := false
	for isDigit(l.ch) {
		l.advance()
	}
	if l.ch == '.' && isDigit(l.peek()) {
		isFloat = true
		l.advance() // consume '.'
		for isDigit(l.ch) {
			l.advance()
		}
	}
	literal := l.input[start:l.pos]
	if isFloat {
		return Token{Type: TokenFloat, Literal: literal, Pos: pos}
	}
	return Token{Type: TokenInt, Literal: literal, Pos: pos}
}

func (l *Lexer) readString(pos Position) (Token, error) {
	l.advance() // consume opening '"'
	var sb strings.Builder
	for {
		if l.ch == 0 || l.ch == '\n' {
			return Token{}, l.errorf(pos, "unterminated string literal")
		}
		if l.ch == '"' {
			l.advance()
			return Token{Type: TokenString, Literal: sb.String(), Pos: pos}, nil
		}
		if l.ch == '#' && l.peek() == '{' {
			lit := sb.String()
			l.advance() // consume '#'
			l.advance() // consume '{'
			l.inInterpolation = true
			l.braceDepth = 1
			return Token{Type: TokenStringStart, Literal: lit, Pos: pos}, nil
		}
		if l.ch == '\\' {
			if err := l.handleEscape(&sb, pos); err != nil {
				return Token{}, err
			}
			continue
		}
		sb.WriteRune(l.ch)
		l.advance()
	}
}

// handleEscape consumes a backslash-introduced escape sequence and writes
// the resolved rune into sb. Call when l.ch is '\\'; on return l.ch has
// advanced past the escape. startPos is used for the error position when
// the escape is malformed.
func (l *Lexer) handleEscape(sb *strings.Builder, startPos Position) error {
	l.advance()
	switch l.ch {
	case 'n':
		sb.WriteRune('\n')
	case 't':
		sb.WriteRune('\t')
	case '\\':
		sb.WriteRune('\\')
	case '"':
		sb.WriteRune('"')
	case '0':
		sb.WriteRune('\000')
	case '#':
		sb.WriteRune('#')
	default:
		return l.errorf(startPos, "invalid escape sequence '\\%c'", l.ch)
	}
	l.advance()
	return nil
}

// readStringContinuation is called after an interpolation expression closes
// (braceDepth reaches 0). It reads the remainder of the string until the
// next interpolation or the closing quote.
func (l *Lexer) readStringContinuation(pos Position) (Token, error) {
	var sb strings.Builder
	for {
		if l.ch == 0 || l.ch == '\n' {
			return Token{}, l.errorf(pos, "unterminated string literal")
		}
		if l.ch == '"' {
			l.advance()
			return Token{Type: TokenStringEnd, Literal: sb.String(), Pos: pos}, nil
		}
		if l.ch == '#' && l.peek() == '{' {
			lit := sb.String()
			l.advance() // consume '#'
			l.advance() // consume '{'
			l.inInterpolation = true
			l.braceDepth = 1
			return Token{Type: TokenStringPart, Literal: lit, Pos: pos}, nil
		}
		if l.ch == '\\' {
			if err := l.handleEscape(&sb, pos); err != nil {
				return Token{}, err
			}
			continue
		}
		sb.WriteRune(l.ch)
		l.advance()
	}
}

func (l *Lexer) readSymbol(pos Position) (Token, error) {
	l.advance() // consume ':'
	start := l.pos
	for isLetter(l.ch) || isDigit(l.ch) {
		l.advance()
	}
	literal := l.input[start:l.pos]
	if literal == "" {
		return Token{}, l.errorf(pos, "expected symbol name after ':'")
	}
	return Token{Type: TokenSymbol, Literal: literal, Pos: pos}, nil
}

type lexerState struct {
	pos             int
	readPos         int
	ch              rune
	line            int
	column          int
	inInterpolation bool
	braceDepth      int
}

func (l *Lexer) saveState() lexerState {
	return lexerState{
		pos:             l.pos,
		readPos:         l.readPos,
		ch:              l.ch,
		line:            l.line,
		column:          l.column,
		inInterpolation: l.inInterpolation,
		braceDepth:      l.braceDepth,
	}
}

func (l *Lexer) restoreState(s lexerState) {
	l.pos = s.pos
	l.readPos = s.readPos
	l.ch = s.ch
	l.line = s.line
	l.column = s.column
	l.inInterpolation = s.inInterpolation
	l.braceDepth = s.braceDepth
}

func (l *Lexer) errorf(pos Position, format string, args ...any) error {
	return fmt.Errorf("%s: %s", pos, fmt.Sprintf(format, args...))
}

func isLetter(ch rune) bool {
	return unicode.IsLetter(ch) || ch == '_'
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}
