package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// maxParseErrors bounds how many diagnostics a single Parse call will
// collect before bailing. Large enough to surface a page of typos without
// drowning the user in a cascade triggered by one bad token.
const maxParseErrors = 10

// Parser is a recursive descent parser for Newtalk.
type Parser struct {
	tokens    []lexer.Token
	pos       int
	errors    []error
	maxErrors int
}

var errTooManyErrors = fmt.Errorf("too many errors")

// addError records a parse error and returns errTooManyErrors once the cap
// is reached so callers can unwind. Accepts the sentinel itself as input
// (the inner parser already bailed) and returns it without double-recording,
// letting outer callers drop their own "is it the sentinel?" pre-check.
func (p *Parser) addError(err error) error {
	if err == errTooManyErrors {
		return errTooManyErrors
	}
	p.errors = append(p.errors, err)
	if len(p.errors) >= p.maxErrors {
		return errTooManyErrors
	}
	return nil
}

func (p *Parser) syncToDecl() {
	for !p.check(lexer.TokenEOF) {
		switch p.current().Type {
		case lexer.TokenClass, lexer.TokenTrait, lexer.TokenProtocol,
			lexer.TokenModule, lexer.TokenActor, lexer.TokenFunc,
			lexer.TokenLet, lexer.TokenVar, lexer.TokenImport,
			lexer.TokenRequire, lexer.TokenExport:
			return
		}
		p.advance()
	}
}

func (p *Parser) syncToStmt() {
	for !p.check(lexer.TokenEOF) {
		switch p.current().Type {
		case lexer.TokenRBrace:
			return
		case lexer.TokenIf, lexer.TokenWhile, lexer.TokenFor,
			lexer.TokenReturn, lexer.TokenThrow, lexer.TokenTry,
			lexer.TokenLet, lexer.TokenVar,
			lexer.TokenClass, lexer.TokenTrait, lexer.TokenProtocol,
			lexer.TokenModule, lexer.TokenActor, lexer.TokenFunc,
			lexer.TokenClassFunc, lexer.TokenExport:
			return
		}
		p.advance()
	}
}

// Parse parses a token slice into a Program AST.
func Parse(tokens []lexer.Token) (*Program, []error) {
	p := &Parser{tokens: tokens, maxErrors: maxParseErrors}
	prog := p.parseProgram()
	return prog, p.errors
}

// ---------------------------------------------------------------------------
// Token helpers
// ---------------------------------------------------------------------------

func (p *Parser) current() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peek() lexer.Token {
	next := p.pos + 1
	if next >= len(p.tokens) {
		return lexer.Token{Type: lexer.TokenEOF}
	}
	return p.tokens[next]
}

func (p *Parser) advance() lexer.Token {
	tok := p.current()
	p.pos++
	return tok
}

func (p *Parser) expect(tt lexer.TokenType) (lexer.Token, error) {
	tok := p.current()
	if tok.Type != tt {
		return tok, p.errorf("expected %s, got %s", tt, tok.Type)
	}
	p.advance()
	return tok, nil
}

func (p *Parser) check(tt lexer.TokenType) bool {
	return p.current().Type == tt
}

func (p *Parser) match(tt lexer.TokenType) bool {
	if p.check(tt) {
		p.advance()
		return true
	}
	return false
}

// parseDeclBody loops over a brace-delimited body, invoking dispatch for
// each member token. dispatch is expected to parse one member starting at
// the current token and return a non-nil error if parsing fails. Errors
// are recorded via addError and followed by syncToStmt; returns
// errTooManyErrors once the cap is reached so callers can bail.
func (p *Parser) parseDeclBody(dispatch func() error) error {
	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		if err := dispatch(); err != nil {
			if p.addError(err) != nil {
				return errTooManyErrors
			}
			p.syncToStmt()
		}
	}
	return nil
}

// parseMorePlusIdents reads zero-or-more "+ Ident" pairs and appends each
// identifier's literal to dst. Used for trailing class trait and protocol
// lists (e.g. ": Base + Trait1 + Trait2").
func (p *Parser) parseMorePlusIdents(dst []string) ([]string, error) {
	for p.match(lexer.TokenPlus) {
		tok, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return dst, err
		}
		dst = append(dst, tok.Literal)
	}
	return dst, nil
}

// parseDottedPath reads "first.second.third" and returns the concatenated
// path with dot separators. Starts at the first identifier token, which
// must already be consumed by the caller.
func (p *Parser) parseDottedPath(first lexer.Token) (string, error) {
	var b strings.Builder
	b.WriteString(first.Literal)
	for p.match(lexer.TokenDot) {
		next, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return "", err
		}
		b.WriteByte('.')
		b.WriteString(next.Literal)
	}
	return b.String(), nil
}

// isStatementTerminator returns true if the current token cannot begin an expression,
// meaning a preceding 'return' should be treated as a bare return.
func (p *Parser) isStatementTerminator() bool {
	switch p.current().Type {
	case lexer.TokenRBrace, lexer.TokenEOF,
		lexer.TokenLet, lexer.TokenVar, lexer.TokenFunc, lexer.TokenClassFunc,
		lexer.TokenClass, lexer.TokenTrait, lexer.TokenProtocol, lexer.TokenModule, lexer.TokenImport,
		lexer.TokenExport, lexer.TokenCase, lexer.TokenElse, lexer.TokenReturn,
		lexer.TokenTry, lexer.TokenThrow:
		return true
	}
	return false
}

