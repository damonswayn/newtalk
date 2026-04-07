package runtime

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	gomath "math"
	"os"
	"strings"
)

// RegisterBuiltins defines the built-in functions (print, println) in the given
// environment, writing their output to w.
func RegisterBuiltins(env *Env, w io.Writer, r io.Reader) *Builtins {
	return RegisterBuiltinsWithServices(env, w, r, RuntimeServices{})
}

func RegisterBuiltinsWithServices(env *Env, w io.Writer, r io.Reader, services RuntimeServices) *Builtins {
	services = normalizeRuntimeServices(services)

	builtins := NewBuiltins()
	env.Define("Integer", builtins.IntegerClass, false)
	env.Define("Float", builtins.FloatClass, false)
	env.Define("Array", builtins.ArrayClass, false)
	env.Define("Range", builtins.RangeClass, false)

	builtins.ArrayClass.Define("iterator", &NtMethod{
		Name: "iterator",
		Fn: func(self Object, args []Object) (Object, error) {
			arr := self.(*NtArray)
			return NewArrayIterator(arr.Elements), nil
		},
	})

	builtins.RangeClass.Define("iterator", &NtMethod{
		Name: "iterator",
		Fn: func(self Object, args []Object) (Object, error) {
			r := self.(*NtRange)
			return NewRangeIteratorWithBuiltins(r.Start, r.End, BuiltinsFor(r)), nil
		},
	})

	env.Define("print", NewBuiltinFunc("print", func(args []Object) (Object, error) {
		for _, arg := range args {
			_, err := fmt.Fprint(w, arg.String())
			if err != nil {
				return nil, fmt.Errorf("print: %w", err)
			}
		}
		return NtNilValue, nil
	}), false)

	env.Define("println", NewBuiltinFunc("println", func(args []Object) (Object, error) {
		for _, arg := range args {
			_, err := fmt.Fprint(w, arg.String())
			if err != nil {
				return nil, fmt.Errorf("println: %w", err)
			}
		}
		_, err := fmt.Fprint(w, "\n")
		if err != nil {
			return nil, fmt.Errorf("println: %w", err)
		}
		return NtNilValue, nil
	}), false)

	registerMathBuiltins(env, builtins, services)

	// FileStream class
	env.Define("FileStream", NewFileStreamClass(), false)

	// readLine reads a line from the reader (stdin in production)
	scanner := bufio.NewScanner(r)
	env.Define("readLine", NewBuiltinFunc("readLine", func(args []Object) (Object, error) {
		if scanner.Scan() {
			return builtins.NewString(scanner.Text()), nil
		}
		return NtNilValue, nil
	}), false)

	// exit terminates the process
	env.Define("exit", NewBuiltinFunc("exit", func(args []Object) (Object, error) {
		code := 0
		if len(args) > 0 {
			if intArg, ok := args[0].(*NtInteger); ok {
				code = int(intArg.Value)
			}
		}
		services.Exit(code)
		return NtNilValue, nil
	}), false)

	// clock returns current time as seconds since Unix epoch
	env.Define("clock", NewBuiltinFunc("clock", func(args []Object) (Object, error) {
		return builtins.NewFloat(float64(services.Now().UnixNano()) / 1e9), nil
	}), false)

	registerJSONBuiltins(env, builtins)
	registerHTTPBuiltins(env, builtins, services)
	registerEnvBuiltins(env, builtins)
	registerProcessBuiltins(env, builtins, services)

	return builtins
}

