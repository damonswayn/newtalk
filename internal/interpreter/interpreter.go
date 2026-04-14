package interpreter

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

const maxCallDepth = 256

type activeCallFrame struct {
	Name string
	Pos  lexer.Position
	Env  *runtime.Env
}

// Interpreter walks the AST and evaluates the program.
type Interpreter struct {
	globals              *runtime.Env
	builtins             *runtime.Builtins
	output               io.Writer
	debugWriter          io.Writer
	debugAST             bool
	debugTraceAll        bool
	debugTraceCategories map[string]struct{}
	callStack            []activeCallFrame
	fileStack            []string
	requireStack         []string
	loader               *requireLoader
	mu                   sync.Mutex
	inTrampoline         bool
}

// New creates a new Interpreter with built-in functions registered.
func New(w io.Writer, r io.Reader) (*Interpreter, error) {
	return newWithStdlibSource(w, r, stdlibSource)
}

// MustNew creates a new Interpreter and panics if initialization fails.
func MustNew(w io.Writer, r io.Reader) *Interpreter {
	interp, err := New(w, r)
	if err != nil {
		panic(fmt.Sprintf("failed to create interpreter: %v", err))
	}
	return interp
}

func newInterpreter(w io.Writer, r io.Reader) *Interpreter {
	env := runtime.NewEnv(nil)
	builtins := runtime.RegisterBuiltins(env, w, r)
	return &Interpreter{
		globals:              env,
		builtins:             builtins,
		output:               w,
		debugWriter:          nil,
		debugTraceCategories: make(map[string]struct{}),
		loader:               newRequireLoader(),
	}
}

// SetBaseDir sets the base directory used for resolving require paths.
// It should be called with the directory of the entry-point file before Run.
func (interp *Interpreter) SetBaseDir(dir string) {
	interp.fileStack = []string{dir}
}

// Globals returns the top-level environment, primarily for testing.
func (interp *Interpreter) Globals() *runtime.Env {
	return interp.globals
}

// pushFrame adds a frame to the call stack, returning an error if the max
// call depth is exceeded.
func (interp *Interpreter) pushFrame(name string, pos lexer.Position, env *runtime.Env) error {
	interp.mu.Lock()
	defer interp.mu.Unlock()
	if len(interp.callStack) >= maxCallDepth {
		return &RuntimeError{
			Pos:     pos,
			Message: "stack overflow (max 256 frames)",
			Stack:   interp.snapshotStackLocked(),
		}
	}
	interp.callStack = append(interp.callStack, activeCallFrame{Name: name, Pos: pos, Env: env})
	return nil
}

// popFrame removes the most recent frame from the call stack.
func (interp *Interpreter) popFrame() {
	interp.mu.Lock()
	if len(interp.callStack) > 0 {
		interp.callStack = interp.callStack[:len(interp.callStack)-1]
	}
	interp.mu.Unlock()
}

// snapshotStack returns a copy of the current call stack, in order from
// innermost (most recent) to outermost frame. Acquires mu.
func (interp *Interpreter) snapshotStack() []CallFrame {
	interp.mu.Lock()
	defer interp.mu.Unlock()
	return interp.snapshotStackLocked()
}

// snapshotStackLocked returns a copy of the current call stack, in order from
// innermost (most recent) to outermost frame. Caller must hold mu.
func (interp *Interpreter) snapshotStackLocked() []CallFrame {
	if len(interp.callStack) == 0 {
		return nil
	}
	snap := make([]CallFrame, len(interp.callStack))
	// Reverse so innermost frame is first in the slice.
	for i, f := range interp.callStack {
		snap[len(interp.callStack)-1-i] = snapshotCallFrame(f)
	}
	return snap
}

func snapshotCallFrame(frame activeCallFrame) CallFrame {
	snapshot := CallFrame{
		Name: frame.Name,
		Pos:  frame.Pos,
	}
	if frame.Env == nil {
		return snapshot
	}

	bindings := frame.Env.AllBindings()
	if len(bindings) == 0 {
		return snapshot
	}

	names := make([]string, 0, len(bindings))
	for name := range bindings {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		value := bindings[name]
		formatted := "<nil>"
		if value != nil {
			formatted = value.String()
		}
		if name == "self" {
			snapshot.Self = formatted
			continue
		}
		snapshot.Locals = append(snapshot.Locals, FrameBinding{Name: name, Value: formatted})
	}

	return snapshot
}