func (p *Parser) errorf(format string, args ...any) error {
	tok := p.current()
	return fmt.Errorf("%s: %s", tok.Pos, fmt.Sprintf(format, args...))
}

// ---------------------------------------------------------------------------
// Program
// ---------------------------------------------------------------------------

func (p *Parser) parseProgram() *Program {
	prog := &Program{}
	for !p.check(lexer.TokenEOF) {
		decl, err := p.parseTopLevel()
		if err != nil {
			if p.addError(err) != nil {
				break
			}
			p.syncToDecl()
			continue
		}
		prog.Decls = append(prog.Decls, decl)
	}
	return prog
}

func (p *Parser) parseTopLevel() (Decl, error) {
	switch p.current().Type {
	case lexer.TokenLet:
		return p.parseLetDecl()
	case lexer.TokenVar:
		return p.parseVarDecl()
	case lexer.TokenFunc:
		return p.parseFuncDecl()
	case lexer.TokenClass:
		return p.parseClassDecl()
	case lexer.TokenTrait:
		return p.parseTraitDecl()
	case lexer.TokenProtocol:
		return p.parseProtocolDecl()
	case lexer.TokenModule:
		return p.parseModuleDecl()
	case lexer.TokenImport:
		return p.parseImportDecl()
	case lexer.TokenRequire:
		return p.parseRequireDecl()
	case lexer.TokenExport:
		return p.parseExportDecl()
	case lexer.TokenActor:
		return p.parseActorDecl()
	default:
		// Allow statements (if, while, for, assignments, expression statements)
		// at the top level by wrapping them in a StmtDecl.
		pos := p.current().Pos
		stmt, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		return &StmtDecl{Stmt: stmt, DeclPos: pos}, nil
	}
}

// ---------------------------------------------------------------------------
// Declarations
// ---------------------------------------------------------------------------

func (p *Parser) parseLetDecl() (*LetDecl, error) {
	tok := p.advance() // consume 'let'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	typeAnno := ""
	if p.match(lexer.TokenColon) {
		typeTok, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		typeAnno = typeTok.Literal
	}

	if _, err := p.expect(lexer.TokenAssign); err != nil {
		return nil, err
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &LetDecl{
		Name:     name.Literal,
		TypeAnno: typeAnno,
		Value:    value,
		DeclPos:  tok.Pos,
	}, nil
}

func (p *Parser) parseVarDecl() (*VarDecl, error) {
	tok := p.advance() // consume 'var'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	typeAnno := ""
	if p.match(lexer.TokenColon) {
		typeTok, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		typeAnno = typeTok.Literal
	}

	if _, err := p.expect(lexer.TokenAssign); err != nil {
		return nil, err
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	return &VarDecl{
		Name:     name.Literal,
		TypeAnno: typeAnno,
		Value:    value,
		DeclPos:  tok.Pos,
	}, nil
}

func (p *Parser) parseFuncDecl() (*MethodDecl, error) {
	return p.parseMethodDecl(false, true)
}

func (p *Parser) parseActorDecl() (*ActorDecl, error) {
	tok := p.advance() // consume 'actor'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}

	var vars []ActorVar
	var methods []MethodDecl

	if err := p.parseDeclBody(func() error {
		switch p.current().Type {
		case lexer.TokenVar:
			v, err := p.parseActorVar()
			if err != nil {
				return err
			}
			vars = append(vars, v)
			return nil
		case lexer.TokenFunc:
			m, err := p.parseMethodDecl(false, true)
			if err != nil {
				return err
			}
			methods = append(methods, *m)
			return nil
		default:
			return p.errorf("unexpected %s in actor body (expected 'var' or 'func')", p.current().Type)
		}
	}); err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &ActorDecl{
		Name:         name.Literal,
		InstanceVars: vars,
		Methods:      methods,
		DeclPos:      tok.Pos,
	}, nil
}

func (p *Parser) parseActorVar() (ActorVar, error) {
	p.advance() // consume 'var'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return ActorVar{}, err
	}
	av := ActorVar{Name: name.Literal}
	if p.match(lexer.TokenColon) {
		typeTok, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return ActorVar{}, err
		}
		av.TypeAnno = typeTok.Literal
	}
	if p.match(lexer.TokenAssign) {
		val, err := p.parseExpr()
		if err != nil {
			return ActorVar{}, err
		}
		av.Value = val
	}
	return av, nil
}

func (p *Parser) parseMethodDecl(isClassFunc bool, bodyRequired bool) (*MethodDecl, error) {
	var tok lexer.Token
	if isClassFunc {
		tok = p.advance() // consume "class func"
	} else {
		tok = p.advance() // consume 'func'
	}

	selector, params, err := p.parseMethodSignature()
	if err != nil {
		return nil, err
	}

	returnType := ""
	if p.match(lexer.TokenArrow) {
		typeTok, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		returnType = typeTok.Literal
	}

	var body []Stmt
	if p.check(lexer.TokenLBrace) {
		body, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	} else if bodyRequired {
		return nil, p.errorf("expected method body")
	}

	return &MethodDecl{
		Selector:    selector,
		Params:      params,
		ReturnType:  returnType,
		Body:        body,
		IsClassFunc: isClassFunc,
		DeclPos:     tok.Pos,
	}, nil
}

