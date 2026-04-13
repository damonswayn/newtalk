package interpreter

import (
	_ "embed"
	"fmt"
	"io"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

//go:embed stdlib.nt
var stdlibSource string

func (interp *Interpreter) loadStdlib() error {
	return interp.loadStdlibFromSource(stdlibSource)
}

func newWithStdlibSource(w io.Writer, r io.Reader, source string) (*Interpreter, error) {
	interp := newInterpreter(w, r)
	if err := interp.loadStdlibFromSource(source); err != nil {
		return nil, err
	}
	return interp, nil
}

func (interp *Interpreter) loadStdlibFromSource(source string) error {
	tokens, err := lexer.TokenizeFile("<stdlib>", source)
	if err != nil {
		return fmt.Errorf("stdlib lex error: %w", err)
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		return fmt.Errorf("stdlib parse error: %w", errs[0])
	}
	return interp.Run(prog)
}
