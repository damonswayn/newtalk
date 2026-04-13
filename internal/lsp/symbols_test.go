package lsp

import (
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

func mustTokenizeAndParse(t *testing.T, src string) (*parser.Program, []lexer.Token) {
	t.Helper()
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error: %v", errs[0])
	}
	return prog, tokens
}

func findSymbol(fs *FileSymbols, name, kind string) *Symbol {
	for i := range fs.Symbols {
		s := &fs.Symbols[i]
		if s.Name == name && s.Kind == kind {
			return s
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// BuildSymbols tests
// ---------------------------------------------------------------------------

func TestBuildSymbols_ClassWithMethods(t *testing.T) {
	src := `
class Point {
    var x
    var y
    class func new(x, y) { }
    func init(x, y) { }
    func distance(other) { }
}
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	cls := findSymbol(fs, "Point", "class")
	if cls == nil {
		t.Fatal("expected class symbol 'Point'")
	}
	if cls.Signature != "class Point" {
		t.Errorf("class signature: got %q, want %q", cls.Signature, "class Point")
	}

	newMethod := findSymbol(fs, "new", "classMethod")
	if newMethod == nil {
		t.Fatal("expected class method symbol 'new'")
	}
	if newMethod.Owner != "Point" {
		t.Errorf("new owner: got %q, want %q", newMethod.Owner, "Point")
	}
	if newMethod.Signature != "class func new(x, y)" {
		t.Errorf("new signature: got %q, want %q", newMethod.Signature, "class func new(x, y)")
	}

	init := findSymbol(fs, "init", "method")
	if init == nil {
		t.Fatal("expected method symbol 'init'")
	}
	if init.Owner != "Point" {
		t.Errorf("init owner: got %q, want %q", init.Owner, "Point")
	}
	if init.Signature != "func init(x, y)" {
		t.Errorf("init signature: got %q, want %q", init.Signature, "func init(x, y)")
	}

	dist := findSymbol(fs, "distance", "method")
	if dist == nil {
		t.Fatal("expected method symbol 'distance'")
	}
	if dist.Owner != "Point" {
		t.Errorf("distance owner: got %q, want %q", dist.Owner, "Point")
	}
}

func TestBuildSymbols_ClassWithSuperclassAndTrait(t *testing.T) {
	src := `
trait Printable {
    func print() { }
}
class Shape : Printable {
    func area() { }
}
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	shape := findSymbol(fs, "Shape", "class")
	if shape == nil {
		t.Fatal("expected class symbol 'Shape'")
	}
	if shape.Signature != "class Shape : Printable" {
		t.Errorf("shape signature: got %q, want %q", shape.Signature, "class Shape : Printable")
	}
}

func TestBuildSymbols_TopLevelFunc(t *testing.T) {
	src := `func greet(name) { }`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	sym := findSymbol(fs, "greet", "func")
	if sym == nil {
		t.Fatal("expected func symbol 'greet'")
	}
	if sym.Signature != "func greet(name)" {
		t.Errorf("signature: got %q, want %q", sym.Signature, "func greet(name)")
	}
	if sym.Owner != "" {
		t.Errorf("owner: got %q, want empty", sym.Owner)
	}
}

func TestBuildSymbols_LetVar(t *testing.T) {
	src := `
let pi = 3
var count = 0
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	pi := findSymbol(fs, "pi", "let")
	if pi == nil {
		t.Fatal("expected let symbol 'pi'")
	}
	if pi.Signature != "let pi" {
		t.Errorf("pi signature: got %q, want %q", pi.Signature, "let pi")
	}

	count := findSymbol(fs, "count", "var")
	if count == nil {
		t.Fatal("expected var symbol 'count'")
	}
	if count.Signature != "var count" {
		t.Errorf("count signature: got %q, want %q", count.Signature, "var count")
	}
}

func TestBuildSymbols_Actor(t *testing.T) {
	src := `
actor Counter {
    var n
    func increment() { }
    func get() { }
}
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	act := findSymbol(fs, "Counter", "actor")
	if act == nil {
		t.Fatal("expected actor symbol 'Counter'")
	}
	if act.Signature != "actor Counter" {
		t.Errorf("actor signature: got %q, want %q", act.Signature, "actor Counter")
	}

	inc := findSymbol(fs, "increment", "method")
	if inc == nil {
		t.Fatal("expected method 'increment'")
	}
	if inc.Owner != "Counter" {
		t.Errorf("increment owner: got %q, want %q", inc.Owner, "Counter")
	}
}

func TestBuildSymbols_Trait(t *testing.T) {
	src := `
trait Serializable {
    func serialize() { }
    func deserialize(data) { }
}
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	tr := findSymbol(fs, "Serializable", "trait")
	if tr == nil {
		t.Fatal("expected trait symbol 'Serializable'")
	}

	ser := findSymbol(fs, "serialize", "method")
	if ser == nil {
		t.Fatal("expected method 'serialize'")
	}
	if ser.Owner != "Serializable" {
		t.Errorf("serialize owner: got %q, want %q", ser.Owner, "Serializable")
	}
}

func TestBuildSymbols_ProtocolAndImplements(t *testing.T) {
	src := `
	protocol Printable {
	    func toString() -> String
	}
	class Pair implements Printable {
	    func toString() -> String { }
	}
	`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	proto := findSymbol(fs, "Printable", "protocol")
	if proto == nil {
		t.Fatal("expected protocol symbol 'Printable'")
	}
	if proto.Signature != "protocol Printable" {
		t.Errorf("protocol signature: got %q, want %q", proto.Signature, "protocol Printable")
	}

	pair := findSymbol(fs, "Pair", "class")
	if pair == nil {
		t.Fatal("expected class symbol 'Pair'")
	}
	if pair.Signature != "class Pair implements Printable" {
		t.Errorf("class signature: got %q, want %q", pair.Signature, "class Pair implements Printable")
	}
}

func TestBuildSymbols_ProtocolInheritance(t *testing.T) {
	src := `
	protocol PrettyPrintable : Printable + Formattable {
	    func prettyPrint() -> String
	}
	`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	proto := findSymbol(fs, "PrettyPrintable", "protocol")
	if proto == nil {
		t.Fatal("expected protocol symbol 'PrettyPrintable'")
	}
	if proto.Signature != "protocol PrettyPrintable : Printable, Formattable" {
		t.Errorf("protocol signature: got %q, want %q", proto.Signature, "protocol PrettyPrintable : Printable, Formattable")
	}
}

func TestBuildSymbols_Module(t *testing.T) {
	src := `
module Math {
    let pi = 3
    func sqrt(n) { }
}
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	mod := findSymbol(fs, "Math", "module")
	if mod == nil {
		t.Fatal("expected module symbol 'Math'")
	}

	piSym := findSymbol(fs, "pi", "let")
	if piSym == nil {
		t.Fatal("expected let 'pi' inside module")
	}
	if piSym.Owner != "Math" {
		t.Errorf("pi owner: got %q, want %q", piSym.Owner, "Math")
	}

	sqrtSym := findSymbol(fs, "sqrt", "func")
	if sqrtSym == nil {
		t.Fatal("expected func 'sqrt' inside module")
	}
	if sqrtSym.Owner != "Math" {
		t.Errorf("sqrt owner: got %q, want %q", sqrtSym.Owner, "Math")
	}
}

func TestBuildSymbols_Export(t *testing.T) {
	src := `export func add(a, b) { }`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	sym := findSymbol(fs, "add", "func")
	if sym == nil {
		t.Fatal("expected func symbol 'add' unwrapped from export")
	}
}

func TestBuildSymbols_ByName(t *testing.T) {
	src := `
func foo() { }
class Foo {
    func bar() { }
}
`
	prog, _ := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	foos := fs.ByName["foo"]
	if len(foos) != 1 {
		t.Fatalf("ByName[foo]: got %d entries, want 1", len(foos))
	}
	bars := fs.ByName["bar"]
	if len(bars) != 1 {
		t.Fatalf("ByName[bar]: got %d entries, want 1", len(bars))
	}
}

// ---------------------------------------------------------------------------
// FindTokenAt tests
// ---------------------------------------------------------------------------

func TestFindTokenAt_Found(t *testing.T) {
	src := `let x = 42`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}

	tok := FindTokenAt(tokens, 1, 5)
	if tok == nil {
		t.Fatal("expected a token at 1:5")
	}
	if tok.Literal != "x" {
		t.Errorf("token literal: got %q, want %q", tok.Literal, "x")
	}
}

func TestFindTokenAt_NotFound(t *testing.T) {
	src := `let x = 42`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}

	tok := FindTokenAt(tokens, 99, 1)
	if tok != nil {
		t.Errorf("expected nil for out-of-range position, got %v", tok)
	}
}

func TestFindTokenAt_MultiChar(t *testing.T) {
	src := `func greet() { }`
	tokens, err := lexer.Tokenize(src)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}

	// "greet" starts at column 6, length 5 — columns 6..10 should all hit it.
	for col := 6; col <= 10; col++ {
		tok := FindTokenAt(tokens, 1, col)
		if tok == nil {
			t.Fatalf("col %d: expected token, got nil", col)
		}
		if tok.Literal != "greet" {
			t.Errorf("col %d: got %q, want %q", col, tok.Literal, "greet")
		}
	}

	// Column 11 is past the end.
	tok := FindTokenAt(tokens, 1, 11)
	if tok != nil && tok.Literal == "greet" {
		t.Errorf("col 11 should not match 'greet'")
	}
}