func (p *Parser) parseMethodSignature() (string, []Param, error) {
	// Binary operator method: func + (other: Point)
	if p.isBinaryOp(p.current().Type) {
		op := p.advance()
		if _, err := p.expect(lexer.TokenLParen); err != nil {
			return "", nil, err
		}
		params, err := p.parseParamList()
		if err != nil {
			return "", nil, err
		}
		if _, err := p.expect(lexer.TokenRParen); err != nil {
			return "", nil, err
		}
		return op.Literal, params, nil
	}

	// Regular method name
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return "", nil, err
	}

	// Unary method: no parens
	if !p.check(lexer.TokenLParen) {
		return name.Literal, nil, nil
	}

	p.advance() // consume '('
	if p.check(lexer.TokenRParen) {
		p.advance()
		return name.Literal, nil, nil
	}

	params, err := p.parseParamList()
	if err != nil {
		return "", nil, err
	}

	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return "", nil, err
	}

	// Build keyword selector if any param has a label.
	hasLabels := false
	for _, param := range params {
		if param.Label != "" {
			hasLabels = true
			break
		}
	}

	if hasLabels {
		var argLabels []string
		for _, param := range params {
			argLabels = append(argLabels, param.Label)
		}
		return buildKeywordSelector(name.Literal, argLabels), params, nil
	}

	return name.Literal, params, nil
}

func (p *Parser) parseParamList() ([]Param, error) {
	var params []Param
	for {
		param, err := p.parseParam()
		if err != nil {
			return nil, err
		}
		params = append(params, param)
		if !p.match(lexer.TokenComma) {
			break
		}
	}
	return params, nil
}

func (p *Parser) parseParam() (Param, error) {
	first, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return Param{}, err
	}

	// "label: Type" — label is the external name, Type is the annotation.
	if p.match(lexer.TokenColon) {
		typeAnno := ""
		if p.check(lexer.TokenIdent) {
			typeAnno = p.advance().Literal
		}
		param := Param{Label: first.Literal, Name: first.Literal, TypeAnno: typeAnno}
		if p.match(lexer.TokenAssign) {
			def, err := p.parseExpr()
			if err != nil {
				return Param{}, err
			}
			param.Default = def
		}
		return param, nil
	}

	param := Param{Name: first.Literal}
	if p.match(lexer.TokenAssign) {
		def, err := p.parseExpr()
		if err != nil {
			return Param{}, err
		}
		param.Default = def
	}
	return param, nil
}

// buildKeywordSelector constructs a keyword selector. The method name is always
// the first keyword segment. Additional non-empty argument labels append further
// segments. Example: buildKeywordSelector("at", ["", "default"]) → "at:default:"
func buildKeywordSelector(methodName string, argLabels []string) string {
	selector := methodName + ":"
	for _, l := range argLabels {
		if l != "" {
			selector += l + ":"
		}
	}
	return selector
}

func (p *Parser) isBinaryOp(tt lexer.TokenType) bool {
	switch tt {
	case lexer.TokenPlus, lexer.TokenMinus, lexer.TokenStar, lexer.TokenSlash,
		lexer.TokenPercent, lexer.TokenEq, lexer.TokenNotEq, lexer.TokenLess,
		lexer.TokenGreater, lexer.TokenLessEq, lexer.TokenGreaterEq, lexer.TokenConcat:
		return true
	}
	return false
}

func (p *Parser) parseClassDecl() (*ClassDecl, error) {
	tok := p.advance() // consume 'class'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	superclass := ""
	var traits []string
	var protocols []string

	// Parse inheritance: "class Foo : Bar + Trait1 + Trait2"
	if p.match(lexer.TokenColon) {
		superName, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		superclass = superName.Literal

		traits, err = p.parseMorePlusIdents(traits)
		if err != nil {
			return nil, err
		}
	}

	if p.match(lexer.TokenImplements) {
		protoName, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		protocols = append(protocols, protoName.Literal)
		protocols, err = p.parseMorePlusIdents(protocols)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}

	var ivars []InstanceVar
	var methods []MethodDecl

	if err := p.parseDeclBody(func() error {
		switch p.current().Type {
		case lexer.TokenLet, lexer.TokenVar:
			ivar, err := p.parseInstanceVar()
			if err != nil {
				return err
			}
			ivars = append(ivars, ivar...)
			return nil
		case lexer.TokenFunc:
			m, err := p.parseMethodDecl(false, true)
			if err != nil {
				return err
			}
			methods = append(methods, *m)
			return nil
		case lexer.TokenClassFunc:
			m, err := p.parseMethodDecl(true, true)
			if err != nil {
				return err
			}
			methods = append(methods, *m)
			return nil
		default:
			return p.errorf("unexpected %s in class body (expected 'let', 'var', 'func', or 'class func')", p.current().Type)
		}
	}); err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &ClassDecl{
		Name:         name.Literal,
		Superclass:   superclass,
		Traits:       traits,
		Protocols:    protocols,
		InstanceVars: ivars,
		Methods:      methods,
		DeclPos:      tok.Pos,
	}, nil
}

