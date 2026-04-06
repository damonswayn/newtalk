package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

func runTests(args []string) {
	verbose := false
	var files []string
	for _, arg := range args {
		if arg == "-v" {
			verbose = true
		} else {
			files = append(files, arg)
		}
	}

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

	for _, f := range files {
		absPath, err := filepath.Abs(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error resolving %s: %v\n", f, err)
			os.Exit(1)
		}
		source, err := os.ReadFile(absPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", f, err)
			os.Exit(1)
		}
		tokens, err := lexer.Tokenize(string(source))
		if err != nil {
			fmt.Fprintf(os.Stderr, "lexer error in %s: %v\n", f, err)
			os.Exit(1)
		}
		prog, err := parser.Parse(tokens)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parser error in %s: %v\n", f, err)
			os.Exit(1)
		}
		interp.SetBaseDir(filepath.Dir(absPath))
		if err := interp.Run(prog); err != nil {
			fmt.Fprintf(os.Stderr, "error in %s: %v\n", f, err)
			os.Exit(1)
		}
	}

	failures := interp.RunTests(verbose)
	if failures > 0 {
		os.Exit(1)
	}
}
