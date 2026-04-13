package lsp

import (
	"fmt"
	"strings"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

// Symbol represents a named definition in a source file.
type Symbol struct {
	Name      string
	Kind      string         // "class", "actor", "trait", "protocol", "module", "func", "let", "var", "method", "classMethod"
	Signature string         // e.g. "func greet(name)" or "class Point : Iterable"
	Owner     string         // for methods: owning class/actor/trait name
	Pos       lexer.Position // definition position (1-based)
}

// FileSymbols holds all symbols extracted from a single parsed file.
type FileSymbols struct {
	Symbols []Symbol
	ByName  map[string][]Symbol
}

// BuildSymbols walks a parsed Program and returns all symbol definitions.
func BuildSymbols(prog *parser.Program) *FileSymbols {
	fs := &FileSymbols{
		ByName: make(map[string][]Symbol),
	}
	for _, d := range prog.Decls {
		fs.walkDecl(d, "")
	}
	return fs
}

func (fs *FileSymbols) add(s Symbol) {
	fs.Symbols = append(fs.Symbols, s)
	fs.ByName[s.Name] = append(fs.ByName[s.Name], s)
}

func (fs *FileSymbols) walkDecl(d parser.Decl, owner string) {
	switch decl := d.(type) {
	case *parser.LetDecl:
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "let",
			Signature: "let " + decl.Name,
			Owner:     owner,
			Pos:       decl.Pos(),
		})

	case *parser.VarDecl:
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "var",
			Signature: "var " + decl.Name,
			Owner:     owner,
			Pos:       decl.Pos(),
		})

	case *parser.MethodDecl:
		sig := buildMethodSignature(decl)
		kind := "func"
		if decl.IsClassFunc {
			kind = "classMethod"
		}
		fs.add(Symbol{
			Name:      decl.Selector,
			Kind:      kind,
			Signature: sig,
			Owner:     owner,
			Pos:       decl.Pos(),
		})

	case *parser.ClassDecl:
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "class",
			Signature: buildClassSignature(decl),
			Pos:       decl.Pos(),
		})
		for i := range decl.Methods {
			m := &decl.Methods[i]
			kind := "method"
			if m.IsClassFunc {
				kind = "classMethod"
			}
			fs.add(Symbol{
				Name:      m.Selector,
				Kind:      kind,
				Signature: buildMethodSignature(m),
				Owner:     decl.Name,
				Pos:       m.Pos(),
			})
		}

	case *parser.ActorDecl:
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "actor",
			Signature: "actor " + decl.Name,
			Pos:       decl.Pos(),
		})
		for i := range decl.Methods {
			m := &decl.Methods[i]
			fs.add(Symbol{
				Name:      m.Selector,
				Kind:      "method",
				Signature: buildMethodSignature(m),
				Owner:     decl.Name,
				Pos:       m.Pos(),
			})
		}

	case *parser.TraitDecl:
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "trait",
			Signature: "trait " + decl.Name,
			Pos:       decl.Pos(),
		})
		for i := range decl.ProvidedMethods {
			m := &decl.ProvidedMethods[i]
			fs.add(Symbol{
				Name:      m.Selector,
				Kind:      "method",
				Signature: buildMethodSignature(m),
				Owner:     decl.Name,
				Pos:       m.Pos(),
			})
		}

	case *parser.ProtocolDecl:
		signature := "protocol " + decl.Name
		if len(decl.Protocols) > 0 {
			signature += " : " + strings.Join(decl.Protocols, ", ")
		}
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "protocol",
			Signature: signature,
			Pos:       decl.Pos(),
		})
		for i := range decl.Methods {
			m := &decl.Methods[i]
			fs.add(Symbol{
				Name:      m.Selector,
				Kind:      "method",
				Signature: buildMethodSignature(m),
				Owner:     decl.Name,
				Pos:       m.Pos(),
			})
		}

	case *parser.ModuleDecl:
		fs.add(Symbol{
			Name:      decl.Name,
			Kind:      "module",
			Signature: "module " + decl.Name,
			Pos:       decl.Pos(),
		})
		for _, inner := range decl.Decls {
			fs.walkDecl(inner, decl.Name)
		}

	case *parser.ExportDecl:
		fs.walkDecl(decl.Inner, owner)

	case *parser.StmtDecl:
		switch stmt := decl.Stmt.(type) {
		case *parser.LetDecl:
			fs.add(Symbol{
				Name:      stmt.Name,
				Kind:      "let",
				Signature: "let " + stmt.Name,
				Owner:     owner,
				Pos:       stmt.Pos(),
			})
		case *parser.VarDecl:
			fs.add(Symbol{
				Name:      stmt.Name,
				Kind:      "var",
				Signature: "var " + stmt.Name,
				Owner:     owner,
				Pos:       stmt.Pos(),
			})
		}
	}
}

func buildMethodSignature(m *parser.MethodDecl) string {
	params := make([]string, len(m.Params))
	for i, p := range m.Params {
		params[i] = p.Name
	}
	prefix := "func"
	if m.IsClassFunc {
		prefix = "class func"
	}
	return fmt.Sprintf("%s %s(%s)", prefix, m.Selector, strings.Join(params, ", "))
}

