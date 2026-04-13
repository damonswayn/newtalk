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
		runREPL(config.Debug)
		return
	case commandTest:
		runTests(config.Test, config.Debug)
		return
	case commandFormat:
		runFormat(config.Format.Files, config.Debug)
		return
	case commandCheck:
		runCheck(config.Check.Files, config.Debug)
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
	sources := newSourceLoader()
	sources.Add(absPath, string(source))

	tokens, err := lexer.TokenizeFile(absPath, string(source))
	if err != nil {
		printCLIError(os.Stderr, "lexer error", err, sources)
		os.Exit(1)
	}

	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		for _, e := range errs {
			printCLIError(os.Stderr, "parser error", e, sources)
		}
		os.Exit(1)
	}

	interp, err := interpreter.New(os.Stdout, os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing interpreter: %v\n", err)
		os.Exit(1)
	}
	interp.SetDebugTrace(config.Debug.TraceSpec, config.Debug.DumpAST, os.Stderr)
	interp.SetBaseDir(filepath.Dir(absPath))
	if err := interp.Run(prog); err != nil {
		printCLIError(os.Stderr, "runtime error", err, sources)
		os.Exit(1)
	}
}
