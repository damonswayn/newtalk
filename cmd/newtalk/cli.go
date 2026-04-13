package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/damonswayn/newtalk/internal/interpreter"
)

type cliCommand string

const (
	commandREPL   cliCommand = "repl"
	commandRun    cliCommand = "run"
	commandTest   cliCommand = "test"
	commandFormat cliCommand = "fmt"
	commandCheck  cliCommand = "check"
)

type cliConfig struct {
	Command   cliCommand
	Script    string
	ImagePath string
	NoImage   bool
	Debug     debugOptions
	Test      testCommand
	Format    fileCommand
	Check     fileCommand
}

type debugOptions struct {
	Trace     bool
	TraceSpec string
	DumpAST   bool
}

type testCommand struct {
	Verbose bool
	Filter  string
	Files   []string
}

type fileCommand struct {
	Files []string
}

func parseCLIArgs(args []string) (cliConfig, error) {
	config := cliConfig{Command: commandREPL}

	globalArgs, remainingArgs, err := extractKnownFlags(args, map[string]bool{
		"--image":    true,
		"--no-image": false,
		"--debug":    false,
		"--dump-ast": false,
		"--trace":    true,
	})
	if err != nil {
		return cliConfig{}, err
	}

	globalFlags := newFlagSet("newtalk")
	globalFlags.StringVar(&config.ImagePath, "image", "", "")
	globalFlags.BoolVar(&config.NoImage, "no-image", false, "")
	globalFlags.BoolVar(&config.Debug.Trace, "debug", false, "")
	globalFlags.StringVar(&config.Debug.TraceSpec, "trace", "", "")
	globalFlags.BoolVar(&config.Debug.DumpAST, "dump-ast", false, "")
	if err := globalFlags.Parse(globalArgs); err != nil {
		return cliConfig{}, err
	}
	if config.Debug.Trace && config.Debug.TraceSpec == "" {
		config.Debug.TraceSpec = "all"
	}
	if config.Debug.TraceSpec != "" {
		config.Debug.Trace = true
	}
	if err := interpreter.ValidateTraceSpec(config.Debug.TraceSpec); err != nil {
		return cliConfig{}, err
	}

	if len(remainingArgs) == 0 {
		return config, nil
	}

	switch remainingArgs[0] {
	case string(commandTest):
		config.Command = commandTest
		config.Test, err = parseTestCommand(remainingArgs[1:])
		if err != nil {
			return cliConfig{}, err
		}
	case string(commandFormat):
		config.Command = commandFormat
		config.Format = fileCommand{Files: remainingArgs[1:]}
	case string(commandCheck):
		config.Command = commandCheck
		config.Check = fileCommand{Files: remainingArgs[1:]}
	default:
		config.Command = commandRun
		config.Script = remainingArgs[0]
	}

	return config, nil
}

func parseTestCommand(args []string) (testCommand, error) {
	flagArgs, files, err := extractKnownFlags(args, map[string]bool{
		"-v":      false,
		"-filter": true,
	})
	if err != nil {
		return testCommand{}, err
	}

	config := testCommand{}
	testFlags := newFlagSet("test")
	testFlags.BoolVar(&config.Verbose, "v", false, "")
	testFlags.StringVar(&config.Filter, "filter", "", "")
	if err := testFlags.Parse(flagArgs); err != nil {
		return testCommand{}, err
	}
	config.Files = files
	return config, nil
}

func extractKnownFlags(args []string, flags map[string]bool) ([]string, []string, error) {
	flagArgs := make([]string, 0, len(args))
	remainingArgs := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		takesValue, ok := flags[arg]
		if !ok {
			remainingArgs = append(remainingArgs, arg)
			continue
		}

		flagArgs = append(flagArgs, arg)
		if !takesValue {
			continue
		}
		if i+1 >= len(args) {
			return nil, nil, fmt.Errorf("flag needs a value: %s", arg)
		}

		flagArgs = append(flagArgs, args[i+1])
		i++
	}

	return flagArgs, remainingArgs, nil
}

func newFlagSet(name string) *flag.FlagSet {
	flagSet := flag.NewFlagSet(name, flag.ContinueOnError)
	flagSet.SetOutput(io.Discard)
	return flagSet
}
