package runtime

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync/atomic"
)

// MethodRebuilder re-creates an NtMethod from its source text and an
// environment. The interpreter supplies the real implementation.
type MethodRebuilder func(source string, env *Env) (*NtMethod, error)

// BlockRebuilder re-creates an NtBlock from its source text and captured
// variable bindings. The interpreter supplies the real implementation.
type BlockRebuilder func(source string, captures map[string]Object) (*NtBlock, error)

// Deserializer reads the JSON-compatible maps produced by Serializer and
// rebuilds runtime Objects. Reference-tracked objects are stored by id so
// circular structures survive the round trip.
type Deserializer struct {
	refs            map[int]Object
	methodRebuilder MethodRebuilder
	blockRebuilder  BlockRebuilder
	globals         *Env
	builtins        *Builtins
}

// NewDeserializer creates a Deserializer. mr and br may be nil when the
// data contains no methods or blocks (primitives-only round trips, for
// example). globals is used to look up class references by name for
// instances and builtins.
func NewDeserializer(mr MethodRebuilder, br BlockRebuilder, globals *Env) *Deserializer {
	return &Deserializer{
		refs:            make(map[int]Object),
		methodRebuilder: mr,
		blockRebuilder:  br,
		globals:         globals,
		builtins:        BuiltinsFromEnv(globals),
	}
}

// DeserializeObject converts a JSON-compatible Go value (typically produced by
// Serializer.Serialize) back into a runtime Object.
func (d *Deserializer) DeserializeObject(data interface{}) (Object, error) {
	if data == nil {
		return NtNilValue, nil
	}

	m, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("deserialize: expected map, got %T", data)
	}

	// Back-reference.
	if refRaw, ok := m["ref"]; ok {
		id, err := toInt(refRaw)
		if err != nil {
			return nil, fmt.Errorf("deserialize ref: %w", err)
		}
		obj, ok := d.refs[id]
		if !ok {
			return nil, fmt.Errorf("deserialize: unknown ref id %d", id)
		}
		return obj, nil
	}

	typeStr, ok := m["type"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize: missing or non-string 'type' field")
	}

	switch typeStr {
	case "integer":
		v, err := toInt64(m["value"])
		if err != nil {
			return nil, fmt.Errorf("deserialize integer: %w", err)
		}
		return d.builtins.NewInteger(v), nil

	case "float":
		v, ok := m["value"].(float64)
		if !ok {
			return nil, fmt.Errorf("deserialize float: value is %T, want float64", m["value"])
		}
		return d.builtins.NewFloat(v), nil

	case "string":
		v, ok := m["value"].(string)
		if !ok {
			return nil, fmt.Errorf("deserialize string: value is %T, want string", m["value"])
		}
		return d.builtins.NewString(v), nil

	case "bool":
		v, ok := m["value"].(bool)
		if !ok {
			return nil, fmt.Errorf("deserialize bool: value is %T, want bool", m["value"])
		}
		return NewBool(v), nil

	case "nil":
		return NtNilValue, nil

	case "symbol":
		name, ok := m["name"].(string)
		if !ok {
			return nil, fmt.Errorf("deserialize symbol: name is %T, want string", m["name"])
		}
		return NewSymbol(name), nil

	case "array":
		return d.deserializeArray(m)

	case "dict":
		return d.deserializeDict(m)

	case "range":
		start, err := toInt64(m["start"])
		if err != nil {
			return nil, fmt.Errorf("deserialize range start: %w", err)
		}
		end, err := toInt64(m["end"])
		if err != nil {
			return nil, fmt.Errorf("deserialize range end: %w", err)
		}
		return d.builtins.NewRange(start, end), nil

	case "class":
		return d.deserializeClass(m)

	case "trait":
		return d.deserializeTrait(m)

	case "module":
		return d.deserializeModule(m)

	case "instance":
		return d.deserializeInstance(m)

	case "block":
		return d.deserializeBlock(m)

	case "builtin":
		return d.deserializeBuiltin(m)

	case "future":
		return d.deserializeFuture(m)

	case "actorInstance":
		return d.deserializeActorInstance(m)

	case "filestream":
		return d.deserializeFileStream(m)

	default:
		return nil, fmt.Errorf("deserialize: unknown type %q", typeStr)
	}
}

