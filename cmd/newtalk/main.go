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
	args := os.Args[1:]
	var filteredArgs []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--no-image":
			noImage = true
		case "--image":
			if i+1 < len(args) {
				imagePath = args[i+1]
				i++
			}
		default:
			filteredArgs = append(filteredArgs, args[i])
		}
	}

	if len(filteredArgs) > 0 {
		switch filteredArgs[0] {
		case "test":
			runTests(filteredArgs[1:])
			return
		case "fmt":
			runFormat(filteredArgs[1:])
			return
		case "check":
			runCheck(filteredArgs[1:])
			return
		}
	}

	if len(filteredArgs) == 0 {
		runREPL()
		return
	}

	absPath, err := filepath.Abs(filteredArgs[0])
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
