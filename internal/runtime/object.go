package runtime

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Object is the interface that all Newtalk runtime values implement.
type Object interface {
	Send(selector string, args []Object) (Object, error)
	Class() *NtClass
	String() string
}

var (
	IntegerClass *NtClass
	FloatClass   *NtClass
	ArrayClass   *NtClass
	RangeClass   *NtClass
)

// ---------------------------------------------------------------------------
// NtInteger
// ---------------------------------------------------------------------------

// NtInteger represents an integer value in the Newtalk runtime.
type NtInteger struct {
	Value    int64
	builtins *Builtins
}

func (n *NtInteger) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "+", "-", "*", "/", "%":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtInteger %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtInteger %q expects *NtInteger argument, got %T", sel, args[0])
		}
		return n.arithmetic(sel, other)

	case "==", "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtInteger %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtInteger)
		if !ok {
			// Cross-type equality: not equal by definition.
			if sel == "==" {
				return NtFalse, nil
			}
			return NtTrue, nil
		}
		if sel == "==" {
			return NewBool(n.Value == other.Value), nil
		}
		return NewBool(n.Value != other.Value), nil

	case "<", ">", "<=", ">=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtInteger %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtInteger %q expects *NtInteger argument, got %T", sel, args[0])
		}
		return n.compare(sel, other)

	case "sqrt":
		return BuiltinsFor(n).NewFloat(math.Sqrt(float64(n.Value))), nil

	case "toString":
		return BuiltinsFor(n).NewString(n.String()), nil

	case "toFloat":
		return BuiltinsFor(n).NewFloat(float64(n.Value)), nil

	default:
		if class := n.Class(); class != nil {
			if m, ok := class.Lookup(sel); ok {
				return m.Fn(n, args)
			}
		}
		return nil, fmt.Errorf("NtInteger does not understand %q", sel)
	}
}

func (n *NtInteger) arithmetic(sel string, other *NtInteger) (Object, error) {
	builtins := BuiltinsFor(n)
	switch sel {
	case "+":
		return builtins.NewInteger(n.Value + other.Value), nil
	case "-":
		return builtins.NewInteger(n.Value - other.Value), nil
	case "*":
		return builtins.NewInteger(n.Value * other.Value), nil
	case "/":
		if other.Value == 0 {
			return nil, fmt.Errorf("NtInteger division by zero")
		}
		return builtins.NewInteger(n.Value / other.Value), nil
	case "%":
		if other.Value == 0 {
			return nil, fmt.Errorf("NtInteger modulo by zero")
		}
		return builtins.NewInteger(n.Value % other.Value), nil
	default:
		return nil, fmt.Errorf("NtInteger does not understand %q", sel)
	}
}

func (n *NtInteger) compare(sel string, other *NtInteger) (Object, error) {
	switch sel {
	case "<":
		return NewBool(n.Value < other.Value), nil
	case ">":
		return NewBool(n.Value > other.Value), nil
	case "<=":
		return NewBool(n.Value <= other.Value), nil
	case ">=":
		return NewBool(n.Value >= other.Value), nil
	default:
		return nil, fmt.Errorf("NtInteger does not understand %q", sel)
	}
}

func (n *NtInteger) Class() *NtClass { return BuiltinsFor(n).IntegerClass }

func (n *NtInteger) String() string {
	return fmt.Sprintf("%d", n.Value)
}

// NewInteger creates a new NtInteger with the given value.
func NewInteger(v int64) *NtInteger {
	return DefaultBuiltins().NewInteger(v)
}

// ---------------------------------------------------------------------------
// NtFloat
// ---------------------------------------------------------------------------

// NtFloat represents a floating-point value in the Newtalk runtime.
type NtFloat struct {
	Value    float64
	builtins *Builtins
}

