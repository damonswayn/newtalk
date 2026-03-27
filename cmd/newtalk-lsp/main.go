package main

import (
	"os"

	"github.com/damonswayn/newtalk/internal/lsp"
)

func main() {
	if err := lsp.Run(os.Stdin, os.Stdout); err != nil {
		os.Exit(1)
	}
}
