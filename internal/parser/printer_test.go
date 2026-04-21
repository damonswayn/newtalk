package parser

import (
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// parseExprFrom parses "let _x = <source>" and returns the expression value.
func parseExprFrom(t *testing.T, source string) Expr {
	t.Helper()
	input := "let _x = " + source
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error for %q: %v", source, err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error for %q: %v", source, errs[0])
	}
	if len(prog.Decls) != 1 {
		t.Fatalf("expected 1 decl, got %d", len(prog.Decls))
	}
	ld, ok := prog.Decls[0].(*LetDecl)
	if !ok {
		t.Fatalf("expected *LetDecl, got %T", prog.Decls[0])
	}
	return ld.Value
}

// reparseExpr parses the printed expression back and verifies it does not error.
func reparseExpr(t *testing.T, printed string) {
	t.Helper()
	input := "let _x = " + printed
	tokens, err := lexer.Tokenize(input)
	if err != nil {
		t.Fatalf("lexer error on reprinted %q: %v", printed, err)
	}
	_, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error on reprinted %q: %v", printed, errs[0])
	}
}

func TestPrinterExprRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"integer", "42"},
		{"negative_integer", "-1"},
		{"float", "3.14"},
		{"float_no_frac", "10.0"},
		{"string_simple", `"hello"`},
		{"string_escape_newline", `"line\none"`},
		{"string_escape_tab", `"col\tone"`},
		{"string_escape_backslash", `"back\\slash"`},
		{"string_escape_quote", `"say \"hi\""`},
		{"string_escape_null", `"null\0byte"`},
		{"string_escape_hash", `"no\#interp"`},
		{"bool_true", "true"},
		{"bool_false", "false"},
		{"nil", "nil"},
		{"symbol", ":ok"},
		{"symbol_longer", ":fooBar"},
		{"ident", "x"},
		{"self", "self"},
		{"paren", "(42)"},
		{"unary_neg", "-x"},
		{"unary_not", "!done"},
		{"binary_add", "a + b"},
		{"binary_sub", "a - b"},
		{"binary_mul", "a * b"},
		{"binary_div", "a / b"},
		{"binary_mod", "a % b"},
		{"binary_eq", "a == b"},
		{"binary_neq", "a != b"},
		{"binary_lt", "a < b"},
		{"binary_gt", "a > b"},
		{"binary_lte", "a <= b"},
		{"binary_gte", "a >= b"},
		{"binary_concat", "a ++ b"},
		{"binary_and", "a && b"},
		{"binary_or", "a || b"},
		{"array_empty", "[]"},
		{"array_elems", "[1, 2, 3]"},
		{"dict_empty", "#{}"},
		{"dict_elems", `#{"a": 1, "b": 2}`},
		{"range", "1..10"},
		{"subscript", "arr[0]"},
		{"message_unary", "obj.length"},
		{"message_with_args", "obj.add(1, 2)"},
		{"cascade", "obj.push(1); push(2); length"},
		{"message_no_receiver", "println(42)"},
		{"message_no_receiver_no_args", "println()"},
		{"block_no_params", "{ return 1 }"},
		{"block_with_params", "(x, y) => { return x + y }"},
		{"block_empty_params", "() => { return 42 }"},
		{"spawn", "spawn foo()"},
		{"await", "await f"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr := parseExprFrom(t, tc.source)
			printed := PrintExpr(expr)
			reparseExpr(t, printed)
		})
	}
}

func TestPrinterInterpolatedStringRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"simple_interp", `"hello #{name}!"`},
		{"multi_interp", `"#{a} and #{b}"`},
		{"expr_interp", `"sum is #{a + b}"`},
		{"escaped_hash_brace", `"escaped: \#{name}"`},
		{"mixed_escaped_and_live", `"\#{template} becomes #{name}"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr := parseExprFrom(t, tc.source)
			printed := PrintExpr(expr)
			reparseExpr(t, printed)
			// Round-trip idempotence: printing twice must produce the same text.
			expr2 := parseExprFrom(t, printed)
			printed2 := PrintExpr(expr2)
			if printed != printed2 {
				t.Errorf("not idempotent: first=%q second=%q", printed, printed2)
			}
		})
	}
}

func TestPrinterMatchExprRoundTrip(t *testing.T) {
	source := `match (x) { case 1 => { "one" } case 2 => { "two" } }`
	expr := parseExprFrom(t, source)
	printed := PrintExpr(expr)
	reparseExpr(t, printed)
}

func TestPrinterMatchExprWithElse(t *testing.T) {
	source := `match (x) { case 1 => { "one" } else => { "other" } }`
	expr := parseExprFrom(t, source)
	printed := PrintExpr(expr)
	reparseExpr(t, printed)
}

func TestPrinterMatchExprWithBinding(t *testing.T) {
	source := `match (x) { case let s: String => { s } }`
	expr := parseExprFrom(t, source)
	printed := PrintExpr(expr)
	reparseExpr(t, printed)
}

// parseDeclFrom wraps source in a full program and returns the first declaration.
func parseDeclFrom(t *testing.T, source string) Decl {
	t.Helper()
	tokens, err := lexer.Tokenize(source)
	if err != nil {
		t.Fatalf("lexer error for %q: %v", source, err)
	}
	prog, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error for %q: %v", source, errs[0])
	}
	if len(prog.Decls) < 1 {
		t.Fatalf("expected at least 1 decl, got %d", len(prog.Decls))
	}
	return prog.Decls[0]
}

func reparseDeclSource(t *testing.T, printed string) {
	t.Helper()
	tokens, err := lexer.Tokenize(printed)
	if err != nil {
		t.Fatalf("lexer error on reprinted %q: %v", printed, err)
	}
	_, errs := Parse(tokens)
	if len(errs) > 0 {
		t.Fatalf("parser error on reprinted %q: %v", printed, errs[0])
	}
}

func TestPrinterMethodRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"simple_return", "class __T__ { func foo() { return 42 } }"},
		{"with_params", "class __T__ { func bar(x, y) { return x + y } }"},
		{"if_else", "class __T__ { func baz() { if (true) { return 1 } else { return 2 } } }"},
		{"while_loop", "class __T__ { func run() { while (x > 0) { x = x - 1 } } }"},
		{"for_loop", "class __T__ { func each() { for (i in items) { println(i) } } }"},
		{"class_func", "class __T__ { class func create() { return 1 } }"},
		{"try_catch", "class __T__ { func safe() { try { risky() } catch (e) { println(e) } } }"},
		{"try_catch_finally", "class __T__ { func safe() { try { risky() } catch (e) { println(e) } finally { cleanup() } } }"},
		{"throw", "class __T__ { func fail() { throw \"error\" } }"},
		{"assignment", "class __T__ { func set() { x = 42 } }"},
		{"return_bare", "class __T__ { func noop() { return } }"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decl := parseDeclFrom(t, tc.source)
			cd, ok := decl.(*ClassDecl)
			if !ok {
				t.Fatalf("expected *ClassDecl, got %T", decl)
			}
			if len(cd.Methods) < 1 {
				t.Fatalf("expected at least 1 method, got %d", len(cd.Methods))
			}
			md := cd.Methods[0]
			printed := PrintMethodDecl(&md)

			// Re-parse by wrapping back in a class
			wrapper := "class __T__ { " + printed + " }"
			reparseDeclSource(t, wrapper)
		})
	}
}

func TestPrinterDeclRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"let_decl", `let x = 42`},
		{"let_typed", `let x: Number = 42`},
		{"var_decl", `var y = "hello"`},
		{"var_typed", `var y: String = "hello"`},
		{"func_decl", `func add(a, b) { return a + b }`},
		{"import_simple", `import Foo`},
		{"import_dotted", `import Foo.Bar.Baz`},
		{"require_decl", `require "path/to/file.nt"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decl := parseDeclFrom(t, tc.source)
			printed := PrintDecl(decl)
			reparseDeclSource(t, printed)
		})
	}
}

