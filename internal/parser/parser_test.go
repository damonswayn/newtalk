package parser

import (
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
)

func mustParse(t *testing.T, input string) *Program {
	t.Helper()
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parser error: %v", err)
	}
	return prog
}

func expectError(t *testing.T, input string) {
	t.Helper()
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		return // lexer error is fine
	}
	_, err = Parse(tokens)
	if err == nil {
		t.Fatal("expected parser error, got none")
	}
}

// ---------------------------------------------------------------------------
// Let / Var declarations
// ---------------------------------------------------------------------------

func TestParseLetDecl(t *testing.T) {
	prog := mustParse(t, `let x = 42`)
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	decl, ok := prog.Decls[0].(*LetDecl)
	if !ok {
		t.Fatalf("expected *LetDecl, got %T", prog.Decls[0])
	}
	if decl.Name != "x" {
		t.Errorf("name: got %q, want %q", decl.Name, "x")
	}
	lit, ok := decl.Value.(*IntLit)
	if !ok {
		t.Fatalf("expected *IntLit, got %T", decl.Value)
	}
	if lit.Value != 42 {
		t.Errorf("value: got %d, want 42", lit.Value)
	}
}

func TestParseLetWithTypeAnnotation(t *testing.T) {
	prog := mustParse(t, `let x: Number = 42`)
	decl := prog.Decls[0].(*LetDecl)
	if decl.TypeAnno != "Number" {
		t.Errorf("type annotation: got %q, want %q", decl.TypeAnno, "Number")
	}
}

func TestParseVarDecl(t *testing.T) {
	prog := mustParse(t, `var y = "hello"`)
	decl, ok := prog.Decls[0].(*VarDecl)
	if !ok {
		t.Fatalf("expected *VarDecl, got %T", prog.Decls[0])
	}
	if decl.Name != "y" {
		t.Errorf("name: got %q, want %q", decl.Name, "y")
	}
	lit, ok := decl.Value.(*StringLit)
	if !ok {
		t.Fatalf("expected *StringLit, got %T", decl.Value)
	}
	if lit.Value != "hello" {
		t.Errorf("value: got %q, want %q", lit.Value, "hello")
	}
}

// ---------------------------------------------------------------------------
// Expressions
// ---------------------------------------------------------------------------

func TestParseBinaryExpr(t *testing.T) {
	prog := mustParse(t, `let x = 3 + 4 * 2`)
	decl := prog.Decls[0].(*LetDecl)

	// Should be (3 + (4 * 2)) due to precedence
	add, ok := decl.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected *BinaryExpr, got %T", decl.Value)
	}
	if add.Op != "+" {
		t.Errorf("outer op: got %q, want %q", add.Op, "+")
	}

	left, ok := add.Left.(*IntLit)
	if !ok {
		t.Fatalf("expected left *IntLit, got %T", add.Left)
	}
	if left.Value != 3 {
		t.Errorf("left: got %d, want 3", left.Value)
	}

	mul, ok := add.Right.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected right *BinaryExpr, got %T", add.Right)
	}
	if mul.Op != "*" {
		t.Errorf("inner op: got %q, want %q", mul.Op, "*")
	}
}

func TestParseUnaryExpr(t *testing.T) {
	prog := mustParse(t, `let x = !true`)
	decl := prog.Decls[0].(*LetDecl)
	unary, ok := decl.Value.(*UnaryExpr)
	if !ok {
		t.Fatalf("expected *UnaryExpr, got %T", decl.Value)
	}
	if unary.Op != "!" {
		t.Errorf("op: got %q, want %q", unary.Op, "!")
	}
	if _, ok := unary.Operand.(*BoolLit); !ok {
		t.Errorf("operand: expected *BoolLit, got %T", unary.Operand)
	}
}

func TestParseComparisonExpr(t *testing.T) {
	prog := mustParse(t, `let x = a > 0`)
	decl := prog.Decls[0].(*LetDecl)
	bin, ok := decl.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected *BinaryExpr, got %T", decl.Value)
	}
	if bin.Op != ">" {
		t.Errorf("op: got %q, want %q", bin.Op, ">")
	}
}

func TestParseConcatExpr(t *testing.T) {
	prog := mustParse(t, `let x = "a" ++ "b"`)
	decl := prog.Decls[0].(*LetDecl)
	bin, ok := decl.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected *BinaryExpr, got %T", decl.Value)
	}
	if bin.Op != "++" {
		t.Errorf("op: got %q, want %q", bin.Op, "++")
	}
}

