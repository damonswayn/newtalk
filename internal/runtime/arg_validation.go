package runtime

import "fmt"

func expectExactArity(typeName string, selector string, args []Object, want int) error {
	suffix := "argument"
	if want != 1 {
		suffix = "arguments"
	}
	return fmt.Errorf("%s %q expects exactly %d %s, got %d", typeName, selector, want, suffix, len(args))
}

func expectArityMessage(typeName string, selector string, args []Object, message string) error {
	return fmt.Errorf("%s %q expects %s, got %d", typeName, selector, message, len(args))
}

func expectTypedArg[T Object](typeName string, selector string, args []Object, index int, expected string) (T, error) {
	var zero T

	value, ok := args[index].(T)
	if !ok {
		return zero, fmt.Errorf("%s %q expects %s, got %T", typeName, selector, expected, args[index])
	}

	return value, nil
}
