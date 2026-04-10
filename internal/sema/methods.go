package sema

import (
	"fmt"
	"sort"
	"strings"
)

type callCase struct {
	params []TypeName
	result TypeName
}

type methodSignature struct {
	cases    []callCase
	anyArity bool
	result   TypeName
}

func exactMethod(result TypeName, params ...TypeName) methodSignature {
	return methodSignature{
		cases: []callCase{
			{params: append([]TypeName(nil), params...), result: result},
		},
	}
}

func methodWithCases(cases ...callCase) methodSignature {
	return methodSignature{cases: append([]callCase(nil), cases...)}
}

func variadicMethod(result TypeName) methodSignature {
	return methodSignature{anyArity: true, result: result}
}

func (s methodSignature) acceptsArity(got int) bool {
	if s.anyArity {
		return true
	}
	for _, candidate := range s.cases {
		if len(candidate.params) == got {
			return true
		}
	}
	return false
}

func (s methodSignature) arityMessage() string {
	if s.anyArity {
		return "any number of arguments"
	}

	arities := make([]int, 0, len(s.cases))
	seen := make(map[int]struct{}, len(s.cases))
	for _, candidate := range s.cases {
		arity := len(candidate.params)
		if _, ok := seen[arity]; ok {
			continue
		}
		seen[arity] = struct{}{}
		arities = append(arities, arity)
	}
	sort.Ints(arities)

	switch len(arities) {
	case 0:
		return "no arguments"
	case 1:
		if arities[0] == 1 {
			return "1 argument"
		}
		return fmt.Sprintf("%d arguments", arities[0])
	case 2:
		return fmt.Sprintf("%d or %d arguments", arities[0], arities[1])
	default:
		parts := make([]string, len(arities))
		for i, arity := range arities {
			parts[i] = fmt.Sprintf("%d", arity)
		}
		return strings.Join(parts, ", ") + " arguments"
	}
}

func (s methodSignature) matchingCase(got int) (callCase, bool) {
	for _, candidate := range s.cases {
		if len(candidate.params) == got {
			return candidate, true
		}
	}
	return callCase{}, false
}

func callableTypeName(name string) TypeName {
	return TypeName("$callable:" + name)
}

func moduleTypeName(name string) TypeName {
	return TypeName("$module:" + name)
}

func classObjectTypeName(name string) TypeName {
	return TypeName("$class:" + name)
}

func traitSelfTypeName(name string) TypeName {
	return TypeName("$traitself:" + name)
}

