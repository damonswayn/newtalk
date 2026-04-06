package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

func main() {
	config, err := parseCLIArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "argument error: %v\n", err)
		os.Exit(1)
	}

	noImage = config.NoImage
	imagePath = config.ImagePath

	switch config.Command {
	case commandREPL:
		runREPL()
		return
	case commandTest:
		runTests(config.Test)
		return
	case commandFormat:
		runFormat(config.Format.Files)
		return
	case commandCheck:
		runCheck(config.Check.Files)
		return
	}

	absPath, err := filepath.Abs(config.Script)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error resolving path: %v\n", err)
		os.Exit(1)
	}

	source, err := os.ReadFile(absPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}

	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		fmt.Fprintf(os.Stderr, "lexer error: %v\n", err)
		os.Exit(1)
	}

	prog, err := parser.Parse(tokens)
	if err != nil {
		fmt.Fprintf(os.Stderr, "parser error: %v\n", err)
		os.Exit(1)
	}

	interp, err := interpreter.New(os.Stdout, os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing interpreter: %v\n", err)
		os.Exit(1)
	}
	interp.SetBaseDir(filepath.Dir(absPath))
	if err := interp.Run(prog); err != nil {
		fmt.Fprintf(os.Stderr, "runtime error: %v\n", err)
		os.Exit(1)
	}
}
