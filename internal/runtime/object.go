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
	if result, handled, err := handleReflectionSendList("NtInteger", n, n.Class(), sel, args,
		"+", "-", "*", "/", "%", "==", "!=", "<", ">", "<=", ">=", "sqrt", "toString", "toFloat",
	); handled {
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
	wrap := func(v int64) Object { return builtins.NewInteger(v) }
	if sel == "%" {
		if other.Value == 0 {
			return nil, &ZeroDivisionError{TypeName: "NtInteger", Op: "%"}
		}
		return wrap(n.Value % other.Value), nil
	}
	return numericBasicOp(sel, n.Value, other.Value, "NtInteger", wrap)
}

func (n *NtInteger) compare(sel string, other *NtInteger) (Object, error) {
	return numericCompare(sel, n.Value, other.Value, "NtInteger")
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
	if result, handled, err := handleReflectionSendList("NtFloat", n, n.Class(), sel, args,
		"+", "-", "*", "/", "==", "!=", "<", ">", "<=", ">=", "sqrt", "toString", "toInteger",
	); handled {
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
	return numericBasicOp(sel, n.Value, other.Value, "NtFloat", func(v float64) Object { return builtins.NewFloat(v) })
}

func (n *NtFloat) compare(sel string, other *NtFloat) (Object, error) {
	return numericCompare(sel, n.Value, other.Value, "NtFloat")
}

// numericValue is the Go type constraint shared by NtInteger.Value and
// NtFloat.Value for the arithmetic and comparison helpers below.
type numericValue interface {
	int64 | float64
}

// numericBasicOp handles "+", "-", "*", "/" for a pair of values of the
// same numeric Go type, wrapping the result via wrap. Division by zero
// returns a *ZeroDivisionError so the interpreter can surface it as a
// catchable exception.
func numericBasicOp[T numericValue](sel string, left, right T, typeName string, wrap func(T) Object) (Object, error) {
	switch sel {
	case "+":
		return wrap(left + right), nil
	case "-":
		return wrap(left - right), nil
	case "*":
		return wrap(left * right), nil
	case "/":
		var zero T
		if right == zero {
			return nil, &ZeroDivisionError{TypeName: typeName, Op: "/"}
		}
		return wrap(left / right), nil
	default:
		return nil, fmt.Errorf("%s does not understand %q", typeName, sel)
	}
}

// numericCompare handles the four ordering selectors uniformly for any
// comparable numeric Go type.
func numericCompare[T numericValue](sel string, left, right T, typeName string) (Object, error) {
	switch sel {
	case "<":
		return NewBool(left < right), nil
	case ">":
		return NewBool(left > right), nil
	case "<=":
		return NewBool(left <= right), nil
	case ">=":
		return NewBool(left >= right), nil
	default:
		return nil, fmt.Errorf("%s does not understand %q", typeName, sel)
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
	if result, handled, err := handleReflectionSendList("NtString", n, nil, sel, args,
		"++", "length", "==", "!=", "<", "split", "contains", "trim", "toUpper", "toLower",
		"substring", "matchesRegex", "findRegex", "findAllRegex", "replaceRegex", "startsWith",
		"endsWith", "replace", "repeat", "padLeft", "padRight", "toString", "toInteger", "toFloat",
	); handled {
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

	case "matchesRegex", "findRegex", "findAllRegex", "replaceRegex":
		return n.sendRegex(sel, args, builtins)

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

	case "padLeft", "padRight":
		return n.sendPad(sel, args, builtins)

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

// sendRegex handles the four regex-based string selectors. Callers must
// dispatch the right selector names; sel is one of matchesRegex,
// findRegex, findAllRegex, replaceRegex.
func (n *NtString) sendRegex(sel string, args []Object, builtins *Builtins) (Object, error) {
	switch sel {
	case "matchesRegex":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", sel, args, 1)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", sel, args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString %q invalid pattern: %v", sel, err)
		}
		return NewBool(re.MatchString(n.Value)), nil
	case "findRegex":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", sel, args, 1)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", sel, args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString %q invalid pattern: %v", sel, err)
		}
		match := re.FindString(n.Value)
		if match == "" {
			return NtNilValue, nil
		}
		return builtins.NewString(match), nil
	case "findAllRegex":
		if len(args) != 1 {
			return nil, expectExactArity("NtString", sel, args, 1)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", sel, args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString %q invalid pattern: %v", sel, err)
		}
		matches := re.FindAllString(n.Value, -1)
		elements := make([]Object, len(matches))
		for i, m := range matches {
			elements[i] = builtins.NewString(m)
		}
		return builtins.NewArray(elements), nil
	case "replaceRegex":
		if len(args) != 2 {
			return nil, expectExactArity("NtString", sel, args, 2)
		}
		pattern, err := expectTypedArg[*NtString]("NtString", sel, args, 0, "*NtString pattern")
		if err != nil {
			return nil, err
		}
		replacement, err := expectTypedArg[*NtString]("NtString", sel, args, 1, "*NtString replacement")
		if err != nil {
			return nil, err
		}
		re, err := regexp.Compile(pattern.Value)
		if err != nil {
			return nil, fmt.Errorf("NtString %q invalid pattern: %v", sel, err)
		}
		return builtins.NewString(re.ReplaceAllString(n.Value, replacement.Value)), nil
	default:
		return nil, fmt.Errorf("NtString does not understand %q", sel)
	}
}

// sendPad handles padLeft and padRight. Both take (width, padChar). The
// padding is constructed by cycling through pad's runes until exactly
// (width - current length) runes have been produced, so multi-character
// pad strings never overshoot the target width. Empty pad strings are
// rejected to avoid infinite loops.
func (n *NtString) sendPad(sel string, args []Object, builtins *Builtins) (Object, error) {
	if len(args) != 2 {
		return nil, expectArityMessage("NtString", sel, args, "2 arguments")
	}
	width, err := expectTypedArg[*NtInteger]("NtString", sel, args, 0, "integer width")
	if err != nil {
		return nil, err
	}
	pad, err := expectTypedArg[*NtString]("NtString", sel, args, 1, "string pad char")
	if err != nil {
		return nil, err
	}
	if pad.Value == "" {
		return nil, fmt.Errorf("NtString %q requires a non-empty pad string", sel)
	}

	currentLen := utf8.RuneCountInString(n.Value)
	if int64(currentLen) >= width.Value {
		return n, nil
	}

	needed := int(width.Value) - currentLen
	padRunes := []rune(pad.Value)
	padding := make([]rune, 0, needed)
	for len(padding) < needed {
		for _, r := range padRunes {
			padding = append(padding, r)
			if len(padding) == needed {
				break
			}
		}
	}

	if sel == "padLeft" {
		return builtins.NewString(string(padding) + n.Value), nil
	}
	return builtins.NewString(n.Value + string(padding)), nil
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
	if result, handled, err := handleReflectionSendList("NtBool", n, nil, sel, args,
		"!", "&&", "||", "==", "!=", "toString",
	); handled {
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
	if result, handled, err := handleReflectionSendList("NtNil", n, nil, sel, args,
		"==", "!=", "toString",
	); handled {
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
	if result, handled, err := handleReflectionSendList("NtSymbol", n, nil, sel, args,
		"==", "!=", "toString",
	); handled {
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
