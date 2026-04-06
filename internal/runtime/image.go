package runtime

import (
	"encoding/json"
	"sort"
)

// Serializer converts runtime Objects into JSON-compatible Go maps.
// It tracks reference-type objects by pointer identity to detect and emit
// back-references for circular structures.
type Serializer struct {
	nextID int
	seen   map[interface{}]int
}

// NewSerializer creates a Serializer ready to use.
func NewSerializer() *Serializer {
	return &Serializer{
		nextID: 1,
		seen:   make(map[interface{}]int),
	}
}

// assignID checks whether a reference-type object has already been serialized.
// If so, it returns the existing ID and true (meaning "emit a back-ref").
// Otherwise it assigns a new ID, records it, and returns (id, false).
func (s *Serializer) assignID(ptr interface{}) (int, bool) {
	if id, ok := s.seen[ptr]; ok {
		return id, true
	}
	id := s.nextID
	s.nextID++
	s.seen[ptr] = id
	return id, false
}

// Serialize converts a single Object into a typed image value that can be
// marshalled to JSON. Circular references are represented as imageRef values.
func (s *Serializer) Serialize(obj Object) imageValue {
	if obj == nil {
		return imageNil{Type: "nil"}
	}

	switch v := obj.(type) {
	case *NtInteger:
		return imageInteger{Type: "integer", Value: v.Value}

	case *NtFloat:
		return imageFloat{Type: "float", Value: v.Value}

	case *NtString:
		return imageString{Type: "string", Value: v.Value}

	case *NtBool:
		return imageBool{Type: "bool", Value: v.Value}

	case *NtNil:
		return imageNil{Type: "nil"}

	case *NtSymbol:
		return imageSymbol{Type: "symbol", Name: v.Name}

	case *NtArray:
		return s.serializeArray(v)

	case *NtDict:
		return s.serializeDict(v)

	case *NtRange:
		return imageRange{Type: "range", Start: v.Start, End: v.End}

	case *NtClass:
		return s.serializeClass(v)

	case *NtTrait:
		return s.serializeTrait(v)

	case *NtModule:
		return s.serializeModule(v)

	case *NtInstance:
		return s.serializeInstance(v)

	case *NtBlock:
		return s.serializeBlock(v)

	case *NtBuiltinFunc:
		return imageBuiltin{Type: "builtin", Name: v.Name}

	case *NtFuture:
		return s.serializeFuture(v)

	case *NtActorRef:
		return s.serializeActorRef(v)

	case *NtFileStream:
		return s.serializeFileStream(v)

	default:
		return imageUnknown{Type: "unknown", String: obj.String()}
	}
}

func (s *Serializer) serializeArray(a *NtArray) imageValue {
	id, seen := s.assignID(a)
	if seen {
		return imageRef{Ref: id}
	}
	elements := make([]imageValue, len(a.Elements))
	for i, el := range a.Elements {
		elements[i] = s.Serialize(el)
	}
	return imageArray{Type: "array", ID: id, Elements: elements}
}

func (s *Serializer) serializeDict(d *NtDict) imageValue {
	id, seen := s.assignID(d)
	if seen {
		return imageRef{Ref: id}
	}
	entries := make([]imageDictEntry, len(d.Entries))
	for i, entry := range d.Entries {
		entries[i] = imageDictEntry{Key: s.Serialize(entry.Key), Value: s.Serialize(entry.Value)}
	}
	return imageDict{Type: "dict", ID: id, Entries: entries}
}

func (s *Serializer) serializeClass(c *NtClass) imageValue {
	id, seen := s.assignID(c)
	if seen {
		return imageRef{Ref: id}
	}

	var superName *string
	if c.Superclass != nil {
		superName = &c.Superclass.Name
	}

	methods := s.serializeMethodTable(c.Methods)

	var classMethods map[string]imageMethod
	if c.MetaClass != nil {
		classMethods = s.serializeMethodTable(c.MetaClass.Methods)
	} else {
		classMethods = map[string]imageMethod{}
	}

	traits := append([]string(nil), c.Traits...)

	return imageClass{
		Type:         "class",
		ID:           id,
		Name:         c.Name,
		Superclass:   superName,
		Traits:       traits,
		Methods:      methods,
		ClassMethods: classMethods,
	}
}

func (s *Serializer) serializeMethodTable(methods map[string]*NtMethod) map[string]imageMethod {
	result := make(map[string]imageMethod, len(methods))
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(methods))
	for k := range methods {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		m := methods[k]
		result[k] = imageMethod{Source: m.Source}
	}
	return result
}

