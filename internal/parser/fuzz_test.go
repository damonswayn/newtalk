package parser

import (
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
)

// FuzzParse feeds arbitrary source strings through the full lex+parse
// pipeline and asserts neither step panics. Parser recovery should surface
// errors via the []error return, never via a Go panic.
//
// Run with: go test -run FuzzParse -fuzz FuzzParse ./internal/parser
func FuzzParse(f *testing.F) {
	seeds := []string{
		``,
		`let x = 42`,
		`class Foo : Bar + Trait1 + Trait2 { func baz { return 1 } }`,
		`module M { let x = 1 }`,
		`trait T { require func f func g { return 1 } }`,
		`protocol P { func m -> Integer }`,
		`actor A { var count = 0 func tick { count = count + 1 } }`,
		`match (x) { case 1 => "a" case let y => "b" }`,
		`import { Foo.Bar, Baz } from "file.nt"`,
		`let result = [1, 2, 3].map((x) => x * 2).filter((x) => x > 2)`,
		`let r = 1..10 |> sum`,
		`try { risky() } catch (e) { handle(e) } finally { cleanup() }`,
		// Malformed inputs the parser should recover from.
		`let x =`,
		`class`,
		`func foo(`,
		`{{{`,
		`"unclosed`,
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		tokens, err := lexer.Tokenize(input)
		if err != nil {
			return // Not a parser concern.
		}
		_, _ = Parse(tokens)
	})
}