// clone creates a lightweight copy of the interpreter sharing globals and
// output but with an independent call stack for use in spawned goroutines.
// fileStack is copied so spawned goroutines start with the same search path,
// and loaded is shared by reference so require guards apply across goroutines.
func (interp *Interpreter) clone() *Interpreter {
	return &Interpreter{
		globals:              interp.globals,
		builtins:             interp.builtins,
		output:               interp.output,
		debugWriter:          interp.debugWriter,
		debugAST:             interp.debugAST,
		debugTraceAll:        interp.debugTraceAll,
		debugTraceCategories: cloneTraceCategories(interp.debugTraceCategories),
		callStack:            nil,
		fileStack:            append([]string{}, interp.fileStack...),
		loader:               interp.loader,
	}
}

func (interp *Interpreter) isRequiring(path string) bool {
	for i := len(interp.requireStack) - 1; i >= 0; i-- {
		if interp.requireStack[i] == path {
			return true
		}
	}
	return false
}

// runtimeError creates a RuntimeError at the given position with a stack
// snapshot attached.
func (interp *Interpreter) runtimeError(pos lexer.Position, msg string) *RuntimeError {
	return &RuntimeError{
		Pos:     pos,
		Message: msg,
		Stack:   interp.snapshotStack(),
	}
}

// Eval tokenizes, parses, and runs the given source. Returns the value of the
// last expression statement, or NtNilValue for non-expression declarations.
func (interp *Interpreter) Eval(source string) (runtime.Object, error) {
	return interp.EvalNamed("<eval>", source)
}

// EvalNamed tokenizes, parses, and runs source associated with a logical filename.
func (interp *Interpreter) EvalNamed(filename string, source string) (runtime.Object, error) {
	tokens, err := lexer.TokenizeFile(filename, source)
	if err != nil {
		return nil, err
	}
	prog, errs := parser.Parse(tokens)
	if len(errs) > 0 {
		return nil, errs[0]
	}
	interp.dumpAST(prog)
	if len(prog.Decls) == 0 {
		return runtime.NtNilValue, nil
	}

	// Execute all declarations except the last.
	for _, decl := range prog.Decls[:len(prog.Decls)-1] {
		if err := interp.execDeclChecked(decl); err != nil {
			return nil, err
		}
	}

	// For the last: if it's an expression statement, evaluate and return value.
	last := prog.Decls[len(prog.Decls)-1]
	if sd, ok := last.(*parser.StmtDecl); ok {
		if es, ok := sd.Stmt.(*parser.ExprStmt); ok {
			val, err := interp.eval(es.Expr, interp.globals)
			if err != nil {
				return nil, err
			}
			return val, nil
		}
	}

	// Not an expression — execute normally, return nil.
	if err := interp.execDeclChecked(last); err != nil {
		return nil, err
	}
	return runtime.NtNilValue, nil
}

// execDeclChecked runs a declaration and converts signal errors.
func (interp *Interpreter) execDeclChecked(decl parser.Decl) error {
	err := interp.execDecl(decl, interp.globals)
	if err == nil {
		return nil
	}
	if _, ok := err.(*ReturnSignal); ok {
		return interp.runtimeError(decl.Pos(), "return statement outside of function or block")
	}
	if ts, ok := err.(*ThrowSignal); ok {
		return &RuntimeError{
			Pos:     ts.Pos,
			Message: fmt.Sprintf("uncaught exception: %s", ts.Value.String()),
			Stack:   ts.Stack,
		}
	}
	return err
}

// Run executes a parsed program by evaluating each top-level declaration.
func (interp *Interpreter) Run(prog *parser.Program) error {
	interp.dumpAST(prog)
	for _, decl := range prog.Decls {
		if err := interp.execDecl(decl, interp.globals); err != nil {
			if _, ok := err.(*ReturnSignal); ok {
				return &RuntimeError{
					Pos:     decl.Pos(),
					Message: "return statement outside of function or block",
				}
			}
			if ts, ok := err.(*ThrowSignal); ok {
				return &RuntimeError{
					Pos:     ts.Pos,
					Message: fmt.Sprintf("uncaught exception: %s", ts.Value.String()),
					Stack:   ts.Stack,
				}
			}
			return err
		}
	}
	return nil
}