func (n *NtFloat) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "+", "-", "*", "/":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtFloat %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("NtFloat %q expects *NtFloat argument, got %T", sel, args[0])
		}
		return n.arithmetic(sel, other)

	case "==", "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtFloat %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtFloat)
		if !ok {
			if sel == "==" {
				return NtFalse, nil
			}
			return NtTrue, nil
		}
		if sel == "==" {
			return NewBool(n.Value == other.Value), nil
		}
		return NewBool(n.Value != other.Value), nil

	case "<", ">", "<=", ">=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtFloat %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("NtFloat %q expects *NtFloat argument, got %T", sel, args[0])
		}
		return n.compare(sel, other)

	case "sqrt":
		return BuiltinsFor(n).NewFloat(math.Sqrt(n.Value)), nil

	case "toString":
		return BuiltinsFor(n).NewString(n.String()), nil

	case "toInteger":
		return BuiltinsFor(n).NewInteger(int64(n.Value)), nil

	default:
		if class := n.Class(); class != nil {
			if m, ok := class.Lookup(sel); ok {
				return m.Fn(n, args)
			}
		}
		return nil, fmt.Errorf("NtFloat does not understand %q", sel)
	}
}

func (n *NtFloat) arithmetic(sel string, other *NtFloat) (Object, error) {
	builtins := BuiltinsFor(n)
	switch sel {
	case "+":
		return builtins.NewFloat(n.Value + other.Value), nil
	case "-":
		return builtins.NewFloat(n.Value - other.Value), nil
	case "*":
		return builtins.NewFloat(n.Value * other.Value), nil
	case "/":
		if other.Value == 0 {
			return nil, fmt.Errorf("NtFloat division by zero")
		}
		return builtins.NewFloat(n.Value / other.Value), nil
	default:
		return nil, fmt.Errorf("NtFloat does not understand %q", sel)
	}
}

func (n *NtFloat) compare(sel string, other *NtFloat) (Object, error) {
	switch sel {
	case "<":
		return NewBool(n.Value < other.Value), nil
	case ">":
		return NewBool(n.Value > other.Value), nil
	case "<=":
		return NewBool(n.Value <= other.Value), nil
	case ">=":
		return NewBool(n.Value >= other.Value), nil
	default:
		return nil, fmt.Errorf("NtFloat does not understand %q", sel)
	}
}

func (n *NtFloat) Class() *NtClass { return BuiltinsFor(n).FloatClass }

func (n *NtFloat) String() string {
	return fmt.Sprintf("%g", n.Value)
}

// NewFloat creates a new NtFloat with the given value.
func NewFloat(v float64) *NtFloat {
	return DefaultBuiltins().NewFloat(v)
}

// ---------------------------------------------------------------------------
// NtString
// ---------------------------------------------------------------------------

// NtString represents a string value in the Newtalk runtime.
type NtString struct {
	Value    string
	builtins *Builtins
}