func TestParseLogicalExpr(t *testing.T) {
	prog := mustParse(t, `let x = a && b || c`)
	decl := prog.Decls[0].(*LetDecl)
	// Should be ((a && b) || c)
	orExpr, ok := decl.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected *BinaryExpr, got %T", decl.Value)
	}
	if orExpr.Op != "||" {
		t.Errorf("outer op: got %q, want %q", orExpr.Op, "||")
	}
	andExpr, ok := orExpr.Left.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected left *BinaryExpr, got %T", orExpr.Left)
	}
	if andExpr.Op != "&&" {
		t.Errorf("inner op: got %q, want %q", andExpr.Op, "&&")
	}
}

func TestParseNegativeNumber(t *testing.T) {
	prog := mustParse(t, `let x = -42`)
	decl := prog.Decls[0].(*LetDecl)
	unary, ok := decl.Value.(*UnaryExpr)
	if !ok {
		t.Fatalf("expected *UnaryExpr, got %T", decl.Value)
	}
	if unary.Op != "-" {
		t.Errorf("op: got %q, want %q", unary.Op, "-")
	}
}

func TestParseParenExpr(t *testing.T) {
	prog := mustParse(t, `let x = (1 + 2) * 3`)
	decl := prog.Decls[0].(*LetDecl)
	mul, ok := decl.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected *BinaryExpr, got %T", decl.Value)
	}
	if mul.Op != "*" {
		t.Errorf("op: got %q, want %q", mul.Op, "*")
	}
	paren, ok := mul.Left.(*ParenExpr)
	if !ok {
		t.Fatalf("expected left *ParenExpr, got %T", mul.Left)
	}
	add, ok := paren.Inner.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected inner *BinaryExpr, got %T", paren.Inner)
	}
	if add.Op != "+" {
		t.Errorf("inner op: got %q, want %q", add.Op, "+")
	}
}

// ---------------------------------------------------------------------------
// Literals
// ---------------------------------------------------------------------------

func TestParseLiterals(t *testing.T) {
	tests := []struct {
		input    string
		nodeType string
	}{
		{`let x = 42`, "IntLit"},
		{`let x = 3.14`, "FloatLit"},
		{`let x = "hello"`, "StringLit"},
		{`let x = :foo`, "SymbolLit"},
		{`let x = true`, "BoolLit"},
		{`let x = false`, "BoolLit"},
		{`let x = nil`, "NilLit"},
	}

	for _, tt := range tests {
		t.Run(tt.nodeType, func(t *testing.T) {
			prog := mustParse(t, tt.input)
			decl := prog.Decls[0].(*LetDecl)
			if decl.Value.nodeType() != tt.nodeType {
				t.Errorf("got %q, want %q", decl.Value.nodeType(), tt.nodeType)
			}
		})
	}
}

func TestParseArrayLiteral(t *testing.T) {
	prog := mustParse(t, `let a = [1, 2, 3]`)
	decl := prog.Decls[0].(*LetDecl)
	arr, ok := decl.Value.(*ArrayLit)
	if !ok {
		t.Fatalf("expected *ArrayLit, got %T", decl.Value)
	}
	if len(arr.Elements) != 3 {
		t.Fatalf("expected 3 elements, got %d", len(arr.Elements))
	}
}

func TestParseEmptyArray(t *testing.T) {
	prog := mustParse(t, `let a = []`)
	decl := prog.Decls[0].(*LetDecl)
	arr, ok := decl.Value.(*ArrayLit)
	if !ok {
		t.Fatalf("expected *ArrayLit, got %T", decl.Value)
	}
	if len(arr.Elements) != 0 {
		t.Errorf("expected 0 elements, got %d", len(arr.Elements))
	}
}

func TestParseDictLiteral(t *testing.T) {
	prog := mustParse(t, `let d = #{"a": 1, "b": 2}`)
	decl := prog.Decls[0].(*LetDecl)
	dict, ok := decl.Value.(*DictLit)
	if !ok {
		t.Fatalf("expected *DictLit, got %T", decl.Value)
	}
	if len(dict.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(dict.Entries))
	}
}

