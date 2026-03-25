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
	// New() panics if stdlib fails to load. If we get here, it loaded fine.
	interp := New(io.Discard, strings.NewReader(""))
	if interp == nil {
		t.Fatal("New returned nil")
	}
}

func TestStdlibArrayMethodsRegistered(t *testing.T) {
	New(io.Discard, strings.NewReader(""))
	expected := []string{"map", "filter", "reduce", "first", "last", "isEmpty"}
	for _, sel := range expected {
		if _, ok := runtime.ArrayClass.Lookup(sel); !ok {
			t.Errorf("ArrayClass missing stdlib method %q", sel)
		}
	}
}

func TestStdlibIntegerMethodsRegistered(t *testing.T) {
	New(io.Discard, strings.NewReader(""))
	expected := []string{"abs", "min", "max"}
	for _, sel := range expected {
		if _, ok := runtime.IntegerClass.Lookup(sel); !ok {
			t.Errorf("IntegerClass missing stdlib method %q", sel)
		}
	}
}

func TestStdlibFloatMethodsRegistered(t *testing.T) {
	New(io.Discard, strings.NewReader(""))
	expected := []string{"abs", "min", "max"}
	for _, sel := range expected {
		if _, ok := runtime.FloatClass.Lookup(sel); !ok {
			t.Errorf("FloatClass missing stdlib method %q", sel)
		}
	}
}

// ---------------------------------------------------------------------------
// Verify that the Go-hardcoded implementations still take precedence.
// These call the methods through the normal Send path, which hits the
// hardcoded switch before falling through to the class method table.
// ---------------------------------------------------------------------------

func TestStdlibGoImplementationTakesPrecedence(t *testing.T) {
	t.Run("Array.map", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3].map({ |x| x * 10 }).at(1)
		`), 20)
	})

	t.Run("Array.filter", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3, 4].filter({ |x| x > 2 }).length
		`), 2)
	})

	t.Run("Array.reduce", func(t *testing.T) {
		assertInt(t, evalProgram(t, `
			let _r = [1, 2, 3].reduce(0, { |acc, x| acc + x })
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