func (p *Parser) parseInstanceVar() ([]InstanceVar, error) {
	mutable := p.current().Type == lexer.TokenVar
	p.advance() // consume let/var

	// Parse comma-separated names: "let x, y, z: Type"
	var names []string
	first, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	names = append(names, first.Literal)

	for p.match(lexer.TokenComma) {
		n, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		names = append(names, n.Literal)
	}

	typeAnno := ""
	if p.match(lexer.TokenColon) {
		t, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		typeAnno = t.Literal
	}

	var ivars []InstanceVar
	for _, name := range names {
		ivars = append(ivars, InstanceVar{
			Mutable:  mutable,
			Name:     name,
			TypeAnno: typeAnno,
		})
	}
	return ivars, nil
}

func (p *Parser) parseTraitDecl() (*TraitDecl, error) {
	tok := p.advance() // consume 'trait'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}

	var required []MethodDecl
	var provided []MethodDecl

	if err := p.parseDeclBody(func() error {
		if p.match(lexer.TokenRequire) {
			m, err := p.parseMethodDecl(false, false)
			if err != nil {
				return err
			}
			required = append(required, *m)
			return nil
		}
		if p.check(lexer.TokenFunc) {
			m, err := p.parseMethodDecl(false, true)
			if err != nil {
				return err
			}
			provided = append(provided, *m)
			return nil
		}
		return p.errorf("unexpected %s in trait body (expected 'require func' or 'func')", p.current().Type)
	}); err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &TraitDecl{
		Name:            name.Literal,
		RequiredMethods: required,
		ProvidedMethods: provided,
		DeclPos:         tok.Pos,
	}, nil
}

func (p *Parser) parseProtocolDecl() (*ProtocolDecl, error) {
	tok := p.advance() // consume 'protocol'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	var protocols []string
	if p.match(lexer.TokenColon) {
		protoName, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		protocols = append(protocols, protoName.Literal)
		protocols, err = p.parseMorePlusIdents(protocols)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}

	var methods []MethodDecl
	if err := p.parseDeclBody(func() error {
		if !p.check(lexer.TokenFunc) {
			return p.errorf("unexpected %s in protocol body (expected 'func')", p.current().Type)
		}
		m, err := p.parseMethodDecl(false, false)
		if err != nil {
			return err
		}
		if m.Body != nil {
			return p.errorf("protocol methods cannot have bodies")
		}
		methods = append(methods, *m)
		return nil
	}); err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &ProtocolDecl{
		Name:      name.Literal,
		Protocols: protocols,
		Methods:   methods,
		DeclPos:   tok.Pos,
	}, nil
}

func (p *Parser) parseModuleDecl() (*ModuleDecl, error) {
	tok := p.advance() // consume 'module'
	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}

	var decls []Decl
	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		d, err := p.parseTopLevel()
		if err != nil {
			if p.addError(err) != nil {
				return nil, errTooManyErrors
			}
			p.syncToStmt()
			continue
		}
		decls = append(decls, d)
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &ModuleDecl{
		Name:    name.Literal,
		Decls:   decls,
		DeclPos: tok.Pos,
	}, nil
}

func (p *Parser) parseImportDecl() (Decl, error) {
	tok := p.advance() // consume 'import'

	// Check for grouped form: import { Foo.Bar, Baz } from "file.nt"
	if p.check(lexer.TokenLBrace) {
		return p.parseImportFromGroup(tok)
	}

	// Parse the dotted path
	first, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	path, err := p.parseDottedPath(first)
	if err != nil {
		return nil, err
	}

	// Check for "from" keyword — composite import
	if p.check(lexer.TokenIdent) && p.current().Literal == "from" {
		p.advance() // consume 'from'
		filePath, err := p.expect(lexer.TokenString)
		if err != nil {
			return nil, err
		}
		return &ImportFromDecl{
			Names:   []string{path},
			Path:    filePath.Literal,
			DeclPos: tok.Pos,
		}, nil
	}

	return &ImportDecl{
		Path:    path,
		DeclPos: tok.Pos,
	}, nil
}

func (p *Parser) parseImportFromGroup(tok lexer.Token) (*ImportFromDecl, error) {
	p.advance() // consume '{'

	var names []string
	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		first, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		path, err := p.parseDottedPath(first)
		if err != nil {
			return nil, err
		}
		names = append(names, path)
		if !p.match(lexer.TokenComma) {
			break
		}
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	// Expect "from"
	if !p.check(lexer.TokenIdent) || p.current().Literal != "from" {
		return nil, p.errorf("expected 'from' after import group")
	}
	p.advance()

	filePath, err := p.expect(lexer.TokenString)
	if err != nil {
		return nil, err
	}

	return &ImportFromDecl{
		Names:   names,
		Path:    filePath.Literal,
		DeclPos: tok.Pos,
	}, nil
}

func (p *Parser) parseRequireDecl() (*RequireDecl, error) {
	tok := p.advance() // consume 'require'
	pathTok, err := p.expect(lexer.TokenString)
	if err != nil {
		return nil, err
	}
	return &RequireDecl{Path: pathTok.Literal, DeclPos: tok.Pos}, nil
}

