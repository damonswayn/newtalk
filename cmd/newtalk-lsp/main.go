package main

import (
	"io"
	"os"

	"github.com/damonswayn/newtalk/internal/lsp"
)

func main() {
	runMain(os.Exit, lsp.Run, os.Stdin, os.Stdout)
}

func runMain(exit func(int), run func(io.Reader, io.Writer) error, stdin io.Reader, stdout io.Writer) {
	if err := run(stdin, stdout); err != nil {
		exit(1)
	}
}