func builtinMethodRegistry() map[TypeName]map[string]methodSignature {
	iterableMethods := map[string]methodSignature{
		"map":        exactMethod(TypeArray, TypeBlock),
		"filter":     exactMethod(TypeArray, TypeBlock),
		"reject":     exactMethod(TypeArray, TypeBlock),
		"reduce":     exactMethod(TypeDynamic, TypeDynamic, TypeBlock),
		"inject":     exactMethod(TypeDynamic, TypeDynamic, TypeBlock),
		"flatMap":    exactMethod(TypeArray, TypeBlock),
		"first":      exactMethod(TypeDynamic),
		"last":       exactMethod(TypeDynamic),
		"isEmpty":    exactMethod(TypeBool),
		"contains":   exactMethod(TypeBool, TypeDynamic),
		"detect":     exactMethod(TypeDynamic, TypeBlock),
		"anySatisfy": exactMethod(TypeBool, TypeBlock),
		"allSatisfy": exactMethod(TypeBool, TypeBlock),
		"indexOf":    exactMethod(TypeInteger, TypeDynamic),
		"toArray":    exactMethod(TypeArray),
	}

	registry := map[TypeName]map[string]methodSignature{
		TypeNumber: {
			"+":        exactMethod(TypeNumber, TypeNumber),
			"-":        exactMethod(TypeNumber, TypeNumber),
			"*":        exactMethod(TypeNumber, TypeNumber),
			"/":        exactMethod(TypeNumber, TypeNumber),
			"==":       exactMethod(TypeBool, TypeDynamic),
			"!=":       exactMethod(TypeBool, TypeDynamic),
			"<":        exactMethod(TypeBool, TypeNumber),
			">":        exactMethod(TypeBool, TypeNumber),
			"<=":       exactMethod(TypeBool, TypeNumber),
			">=":       exactMethod(TypeBool, TypeNumber),
			"sqrt":     exactMethod(TypeFloat),
			"toString": exactMethod(TypeString),
			"abs":      exactMethod(TypeNumber),
			"min":      exactMethod(TypeNumber, TypeNumber),
			"max":      exactMethod(TypeNumber, TypeNumber),
		},
		TypeInteger: {
			"+":        exactMethod(TypeInteger, TypeInteger),
			"-":        exactMethod(TypeInteger, TypeInteger),
			"*":        exactMethod(TypeInteger, TypeInteger),
			"/":        exactMethod(TypeInteger, TypeInteger),
			"%":        exactMethod(TypeInteger, TypeInteger),
			"==":       exactMethod(TypeBool, TypeDynamic),
			"!=":       exactMethod(TypeBool, TypeDynamic),
			"<":        exactMethod(TypeBool, TypeInteger),
			">":        exactMethod(TypeBool, TypeInteger),
			"<=":       exactMethod(TypeBool, TypeInteger),
			">=":       exactMethod(TypeBool, TypeInteger),
			"sqrt":     exactMethod(TypeFloat),
			"toString": exactMethod(TypeString),
			"toFloat":  exactMethod(TypeFloat),
			"abs":      exactMethod(TypeInteger),
			"min":      exactMethod(TypeInteger, TypeInteger),
			"max":      exactMethod(TypeInteger, TypeInteger),
		},
		TypeFloat: {
			"+":         exactMethod(TypeFloat, TypeFloat),
			"-":         exactMethod(TypeFloat, TypeFloat),
			"*":         exactMethod(TypeFloat, TypeFloat),
			"/":         exactMethod(TypeFloat, TypeFloat),
			"==":        exactMethod(TypeBool, TypeDynamic),
			"!=":        exactMethod(TypeBool, TypeDynamic),
			"<":         exactMethod(TypeBool, TypeFloat),
			">":         exactMethod(TypeBool, TypeFloat),
			"<=":        exactMethod(TypeBool, TypeFloat),
			">=":        exactMethod(TypeBool, TypeFloat),
			"sqrt":      exactMethod(TypeFloat),
			"toString":  exactMethod(TypeString),
			"toInteger": exactMethod(TypeInteger),
			"abs":       exactMethod(TypeFloat),
			"min":       exactMethod(TypeFloat, TypeFloat),
			"max":       exactMethod(TypeFloat, TypeFloat),
		},
		TypeString: {
			"++":           exactMethod(TypeString, TypeDynamic),
			"length":       exactMethod(TypeInteger),
			"==":           exactMethod(TypeBool, TypeDynamic),
			"!=":           exactMethod(TypeBool, TypeDynamic),
			"<":            exactMethod(TypeBool, TypeString),
			"split":        exactMethod(TypeArray, TypeString),
			"contains":     exactMethod(TypeBool, TypeString),
			"trim":         exactMethod(TypeString),
			"toUpper":      exactMethod(TypeString),
			"toLower":      exactMethod(TypeString),
			"substring":    exactMethod(TypeString, TypeInteger, TypeInteger),
			"matchesRegex": exactMethod(TypeBool, TypeString),
			"findRegex":    exactMethod(TypeDynamic, TypeString),
			"findAllRegex": exactMethod(TypeArray, TypeString),
			"replaceRegex": exactMethod(TypeString, TypeString, TypeString),
			"startsWith":   exactMethod(TypeBool, TypeString),
			"endsWith":     exactMethod(TypeBool, TypeString),
			"replace":      exactMethod(TypeString, TypeString, TypeString),
			"repeat":       exactMethod(TypeString, TypeInteger),
			"padLeft":      exactMethod(TypeString, TypeInteger, TypeString),
			"padRight":     exactMethod(TypeString, TypeInteger, TypeString),
			"toString":     exactMethod(TypeString),
			"toInteger":    exactMethod(TypeDynamic),
			"toFloat":      exactMethod(TypeDynamic),
		},
		TypeBool: {
			"!":        exactMethod(TypeBool),
			"&&":       exactMethod(TypeBool, TypeBool),
			"||":       exactMethod(TypeBool, TypeBool),
			"==":       exactMethod(TypeBool, TypeDynamic),
			"!=":       exactMethod(TypeBool, TypeDynamic),
			"toString": exactMethod(TypeString),
		},
		TypeNil: {
			"==":       exactMethod(TypeBool, TypeDynamic),
			"!=":       exactMethod(TypeBool, TypeDynamic),
			"toString": exactMethod(TypeString),
		},
		TypeSymbol: {
			"==":       exactMethod(TypeBool, TypeDynamic),
			"!=":       exactMethod(TypeBool, TypeDynamic),
			"toString": exactMethod(TypeString),
		},
		TypeSelector: {
			"==":       exactMethod(TypeBool, TypeDynamic),
			"!=":       exactMethod(TypeBool, TypeDynamic),
			"toString": exactMethod(TypeString),
		},
		TypeMessage: {
			"selector":       exactMethod(TypeSelector),
			"selectorString": exactMethod(TypeString),
			"arguments":      exactMethod(TypeArray),
			"argumentCount":  exactMethod(TypeInteger),
			"sendTo":         exactMethod(TypeDynamic, TypeDynamic),
			"==":             exactMethod(TypeBool, TypeDynamic),
			"!=":             exactMethod(TypeBool, TypeDynamic),
			"toString":       exactMethod(TypeString),
		},
		TypeArray: {
			"at":            exactMethod(TypeDynamic, TypeInteger),
			"length":        exactMethod(TypeInteger),
			"push":          exactMethod(TypeArray, TypeDynamic),
			"each":          exactMethod(TypeNil, TypeBlock),
			"sort":          methodWithCases(callCase{params: nil, result: TypeArray}, callCase{params: []TypeName{TypeBlock}, result: TypeArray}),
			"toString":      exactMethod(TypeString),
			"atPut":         exactMethod(TypeDynamic, TypeInteger, TypeDynamic),
			"iterator":      exactMethod(TypeDynamic),
			"reverse":       exactMethod(TypeArray),
			"zip":           exactMethod(TypeArray, TypeIterable),
			"eachWithIndex": exactMethod(TypeNil, TypeBlock),
			"take":          exactMethod(TypeArray, TypeInteger),
			"drop":          exactMethod(TypeArray, TypeInteger),
			"unique":        exactMethod(TypeArray),
			"chunk":         exactMethod(TypeArray, TypeInteger),
			"join":          exactMethod(TypeString, TypeString),
		},
		TypeDict: {
			"at":          exactMethod(TypeDynamic, TypeDynamic),
			"length":      exactMethod(TypeInteger),
			"keys":        exactMethod(TypeArray),
			"values":      exactMethod(TypeArray),
			"containsKey": exactMethod(TypeBool, TypeDynamic),
			"merge":       exactMethod(TypeDict, TypeDict),
			"remove":      exactMethod(TypeDict, TypeDynamic),
			"atPut":       exactMethod(TypeDynamic, TypeDynamic, TypeDynamic),
			"iterator":    exactMethod(TypeDynamic),
			"each":        exactMethod(TypeNil, TypeBlock),
			"toString":    exactMethod(TypeString),
		},
		TypeRange: {
			"each":     exactMethod(TypeNil, TypeBlock),
			"length":   exactMethod(TypeInteger),
			"toString": exactMethod(TypeString),
			"iterator": exactMethod(TypeDynamic),
		},
		TypeBlock: {
			"call":     variadicMethod(TypeDynamic),
			"toString": exactMethod(TypeString),
		},
		TypeFuture: {
			"done":     exactMethod(TypeBool),
			"toString": exactMethod(TypeString),
		},
		TypeFileStream: {
			"contents":  exactMethod(TypeString),
			"nextLine":  exactMethod(TypeDynamic),
			"write":     exactMethod(TypeNil, TypeDynamic),
			"writeLine": exactMethod(TypeNil, TypeDynamic),
			"close":     exactMethod(TypeNil),
			"toString":  exactMethod(TypeString),
		},
		TypeIterable:   iterableMethods,
		TypeCollection: iterableMethods,
	}

	for selector, sig := range iterableMethods {
		registry[TypeArray][selector] = sig
		registry[TypeRange][selector] = sig
	}

	for _, methods := range registry {
		methods["respondsTo"] = exactMethod(TypeBool, TypeSelector)
		methods["perform"] = variadicMethod(TypeDynamic)
		methods["performWithArguments"] = exactMethod(TypeDynamic, TypeSelector, TypeArray)
		methods["className"] = exactMethod(TypeString)
		methods["selectors"] = exactMethod(TypeArray)
	}

	return registry
}