func (p *Parser) parseExportDecl() (*ExportDecl, error) {
	tok := p.advance() // consume 'export'
	inner, err := p.parseTopLevel()
	if err != nil {
		return nil, err
	}
	return &ExportDecl{
		Inner:   inner,
		DeclPos: tok.Pos,
	}, nil
}

// ---------------------------------------------------------------------------
// Statements
// ---------------------------------------------------------------------------

func (p *Parser) parseBlock() ([]Stmt, error) {
	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}
	var stmts []Stmt
	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		s, err := p.parseStmt()
		if err != nil {
			if p.addError(err) != nil {
				return stmts, errTooManyErrors
			}
			p.syncToStmt()
			continue
		}
		stmts = append(stmts, s)
	}
	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return stmts, err
	}
	return stmts, nil
}

func (p *Parser) parseStmt() (Stmt, error) {
	switch p.current().Type {
	case lexer.TokenLet:
		return p.parseLetDecl()
	case lexer.TokenVar:
		return p.parseVarDecl()
	case lexer.TokenReturn:
		return p.parseReturnStmt()
	case lexer.TokenIf:
		return p.parseIfStmt()
	case lexer.TokenWhile:
		return p.parseWhileStmt()
	case lexer.TokenFor:
		return p.parseForStmt()
	case lexer.TokenThrow:
		return p.parseThrowStmt()
	case lexer.TokenTry:
		return p.parseTryStmt()
	default:
		return p.parseExprOrAssignStmt()
	}
}

func (p *Parser) parseReturnStmt() (*ReturnStmt, error) {
	tok := p.advance() // consume 'return'

	// Bare return if next token cannot start an expression.
	if p.isStatementTerminator() {
		return &ReturnStmt{StmtPos: tok.Pos}, nil
	}

	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return &ReturnStmt{Value: value, StmtPos: tok.Pos}, nil
}

func (p *Parser) parseIfStmt() (*IfStmt, error) {
	tok := p.advance() // consume 'if'

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	then, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	var elseBody []Stmt
	if p.match(lexer.TokenElse) {
		if p.check(lexer.TokenIf) {
			elseIf, err := p.parseIfStmt()
			if err != nil {
				return nil, err
			}
			elseBody = []Stmt{elseIf}
		} else {
			elseBody, err = p.parseBlock()
			if err != nil {
				return nil, err
			}
		}
	}

	return &IfStmt{
		Condition: cond,
		Then:      then,
		Else:      elseBody,
		StmtPos:   tok.Pos,
	}, nil
}

func (p *Parser) parseWhileStmt() (*WhileStmt, error) {
	tok := p.advance() // consume 'while'

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &WhileStmt{
		Condition: cond,
		Body:      body,
		StmtPos:   tok.Pos,
	}, nil
}

func (p *Parser) parseForStmt() (*ForStmt, error) {
	tok := p.advance() // consume 'for'

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}
	varName, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenIn); err != nil {
		return nil, err
	}
	collection, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}

	return &ForStmt{
		VarName:    varName.Literal,
		Collection: collection,
		Body:       body,
		StmtPos:    tok.Pos,
	}, nil
}

func (p *Parser) parseThrowStmt() (*ThrowStmt, error) {
	tok := p.advance() // consume 'throw'
	value, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return &ThrowStmt{Value: value, StmtPos: tok.Pos}, nil
}

func (p *Parser) parseTryStmt() (*TryStmt, error) {
	tok := p.advance() // consume 'try'
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenCatch); err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}
	catchName, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}
	catchBody, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	var finalBody []Stmt
	if p.match(lexer.TokenFinally) {
		finalBody, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	}
	return &TryStmt{
		Body: body, CatchName: catchName.Literal,
		CatchBody: catchBody, FinalBody: finalBody, StmtPos: tok.Pos,
	}, nil
}

func (p *Parser) parseExprOrAssignStmt() (Stmt, error) {
	pos := p.current().Pos
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}

	if p.match(lexer.TokenAssign) {
		value, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &AssignStmt{
			Target:  expr,
			Value:   value,
			StmtPos: pos,
		}, nil
	}

	return &ExprStmt{Expr: expr, StmtPos: pos}, nil
}

// ---------------------------------------------------------------------------
// Expressions — precedence climbing
// ---------------------------------------------------------------------------

func (p *Parser) parseExpr() (Expr, error) {
	return p.parsePipe()
}

