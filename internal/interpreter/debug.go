package interpreter

import (
	"fmt"
	"io"
	"strings"

	"github.com/damonswayn/newtalk/internal/parser"
)

var allTraceCategories = []string{
	"exec",
	"call",
	"send",
	"require",
	"actor",
	"future",
}

// SetDebug configures interpreter tracing and AST dumping using all trace categories.
func (interp *Interpreter) SetDebug(trace bool, dumpAST bool, w io.Writer) {
	traceSpec := ""
	if trace {
		traceSpec = "all"
	}
	interp.SetDebugTrace(traceSpec, dumpAST, w)
}

// SetDebugTrace configures interpreter tracing and AST dumping for a trace specification.
// The trace spec is a comma-separated list of categories or "all".
func (interp *Interpreter) SetDebugTrace(traceSpec string, dumpAST bool, w io.Writer) {
	traceAll, categories := parseTraceSpec(traceSpec)

	interp.mu.Lock()
	defer interp.mu.Unlock()

	interp.debugTraceAll = traceAll
	interp.debugTraceCategories = categories
	interp.debugAST = dumpAST
	interp.debugWriter = w
}

func parseTraceSpec(spec string) (bool, map[string]struct{}) {
	categories := make(map[string]struct{})
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return false, categories
	}

	for _, category := range strings.Split(spec, ",") {
		category = strings.TrimSpace(category)
		if category == "" {
			continue
		}
		if category == "all" {
			return true, make(map[string]struct{})
		}
		categories[category] = struct{}{}
	}

	return false, categories
}

func cloneTraceCategories(categories map[string]struct{}) map[string]struct{} {
	if len(categories) == 0 {
		return make(map[string]struct{})
	}

	cloned := make(map[string]struct{}, len(categories))
	for category := range categories {
		cloned[category] = struct{}{}
	}
	return cloned
}

func isValidTraceCategory(category string) bool {
	for _, known := range allTraceCategories {
		if category == known {
			return true
		}
	}
	return false
}

// ValidateTraceSpec reports whether a trace specification only contains known categories.
func ValidateTraceSpec(spec string) error {
	if strings.TrimSpace(spec) == "" {
		return nil
	}
	for _, category := range strings.Split(spec, ",") {
		category = strings.TrimSpace(category)
		if category == "" || category == "all" {
			continue
		}
		if !isValidTraceCategory(category) {
			return fmt.Errorf("unknown trace category %q", category)
		}
	}
	return nil
}

func (interp *Interpreter) dumpAST(prog *parser.Program) {
	interp.mu.Lock()
	enabled := interp.debugAST
	writer := interp.debugWriter
	interp.mu.Unlock()

	if !enabled || writer == nil {
		return
	}
	fmt.Fprintf(writer, "debug: AST\n%s\n", parser.DumpProgram(prog))
}

func (interp *Interpreter) tracef(category string, format string, args ...any) {
	interp.mu.Lock()
	defer interp.mu.Unlock()

	enabled := interp.debugTraceAll
	if !enabled {
		_, enabled = interp.debugTraceCategories[category]
	}
	if !enabled || interp.debugWriter == nil {
		return
	}

	// Hold interp.mu across the Fprintf so concurrent trace writes from
	// spawned goroutines can't interleave their bytes on the shared
	// debug writer. Unsynchronised writes to a bytes.Buffer (used by
	// tests) or a non-thread-safe io.Writer are a data race.
	indent := strings.Repeat("  ", len(interp.callStack))
	fmt.Fprintf(interp.debugWriter, "debug[%s]: %s%s\n", category, indent, fmt.Sprintf(format, args...))
}

func debugNodeName(node any) string {
	name := fmt.Sprintf("%T", node)
	name = strings.TrimPrefix(name, "*parser.")
	name = strings.TrimPrefix(name, "*runtime.")
	return name
}
