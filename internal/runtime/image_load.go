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

// DeserializeObject converts a typed image value back into a runtime Object.
func (d *Deserializer) DeserializeObject(data imageValue) (Object, error) {
	if data == nil {
		return NtNilValue, nil
	}

	switch value := data.(type) {
	case imageRef:
		obj, ok := d.refs[value.Ref]
		if !ok {
			return nil, fmt.Errorf("deserialize: unknown ref id %d", value.Ref)
		}
		return obj, nil
	case imageInteger:
		return d.builtins.NewInteger(value.Value), nil
	case imageFloat:
		return d.builtins.NewFloat(value.Value), nil
	case imageString:
		return d.builtins.NewString(value.Value), nil
	case imageBool:
		return NewBool(value.Value), nil
	case imageNil:
		return NtNilValue, nil
	case imageSymbol:
		return NewSymbol(value.Name), nil
	case imageArray:
		return d.deserializeArray(value)
	case imageDict:
		return d.deserializeDict(value)
	case imageRange:
		return d.builtins.NewRange(value.Start, value.End), nil
	case imageClass:
		return d.deserializeClass(value)
	case imageTrait:
		return d.deserializeTrait(value)
	case imageModule:
		return d.deserializeModule(value)
	case imageInstance:
		return d.deserializeInstance(value)
	case imageBlock:
		return d.deserializeBlock(value)
	case imageBuiltin:
		return d.deserializeBuiltin(value)
	case imageFuture:
		return d.deserializeFuture(value)
	case imageActor:
		return d.deserializeActorInstance(value)
	case imageFileStream:
		return d.deserializeFileStream(value)
	default:
		return nil, fmt.Errorf("deserialize: unknown value %T", data)
	}
}

func (d *Deserializer) deserializeArray(value imageArray) (Object, error) {
	// Register early with empty elements to handle circular references.
	arr := d.builtins.NewArray(make([]Object, len(value.Elements)))
	d.refs[value.ID] = arr

	for i, raw := range value.Elements {
		obj, err := d.DeserializeObject(raw)
		if err != nil {
			return nil, fmt.Errorf("deserialize array element %d: %w", i, err)
		}
		arr.Elements[i] = obj
	}
	return arr, nil
}

func (d *Deserializer) deserializeDict(value imageDict) (Object, error) {
	// Register early with empty entries to handle circular references.
	dict := d.builtins.NewDict(make([]NtDictEntry, len(value.Entries)))
	d.refs[value.ID] = dict

	for i, raw := range value.Entries {
		key, err := d.DeserializeObject(raw.Key)
		if err != nil {
			return nil, fmt.Errorf("deserialize dict entry %d key: %w", i, err)
		}
		val, err := d.DeserializeObject(raw.Value)
		if err != nil {
			return nil, fmt.Errorf("deserialize dict entry %d value: %w", i, err)
		}
		dict.Entries[i] = NtDictEntry{Key: key, Value: val}
	}
	return dict, nil
}