func (p *Parser) parsePipe() (Expr, error) {
	left, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenPipeArrow) {
		p.advance()
		right, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		left = &PipeExpr{Left: left, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenOr) {
		op := p.advance()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseAnd() (Expr, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenAnd) {
		op := p.advance()
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseEquality() (Expr, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenEq) || p.check(lexer.TokenNotEq) {
		op := p.advance()
		right, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseComparison() (Expr, error) {
	left, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenLess) || p.check(lexer.TokenGreater) ||
		p.check(lexer.TokenLessEq) || p.check(lexer.TokenGreaterEq) {
		op := p.advance()
		right, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseConcat() (Expr, error) {
	left, err := p.parseAddition()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenConcat) {
		op := p.advance()
		right, err := p.parseAddition()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseAddition() (Expr, error) {
	left, err := p.parseMultiplication()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenPlus) || p.check(lexer.TokenMinus) {
		op := p.advance()
		right, err := p.parseMultiplication()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseMultiplication() (Expr, error) {
	left, err := p.parseRange()
	if err != nil {
		return nil, err
	}
	for p.check(lexer.TokenStar) || p.check(lexer.TokenSlash) || p.check(lexer.TokenPercent) {
		op := p.advance()
		right, err := p.parseRange()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Op: op.Literal, Right: right, ExprPos: left.Pos()}
	}
	return left, nil
}

func (p *Parser) parseRange() (Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	if p.check(lexer.TokenDotDot) {
		p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &RangeLit{Start: left, End: right, ExprPos: left.Pos()}, nil
	}
	return left, nil
}

func (p *Parser) parseUnary() (Expr, error) {
	if p.check(lexer.TokenSpawn) {
		tok := p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &SpawnExpr{Value: operand, ExprPos: tok.Pos}, nil
	}
	if p.check(lexer.TokenAwait) {
		tok := p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &AwaitExpr{Value: operand, ExprPos: tok.Pos}, nil
	}
	if p.check(lexer.TokenBang) || p.check(lexer.TokenMinus) {
		op := p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: op.Literal, Operand: operand, ExprPos: op.Pos}, nil
	}
	return p.parsePostfix()
}

func (p *Parser) parsePostfix() (Expr, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	for {
		if p.check(lexer.TokenDot) || p.check(lexer.TokenQuestionDot) {
			nilSafe := p.current().Type == lexer.TokenQuestionDot
			p.advance()
			name, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}

			// Check for keyword message: receiver.method(label1: arg1, label2: arg2)
			if p.check(lexer.TokenLParen) {
				p.advance()
				if p.check(lexer.TokenRParen) {
					p.advance()
					expr = &MessageSend{
						Receiver:  expr,
						Selector:  name.Literal,
						NilSafe:   nilSafe,
						HasParens: true,
						ExprPos:   expr.Pos(),
					}
					continue
				}

				args, labels, err := p.parseCallArgs()
				if err != nil {
					return nil, err
				}
				if _, err := p.expect(lexer.TokenRParen); err != nil {
					return nil, err
				}

				selector := name.Literal
				if len(labels) > 0 {
					selector = buildKeywordSelector(name.Literal, labels)
				}

				expr = &MessageSend{
					Receiver:  expr,
					Selector:  selector,
					Args:      args,
					Labels:    labels,
					NilSafe:   nilSafe,
					HasParens: true,
					ExprPos:   expr.Pos(),
				}
			} else {
				// Unary message
				expr = &MessageSend{
					Receiver: expr,
					Selector: name.Literal,
					NilSafe:  nilSafe,
					ExprPos:  expr.Pos(),
				}
			}
		} else if p.check(lexer.TokenLBracket) {
			p.advance()
			index, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(lexer.TokenRBracket); err != nil {
				return nil, err
			}
			expr = &MessageSend{
				Receiver: expr,
				Selector: "at",
				Args:     []Expr{index},
				ExprPos:  expr.Pos(),
			}
		} else {
			break
		}
	}

	if p.check(lexer.TokenSemicolon) {
		return p.parseCascade(expr)
	}

	return expr, nil
}

func (p *Parser) parseCascade(expr Expr) (Expr, error) {
	first, ok := expr.(*MessageSend)
	if !ok || first.Receiver == nil {
		return nil, p.errorf("cascade requires a message send with a receiver")
	}

	receiver := first.Receiver
	messages := []MessageSend{cascadeFragment(first)}

	for p.match(lexer.TokenSemicolon) {
		message, err := p.parseCascadeMessage(receiver.Pos())
		if err != nil {
			return nil, err
		}
		messages = append(messages, *message)
	}

	return &CascadeExpr{
		Receiver: receiver,
		Messages: messages,
		ExprPos:  expr.Pos(),
	}, nil
}

func cascadeFragment(send *MessageSend) MessageSend {
	return MessageSend{
		Selector:  send.Selector,
		Args:      append([]Expr(nil), send.Args...),
		Labels:    append([]string(nil), send.Labels...),
		NilSafe:   send.NilSafe,
		HasParens: send.HasParens,
		ExprPos:   send.ExprPos,
	}
}

func (p *Parser) parseCascadeMessage(pos lexer.Position) (*MessageSend, error) {
	if p.check(lexer.TokenIdent) {
		name := p.advance()
		if p.check(lexer.TokenLParen) {
			p.advance()
			if p.check(lexer.TokenRParen) {
				p.advance()
				return &MessageSend{
					Selector:  name.Literal,
					HasParens: true,
					ExprPos:   pos,
				}, nil
			}

			args, labels, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(lexer.TokenRParen); err != nil {
				return nil, err
			}

			selector := name.Literal
			if len(labels) > 0 {
				selector = buildKeywordSelector(name.Literal, labels)
			}

			return &MessageSend{
				Selector:  selector,
				Args:      args,
				Labels:    labels,
				HasParens: true,
				ExprPos:   pos,
			}, nil
		}

		return &MessageSend{
			Selector: name.Literal,
			ExprPos:  pos,
		}, nil
	}

	if p.match(lexer.TokenLBracket) {
		index, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.TokenRBracket); err != nil {
			return nil, err
		}
		return &MessageSend{
			Selector: "at",
			Args:     []Expr{index},
			ExprPos:  pos,
		}, nil
	}

	return nil, p.errorf("expected cascade message after ';'")
}

func (p *Parser) parseCallArgs() ([]Expr, []string, error) {
	var args []Expr
	var labels []string
	hasLabels := false

	for {
		// Check for "label: expr" pattern.
		// We need lookahead: if current is IDENT and next is COLON, it's a keyword arg.
		if p.check(lexer.TokenIdent) && p.peek().Type == lexer.TokenColon {
			if !hasLabels {
				// Retroactively fill empty labels for earlier positional args.
				hasLabels = true
				for range args {
					labels = append(labels, "")
				}
			}
			label := p.advance()
			p.advance() // consume ':'
			arg, err := p.parseExpr()
			if err != nil {
				return nil, nil, err
			}
			labels = append(labels, label.Literal)
			args = append(args, arg)
		} else {
			arg, err := p.parseExpr()
			if err != nil {
				return nil, nil, err
			}
			if hasLabels {
				labels = append(labels, "")
			}
			args = append(args, arg)
		}

		if !p.match(lexer.TokenComma) {
			break
		}
	}

	if !hasLabels {
		return args, nil, nil
	}
	return args, labels, nil
}

// ---------------------------------------------------------------------------
// Primary expressions
// ---------------------------------------------------------------------------

func (p *Parser) parsePrimary() (Expr, error) {
	tok := p.current()

	switch tok.Type {
	case lexer.TokenInt:
		p.advance()
		val, err := strconv.ParseInt(tok.Literal, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid integer: %s", tok.Pos, tok.Literal)
		}
		return &IntLit{Value: val, ExprPos: tok.Pos}, nil

	case lexer.TokenFloat:
		p.advance()
		val, err := strconv.ParseFloat(tok.Literal, 64)
		if err != nil {
			return nil, fmt.Errorf("%s: invalid float: %s", tok.Pos, tok.Literal)
		}
		return &FloatLit{Value: val, ExprPos: tok.Pos}, nil

	case lexer.TokenString:
		p.advance()
		return &StringLit{Value: tok.Literal, ExprPos: tok.Pos}, nil

	case lexer.TokenStringStart:
		return p.parseInterpolatedString()

	case lexer.TokenSymbol:
		p.advance()
		return &SymbolLit{Name: tok.Literal, ExprPos: tok.Pos}, nil

	case lexer.TokenTrue:
		p.advance()
		return &BoolLit{Value: true, ExprPos: tok.Pos}, nil

	case lexer.TokenFalse:
		p.advance()
		return &BoolLit{Value: false, ExprPos: tok.Pos}, nil

	case lexer.TokenNil:
		p.advance()
		return &NilLit{ExprPos: tok.Pos}, nil

	case lexer.TokenSelf:
		p.advance()
		return &SelfExpr{ExprPos: tok.Pos}, nil

	case lexer.TokenIdent:
		p.advance()
		ident := &Ident{Name: tok.Literal, ExprPos: tok.Pos}

		// Check for function call: ident(args)
		if p.check(lexer.TokenLParen) {
			p.advance()
			if p.check(lexer.TokenRParen) {
				p.advance()
				return &MessageSend{
					Receiver:  nil,
					Selector:  tok.Literal,
					HasParens: true,
					ExprPos:   tok.Pos,
				}, nil
			}
			args, labels, err := p.parseCallArgs()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(lexer.TokenRParen); err != nil {
				return nil, err
			}
			selector := tok.Literal
			if len(labels) > 0 {
				selector = buildKeywordSelector(tok.Literal, labels)
			}
			return &MessageSend{
				Receiver:  nil,
				Selector:  selector,
				Args:      args,
				Labels:    labels,
				HasParens: true,
				ExprPos:   tok.Pos,
			}, nil
		}

		return ident, nil

	case lexer.TokenLParen:
		// Try arrow function first: (params) => body
		if arrow, err := p.tryParseArrowFunc(); arrow != nil {
			return arrow, err
		}
		// Fall back to parenthesized expression.
		p.advance()
		inner, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.TokenRParen); err != nil {
			return nil, err
		}
		return &ParenExpr{Inner: inner, ExprPos: tok.Pos}, nil

	case lexer.TokenLBrace:
		return p.parseBlockLit()

	case lexer.TokenLBracket:
		return p.parseArrayLit()

	case lexer.TokenHashBrace:
		return p.parseDictLit()

	case lexer.TokenMatch:
		return p.parseMatchExpr()

	default:
		return nil, p.errorf("unexpected token %s (expected an expression)", tok.Type)
	}
}

func (p *Parser) parseInterpolatedString() (Expr, error) {
	tok := p.advance() // consume StringStart
	var parts []Expr
	parts = append(parts, &StringLit{Value: tok.Literal, ExprPos: tok.Pos})

	for {
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		parts = append(parts, expr)

		if p.check(lexer.TokenStringEnd) {
			endTok := p.advance()
			parts = append(parts, &StringLit{Value: endTok.Literal, ExprPos: endTok.Pos})
			break
		}
		if p.check(lexer.TokenStringPart) {
			partTok := p.advance()
			parts = append(parts, &StringLit{Value: partTok.Literal, ExprPos: partTok.Pos})
			continue
		}
		return nil, p.errorf("expected string continuation or end, got %s", p.current().Type)
	}

	return &InterpolatedString{Parts: parts, ExprPos: tok.Pos}, nil
}

func (p *Parser) parseBlockLit() (Expr, error) {
	tok := p.advance() // consume '{'

	// Zero-arg block only. Parameterized blocks use arrow syntax: (x) => { ... }
	var body []Stmt
	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		s, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		body = append(body, s)
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &BlockLit{Params: nil, Body: body, ExprPos: tok.Pos}, nil
}

func (p *Parser) tryParseArrowFunc() (Expr, error) {
	saved := p.pos
	pos := p.current().Pos
	p.advance() // consume '('

	// Collect parameter names.
	var params []string
	if !p.check(lexer.TokenRParen) {
		for {
			if !p.check(lexer.TokenIdent) {
				p.pos = saved
				return nil, nil // not an arrow func
			}
			params = append(params, p.advance().Literal)
			if !p.match(lexer.TokenComma) {
				break
			}
		}
	}

	if !p.match(lexer.TokenRParen) {
		p.pos = saved
		return nil, nil
	}

	if !p.match(lexer.TokenFatArrow) {
		p.pos = saved
		return nil, nil
	}

	// Parse body: either a block { ... } or a single expression.
	var body []Stmt
	if p.check(lexer.TokenLBrace) {
		var err error
		body, err = p.parseBlock()
		if err != nil {
			return nil, err
		}
	} else {
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		body = []Stmt{&ExprStmt{Expr: expr, StmtPos: expr.Pos()}}
	}

	return &BlockLit{Params: params, Body: body, ExprPos: pos}, nil
}

func (p *Parser) parseArrayLit() (Expr, error) {
	tok := p.advance() // consume '['

	var elements []Expr
	if !p.check(lexer.TokenRBracket) {
		for {
			elem, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			elements = append(elements, elem)
			if !p.match(lexer.TokenComma) {
				break
			}
		}
	}

	if _, err := p.expect(lexer.TokenRBracket); err != nil {
		return nil, err
	}

	return &ArrayLit{Elements: elements, ExprPos: tok.Pos}, nil
}

func (p *Parser) parseDictLit() (Expr, error) {
	tok := p.advance() // consume '#{'

	var entries []DictEntry
	if !p.check(lexer.TokenRBrace) {
		for {
			key, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(lexer.TokenColon); err != nil {
				return nil, err
			}
			value, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			entries = append(entries, DictEntry{Key: key, Value: value})
			if !p.match(lexer.TokenComma) {
				break
			}
		}
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &DictLit{Entries: entries, ExprPos: tok.Pos}, nil
}

func (p *Parser) parseMatchExpr() (Expr, error) {
	tok := p.advance() // consume 'match'

	if _, err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}
	subject, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	if _, err := p.expect(lexer.TokenLBrace); err != nil {
		return nil, err
	}

	var cases []MatchCase
	var elseBody []Stmt

	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		if p.check(lexer.TokenElse) {
			p.advance()
			if _, err := p.expect(lexer.TokenFatArrow); err != nil {
				return nil, err
			}
			body, err := p.parseMatchBody()
			if err != nil {
				return nil, err
			}
			elseBody = body
			break
		}

		if _, err := p.expect(lexer.TokenCase); err != nil {
			return nil, err
		}

		mc, err := p.parseMatchCase()
		if err != nil {
			return nil, err
		}
		cases = append(cases, mc)
	}

	if _, err := p.expect(lexer.TokenRBrace); err != nil {
		return nil, err
	}

	return &MatchExpr{
		Subject:  subject,
		Cases:    cases,
		ElseBody: elseBody,
		ExprPos:  tok.Pos,
	}, nil
}

func (p *Parser) parseMatchCase() (MatchCase, error) {
	var mc MatchCase

	// "case let s: String => ..."
	if p.check(lexer.TokenLet) {
		p.advance()
		name, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return mc, err
		}
		mc.Binding = name.Literal
		if p.match(lexer.TokenColon) {
			typeTok, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return mc, err
			}
			mc.BindingType = typeTok.Literal
		}
	} else {
		pattern, err := p.parseExpr()
		if err != nil {
			return mc, err
		}
		mc.Pattern = pattern
	}

	if _, err := p.expect(lexer.TokenFatArrow); err != nil {
		return mc, err
	}

	body, err := p.parseMatchBody()
	if err != nil {
		return mc, err
	}
	mc.Body = body
	return mc, nil
}

func (p *Parser) parseMatchBody() ([]Stmt, error) {
	// Match body can be a single expression or a block.
	if p.check(lexer.TokenLBrace) {
		return p.parseBlock()
	}

	// Single expression — wrap as ExprStmt.
	expr, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	return []Stmt{&ExprStmt{Expr: expr, StmtPos: expr.Pos()}}, nil
}