func buildClassSignature(c *parser.ClassDecl) string {
	sig := "class " + c.Name
	if c.Superclass != "" {
		sig += " : " + c.Superclass
	}
	if len(c.Traits) > 0 {
		if c.Superclass == "" {
			sig += " : " + strings.Join(c.Traits, ", ")
		} else {
			sig += ", " + strings.Join(c.Traits, ", ")
		}
	}
	if len(c.Protocols) > 0 {
		sig += " implements " + strings.Join(c.Protocols, ", ")
	}
	return sig
}

// FindTokenAt returns the token at the given 1-based line and column, or nil
// if no token covers that position. A token covers a position when
// token.Pos.Column <= col < token.Pos.Column + len(token.Literal).
func FindTokenAt(tokens []lexer.Token, line, col int) *lexer.Token {
	for i := range tokens {
		t := &tokens[i]
		if t.Pos.Line != line {
			continue
		}
		end := t.Pos.Column + len(t.Literal)
		if col >= t.Pos.Column && col < end {
			return t
		}
	}
	return nil
}

// FindSymbolAt finds the token at the given cursor position, looks it up in
// the symbol table, and returns the nearest definition at or above the cursor.
// Returns nil when no matching symbol is found.
func FindSymbolAt(tokens []lexer.Token, fs *FileSymbols, line, col int) *Symbol {
	tok := FindTokenAt(tokens, line, col)
	if tok == nil {
		return nil
	}
	candidates, ok := fs.ByName[tok.Literal]
	if !ok || len(candidates) == 0 {
		return nil
	}

	// Prefer the nearest definition at or above the cursor line.
	var best *Symbol
	for i := range candidates {
		c := &candidates[i]
		if c.Pos.Line > line {
			continue
		}
		if best == nil || c.Pos.Line > best.Pos.Line {
			best = c
		}
	}
	if best != nil {
		return best
	}

	// Fall back to the first definition below the cursor.
	return &candidates[0]
}

type memberAccess struct {
	Receiver string
	Member   string
	Prefix   string
}

func FindMemberAccessAt(tokens []lexer.Token, line, col int) *memberAccess {
	lastDot := -1
	for i := range tokens {
		tok := tokens[i]
		if tok.Pos.Line != line {
			continue
		}
		if tok.Type != lexer.TokenDot && tok.Type != lexer.TokenQuestionDot {
			continue
		}
		if tok.Pos.Column > col {
			break
		}
		lastDot = i
	}
	if lastDot < 1 {
		return nil
	}

	receiverTok := tokens[lastDot-1]
	if receiverTok.Pos.Line != line {
		return nil
	}
	if receiverTok.Type != lexer.TokenIdent && receiverTok.Type != lexer.TokenSelf {
		return nil
	}

	member := ""
	prefix := ""
	dotEnd := tokens[lastDot].Pos.Column + len(tokens[lastDot].Literal)
	if col < dotEnd {
		return nil
	}

	if lastDot+1 < len(tokens) {
		nextTok := tokens[lastDot+1]
		if nextTok.Pos.Line == line && nextTok.Type == lexer.TokenIdent {
			nextEnd := nextTok.Pos.Column + len(nextTok.Literal)
			if col >= nextTok.Pos.Column && col <= nextEnd {
				member = nextTok.Literal
				prefix = nextTok.Literal[:col-nextTok.Pos.Column]
			} else if col >= dotEnd && col < nextTok.Pos.Column {
				member = nextTok.Literal
			} else if col == nextEnd {
				member = nextTok.Literal
				prefix = nextTok.Literal
			}
		}
	}

	if member == "" && col < dotEnd {
		return nil
	}

	return &memberAccess{
		Receiver: receiverTok.Literal,
		Member:   member,
		Prefix:   prefix,
	}
}

func FindMemberSymbolAt(tokens []lexer.Token, fs *FileSymbols, line, col int) *Symbol {
	if fs == nil {
		return nil
	}
	access := FindMemberAccessAt(tokens, line, col)
	if access == nil || access.Member == "" {
		return nil
	}

	receiverCandidates := fs.ByName[access.Receiver]
	if len(receiverCandidates) == 0 {
		return nil
	}

	for i := range receiverCandidates {
		receiver := &receiverCandidates[i]
		switch receiver.Kind {
		case "module":
			if sym := findOwnedSymbol(fs, access.Member, access.Receiver, "func", "let", "var", "class", "actor", "trait", "protocol"); sym != nil {
				return sym
			}
		case "class":
			if sym := findOwnedSymbol(fs, access.Member, access.Receiver, "classMethod"); sym != nil {
				return sym
			}
		}
	}

	return nil
}

func findOwnedSymbol(fs *FileSymbols, name, owner string, kinds ...string) *Symbol {
	candidates := fs.ByName[name]
	if len(candidates) == 0 {
		return nil
	}

	allowed := make(map[string]struct{}, len(kinds))
	for _, kind := range kinds {
		allowed[kind] = struct{}{}
	}

	for i := range candidates {
		candidate := &candidates[i]
		if candidate.Owner != owner {
			continue
		}
		if len(allowed) > 0 {
			if _, ok := allowed[candidate.Kind]; !ok {
				continue
			}
		}
		return candidate
	}

	return nil
}

// FindIdentifierOccurrences returns the position of every identifier token
// whose literal matches the given name. Positions are 1-based.
func FindIdentifierOccurrences(tokens []lexer.Token, name string) []lexer.Position {
	var positions []lexer.Position
	for _, tok := range tokens {
		if tok.Type == lexer.TokenIdent && tok.Literal == name {
			positions = append(positions, tok.Pos)
		}
	}
	return positions
}