func TestPrintProgramStatementSpacing(t *testing.T) {
	consecutiveStmts := &Program{
		Decls: []Decl{
			&StmtDecl{
				Stmt:    &ExprStmt{Expr: &Ident{Name: "first"}},
				DeclPos: lexer.Position{Line: 1, Column: 1},
			},
			&StmtDecl{
				Stmt:    &ExprStmt{Expr: &Ident{Name: "second"}},
				DeclPos: lexer.Position{Line: 2, Column: 1},
			},
		},
	}
	if got := PrintProgram(consecutiveStmts); got != "first\nsecond" {
		t.Fatalf("consecutive stmt decls: got %q, want %q", got, "first\nsecond")
	}

	mixedDecls := &Program{
		Decls: []Decl{
			&StmtDecl{
				Stmt:    &ExprStmt{Expr: &Ident{Name: "first"}},
				DeclPos: lexer.Position{Line: 1, Column: 1},
			},
			&LetDecl{
				Name:    "x",
				Value:   &IntLit{Value: 1},
				DeclPos: lexer.Position{Line: 2, Column: 1},
			},
		},
	}
	if got := PrintProgram(mixedDecls); got != "first\nlet x = 1" {
		t.Fatalf("mixed decl spacing: got %q, want %q", got, "first\nlet x = 1")
	}
}

func TestPrinterClassDeclRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"simple_class", `class Point { let x let y func getX() { return self.x } }`},
		{"class_with_super", `class Dog : Animal { func speak() { return "woof" } }`},
		{"class_with_traits", `class Dog : Animal + Serializable { func speak() { return "woof" } }`},
		{"class_with_protocols", `class Dog : Animal + Serializable implements Printable + Hashable { func speak() { return "woof" } }`},
		{"class_func_method", `class Foo { class func create() { return 1 } }`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decl := parseDeclFrom(t, tc.source)
			printed := PrintDecl(decl)
			reparseDeclSource(t, printed)
		})
	}
}

func TestPrinterTraitDeclRoundTrip(t *testing.T) {
	source := `trait Printable { require func toString() func print() { println(self.toString()) } }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterProtocolDeclRoundTrip(t *testing.T) {
	source := `protocol Printable { func toString() -> String func print() -> String }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterProtocolDeclWithInheritanceRoundTrip(t *testing.T) {
	source := `protocol PrettyPrintable : Printable + Formattable { func toString() -> String }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterModuleDeclRoundTrip(t *testing.T) {
	source := `module Math { func add(a, b) { return a + b } }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterActorDeclRoundTrip(t *testing.T) {
	source := `actor Counter { var count = 0 func increment() { count = count + 1 } }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterExportDeclRoundTrip(t *testing.T) {
	source := `export func helper() { return 1 }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterStmtRoundTrip(t *testing.T) {
	// Test individual statements by wrapping them inside a function body.
	cases := []struct {
		name   string
		source string
	}{
		{"expr_stmt", "func __t__() { println(42) }"},
		{"return_value", "func __t__() { return 42 }"},
		{"return_bare", "func __t__() { return }"},
		{"assign", "func __t__() { x = 1 }"},
		{"if_simple", "func __t__() { if (true) { return 1 } }"},
		{"if_else", "func __t__() { if (true) { return 1 } else { return 2 } }"},
		{"while", "func __t__() { while (x > 0) { x = x - 1 } }"},
		{"for_in", "func __t__() { for (i in items) { println(i) } }"},
		{"throw", `func __t__() { throw "err" }`},
		{"try_catch", "func __t__() { try { foo() } catch (e) { bar() } }"},
		{"try_finally", "func __t__() { try { foo() } catch (e) { bar() } finally { baz() } }"},
		{"let_in_body", "func __t__() { let x = 1 }"},
		{"var_in_body", `func __t__() { var y = "hi" }`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decl := parseDeclFrom(t, tc.source)
			printed := PrintDecl(decl)
			reparseDeclSource(t, printed)
		})
	}
}

func TestPrinterBlockLitRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"no_params", `{ return 1 }`},
		{"one_param", `(x) => { return x + 1 }`},
		{"two_params", `(x, y) => { return x + y }`},
		{"empty_params", `() => { return 42 }`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr := parseExprFrom(t, tc.source)
			bl, ok := expr.(*BlockLit)
			if !ok {
				t.Fatalf("expected *BlockLit, got %T", expr)
			}
			printed := PrintBlockLit(bl)
			reparseExpr(t, printed)
		})
	}
}

