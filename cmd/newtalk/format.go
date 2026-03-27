package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
)

func runFormat(args []string) {
	if len(args) == 0 {
		// Discover all .nt files in current directory
		matches, _ := filepath.Glob("*.nt")
		args = matches
	}

	if len(args) == 0 {
		fmt.Println("no .nt files found")
		return
	}

	for _, f := range args {
		if err := formatFile(f); err != nil {
			fmt.Fprintf(os.Stderr, "error formatting %s: %v\n", f, err)
			os.Exit(1)
		}
	}
}

func formatFile(path string) error {
	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		return fmt.Errorf("lexer error: %w", err)
	}

	prog, err := parser.Parse(tokens)
	if err != nil {
		return fmt.Errorf("parser error: %w", err)
	}

	formatted := parser.PrintProgram(prog)

	if string(source) == formatted {
		return nil // already formatted
	}

	if err := os.WriteFile(path, []byte(formatted), 0644); err != nil {
		return fmt.Errorf("write error: %w", err)
	}

	fmt.Printf("formatted %s\n", path)
	return nil
}

func runCheck(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: newtalk check <file.nt> ...")
		os.Exit(1)
	}

	hasErrors := false
	for _, f := range args {
		source, err := os.ReadFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			hasErrors = true
			continue
		}

		tokens, err := lexer.Tokenize(string(source))
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			hasErrors = true
			continue
		}

		_, err = parser.Parse(tokens)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			hasErrors = true
			continue
		}
	}

	if hasErrors {
		os.Exit(1)
	}
}