// isTruthy returns whether a runtime Object is considered truthy.
// Only NtNil and NtBool{false} are falsy; everything else is truthy.
func isTruthy(obj runtime.Object) bool {
	switch v := obj.(type) {
	case *runtime.NtNil:
		return false
	case *runtime.NtBool:
		return v.Value
	default:
		return true
	}
}

// execBody executes a list of statements, catching ReturnSignal as a local
// return. Returns the value of the last ExprStmt, or NtNilValue if the body
// is empty or the last statement is not an expression.
func (interp *Interpreter) execBody(stmts []parser.Stmt, env *runtime.Env) (runtime.Object, error) {
	var lastVal runtime.Object = runtime.NtNilValue
	for i, stmt := range stmts {
		if i == len(stmts)-1 {
			if ret, ok := stmt.(*parser.ReturnStmt); ok && ret.Value != nil {
				if msg, ok := ret.Value.(*parser.MessageSend); ok {
					return interp.evalMessageSendForTailCall(msg, env)
				}
			}
		}

		if es, ok := stmt.(*parser.ExprStmt); ok {
			val, err := interp.eval(es.Expr, env)
			if err != nil {
				return nil, err
			}
			lastVal = val
			continue
		}
		if err := interp.execStmt(stmt, env); err != nil {
			if ret, ok := err.(*ReturnSignal); ok {
				return ret.Value, nil
			}
			return nil, err
		}
		lastVal = runtime.NtNilValue
	}
	return lastVal, nil
}

