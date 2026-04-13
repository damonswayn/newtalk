package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/lexer"
	"github.com/damonswayn/newtalk/internal/parser"
	"github.com/damonswayn/newtalk/internal/runtime"
)

var (
	imagePath string
	noImage   bool
)

func defaultImagePath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".newtalk", "image.json")
}

func runREPL(debug debugOptions) {
	reader := bufio.NewReader(os.Stdin)
	interp, err := interpreter.New(os.Stdout, reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing interpreter: %v\n", err)
		return
	}
	interp.SetDebugTrace(debug.TraceSpec, debug.DumpAST, os.Stderr)
	cwd, _ := os.Getwd()
	interp.SetBaseDir(cwd)
	sources := newSourceLoader()
	var lastErr error
	fmt.Println("Newtalk REPL (type :quit to exit)")

	if !noImage {
		if imagePath == "" {
			imagePath = defaultImagePath()
		}
		if _, err := os.Stat(imagePath); err == nil {
			if err := interp.LoadImage(imagePath); err != nil {
				fmt.Fprintf(os.Stderr, "warning: failed to load image: %v\n", err)
			} else {
				fmt.Fprintf(os.Stderr, "Loaded image from %s\n", imagePath)
			}
		}
	}

	for {
		fmt.Print(">> ")
		input, err := readREPLLine(reader)
		if err != nil {
			if err == io.EOF {
				fmt.Println()
				break
			}
			fmt.Fprintf(os.Stderr, "read error: %v\n", err)
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if handleREPLDebugCommand(interp, &debug, input, sources, lastErr) {
			continue
		}

		if strings.HasPrefix(input, ":save") {
			savePath := strings.TrimSpace(strings.TrimPrefix(input, ":save"))
			if savePath == "" {
				savePath = imagePath
			}
			if err := interp.SaveImage(savePath); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
			} else {
				fmt.Fprintf(os.Stderr, "Saved to %s\n", savePath)
			}
			continue
		}
		if strings.HasPrefix(input, ":load") {
			loadPath := strings.TrimSpace(strings.TrimPrefix(input, ":load"))
			if loadPath == "" {
				loadPath = imagePath
			}
			if err := interp.LoadImage(loadPath); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
			} else {
				fmt.Fprintf(os.Stderr, "Loaded from %s\n", loadPath)
			}
			continue
		}
		if input == ":clear" {
			os.Remove(imagePath)
			fmt.Fprintf(os.Stderr, "Image cleared\n")
			continue
		}
		if input == ":quit" {
			break
		}

		sources.Add("<repl>", input)
		result, evalErr := interp.EvalNamed("<repl>", input)
		if evalErr != nil {
			errMsg := evalErr.Error()
			// Check for incomplete input (EOF-related parse errors).
			if strings.Contains(errMsg, "expected") && strings.Contains(errMsg, "EOF") {
				// Multi-line continuation.
				for {
					fmt.Print(".. ")
					line, lineErr := readREPLLine(reader)
					if lineErr != nil {
						break
					}
					input += "\n" + line
					sources.Add("<repl>", input)
					result, evalErr = interp.EvalNamed("<repl>", input)
					if evalErr == nil {
						break
					}
					newMsg := evalErr.Error()
					if !(strings.Contains(newMsg, "expected") && strings.Contains(newMsg, "EOF")) {
						break
					}
				}
			}
			if evalErr != nil {
				lastErr = evalErr
				printCLIError(os.Stderr, "error", evalErr, sources)
				continue
			}
		}
		lastErr = nil

		if result != nil {
			if _, ok := result.(*runtime.NtNil); !ok {
				fmt.Println(result.String())
			}
		}
	}

	if !noImage {
		if err := interp.SaveImage(imagePath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to save image: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "Saved image to %s\n", imagePath)
		}
	}
}