func (d *Deserializer) deserializeArray(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize array id: %w", err)
	}

	elemRaw, ok := m["elements"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("deserialize array: elements is %T, want []interface{}", m["elements"])
	}

	// Register early with empty elements to handle circular references.
	arr := d.builtins.NewArray(make([]Object, len(elemRaw)))
	d.refs[id] = arr

	for i, raw := range elemRaw {
		obj, err := d.DeserializeObject(raw)
		if err != nil {
			return nil, fmt.Errorf("deserialize array element %d: %w", i, err)
		}
		arr.Elements[i] = obj
	}
	return arr, nil
}

func (d *Deserializer) deserializeDict(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize dict id: %w", err)
	}

	entriesRaw, ok := m["entries"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("deserialize dict: entries is %T, want []interface{}", m["entries"])
	}

	// Register early with empty entries to handle circular references.
	dict := d.builtins.NewDict(make([]NtDictEntry, len(entriesRaw)))
	d.refs[id] = dict

	for i, raw := range entriesRaw {
		entryMap, ok := raw.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("deserialize dict entry %d: expected map, got %T", i, raw)
		}
		key, err := d.DeserializeObject(entryMap["key"])
		if err != nil {
			return nil, fmt.Errorf("deserialize dict entry %d key: %w", i, err)
		}
		val, err := d.DeserializeObject(entryMap["value"])
		if err != nil {
			return nil, fmt.Errorf("deserialize dict entry %d value: %w", i, err)
		}
		dict.Entries[i] = NtDictEntry{Key: key, Value: val}
	}
	return dict, nil
}

func (d *Deserializer) deserializeClass(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize class id: %w", err)
	}

	name, ok := m["name"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize class: name is %T, want string", m["name"])
	}

	// Resolve superclass by name from globals if present.
	var super *NtClass
	if superName, ok := m["superclass"].(string); ok && superName != "" {
		if d.globals != nil {
			superObj, err := d.globals.Get(superName)
			if err == nil {
				if sc, ok := superObj.(*NtClass); ok {
					super = sc
				}
			}
		}
	}

	// Build metaclass for class methods. Always create a metaclass so we can
	// install a working alloc method.
	var superMeta *NtClass
	if super != nil {
		superMeta = super.MetaClass
	}
	meta := NewClass(name+" metaclass", superMeta, nil)
	if classMethodsRaw, ok := m["classMethods"].(map[string]interface{}); ok && len(classMethodsRaw) > 0 {
		if err := d.rebuildMethodTable(meta.Methods, classMethodsRaw); err != nil {
			return nil, fmt.Errorf("deserialize class %s classMethods: %w", name, err)
		}
	}

	cls := NewClass(name, super, meta)
	d.refs[id] = cls

	// Ensure the metaclass always has a working alloc method. The original
	// alloc is a pure Go closure with no Source, so it deserializes as a
	// stub with Fn == nil. Provide a real implementation.
	allocCls := cls // capture for closure
	cls.MetaClass.Define("alloc", &NtMethod{
		Name: "alloc",
		Fn: func(self Object, args []Object) (Object, error) {
			return NewInstance(allocCls), nil
		},
	})

	// Traits.
	if traitsRaw, ok := m["traits"].([]interface{}); ok {
		traits := make([]string, len(traitsRaw))
		for i, t := range traitsRaw {
			s, ok := t.(string)
			if !ok {
				return nil, fmt.Errorf("deserialize class %s trait %d: expected string, got %T", name, i, t)
			}
			traits[i] = s
		}
		cls.Traits = traits
	}

	// Instance methods.
	if methodsRaw, ok := m["methods"].(map[string]interface{}); ok {
		if err := d.rebuildMethodTable(cls.Methods, methodsRaw); err != nil {
			return nil, fmt.Errorf("deserialize class %s methods: %w", name, err)
		}
	}

	return cls, nil
}