// ---------------------------------------------------------------------------
// FindSymbolAt tests
// ---------------------------------------------------------------------------

func TestFindSymbolAt_Found(t *testing.T) {
	src := `func greet(name) { }`
	prog, tokens := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	// "greet" starts at column 6.
	sym := FindSymbolAt(tokens, fs, 1, 6)
	if sym == nil {
		t.Fatal("expected symbol at 1:6")
	}
	if sym.Name != "greet" {
		t.Errorf("symbol name: got %q, want %q", sym.Name, "greet")
	}
	if sym.Kind != "func" {
		t.Errorf("symbol kind: got %q, want %q", sym.Kind, "func")
	}
}

func TestFindSymbolAt_NotFound(t *testing.T) {
	src := `func greet(name) { }`
	prog, tokens := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	sym := FindSymbolAt(tokens, fs, 99, 1)
	if sym != nil {
		t.Errorf("expected nil for unknown position, got %v", sym)
	}
}

func TestFindSymbolAt_PrefersNearestAbove(t *testing.T) {
	src := `
func foo() { }
let x = 1
func foo(a) { }
`
	prog, tokens := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	// Find "foo" at the second definition (line 4).
	// When cursor is on line 4, the nearest definition at or above is the one on line 4 itself.
	var line4Col int
	for _, tok := range tokens {
		if tok.Literal == "foo" && tok.Pos.Line == 4 {
			line4Col = tok.Pos.Column
			break
		}
	}
	if line4Col == 0 {
		t.Fatal("could not locate second 'foo' token")
	}

	sym := FindSymbolAt(tokens, fs, 4, line4Col)
	if sym == nil {
		t.Fatal("expected a symbol")
	}
	// Should resolve to the foo defined on line 4.
	if sym.Pos.Line != 4 {
		t.Errorf("expected definition on line 4, got line %d", sym.Pos.Line)
	}
}

