package runtime

import (
	"fmt"
	"math"
	"regexp"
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
)

// InitBuiltinClasses creates the class objects for built-in types.
func InitBuiltinClasses() {
	IntegerClass = NewClass("Integer", nil, nil)
	FloatClass = NewClass("Float", nil, nil)
	ArrayClass = NewClass("Array", nil, nil)
}

// ---------------------------------------------------------------------------
// NtInteger
// ---------------------------------------------------------------------------

// NtInteger represents an integer value in the Newtalk runtime.
type NtInteger struct {
	Value int64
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
		return NewFloat(math.Sqrt(float64(n.Value))), nil

	case "abs":
		v := n.Value
		if v < 0 {
			v = -v
		}
		return NewInteger(v), nil

	case "min":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtInteger \"min\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtInteger \"min\" expects *NtInteger argument, got %T", args[0])
		}
		if n.Value < other.Value {
			return NewInteger(n.Value), nil
		}
		return NewInteger(other.Value), nil

	case "max":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtInteger \"max\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtInteger)
		if !ok {
			return nil, fmt.Errorf("NtInteger \"max\" expects *NtInteger argument, got %T", args[0])
		}
		if n.Value > other.Value {
			return NewInteger(n.Value), nil
		}
		return NewInteger(other.Value), nil

	default:
		if IntegerClass != nil {
			if m, ok := IntegerClass.Lookup(sel); ok {
				return m.Fn(n, args)
			}
		}
		return nil, fmt.Errorf("NtInteger does not understand %q", sel)
	}
}

func (n *NtInteger) arithmetic(sel string, other *NtInteger) (Object, error) {
	switch sel {
	case "+":
		return NewInteger(n.Value + other.Value), nil
	case "-":
		return NewInteger(n.Value - other.Value), nil
	case "*":
		return NewInteger(n.Value * other.Value), nil
	case "/":
		if other.Value == 0 {
			return nil, fmt.Errorf("NtInteger division by zero")
		}
		return NewInteger(n.Value / other.Value), nil
	case "%":
		if other.Value == 0 {
			return nil, fmt.Errorf("NtInteger modulo by zero")
		}
		return NewInteger(n.Value % other.Value), nil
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

func (n *NtInteger) Class() *NtClass { return IntegerClass }

func (n *NtInteger) String() string {
	return fmt.Sprintf("%d", n.Value)
}

// NewInteger creates a new NtInteger with the given value.
func NewInteger(v int64) *NtInteger {
	return &NtInteger{Value: v}
}

// ---------------------------------------------------------------------------
// NtFloat
// ---------------------------------------------------------------------------

// NtFloat represents a floating-point value in the Newtalk runtime.
type NtFloat struct {
	Value float64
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
		return NewFloat(math.Sqrt(n.Value)), nil

	case "abs":
		return NewFloat(math.Abs(n.Value)), nil

	case "min":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtFloat \"min\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("NtFloat \"min\" expects *NtFloat argument, got %T", args[0])
		}
		return NewFloat(math.Min(n.Value, other.Value)), nil

	case "max":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtFloat \"max\" expects exactly 1 argument, got %d", len(args))
		}
		other, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("NtFloat \"max\" expects *NtFloat argument, got %T", args[0])
		}
		return NewFloat(math.Max(n.Value, other.Value)), nil

	default:
		if FloatClass != nil {
			if m, ok := FloatClass.Lookup(sel); ok {
				return m.Fn(n, args)
			}
		}
		return nil, fmt.Errorf("NtFloat does not understand %q", sel)
	}
}

func (n *NtFloat) arithmetic(sel string, other *NtFloat) (Object, error) {
	switch sel {
	case "+":
		return NewFloat(n.Value + other.Value), nil
	case "-":
		return NewFloat(n.Value - other.Value), nil
	case "*":
		return NewFloat(n.Value * other.Value), nil
	case "/":
		if other.Value == 0 {
			return nil, fmt.Errorf("NtFloat division by zero")
		}
		return NewFloat(n.Value / other.Value), nil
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

func (n *NtFloat) Class() *NtClass { return FloatClass }

func (n *NtFloat) String() string {
	return fmt.Sprintf("%g", n.Value)
}

// NewFloat creates a new NtFloat with the given value.
func NewFloat(v float64) *NtFloat {
	return &NtFloat{Value: v}
}

// ---------------------------------------------------------------------------
// NtString
// ---------------------------------------------------------------------------

// NtString represents a string value in the Newtalk runtime.
type NtString struct {
	Value string
}

func (n *NtString) Send(sel string, args []Object) (Object, error) {
	switch sel {
	case "++":
		if len(args) != 1 {
			return nil, fmt.Errorf("NtString \"++\" expects exactly 1 argument, got %d", len(args))
		}
		return NewString(n.Value + args[0].String()), nil

	case "length":
		return NewInteger(int64(utf8.RuneCountInString(n.Value))), nil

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
			elements[i] = NewString(p)
		}
		return NewArray(elements), nil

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
		return NewString(strings.TrimSpace(n.Value)), nil

	case "toUpper":
		return NewString(strings.ToUpper(n.Value)), nil

	case "toLower":
		return NewString(strings.ToLower(n.Value)), nil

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
		return NewString(string(runes[start:end])), nil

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
		return NewString(match), nil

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
			elements[i] = NewString(m)
		}
		return NewArray(elements), nil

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
		return NewString(re.ReplaceAllString(n.Value, replacement.Value)), nil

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
	return &NtString{Value: v}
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