func registerMathBuiltins(env *Env, builtins *Builtins, services RuntimeServices) {
	mathMod := NewModule("Math")
	mathMod.Define("pi", builtins.NewFloat(3.141592653589793))
	mathMod.Define("e", builtins.NewFloat(2.718281828459045))
	mathMod.Define("floor", NewBuiltinFunc("Math.floor", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.floor expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.floor expects NtFloat, got %T", args[0])
		}
		return builtins.NewInteger(int64(gomath.Floor(f.Value))), nil
	}))
	mathMod.Define("ceil", NewBuiltinFunc("Math.ceil", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.ceil expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.ceil expects NtFloat, got %T", args[0])
		}
		return builtins.NewInteger(int64(gomath.Ceil(f.Value))), nil
	}))
	mathMod.Define("round", NewBuiltinFunc("Math.round", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.round expects 1 argument, got %d", len(args))
		}
		f, ok := args[0].(*NtFloat)
		if !ok {
			return nil, fmt.Errorf("Math.round expects NtFloat, got %T", args[0])
		}
		return builtins.NewInteger(int64(gomath.Round(f.Value))), nil
	}))
	mathMod.Define("random", NewBuiltinFunc("Math.random", func(args []Object) (Object, error) {
		return builtins.NewFloat(services.RandFloat64()), nil
	}))
	mathMod.Define("abs", NewBuiltinFunc("Math.abs", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Math.abs expects 1 argument")
		}
		switch v := args[0].(type) {
		case *NtInteger:
			if v.Value < 0 {
				return builtins.NewInteger(-v.Value), nil
			}
			return v, nil
		case *NtFloat:
			return builtins.NewFloat(gomath.Abs(v.Value)), nil
		default:
			return nil, fmt.Errorf("Math.abs expects a number, got %T", args[0])
		}
	}))
	mathMod.Define("min", NewBuiltinFunc("Math.min", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Math.min expects 2 arguments")
		}
		switch a := args[0].(type) {
		case *NtInteger:
			b, ok := args[1].(*NtInteger)
			if !ok {
				return nil, fmt.Errorf("Math.min: both arguments must be the same type")
			}
			if a.Value < b.Value {
				return a, nil
			}
			return b, nil
		case *NtFloat:
			b, ok := args[1].(*NtFloat)
			if !ok {
				return nil, fmt.Errorf("Math.min: both arguments must be the same type")
			}
			return builtins.NewFloat(gomath.Min(a.Value, b.Value)), nil
		default:
			return nil, fmt.Errorf("Math.min expects numbers")
		}
	}))
	mathMod.Define("max", NewBuiltinFunc("Math.max", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Math.max expects 2 arguments")
		}
		switch a := args[0].(type) {
		case *NtInteger:
			b, ok := args[1].(*NtInteger)
			if !ok {
				return nil, fmt.Errorf("Math.max: both arguments must be the same type")
			}
			if a.Value > b.Value {
				return a, nil
			}
			return b, nil
		case *NtFloat:
			b, ok := args[1].(*NtFloat)
			if !ok {
				return nil, fmt.Errorf("Math.max: both arguments must be the same type")
			}
			return builtins.NewFloat(gomath.Max(a.Value, b.Value)), nil
		default:
			return nil, fmt.Errorf("Math.max expects numbers")
		}
	}))
	mathMod.Define("pow", NewBuiltinFunc("Math.pow", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Math.pow expects 2 arguments")
		}
		var base float64
		switch v := args[0].(type) {
		case *NtInteger:
			base = float64(v.Value)
		case *NtFloat:
			base = v.Value
		default:
			return nil, fmt.Errorf("Math.pow expects numbers")
		}

		var exp float64
		switch v := args[1].(type) {
		case *NtInteger:
			exp = float64(v.Value)
		case *NtFloat:
			exp = v.Value
		default:
			return nil, fmt.Errorf("Math.pow expects numbers")
		}

		return builtins.NewFloat(gomath.Pow(base, exp)), nil
	}))
	env.Define("Math", mathMod, false)
}

