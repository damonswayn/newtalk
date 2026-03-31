package runtime

import (
	"fmt"
	"sort"
	"strings"
)

// ---------------------------------------------------------------------------
// NtArray
// ---------------------------------------------------------------------------

// NtArray represents an ordered, mutable collection of Objects.
type NtArray struct {
	Elements []Object
}

// NewArray creates a new NtArray with the given elements.
func NewArray(elements []Object) *NtArray {
	if elements == nil {
		elements = []Object{}
	}
	return &NtArray{Elements: elements}
}

func (a *NtArray) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "at":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"at\" expects exactly 1 argument, got %d", len(args))
		}
		idx, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtArray \"at\" expects *NtInteger index, got %T", args[0])
		}
		if idx.Value < 0 || idx.Value >= int64(len(a.Elements)) {
			return nil, fmt.Errorf("NtArray index %d out of bounds (length %d)", idx.Value, len(a.Elements))
		}
		return a.Elements[idx.Value], nil

	case "length":
		return NewInteger(int64(len(a.Elements))), nil

	case "push":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"push\" expects exactly 1 argument, got %d", len(args))
		}
		a.Elements = append(a.Elements, args[0])
		return a, nil

	case "each":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"each\" expects exactly 1 argument, got %d", len(args))
		}
		blk, ok := args[0].(*NtBlock)
		if !ok {
			return nil, fmt.Errorf("NtArray \"each\" expects *NtBlock argument, got %T", args[0])
		}
		for _, el := range a.Elements {
			_, err := blk.Send("call", []Object{el})
			if err != nil {
				return nil, err
			}
		}
		return NtNilValue, nil

	case "sort":
		sorted := make([]Object, len(a.Elements))
		copy(sorted, a.Elements)
		var sortErr error
		if len(args) == 0 {
			sort.Slice(sorted, func(i, j int) bool {
				if sortErr != nil {
					return false
				}
				result, err := sorted[i].Send("<", []Object{sorted[j]})
				if err != nil {
					sortErr = err
					return false
				}
				b, ok := result.(*NtBool)
				if !ok {
					sortErr = fmt.Errorf("NtArray \"sort\" comparator did not return bool")
					return false
				}
				return b.Value
			})
		} else if len(args) == 1 {
			sort.Slice(sorted, func(i, j int) bool {
				if sortErr != nil {
					return false
				}
				result, err := args[0].Send("call", []Object{sorted[i], sorted[j]})
				if err != nil {
					sortErr = err
					return false
				}
				b, ok := result.(*NtBool)
				if !ok {
					sortErr = fmt.Errorf("NtArray \"sort\" comparator block must return a boolean")
					return false
				}
				return b.Value
			})
		} else {
			return nil, fmt.Errorf("NtArray \"sort\" expects 0 or 1 arguments, got %d", len(args))
		}
		if sortErr != nil {
			return nil, sortErr
		}
		return NewArray(sorted), nil

	case "toString":
		return NewString(a.String()), nil

	case "atPut":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtArray \"atPut\" expects exactly 2 arguments, got %d", len(args))
		}
		idx, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtArray \"atPut\" expects *NtInteger index, got %T", args[0])
		}
		if idx.Value < 0 || idx.Value >= int64(len(a.Elements)) {
			return nil, fmt.Errorf("NtArray index %d out of bounds (length %d)", idx.Value, len(a.Elements))
		}
		a.Elements[idx.Value] = args[1]
		return args[1], nil

	case "take":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"take\" expects 1 argument, got %d", len(args))
		}
		n, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtArray \"take\" expects integer, got %T", args[0])
		}
		count := int(n.Value)
		if count > len(a.Elements) {
			count = len(a.Elements)
		}
		if count < 0 {
			count = 0
		}
		return NewArray(append([]Object{}, a.Elements[:count]...)), nil

	case "drop":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"drop\" expects 1 argument, got %d", len(args))
		}
		n, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtArray \"drop\" expects integer, got %T", args[0])
		}
		count := int(n.Value)
		if count > len(a.Elements) {
			count = len(a.Elements)
		}
		if count < 0 {
			count = 0
		}
		return NewArray(append([]Object{}, a.Elements[count:]...)), nil

	case "unique":
		var result []Object
		seen := make(map[string]bool)
		for _, el := range a.Elements {
			key := el.String()
			if !seen[key] {
				seen[key] = true
				result = append(result, el)
			}
		}
		return NewArray(result), nil

	case "chunk":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"chunk\" expects 1 argument, got %d", len(args))
		}
		size, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtArray \"chunk\" expects integer, got %T", args[0])
		}
		chunkSize := int(size.Value)
		if chunkSize <= 0 {
			return nil, fmt.Errorf("NtArray \"chunk\" size must be positive")
		}
		var chunks []Object
		for i := 0; i < len(a.Elements); i += chunkSize {
			end := i + chunkSize
			if end > len(a.Elements) {
				end = len(a.Elements)
			}
			chunks = append(chunks, NewArray(append([]Object{}, a.Elements[i:end]...)))
		}
		return NewArray(chunks), nil

	case "join":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtArray \"join\" expects 1 argument, got %d", len(args))
		}
		sep, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtArray \"join\" expects string separator, got %T", args[0])
		}
		parts := make([]string, len(a.Elements))
		for i, el := range a.Elements {
			parts[i] = el.String()
		}
		return NewString(strings.Join(parts, sep.Value)), nil

	case "iterator":
		return NewArrayIterator(a.Elements), nil

	default:
		if ArrayClass != nil {
			if m, ok := ArrayClass.Lookup(sel); ok {
				return m.Fn(a, args)
			}
		}
		return nil, fmt.Errorf("NtArray does not understand %q", sel)
	}
}

