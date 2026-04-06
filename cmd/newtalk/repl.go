package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/damonswayn/newtalk/internal/interpreter"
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

func runREPL() {
	reader := bufio.NewReader(os.Stdin)
	interp, err := interpreter.New(os.Stdout, reader)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error initializing interpreter: %v\n", err)
		return
	}
	cwd, _ := os.Getwd()
	interp.SetBaseDir(cwd)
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

	if !noImage {
		if err := interp.SaveImage(imagePath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to save image: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "Saved image to %s\n", imagePath)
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