func (d *Deserializer) rebuildMethodTable(target map[string]*NtMethod, raw map[string]interface{}) error {
	for selector, mRaw := range raw {
		mMap, ok := mRaw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("method %q: expected map, got %T", selector, mRaw)
		}
		source, _ := mMap["source"].(string)
		if d.methodRebuilder != nil && source != "" {
			method, err := d.methodRebuilder(source, d.globals)
			if err != nil {
				return fmt.Errorf("method %q rebuild: %w", selector, err)
			}
			target[selector] = method
		} else {
			// Store a stub method that preserves the source text.
			target[selector] = &NtMethod{Name: selector, Source: source}
		}
	}
	return nil
}

func (d *Deserializer) deserializeTrait(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize trait id: %w", err)
	}

	name, ok := m["name"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize trait: name is %T, want string", m["name"])
	}

	trait := &NtTrait{
		Name:            name,
		ProvidedMethods: make(map[string]*NtMethod),
	}
	d.refs[id] = trait

	// Required methods.
	if reqRaw, ok := m["requiredMethods"].([]interface{}); ok {
		required := make([]string, len(reqRaw))
		for i, r := range reqRaw {
			s, ok := r.(string)
			if !ok {
				return nil, fmt.Errorf("deserialize trait %s requiredMethod %d: expected string, got %T", name, i, r)
			}
			required[i] = s
		}
		trait.RequiredMethods = required
	}

	// Provided methods.
	if providedRaw, ok := m["providedMethods"].(map[string]interface{}); ok {
		if err := d.rebuildMethodTable(trait.ProvidedMethods, providedRaw); err != nil {
			return nil, fmt.Errorf("deserialize trait %s providedMethods: %w", name, err)
		}
	}

	return trait, nil
}

func (d *Deserializer) deserializeModule(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize module id: %w", err)
	}

	name, ok := m["name"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize module: name is %T, want string", m["name"])
	}

	mod := NewModule(name)
	d.refs[id] = mod

	if membersRaw, ok := m["members"].(map[string]interface{}); ok {
		for k, v := range membersRaw {
			obj, err := d.DeserializeObject(v)
			if err != nil {
				return nil, fmt.Errorf("deserialize module %s member %q: %w", name, k, err)
			}
			mod.Define(k, obj)
		}
	}

	return mod, nil
}

func (d *Deserializer) deserializeInstance(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize instance id: %w", err)
	}

	className, ok := m["class"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize instance: class is %T, want string", m["class"])
	}

	// Look up the class from globals.
	var cls *NtClass
	if d.globals != nil {
		clsObj, err := d.globals.Get(className)
		if err == nil {
			if c, ok := clsObj.(*NtClass); ok {
				cls = c
			}
		}
	}
	if cls == nil {
		// Fall back to a minimal stub class so the instance is still usable.
		cls = NewClass(className, nil, nil)
	}

	inst := NewInstance(cls)
	d.refs[id] = inst

	if fieldsRaw, ok := m["fields"].(map[string]interface{}); ok {
		for k, v := range fieldsRaw {
			obj, err := d.DeserializeObject(v)
			if err != nil {
				return nil, fmt.Errorf("deserialize instance %s field %q: %w", className, k, err)
			}
			inst.Fields[k] = obj
		}
	}

	return inst, nil
}