func (s *Serializer) serializeTrait(t *NtTrait) imageValue {
	id, seen := s.assignID(t)
	if seen {
		return imageRef{Ref: id}
	}

	provided := s.serializeMethodTable(t.ProvidedMethods)

	return imageTrait{
		Type:            "trait",
		ID:              id,
		Name:            t.Name,
		RequiredMethods: append([]string(nil), t.RequiredMethods...),
		ProvidedMethods: provided,
	}
}

func (s *Serializer) serializeModule(m *NtModule) imageValue {
	id, seen := s.assignID(m)
	if seen {
		return imageRef{Ref: id}
	}

	members := make(map[string]imageValue, len(m.Members))
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(m.Members))
	for k := range m.Members {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		members[k] = s.Serialize(m.Members[k])
	}

	return imageModule{Type: "module", ID: id, Name: m.Name, Members: members}
}

func (s *Serializer) serializeInstance(inst *NtInstance) imageValue {
	id, seen := s.assignID(inst)
	if seen {
		return imageRef{Ref: id}
	}

	fields := make(map[string]imageValue, len(inst.Fields))
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(inst.Fields))
	for k := range inst.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fields[k] = s.Serialize(inst.Fields[k])
	}

	return imageInstance{Type: "instance", ID: id, Class: inst.Cls.Name, Fields: fields}
}

func (s *Serializer) serializeBlock(b *NtBlock) imageValue {
	id, seen := s.assignID(b)
	if seen {
		return imageRef{Ref: id}
	}

	captures := map[string]imageValue{}
	if b.Closure != nil {
		bindings := b.Closure.ExportBindings()
		// Sort by name for deterministic output.
		sort.Slice(bindings, func(i, j int) bool {
			return bindings[i].Name < bindings[j].Name
		})
		for _, eb := range bindings {
			captures[eb.Name] = s.Serialize(eb.Value)
		}
	}

	return imageBlock{Type: "block", ID: id, Source: b.Source, Captures: captures}
}

func (s *Serializer) serializeFuture(f *NtFuture) imageValue {
	id, seen := s.assignID(f)
	if seen {
		return imageRef{Ref: id}
	}

	resolved := f.IsResolved()
	result := imageFuture{Type: "future", ID: id, Resolved: resolved}

	if resolved {
		val := f.Value()
		if val != nil {
			result.Value = s.Serialize(val)
		}
		if f.Err() != nil {
			errStr := f.Err().Error()
			result.Error = &errStr
		}
	}

	return result
}

func (s *Serializer) serializeActorRef(ref *NtActorRef) imageValue {
	id, seen := s.assignID(ref)
	if seen {
		return imageRef{Ref: id}
	}

	state := map[string]imageValue{}
	if ref.Env != nil {
		bindings := ref.Env.ExportBindings()
		sort.Slice(bindings, func(i, j int) bool {
			return bindings[i].Name < bindings[j].Name
		})
		for _, eb := range bindings {
			state[eb.Name] = s.Serialize(eb.Value)
		}
	}

	return imageActor{Type: "actorInstance", ID: id, Name: ref.Name(), State: state}
}

func (s *Serializer) serializeFileStream(fs *NtFileStream) imageValue {
	return imageFileStream{Type: "filestream", Path: fs.Path(), Mode: fs.Mode(), Offset: fs.Offset()}
}

// SerializeGlobals walks the given environment, skips names in builtinNames,
// serializes each binding, and returns the result as JSON bytes.
// The output format is:
//
//	{"version": 1, "globals": [{"name": "x", "mutable": false, "value": {...}}, ...]}
func SerializeGlobals(env *Env, builtinNames map[string]bool) ([]byte, error) {
	ser := NewSerializer()
	bindings := env.ExportBindings()

	// Sort by name for deterministic output.
	sort.Slice(bindings, func(i, j int) bool {
		return bindings[i].Name < bindings[j].Name
	})

	globals := make([]imageBinding, 0, len(bindings))
	for _, eb := range bindings {
		if builtinNames[eb.Name] {
			continue
		}
		entry := imageBinding{Name: eb.Name, Mutable: eb.Mutable, Value: ser.Serialize(eb.Value)}
		globals = append(globals, entry)
	}

	doc := imageDocument{Version: 1, Globals: globals}

	return json.MarshalIndent(doc, "", "  ")
}
