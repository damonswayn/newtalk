package interpreter

import (
	"io"
	"strings"
	"testing"

	"github.com/damonswayn/newtalk/internal/runtime"
)

// ---------------------------------------------------------------------------
// Verify that stdlib.nt is loaded at interpreter startup and that the
// stdlib methods are registered on the built-in class objects.
// ---------------------------------------------------------------------------

func TestStdlibLoadsWithoutPanic(t *testing.T) {
	// If we get here, stdlib initialization succeeded.
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	if interp == nil {
		t.Fatal("New returned nil")
	}
}

func TestNewReturnsStdlibLoadError(t *testing.T) {
	interp, err := newWithStdlibSource(io.Discard, strings.NewReader(""), "let x = (")
	if err == nil {
		t.Fatal("expected stdlib load error, got nil")
	}
	if interp != nil {
		t.Fatal("expected nil interpreter on stdlib load error")
	}
}

func TestMustNewPanicsOnStdlibLoadError(t *testing.T) {
	original := stdlibSource
	stdlibSource = "let x = ("
	defer func() {
		stdlibSource = original
	}()

	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("expected panic from MustNew")
		}
		msg := recovered.(string)
		if !strings.Contains(msg, "failed to create interpreter") {
			t.Fatalf("unexpected panic message: %q", msg)
		}
	}()

	MustNew(io.Discard, strings.NewReader(""))
}

func TestStdlibArrayMethodsRegistered(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	arrayClass := builtinClass(t, interp, "Array")
	expected := []string{"map", "filter", "reject", "reduce", "inject", "first", "last", "isEmpty",
		"flatMap", "contains", "detect", "anySatisfy", "allSatisfy", "indexOf", "toArray",
		"reverse", "zip", "iterator"}
	for _, sel := range expected {
		if _, ok := arrayClass.Lookup(sel); !ok {
			t.Errorf("Array class missing method %q", sel)
		}
	}
}

func TestStdlibIntegerMethodsRegistered(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	integerClass := builtinClass(t, interp, "Integer")
	expected := []string{"abs", "min", "max"}
	for _, sel := range expected {
		if _, ok := integerClass.Lookup(sel); !ok {
			t.Errorf("Integer class missing stdlib method %q", sel)
		}
	}
}

func TestStdlibFloatMethodsRegistered(t *testing.T) {
	interp := newTestInterpreter(t, io.Discard, strings.NewReader(""))
	floatClass := builtinClass(t, interp, "Float")
	expected := []string{"abs", "min", "max"}
	for _, sel := range expected {
		if _, ok := floatClass.Lookup(sel); !ok {
			t.Errorf("Float class missing stdlib method %q", sel)
		}
	}
}

func builtinClass(t *testing.T, interp *Interpreter, name string) *runtime.NtClass {
	t.Helper()

	obj, err := interp.Globals().Get(name)
	if err != nil {
		t.Fatalf("missing builtin class %q: %v", name, err)
	}

	cls, ok := obj.(*runtime.NtClass)
	if !ok {
		t.Fatalf("%s is %T, want *runtime.NtClass", name, obj)
	}

	return cls
}

// ---------------------------------------------------------------------------
// Verify stdlib methods work end-to-end through the interpreter pipeline.
// These methods are defined in stdlib.nt and served via class method tables.
// ---------------------------------------------------------------------------

func TestStdlibMethodsEndToEnd(t *testing.T) {
	t.Run("Array.map", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3].map((x) => x * 10).at(1)
		`), 20)
	})

	t.Run("Array.filter", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3, 4].filter((x) => x > 2).length
		`), 2)
	})

	t.Run("Array.reduce", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3].reduce(0, (acc, x) => acc + x)
		`), 6)
	})

	t.Run("Array.inject", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3].inject(0, (acc, x) => acc + x)
		`), 6)
	})

	t.Run("Array.first", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [10, 20, 30].first
		`), 10)
	})

	t.Run("Array.last", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [10, 20, 30].last
		`), 30)
	})

	t.Run("Array.isEmpty", func(t *testing.T) {
		assertBool(t, evalProgram(t, `
			let _r = [].isEmpty
		`), true)
	})

	t.Run("Array.isEmpty_false", func(t *testing.T) {
		assertBool(t, evalProgram(t, `
			let _r = [1].isEmpty
		`), false)
	})

	t.Run("Array.detect", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3, 4].detect((x) => x > 2)
		`), 3)
	})

	t.Run("Array.detect_nil", func(t *testing.T) {
		assertNil(t, evalProgram(t, `
			let _r = [1, 2].detect((x) => x > 10)
		`))
	})

	t.Run("Array.reject", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3, 4].reject((x) => x % 2 == 0).length
		`), 2)
	})

	t.Run("Array.anySatisfy", func(t *testing.T) {
		assertBool(t, evalProgram(t, `
			let _r = [1, 2, 3].anySatisfy((x) => x > 2)
		`), true)
	})

	t.Run("Array.allSatisfy", func(t *testing.T) {
		assertBool(t, evalProgram(t, `
			let _r = [1, 2, 3].allSatisfy((x) => x > 0)
		`), true)
	})

	t.Run("Integer.abs_positive", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = 5.abs
		`), 5)
	})

	t.Run("Integer.abs_negative", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = (-7).abs
		`), 7)
	})

	t.Run("Integer.min", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = 3.min(5)
		`), 3)
	})

	t.Run("Integer.max", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = 3.max(5)
		`), 5)
	})

	t.Run("Float.abs_positive", func(t *testing.T) {
		assertFloat(t, evalProgram(t, `
			let _r = 2.5.abs
		`), 2.5)
	})

	t.Run("Float.abs_negative", func(t *testing.T) {
		assertFloat(t, evalProgram(t, `
			let _r = (-3.7).abs
		`), 3.7)
	})

	t.Run("Float.min", func(t *testing.T) {
		assertFloat(t, evalProgram(t, `
			let _r = 1.5.min(2.5)
		`), 1.5)
	})

	t.Run("Float.max", func(t *testing.T) {
		assertFloat(t, evalProgram(t, `
			let _r = 1.5.max(2.5)
		`), 2.5)
	})
}

// ---------------------------------------------------------------------------
// Array.first / Array.last on empty arrays should return nil.
// ---------------------------------------------------------------------------

func TestStdlibArrayFirstEmpty(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let _r = [].first
	`))
}

func TestStdlibArrayLastEmpty(t *testing.T) {
	assertNil(t, evalProgram(t, `
		let _r = [].last
	`))
}

func TestStdlibChainedOperations(t *testing.T) {
	// Chain map → filter → reduce, all served from stdlib.nt
	assertInt(t, evalProgram(t, `
		let _r = [1, 2, 3, 4, 5]
			.map((x) => x * 2)
			.filter((x) => x > 4)
			.reduce(0, (acc, x) => acc + x)
	`), 24) // [2,4,6,8,10] → [6,8,10] → 24
}

func TestStdlibIntegerAbsChain(t *testing.T) {
	assertInt(t, evalProgram(t, `
		var x = -10
		let _r = x.abs.min(5)
	`), 5) // abs(-10) = 10, min(10, 5) = 5
}