// SaveImage serializes all user-defined globals to JSON and writes them to
// the given path. Built-in names are excluded because they get re-registered
// when a new interpreter is created.
func (interp *Interpreter) SaveImage(path string) error {
	builtinNames := map[string]bool{
		"print": true, "println": true, "readLine": true,
		"exit": true, "clock": true, "Math": true,
		"FileStream": true, "Integer": true, "Float": true,
		"Array": true, "Range": true,
		"Iterable": true, "ArrayAccess": true,
		"JSON": true, "HTTP": true, "Env": true, "Process": true,
	}

	data, err := runtime.SerializeGlobals(interp.globals, builtinNames)
	if err != nil {
		return fmt.Errorf("serialization failed: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("cannot create directory: %w", err)
	}

	return os.WriteFile(path, data, 0644)
}

// LoadImage reads a JSON image file and restores user-defined globals into the
// interpreter's environment. Methods and blocks are re-parsed from their saved
// source text so they get working Fn closures.
func (interp *Interpreter) LoadImage(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	methodRebuilder := func(source string, env *runtime.Env) (*runtime.NtMethod, error) {
		return interp.rebuildMethod(source, env)
	}

	blockRebuilder := func(source string, captures map[string]runtime.Object) (*runtime.NtBlock, error) {
		wrapped := "let __b__ = " + source
		tokens, err := lexer.TokenizeFile(path, wrapped)
		if err != nil {
			return nil, fmt.Errorf("tokenize block source: %w", err)
		}
		prog, errs := parser.Parse(tokens)
		if len(errs) > 0 {
			return nil, fmt.Errorf("parse block source: %w", errs[0])
		}
		if len(prog.Decls) == 0 {
			return nil, fmt.Errorf("no declarations in block source")
		}
		letDecl, ok := prog.Decls[0].(*parser.LetDecl)
		if !ok {
			return nil, fmt.Errorf("expected let declaration wrapping block")
		}
		blockLit, ok := letDecl.Value.(*parser.BlockLit)
		if !ok {
			return nil, fmt.Errorf("expected block literal, got %T", letDecl.Value)
		}
		captureEnv := runtime.NewEnv(interp.globals)
		for name, val := range captures {
			captureEnv.Define(name, val, true)
		}
		block := interp.evalBlock(blockLit, captureEnv)
		block.Source = source
		return block, nil
	}

	return runtime.DeserializeGlobals(data, interp.globals, methodRebuilder, blockRebuilder)
}

// TestResult records the outcome of a single test method execution.
type TestResult struct {
	ClassName  string
	MethodName string
	Passed     bool
	IsError    bool
	Message    string
	Duration   time.Duration
}

// RunTests discovers all TestCase subclasses in globals, runs their test
// methods through the setUp/test/tearDown lifecycle, and prints results.
// Returns the number of failures + errors. If filter is non-empty, only
// tests matching the filter string are run.
func (interp *Interpreter) RunTests(verbose bool, filter string) int {
	testCaseVal, err := interp.globals.Get("TestCase")
	if err != nil {
		fmt.Fprintf(interp.output, "TestCase class not found\n")
		return 1
	}
	testCaseClass, ok := testCaseVal.(*runtime.NtClass)
	if !ok {
		fmt.Fprintf(interp.output, "TestCase is not a class\n")
		return 1
	}

	// Collect test classes from globals.
	var testClasses []*runtime.NtClass
	for _, b := range interp.globals.ExportBindings() {
		cls, ok := b.Value.(*runtime.NtClass)
		if !ok {
			continue
		}
		if isSubclassOf(cls, testCaseClass) {
			testClasses = append(testClasses, cls)
		}
	}

	sort.Slice(testClasses, func(i, j int) bool {
		return testClasses[i].Name < testClasses[j].Name
	})

	var allResults []TestResult
	var dotBuf bytes.Buffer

	for _, cls := range testClasses {
		results := interp.runTestClass(cls, verbose, filter, &dotBuf)
		allResults = append(allResults, results...)
	}

	interp.printTestSummary(allResults, verbose, &dotBuf)

	failures := 0
	for _, r := range allResults {
		if !r.Passed {
			failures++
		}
	}
	return failures
}

// matchesFilter checks whether a test identified by className and methodName
// matches the given filter string. An empty filter matches everything. A filter
// containing "." is matched against "ClassName.methodName". Otherwise the
// filter is checked against both className and methodName independently.
func matchesFilter(className, methodName, filter string) bool {
	if filter == "" {
		return true
	}
	if strings.Contains(filter, ".") {
		return strings.Contains(className+"."+methodName, filter)
	}
	return strings.Contains(className, filter) || strings.Contains(methodName, filter)
}

// isSubclassOf returns true if cls has ancestor anywhere in its superclass chain.
func isSubclassOf(cls, ancestor *runtime.NtClass) bool {
	current := cls.Superclass
	for current != nil {
		if current == ancestor {
			return true
		}
		current = current.Superclass
	}
	return false
}

// runTestClass runs all test methods on a single test class and returns results.
func (interp *Interpreter) runTestClass(cls *runtime.NtClass, verbose bool, filter string, dotBuf *bytes.Buffer) []TestResult {
	// Collect test method names from this class only (not inherited).
	var testNames []string
	for name := range cls.Methods {
		if strings.HasPrefix(name, "test") {
			testNames = append(testNames, name)
		}
	}
	sort.Strings(testNames)

	if filter != "" {
		var filtered []string
		for _, name := range testNames {
			if matchesFilter(cls.Name, name, filter) {
				filtered = append(filtered, name)
			}
		}
		testNames = filtered
	}
	if len(testNames) == 0 {
		return nil
	}

	// Call setUpAll on metaclass if defined.
	if cls.MetaClass != nil {
		if m, ok := cls.MetaClass.Lookup("setUpAll"); ok {
			m.Fn(cls, nil) //nolint:errcheck
		}
	}

	var results []TestResult
	for _, name := range testNames {
		method, _ := cls.Lookup(name)
		result := interp.runSingleTest(cls, name, method, verbose)
		results = append(results, result)

		if !verbose {
			if result.IsError {
				dotBuf.WriteString("E")
			} else if !result.Passed {
				dotBuf.WriteString("F")
			} else {
				dotBuf.WriteString(".")
			}
		}
	}

	// Call tearDownAll on metaclass if defined.
	if cls.MetaClass != nil {
		if m, ok := cls.MetaClass.Lookup("tearDownAll"); ok {
			m.Fn(cls, nil) //nolint:errcheck
		}
	}

	return results
}

// runSingleTest creates an instance, runs setUp/test/tearDown, and returns the result.
func (interp *Interpreter) runSingleTest(cls *runtime.NtClass, methodName string, method *runtime.NtMethod, verbose bool) TestResult {
	result := TestResult{
		ClassName:  cls.Name,
		MethodName: methodName,
		Passed:     true,
	}
	start := time.Now()

	// Create instance via alloc.
	inst, allocErr := cls.Send("alloc", nil)
	if allocErr != nil {
		result.Duration = time.Since(start)
		result.Passed = false
		result.IsError = true
		result.Message = fmt.Sprintf("alloc failed: %v", allocErr)
		if verbose {
			dur := fmt.Sprintf("(%.3fs)", result.Duration.Seconds())
			fmt.Fprintf(interp.output, "  ERROR %s.%s %s - %s\n", cls.Name, methodName, dur, result.Message)
		}
		return result
	}

	// Run setUp.
	setUpFailed := false
	if setUp, ok := cls.Lookup("setUp"); ok {
		_, setUpErr := setUp.Fn(inst, nil)
		if setUpErr != nil {
			setUpFailed = true
			result.Passed = false
			result.IsError = true
			result.Message = fmt.Sprintf("setUp failed: %v", setUpErr)
		}
	}

	// Run test method (skip if setUp failed).
	if !setUpFailed {
		_, testErr := method.Fn(inst, nil)
		if testErr != nil {
			result.Passed = false
			if ts, ok := testErr.(*ThrowSignal); ok {
				if isAssertionError(ts.Value) {
					result.Message = ts.Value.String()
				} else {
					result.IsError = true
					result.Message = fmt.Sprintf("unexpected exception: %s", ts.Value.String())
				}
			} else if _, ok := testErr.(*RuntimeError); ok {
				result.IsError = true
				result.Message = testErr.Error()
			} else {
				result.IsError = true
				result.Message = testErr.Error()
			}
		}
	}

	// Always run tearDown.
	if tearDown, ok := cls.Lookup("tearDown"); ok {
		tearDown.Fn(inst, nil) //nolint:errcheck
	}

	result.Duration = time.Since(start)

	if verbose {
		dur := fmt.Sprintf("(%.3fs)", result.Duration.Seconds())
		if result.IsError {
			fmt.Fprintf(interp.output, "  ERROR %s.%s %s - %s\n", cls.Name, methodName, dur, result.Message)
		} else if !result.Passed {
			fmt.Fprintf(interp.output, "  FAIL  %s.%s %s - %s\n", cls.Name, methodName, dur, result.Message)
		} else {
			fmt.Fprintf(interp.output, "  PASS  %s.%s %s\n", cls.Name, methodName, dur)
		}
	}

	return result
}

// isAssertionError checks whether an Object is an NtInstance of AssertionError.
func isAssertionError(obj runtime.Object) bool {
	inst, ok := obj.(*runtime.NtInstance)
	if !ok {
		return false
	}
	return inst.Cls.Name == "AssertionError"
}

// printTestSummary outputs the final test report.
func (interp *Interpreter) printTestSummary(results []TestResult, verbose bool, dotBuf *bytes.Buffer) {
	passed := 0
	failed := 0
	errors := 0
	var failures []TestResult

	for _, r := range results {
		if r.Passed {
			passed++
		} else if r.IsError {
			errors++
			failures = append(failures, r)
		} else {
			failed++
			failures = append(failures, r)
		}
	}

	if !verbose {
		fmt.Fprintf(interp.output, "%s\n", dotBuf.String())
		for _, f := range failures {
			label := "FAIL"
			if f.IsError {
				label = "ERROR"
			}
			fmt.Fprintf(interp.output, "%s: %s.%s - %s\n", label, f.ClassName, f.MethodName, f.Message)
		}
	}

	var totalDuration time.Duration
	for _, r := range results {
		totalDuration += r.Duration
	}

	total := len(results)
	parts := []string{fmt.Sprintf("%d passed", passed)}
	if failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", failed))
	}
	if errors > 0 {
		parts = append(parts, fmt.Sprintf("%d error", errors))
	}
	fmt.Fprintf(interp.output, "%s (%d tests) in %.3fs\n", strings.Join(parts, ", "), total, totalDuration.Seconds())
}