func (d *Deserializer) deserializeBlock(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize block id: %w", err)
	}

	source, _ := m["source"].(string)

	captures := make(map[string]Object)
	if capturesRaw, ok := m["captures"].(map[string]interface{}); ok {
		for k, v := range capturesRaw {
			obj, err := d.DeserializeObject(v)
			if err != nil {
				return nil, fmt.Errorf("deserialize block capture %q: %w", k, err)
			}
			captures[k] = obj
		}
	}

	if d.blockRebuilder != nil && source != "" {
		blk, err := d.blockRebuilder(source, captures)
		if err != nil {
			return nil, fmt.Errorf("deserialize block rebuild: %w", err)
		}
		d.refs[id] = blk
		return blk, nil
	}

	// No rebuilder available: create a block that preserves the source text
	// but has no runnable function.
	closureEnv := NewEnv(nil)
	for k, v := range captures {
		closureEnv.Define(k, v, true)
	}
	blk := &NtBlock{
		Source:  source,
		Closure: closureEnv,
	}
	d.refs[id] = blk
	return blk, nil
}

func (d *Deserializer) deserializeBuiltin(m map[string]interface{}) (Object, error) {
	name, ok := m["name"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize builtin: name is %T, want string", m["name"])
	}

	// Try to find the builtin by name in globals.
	if d.globals != nil {
		obj, err := d.globals.Get(name)
		if err == nil {
			return obj, nil
		}
	}

	// Return a stub that records the name but has no implementation.
	return NewBuiltinFunc(name, func(args []Object) (Object, error) {
		return nil, fmt.Errorf("builtin %q was not restored (missing from globals)", name)
	}), nil
}

func (d *Deserializer) deserializeFuture(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize future id: %w", err)
	}

	f := NewFuture()
	d.refs[id] = f

	resolved, _ := m["resolved"].(bool)
	if resolved {
		var val Object
		if m["value"] != nil {
			val, err = d.DeserializeObject(m["value"])
			if err != nil {
				return nil, fmt.Errorf("deserialize future value: %w", err)
			}
		}
		var futureErr error
		if errStr, ok := m["error"].(string); ok && errStr != "" {
			futureErr = fmt.Errorf("%s", errStr)
		}
		f.Resolve(val, futureErr)
		// Force the future to read the result so IsResolved returns true.
		f.Await()
	}

	return f, nil
}

func (d *Deserializer) deserializeActorInstance(m map[string]interface{}) (Object, error) {
	id, err := toInt(m["id"])
	if err != nil {
		return nil, fmt.Errorf("deserialize actorInstance id: %w", err)
	}

	name, ok := m["name"].(string)
	if !ok {
		return nil, fmt.Errorf("deserialize actorInstance: name is %T, want string", m["name"])
	}

	// Create a dead actor ref (no methods, no loop). The interpreter must
	// re-wire it if actual dispatch is needed.
	ref := &NtActorRef{
		name:    name,
		mailbox: make(chan ActorMessage, 256),
		methods: make(map[string]func(self Object, args []Object) (Object, error)),
		deadCh:  make(chan struct{}),
	}
	atomic.StoreInt32(&ref.dead, 1)
	close(ref.deadCh)
	d.refs[id] = ref

	actorEnv := NewEnv(nil)
	if stateRaw, ok := m["state"].(map[string]interface{}); ok {
		for k, v := range stateRaw {
			obj, err := d.DeserializeObject(v)
			if err != nil {
				return nil, fmt.Errorf("deserialize actorInstance %s state %q: %w", name, k, err)
			}
			actorEnv.Define(k, obj, true)
		}
	}
	ref.Env = actorEnv

	return ref, nil
}

func (d *Deserializer) deserializeFileStream(m map[string]interface{}) (Object, error) {
	path, _ := m["path"].(string)
	mode, _ := m["mode"].(string)
	offset, _ := toInt64OrZero(m["offset"])

	if path == "" {
		fmt.Fprintf(os.Stderr, "warning: cannot restore filestream with empty path\n")
		return NtNilValue, nil
	}

	switch mode {
	case "read":
		f, err := os.Open(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot reopen filestream %q for reading: %v\n", path, err)
			return NtNilValue, nil
		}
		if offset > 0 {
			if _, err := f.Seek(offset, io.SeekStart); err != nil {
				fmt.Fprintf(os.Stderr, "warning: cannot seek filestream %q to offset %d: %v\n", path, offset, err)
			}
		}
		return &NtFileStream{
			file:    f,
			scanner: bufio.NewScanner(f),
		}, nil

	case "write":
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot reopen filestream %q for writing: %v\n", path, err)
			return NtNilValue, nil
		}
		return &NtFileStream{
			file:    f,
			scanner: nil,
		}, nil

	default:
		fmt.Fprintf(os.Stderr, "warning: unknown filestream mode %q for %q\n", mode, path)
		return NtNilValue, nil
	}
}