func TestFindMemberAccessAt_AfterDot(t *testing.T) {
	src := `let x = Math.ab`
	_, tokens := mustTokenizeAndParse(t, src)

	access := FindMemberAccessAt(tokens, 1, 16)
	if access == nil {
		t.Fatal("expected member access")
	}
	if access.Receiver != "Math" {
		t.Fatalf("receiver: got %q, want %q", access.Receiver, "Math")
	}
	if access.Member != "ab" {
		t.Fatalf("member: got %q, want %q", access.Member, "ab")
	}
	if access.Prefix != "ab" {
		t.Fatalf("prefix: got %q, want %q", access.Prefix, "ab")
	}
}

func TestFindMemberSymbolAt_ClassMethod(t *testing.T) {
	src := `
class Point {
    class func new(x, y) { }
}
let point = Point.new(1, 2)
`
	prog, tokens := mustTokenizeAndParse(t, src)
	fs := BuildSymbols(prog)

	var line, col int
	for _, tok := range tokens {
		if tok.Literal == "new" && tok.Pos.Line == 5 {
			line = tok.Pos.Line
			col = tok.Pos.Column
			break
		}
	}
	if line == 0 {
		t.Fatal("could not locate selector token")
	}

	sym := FindMemberSymbolAt(tokens, fs, line, col)
	if sym == nil {
		t.Fatal("expected class method symbol")
	}
	if sym.Kind != "classMethod" {
		t.Fatalf("kind: got %q, want %q", sym.Kind, "classMethod")
	}
	if sym.Owner != "Point" {
		t.Fatalf("owner: got %q, want %q", sym.Owner, "Point")
	}
}

// ---------------------------------------------------------------------------
// FindIdentifierOccurrences tests
// ---------------------------------------------------------------------------

func TestFindIdentifierOccurrences(t *testing.T) {
	tokens, err := lexer.Tokenize(`let x = 1
let y = x + 2
println(x)`)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}
	locs := FindIdentifierOccurrences(tokens, "x")
	if len(locs) != 3 {
		t.Fatalf("expected 3 occurrences of x, got %d", len(locs))
	}
}

func TestFindIdentifierOccurrencesNoMatch(t *testing.T) {
	tokens, err := lexer.Tokenize(`let x = 1`)
	if err != nil {
		t.Fatalf("lex error: %v", err)
	}
	locs := FindIdentifierOccurrences(tokens, "y")
	if len(locs) != 0 {
		t.Fatalf("expected 0 occurrences of y, got %d", len(locs))
	}
}
