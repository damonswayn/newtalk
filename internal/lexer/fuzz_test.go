package lexer

import "testing"

// FuzzTokenize feeds arbitrary byte sequences to Tokenize and asserts the
// lexer never panics. The lexer is expected to return an error for
// malformed input rather than crashing; any panic fails the fuzz case.
//
// Seed the corpus by copying example files into testdata/fuzz/FuzzTokenize
// or via `go test -run FuzzTokenize -fuzz FuzzTokenize ./internal/lexer`.
func FuzzTokenize(f *testing.F) {
	seeds := []string{
		``,
		`let x = 42`,
		`"hello, world"`,
		`"interpolated #{x + 1}"`,
		`# comment`,
		`class Foo { func bar { return 1 } }`,
		`if (x > 0) { println("pos") }`,
		`[1, 2, 3] ++ #{"a": 1}`,
		`\x00\x01\xff`,
		"let y = \"unterminated",
		"let z = 3..10",
		":symbol",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		// The lexer must never panic on any input. An error return is fine.
		_, _ = Tokenize(input)
	})
}