func (n *NtString) Send(sel string, args []Object) (Object, error) {
	builtins := BuiltinsFor(n)
	switch sel {
	case "++":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"++\" expects exactly 1 argument, got %d", len(args))
		}
		return builtins.NewString(n.Value + args[0].String()), nil

	case "length":
		return builtins.NewInteger(int64(utf8.RuneCountInString(n.Value))), nil

	case "==", "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtString)
		if !ok {
			if sel == "==" {
				return NtFalse, nil
			}
			return NtTrue, nil
		}
		if sel == "==" {
			return NewBool(n.Value == other.Value), nil
		}
		return NewBool(n.Value != other.Value), nil

	case "<":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"<\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"<\" expects *NtString argument, got %T", args[0])
		}
		return NewBool(n.Value < other.Value), nil

	case "split":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"split\" expects exactly 1 argument, got %d", len(args))
		}
		sep, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"split\" expects *NtString separator, got %T", args[0])
		}
		parts := strings.Split(n.Value, sep.Value)
		elements := make([]Object, len(parts))
		for i, p := range parts {
			elements[i] = builtins.NewString(p)
		}
		return builtins.NewArray(elements), nil

	case "contains":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"contains\" expects exactly 1 argument, got %d", len(args))
		}
		substr, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"contains\" expects *NtString argument, got %T", args[0])
		}
		return NewBool(strings.Contains(n.Value, substr.Value)), nil

	case "trim":
		return builtins.NewString(strings.TrimSpace(n.Value)), nil

	case "toUpper":
		return builtins.NewString(strings.ToUpper(n.Value)), nil

	case "toLower":
		return builtins.NewString(strings.ToLower(n.Value)), nil

	case "substring":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtString \"substring\" expects exactly 2 arguments, got %d", len(args))
		}
		startArg, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtString \"substring\" expects *NtInteger start, got %T", args[0])
		}
		endArg, ok := args[1].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtString \"substring\" expects *NtInteger end, got %T", args[1])
		}
		runes := []rune(n.Value)
		start := startArg.Value
		end := endArg.Value
		if start < 0 || end < start || end > int64(len(runes)) {
			return nil, fmt.Errorf("NtString \"substring\" index out of bounds: start=%d end=%d length=%d", start, end, len(runes))
		}
		return builtins.NewString(string(runes[start:end])), nil

	case "matchesRegex":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"matchesRegex\" expects exactly 1 argument, got %d", len(args))
		}
		pattern, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"matchesRegex\" expects *NtString pattern, got %T", args[0])
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString \"matchesRegex\" invalid pattern: %v", err)
		}
		return NewBool(re.MatchString(n.Value)), nil

	case "findRegex":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"findRegex\" expects exactly 1 argument, got %d", len(args))
		}
		pattern, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"findRegex\" expects *NtString pattern, got %T", args[0])
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString \"findRegex\" invalid pattern: %v", err)
		}
		match := re.FindString(n.Value)
		if match == "" {
			return NtNilValue, nil
		}
		return builtins.NewString(match), nil

	case "findAllRegex":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"findAllRegex\" expects exactly 1 argument, got %d", len(args))
		}
		pattern, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"findAllRegex\" expects *NtString pattern, got %T", args[0])
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString \"findAllRegex\" invalid pattern: %v", err)
		}
		matches := re.FindAllString(n.Value, -1)
		elements := make([]Object, len(matches))
		for i, m := range matches {
			elements[i] = builtins.NewString(m)
		}
		return builtins.NewArray(elements), nil

	case "replaceRegex":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtString \"replaceRegex\" expects exactly 2 arguments, got %d", len(args))
		}
		pattern, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"replaceRegex\" expects *NtString pattern, got %T", args[0])
		}
		replacement, ok := args[1].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"replaceRegex\" expects *NtString replacement, got %T", args[1])
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString \"replaceRegex\" invalid pattern: %v", err)
		}
		return builtins.NewString(re.ReplaceAllString(n.Value, replacement.Value)), nil

	case "startsWith":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"startsWith\" expects 1 argument, got %d", len(args))
		}
		prefix, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"startsWith\" expects string argument, got %T", args[0])
		}
		return NewBool(strings.HasPrefix(n.Value, prefix.Value)), nil

	case "endsWith":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"endsWith\" expects 1 argument, got %d", len(args))
		}
		suffix, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"endsWith\" expects string argument, got %T", args[0])
		}
		return NewBool(strings.HasSuffix(n.Value, suffix.Value)), nil

	case "replace":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtString \"replace\" expects 2 arguments, got %d", len(args))
		}
		old, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"replace\" expects string argument, got %T", args[0])
		}
		newStr, ok := args[1].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"replace\" expects string argument, got %T", args[1])
		}
		return builtins.NewString(strings.ReplaceAll(n.Value, old.Value, newStr.Value)), nil

	case "repeat":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"repeat\" expects 1 argument, got %d", len(args))
		}
		count, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtString \"repeat\" expects integer argument, got %T", args[0])
		}
		return builtins.NewString(strings.Repeat(n.Value, int(count.Value))), nil

	case "padLeft":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtString \"padLeft\" expects 2 arguments, got %d", len(args))
		}
		width, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtString \"padLeft\" expects integer width, got %T", args[0])
		}
		pad, ok := args[1].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"padLeft\" expects string pad char, got %T", args[1])
		}
		s := n.Value
		for utf8.RuneCountInString(s) < int(width.Value) {
			s = pad.Value + s
		}
		return builtins.NewString(s), nil

	case "padRight":
		if len(args) != 2 {
			return nil, fmt.Errorf("NtString \"padRight\" expects 2 arguments, got %d", len(args))
		}
		width, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtString \"padRight\" expects integer width, got %T", args[0])
		}
		pad, ok := args[1].(*NtString)
		if !ok {
			return nil, fmt.Errorf("NtString \"padRight\" expects string pad char, got %T", args[1])
		}
		s := n.Value
		for utf8.RuneCountInString(s) < int(width.Value) {
			s = s + pad.Value
		}
		return builtins.NewString(s), nil

	case "toString":
		return n, nil

	case "toInteger":
		val, err := strconv.ParseInt(strings.TrimSpace(n.Value), 10, 64)
		if err != nil {
			return NtNilValue, nil
		}
		return builtins.NewInteger(val), nil

	case "toFloat":
		val, err := strconv.ParseFloat(strings.TrimSpace(n.Value), 64)
		if err != nil {
			return NtNilValue, nil
		}
		return builtins.NewFloat(val), nil

	default:
		return nil, fmt.Errorf("NtString does not understand %q", sel)
	}
}

