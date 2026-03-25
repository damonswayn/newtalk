package parser

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/damonswayn/newtalk/internal/lexer"
)

func projectRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func TestParseExampleFiles(t *testing.T) {
	examples := []struct {
		file      string
		wantDecls int
	}{
		{"hello.nt", 3},
		{"point.nt", 5},     // class + 4 let decls
		{"fibonacci.nt", 3}, // let (block) + func + let (array)
	}

	root := projectRoot()

	for _, tt := range examples {
		t.Run(tt.file, func(t *testing.T) {
			path := filepath.Join(root, "examples", tt.file)
			source, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to read %s: %v", tt.file, err)
			}

			tokens, err := lexer.Tokenize(string(source))
			if err != nil {
				t.Fatalf("lexer error in %s: %v", tt.file, err)
			}

			prog, err := Parse(tokens)
			if err != nil {
				t.Fatalf("parser error in %s: %v", tt.file, err)
			}

			if len(prog.Decls) != tt.wantDecls {
				t.Errorf("%s: expected %d decls, got %d", tt.file, tt.wantDecls, len(prog.Decls))
				for i, d := range prog.Decls {
					t.Logf("  decl[%d]: %T", i, d)
				}
			}
		})
	}
}

func TestParsePointClassStructure(t *testing.T) {
	root := projectRoot()
	source, err := os.ReadFile(filepath.Join(root, "examples", "point.nt"))
	if err != nil {
		t.Fatalf("failed to read point.nt: %v", err)
	}

	tokens, err := lexer.Tokenize(string(source))
	if err != nil {
		t.Fatalf("lexer error: %v", err)
	}

	prog, err := Parse(tokens)
	if err != nil {
		t.Fatalf("parser error: %v", err)
	}

	// First decl should be ClassDecl for Point
	cls, ok := prog.Decls[0].(*ClassDecl)
	if !ok {
		t.Fatalf("expected *ClassDecl, got %T", prog.Decls[0])
	}
	if cls.Name != "Point" {
		t.Errorf("class name: got %q, want %q", cls.Name, "Point")
	}
	if len(cls.InstanceVars) != 2 {
		t.Errorf("instance vars: got %d, want 2", len(cls.InstanceVars))
	}
	if len(cls.Methods) != 5 {
		t.Errorf("methods: got %d, want 5", len(cls.Methods))
	}

	// Check method selectors
	expectedSelectors := []string{"new", "init", "other:", "+", "toString"}
	expectedClassFunc := []bool{true, false, false, false, false}

	for i, m := range cls.Methods {
		if i >= len(expectedSelectors) {
			break
		}
		if m.Selector != expectedSelectors[i] {
			t.Errorf("method[%d] selector: got %q, want %q", i, m.Selector, expectedSelectors[i])
		}
		if m.IsClassFunc != expectedClassFunc[i] {
			t.Errorf("method[%d] isClassFunc: got %v, want %v", i, m.IsClassFunc, expectedClassFunc[i])
		}
	}
}
