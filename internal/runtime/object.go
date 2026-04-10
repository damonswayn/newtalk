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
	if result, handled, err := handleReflectionSend("NtInteger", n, sel, args, func(target string) bool {
		return supportsSelectorWithClass(n.Class(), target, "+", "-", "*", "/", "%", "==", "!=", "<", ">", "<=", ">=", "sqrt", "toString", "toFloat")
	}); handled {
		return result, err
	}

	switch sel {
	case "+", "-", "*", "/", "%":
		if len(args) != 1 {
			return nil, expectExactArity("NtInteger", sel, args, 1)
		}
		other, err := expectTypedArg[*NtInteger]("NtInteger", sel, args, 0, "*NtInteger argument")
		if err != nil {
			return nil, err
		}
		return n.arithmetic(sel, other)

	case "==", "!=":
		if len(args) != 1 {
			return nil, expectExactArity("NtInteger", sel, args, 1)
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
			return nil, expectExactArity("NtInteger", sel, args, 1)
		}
		other, err := expectTypedArg[*NtInteger]("NtInteger", sel, args, 0, "*NtInteger argument")
		if err != nil {
			return nil, err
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
	if result, handled, err := handleReflectionSend("NtFloat", n, sel, args, func(target string) bool {
		return supportsSelectorWithClass(n.Class(), target, "+", "-", "*", "/", "==", "!=", "<", ">", "<=", ">=", "sqrt", "toString", "toInteger")
	}); handled {
		return result, err
	}

	switch sel {
	case "+", "-", "*", "/":
		if len(args) != 1 {
			return nil, expectExactArity("NtFloat", sel, args, 1)
		}
		other, err := expectTypedArg[*NtFloat]("NtFloat", sel, args, 0, "*NtFloat argument")
		if err != nil {
			return nil, err
		}
		return n.arithmetic(sel, other)

	case "==", "!=":
		if len(args) != 1 {
			return nil, expectExactArity("NtFloat", sel, args, 1)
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
			return nil, expectExactArity("NtFloat", sel, args, 1)
		}
		other, err := expectTypedArg[*NtFloat]("NtFloat", sel, args, 0, "*NtFloat argument")
		if err != nil {
			return nil, err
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
	if result, handled, err := handleReflectionSend("NtString", n, sel, args, func(target string) bool {
		return supportsSelector(target,
			"++", "length", "==", "!=", "<", "split", "contains", "trim", "toUpper", "toLower",
			"substring", "matchesRegex", "findRegex", "findAllRegex", "replaceRegex", "startsWith",
			"endsWith", "replace", "repeat", "padLeft", "padRight", "toString", "toInteger", "toFloat",
		)
	}); handled {
		return result, err
	}

	builtins := BuiltinsFor(n)
	switch sel {
	case "++":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", "++", args, 1)
		}
		return builtins.NewString(n.Value + args[0].String()), nil

	case "length":
		return builtins.NewInteger(int64(utf8.RuneCountInString(n.Value))), nil

	case "==", "!=":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", sel, args, 1)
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
			return nil, expectExactArity("NtString", "<", args, 1)
		}
		other, err := expectTypedArg[*NtString]("NtString", "<", args, 0, "*NtString argument")
		if err != nil {
			return nil, err
		}
		return NewBool(n.Value < other.Value), nil

	case "split":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", "split", args, 1)
		}
		sep, err := expectTypedArg[*NtString]("NtString", "split", args, 0, "*NtString separator")
		if err != nil {
			return nil, err
		}
		parts := strings.Split(n.Value, sep.Value)
		elements := make([]Object, len(parts))
		for i, p := range parts {
			elements[i] = builtins.NewString(p)
		}
		return builtins.NewArray(elements), nil

	case "contains":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", "contains", args, 1)
		}
		substr, err := expectTypedArg[*NtString]("NtString", "contains", args, 0, "*NtString argument")
		if err != nil {
			return nil, err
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
			return nil, expectExactArity("NtString", "substring", args, 2)
		}
		startArg, err := expectTypedArg[*NtInteger]("NtString", "substring", args, 0, "*NtInteger start")
		if err != nil {
			return nil, err
		}
		endArg, err := expectTypedArg[*NtInteger]("NtString", "substring", args, 1, "*NtInteger end")
		if err != nil {
			return nil, err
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
			return nil, expectExactArity("NtString", "matchesRegex", args, 1)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", "matchesRegex", args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString \"matchesRegex\" invalid pattern: %v", err)
		}
		return NewBool(re.MatchString(n.Value)), nil

	case "findRegex":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", "findRegex", args, 1)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", "findRegex", args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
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
			return nil, expectExactArity("NtString", "findAllRegex", args, 1)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", "findAllRegex", args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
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
			return nil, expectExactArity("NtString", "replaceRegex", args, 2)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", "replaceRegex", args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
		}
		replacement, err := expectTypedArg[*NtString]("NtString", "replaceRegex", args, 1, "*NtString replacement")
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString \"replaceRegex\" invalid pattern: %v", err)
		}
		return builtins.NewString(re.ReplaceAllString(n.Value, replacement.Value)), nil

	case "startsWith":
		if len(args) != 1 {
			return nil, expectArityMessage("NtString", "startsWith", args, "1 argument")
		}
		prefix, err := expectTypedArg[*NtString]("NtString", "startsWith", args, 0, "string argument")
		if err != nil {
			return nil, err
		}
		return NewBool(strings.HasPrefix(n.Value, prefix.Value)), nil

	case "endsWith":
		if len(args) != 1 {
			return nil, expectArityMessage("NtString", "endsWith", args, "1 argument")
		}
		suffix, err := expectTypedArg[*NtString]("NtString", "endsWith", args, 0, "string argument")
		if err != nil {
			return nil, err
		}
		return NewBool(strings.HasSuffix(n.Value, suffix.Value)), nil

	case "replace":
		if len(args) != 2 {
			return nil, expectArityMessage("NtString", "replace", args, "2 arguments")
		}
		old, err := expectTypedArg[*NtString]("NtString", "replace", args, 0, "string argument")
		if err != nil {
			return nil, err
		}
		newStr, err := expectTypedArg[*NtString]("NtString", "replace", args, 1, "string argument")
		if err != nil {
			return nil, err
		}
		return builtins.NewString(strings.ReplaceAll(n.Value, old.Value, newStr.Value)), nil

	case "repeat":
		if len(args) != 1 {
			return nil, expectArityMessage("NtString", "repeat", args, "1 argument")
		}
		count, err := expectTypedArg[*NtInteger]("NtString", "repeat", args, 0, "integer argument")
		if err != nil {
			return nil, err
		}
		return builtins.NewString(strings.Repeat(n.Value, int(count.Value))), nil

	case "padLeft":
		if len(args) != 2 {
			return nil, expectArityMessage("NtString", "padLeft", args, "2 arguments")
		}
		width, err := expectTypedArg[*NtInteger]("NtString", "padLeft", args, 0, "integer width")
		if err != nil {
			return nil, err
		}
		pad, err := expectTypedArg[*NtString]("NtString", "padLeft", args, 1, "string pad char")
		if err != nil {
			return nil, err
		}
		s := n.Value
		for utf8.RuneCountInString(s) < int(width.Value) {
			s = pad.Value + s
		}
		return builtins.NewString(s), nil

	case "padRight":
		if len(args) != 2 {
			return nil, expectArityMessage("NtString", "padRight", args, "2 arguments")
		}
		width, err := expectTypedArg[*NtInteger]("NtString", "padRight", args, 0, "integer width")
		if err != nil {
			return nil, err
		}
		pad, err := expectTypedArg[*NtString]("NtString", "padRight", args, 1, "string pad char")
		if err != nil {
			return nil, err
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
	if result, handled, err := handleReflectionSend("NtBool", n, sel, args, func(target string) bool {
		return supportsSelector(target, "!", "&&", "||", "==", "!=", "toString")
	}); handled {
		return result, err
	}

	switch sel {
	case "!":
		return NewBool(!n.Value), nil

	case "&&":
		if len(args) != 1 {
			return nil, expectExactArity("NtBool", "&&", args, 1)
		}
		other, err := expectTypedArg[*NtBool]("NtBool", "&&", args, 0, "*NtBool argument")
		if err != nil {
			return nil, err
		}
		return NewBool(n.Value && other.Value), nil

	case "||":
		if len(args) != 1 {
			return nil, expectExactArity("NtBool", "||", args, 1)
		}
		other, err := expectTypedArg[*NtBool]("NtBool", "||", args, 0, "*NtBool argument")
		if err != nil {
			return nil, err
		}
		return NewBool(n.Value || other.Value), nil

	case "==", "!=":
		if len(args) != 1 {
			return nil, expectExactArity("NtBool", sel, args, 1)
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
	if result, handled, err := handleReflectionSend("NtNil", n, sel, args, func(target string) bool {
		return supportsSelector(target, "==", "!=", "toString")
	}); handled {
		return result, err
	}

	switch sel {
	case "==":
		if len(args) != 1 {
			return nil, expectExactArity("NtNil", "==", args, 1)
		}
		_, ok := args[0].(*NtNil)
		return NewBool(ok), nil

	case "!=":
		if len(args) != 1 {
			return nil, expectExactArity("NtNil", "!=", args, 1)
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
	if result, handled, err := handleReflectionSend("NtSymbol", n, sel, args, func(target string) bool {
		return supportsSelector(target, "==", "!=", "toString")
	}); handled {
		return result, err
	}

	switch sel {
	case "==", "!=":
		if len(args) != 1 {
			return nil, expectExactArity("NtSymbol", sel, args, 1)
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
