package runtime

import (
	"fmt"
	"sort"
)

// handleReflectionSendList is the common form of handleReflectionSend for
// types whose "understands" set is a fixed list of native selectors plus
// whatever the class method table (if any) exposes. class may be nil for
// types without a class. Most call sites should prefer this over the
// closure form.
func handleReflectionSendList(
	receiverType string,
	self Object,
	class *NtClass,
	sel string,
	args []Object,
	native ...string,
) (Object, bool, error) {
	return handleReflectionSend(receiverType, self, sel, args, func(target string) bool {
		return supportsSelectorWithClass(class, target, native...)
	})
}

func handleReflectionSend(
	receiverType string,
	self Object,
	sel string,
	args []Object,
	understands func(string) bool,
) (Object, bool, error) {
	switch sel {
	case "className":
		if len(args) != 0 {
			return nil, true, fmt.Errorf("%s.className expects exactly 0 arguments, got %d", receiverType, len(args))
		}
		return NewString(reflectionClassName(self)), true, nil
	case "selectors":
		if len(args) != 0 {
			return nil, true, fmt.Errorf("%s.selectors expects exactly 0 arguments, got %d", receiverType, len(args))
		}
		return selectorArray(reflectionSelectorNames(self)), true, nil
	case "respondsTo":
		if len(args) != 1 {
			return nil, true, fmt.Errorf("%s.respondsTo expects exactly 1 argument, got %d", receiverType, len(args))
		}
		targetSelector, err := selectorNameFromObject(receiverType, "respondsTo", args[0])
		if err != nil {
			return nil, true, err
		}
		return NewBool(understands(targetSelector)), true, nil
	case "perform":
		if len(args) == 0 {
			return nil, true, fmt.Errorf("%s.perform expects at least 1 argument, got %d", receiverType, len(args))
		}
		targetSelector, err := selectorNameFromObject(receiverType, "perform", args[0])
		if err != nil {
			return nil, true, err
		}
		result, sendErr := self.Send(targetSelector, args[1:])
		return result, true, sendErr
	case "performWithArguments":
		if len(args) != 2 {
			return nil, true, fmt.Errorf("%s.performWithArguments expects exactly 2 arguments, got %d", receiverType, len(args))
		}
		targetSelector, err := selectorNameFromObject(receiverType, "performWithArguments", args[0])
		if err != nil {
			return nil, true, err
		}
		targetArgs, err := selectorArgsFromObject(receiverType, "performWithArguments", args[1])
		if err != nil {
			return nil, true, err
		}
		result, sendErr := self.Send(targetSelector, targetArgs)
		return result, true, sendErr
	default:
		return nil, false, nil
	}
}

func selectorNameFromObject(receiverType string, message string, value Object) (string, error) {
	switch v := value.(type) {
	case *NtSymbol:
		return v.Name, nil
	case *NtString:
		return v.Value, nil
	default:
		return "", fmt.Errorf("%s.%s selector must be a Symbol or String, got %T", receiverType, message, value)
	}
}

func selectorArgsFromObject(receiverType string, message string, value Object) ([]Object, error) {
	array, ok := value.(*NtArray)
	if !ok {
		return nil, fmt.Errorf("%s.%s arguments must be an Array, got %T", receiverType, message, value)
	}
	return append([]Object(nil), array.Elements...), nil
}

func supportsSelector(selector string, selectors ...string) bool {
	if selector == "respondsTo" || selector == "perform" || selector == "performWithArguments" || selector == "className" || selector == "selectors" {
		return true
	}
	for _, candidate := range selectors {
		if selector == candidate {
			return true
		}
	}
	return false
}

func supportsSelectorWithClass(class *NtClass, selector string, selectors ...string) bool {
	if supportsSelector(selector, selectors...) {
		return true
	}
	if class == nil {
		return false
	}
	_, ok := class.Lookup(selector)
	return ok
}

