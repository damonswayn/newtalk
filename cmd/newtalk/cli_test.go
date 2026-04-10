package main

import "testing"

func TestParseCLIArgsDefaultsToREPL(t *testing.T) {
	config, err := parseCLIArgs(nil)
	if err != nil {
		t.Fatalf("parseCLIArgs returned error: %v", err)
	}

	if config.Command != commandREPL {
		t.Fatalf("command = %q, want %q", config.Command, commandREPL)
	}
	if config.NoImage {
		t.Fatal("NoImage should default to false")
	}
	if config.ImagePath != "" {
		t.Fatalf("ImagePath = %q, want empty", config.ImagePath)
	}
	if config.Debug.Trace {
		t.Fatal("Debug.Trace should default to false")
	}
	if config.Debug.TraceSpec != "" {
		t.Fatalf("Debug.TraceSpec = %q, want empty", config.Debug.TraceSpec)
	}
	if config.Debug.DumpAST {
		t.Fatal("Debug.DumpAST should default to false")
	}
}

func TestParseCLIArgsParsesGlobalFlagsAnywhere(t *testing.T) {
	config, err := parseCLIArgs([]string{"test", "--trace", "call,send", "--no-image", "-v", "--dump-ast", "--image", "/tmp/image.json", "examples/language_test.nt"})
	if err != nil {
		t.Fatalf("parseCLIArgs returned error: %v", err)
	}

	if config.Command != commandTest {
		t.Fatalf("command = %q, want %q", config.Command, commandTest)
	}
	if !config.NoImage {
		t.Fatal("NoImage should be true")
	}
	if config.ImagePath != "/tmp/image.json" {
		t.Fatalf("ImagePath = %q, want %q", config.ImagePath, "/tmp/image.json")
	}
	if !config.Debug.Trace {
		t.Fatal("Debug.Trace should be true")
	}
	if config.Debug.TraceSpec != "call,send" {
		t.Fatalf("Debug.TraceSpec = %q, want %q", config.Debug.TraceSpec, "call,send")
	}
	if !config.Debug.DumpAST {
		t.Fatal("Debug.DumpAST should be true")
	}
	if !config.Test.Verbose {
		t.Fatal("Verbose should be true")
	}
	if len(config.Test.Files) != 1 || config.Test.Files[0] != "examples/language_test.nt" {
		t.Fatalf("Test.Files = %#v, want [examples/language_test.nt]", config.Test.Files)
	}
}

func TestParseCLIArgsTreatsUnknownCommandAsScript(t *testing.T) {
	config, err := parseCLIArgs([]string{"examples/hello.nt"})
	if err != nil {
		t.Fatalf("parseCLIArgs returned error: %v", err)
	}

	if config.Command != commandRun {
		t.Fatalf("command = %q, want %q", config.Command, commandRun)
	}
	if config.Script != "examples/hello.nt" {
		t.Fatalf("Script = %q, want %q", config.Script, "examples/hello.nt")
	}
}

func TestParseCLIArgsParsesCheckCommandFiles(t *testing.T) {
	config, err := parseCLIArgs([]string{"check", "a.nt", "b.nt"})
	if err != nil {
		t.Fatalf("parseCLIArgs returned error: %v", err)
	}

	if config.Command != commandCheck {
		t.Fatalf("command = %q, want %q", config.Command, commandCheck)
	}
	if len(config.Check.Files) != 2 {
		t.Fatalf("Check.Files = %#v, want 2 files", config.Check.Files)
	}
}

func TestParseCLIArgsRejectsMissingImagePath(t *testing.T) {
	_, err := parseCLIArgs([]string{"--image"})
	if err == nil {
		t.Fatal("expected error for missing --image value")
	}
}

func TestParseCLIArgsDebugDefaultsTraceSpecToAll(t *testing.T) {
	config, err := parseCLIArgs([]string{"--debug", "examples/hello.nt"})
	if err != nil {
		t.Fatalf("parseCLIArgs returned error: %v", err)
	}
	if config.Debug.TraceSpec != "all" {
		t.Fatalf("Debug.TraceSpec = %q, want %q", config.Debug.TraceSpec, "all")
	}
}

func TestParseCLIArgsRejectsUnknownTraceCategory(t *testing.T) {
	_, err := parseCLIArgs([]string{"--trace", "bogus", "examples/hello.nt"})
	if err == nil {
		t.Fatal("expected error for unknown trace category")
	}
}
