package parser

import "github.com/damonswayn/newtalk/internal/lexer"

// Node is the interface implemented by all AST nodes.
type Node interface {
	nodeType() string
	Pos() lexer.Position
}

// Expr is the interface for expression nodes.
type Expr interface {
	Node
	exprNode()
}

// Stmt is the interface for statement nodes.
// LetDecl and VarDecl also implement Stmt since they can appear inside function bodies.
type Stmt interface {
	Node
	stmtNode()
}

// Decl is the interface for declaration nodes.
type Decl interface {
	Node
	declNode()
}

// ---------------------------------------------------------------------------
// Program
// ---------------------------------------------------------------------------

// Program is the root AST node containing all top-level declarations.
type Program struct {
	Decls []Decl
}

func (p *Program) nodeType() string { return "Program" }

func (p *Program) Pos() lexer.Position {
	if len(p.Decls) > 0 {
		return p.Decls[0].Pos()
	}
	return lexer.Position{Line: 1, Column: 1}
}

// ---------------------------------------------------------------------------
// Declarations
// ---------------------------------------------------------------------------

// LetDecl represents "let x = expr" or "let x: Type = expr".
type LetDecl struct {
	Name     string
	TypeAnno string // optional type annotation
	Value    Expr
	DeclPos  lexer.Position
}

func (d *LetDecl) nodeType() string    { return "LetDecl" }
func (d *LetDecl) Pos() lexer.Position { return d.DeclPos }
func (d *LetDecl) declNode()           {}
func (d *LetDecl) stmtNode()           {} // can appear as statement

// VarDecl represents "var x = expr" or "var x: Type = expr".
type VarDecl struct {
	Name     string
	TypeAnno string
	Value    Expr
	DeclPos  lexer.Position
}

func (d *VarDecl) nodeType() string    { return "VarDecl" }
func (d *VarDecl) Pos() lexer.Position { return d.DeclPos }
func (d *VarDecl) declNode()           {}
func (d *VarDecl) stmtNode()           {}

// Param represents a function parameter with an optional external label.
type Param struct {
	Label    string // external label (empty if none)
	Name     string // internal name
	TypeAnno string // optional type annotation
	Default  Expr   // optional default value, nil if none
}

// MethodDecl represents a method or function declaration.
type MethodDecl struct {
	Selector    string // the method selector
	Params      []Param
	ReturnType  string // optional return type annotation
	Body        []Stmt
	IsClassFunc bool
	DeclPos     lexer.Position
}

func (d *MethodDecl) nodeType() string    { return "MethodDecl" }
func (d *MethodDecl) Pos() lexer.Position { return d.DeclPos }
func (d *MethodDecl) declNode()           {}

// InstanceVar represents a class instance variable declaration.
type InstanceVar struct {
	Mutable  bool // false = let, true = var
	Name     string
	TypeAnno string
}

// ClassDecl represents a class declaration.
type ClassDecl struct {
	Name         string
	Superclass   string // empty if none
	Traits       []string
	Protocols    []string
	InstanceVars []InstanceVar
	Methods      []MethodDecl
	DeclPos      lexer.Position
}

func (d *ClassDecl) nodeType() string    { return "ClassDecl" }
func (d *ClassDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ClassDecl) declNode()           {}

// TraitDecl represents a trait declaration.
type TraitDecl struct {
	Name            string
	RequiredMethods []MethodDecl
	ProvidedMethods []MethodDecl
	DeclPos         lexer.Position
}

func (d *TraitDecl) nodeType() string    { return "TraitDecl" }
func (d *TraitDecl) Pos() lexer.Position { return d.DeclPos }
func (d *TraitDecl) declNode()           {}

// ProtocolDecl represents a protocol/interface declaration.
type ProtocolDecl struct {
	Name      string
	Protocols []string
	Methods   []MethodDecl
	DeclPos   lexer.Position
}

func (d *ProtocolDecl) nodeType() string    { return "ProtocolDecl" }
func (d *ProtocolDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ProtocolDecl) declNode()           {}

// ModuleDecl represents "module Name { ... }".
type ModuleDecl struct {
	Name    string
	Decls   []Decl
	DeclPos lexer.Position
}

func (d *ModuleDecl) nodeType() string    { return "ModuleDecl" }
func (d *ModuleDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ModuleDecl) declNode()           {}

// ImportDecl represents "import Foo.Bar".
type ImportDecl struct {
	Path    string // e.g. "Geometry.Point"
	DeclPos lexer.Position
}

func (d *ImportDecl) nodeType() string    { return "ImportDecl" }
func (d *ImportDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ImportDecl) declNode()           {}