// DeserializeGlobals reads JSON produced by SerializeGlobals and populates
// env with the restored bindings. It processes classes and traits first
// (pass 1) so they are available when instances reference them (pass 2).
func DeserializeGlobals(jsonData []byte, env *Env, mr MethodRebuilder, br BlockRebuilder) error {
	var doc map[string]interface{}
	if err := json.Unmarshal(jsonData, &doc); err != nil {
		return fmt.Errorf("deserialize globals: JSON parse error: %w", err)
	}

	version, ok := doc["version"].(float64)
	if !ok {
		return fmt.Errorf("deserialize globals: missing or non-numeric 'version'")
	}
	if int(version) != 1 {
		return fmt.Errorf("deserialize globals: unsupported version %v", version)
	}

	globalsRaw, ok := doc["globals"].([]interface{})
	if !ok {
		return fmt.Errorf("deserialize globals: 'globals' is %T, want []interface{}", doc["globals"])
	}

	d := NewDeserializer(mr, br, env)

	// Pass 1: classes and traits.
	classTraitTypes := map[string]bool{"class": true, "trait": true}
	for _, g := range globalsRaw {
		entry, ok := g.(map[string]interface{})
		if !ok {
			return fmt.Errorf("deserialize globals: entry is %T, want map", g)
		}
		valRaw := entry["value"]
		valMap, ok := valRaw.(map[string]interface{})
		if !ok {
			continue
		}
		typeStr, _ := valMap["type"].(string)
		if !classTraitTypes[typeStr] {
			continue
		}

		name, _ := entry["name"].(string)
		mutable, _ := entry["mutable"].(bool)

		obj, err := d.DeserializeObject(valRaw)
		if err != nil {
			return fmt.Errorf("deserialize globals pass 1 %q: %w", name, err)
		}
		env.Define(name, obj, mutable)
	}

	// Pass 2: everything else.
	for _, g := range globalsRaw {
		entry, ok := g.(map[string]interface{})
		if !ok {
			return fmt.Errorf("deserialize globals: entry is %T, want map", g)
		}
		valRaw := entry["value"]
		valMap, ok := valRaw.(map[string]interface{})
		if !ok {
			continue
		}
		typeStr, _ := valMap["type"].(string)
		if classTraitTypes[typeStr] {
			continue
		}

		name, _ := entry["name"].(string)
		mutable, _ := entry["mutable"].(bool)

		obj, err := d.DeserializeObject(valRaw)
		if err != nil {
			return fmt.Errorf("deserialize globals pass 2 %q: %w", name, err)
		}
		env.Define(name, obj, mutable)
	}

	return nil
}

// toInt converts a JSON number (float64) or int to a plain int.
func toInt(v interface{}) (int, error) {
	switch n := v.(type) {
	case float64:
		return int(n), nil
	case int:
		return n, nil
	case int64:
		return int(n), nil
	default:
		return 0, fmt.Errorf("expected number, got %T", v)
	}
}

// toInt64 converts a JSON number (float64) or int to int64.
func toInt64(v interface{}) (int64, error) {
	switch n := v.(type) {
	case float64:
		return int64(n), nil
	case int:
		return int64(n), nil
	case int64:
		return n, nil
	default:
		return 0, fmt.Errorf("expected number, got %T", v)
	}
}

// toInt64OrZero converts a number to int64, returning 0 on failure.
func toInt64OrZero(v interface{}) (int64, bool) {
	n, err := toInt64(v)
	if err != nil {
		return 0, false
	}
	return n, true
}
