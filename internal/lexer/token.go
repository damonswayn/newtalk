package lexer

import "fmt"

// TokenType represents the type of a lexical token.
type TokenType int

const (
	// Special
	TokenEOF TokenType = iota
	TokenIllegal

	// Literals
	TokenIdent
	TokenInt
	TokenFloat
	TokenString
	TokenSymbol

	// Keywords
	TokenLet
	TokenVar
	TokenFunc
	TokenClass
	TokenClassFunc
	TokenTrait
	TokenProtocol
	TokenActor
	TokenModule
	TokenImport
	TokenExport
	TokenImplements
	TokenIf
	TokenElse
	TokenWhile
	TokenFor
	TokenIn
	TokenMatch
	TokenCase
	TokenReturn
	TokenSelf
	TokenNil
	TokenTrue
	TokenFalse
	TokenRequire
	TokenSpawn
	TokenAwait
	TokenReceive
	TokenLoop
	TokenTry
	TokenCatch
	TokenThrow
	TokenFinally

	// Operators
	TokenPlus
	TokenMinus
	TokenStar
	TokenSlash
	TokenPercent
	TokenEq
	TokenNotEq
	TokenLess
	TokenGreater
	TokenLessEq
	TokenGreaterEq
	TokenConcat
	TokenAnd
	TokenOr
	TokenBang
	TokenAssign

	// Delimiters
	TokenLParen
	TokenRParen
	TokenLBrace
	TokenRBrace
	TokenLBracket
	TokenRBracket
	TokenHashBrace
	TokenComma
	TokenDot
	TokenQuestionDot
	TokenPipe
	TokenPipeArrow
	TokenColon
	TokenArrow
	TokenFatArrow
	TokenDotDot
	TokenSemicolon
	TokenNewline

	// String interpolation
	TokenStringStart // opening part of interpolated string
	TokenStringPart  // middle segment between interpolations
	TokenStringEnd   // closing part of interpolated string
)

var tokenNames = map[TokenType]string{
	TokenEOF:     "EOF",
	TokenIllegal: "ILLEGAL",

	TokenIdent:  "IDENT",
	TokenInt:    "INT",
	TokenFloat:  "FLOAT",
	TokenString: "STRING",
	TokenSymbol: "SYMBOL",

	TokenLet:        "let",
	TokenVar:        "var",
	TokenFunc:       "func",
	TokenClass:      "class",
	TokenClassFunc:  "class func",
	TokenTrait:      "trait",
	TokenProtocol:   "protocol",
	TokenActor:      "actor",
	TokenModule:     "module",
	TokenImport:     "import",
	TokenExport:     "export",
	TokenImplements: "implements",
	TokenIf:         "if",
	TokenElse:       "else",
	TokenWhile:      "while",
	TokenFor:        "for",
	TokenIn:         "in",
	TokenMatch:      "match",
	TokenCase:       "case",
	TokenReturn:     "return",
	TokenSelf:       "self",
	TokenNil:        "nil",
	TokenTrue:       "true",
	TokenFalse:      "false",
	TokenRequire:    "require",
	TokenSpawn:      "spawn",
	TokenAwait:      "await",
	TokenReceive:    "receive",
	TokenLoop:       "loop",
	TokenTry:        "try",
	TokenCatch:      "catch",
	TokenThrow:      "throw",
	TokenFinally:    "finally",

	TokenPlus:      "+",
	TokenMinus:     "-",
	TokenStar:      "*",
	TokenSlash:     "/",
	TokenPercent:   "%",
	TokenEq:        "==",
	TokenNotEq:     "!=",
	TokenLess:      "<",
	TokenGreater:   ">",
	TokenLessEq:    "<=",
	TokenGreaterEq: ">=",
	TokenConcat:    "++",
	TokenAnd:       "&&",
	TokenOr:        "||",
	TokenBang:      "!",
	TokenAssign:    "=",

	TokenLParen:      "(",
	TokenRParen:      ")",
	TokenLBrace:      "{",
	TokenRBrace:      "}",
	TokenLBracket:    "[",
	TokenRBracket:    "]",
	TokenHashBrace:   "#{",
	TokenComma:       ",",
	TokenDot:         ".",
	TokenQuestionDot: "?.",
	TokenPipe:        "|",
	TokenPipeArrow:   "|>",
	TokenColon:       ":",
	TokenArrow:       "->",
	TokenFatArrow:    "=>",
	TokenDotDot:      "..",
	TokenSemicolon:   ";",
	TokenNewline:     "NEWLINE",

	TokenStringStart: "STRING_START",
	TokenStringPart:  "STRING_PART",
	TokenStringEnd:   "STRING_END",
}

func (t TokenType) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	return fmt.Sprintf("TokenType(%d)", int(t))
}

// Position represents a source location.
type Position struct {
	File   string
	Line   int
	Column int
}

func (p Position) String() string {
	if p.File != "" {
		return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Column)
	}
	return fmt.Sprintf("%d:%d", p.Line, p.Column)
}

// Token represents a single lexical token.
type Token struct {
	Type    TokenType
	Literal string
	Pos     Position
}

func (t Token) String() string {
	return fmt.Sprintf("%s %s at %s", t.Type, t.Literal, t.Pos)
}

var keywords = map[string]TokenType{
	"let":        TokenLet,
	"var":        TokenVar,
	"func":       TokenFunc,
	"class":      TokenClass,
	"trait":      TokenTrait,
	"protocol":   TokenProtocol,
	"actor":      TokenActor,
	"module":     TokenModule,
	"import":     TokenImport,
	"export":     TokenExport,
	"implements": TokenImplements,
	"if":         TokenIf,
	"else":       TokenElse,
	"while":      TokenWhile,
	"for":        TokenFor,
	"in":         TokenIn,
	"match":      TokenMatch,
	"case":       TokenCase,
	"return":     TokenReturn,
	"self":       TokenSelf,
	"nil":        TokenNil,
	"true":       TokenTrue,
	"false":      TokenFalse,
	"require":    TokenRequire,
	"spawn":      TokenSpawn,
	"await":      TokenAwait,
	"receive":    TokenReceive,
	"loop":       TokenLoop,
	"try":        TokenTry,
	"catch":      TokenCatch,
	"throw":      TokenThrow,
	"finally":    TokenFinally,
}

// lookupIdent returns the token type for an identifier string,
// checking if it is a keyword.
func lookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TokenIdent
}