// ImportFromDecl represents `import Foo.Bar from "file.nt"` or
// `import { Foo.Bar, Baz } from "file.nt"`.
type ImportFromDecl struct {
	Names   []string // dotted paths: ["Geometry.Point", "Math.floor"]
	Path    string   // file path: "geometry.nt"
	DeclPos lexer.Position
}

func (d *ImportFromDecl) nodeType() string    { return "ImportFromDecl" }
func (d *ImportFromDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ImportFromDecl) declNode()           {}

// RequireDecl represents `require "path/to/file.nt"` for file-level imports.
type RequireDecl struct {
	Path    string
	DeclPos lexer.Position
}

func (d *RequireDecl) nodeType() string    { return "RequireDecl" }
func (d *RequireDecl) Pos() lexer.Position { return d.DeclPos }
func (d *RequireDecl) declNode()           {}

// ExportDecl wraps a declaration with the export modifier.
type ExportDecl struct {
	Inner   Decl
	DeclPos lexer.Position
}

func (d *ExportDecl) nodeType() string    { return "ExportDecl" }
func (d *ExportDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ExportDecl) declNode()           {}

// StmtDecl wraps a statement so it can appear at the top level as a declaration.
type StmtDecl struct {
	Stmt    Stmt
	DeclPos lexer.Position
}

func (d *StmtDecl) nodeType() string    { return "StmtDecl" }
func (d *StmtDecl) Pos() lexer.Position { return d.DeclPos }
func (d *StmtDecl) declNode()           {}

// ---------------------------------------------------------------------------
// Statements
// ---------------------------------------------------------------------------

// ExprStmt wraps an expression used as a statement.
type ExprStmt struct {
	Expr    Expr
	StmtPos lexer.Position
}

func (s *ExprStmt) nodeType() string    { return "ExprStmt" }
func (s *ExprStmt) Pos() lexer.Position { return s.StmtPos }
func (s *ExprStmt) stmtNode()           {}

// ReturnStmt represents "return expr".
type ReturnStmt struct {
	Value   Expr // nil if bare return
	StmtPos lexer.Position
}

func (s *ReturnStmt) nodeType() string    { return "ReturnStmt" }
func (s *ReturnStmt) Pos() lexer.Position { return s.StmtPos }
func (s *ReturnStmt) stmtNode()           {}

// AssignStmt represents "target = value".
type AssignStmt struct {
	Target  Expr
	Value   Expr
	StmtPos lexer.Position
}

func (s *AssignStmt) nodeType() string    { return "AssignStmt" }
func (s *AssignStmt) Pos() lexer.Position { return s.StmtPos }
func (s *AssignStmt) stmtNode()           {}

// IfStmt represents an if/else chain.
type IfStmt struct {
	Condition Expr
	Then      []Stmt
	Else      []Stmt // may contain a single IfStmt for else-if
	StmtPos   lexer.Position
}

func (s *IfStmt) nodeType() string    { return "IfStmt" }
func (s *IfStmt) Pos() lexer.Position { return s.StmtPos }
func (s *IfStmt) stmtNode()           {}

// WhileStmt represents "while (cond) { body }".
type WhileStmt struct {
	Condition Expr
	Body      []Stmt
	StmtPos   lexer.Position
}

func (s *WhileStmt) nodeType() string    { return "WhileStmt" }
func (s *WhileStmt) Pos() lexer.Position { return s.StmtPos }
func (s *WhileStmt) stmtNode()           {}

// ForStmt represents "for (item in collection) { body }".
type ForStmt struct {
	VarName    string
	Collection Expr
	Body       []Stmt
	StmtPos    lexer.Position
}

func (s *ForStmt) nodeType() string    { return "ForStmt" }
func (s *ForStmt) Pos() lexer.Position { return s.StmtPos }
func (s *ForStmt) stmtNode()           {}

// ThrowStmt represents "throw expr".
type ThrowStmt struct {
	Value   Expr
	StmtPos lexer.Position
}

func (s *ThrowStmt) nodeType() string    { return "ThrowStmt" }
func (s *ThrowStmt) Pos() lexer.Position { return s.StmtPos }
func (s *ThrowStmt) stmtNode()           {}

// TryStmt represents "try { body } catch (name) { catchBody } finally { finalBody }".
type TryStmt struct {
	Body      []Stmt
	CatchName string
	CatchBody []Stmt
	FinalBody []Stmt
	StmtPos   lexer.Position
}