func supportsInstanceSelector(inst *NtInstance, selector string) bool {
	if supportsSelector(selector, "toString") {
		return true
	}
	if _, ok := inst.Fields[selector]; ok {
		return true
	}
	if inst.Cls == nil {
		return false
	}
	_, ok := inst.Cls.Lookup(selector)
	return ok
}

func supportsClassObjectSelector(cls *NtClass, selector string) bool {
	if supportsSelector(selector, "toString", "name", "superclass", "instanceSelectors", "classSelectors", "protocols", "methodSource", "classMethodSource", "defines", "definesClass") {
		return true
	}
	if cls.MetaClass == nil {
		return false
	}
	_, ok := cls.MetaClass.Lookup(selector)
	return ok
}

func supportsModuleSelector(mod *NtModule, selector string) bool {
	if supportsSelector(selector, "toString", "name") {
		return true
	}
	_, ok := mod.Members[selector]
	return ok
}

func supportsActorSelector(ref *NtActorRef, selector string) bool {
	if supportsSelector(selector, "toString") {
		return true
	}
	_, ok := ref.methods[selector]
	return ok
}

func reflectionClassName(self Object) string {
	switch v := self.(type) {
	case *NtInteger:
		return "Integer"
	case *NtFloat:
		return "Float"
	case *NtString:
		return "String"
	case *NtBool:
		return "Bool"
	case *NtNil:
		return "Nil"
	case *NtSymbol:
		return "Symbol"
	case *NtArray:
		return "Array"
	case *NtDict:
		return "Dict"
	case *NtRange:
		return "Range"
	case *NtBlock:
		return "Block"
	case *NtBuiltinFunc:
		return "BuiltinFunction"
	case *NtFuture:
		return "Future"
	case *NtActorRef:
		return "Actor"
	case *NtArrayIterator:
		return "ArrayIterator"
	case *NtRangeIterator:
		return "RangeIterator"
	case *NtTrait:
		return "Trait"
	case *NtClass:
		return "Class"
	case *NtModule:
		return "Module"
	case *NtFileStreamClass:
		return "Class"
	case *NtFileStream:
		return "FileStream"
	case *NtMessage:
		return "Message"
	case *NtInstance:
		if v.Cls != nil {
			return v.Cls.Name
		}
		return "Object"
	default:
		return "Object"
	}
}

