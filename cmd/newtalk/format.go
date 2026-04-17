package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/sema"
)

func runFormat(args []string, debug debugOptions) {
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
		sources := newSourceLoader()
		if err := formatFile(f, debug, sources); err != nil {
			printCLIError(os.Stderr, fmt.Sprintf("error formatting %s", f), err, sources)
			os.Exit(1)
		}
	}
}

func formatFile(path string, debug debugOptions, sources *sourceLoader) error {
	pf, err := loadAndParseFile(path, sources)
	if err != nil {
		return err
	}
	if len(pf.ParseErrors) > 0 {
		return fmt.Errorf("parser error: %w", pf.ParseErrors[0])
	}
	maybeDumpAST(debug, pf.Program)

	original, _ := sources.Source(path)
	formatted := parser.PrintProgram(pf.Program)
	if original == formatted {
		return nil // already formatted
	}

	if err := os.WriteFile(path, []byte(formatted), 0644); err != nil {
		return fmt.Errorf("write error: %w", err)
	}

	fmt.Printf("formatted %s\n", path)
	return nil
}

func runCheck(args []string, debug debugOptions) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: newtalk check <file.nt> ...")
		os.Exit(1)
	}

	hasErrors := false
	for _, f := range args {
		sources := newSourceLoader()
		pf, err := loadAndParseFile(f, sources)
		if err != nil {
			printCLIError(os.Stderr, "error", err, sources)
			hasErrors = true
			continue
		}
		if len(pf.ParseErrors) > 0 {
			for _, e := range pf.ParseErrors {
				printCLIError(os.Stderr, "parser error", e, sources)
			}
			hasErrors = true
			continue
		}
		maybeDumpAST(debug, pf.Program)

		for _, diag := range sema.Analyze(pf.Program) {
			fmt.Fprintln(os.Stderr, renderSemanticDiagnostic(f, diag, sources))
			if diag.Severity == sema.SeverityError {
				hasErrors = true
			}
		}
	}

	if hasErrors {
		os.Exit(1)
	}
}

func maybeDumpAST(debug debugOptions, prog *parser.Program) {
	if !debug.DumpAST {
		return
	}
	fmt.Fprintf(os.Stderr, "debug: AST\n%s\n", parser.DumpProgram(prog))
}