func registerJSONBuiltins(env *Env, builtins *Builtins) {
	jsonMod := NewModule("JSON")

	jsonMod.Define("parse", NewBuiltinFunc("JSON.parse", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("JSON.parse expects 1 argument")
		}
		s, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("JSON.parse expects string, got %T", args[0])
		}
		var raw interface{}
		if err := json.Unmarshal([]byte(s.Value), &raw); err != nil {
			return nil, fmt.Errorf("JSON.parse: %v", err)
		}
		return jsonToNewtalkWithBuiltins(raw, builtins)
	}))

	jsonMod.Define("stringify", NewBuiltinFunc("JSON.stringify", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("JSON.stringify expects 1 argument")
		}
		goVal := newtalkToGo(args[0])
		data, err := json.Marshal(goVal)
		if err != nil {
			return nil, fmt.Errorf("JSON.stringify: %v", err)
		}
		return builtins.NewString(string(data)), nil
	}))

	env.Define("JSON", jsonMod, false)
}

func registerHTTPBuiltins(env *Env, builtins *Builtins, services RuntimeServices) {
	httpMod := NewModule("HTTP")

	httpMod.Define("get", NewBuiltinFunc("HTTP.get", func(args []Object) (Object, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("HTTP.get expects at least 1 argument (url)")
		}
		url, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("HTTP.get expects string url, got %T", args[0])
		}
		req, err := newHTTPRequest("GET", url.Value, nil, "")
		if err != nil {
			return nil, fmt.Errorf("HTTP.get: %v", err)
		}
		resp, err := services.HTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("HTTP.get: %v", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("HTTP.get: reading body: %v", err)
		}
		return builtins.NewDict([]NtDictEntry{
			{Key: builtins.NewString("status"), Value: builtins.NewInteger(int64(resp.StatusCode))},
			{Key: builtins.NewString("body"), Value: builtins.NewString(string(body))},
		}), nil
	}))

	httpMod.Define("post", NewBuiltinFunc("HTTP.post", func(args []Object) (Object, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("HTTP.post expects at least 2 arguments (url, body)")
		}
		url, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("HTTP.post expects string url")
		}
		bodyStr, ok := args[1].(*NtString)
		if !ok {
			return nil, fmt.Errorf("HTTP.post expects string body")
		}
		contentType := "application/json"
		if len(args) >= 3 {
			ct, ok := args[2].(*NtString)
			if ok {
				contentType = ct.Value
			}
		}
		req, err := newPostRequest(url.Value, bodyStr.Value, contentType)
		if err != nil {
			return nil, fmt.Errorf("HTTP.post: %v", err)
		}
		resp, err := services.HTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("HTTP.post: %v", err)
		}
		defer resp.Body.Close()
		respBody, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("HTTP.post: reading body: %v", err)
		}
		return builtins.NewDict([]NtDictEntry{
			{Key: builtins.NewString("status"), Value: builtins.NewInteger(int64(resp.StatusCode))},
			{Key: builtins.NewString("body"), Value: builtins.NewString(string(respBody))},
		}), nil
	}))

	env.Define("HTTP", httpMod, false)
}

func registerEnvBuiltins(env *Env, builtins *Builtins) {
	envMod := NewModule("Env")

	envMod.Define("get", NewBuiltinFunc("Env.get", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Env.get expects 1 argument")
		}
		name, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("Env.get expects string, got %T", args[0])
		}
		val, exists := os.LookupEnv(name.Value)
		if !exists {
			return NtNilValue, nil
		}
		return builtins.NewString(val), nil
	}))

	envMod.Define("set", NewBuiltinFunc("Env.set", func(args []Object) (Object, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("Env.set expects 2 arguments")
		}
		name, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("Env.set expects string name")
		}
		value, ok := args[1].(*NtString)
		if !ok {
			return nil, fmt.Errorf("Env.set expects string value")
		}
		if err := os.Setenv(name.Value, value.Value); err != nil {
			return nil, fmt.Errorf("Env.set: %v", err)
		}
		return NtNilValue, nil
	}))

	envMod.Define("all", NewBuiltinFunc("Env.all", func(args []Object) (Object, error) {
		entries := []NtDictEntry{}
		for _, kv := range os.Environ() {
			parts := strings.SplitN(kv, "=", 2)
			if len(parts) == 2 {
				entries = append(entries, NtDictEntry{Key: builtins.NewString(parts[0]), Value: builtins.NewString(parts[1])})
			}
		}
		return builtins.NewDict(entries), nil
	}))

	env.Define("Env", envMod, false)
}

