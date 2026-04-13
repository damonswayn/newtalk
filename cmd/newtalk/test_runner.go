package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

func runTests(config testCommand, debug debugOptions) {
	files := config.Files
	if len(files) == 0 {
		matches, _ := filepath.Glob("*_test.nt")
		files = matches
	}

	if len(files) == 0 {
		fmt.Println("no test files found")
		return
	}

	interp, err := interpreter.New(os.Stdout, os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing interpreter: %v\n", err)
		os.Exit(1)
	}
	interp.SetDebugTrace(debug.TraceSpec, debug.DumpAST, os.Stderr)

	for _, f := range files {
		absPath, err := filepath.Abs(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error resolving %s: %v\n", f, err)
			os.Exit(1)
		}
		sources := newSourceLoader()
		source, err := os.ReadFile(absPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", f, err)
			os.Exit(1)
		}
		sources.Add(absPath, string(source))
		tokens, err := lexer.TokenizeFile(absPath, string(source))
		if err != nil {
			printCLIError(os.Stderr, fmt.Sprintf("lexer error in %s", f), err, sources)
			os.Exit(1)
		}
		prog, errs := parser.Parse(tokens)
		if len(errs) > 0 {
			for _, e := range errs {
				printCLIError(os.Stderr, fmt.Sprintf("parser error in %s", f), e, sources)
			}
			os.Exit(1)
		}
		interp.SetBaseDir(filepath.Dir(absPath))
		if err := interp.Run(prog); err != nil {
			printCLIError(os.Stderr, fmt.Sprintf("error in %s", f), err, sources)
			os.Exit(1)
		}
	}

	failures := interp.RunTests(config.Verbose, config.Filter)
	if failures > 0 {
		os.Exit(1)
	}
}
