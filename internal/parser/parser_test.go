package parser

import (
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
)

func mustParse(t *testing.T, input string) *Program {
	t.Helper()
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}
	return prog
}

func expectError(t *testing.T, input string) {
	t.Helper()
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		return // lexer error is fine
	}
	_, errs := Parse(tokens)
	if len(errs) == 0 {
		t.Fatal("expected parser error, got none")
	}
}

func TestProgramPosEmpty(t *testing.T) {
	prog := &Program{}
	pos := prog.Pos()
	if pos.Line != 1 || pos.Column != 1 {
		t.Fatalf("pos: got %d:%d, want 1:1", pos.Line, pos.Column)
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

func TestParseEmptyDict(t *testing.T) {
	prog := mustParse(t, `let d = #{}`)
	decl := prog.Decls[0].(*LetDecl)
	dict, ok := decl.Value.(*DictLit)
	if !ok {
		t.Fatalf("expected *DictLit, got %T", decl.Value)
	}
	if len(dict.Entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(dict.Entries))
	}
}

func TestParseParamTypeAnnotation(t *testing.T) {
	input := `func distanceTo(other: Point) { return 0 }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if len(m.Params) != 1 {
		t.Fatalf("expected 1 param, got %d", len(m.Params))
	}
	p := m.Params[0]
	if p.Label != "other" {
		t.Errorf("label: got %q, want %q", p.Label, "other")
	}
	if p.TypeAnno != "Point" {
		t.Errorf("type annotation: got %q, want %q", p.TypeAnno, "Point")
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
	// Method name "at" is the first keyword, "default" is the second.
	// Selector = "at:default:"
	if msg.Selector != "at:default:" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "at:default:")
	}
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

func TestParseCascadeExpr(t *testing.T) {
	prog := mustParse(t, `let x = arr.push(1); push(2); length`)
	decl := prog.Decls[0].(*LetDecl)
	cascade, ok := decl.Value.(*CascadeExpr)
	if !ok {
		t.Fatalf("expected *CascadeExpr, got %T", decl.Value)
	}
	if _, ok := cascade.Receiver.(*Ident); !ok {
		t.Fatalf("expected Ident receiver, got %T", cascade.Receiver)
	}
	if len(cascade.Messages) != 3 {
		t.Fatalf("expected 3 cascade messages, got %d", len(cascade.Messages))
	}
	if cascade.Messages[0].Selector != "push" {
		t.Fatalf("message[0] selector = %q, want %q", cascade.Messages[0].Selector, "push")
	}
	if cascade.Messages[1].Selector != "push" {
		t.Fatalf("message[1] selector = %q, want %q", cascade.Messages[1].Selector, "push")
	}
	if cascade.Messages[2].Selector != "length" {
		t.Fatalf("message[2] selector = %q, want %q", cascade.Messages[2].Selector, "length")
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
	prog := mustParse(t, `let f = (x, y) => x + y`)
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

func TestParseArrowFuncBracedBody(t *testing.T) {
	prog := mustParse(t, `let f = (x) => { return x * 2 }`)
	decl := prog.Decls[0].(*LetDecl)
	block, ok := decl.Value.(*BlockLit)
	if !ok {
		t.Fatalf("expected *BlockLit, got %T", decl.Value)
	}
	if len(block.Params) != 1 {
		t.Fatalf("expected 1 param, got %d", len(block.Params))
	}
	if block.Params[0] != "x" {
		t.Errorf("param[0]: got %q, want %q", block.Params[0], "x")
	}
	if len(block.Body) != 1 {
		t.Fatalf("expected 1 body stmt, got %d", len(block.Body))
	}
	if _, ok := block.Body[0].(*ReturnStmt); !ok {
		t.Errorf("expected *ReturnStmt, got %T", block.Body[0])
	}
}

func TestParseArrowFuncZeroArgs(t *testing.T) {
	prog := mustParse(t, `let f = () => 42`)
	decl := prog.Decls[0].(*LetDecl)
	block, ok := decl.Value.(*BlockLit)
	if !ok {
		t.Fatalf("expected *BlockLit, got %T", decl.Value)
	}
	if len(block.Params) != 0 {
		t.Fatalf("expected 0 params, got %d", len(block.Params))
	}
	if len(block.Body) != 1 {
		t.Fatalf("expected 1 body stmt, got %d", len(block.Body))
	}
}

func TestParseArrowFuncZeroArgsBracedBody(t *testing.T) {
	prog := mustParse(t, `let f = () => { println("hi") }`)
	decl := prog.Decls[0].(*LetDecl)
	block, ok := decl.Value.(*BlockLit)
	if !ok {
		t.Fatalf("expected *BlockLit, got %T", decl.Value)
	}
	if len(block.Params) != 0 {
		t.Fatalf("expected 0 params, got %d", len(block.Params))
	}
	if len(block.Body) != 1 {
		t.Fatalf("expected 1 body stmt, got %d", len(block.Body))
	}
}

func TestParseParenExprNotArrow(t *testing.T) {
	// Parenthesized expression should still work when no => follows.
	prog := mustParse(t, `let x = (1 + 2)`)
	decl := prog.Decls[0].(*LetDecl)
	paren, ok := decl.Value.(*ParenExpr)
	if !ok {
		t.Fatalf("expected *ParenExpr, got %T", decl.Value)
	}
	if _, ok := paren.Inner.(*BinaryExpr); !ok {
		t.Fatalf("expected inner *BinaryExpr, got %T", paren.Inner)
	}
}

func TestParseArrowFuncAsArgument(t *testing.T) {
	// Arrow function passed as an argument to a method call.
	prog := mustParse(t, `let x = [1, 2, 3].map((n) => n * 2)`)
	decl := prog.Decls[0].(*LetDecl)
	msg, ok := decl.Value.(*MessageSend)
	if !ok {
		t.Fatalf("expected *MessageSend, got %T", decl.Value)
	}
	if msg.Selector != "map" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "map")
	}
	if len(msg.Args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(msg.Args))
	}
	block, ok := msg.Args[0].(*BlockLit)
	if !ok {
		t.Fatalf("expected arg *BlockLit, got %T", msg.Args[0])
	}
	if len(block.Params) != 1 || block.Params[0] != "n" {
		t.Errorf("block params: got %v, want [n]", block.Params)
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

func TestParseClassWithProtocols(t *testing.T) {
	input := `class Pair : Object + PrintableTrait implements Printable + Hashable {}`

	prog := mustParse(t, input)
	cls := prog.Decls[0].(*ClassDecl)
	if cls.Superclass != "Object" {
		t.Errorf("superclass: got %q, want %q", cls.Superclass, "Object")
	}
	if len(cls.Traits) != 1 || cls.Traits[0] != "PrintableTrait" {
		t.Errorf("traits: got %v, want [PrintableTrait]", cls.Traits)
	}
	if len(cls.Protocols) != 2 || cls.Protocols[0] != "Printable" || cls.Protocols[1] != "Hashable" {
		t.Errorf("protocols: got %v, want [Printable Hashable]", cls.Protocols)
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
		require func toString -> String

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
	if trait.RequiredMethods[0].Body != nil {
		t.Error("expected nil body for required method")
	}
	if trait.RequiredMethods[0].ReturnType != "String" {
		t.Errorf("required method return type: got %q, want %q",
			trait.RequiredMethods[0].ReturnType, "String")
	}
	if len(trait.ProvidedMethods) != 1 {
		t.Errorf("expected 1 provided method, got %d", len(trait.ProvidedMethods))
	}
}

func TestParseTraitRequiredMethodWithBody(t *testing.T) {
	input := `trait Foo {
		require func bar { return 1 }
	}`
	prog := mustParse(t, input)
	trait := prog.Decls[0].(*TraitDecl)
	if len(trait.RequiredMethods[0].Body) != 1 {
		t.Errorf("expected 1 body stmt for required method with body, got %d",
			len(trait.RequiredMethods[0].Body))
	}
}

func TestParseProtocolDecl(t *testing.T) {
	input := `protocol Printable {
		func toString -> String
		func print -> String
	}`

	prog := mustParse(t, input)
	proto, ok := prog.Decls[0].(*ProtocolDecl)
	if !ok {
		t.Fatalf("expected *ProtocolDecl, got %T", prog.Decls[0])
	}
	if proto.Name != "Printable" {
		t.Errorf("name: got %q, want %q", proto.Name, "Printable")
	}
	if len(proto.Methods) != 2 {
		t.Fatalf("expected 2 protocol methods, got %d", len(proto.Methods))
	}
	if proto.Methods[0].Body != nil {
		t.Error("expected nil body for protocol method")
	}
	if proto.Methods[0].ReturnType != "String" {
		t.Errorf("return type: got %q, want %q", proto.Methods[0].ReturnType, "String")
	}
}

func TestParseProtocolInheritance(t *testing.T) {
	input := `protocol PrettyPrintable : Printable + Formattable {
		func prettyPrint -> String
	}`

	prog := mustParse(t, input)
	proto, ok := prog.Decls[0].(*ProtocolDecl)
	if !ok {
		t.Fatalf("expected *ProtocolDecl, got %T", prog.Decls[0])
	}
	if len(proto.Protocols) != 2 || proto.Protocols[0] != "Printable" || proto.Protocols[1] != "Formattable" {
		t.Errorf("protocol inheritance: got %v, want [Printable Formattable]", proto.Protocols)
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
	if m.Selector != "greet:name:" {
		t.Errorf("selector: got %q, want %q", m.Selector, "greet:name:")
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

func TestParseTopLevelExprStmt(t *testing.T) {
	prog := mustParse(t, `42`)
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	sd, ok := prog.Decls[0].(*StmtDecl)
	if !ok {
		t.Fatalf("expected *StmtDecl, got %T", prog.Decls[0])
	}
	es, ok := sd.Stmt.(*ExprStmt)
	if !ok {
		t.Fatalf("expected *ExprStmt, got %T", sd.Stmt)
	}
	if _, ok := es.Expr.(*IntLit); !ok {
		t.Fatalf("expected *IntLit, got %T", es.Expr)
	}
}

func TestParseTopLevelIfStmt(t *testing.T) {
	prog := mustParse(t, `var x = 0
if (true) { x = 1 }`)
	if len(prog.Decls) != 2 {
		t.Fatalf("expected 2 decls, got %d", len(prog.Decls))
	}
	sd, ok := prog.Decls[1].(*StmtDecl)
	if !ok {
		t.Fatalf("expected *StmtDecl, got %T", prog.Decls[1])
	}
	if _, ok := sd.Stmt.(*IfStmt); !ok {
		t.Fatalf("expected *IfStmt, got %T", sd.Stmt)
	}
}

func TestParseTopLevelWhileStmt(t *testing.T) {
	prog := mustParse(t, `var x = 0
while (x < 3) { x = x + 1 }`)
	sd := prog.Decls[1].(*StmtDecl)
	if _, ok := sd.Stmt.(*WhileStmt); !ok {
		t.Fatalf("expected *WhileStmt, got %T", sd.Stmt)
	}
}

func TestParseTopLevelForStmt(t *testing.T) {
	prog := mustParse(t, `for (i in [1, 2]) { print(i) }`)
	sd := prog.Decls[0].(*StmtDecl)
	if _, ok := sd.Stmt.(*ForStmt); !ok {
		t.Fatalf("expected *ForStmt, got %T", sd.Stmt)
	}
}

func TestParseTopLevelAssignment(t *testing.T) {
	prog := mustParse(t, `var x = 0
x = 42`)
	sd := prog.Decls[1].(*StmtDecl)
	if _, ok := sd.Stmt.(*AssignStmt); !ok {
		t.Fatalf("expected *AssignStmt, got %T", sd.Stmt)
	}
}

func TestParseErrorUnclosedParen(t *testing.T) {
	expectError(t, `let x = (1 + 2`)
}

func TestParseErrorUnclosedBlock(t *testing.T) {
	expectError(t, `func test { return 1`)
}

func TestParseActorDecl(t *testing.T) {
	tokens, err := lexer.Tokenize(`
		actor Counter {
			var count = 0
			func increment() { count = count + 1 }
			func get() { return count }
		}
	`)
	if err != nil {
		t.Fatal(err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	ad, ok := prog.Decls[0].(*ActorDecl)
	if !ok {
		t.Fatalf("expected *ActorDecl, got %T", prog.Decls[0])
	}
	if ad.Name != "Counter" {
		t.Errorf("name: got %q, want Counter", ad.Name)
	}
	if len(ad.InstanceVars) != 1 {
		t.Errorf("vars: got %d, want 1", len(ad.InstanceVars))
	}
	if len(ad.Methods) != 2 {
		t.Errorf("methods: got %d, want 2", len(ad.Methods))
	}
}

func TestParseActorVarNoInit(t *testing.T) {
	tokens, err := lexer.Tokenize(`actor Foo { var x }`)
	if err != nil {
		t.Fatal(err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	ad := prog.Decls[0].(*ActorDecl)
	if ad.InstanceVars[0].Value != nil {
		t.Error("expected nil initializer for var x")
	}
}

func TestParseActorVarMissingTypeAfterColon(t *testing.T) {
	expectError(t, `actor Foo { var x: = 1 }`)
}

func TestParseMethodParamDefaultExprErrorWithoutLabel(t *testing.T) {
	expectError(t, `class Foo { func bar(x = ) { return 1 } }`)
}

func TestParseMethodParamDefaultExprErrorWithLabel(t *testing.T) {
	expectError(t, `class Foo { func bar(x: = ) { return 1 } }`)
}

func TestParsePipeRightHandSideError(t *testing.T) {
	expectError(t, `let x = value |> )`)
}

func TestParseSpawnAndAwait(t *testing.T) {
	tokens, err := lexer.Tokenize("let f = spawn { 1 + 2 }\nlet r = await f")
	if err != nil {
		t.Fatal(err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	if len(prog.Decls) != 2 {
		t.Fatalf("expected 2 decls, got %d", len(prog.Decls))
	}
	letF := prog.Decls[0].(*LetDecl)
	if _, ok := letF.Value.(*SpawnExpr); !ok {
		t.Errorf("expected *SpawnExpr, got %T", letF.Value)
	}
	letR := prog.Decls[1].(*LetDecl)
	if _, ok := letR.Value.(*AwaitExpr); !ok {
		t.Errorf("expected *AwaitExpr, got %T", letR.Value)
	}
}

func TestParseErrorMissingMethodBody(t *testing.T) {
	expectError(t, `func foo -> Number`)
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

// ---------------------------------------------------------------------------
// Edge cases — expressions
// ---------------------------------------------------------------------------

func TestParseDeepNesting(t *testing.T) {
	prog := mustParse(t, `let x = ((((1 + 2))))`)
	decl := prog.Decls[0].(*LetDecl)
	// Walk down 4 ParenExprs to find the BinaryExpr.
	var inner Expr = decl.Value
	for i := range 4 {
		p, ok := inner.(*ParenExpr)
		if !ok {
			t.Fatalf("nesting level %d: expected *ParenExpr, got %T", i, inner)
		}
		inner = p.Inner
	}
	if _, ok := inner.(*BinaryExpr); !ok {
		t.Fatalf("innermost: expected *BinaryExpr, got %T", inner)
	}
}

func TestParseLeftAssociativity(t *testing.T) {
	// 1 - 2 - 3 should be ((1 - 2) - 3), not (1 - (2 - 3)).
	prog := mustParse(t, `let x = 1 - 2 - 3`)
	decl := prog.Decls[0].(*LetDecl)
	outer := decl.Value.(*BinaryExpr)
	if outer.Op != "-" {
		t.Fatalf("outer op: got %q, want %q", outer.Op, "-")
	}
	inner, ok := outer.Left.(*BinaryExpr)
	if !ok {
		t.Fatalf("left should be BinaryExpr for left-assoc, got %T", outer.Left)
	}
	if inner.Op != "-" {
		t.Errorf("inner op: got %q, want %q", inner.Op, "-")
	}
	right := outer.Right.(*IntLit)
	if right.Value != 3 {
		t.Errorf("right: got %d, want 3", right.Value)
	}
}

func TestParseUnaryMinusPrecedence(t *testing.T) {
	// -a * b should be ((-a) * b), not -(a * b).
	prog := mustParse(t, `let x = -a * b`)
	decl := prog.Decls[0].(*LetDecl)
	mul, ok := decl.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected *BinaryExpr, got %T", decl.Value)
	}
	if mul.Op != "*" {
		t.Errorf("op: got %q, want %q", mul.Op, "*")
	}
	unary, ok := mul.Left.(*UnaryExpr)
	if !ok {
		t.Fatalf("left: expected *UnaryExpr, got %T", mul.Left)
	}
	if unary.Op != "-" {
		t.Errorf("unary op: got %q, want %q", unary.Op, "-")
	}
}

func TestParseNestedMessageSendArgs(t *testing.T) {
	prog := mustParse(t, `let x = a.foo(b.bar(c))`)
	decl := prog.Decls[0].(*LetDecl)
	outer := decl.Value.(*MessageSend)
	if outer.Selector != "foo" {
		t.Errorf("outer selector: got %q, want %q", outer.Selector, "foo")
	}
	inner := outer.Args[0].(*MessageSend)
	if inner.Selector != "bar" {
		t.Errorf("inner selector: got %q, want %q", inner.Selector, "bar")
	}
}

func TestParseParenReceiverMessage(t *testing.T) {
	prog := mustParse(t, `let x = (a + b).length`)
	decl := prog.Decls[0].(*LetDecl)
	msg := decl.Value.(*MessageSend)
	if msg.Selector != "length" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "length")
	}
	paren, ok := msg.Receiver.(*ParenExpr)
	if !ok {
		t.Fatalf("receiver: expected *ParenExpr, got %T", msg.Receiver)
	}
	if _, ok := paren.Inner.(*BinaryExpr); !ok {
		t.Fatalf("paren inner: expected *BinaryExpr, got %T", paren.Inner)
	}
}

func TestParseEmptyParenCall(t *testing.T) {
	prog := mustParse(t, `let x = obj.method()`)
	decl := prog.Decls[0].(*LetDecl)
	msg := decl.Value.(*MessageSend)
	if msg.Selector != "method" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "method")
	}
	if len(msg.Args) != 0 {
		t.Errorf("expected 0 args, got %d", len(msg.Args))
	}
}

func TestParseEmptyBlockLiteral(t *testing.T) {
	prog := mustParse(t, `let f = {}`)
	decl := prog.Decls[0].(*LetDecl)
	block := decl.Value.(*BlockLit)
	if len(block.Params) != 0 {
		t.Errorf("expected 0 params, got %d", len(block.Params))
	}
	if len(block.Body) != 0 {
		t.Errorf("expected 0 body stmts, got %d", len(block.Body))
	}
}

func TestParseNestedArrayAndDict(t *testing.T) {
	prog := mustParse(t, `let x = [[1, 2], [3, 4]]`)
	decl := prog.Decls[0].(*LetDecl)
	outer := decl.Value.(*ArrayLit)
	if len(outer.Elements) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(outer.Elements))
	}
	inner := outer.Elements[0].(*ArrayLit)
	if len(inner.Elements) != 2 {
		t.Fatalf("expected 2 inner elements, got %d", len(inner.Elements))
	}
}

func TestParseDictWithExpressionKeys(t *testing.T) {
	prog := mustParse(t, `let x = #{1 + 1: "two"}`)
	decl := prog.Decls[0].(*LetDecl)
	dict := decl.Value.(*DictLit)
	if len(dict.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(dict.Entries))
	}
	key, ok := dict.Entries[0].Key.(*BinaryExpr)
	if !ok {
		t.Fatalf("key: expected *BinaryExpr, got %T", dict.Entries[0].Key)
	}
	if key.Op != "+" {
		t.Errorf("key op: got %q, want %q", key.Op, "+")
	}
}

func TestParseFreestandingKeywordCall(t *testing.T) {
	prog := mustParse(t, `func test { greet(name: "world") }`)
	m := prog.Decls[0].(*MethodDecl)
	es := m.Body[0].(*ExprStmt)
	msg := es.Expr.(*MessageSend)
	if msg.Receiver != nil {
		t.Error("expected nil receiver for freestanding call")
	}
	if msg.Selector != "greet:name:" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "greet:name:")
	}
}