func registerProcessBuiltins(env *Env, builtins *Builtins, services RuntimeServices) {
	processMod := NewModule("Process")

	processMod.Define("exec", NewBuiltinFunc("Process.exec", func(args []Object) (Object, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("Process.exec expects 1 argument")
		}
		cmdStr, ok := args[0].(*NtString)
		if !ok {
			return nil, fmt.Errorf("Process.exec expects string command")
		}
		result, err := services.ProcessRunner.Run(cmdStr.Value)
		if err != nil {
			return nil, fmt.Errorf("Process.exec: %v", err)
		}
		return builtins.NewDict([]NtDictEntry{
			{Key: builtins.NewString("stdout"), Value: builtins.NewString(result.Stdout)},
			{Key: builtins.NewString("stderr"), Value: builtins.NewString(result.Stderr)},
			{Key: builtins.NewString("exitCode"), Value: builtins.NewInteger(int64(result.ExitCode))},
		}), nil
	}))

	processMod.Define("args", NewBuiltinFunc("Process.args", func(args []Object) (Object, error) {
		osArgs := os.Args
		elems := make([]Object, len(osArgs))
		for i, a := range osArgs {
			elems[i] = builtins.NewString(a)
		}
		return builtins.NewArray(elems), nil
	}))

	env.Define("Process", processMod, false)
}

// ---------------------------------------------------------------------------
// JSON conversion helpers
// ---------------------------------------------------------------------------

func jsonToNewtalk(val interface{}) (Object, error) {
	return jsonToNewtalkWithBuiltins(val, DefaultBuiltins())
}

func jsonToNewtalkWithBuiltins(val interface{}, builtins *Builtins) (Object, error) {
	builtins = normalizeBuiltins(builtins)
	switch v := val.(type) {
	case nil:
		return NtNilValue, nil
	case bool:
		return NewBool(v), nil
	case float64:
		if v == float64(int64(v)) {
			return builtins.NewInteger(int64(v)), nil
		}
		return builtins.NewFloat(v), nil
	case string:
		return builtins.NewString(v), nil
	case []interface{}:
		elems := make([]Object, len(v))
		for i, item := range v {
			obj, err := jsonToNewtalkWithBuiltins(item, builtins)
			if err != nil {
				return nil, err
			}
			elems[i] = obj
		}
		return builtins.NewArray(elems), nil
	case map[string]interface{}:
		entries := make([]NtDictEntry, 0, len(v))
		for key, item := range v {
			obj, err := jsonToNewtalkWithBuiltins(item, builtins)
			if err != nil {
				return nil, err
			}
			entries = append(entries, NtDictEntry{Key: builtins.NewString(key), Value: obj})
		}
		return builtins.NewDict(entries), nil
	default:
		return builtins.NewString(fmt.Sprintf("%v", v)), nil
	}
}

func newtalkToGo(obj Object) interface{} {
	switch v := obj.(type) {
	case *NtNil:
		return nil
	case *NtBool:
		return v.Value
	case *NtInteger:
		return v.Value
	case *NtFloat:
		return v.Value
	case *NtString:
		return v.Value
	case *NtArray:
		arr := make([]interface{}, len(v.Elements))
		for i, el := range v.Elements {
			arr[i] = newtalkToGo(el)
		}
		return arr
	case *NtDict:
		m := make(map[string]interface{})
		for _, e := range v.Entries {
			key := e.Key.String()
			m[key] = newtalkToGo(e.Value)
		}
		return m
	default:
		return obj.String()
	}
}