func TestPrinterElseIfChain(t *testing.T) {
	source := `func test() { if (a) { return 1 } else if (b) { return 2 } else { return 3 } }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterNestedExpressions(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"nested_binary", "a + b * c"},
		{"chained_messages", "obj.foo().bar()"},
		{"chained_subscript", "arr[0][1]"},
		{"message_on_subscript", "arr[0].length"},
		{"complex_block_arg", "items.map((x) => { return x + 1 })"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr := parseExprFrom(t, tc.source)
			printed := PrintExpr(expr)
			reparseExpr(t, printed)
		})
	}
}

func TestPrinterParseSelectorUnit(t *testing.T) {
	cases := []struct {
		sel        string
		wantBase   string
		wantLabels []string
	}{
		{"foo", "foo", nil},
		{"foo:", "foo", []string{""}},
		{"at:default:", "at", []string{"", "default"}},
		{"insert:at:", "insert", []string{"", "at"}},
	}

	for _, tc := range cases {
		t.Run(tc.sel, func(t *testing.T) {
			base, labels := parseSelector(tc.sel)
			if base != tc.wantBase {
				t.Errorf("base: got %q, want %q", base, tc.wantBase)
			}
			if tc.wantLabels == nil && labels != nil {
				t.Errorf("labels: got %v, want nil", labels)
			}
			if tc.wantLabels != nil {
				if len(labels) != len(tc.wantLabels) {
					t.Fatalf("labels length: got %d, want %d", len(labels), len(tc.wantLabels))
				}
				for i := range labels {
					if labels[i] != tc.wantLabels[i] {
						t.Errorf("labels[%d]: got %q, want %q", i, labels[i], tc.wantLabels[i])
					}
				}
			}
		})
	}
}

func TestPrinterStringEscaping(t *testing.T) {
	// Verify that specific escape sequences survive the round trip.
	cases := []struct {
		name   string
		source string
	}{
		{"newline", `"hello\nworld"`},
		{"tab", `"col\tcol"`},
		{"backslash", `"back\\slash"`},
		{"quote", `"say \"hi\""`},
		{"null", `"null\0x"`},
		{"hash", `"no\#interp"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr := parseExprFrom(t, tc.source)
			printed := PrintExpr(expr)
			// The printed version must re-parse without error.
			reparseExpr(t, printed)

			// Parse both original and printed, verify the string values match.
			origSL := expr.(*StringLit)
			reparsed := parseExprFrom(t, printed)
			reparsedSL, ok := reparsed.(*StringLit)
			if !ok {
				t.Fatalf("reparsed to %T, expected *StringLit", reparsed)
			}
			if origSL.Value != reparsedSL.Value {
				t.Errorf("string value mismatch: original %q, reprinted %q", origSL.Value, reparsedSL.Value)
			}
		})
	}
}

func TestPrinterKeywordMessageRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{"labeled_arg", "obj.insert(1, at: 2)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expr := parseExprFrom(t, tc.source)
			printed := PrintExpr(expr)
			reparseExpr(t, printed)
		})
	}
}

func TestPrinterReturnTypeAnnotation(t *testing.T) {
	source := `class __T__ { func foo() -> Int { return 42 } }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrinterOperatorMethod(t *testing.T) {
	source := `class Vec { func +(other) { return 1 } }`
	decl := parseDeclFrom(t, source)
	printed := PrintDecl(decl)
	reparseDeclSource(t, printed)
}

func TestPrintMethodDeclLabeledParamWithoutType(t *testing.T) {
	md := &MethodDecl{
		Selector: "at:default:",
		Params: []Param{
			{Name: "value"},
			{
				Label:   "default",
				Name:    "default",
				Default: &IntLit{Value: 0},
			},
		},
	}

	printed := PrintMethodDecl(md)
	if printed != "func at(value, default: = 0) { }" {
		t.Fatalf("printed: got %q, want %q", printed, "func at(value, default: = 0) { }")
	}

	reparseDeclSource(t, "class __T__ { "+printed+" }")
}