func (a *NtArray) Class() *NtClass { return ArrayClass }

func (a *NtArray) String() string {
	if len(a.Elements) == 0 {
		return "[]"
	}
	parts := make([]string, len(a.Elements))
	for i, el := range a.Elements {
		parts[i] = el.String()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// ---------------------------------------------------------------------------
// NtDict
// ---------------------------------------------------------------------------

// NtDictEntry is a key-value pair stored in an NtDict.
type NtDictEntry struct {
	Key   Object
	Value Object
}

// NtDict represents an ordered dictionary of key-value pairs.
type NtDict struct {
	Entries []NtDictEntry
}

// NewDict creates a new NtDict with the given entries.
func NewDict(entries []NtDictEntry) *NtDict {
	if entries == nil {
		entries = []NtDictEntry{}
	}
	return &NtDict{Entries: entries}
}

func (d *NtDict) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "at":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtDict \"at\" expects exactly 1 argument, got %d", len(args))
		}
		key := args[0]
		for _, entry := range d.Entries {
			eqResult, err := key.Send("==", []Object{entry.Key})
			if err != nil {
				return nil, fmt.Errorf("NtDict \"at\" key comparison failed: %v", err)
			}
			boolVal, ok := eqResult.(*NtBool)
			if !ok {
				return nil, fmt.Errorf("NtDict \"at\" key comparison did not return *NtBool, got %T", eqResult)
			}
			if boolVal.Value {
				return entry.Value, nil
			}
		}
		return NtNilValue, nil

	case "length":
		return NewInteger(int64(len(d.Entries))), nil

	case "keys":
		keys := make([]Object, len(d.Entries))
		for i, e := range d.Entries {
			keys[i] = e.Key
		}
		return NewArray(keys), nil

	case "values":
		values := make([]Object, len(d.Entries))
		for i, e := range d.Entries {
			values[i] = e.Value
		}
		return NewArray(values), nil

	case "containsKey":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtDict \"containsKey\" expects exactly 1 argument, got %d", len(args))
		}
		for _, entry := range d.Entries {
			eqResult, err := args[0].Send("==", []Object{entry.Key})
			if err != nil {
				return nil, err
			}
			if b, ok := eqResult.(*NtBool); ok && b.Value {
				return NtTrue, nil
			}
		}
		return NtFalse, nil

	case "merge":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtDict \"merge\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtDict)
		if !ok {
			return nil, fmt.Errorf("NtDict \"merge\" expects *NtDict argument, got %T", args[0])
		}
		merged := make([]NtDictEntry, len(d.Entries))
		copy(merged, d.Entries)
		for _, oe := range other.Entries {
			found := false
			for i, me := range merged {
				eqResult, err := oe.Key.Send("==", []Object{me.Key})
				if err != nil {
					return nil, err
				}
				if b, ok := eqResult.(*NtBool); ok && b.Value {
					merged[i].Value = oe.Value
					found = true
					break
				}
			}
			if !found {
				merged = append(merged, oe)
			}
		}
		return NewDict(merged), nil

	case "remove":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtDict \"remove\" expects exactly 1 argument, got %d", len(args))
		}
		var result []NtDictEntry
		for _, e := range d.Entries {
			eqResult, err := args[0].Send("==", []Object{e.Key})
			if err != nil {
				return nil, err
			}
			if b, ok := eqResult.(*NtBool); ok && b.Value {
				continue
			}
			result = append(result, e)
		}
		return NewDict(result), nil

	case "atPut":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtDict \"atPut\" expects exactly 2 arguments, got %d", len(args))
		}
		key := args[0]
		for i, entry := range d.Entries {
			eqResult, err := key.Send("==", []Object{entry.Key})
			if err != nil {
				return nil, err
			}
			if b, ok := eqResult.(*NtBool); ok && b.Value {
				d.Entries[i].Value = args[1]
				return args[1], nil
			}
		}
		d.Entries = append(d.Entries, NtDictEntry{Key: key, Value: args[1]})
		return args[1], nil

	case "iterator":
		entries := make([]Object, len(d.Entries))
		for i, e := range d.Entries {
			entries[i] = NewArray([]Object{e.Key, e.Value})
		}
		return NewArrayIterator(entries), nil

	case "each":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtDict \"each\" expects 1 argument, got %d", len(args))
		}
		for _, e := range d.Entries {
			_, err := args[0].Send("call", []Object{e.Key, e.Value})
			if err != nil {
				return nil, err
			}
		}
		return NtNilValue, nil

	case "toString":
		return NewString(d.String()), nil

	default:
		return nil, fmt.Errorf("NtDict does not understand %q", sel)
	}
}