func (s *TryStmt) nodeType() string    { return "TryStmt" }
func (s *TryStmt) Pos() lexer.Position { return s.StmtPos }
func (s *TryStmt) stmtNode()           {}

// ---------------------------------------------------------------------------
// Expressions
// ---------------------------------------------------------------------------

// IntLit represents an integer literal.
type IntLit struct {
	Value   int64
	ExprPos lexer.Position
}

func (e *IntLit) nodeType() string    { return "IntLit" }
func (e *IntLit) Pos() lexer.Position { return e.ExprPos }
func (e *IntLit) exprNode()           {}

// FloatLit represents a float literal.
type FloatLit struct {
	Value   float64
	ExprPos lexer.Position
}

func (e *FloatLit) nodeType() string    { return "FloatLit" }
func (e *FloatLit) Pos() lexer.Position { return e.ExprPos }
func (e *FloatLit) exprNode()           {}

// StringLit represents a string literal.
type StringLit struct {
	Value   string
	ExprPos lexer.Position
}

func (e *StringLit) nodeType() string    { return "StringLit" }
func (e *StringLit) Pos() lexer.Position { return e.ExprPos }
func (e *StringLit) exprNode()           {}

// SymbolLit represents a symbol literal like :foo.
type SymbolLit struct {
	Name    string
	ExprPos lexer.Position
}

func (e *SymbolLit) nodeType() string    { return "SymbolLit" }
func (e *SymbolLit) Pos() lexer.Position { return e.ExprPos }
func (e *SymbolLit) exprNode()           {}

// BoolLit represents true or false.
type BoolLit struct {
	Value   bool
	ExprPos lexer.Position
}

func (e *BoolLit) nodeType() string    { return "BoolLit" }
func (e *BoolLit) Pos() lexer.Position { return e.ExprPos }
func (e *BoolLit) exprNode()           {}

// NilLit represents the nil literal.
type NilLit struct {
	ExprPos lexer.Position
}

func (e *NilLit) nodeType() string    { return "NilLit" }
func (e *NilLit) Pos() lexer.Position { return e.ExprPos }
func (e *NilLit) exprNode()           {}

// Ident represents an identifier reference.
type Ident struct {
	Name    string
	ExprPos lexer.Position
}

func (e *Ident) nodeType() string    { return "Ident" }
func (e *Ident) Pos() lexer.Position { return e.ExprPos }
func (e *Ident) exprNode()           {}

// SelfExpr represents the self keyword.
type SelfExpr struct {
	ExprPos lexer.Position
}

func (e *SelfExpr) nodeType() string    { return "SelfExpr" }
func (e *SelfExpr) Pos() lexer.Position { return e.ExprPos }
func (e *SelfExpr) exprNode()           {}

// UnaryExpr represents a prefix unary operation like !x or -x.
type UnaryExpr struct {
	Op      string
	Operand Expr
	ExprPos lexer.Position
}

func (e *UnaryExpr) nodeType() string    { return "UnaryExpr" }
func (e *UnaryExpr) Pos() lexer.Position { return e.ExprPos }
func (e *UnaryExpr) exprNode()           {}

// BinaryExpr represents a binary operation like a + b.
type BinaryExpr struct {
	Left    Expr
	Op      string
	Right   Expr
	ExprPos lexer.Position
}

func (e *BinaryExpr) nodeType() string    { return "BinaryExpr" }
func (e *BinaryExpr) Pos() lexer.Position { return e.ExprPos }
func (e *BinaryExpr) exprNode()           {}

// MessageSend represents a message send: receiver.selector(args).
type MessageSend struct {
	Receiver  Expr
	Selector  string
	Args      []Expr
	Labels    []string // for keyword messages
	NilSafe   bool     // true for ?. access
	HasParens bool     // true when written with explicit parentheses, e.g. foo()
	ExprPos   lexer.Position
}

func (e *MessageSend) nodeType() string    { return "MessageSend" }
func (e *MessageSend) Pos() lexer.Position { return e.ExprPos }
func (e *MessageSend) exprNode()           {}

// CascadeExpr represents a cascade send: receiver.msg1(...); msg2(...); msg3.
// The receiver is evaluated once and reused for every message in order.
type CascadeExpr struct {
	Receiver Expr
	Messages []MessageSend
	ExprPos  lexer.Position
}

func (e *CascadeExpr) nodeType() string    { return "CascadeExpr" }
func (e *CascadeExpr) Pos() lexer.Position { return e.ExprPos }
func (e *CascadeExpr) exprNode()           {}

// BlockLit represents a block literal: (params) => expr, (params) => { body }, or { body }.
type BlockLit struct {
	Params  []string
	Body    []Stmt
	ExprPos lexer.Position
}