func TestParseRangeLiteral(t *testing.T) {
	prog := mustParse(t, `let r = 1..10`)
	decl := prog.Decls[0].(*LetDecl)
	rng, ok := decl.Value.(*RangeLit)
	if !ok {
		t.Fatalf("expected *RangeLit, got %T", decl.Value)
	}
	start := rng.Start.(*IntLit)
	end := rng.End.(*IntLit)
	if start.Value != 1 || end.Value != 10 {
		t.Errorf("got %d..%d, want 1..10", start.Value, end.Value)
	}
}

// ---------------------------------------------------------------------------
// Message sends
// ---------------------------------------------------------------------------

func TestParseUnaryMessage(t *testing.T) {
	prog := mustParse(t, `let x = obj.length`)
	decl := prog.Decls[0].(*LetDecl)
	msg, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected *MessageSend, got %T", decl.Value)
	}
	if msg.Selector != "length" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "length")
	}
	if len(msg.Args) != 0 {
		t.Errorf("expected 0 args, got %d", len(msg.Args))
	}
}

func TestParsePositionalMessage(t *testing.T) {
	prog := mustParse(t, `let x = obj.method(1, 2)`)
	decl := prog.Decls[0].(*LetDecl)
	msg, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected *MessageSend, got %T", decl.Value)
	}
	if msg.Selector != "method" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "method")
	}
	if len(msg.Args) != 2 {
		t.Errorf("expected 2 args, got %d", len(msg.Args))
	}
}

func TestParseKeywordMessage(t *testing.T) {
	prog := mustParse(t, `let x = dict.at("key", default: 0)`)
	decl := prog.Decls[0].(*LetDecl)
	msg, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected *MessageSend, got %T", decl.Value)
	}
	// First arg has no label, second has "default" label
	// Selector should be built from labels: "default:"
	// But since the first arg has no label, we get ":default:"
	if len(msg.Args) != 2 {
		t.Fatalf("expected 2 args, got %d", len(msg.Args))
	}
	if len(msg.Labels) != 2 {
		t.Fatalf("expected 2 labels, got %d", len(msg.Labels))
	}
	if msg.Labels[0] != "" {
		t.Errorf("label[0]: got %q, want empty", msg.Labels[0])
	}
	if msg.Labels[1] != "default" {
		t.Errorf("label[1]: got %q, want %q", msg.Labels[1], "default")
	}
}

func TestParseChainedMessages(t *testing.T) {
	prog := mustParse(t, `let x = a.b.c`)
	decl := prog.Decls[0].(*LetDecl)
	outer, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected outer *MessageSend, got %T", decl.Value)
	}
	if outer.Selector != "c" {
		t.Errorf("outer selector: got %q, want %q", outer.Selector, "c")
	}
	inner, ok := outer.Receiver.(*MessageSend)
	if !ok {
		t.Fatalf("expected inner *MessageSend, got %T", outer.Receiver)
	}
	if inner.Selector != "b" {
		t.Errorf("inner selector: got %q, want %q", inner.Selector, "b")
	}
}

func TestParseFreestandingCall(t *testing.T) {
	prog := mustParse(t, `let x = print("hello")`)
	decl := prog.Decls[0].(*LetDecl)
	msg, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected *MessageSend, got %T", decl.Value)
	}
	if msg.Receiver != nil {
		t.Errorf("expected nil receiver for freestanding call")
	}
	if msg.Selector != "print" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "print")
	}
}

func TestParseSelfMessage(t *testing.T) {
	prog := mustParse(t, `let x = self.name`)
	decl := prog.Decls[0].(*LetDecl)
	msg, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected *MessageSend, got %T", decl.Value)
	}
	if _, ok := msg.Receiver.(*SelfExpr); !ok {
		t.Errorf("expected SelfExpr receiver, got %T", msg.Receiver)
	}
}

// ---------------------------------------------------------------------------
// Blocks
// ---------------------------------------------------------------------------

func TestParseBlockLiteral(t *testing.T) {
	prog := mustParse(t, `let f = { |x, y| x + y }`)
	decl := prog.Decls[0].(*LetDecl)
	block, ok := decl.Value.(*BlockLit)
	if !ok {
		t.Fatalf("expected *BlockLit, got %T", decl.Value)
	}
	if len(block.Params) != 2 {
		t.Fatalf("expected 2 params, got %d", len(block.Params))
	}
	if block.Params[0] != "x" || block.Params[1] != "y" {
		t.Errorf("params: got %v, want [x y]", block.Params)
	}
	if len(block.Body) != 1 {
		t.Fatalf("expected 1 body stmt, got %d", len(block.Body))
	}
}

