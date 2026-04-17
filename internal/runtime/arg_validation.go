package runtime

import "fmt"

// expectExactArityAt produces a canonical "<callSite> expects exactly N
// argument(s), got M" error. callSite is the pre-formatted identifier for
// the invocation, e.g. `NtInteger "+"` for an object method or `Math.floor`
// for a module function.
func expectExactArityAt(callSite string, args []Object, want int) error {
	suffix := "argument"
	if want != 1 {
		suffix = "arguments"
	}
	return fmt.Errorf("%s expects exactly %d %s, got %d", callSite, want, suffix, len(args))
}

// expectArityAt produces a canonical "<callSite> expects <desc>, got M"
// error when the accepted arity cannot be expressed as a single integer.
func expectArityAt(callSite string, args []Object, desc string) error {
	return fmt.Errorf("%s expects %s, got %d", callSite, desc, len(args))
}

// expectTypeAt produces a canonical "<callSite> expects <desc>, got <T>"
// error when an argument is the wrong runtime type.
func expectTypeAt(callSite string, actual Object, desc string) error {
	return fmt.Errorf("%s expects %s, got %T", callSite, desc, actual)
}

func expectExactArity(typeName string, selector string, args []Object, want int) error {
	return expectExactArityAt(fmt.Sprintf("%s %q", typeName, selector), args, want)
}

func expectArityMessage(typeName string, selector string, args []Object, message string) error {
	return expectArityAt(fmt.Sprintf("%s %q", typeName, selector), args, message)
}

func expectTypedArg[T Object](typeName string, selector string, args []Object, index int, expected string) (T, error) {
	var zero T

	value, ok := args[index].(T)
	if !ok {
		return zero, expectTypeAt(fmt.Sprintf("%s %q", typeName, selector), args[index], expected)
	}

	return value, nil
}
