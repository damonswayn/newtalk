package runtime

type Builtins struct {
	IntegerClass *NtClass
	FloatClass   *NtClass
	ArrayClass   *NtClass
	RangeClass   *NtClass
}

var defaultBuiltins *Builtins

func NewBuiltins() *Builtins {
	return &Builtins{
		IntegerClass: NewClass("Integer", nil, nil),
		FloatClass:   NewClass("Float", nil, nil),
		ArrayClass:   NewClass("Array", nil, nil),
		RangeClass:   NewClass("Range", nil, nil),
	}
}

func InitBuiltinClasses() {
	defaultBuiltins = NewBuiltins()
	IntegerClass = defaultBuiltins.IntegerClass
	FloatClass = defaultBuiltins.FloatClass
	ArrayClass = defaultBuiltins.ArrayClass
	RangeClass = defaultBuiltins.RangeClass
}

func DefaultBuiltins() *Builtins {
	if defaultBuiltins == nil {
		InitBuiltinClasses()
	}
	return defaultBuiltins
}

func BuiltinsFromEnv(env *Env) *Builtins {
	if env == nil {
		return DefaultBuiltins()
	}

	integerClass, ok := lookupBuiltinClass(env, "Integer")
	if !ok {
		return DefaultBuiltins()
	}
	floatClass, ok := lookupBuiltinClass(env, "Float")
	if !ok {
		return DefaultBuiltins()
	}
	arrayClass, ok := lookupBuiltinClass(env, "Array")
	if !ok {
		return DefaultBuiltins()
	}
	rangeClass, ok := lookupBuiltinClass(env, "Range")
	if !ok {
		return DefaultBuiltins()
	}

	return &Builtins{
		IntegerClass: integerClass,
		FloatClass:   floatClass,
		ArrayClass:   arrayClass,
		RangeClass:   rangeClass,
	}
}

func lookupBuiltinClass(env *Env, name string) (*NtClass, bool) {
	obj, err := env.Get(name)
	if err != nil {
		return nil, false
	}
	cls, ok := obj.(*NtClass)
	return cls, ok
}

func normalizeBuiltins(b *Builtins) *Builtins {
	if b == nil {
		return DefaultBuiltins()
	}
	return b
}

func (b *Builtins) NewInteger(v int64) *NtInteger {
	b = normalizeBuiltins(b)
	return &NtInteger{Value: v, builtins: b}
}

func (b *Builtins) NewFloat(v float64) *NtFloat {
	b = normalizeBuiltins(b)
	return &NtFloat{Value: v, builtins: b}
}

func (b *Builtins) NewString(v string) *NtString {
	b = normalizeBuiltins(b)
	return &NtString{Value: v, builtins: b}
}

func (b *Builtins) NewArray(elements []Object) *NtArray {
	b = normalizeBuiltins(b)
	if elements == nil {
		elements = []Object{}
	}
	return &NtArray{Elements: elements, builtins: b}
}

func (b *Builtins) NewDict(entries []NtDictEntry) *NtDict {
	b = normalizeBuiltins(b)
	if entries == nil {
		entries = []NtDictEntry{}
	}
	return &NtDict{Entries: entries, builtins: b}
}

func (b *Builtins) NewRange(start, end int64) *NtRange {
	b = normalizeBuiltins(b)
	return &NtRange{Start: start, End: end, builtins: b}
}

func (b *Builtins) NewMessage(selector string, args []Object) *NtMessage {
	b = normalizeBuiltins(b)
	return &NtMessage{
		Selector: selector,
		Args:     append([]Object(nil), args...),
		builtins: b,
	}
}

func BuiltinsFor(obj Object) *Builtins {
	switch v := obj.(type) {
	case *NtInteger:
		return normalizeBuiltins(v.builtins)
	case *NtFloat:
		return normalizeBuiltins(v.builtins)
	case *NtString:
		return normalizeBuiltins(v.builtins)
	case *NtArray:
		return normalizeBuiltins(v.builtins)
	case *NtDict:
		return normalizeBuiltins(v.builtins)
	case *NtRange:
		return normalizeBuiltins(v.builtins)
	case *NtMessage:
		return normalizeBuiltins(v.builtins)
	default:
		return DefaultBuiltins()
	}
}