func TestParseBlockNoParams(t *testing.T) {
	prog := mustParse(t, `let f = { 42 }`)
	decl := prog.Decls[0].(*LetDecl)
	block, ok := decl.Value.(*BlockLit)
	if !ok {
		t.Fatalf("expected *BlockLit, got %T", decl.Value)
	}
	if len(block.Params) != 0 {
		t.Errorf("expected 0 params, got %d", len(block.Params))
	}
}

// ---------------------------------------------------------------------------
// Control flow
// ---------------------------------------------------------------------------

func TestParseIfStmt(t *testing.T) {
	input := `func test {
		if (x > 0) {
			return 1
		} else {
			return 0
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ifStmt, ok := m.Body[0].(*IfStmt)
	if !ok {
		t.Fatalf("expected *IfStmt, got %T", m.Body[0])
	}
	if ifStmt.Condition == nil {
		t.Fatal("expected condition")
	}
	if len(ifStmt.Then) != 1 {
		t.Errorf("expected 1 then stmt, got %d", len(ifStmt.Then))
	}
	if len(ifStmt.Else) != 1 {
		t.Errorf("expected 1 else stmt, got %d", len(ifStmt.Else))
	}
}

func TestParseIfElseIfChain(t *testing.T) {
	input := `func test {
		if (x > 0) {
			return 1
		} else if (x == 0) {
			return 0
		} else {
			return -1
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ifStmt := m.Body[0].(*IfStmt)
	if len(ifStmt.Else) != 1 {
		t.Fatalf("expected 1 else stmt (else-if), got %d", len(ifStmt.Else))
	}
	elseIf, ok := ifStmt.Else[0].(*IfStmt)
	if !ok {
		t.Fatalf("expected else clause to be *IfStmt, got %T", ifStmt.Else[0])
	}
	if len(elseIf.Else) != 1 {
		t.Errorf("expected 1 final else stmt, got %d", len(elseIf.Else))
	}
}

func TestParseWhileStmt(t *testing.T) {
	input := `func test {
		while (x < 100) {
			x = x * 2
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ws, ok := m.Body[0].(*WhileStmt)
	if !ok {
		t.Fatalf("expected *WhileStmt, got %T", m.Body[0])
	}
	if ws.Condition == nil {
		t.Fatal("expected condition")
	}
	if len(ws.Body) != 1 {
		t.Errorf("expected 1 body stmt, got %d", len(ws.Body))
	}
}

func TestParseForStmt(t *testing.T) {
	input := `func test {
		for (item in collection) {
			print(item)
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	fs, ok := m.Body[0].(*ForStmt)
	if !ok {
		t.Fatalf("expected *ForStmt, got %T", m.Body[0])
	}
	if fs.VarName != "item" {
		t.Errorf("var name: got %q, want %q", fs.VarName, "item")
	}
}

// ---------------------------------------------------------------------------
// Assignment
// ---------------------------------------------------------------------------

func TestParseAssignment(t *testing.T) {
	input := `func test {
		x = 42
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	assign, ok := m.Body[0].(*AssignStmt)
	if !ok {
		t.Fatalf("expected *AssignStmt, got %T", m.Body[0])
	}
	ident, ok := assign.Target.(*Ident)
	if !ok {
		t.Fatalf("expected target *Ident, got %T", assign.Target)
	}
	if ident.Name != "x" {
		t.Errorf("target: got %q, want %q", ident.Name, "x")
	}
}

func TestParseFieldAssignment(t *testing.T) {
	input := `func test {
		self.x = 42
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	assign, ok := m.Body[0].(*AssignStmt)
	if !ok {
		t.Fatalf("expected *AssignStmt, got %T", m.Body[0])
	}
	msg, ok := assign.Target.(*MessageSend)
	if !ok {
		t.Fatalf("expected target *MessageSend, got %T", assign.Target)
	}
	if msg.Selector != "x" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "x")
	}
}

// ---------------------------------------------------------------------------
// Return
// ---------------------------------------------------------------------------

func TestParseReturn(t *testing.T) {
	input := `func test { return 42 }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ret, ok := m.Body[0].(*ReturnStmt)
	if !ok {
		t.Fatalf("expected *ReturnStmt, got %T", m.Body[0])
	}
	if ret.Value == nil {
		t.Fatal("expected return value")
	}
}

func TestParseBareReturn(t *testing.T) {
	input := `func test { return }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ret := m.Body[0].(*ReturnStmt)
	if ret.Value != nil {
		t.Errorf("expected nil return value, got %T", ret.Value)
	}
}

// ---------------------------------------------------------------------------
// Class declarations
// ---------------------------------------------------------------------------

func TestParseClassDecl(t *testing.T) {
	input := `class Point {
		let x: Number
		let y: Number

		func init(x, y) {
			self.x = x
			self.y = y
			return self
		}

		func + (other: Point) {
			return Point.new(self.x + other.x, self.y + other.y)
		}
	}`

	prog := mustParse(t, input)
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}

	cls, ok := prog.Decls[0].(*ClassDecl)
	if !ok {
		t.Fatalf("expected *ClassDecl, got %T", prog.Decls[0])
	}
	if cls.Name != "Point" {
		t.Errorf("name: got %q, want %q", cls.Name, "Point")
	}
	if len(cls.InstanceVars) != 2 {
		t.Errorf("expected 2 instance vars, got %d", len(cls.InstanceVars))
	}
	if len(cls.Methods) != 2 {
		t.Errorf("expected 2 methods, got %d", len(cls.Methods))
	}

	// Check binary operator method
	plusMethod := cls.Methods[1]
	if plusMethod.Selector != "+" {
		t.Errorf("method selector: got %q, want %q", plusMethod.Selector, "+")
	}
}

func TestParseClassWithInheritance(t *testing.T) {
	input := `class Color : Object + Printable {
		let r: Number
	}`

	prog := mustParse(t, input)
	cls := prog.Decls[0].(*ClassDecl)
	if cls.Superclass != "Object" {
		t.Errorf("superclass: got %q, want %q", cls.Superclass, "Object")
	}
	if len(cls.Traits) != 1 || cls.Traits[0] != "Printable" {
		t.Errorf("traits: got %v, want [Printable]", cls.Traits)
	}
}

func TestParseClassFunc(t *testing.T) {
	input := `class Point {
		class func new(x, y) {
			return self.alloc()
		}
	}`

	prog := mustParse(t, input)
	cls := prog.Decls[0].(*ClassDecl)
	if len(cls.Methods) != 1 {
		t.Fatalf("expected 1 method, got %d", len(cls.Methods))
	}
	if !cls.Methods[0].IsClassFunc {
		t.Error("expected class func, got instance func")
	}
}

func TestParseMultipleInstanceVars(t *testing.T) {
	input := `class Color {
		let r, g, b: Number
	}`

	prog := mustParse(t, input)
	cls := prog.Decls[0].(*ClassDecl)
	if len(cls.InstanceVars) != 3 {
		t.Fatalf("expected 3 instance vars, got %d", len(cls.InstanceVars))
	}
	for _, iv := range cls.InstanceVars {
		if iv.TypeAnno != "Number" {
			t.Errorf("ivar %s type: got %q, want %q", iv.Name, iv.TypeAnno, "Number")
		}
	}
}

// ---------------------------------------------------------------------------
// Trait declarations
// ---------------------------------------------------------------------------

func TestParseTraitDecl(t *testing.T) {
	input := `trait Printable {
		require func toString -> String {
		}

		func printSelf {
			print(self.toString)
		}
	}`

	prog := mustParse(t, input)
	trait, ok := prog.Decls[0].(*TraitDecl)
	if !ok {
		t.Fatalf("expected *TraitDecl, got %T", prog.Decls[0])
	}
	if trait.Name != "Printable" {
		t.Errorf("name: got %q, want %q", trait.Name, "Printable")
	}
	if len(trait.RequiredMethods) != 1 {
		t.Errorf("expected 1 required method, got %d", len(trait.RequiredMethods))
	}
	if len(trait.ProvidedMethods) != 1 {
		t.Errorf("expected 1 provided method, got %d", len(trait.ProvidedMethods))
	}
}

// ---------------------------------------------------------------------------
// Module and Import
// ---------------------------------------------------------------------------

func TestParseModuleDecl(t *testing.T) {
	input := `module Geometry {
		export class Point {
			let x: Number
		}
	}`

	prog := mustParse(t, input)
	mod, ok := prog.Decls[0].(*ModuleDecl)
	if !ok {
		t.Fatalf("expected *ModuleDecl, got %T", prog.Decls[0])
	}
	if mod.Name != "Geometry" {
		t.Errorf("name: got %q, want %q", mod.Name, "Geometry")
	}
	if len(mod.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(mod.Decls))
	}
	_, ok = mod.Decls[0].(*ExportDecl)
	if !ok {
		t.Fatalf("expected *ExportDecl, got %T", mod.Decls[0])
	}
}

func TestParseImportDecl(t *testing.T) {
	prog := mustParse(t, `import Geometry.Point`)
	imp, ok := prog.Decls[0].(*ImportDecl)
	if !ok {
		t.Fatalf("expected *ImportDecl, got %T", prog.Decls[0])
	}
	if imp.Path != "Geometry.Point" {
		t.Errorf("path: got %q, want %q", imp.Path, "Geometry.Point")
	}
}

// ---------------------------------------------------------------------------
// Match expression
// ---------------------------------------------------------------------------

func TestParseMatchExpr(t *testing.T) {
	input := `func test {
		match (value) {
			case 0 => "zero"
			case 1..10 => "small"
			case let s: String => "string"
			else => "other"
		}
	}`

	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	es, ok := m.Body[0].(*ExprStmt)
	if !ok {
		t.Fatalf("expected *ExprStmt, got %T", m.Body[0])
	}
	match, ok := es.Expr.(*MatchExpr)
	if !ok {
		t.Fatalf("expected *MatchExpr, got %T", es.Expr)
	}
	if len(match.Cases) != 3 {
		t.Errorf("expected 3 cases, got %d", len(match.Cases))
	}
	if len(match.ElseBody) != 1 {
		t.Errorf("expected 1 else body stmt, got %d", len(match.ElseBody))
	}

	// Check the let binding case
	bindingCase := match.Cases[2]
	if bindingCase.Binding != "s" {
		t.Errorf("binding: got %q, want %q", bindingCase.Binding, "s")
	}
	if bindingCase.BindingType != "String" {
		t.Errorf("binding type: got %q, want %q", bindingCase.BindingType, "String")
	}
}

// ---------------------------------------------------------------------------
// Function declarations
// ---------------------------------------------------------------------------

func TestParseFuncDecl(t *testing.T) {
	input := `func greet(name: String) {
		print("hello " ++ name)
	}`

	prog := mustParse(t, input)
	m, ok := prog.Decls[0].(*MethodDecl)
	if !ok {
		t.Fatalf("expected *MethodDecl, got %T", prog.Decls[0])
	}
	if m.Selector != "name:" {
		t.Errorf("selector: got %q, want %q", m.Selector, "name:")
	}
}

func TestParseFuncWithReturnType(t *testing.T) {
	input := `func value -> Number { return 42 }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if m.ReturnType != "Number" {
		t.Errorf("return type: got %q, want %q", m.ReturnType, "Number")
	}
}

func TestParseUnaryFunc(t *testing.T) {
	input := `func length { return 0 }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if m.Selector != "length" {
		t.Errorf("selector: got %q, want %q", m.Selector, "length")
	}
	if len(m.Params) != 0 {
		t.Errorf("expected 0 params, got %d", len(m.Params))
	}
}

// ---------------------------------------------------------------------------
// Error cases
// ---------------------------------------------------------------------------

func TestParseErrorMissingAssign(t *testing.T) {
	expectError(t, `let x 42`)
}

func TestParseErrorUnexpectedToken(t *testing.T) {
	expectError(t, `42`)
}

func TestParseErrorUnclosedParen(t *testing.T) {
	expectError(t, `let x = (1 + 2`)
}

func TestParseErrorUnclosedBlock(t *testing.T) {
	expectError(t, `func test { return 1`)
}

// ---------------------------------------------------------------------------
// Multiple declarations
// ---------------------------------------------------------------------------

func TestParseMultipleDecls(t *testing.T) {
	input := `let x = 1
let y = 2
let z = x`

	prog := mustParse(t, input)
	if len(prog.Decls) != 3 {
		t.Fatalf("expected 3 decls, got %d", len(prog.Decls))
	}
}