func TestParseAllKeywordArgs(t *testing.T) {
	// When all args are labeled, method name is still the first keyword.
	prog := mustParse(t, `let x = dict.update(key: "a", value: 1)`)
	decl := prog.Decls[0].(*LetDecl)
	msg := decl.Value.(*MessageSend)
	if msg.Selector != "update:key:value:" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "update:key:value:")
	}
	if len(msg.Args) != 2 {
		t.Fatalf("expected 2 args, got %d", len(msg.Args))
	}
}

// ---------------------------------------------------------------------------
// Edge cases — statements
// ---------------------------------------------------------------------------

func TestParseVarWithTypeAnnotation(t *testing.T) {
	prog := mustParse(t, `var count: Number = 0`)
	decl := prog.Decls[0].(*VarDecl)
	if decl.TypeAnno != "Number" {
		t.Errorf("type annotation: got %q, want %q", decl.TypeAnno, "Number")
	}
}

func TestParseIfWithoutElse(t *testing.T) {
	input := `func test {
		if (x > 0) {
			return 1
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ifStmt := m.Body[0].(*IfStmt)
	if len(ifStmt.Else) != 0 {
		t.Errorf("expected 0 else stmts, got %d", len(ifStmt.Else))
	}
}

func TestParseNestedControlFlow(t *testing.T) {
	input := `func test {
		while (x > 0) {
			if (x == 1) {
				for (i in items) {
					return i
				}
			}
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ws := m.Body[0].(*WhileStmt)
	ifStmt := ws.Body[0].(*IfStmt)
	fs := ifStmt.Then[0].(*ForStmt)
	if fs.VarName != "i" {
		t.Errorf("for var: got %q, want %q", fs.VarName, "i")
	}
}

func TestParseMultipleStatementsInBody(t *testing.T) {
	input := `func test {
		let a = 1
		var b = 2
		b = a + b
		return b
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if len(m.Body) != 4 {
		t.Fatalf("expected 4 body stmts, got %d", len(m.Body))
	}
	if _, ok := m.Body[0].(*LetDecl); !ok {
		t.Errorf("stmt[0]: expected *LetDecl, got %T", m.Body[0])
	}
	if _, ok := m.Body[1].(*VarDecl); !ok {
		t.Errorf("stmt[1]: expected *VarDecl, got %T", m.Body[1])
	}
	if _, ok := m.Body[2].(*AssignStmt); !ok {
		t.Errorf("stmt[2]: expected *AssignStmt, got %T", m.Body[2])
	}
	if _, ok := m.Body[3].(*ReturnStmt); !ok {
		t.Errorf("stmt[3]: expected *ReturnStmt, got %T", m.Body[3])
	}
}

func TestParseChainedFieldAssignment(t *testing.T) {
	// a.b.c = x should parse: target is MessageSend(MessageSend(a, "b"), "c")
	input := `func test { a.b.c = 42 }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	assign := m.Body[0].(*AssignStmt)
	outer := assign.Target.(*MessageSend)
	if outer.Selector != "c" {
		t.Errorf("outer selector: got %q, want %q", outer.Selector, "c")
	}
	inner := outer.Receiver.(*MessageSend)
	if inner.Selector != "b" {
		t.Errorf("inner selector: got %q, want %q", inner.Selector, "b")
	}
}

func TestParseReturnComplexExpression(t *testing.T) {
	input := `func test { return (dx * dx + dy * dy).sqrt }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ret := m.Body[0].(*ReturnStmt)
	msg := ret.Value.(*MessageSend)
	if msg.Selector != "sqrt" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "sqrt")
	}
}

func TestParseReturnBeforeLet(t *testing.T) {
	// "return" followed by "let" should be bare return, not try to parse "let" as expr.
	input := `func test {
		return
		let x = 1
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	ret := m.Body[0].(*ReturnStmt)
	if ret.Value != nil {
		t.Errorf("expected bare return, got value %T", ret.Value)
	}
	if len(m.Body) != 2 {
		t.Fatalf("expected 2 stmts, got %d", len(m.Body))
	}
}

// ---------------------------------------------------------------------------
// Edge cases — declarations
// ---------------------------------------------------------------------------

func TestParseEmptyClassBody(t *testing.T) {
	prog := mustParse(t, `class Empty {}`)
	cls := prog.Decls[0].(*ClassDecl)
	if len(cls.InstanceVars) != 0 {
		t.Errorf("expected 0 ivars, got %d", len(cls.InstanceVars))
	}
	if len(cls.Methods) != 0 {
		t.Errorf("expected 0 methods, got %d", len(cls.Methods))
	}
}

func TestParseClassOnlyClassFuncs(t *testing.T) {
	input := `class Factory {
		class func create {
			return nil
		}
	}`
	prog := mustParse(t, input)
	cls := prog.Decls[0].(*ClassDecl)
	if len(cls.Methods) != 1 {
		t.Fatalf("expected 1 method, got %d", len(cls.Methods))
	}
	if !cls.Methods[0].IsClassFunc {
		t.Error("expected class func")
	}
}

func TestParseMutableInstanceVar(t *testing.T) {
	input := `class Counter { var count: Number }`
	prog := mustParse(t, input)
	cls := prog.Decls[0].(*ClassDecl)
	if len(cls.InstanceVars) != 1 {
		t.Fatalf("expected 1 ivar, got %d", len(cls.InstanceVars))
	}
	if !cls.InstanceVars[0].Mutable {
		t.Error("expected mutable ivar")
	}
}

func TestParseEmptyTraitBody(t *testing.T) {
	prog := mustParse(t, `trait Empty {}`)
	trait := prog.Decls[0].(*TraitDecl)
	if len(trait.RequiredMethods) != 0 {
		t.Errorf("expected 0 required, got %d", len(trait.RequiredMethods))
	}
	if len(trait.ProvidedMethods) != 0 {
		t.Errorf("expected 0 provided, got %d", len(trait.ProvidedMethods))
	}
}

func TestParseEmptyProtocolBody(t *testing.T) {
	prog := mustParse(t, `protocol Empty {}`)
	proto := prog.Decls[0].(*ProtocolDecl)
	if len(proto.Methods) != 0 {
		t.Errorf("expected 0 methods, got %d", len(proto.Methods))
	}
}

func TestParseSimpleImport(t *testing.T) {
	prog := mustParse(t, `import Geometry`)
	imp := prog.Decls[0].(*ImportDecl)
	if imp.Path != "Geometry" {
		t.Errorf("path: got %q, want %q", imp.Path, "Geometry")
	}
}

func TestParseModuleMultipleExports(t *testing.T) {
	input := `module Geo {
		export class Point { let x: Number }
		export class Line { let a: Number }
	}`
	prog := mustParse(t, input)
	mod := prog.Decls[0].(*ModuleDecl)
	if len(mod.Decls) != 2 {
		t.Fatalf("expected 2 decls, got %d", len(mod.Decls))
	}
}

func TestParseFuncWithReturnTypeAndKeywordParams(t *testing.T) {
	input := `func find(source: Collection) -> Number { return 0 }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if m.Selector != "find:source:" {
		t.Errorf("selector: got %q, want %q", m.Selector, "find:source:")
	}
	if m.ReturnType != "Number" {
		t.Errorf("return type: got %q, want %q", m.ReturnType, "Number")
	}
}

func TestParseEmptyParamFunc(t *testing.T) {
	input := `func doNothing() { return }`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if m.Selector != "doNothing" {
		t.Errorf("selector: got %q, want %q", m.Selector, "doNothing")
	}
	if len(m.Params) != 0 {
		t.Errorf("expected 0 params, got %d", len(m.Params))
	}
}

// ---------------------------------------------------------------------------
// Edge cases — match
// ---------------------------------------------------------------------------

func TestParseMatchWithBlockBody(t *testing.T) {
	input := `func test {
		match (x) {
			case 1 => {
				let a = 1
				return a
			}
			else => { return 0 }
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	es := m.Body[0].(*ExprStmt)
	match := es.Expr.(*MatchExpr)
	if len(match.Cases[0].Body) != 2 {
		t.Errorf("case body: expected 2 stmts, got %d", len(match.Cases[0].Body))
	}
	if len(match.ElseBody) != 1 {
		t.Errorf("else body: expected 1 stmt, got %d", len(match.ElseBody))
	}
}

func TestParseMatchBindingWithoutType(t *testing.T) {
	input := `func test {
		match (x) {
			case let v => v
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	es := m.Body[0].(*ExprStmt)
	match := es.Expr.(*MatchExpr)
	if match.Cases[0].Binding != "v" {
		t.Errorf("binding: got %q, want %q", match.Cases[0].Binding, "v")
	}
	if match.Cases[0].BindingType != "" {
		t.Errorf("binding type: got %q, want empty", match.Cases[0].BindingType)
	}
}

func TestParseMatchOnlyElse(t *testing.T) {
	input := `func test {
		match (x) {
			else => "fallback"
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	es := m.Body[0].(*ExprStmt)
	match := es.Expr.(*MatchExpr)
	if len(match.Cases) != 0 {
		t.Errorf("expected 0 cases, got %d", len(match.Cases))
	}
	if len(match.ElseBody) != 1 {
		t.Errorf("expected 1 else stmt, got %d", len(match.ElseBody))
	}
}

// ---------------------------------------------------------------------------
// Additional error cases
// ---------------------------------------------------------------------------

func TestParseErrorUnclosedArray(t *testing.T) {
	expectError(t, `let x = [1, 2`)
}

func TestParseErrorUnclosedDict(t *testing.T) {
	expectError(t, `let x = #{"a": 1`)
}

func TestParseErrorUnclosedBlockLit(t *testing.T) {
	expectError(t, `let x = { a`)
}

func TestParseErrorMissingClassName(t *testing.T) {
	expectError(t, `class { }`)
}

func TestParseErrorMissingTraitName(t *testing.T) {
	expectError(t, `trait { }`)
}

func TestParseErrorBadClassBody(t *testing.T) {
	expectError(t, `class Foo { 42 }`)
}

func TestParseErrorBadTraitBody(t *testing.T) {
	expectError(t, `trait Foo { 42 }`)
}

func TestParseErrorBadProtocolBody(t *testing.T) {
	expectError(t, `protocol Foo { 42 }`)
}

func TestParseErrorProtocolMethodBody(t *testing.T) {
	expectError(t, `protocol Foo { func bar { return 1 } }`)
}

func TestParseErrorMissingIfConditionParen(t *testing.T) {
	expectError(t, `func test { if x > 0 { return 1 } }`)
}

func TestParseErrorMissingForInKeyword(t *testing.T) {
	expectError(t, `func test { for (x) { } }`)
}

func TestParseErrorMissingMatchSubject(t *testing.T) {
	expectError(t, `func test { match { case 1 => 1 } }`)
}

func TestParseErrorMissingDictColon(t *testing.T) {
	expectError(t, `let x = #{"a" 1}`)
}

func TestParseErrorArrowFuncMissingBody(t *testing.T) {
	expectError(t, `let x = (a, b) =>`)
}

func TestParseErrorUnexpectedTokenInExpr(t *testing.T) {
	expectError(t, `let x = class`)
}

func TestParseErrorWhileMissingParen(t *testing.T) {
	expectError(t, `func test { while x < 10 { } }`)
}

func TestParseErrorWhileMissingCloseParen(t *testing.T) {
	expectError(t, `func test { while (x < 10 { } }`)
}

func TestParseErrorWhileMissingBody(t *testing.T) {
	expectError(t, `func test { while (x < 10) }`)
}

func TestParseErrorForMissingCloseParen(t *testing.T) {
	expectError(t, `func test { for (x in items { } }`)
}

func TestParseErrorForMissingBody(t *testing.T) {
	expectError(t, `func test { for (x in items) }`)
}

func TestParseErrorIfMissingCloseParen(t *testing.T) {
	expectError(t, `func test { if (x > 0 { } }`)
}

func TestParseErrorIfMissingBody(t *testing.T) {
	expectError(t, `func test { if (x > 0) }`)
}

func TestParseErrorMatchMissingCloseParen(t *testing.T) {
	expectError(t, `func test { match (x { } }`)
}

func TestParseErrorMatchMissingBrace(t *testing.T) {
	expectError(t, `func test { match (x) case 1 => 1 }`)
}

func TestParseErrorMatchMissingFatArrow(t *testing.T) {
	expectError(t, `func test { match (x) { case 1 "one" } }`)
}

func TestParseErrorModuleMissingBrace(t *testing.T) {
	expectError(t, `module Foo class Bar { }`)
}

func TestParseErrorImportMissingName(t *testing.T) {
	expectError(t, `import 42`)
}

func TestParseExportExprStmt(t *testing.T) {
	// export wrapping a top-level expression statement is now valid syntax
	// (even if semantically questionable).
	prog := mustParse(t, `export 42`)
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	ed, ok := prog.Decls[0].(*ExportDecl)
	if !ok {
		t.Fatalf("expected *ExportDecl, got %T", prog.Decls[0])
	}
	sd, ok := ed.Inner.(*StmtDecl)
	if !ok {
		t.Fatalf("expected *StmtDecl inner, got %T", ed.Inner)
	}
	if _, ok := sd.Stmt.(*ExprStmt); !ok {
		t.Fatalf("expected *ExprStmt, got %T", sd.Stmt)
	}
}

func TestParseErrorClassMissingBrace(t *testing.T) {
	expectError(t, `class Foo let x: Number`)
}

func TestParseErrorTraitMissingBrace(t *testing.T) {
	expectError(t, `trait Foo func bar { }`)
}

// ---------------------------------------------------------------------------
// Mutation testing survivors
// ---------------------------------------------------------------------------

func TestParseSingleKeywordArgDotSyntax(t *testing.T) {
	// Kills mutant: len(labels) > 0 → len(labels) > 1 in parsePostfix.
	// A single keyword arg via dot syntax must still build a keyword selector.
	prog := mustParse(t, `let x = obj.send(to: addr)`)
	decl := prog.Decls[0].(*LetDecl)
	msg := decl.Value.(*MessageSend)
	if msg.Selector != "send:to:" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "send:to:")
	}
}

func TestParseMatchCasePatternValue(t *testing.T) {
	// Kills mutant: mc.Pattern = pattern removed in parseMatchCase.
	input := `func test {
		match (x) {
			case 42 => "found"
		}
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	es := m.Body[0].(*ExprStmt)
	match := es.Expr.(*MatchExpr)
	if len(match.Cases) != 1 {
		t.Fatalf("expected 1 case, got %d", len(match.Cases))
	}
	pat, ok := match.Cases[0].Pattern.(*IntLit)
	if !ok {
		t.Fatalf("pattern: expected *IntLit, got %T", match.Cases[0].Pattern)
	}
	if pat.Value != 42 {
		t.Errorf("pattern value: got %d, want 42", pat.Value)
	}
}

func TestParseFreestandingEmptyCallThenMore(t *testing.T) {
	// Kills mutant: p.advance() removed when consuming ')' of ident().
	// If ')' isn't consumed, the next statement would fail to parse.
	input := `func test {
		init()
		return 1
	}`
	prog := mustParse(t, input)
	m := prog.Decls[0].(*MethodDecl)
	if len(m.Body) != 2 {
		t.Fatalf("expected 2 stmts, got %d", len(m.Body))
	}
	es := m.Body[0].(*ExprStmt)
	msg := es.Expr.(*MessageSend)
	if msg.Selector != "init" {
		t.Errorf("selector: got %q, want %q", msg.Selector, "init")
	}
	if _, ok := m.Body[1].(*ReturnStmt); !ok {
		t.Fatalf("stmt[1]: expected *ReturnStmt, got %T", m.Body[1])
	}
}

// ---------------------------------------------------------------------------
// String interpolation
// ---------------------------------------------------------------------------

func TestParseInterpolatedString(t *testing.T) {
	prog := mustParse(t, `let x = "Hello, #{name}!"`)
	decl := prog.Decls[0].(*LetDecl)
	interp, ok := decl.Value.(*InterpolatedString)
	if !ok {
		t.Fatalf("expected *InterpolatedString, got %T", decl.Value)
	}
	if len(interp.Parts) != 3 {
		t.Fatalf("expected 3 parts, got %d", len(interp.Parts))
	}
	// Part 0: StringLit "Hello, "
	sl0 := interp.Parts[0].(*StringLit)
	if sl0.Value != "Hello, " {
		t.Errorf("part[0]: got %q, want %q", sl0.Value, "Hello, ")
	}
	// Part 1: Ident "name"
	id := interp.Parts[1].(*Ident)
	if id.Name != "name" {
		t.Errorf("part[1]: got %q, want %q", id.Name, "name")
	}
	// Part 2: StringLit "!"
	sl2 := interp.Parts[2].(*StringLit)
	if sl2.Value != "!" {
		t.Errorf("part[2]: got %q, want %q", sl2.Value, "!")
	}
}

func TestParseInterpolatedStringMultiple(t *testing.T) {
	prog := mustParse(t, `let x = "#{a} and #{b}"`)
	decl := prog.Decls[0].(*LetDecl)
	interp, ok := decl.Value.(*InterpolatedString)
	if !ok {
		t.Fatalf("expected *InterpolatedString, got %T", decl.Value)
	}
	// Parts: StringLit(""), Ident(a), StringLit(" and "), Ident(b), StringLit("")
	if len(interp.Parts) != 5 {
		t.Fatalf("expected 5 parts, got %d", len(interp.Parts))
	}
}

func TestParseInterpolatedStringWithExpr(t *testing.T) {
	prog := mustParse(t, `let x = "sum: #{1 + 2}"`)
	decl := prog.Decls[0].(*LetDecl)
	interp, ok := decl.Value.(*InterpolatedString)
	if !ok {
		t.Fatalf("expected *InterpolatedString, got %T", decl.Value)
	}
	if len(interp.Parts) != 3 {
		t.Fatalf("expected 3 parts, got %d", len(interp.Parts))
	}
	// Part 1 should be a BinaryExpr
	if _, ok := interp.Parts[1].(*BinaryExpr); !ok {
		t.Errorf("part[1]: expected *BinaryExpr, got %T", interp.Parts[1])
	}
}

func TestParsePlainStringUnchanged(t *testing.T) {
	prog := mustParse(t, `let x = "plain"`)
	decl := prog.Decls[0].(*LetDecl)
	sl, ok := decl.Value.(*StringLit)
	if !ok {
		t.Fatalf("expected *StringLit for plain string, got %T", decl.Value)
	}
	if sl.Value != "plain" {
		t.Errorf("got %q, want %q", sl.Value, "plain")
	}
}

func TestParseEscapedHashInString(t *testing.T) {
	prog := mustParse(t, `let x = "\#{escaped}"`)
	decl := prog.Decls[0].(*LetDecl)
	sl, ok := decl.Value.(*StringLit)
	if !ok {
		t.Fatalf("expected *StringLit for escaped hash, got %T", decl.Value)
	}
	if sl.Value != "#{escaped}" {
		t.Errorf("got %q, want %q", sl.Value, "#{escaped}")
	}
}

// ---------------------------------------------------------------------------
// Require declaration
// ---------------------------------------------------------------------------

func TestParseRequireDecl(t *testing.T) {
	prog := mustParse(t, `require "lib/utils.nt"`)
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	decl, ok := prog.Decls[0].(*RequireDecl)
	if !ok {
		t.Fatalf("expected *RequireDecl, got %T", prog.Decls[0])
	}
	if decl.Path != "lib/utils.nt" {
		t.Errorf("path: got %q, want %q", decl.Path, "lib/utils.nt")
	}
	if decl.DeclPos.Line != 1 {
		t.Errorf("pos line: got %d, want 1", decl.DeclPos.Line)
	}
}

func TestParseRequireNonString(t *testing.T) {
	expectError(t, `require lib/utils.nt`)
}

func TestParseImportFrom(t *testing.T) {
	tokens, err := lexer.Tokenize(`import Geometry.Point from "geometry.nt"`)
	if err != nil {
		t.Fatal(err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	ifd, ok := prog.Decls[0].(*ImportFromDecl)
	if !ok {
		t.Fatalf("expected *ImportFromDecl, got %T", prog.Decls[0])
	}
	if len(ifd.Names) != 1 || ifd.Names[0] != "Geometry.Point" {
		t.Errorf("names: got %v", ifd.Names)
	}
	if ifd.Path != "geometry.nt" {
		t.Errorf("path: got %q", ifd.Path)
	}
}

func TestParseImportFromGroup(t *testing.T) {
	tokens, err := lexer.Tokenize(`import { Math.floor, Math.ceil } from "math.nt"`)
	if err != nil {
		t.Fatal(err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	ifd, ok := prog.Decls[0].(*ImportFromDecl)
	if !ok {
		t.Fatalf("expected *ImportFromDecl, got %T", prog.Decls[0])
	}
	if len(ifd.Names) != 2 {
		t.Fatalf("expected 2 names, got %d", len(ifd.Names))
	}
	if ifd.Names[0] != "Math.floor" || ifd.Names[1] != "Math.ceil" {
		t.Errorf("names: got %v", ifd.Names)
	}
	if ifd.Path != "math.nt" {
		t.Errorf("path: got %q", ifd.Path)
	}
}

func TestParseImportStillWorks(t *testing.T) {
	tokens, err := lexer.Tokenize(`import Geometry.Point`)
	if err != nil {
		t.Fatal(err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	_, ok := prog.Decls[0].(*ImportDecl)
	if !ok {
		t.Fatalf("expected *ImportDecl for regular import, got %T", prog.Decls[0])
	}
}

// ---------------------------------------------------------------------------
// Multi-error collection and recovery
// ---------------------------------------------------------------------------

func TestMultipleTopLevelErrors(t *testing.T) {
	input := `let = 1
let y = 2
let = 3
let z = 4
`
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(errs), errs)
	}
	if len(prog.Decls) != 2 {
		t.Fatalf("expected 2 valid decls, got %d", len(prog.Decls))
	}
}

func TestErrorInMethodBodyDoesNotKillClass(t *testing.T) {
	input := `class Foo {
	func bar() {
		let = bad
	}
	func baz() {
		let x = 1
	}
}
`
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) == 0 {
		t.Fatal("expected at least one error")
	}
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl (the class), got %d", len(prog.Decls))
	}
}

func TestErrorCapAt10(t *testing.T) {
	input := ""
	for range 15 {
		input += "let = bad\n"
	}
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	_, errs := Parse(tokens)
	if len(errs) != 10 {
		t.Fatalf("expected 10 errors (cap), got %d", len(errs))
	}
}

// TestSubscriptErrors covers the two error paths in subscript parsing:
// a malformed expression inside [ ] and a missing ].
func TestSubscriptErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"bad_index_expression", "let r = arr[@]"},
		{"missing_closing_bracket", "let r = arr[1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := lexer.Tokenize(tc.input)
			if err != nil {
				// Lexer may reject some inputs; treat that as a pass here,
				// the point is that the parser never panics.
				return
			}
			_, errs := Parse(tokens)
			if len(errs) == 0 {
				t.Fatalf("expected parse error for %q, got none", tc.input)
			}
		})
	}
}

// TestModuleBodyErrorCap exercises the errTooManyErrors propagation
// inside parseModuleDecl (parser.go:814-818): a module body with 11+
// syntax errors must bail early.
func TestModuleBodyErrorCap(t *testing.T) {
	var body string
	for range 15 {
		body += "let = bad\n"
	}
	input := "module Broken {\n" + body + "}\n"
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	_, errs := Parse(tokens)
	if len(errs) != 10 {
		t.Errorf("expected error cap at 10, got %d", len(errs))
	}
}

// TestActorBodyErrorCap, TestClassBodyErrorCap, TestTraitBodyErrorCap,
// TestProtocolBodyErrorCap together cover the errTooManyErrors returns
// from each body-parsing helper in parser.go (lines ~353, 640, 731, 785).
func TestDeclBodyErrorCap(t *testing.T) {
	var body string
	for range 15 {
		body += "@@@\n"
	}
	cases := []struct {
		name    string
		wrapper string
	}{
		{"actor_body", "actor Broken {\n" + body + "}\n"},
		{"class_body", "class Broken {\n" + body + "}\n"},
		{"trait_body", "trait Broken {\n" + body + "}\n"},
		{"protocol_body", "protocol Broken {\n" + body + "}\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := lexer.Tokenize(tc.wrapper)
			if err != nil {
				// Lexer may error on '@'; fall back to using bad code the
				// lexer accepts.
				var altBody string
				for range 15 {
					altBody += "let = bad\n"
				}
				alt := strings.Replace(tc.wrapper, body, altBody, 1)
				tokens, err = lexer.Tokenize(alt)
				if err != nil {
					t.Fatalf("lexer error: %v", err)
				}
			}
			_, errs := Parse(tokens)
			if len(errs) > 10 {
				t.Errorf("expected cap <= 10 errors, got %d", len(errs))
			}
			if len(errs) == 0 {
				t.Errorf("expected at least one parse error, got none")
			}
		})
	}
}

func TestSyncDoesNotEatValidCode(t *testing.T) {
	input := `let = bad
func greet() {
	println("hello")
}
`
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(errs), errs)
	}
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 valid decl, got %d", len(prog.Decls))
	}
	_, ok := prog.Decls[0].(*MethodDecl)
	if !ok {
		t.Fatalf("expected *MethodDecl, got %T", prog.Decls[0])
	}
}