func reflectionSelectorNames(self Object) []string {
	switch v := self.(type) {
	case *NtInteger:
		return selectorsWithClass(v.Class(), "+", "-", "*", "/", "%", "==", "!=", "<", ">", "<=", ">=", "sqrt", "toString", "toFloat")
	case *NtFloat:
		return selectorsWithClass(v.Class(), "+", "-", "*", "/", "==", "!=", "<", ">", "<=", ">=", "sqrt", "toString", "toInteger")
	case *NtString:
		return sortedUniqueSelectors(
			"++", "length", "==", "!=", "<", "split", "contains", "trim", "toUpper", "toLower",
			"substring", "matchesRegex", "findRegex", "findAllRegex", "replaceRegex", "startsWith",
			"endsWith", "replace", "repeat", "padLeft", "padRight", "toString", "toInteger", "toFloat",
		)
	case *NtBool:
		return sortedUniqueSelectors("!", "&&", "||", "==", "!=", "toString")
	case *NtNil:
		return sortedUniqueSelectors("==", "!=", "toString")
	case *NtSymbol:
		return sortedUniqueSelectors("==", "!=", "toString")
	case *NtArray:
		return selectorsWithClass(v.Class(),
			"at", "length", "push", "each", "sort", "toString", "atPut", "iterator",
			"map", "filter", "reduce", "flatMap", "first", "last", "isEmpty", "contains",
			"indexOf", "toArray", "reverse", "zip", "eachWithIndex", "take", "drop", "unique",
			"chunk", "join", "reject", "detect", "anySatisfy", "allSatisfy", "inject",
		)
	case *NtDict:
		return sortedUniqueSelectors("at", "length", "keys", "values", "containsKey", "merge", "remove", "atPut", "iterator", "each", "toString")
	case *NtRange:
		return selectorsWithClass(v.Class(),
			"each", "length", "toString", "iterator",
			"map", "filter", "reduce", "flatMap", "first", "last", "isEmpty", "contains",
			"indexOf", "toArray", "reject", "detect", "anySatisfy", "allSatisfy", "inject",
		)
	case *NtBlock:
		return sortedUniqueSelectors("call", "toString")
	case *NtBuiltinFunc:
		return sortedUniqueSelectors("call", "toString")
	case *NtFuture:
		return sortedUniqueSelectors("done", "toString")
	case *NtActorRef:
		selectors := []string{"toString"}
		for selector := range v.methods {
			selectors = append(selectors, selector)
		}
		return sortedUniqueSelectors(selectors...)
	case *NtArrayIterator:
		return sortedUniqueSelectors("next", "toString")
	case *NtRangeIterator:
		return sortedUniqueSelectors("next", "toString")
	case *NtTrait:
		return sortedUniqueSelectors("toString")
	case *NtClass:
		return selectorsWithClass(v.MetaClass, "toString", "name", "superclass", "instanceSelectors", "classSelectors", "protocols", "methodSource", "classMethodSource", "defines", "definesClass")
	case *NtModule:
		selectors := []string{"toString", "name"}
		for selector := range v.Members {
			selectors = append(selectors, selector)
		}
		return sortedUniqueSelectors(selectors...)
	case *NtFileStreamClass:
		return sortedUniqueSelectors("open", "create", "exists", "toString")
	case *NtFileStream:
		return sortedUniqueSelectors("contents", "nextLine", "write", "writeLine", "close", "toString")
	case *NtMessage:
		return sortedUniqueSelectors("selector", "selectorString", "arguments", "argumentCount", "sendTo", "==", "!=", "toString")
	case *NtInstance:
		selectors := selectorsWithClass(v.Cls, "toString")
		for selector := range v.Fields {
			selectors = append(selectors, selector)
		}
		return sortedUniqueSelectors(selectors...)
	default:
		return sortedUniqueSelectors()
	}
}

func selectorsWithClass(class *NtClass, selectors ...string) []string {
	collected := append([]string(nil), selectors...)
	appendClassSelectors(class, &collected)
	return sortedUniqueSelectors(collected...)
}

func instanceSelectorNames(class *NtClass) []string {
	if class == nil {
		return []string{}
	}
	return selectorsWithClass(class)
}

func classSelectorNames(class *NtClass) []string {
	if class == nil {
		return []string{}
	}
	return selectorsWithClass(class.MetaClass)
}

func appendClassSelectors(class *NtClass, selectors *[]string) {
	if class == nil {
		return
	}
	appendClassSelectors(class.Superclass, selectors)
	for selector := range class.Methods {
		*selectors = append(*selectors, selector)
	}
}

func sortedUniqueSelectors(selectors ...string) []string {
	unique := make(map[string]struct{}, len(selectors))
	for _, selector := range selectors {
		if selector == "" {
			continue
		}
		unique[selector] = struct{}{}
	}
	for _, selector := range []string{"respondsTo", "perform", "performWithArguments", "className", "selectors"} {
		unique[selector] = struct{}{}
	}

	names := make([]string, 0, len(unique))
	for selector := range unique {
		names = append(names, selector)
	}
	sort.Strings(names)
	return names
}

func selectorArray(selectors []string) *NtArray {
	elements := make([]Object, len(selectors))
	for i, selector := range selectors {
		elements[i] = NewSymbol(selector)
	}
	return DefaultBuiltins().NewArray(elements)
}

func stringArray(values []string) *NtArray {
	elements := make([]Object, len(values))
	for i, value := range values {
		elements[i] = NewString(value)
	}
	return DefaultBuiltins().NewArray(elements)
}

func methodSourceValue(method *NtMethod, ok bool) Object {
	if !ok || method == nil || method.Source == "" {
		return NtNilValue
	}
	return NewString(method.Source)
}
