package interpreter

import (
	_ "embed"
	"fmt"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

//go:embed stdlib.nt
var stdlibSource string

func (interp *Interpreter) loadStdlib() error {
	tokens, err := lexer.Tokenize(stdlibSource)
	if err != nil {
		return fmt.Errorf("stdlib lex error: %w", err)
	}
	prog, err := parser.Parse(tokens)
	if err != nil {
		return fmt.Errorf("stdlib parse error: %w", err)
	}
	return interp.Run(prog)
}
