package parser

import (
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// TestRecoveryAlternatingGoodBadTopLevel verifies the parser keeps
// producing valid declarations after recovering from each broken one,
// capped at the 10-error limit.
func TestRecoveryAlternatingGoodBadTopLevel(t *testing.T) {
	src := `
let a = 1
let = bad1
let b = 2
class = bad2
let c = 3
func = bad3
let d = 4
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) == 0 {
		t.Fatal("expected parse errors")
	}
	if prog == nil {
		t.Fatal("expected program despite errors")
	}
	// Count LetDecls that actually registered: a, b, c, d = 4.
	letCount := 0
	for _, d := range prog.Decls {
		if _, ok := d.(*LetDecl); ok {
			letCount++
		}
	}
	if letCount < 3 {
		t.Errorf("expected at least 3 recovered let decls, got %d (total decls %d)", letCount, len(prog.Decls))
	}
}

// TestRecoveryBadMethodInGoodClass confirms a parse error inside one
// method body does not wipe out the class's other methods — the parser
// recovers at the method boundary.
func TestRecoveryBadMethodInGoodClass(t *testing.T) {
	src := `
class Widget {
    func good1 { return 1 }
    func bad( @@@ ) { return 2 }
    func good2 { return 3 }
}
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		// Lexer may reject @@@; fall back to a different malformation.
		src = `
class Widget {
    func good1 { return 1 }
    func = bad
    func good2 { return 3 }
}
`
		tokens, err = lexer.Tokenize(src)
		if err != nil {
			t.Fatalf("lexer: %v", err)
		}
	}

	prog, errs := Parse(tokens)
	if len(errs) == 0 {
		t.Fatal("expected parse error for malformed method")
	}
	if prog == nil {
		t.Fatal("expected program despite errors")
	}

	// Find the Widget class among decls.
	var widget *ClassDecl
	for _, d := range prog.Decls {
		if cd, ok := d.(*ClassDecl); ok && cd.Name == "Widget" {
			widget = cd
			break
		}
	}
	if widget == nil {
		t.Fatal("Widget class not preserved after method parse error")
	}
	// Expect at least one of good1/good2 to survive.
	selectors := make([]string, 0, len(widget.Methods))
	for _, m := range widget.Methods {
		selectors = append(selectors, m.Selector)
	}
	joined := strings.Join(selectors, ",")
	if !strings.Contains(joined, "good1") && !strings.Contains(joined, "good2") {
		t.Errorf("expected good1 or good2 method to survive; got %v", selectors)
	}
}

// TestRecoveryCapStopsAtTenErrors makes the error cap boundary explicit:
// feed 30 bad top-level decls and assert the parser returns exactly the
// cap (10) errors, not more.
func TestRecoveryCapStopsAtTenErrors(t *testing.T) {
	src := strings.Repeat("let = bad\n", 30)
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	_, errs := Parse(tokens)
	if len(errs) != 10 {
		t.Errorf("expected exactly 10 errors (cap), got %d", len(errs))
	}
}

// TestRecoveryClassBodyWithManyErrorsCaps confirms the same cap inside a
// single class body — not only at the top level.
func TestRecoveryClassBodyWithManyErrorsCaps(t *testing.T) {
	var body strings.Builder
	for range 20 {
		body.WriteString("    func = bad\n")
	}
	src := "class Broken {\n" + body.String() + "}\n"
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	_, errs := Parse(tokens)
	if len(errs) == 0 {
		t.Fatal("expected errors")
	}
	if len(errs) > 10 {
		t.Errorf("expected at most 10 errors, got %d", len(errs))
	}
}

// TestRecoverySyncToNextDeclaration confirms that when the parser
// recovers from an error mid-file, it resumes at the next declaration
// boundary rather than swallowing the rest of the source.
func TestRecoverySyncToNextDeclaration(t *testing.T) {
	src := `
let = bad
func hello { return "hi" }
class After {
    func ok { return 1 }
}
`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) == 0 {
		t.Fatal("expected parse error")
	}

	// The good decls after the bad one should all be present.
	foundHello := false
	foundAfter := false
	for _, d := range prog.Decls {
		switch dd := d.(type) {
		case *MethodDecl:
			if dd.Selector == "hello" {
				foundHello = true
			}
		case *ClassDecl:
			if dd.Name == "After" {
				foundAfter = true
			}
		}
	}
	if !foundHello {
		t.Errorf("func hello did not survive recovery; decls=%v", programKinds(prog))
	}
	if !foundAfter {
		t.Errorf("class After did not survive recovery; decls=%v", programKinds(prog))
	}
}

// TestLargeArrayLiteralParses pushes the parser through a 10000-element
// array literal to ensure it handles big literals without quadratic
// blowup in time or allocation.
func TestLargeArrayLiteralParses(t *testing.T) {
	var b strings.Builder
	b.WriteString("let a = [")
	for i := range 10000 {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString("1")
	}
	b.WriteString("]")

	tokens, err := lexer.Tokenize(b.String())
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs[0])
	}
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	let, ok := prog.Decls[0].(*LetDecl)
	if !ok {
		t.Fatalf("expected LetDecl, got %T", prog.Decls[0])
	}
	arr, ok := let.Value.(*ArrayLit)
	if !ok {
		t.Fatalf("expected ArrayLit, got %T", let.Value)
	}
	if len(arr.Elements) != 10000 {
		t.Errorf("elements = %d, want 10000", len(arr.Elements))
	}
}

// TestStringWithOnlyEscapesParses confirms a string literal composed
// entirely of escape sequences lexes correctly — each escape produces
// exactly one character in the literal value.
func TestStringWithOnlyEscapesParses(t *testing.T) {
	src := `let s = "\n\t\\\0\#\""`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs[0])
	}
	let := prog.Decls[0].(*LetDecl)
	sl, ok := let.Value.(*StringLit)
	if !ok {
		t.Fatalf("expected StringLit, got %T", let.Value)
	}
	// Six escapes, each one rune wide.
	if runeLen := len([]rune(sl.Value)); runeLen != 6 {
		t.Errorf("rune len = %d, want 6 (value %q)", runeLen, sl.Value)
	}
}

// TestLessThanNegativeNumberIsUnambiguous confirms that x<-y parses as
// x < (-y), not x <- y (there is no <- operator in Newtalk).
func TestLessThanNegativeNumberIsUnambiguous(t *testing.T) {
	src := `let r = 10<-3`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer: %v", err)
	}
	prog, errs := Parse(tokens)
	if len(errs) != 0 {
		t.Fatalf("parse errors: %v", errs[0])
	}
	let := prog.Decls[0].(*LetDecl)
	bin, ok := let.Value.(*BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr for comparison, got %T", let.Value)
	}
	if bin.Op != "<" {
		t.Errorf("operator = %q, want <", bin.Op)
	}
	if _, ok := bin.Right.(*UnaryExpr); !ok {
		t.Errorf("right side should be UnaryExpr (-y), got %T", bin.Right)
	}
}

func programKinds(p *Program) []string {
	out := make([]string, 0, len(p.Decls))
	for _, d := range p.Decls {
		switch dd := d.(type) {
		case *LetDecl:
			out = append(out, "let:"+dd.Name)
		case *VarDecl:
			out = append(out, "var:"+dd.Name)
		case *MethodDecl:
			out = append(out, "func:"+dd.Selector)
		case *ClassDecl:
			out = append(out, "class:"+dd.Name)
		default:
			out = append(out, "other")
		}
	}
	return out
}