func (d *Deserializer) deserializeClass(value imageClass) (Object, error) {
	// Resolve superclass by name from globals if present.
	var super *NtClass
	if value.Superclass != nil && *value.Superclass != "" {
		if d.globals != nil {
			superObj, err := d.globals.Get(*value.Superclass)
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
	meta := NewClass(value.Name+" metaclass", superMeta, nil)
	if len(value.ClassMethods) > 0 {
		if err := d.rebuildMethodTable(meta.Methods, value.ClassMethods); err != nil {
			return nil, fmt.Errorf("deserialize class %s classMethods: %w", value.Name, err)
		}
	}

	cls := NewClass(value.Name, super, meta)
	d.refs[value.ID] = cls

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
	cls.Traits = append([]string(nil), value.Traits...)

	// Instance methods.
	if len(value.Methods) > 0 {
		if err := d.rebuildMethodTable(cls.Methods, value.Methods); err != nil {
			return nil, fmt.Errorf("deserialize class %s methods: %w", value.Name, err)
		}
	}

	return cls, nil
}

func (d *Deserializer) rebuildMethodTable(target map[string]*NtMethod, raw map[string]imageMethod) error {
	for selector, methodValue := range raw {
		source := methodValue.Source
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

func (d *Deserializer) deserializeTrait(value imageTrait) (Object, error) {
	trait := &NtTrait{
		Name:            value.Name,
		ProvidedMethods: make(map[string]*NtMethod),
	}
	d.refs[value.ID] = trait

	// Required methods.
	trait.RequiredMethods = append([]string(nil), value.RequiredMethods...)

	// Provided methods.
	if len(value.ProvidedMethods) > 0 {
		if err := d.rebuildMethodTable(trait.ProvidedMethods, value.ProvidedMethods); err != nil {
			return nil, fmt.Errorf("deserialize trait %s providedMethods: %w", value.Name, err)
		}
	}

	return trait, nil
}

func (d *Deserializer) deserializeModule(value imageModule) (Object, error) {
	mod := NewModule(value.Name)
	d.refs[value.ID] = mod

	for k, member := range value.Members {
		obj, err := d.DeserializeObject(member)
		if err != nil {
			return nil, fmt.Errorf("deserialize module %s member %q: %w", value.Name, k, err)
		}
		mod.Define(k, obj)
	}

	return mod, nil
}

func (d *Deserializer) deserializeInstance(value imageInstance) (Object, error) {
	// Look up the class from globals.
	var cls *NtClass
	if d.globals != nil {
		clsObj, err := d.globals.Get(value.Class)
		if err == nil {
			if c, ok := clsObj.(*NtClass); ok {
				cls = c
			}
		}
	}
	if cls == nil {
		// Fall back to a minimal stub class so the instance is still usable.
		cls = NewClass(value.Class, nil, nil)
	}

	inst := NewInstance(cls)
	d.refs[value.ID] = inst

	for k, field := range value.Fields {
		obj, err := d.DeserializeObject(field)
		if err != nil {
			return nil, fmt.Errorf("deserialize instance %s field %q: %w", value.Class, k, err)
		}
		inst.Fields[k] = obj
	}

	return inst, nil
}

func (d *Deserializer) deserializeBlock(value imageBlock) (Object, error) {
	captures := make(map[string]Object)
	for k, capture := range value.Captures {
		obj, err := d.DeserializeObject(capture)
		if err != nil {
			return nil, fmt.Errorf("deserialize block capture %q: %w", k, err)
		}
		captures[k] = obj
	}

	if d.blockRebuilder != nil && value.Source != "" {
		blk, err := d.blockRebuilder(value.Source, captures)
		if err != nil {
			return nil, fmt.Errorf("deserialize block rebuild: %w", err)
		}
		d.refs[value.ID] = blk
		return blk, nil
	}

	// No rebuilder available: create a block that preserves the source text
	// but has no runnable function.
	closureEnv := NewEnv(nil)
	for k, v := range captures {
		closureEnv.Define(k, v, true)
	}
	blk := &NtBlock{
		Source:  value.Source,
		Closure: closureEnv,
	}
	d.refs[value.ID] = blk
	return blk, nil
}

func (d *Deserializer) deserializeBuiltin(value imageBuiltin) (Object, error) {
	// Try to find the builtin by name in globals.
	if d.globals != nil {
		obj, err := d.globals.Get(value.Name)
		if err == nil {
			return obj, nil
		}
	}

	// Return a stub that records the name but has no implementation.
	return NewBuiltinFunc(value.Name, func(args []Object) (Object, error) {
		return nil, fmt.Errorf("builtin %q was not restored (missing from globals)", value.Name)
	}), nil
}

func (d *Deserializer) deserializeFuture(value imageFuture) (Object, error) {
	f := NewFuture()
	d.refs[value.ID] = f

	if value.Resolved {
		var val Object
		var err error
		if value.Value != nil {
			val, err = d.DeserializeObject(value.Value)
			if err != nil {
				return nil, fmt.Errorf("deserialize future value: %w", err)
			}
		}
		var futureErr error
		if value.Error != nil && *value.Error != "" {
			futureErr = fmt.Errorf("%s", *value.Error)
		}
		f.Resolve(val, futureErr)
		// Force the future to read the result so IsResolved returns true.
		f.Await()
	}

	return f, nil
}

func (d *Deserializer) deserializeActorInstance(value imageActor) (Object, error) {
	// Create a dead actor ref (no methods, no loop). The interpreter must
	// re-wire it if actual dispatch is needed.
	ref := &NtActorRef{
		name:    value.Name,
		mailbox: make(chan ActorMessage, 256),
		methods: make(map[string]func(self Object, args []Object) (Object, error)),
		deadCh:  make(chan struct{}),
	}
	atomic.StoreInt32(&ref.dead, 1)
	close(ref.deadCh)
	d.refs[value.ID] = ref

	actorEnv := NewEnv(nil)
	for k, state := range value.State {
		obj, err := d.DeserializeObject(state)
		if err != nil {
			return nil, fmt.Errorf("deserialize actorInstance %s state %q: %w", value.Name, k, err)
		}
		actorEnv.Define(k, obj, true)
	}
	ref.Env = actorEnv

	return ref, nil
}

func (d *Deserializer) deserializeFileStream(value imageFileStream) (Object, error) {
	if value.Path == "" {
		fmt.Fprintf(os.Stderr, "warning: cannot restore filestream with empty path\n")
		return NtNilValue, nil
	}

	switch value.Mode {
	case "read":
		f, err := os.Open(value.Path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot reopen filestream %q for reading: %v\n", value.Path, err)
			return NtNilValue, nil
		}
		if value.Offset > 0 {
			if _, err := f.Seek(value.Offset, io.SeekStart); err != nil {
				fmt.Fprintf(os.Stderr, "warning: cannot seek filestream %q to offset %d: %v\n", value.Path, value.Offset, err)
			}
		}
		return &NtFileStream{
			file:    f,
			scanner: bufio.NewScanner(f),
		}, nil

	case "write":
		f, err := os.OpenFile(value.Path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: cannot reopen filestream %q for writing: %v\n", value.Path, err)
			return NtNilValue, nil
		}
		return &NtFileStream{
			file:    f,
			scanner: nil,
		}, nil

	default:
		fmt.Fprintf(os.Stderr, "warning: unknown filestream mode %q for %q\n", value.Mode, value.Path)
		return NtNilValue, nil
	}
}

// DeserializeGlobals reads JSON produced by SerializeGlobals and populates
// env with the restored bindings. It processes classes and traits first
// (pass 1) so they are available when instances reference them (pass 2).
func DeserializeGlobals(jsonData []byte, env *Env, mr MethodRebuilder, br BlockRebuilder) error {
	var doc rawImageDocument
	if err := json.Unmarshal(jsonData, &doc); err != nil {
		return fmt.Errorf("deserialize globals: JSON parse error: %w", err)
	}
	if doc.Version != 1 {
		return fmt.Errorf("deserialize globals: unsupported version %v", doc.Version)
	}

	d := NewDeserializer(mr, br, env)

	type decodedBinding struct {
		name    string
		mutable bool
		value   imageValue
	}

	bindings := make([]decodedBinding, 0, len(doc.Globals))
	for _, entry := range doc.Globals {
		value, err := decodeImageValueJSON(entry.Value)
		if err != nil {
			return fmt.Errorf("deserialize globals %q: %w", entry.Name, err)
		}
		bindings = append(bindings, decodedBinding{name: entry.Name, mutable: entry.Mutable, value: value})
	}

	// Pass 1: classes and traits.
	for _, binding := range bindings {
		switch binding.value.(type) {
		case imageClass, imageTrait:
		default:
			continue
		}

		obj, err := d.DeserializeObject(binding.value)
		if err != nil {
			return fmt.Errorf("deserialize globals pass 1 %q: %w", binding.name, err)
		}
		env.Define(binding.name, obj, binding.mutable)
	}

	// Pass 2: everything else.
	for _, binding := range bindings {
		switch binding.value.(type) {
		case imageClass, imageTrait:
			continue
		}
		obj, err := d.DeserializeObject(binding.value)
		if err != nil {
			return fmt.Errorf("deserialize globals pass 2 %q: %w", binding.name, err)
		}
		env.Define(binding.name, obj, binding.mutable)
	}

	return nil
}