func (d *NtDict) Class() *NtClass { return nil }

func (d *NtDict) String() string {
	if len(d.Entries) == 0 {
		return "#{}"
	}
	parts := make([]string, len(d.Entries))
	for i, entry := range d.Entries {
		parts[i] = entry.Key.String() + ": " + entry.Value.String()
	}
	return "#{" + strings.Join(parts, ", ") + "}"
}

// ---------------------------------------------------------------------------
// NtRange
// ---------------------------------------------------------------------------

// NtRange represents an exclusive range of integers [Start, End).
type NtRange struct {
	Start int64
	End   int64
}

// NewRange creates a new NtRange from start (inclusive) to end (exclusive).
func NewRange(start, end int64) *NtRange {
	return &NtRange{Start: start, End: end}
}

func (r *NtRange) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "each":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtRange \"each\" expects exactly 1 argument, got %d", len(args))
		}
		blk, ok := args[0].(*NtBlock)
		if !ok {
			return nil, fmt.Errorf("NtRange \"each\" expects *NtBlock argument, got %T", args[0])
		}
		for i := r.Start; i < r.End; i++ {
			_, err := blk.Send("call", []Object{NewInteger(i)})
			if err != nil {
				return nil, err
			}
		}
		return NtNilValue, nil

	case "length":
		length := r.End - r.Start
		if length < 0 {
			length = 0
		}
		return NewInteger(length), nil

	case "toString":
		return NewString(r.String()), nil

	case "iterator":
		return NewRangeIterator(r.Start, r.End), nil

	default:
		return nil, fmt.Errorf("NtRange does not understand %q", sel)
	}
}

func (r *NtRange) Class() *NtClass { return RangeClass }

func (r *NtRange) String() string {
	return fmt.Sprintf("%d..%d", r.Start, r.End)
}
