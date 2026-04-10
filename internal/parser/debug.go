package parser

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// DumpProgram returns a JSON debug representation of the parsed AST.
func DumpProgram(prog *Program) string {
	data, err := json.MarshalIndent(debugValue(prog), "", "  ")
	if err != nil {
		return fmt.Sprintf("%#v", prog)
	}
	return string(data)
}

func debugValue(value any) any {
	if value == nil {
		return nil
	}
	if node, ok := value.(Node); ok {
		return debugNode(node)
	}

	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Interface, reflect.Pointer:
		if rv.IsNil() {
			return nil
		}
		return debugValue(rv.Elem().Interface())
	case reflect.Slice, reflect.Array:
		items := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			items[i] = debugValue(rv.Index(i).Interface())
		}
		return items
	case reflect.Struct:
		out := make(map[string]any)
		rt := rv.Type()
		for i := 0; i < rv.NumField(); i++ {
			field := rt.Field(i)
			if !field.IsExported() {
				continue
			}
			out[field.Name] = debugValue(rv.Field(i).Interface())
		}
		return out
	default:
		return value
	}
}

func debugNode(node Node) map[string]any {
	out := map[string]any{
		"type": node.nodeType(),
		"Pos": map[string]int{
			"Line":   node.Pos().Line,
			"Column": node.Pos().Column,
		},
	}

	rv := reflect.ValueOf(node)
	if rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	rt := rv.Type()
	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)
		if !field.IsExported() || field.Name == "DeclPos" {
			continue
		}
		out[field.Name] = debugValue(rv.Field(i).Interface())
	}
	return out
}
