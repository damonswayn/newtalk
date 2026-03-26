package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/damonswayn/newtalk/internal/interpreter"
	"github.com/damonswayn/newtalk/internal/runtime"
)

func runREPL() {
	reader := bufio.NewReader(os.Stdin)
	interp := interpreter.New(os.Stdout, reader)
	cwd, _ := os.Getwd()
	interp.SetBaseDir(cwd)
	fmt.Println("Newtalk REPL (type :quit to exit)")

	for {
		fmt.Print(">> ")
		input, err := readREPLLine(reader)
		if err != nil {
			if err == io.EOF {
				fmt.Println()
				return
			}
			fmt.Fprintf(os.Stderr, "read error: %v\n", err)
			return
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == ":quit" {
			return
		}

		result, evalErr := interp.Eval(input)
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
					result, evalErr = interp.Eval(input)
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
				fmt.Fprintf(os.Stderr, "error: %v\n", evalErr)
				continue
			}
		}

		if result != nil {
			if _, ok := result.(*runtime.NtNil); !ok {
				fmt.Println(result.String())
			}
		}
	}
}

func readREPLLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimRight(line, "\n\r"), nil
}