func (n *NtString) Class() *NtClass { return nil }

func (n *NtString) String() string {
	return n.Value
}

// NewString creates a new NtString with the given value.
func NewString(v string) *NtString {
	return DefaultBuiltins().NewString(v)
}

// ---------------------------------------------------------------------------
// NtBool
// ---------------------------------------------------------------------------

// NtTrue and NtFalse are the singleton boolean values.
var (
	NtTrue  = &NtBool{Value: true}
	NtFalse = &NtBool{Value: false}
)

// NtBool represents a boolean value in the Newtalk runtime.
type NtBool struct {
	Value bool
}

func (n *NtBool) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "!":
		return NewBool(!n.Value), nil

	case "&&":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtBool \"&&\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtBool)
		if !ok {
			return nil, fmt.Errorf("NtBool \"&&\" expects *NtBool argument, got %T", args[0])
		}
		return NewBool(n.Value && other.Value), nil

	case "||":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtBool \"||\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtBool)
		if !ok {
			return nil, fmt.Errorf("NtBool \"||\" expects *NtBool argument, got %T", args[0])
		}
		return NewBool(n.Value || other.Value), nil

	case "==", "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtBool %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtBool)
		if !ok {
			if sel == "==" {
				return NtFalse, nil
			}
			return NtTrue, nil
		}
		if sel == "==" {
			return NewBool(n.Value == other.Value), nil
		}
		return NewBool(n.Value != other.Value), nil

	case "toString":
		return NewString(n.String()), nil

	default:
		return nil, fmt.Errorf("NtBool does not understand %q", sel)
	}
}

func (n *NtBool) Class() *NtClass { return nil }

func (n *NtBool) String() string {
	if n.Value {
		return "true"
	}
	return "false"
}

// NewBool returns the appropriate singleton boolean value.
func NewBool(b bool) *NtBool {
	if b {
		return NtTrue
	}
	return NtFalse
}

// ---------------------------------------------------------------------------
// NtNil
// ---------------------------------------------------------------------------

// NtNilValue is the singleton nil value.
var NtNilValue = &NtNil{}

// NtNil represents the nil value in the Newtalk runtime.
type NtNil struct{}

func (n *NtNil) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "==":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtNil \"==\" expects exactly 1 argument, got %d", len(args))
		}
		_, ok := args[0].(*NtNil)
		return NewBool(ok), nil

	case "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtNil \"!=\" expects exactly 1 argument, got %d", len(args))
		}
		_, ok := args[0].(*NtNil)
		return NewBool(!ok), nil

	case "toString":
		return NewString(n.String()), nil

	default:
		return nil, fmt.Errorf("NtNil does not understand %q", sel)
	}
}

func (n *NtNil) Class() *NtClass { return nil }

func (n *NtNil) String() string {
	return "nil"
}

// ---------------------------------------------------------------------------
// NtSymbol
// ---------------------------------------------------------------------------

// NtSymbol represents a symbolic name in the Newtalk runtime.
type NtSymbol struct {
	Name string
}

func (n *NtSymbol) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "==", "!=":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtSymbol %q expects exactly 1 argument, got %d", sel, len(args))
		}
		other, ok := args[0].(*NtSymbol)
		if !ok {
			if sel == "==" {
				return NtFalse, nil
			}
			return NtTrue, nil
		}
		if sel == "==" {
			return NewBool(n.Name == other.Name), nil
		}
		return NewBool(n.Name != other.Name), nil

	case "toString":
		return NewString(n.String()), nil

	default:
		return nil, fmt.Errorf("NtSymbol does not understand %q", sel)
	}
}

func (n *NtSymbol) Class() *NtClass { return nil }

func (n *NtSymbol) String() string {
	return ":" + n.Name
}

// NewSymbol creates a new NtSymbol with the given name.
func NewSymbol(name string) *NtSymbol {
	return &NtSymbol{Name: name}
}