func (e *BlockLit) nodeType() string    { return "BlockLit" }
func (e *BlockLit) Pos() lexer.Position { return e.ExprPos }
func (e *BlockLit) exprNode()           {}

// ArrayLit represents [a, b, c].
type ArrayLit struct {
	Elements []Expr
	ExprPos  lexer.Position
}

func (e *ArrayLit) nodeType() string    { return "ArrayLit" }
func (e *ArrayLit) Pos() lexer.Position { return e.ExprPos }
func (e *ArrayLit) exprNode()           {}

// DictEntry represents a key-value pair in a dictionary literal.
type DictEntry struct {
	Key   Expr
	Value Expr
}

// DictLit represents #{ key: value, ... }.
type DictLit struct {
	Entries []DictEntry
	ExprPos lexer.Position
}

func (e *DictLit) nodeType() string    { return "DictLit" }
func (e *DictLit) Pos() lexer.Position { return e.ExprPos }
func (e *DictLit) exprNode()           {}

// RangeLit represents start..end.
type RangeLit struct {
	Start   Expr
	End     Expr
	ExprPos lexer.Position
}

func (e *RangeLit) nodeType() string    { return "RangeLit" }
func (e *RangeLit) Pos() lexer.Position { return e.ExprPos }
func (e *RangeLit) exprNode()           {}

// MatchExpr represents a match expression.
type MatchExpr struct {
	Subject  Expr
	Cases    []MatchCase
	ElseBody []Stmt
	ExprPos  lexer.Position
}

func (e *MatchExpr) nodeType() string    { return "MatchExpr" }
func (e *MatchExpr) Pos() lexer.Position { return e.ExprPos }
func (e *MatchExpr) exprNode()           {}

// MatchCase represents a single case in a match expression.
type MatchCase struct {
	Pattern     Expr   // the pattern expression
	Binding     string // optional "let name: Type" binding name
	BindingType string // optional type in the binding
	Body        []Stmt
}

// InterpolatedString represents a string with embedded expressions: "Hello, #{name}!".
// Parts alternate between StringLit segments and interpolated expressions.
type InterpolatedString struct {
	Parts   []Expr
	ExprPos lexer.Position
}

func (e *InterpolatedString) nodeType() string    { return "InterpolatedString" }
func (e *InterpolatedString) Pos() lexer.Position { return e.ExprPos }
func (e *InterpolatedString) exprNode()           {}

// ParenExpr represents a parenthesized expression.
type ParenExpr struct {
	Inner   Expr
	ExprPos lexer.Position
}

func (e *ParenExpr) nodeType() string    { return "ParenExpr" }
func (e *ParenExpr) Pos() lexer.Position { return e.ExprPos }
func (e *ParenExpr) exprNode()           {}

// ActorVar represents an instance variable declaration inside an actor body.
type ActorVar struct {
	Name     string
	TypeAnno string
	Value    Expr // optional initializer, nil if just "var name"
}

// ActorDecl represents an actor declaration.
type ActorDecl struct {
	Name         string
	InstanceVars []ActorVar
	Methods      []MethodDecl
	DeclPos      lexer.Position
}

func (d *ActorDecl) nodeType() string    { return "ActorDecl" }
func (d *ActorDecl) Pos() lexer.Position { return d.DeclPos }
func (d *ActorDecl) declNode()           {}

// SpawnExpr represents "spawn expr" which evaluates expr (a callable) in a new goroutine.
type SpawnExpr struct {
	Value   Expr
	ExprPos lexer.Position
}

func (e *SpawnExpr) nodeType() string    { return "SpawnExpr" }
func (e *SpawnExpr) Pos() lexer.Position { return e.ExprPos }
func (e *SpawnExpr) exprNode()           {}

// AwaitExpr represents "await expr" which blocks until a future resolves.
type AwaitExpr struct {
	Value   Expr
	ExprPos lexer.Position
}

func (e *AwaitExpr) nodeType() string    { return "AwaitExpr" }
func (e *AwaitExpr) Pos() lexer.Position { return e.ExprPos }
func (e *AwaitExpr) exprNode()           {}

// PipeExpr represents "left |> right" which passes left as the first argument to right.
type PipeExpr struct {
	Left    Expr
	Right   Expr
	ExprPos lexer.Position
}

func (e *PipeExpr) nodeType() string    { return "PipeExpr" }
func (e *PipeExpr) Pos() lexer.Position { return e.ExprPos }
func (e *PipeExpr) exprNode()           {}