func handleREPLDebugCommand(interp *interpreter.Interpreter, debug *debugOptions, input string, sources *sourceLoader, lastErr error) bool {
	switch {
	case strings.HasPrefix(input, ":ast "):
		source := strings.TrimSpace(strings.TrimPrefix(input, ":ast"))
		sources.Add("<repl>", source)
		tokens, err := lexer.TokenizeFile("<repl>", source)
		if err != nil {
			printCLIError(os.Stderr, "lexer error", err, sources)
			return true
		}
		prog, errs := parser.Parse(tokens)
		if len(errs) > 0 {
			for _, e := range errs {
				printCLIError(os.Stderr, "parser error", e, sources)
			}
			return true
		}
		fmt.Fprintf(os.Stderr, "debug: AST\n%s\n", parser.DumpProgram(prog))
		return true
	case strings.HasPrefix(input, ":tokens "):
		source := strings.TrimSpace(strings.TrimPrefix(input, ":tokens"))
		sources.Add("<repl>", source)
		tokens, err := lexer.TokenizeFile("<repl>", source)
		if err != nil {
			printCLIError(os.Stderr, "lexer error", err, sources)
			return true
		}
		for _, tok := range tokens {
			fmt.Fprintln(os.Stderr, tok.String())
		}
		return true
	case input == ":stack":
		if lastErr == nil {
			fmt.Fprintln(os.Stderr, "no recorded runtime error")
			return true
		}
		var runtimeErr *interpreter.RuntimeError
		if !errors.As(lastErr, &runtimeErr) {
			fmt.Fprintln(os.Stderr, "no stack trace available")
			return true
		}
		printCLIError(os.Stderr, "stack", runtimeErr, sources)
		return true
	case input == ":frames":
		if lastErr == nil {
			fmt.Fprintln(os.Stderr, "no recorded runtime error")
			return true
		}
		var runtimeErr *interpreter.RuntimeError
		if !errors.As(lastErr, &runtimeErr) {
			fmt.Fprintln(os.Stderr, "no stack trace available")
			return true
		}
		if len(runtimeErr.Stack) == 0 {
			fmt.Fprintln(os.Stderr, "no frames recorded")
			return true
		}
		for i, frame := range runtimeErr.Stack {
			fmt.Fprintln(os.Stderr, renderFrameSummary(i, frame))
		}
		return true
	case strings.HasPrefix(input, ":frame "):
		frame, ok := replFrameByIndex(input, ":frame", lastErr)
		if !ok {
			return true
		}
		fmt.Fprintln(os.Stderr, renderFrameDetail(frame.index, frame.frame))
		return true
	case strings.HasPrefix(input, ":locals "):
		frame, ok := replFrameByIndex(input, ":locals", lastErr)
		if !ok {
			return true
		}
		fmt.Fprintln(os.Stderr, renderFrameLocals(frame.index, frame.frame))
		return true
	case strings.HasPrefix(input, ":trace"):
		arg := strings.TrimSpace(strings.TrimPrefix(input, ":trace"))
		switch arg {
		case "":
			if debug.TraceSpec == "" {
				fmt.Fprintln(os.Stderr, "trace: off")
			} else {
				fmt.Fprintf(os.Stderr, "trace: %s\n", debug.TraceSpec)
			}
		case "off":
			debug.Trace = false
			debug.TraceSpec = ""
			interp.SetDebugTrace("", debug.DumpAST, os.Stderr)
			fmt.Fprintln(os.Stderr, "trace: off")
		case "on":
			debug.Trace = true
			debug.TraceSpec = "all"
			interp.SetDebugTrace(debug.TraceSpec, debug.DumpAST, os.Stderr)
			fmt.Fprintln(os.Stderr, "trace: all")
		default:
			if err := interpreter.ValidateTraceSpec(arg); err != nil {
				fmt.Fprintf(os.Stderr, "trace error: %v\n", err)
				return true
			}
			debug.Trace = true
			debug.TraceSpec = arg
			interp.SetDebugTrace(debug.TraceSpec, debug.DumpAST, os.Stderr)
			fmt.Fprintf(os.Stderr, "trace: %s\n", debug.TraceSpec)
		}
		return true
	default:
		return false
	}
}

type indexedFrame struct {
	index int
	frame interpreter.CallFrame
}

func replFrameByIndex(input string, command string, lastErr error) (indexedFrame, bool) {
	var runtimeErr *interpreter.RuntimeError
	if lastErr == nil {
		fmt.Fprintln(os.Stderr, "no recorded runtime error")
		return indexedFrame{}, false
	}
	if !errors.As(lastErr, &runtimeErr) {
		fmt.Fprintln(os.Stderr, "no stack trace available")
		return indexedFrame{}, false
	}

	indexText := strings.TrimSpace(strings.TrimPrefix(input, command))
	index, err := strconv.Atoi(indexText)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s error: invalid frame index %q\n", strings.TrimPrefix(command, ":"), indexText)
		return indexedFrame{}, false
	}
	if index < 0 || index >= len(runtimeErr.Stack) {
		fmt.Fprintf(os.Stderr, "%s error: frame index %d out of range\n", strings.TrimPrefix(command, ":"), index)
		return indexedFrame{}, false
	}

	return indexedFrame{index: index, frame: runtimeErr.Stack[index]}, true
}

func readREPLLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimRight(line, "\n\r"), nil
}
