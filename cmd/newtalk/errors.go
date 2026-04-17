package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/sema"
)

// parsedFile bundles the results of the read → tokenize → parse pipeline.
// ParseErrors may be non-empty even when Program is not nil: the parser
// recovers from many errors and returns partial ASTs.
type parsedFile struct {
	Program     *parser.Program
	ParseErrors []error
}

// loadAndParseFile reads path, registers its source with the loader, runs
// the lexer, and runs the parser. The outer error is non-nil only if the
// read or lexer step failed. Parser errors (which can be multiple per file)
// are returned inside parsedFile.ParseErrors.
func loadAndParseFile(path string, sources *sourceLoader) (*parsedFile, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sources.Add(path, string(source))
	tokens, err := lexer.TokenizeFile(path, string(source))
	if err != nil {
		return nil, err
	}
	prog, parseErrs := parser.Parse(tokens)
	return &parsedFile{Program: prog, ParseErrors: parseErrs}, nil
}

var cliErrorPattern = regexp.MustCompile(`^(?:(.+):)?(\d+):(\d+):\s*(.+)$`)

type sourceLoader struct {
	sources map[string]string
}

func newSourceLoader() *sourceLoader {
	return &sourceLoader{sources: make(map[string]string)}
}

func (l *sourceLoader) Add(file string, source string) {
	if l == nil || file == "" {
		return
	}
	l.sources[file] = source
}

func (l *sourceLoader) Source(file string) (string, bool) {
	if l == nil || file == "" {
		return "", false
	}
	if source, ok := l.sources[file]; ok {
		return source, true
	}
	if strings.HasPrefix(file, "<") && strings.HasSuffix(file, ">") {
		return "", false
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	source := string(data)
	l.sources[file] = source
	return source, true
}

func printCLIError(w io.Writer, label string, err error, sources *sourceLoader) {
	fmt.Fprintln(w, renderCLIError(label, err, sources))
}

func renderCLIError(label string, err error, sources *sourceLoader) string {
	var runtimeErr *interpreter.RuntimeError
	if errors.As(err, &runtimeErr) {
		return renderRuntimeError(label, runtimeErr, sources)
	}

	location, ok := parseErrorLocation(err.Error())
	if !ok {
		return fmt.Sprintf("%s: %v", label, err)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s", label, err.Error())
	if snippet := renderSourceSnippet(location, sources); snippet != "" {
		fmt.Fprintf(&b, "\n\n%s", snippet)
	}
	return b.String()
}

func renderSemanticDiagnostic(file string, diag sema.Diagnostic, sources *sourceLoader) string {
	location := errorLocation{
		File:   firstNonEmpty(diag.Pos.File, file),
		Line:   diag.Pos.Line,
		Column: diag.Pos.Column,
	}

	var b strings.Builder
	if location.File != "" {
		fmt.Fprintf(&b, "semantic error: %s: %s", location, diag.Message)
	} else {
		fmt.Fprintf(&b, "semantic error: %d:%d: %s", location.Line, location.Column, diag.Message)
	}
	if snippet := renderSourceSnippet(location, sources); snippet != "" {
		fmt.Fprintf(&b, "\n\n%s", snippet)
	}
	return b.String()
}

func renderRuntimeError(label string, err *interpreter.RuntimeError, sources *sourceLoader) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s: %s", label, err.Pos, err.Message)
	for _, frame := range err.Stack {
		fmt.Fprintf(&b, "\n  at %s (%s)", frame.Name, frame.Pos)
	}
	if snippet := renderSourceSnippet(errorLocation{
		File:   err.Pos.File,
		Line:   err.Pos.Line,
		Column: err.Pos.Column,
	}, sources); snippet != "" {
		fmt.Fprintf(&b, "\n\n%s", snippet)
	}
	return b.String()
}

func renderFrameSummary(index int, frame interpreter.CallFrame) string {
	return fmt.Sprintf("%d: %s (%s)", index, frame.Name, frame.Pos)
}

func renderFrameDetail(index int, frame interpreter.CallFrame) string {
	var b strings.Builder
	b.WriteString(renderFrameSummary(index, frame))
	if frame.Self != "" {
		fmt.Fprintf(&b, "\n  self = %s", frame.Self)
	}
	if len(frame.Locals) == 0 {
		b.WriteString("\n  locals: <none>")
		return b.String()
	}

	b.WriteString("\n  locals:")
	for _, binding := range frame.Locals {
		fmt.Fprintf(&b, "\n    %s = %s", binding.Name, binding.Value)
	}
	return b.String()
}

func renderFrameLocals(index int, frame interpreter.CallFrame) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s locals", renderFrameSummary(index, frame))
	if len(frame.Locals) == 0 {
		b.WriteString(": <none>")
		return b.String()
	}
	for _, binding := range frame.Locals {
		fmt.Fprintf(&b, "\n  %s = %s", binding.Name, binding.Value)
	}
	return b.String()
}

type errorLocation struct {
	File   string
	Line   int
	Column int
}

func (l errorLocation) String() string {
	pos := lexer.Position{File: l.File, Line: l.Line, Column: l.Column}
	return pos.String()
}

func parseErrorLocation(msg string) (errorLocation, bool) {
	matches := cliErrorPattern.FindStringSubmatch(msg)
	if matches == nil {
		return errorLocation{}, false
	}

	line, err := strconv.Atoi(matches[2])
	if err != nil {
		return errorLocation{}, false
	}
	column, err := strconv.Atoi(matches[3])
	if err != nil {
		return errorLocation{}, false
	}

	return errorLocation{
		File:   matches[1],
		Line:   line,
		Column: column,
	}, true
}

func renderSourceSnippet(location errorLocation, sources *sourceLoader) string {
	source, ok := sources.Source(location.File)
	if !ok {
		return ""
	}

	lines := strings.Split(source, "\n")
	if location.Line <= 0 || location.Line > len(lines) {
		return ""
	}

	lineText := strings.TrimRight(lines[location.Line-1], "\r")
	lineNumber := strconv.Itoa(location.Line)
	gutter := strings.Repeat(" ", len(lineNumber))
	caretColumn := max(1, location.Column)
	caretSpacing := strings.Repeat(" ", caretColumn-1)

	return fmt.Sprintf("%s | %s\n%s | %s^", lineNumber, lineText, gutter, caretSpacing)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
