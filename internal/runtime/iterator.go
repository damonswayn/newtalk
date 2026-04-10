package runtime

import "fmt"

// NtArrayIterator iterates over the elements of an NtArray one at a time.
type NtArrayIterator struct {
	elements []Object
	index    int
}

// NewArrayIterator creates an iterator over the given elements slice.
func NewArrayIterator(elements []Object) *NtArrayIterator {
	return &NtArrayIterator{elements: elements, index: 0}
}

func (it *NtArrayIterator) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("ArrayIterator", it, sel, args, func(target string) bool {
		return supportsSelector(target, "next", "toString")
	}); handled {
		return result, err
	}

	switch sel {
	case "next":
		if it.index >= len(it.elements) {
			return NtNilValue, nil
		}
		val := it.elements[it.index]
		it.index++
		return val, nil
	case "toString":
		return NewString(it.String()), nil
	default:
		return nil, fmt.Errorf("ArrayIterator does not understand %q", sel)
	}
}

func (it *NtArrayIterator) Class() *NtClass { return nil }
func (it *NtArrayIterator) String() string  { return "<ArrayIterator>" }

// NtRangeIterator iterates over an integer range [current, end).
type NtRangeIterator struct {
	current  int64
	end      int64
	builtins *Builtins
}

// NewRangeIterator creates an iterator over the half-open integer range [start, end).
func NewRangeIterator(start, end int64) *NtRangeIterator {
	return NewRangeIteratorWithBuiltins(start, end, DefaultBuiltins())
}

func NewRangeIteratorWithBuiltins(start, end int64, builtins *Builtins) *NtRangeIterator {
	return &NtRangeIterator{current: start, end: end, builtins: normalizeBuiltins(builtins)}
}

func (it *NtRangeIterator) Send(sel string, args []Object) (Object, error) {
	if result, handled, err := handleReflectionSend("RangeIterator", it, sel, args, func(target string) bool {
		return supportsSelector(target, "next", "toString")
	}); handled {
		return result, err
	}

	switch sel {
	case "next":
		if it.current >= it.end {
			return NtNilValue, nil
		}
		val := it.builtins.NewInteger(it.current)
		it.current++
		return val, nil
	case "toString":
		return NewString(it.String()), nil
	default:
		return nil, fmt.Errorf("RangeIterator does not understand %q", sel)
	}
}

func (it *NtRangeIterator) Class() *NtClass { return nil }
func (it *NtRangeIterator) String() string  { return "<RangeIterator>" }
