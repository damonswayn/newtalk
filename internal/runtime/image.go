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

// Serialize converts a single Object into a map[string]interface{} that can be
// marshalled to JSON. Circular references are represented as {"ref": N}.
func (s *Serializer) Serialize(obj Object) interface{} {
	if obj == nil {
		return map[string]interface{}{"type": "nil"}
	}

	switch v := obj.(type) {
	case *NtInteger:
		return map[string]interface{}{"type": "integer", "value": v.Value}

	case *NtFloat:
		return map[string]interface{}{"type": "float", "value": v.Value}

	case *NtString:
		return map[string]interface{}{"type": "string", "value": v.Value}

	case *NtBool:
		return map[string]interface{}{"type": "bool", "value": v.Value}

	case *NtNil:
		return map[string]interface{}{"type": "nil"}

	case *NtSymbol:
		return map[string]interface{}{"type": "symbol", "name": v.Name}

	case *NtArray:
		return s.serializeArray(v)

	case *NtDict:
		return s.serializeDict(v)

	case *NtRange:
		return map[string]interface{}{"type": "range", "start": v.Start, "end": v.End}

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
		return map[string]interface{}{"type": "builtin", "name": v.Name}

	case *NtFuture:
		return s.serializeFuture(v)

	case *NtActorRef:
		return s.serializeActorRef(v)

	case *NtFileStream:
		return s.serializeFileStream(v)

	default:
		return map[string]interface{}{"type": "unknown", "string": obj.String()}
	}
}

func (s *Serializer) serializeArray(a *NtArray) interface{} {
	id, seen := s.assignID(a)
	if seen {
		return map[string]interface{}{"ref": id}
	}
	elements := make([]interface{}, len(a.Elements))
	for i, el := range a.Elements {
		elements[i] = s.Serialize(el)
	}
	return map[string]interface{}{
		"type":     "array",
		"id":       id,
		"elements": elements,
	}
}

func (s *Serializer) serializeDict(d *NtDict) interface{} {
	id, seen := s.assignID(d)
	if seen {
		return map[string]interface{}{"ref": id}
	}
	entries := make([]interface{}, len(d.Entries))
	for i, entry := range d.Entries {
		entries[i] = map[string]interface{}{
			"key":   s.Serialize(entry.Key),
			"value": s.Serialize(entry.Value),
		}
	}
	return map[string]interface{}{
		"type":    "dict",
		"id":      id,
		"entries": entries,
	}
}

func (s *Serializer) serializeClass(c *NtClass) interface{} {
	id, seen := s.assignID(c)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	var superName interface{}
	if c.Superclass != nil {
		superName = c.Superclass.Name
	}

	methods := s.serializeMethodTable(c.Methods)

	var classMethods map[string]interface{}
	if c.MetaClass != nil {
		classMethods = s.serializeMethodTable(c.MetaClass.Methods)
	} else {
		classMethods = map[string]interface{}{}
	}

	traits := make([]interface{}, len(c.Traits))
	for i, t := range c.Traits {
		traits[i] = t
	}

	return map[string]interface{}{
		"type":         "class",
		"id":           id,
		"name":         c.Name,
		"superclass":   superName,
		"traits":       traits,
		"methods":      methods,
		"classMethods": classMethods,
	}
}

func (s *Serializer) serializeMethodTable(methods map[string]*NtMethod) map[string]interface{} {
	result := make(map[string]interface{}, len(methods))
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(methods))
	for k := range methods {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		m := methods[k]
		result[k] = map[string]interface{}{"source": m.Source}
	}
	return result
}

func (s *Serializer) serializeTrait(t *NtTrait) interface{} {
	id, seen := s.assignID(t)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	required := make([]interface{}, len(t.RequiredMethods))
	for i, r := range t.RequiredMethods {
		required[i] = r
	}

	provided := s.serializeMethodTable(t.ProvidedMethods)

	return map[string]interface{}{
		"type":            "trait",
		"id":              id,
		"name":            t.Name,
		"requiredMethods": required,
		"providedMethods": provided,
	}
}

func (s *Serializer) serializeModule(m *NtModule) interface{} {
	id, seen := s.assignID(m)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	members := make(map[string]interface{}, len(m.Members))
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(m.Members))
	for k := range m.Members {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		members[k] = s.Serialize(m.Members[k])
	}

	return map[string]interface{}{
		"type":    "module",
		"id":      id,
		"name":    m.Name,
		"members": members,
	}
}

func (s *Serializer) serializeInstance(inst *NtInstance) interface{} {
	id, seen := s.assignID(inst)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	fields := make(map[string]interface{}, len(inst.Fields))
	// Sort keys for deterministic output.
	keys := make([]string, 0, len(inst.Fields))
	for k := range inst.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fields[k] = s.Serialize(inst.Fields[k])
	}

	return map[string]interface{}{
		"type":   "instance",
		"id":     id,
		"class":  inst.Cls.Name,
		"fields": fields,
	}
}

func (s *Serializer) serializeBlock(b *NtBlock) interface{} {
	id, seen := s.assignID(b)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	captures := map[string]interface{}{}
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

	return map[string]interface{}{
		"type":     "block",
		"id":       id,
		"source":   b.Source,
		"captures": captures,
	}
}

func (s *Serializer) serializeFuture(f *NtFuture) interface{} {
	id, seen := s.assignID(f)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	resolved := f.IsResolved()
	result := map[string]interface{}{
		"type":     "future",
		"id":       id,
		"resolved": resolved,
		"value":    nil,
		"error":    nil,
	}

	if resolved {
		val := f.Value()
		if val != nil {
			result["value"] = s.Serialize(val)
		}
		if f.Err() != nil {
			result["error"] = f.Err().Error()
		}
	}

	return result
}

func (s *Serializer) serializeActorRef(ref *NtActorRef) interface{} {
	id, seen := s.assignID(ref)
	if seen {
		return map[string]interface{}{"ref": id}
	}

	state := map[string]interface{}{}
	if ref.Env != nil {
		bindings := ref.Env.ExportBindings()
		sort.Slice(bindings, func(i, j int) bool {
			return bindings[i].Name < bindings[j].Name
		})
		for _, eb := range bindings {
			state[eb.Name] = s.Serialize(eb.Value)
		}
	}

	return map[string]interface{}{
		"type":  "actorInstance",
		"id":    id,
		"name":  ref.Name(),
		"state": state,
	}
}

func (s *Serializer) serializeFileStream(fs *NtFileStream) interface{} {
	return map[string]interface{}{
		"type":   "filestream",
		"path":   fs.Path(),
		"mode":   fs.Mode(),
		"offset": fs.Offset(),
	}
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

	globals := make([]interface{}, 0, len(bindings))
	for _, eb := range bindings {
		if builtinNames[eb.Name] {
			continue
		}
		entry := map[string]interface{}{
			"name":    eb.Name,
			"mutable": eb.Mutable,
			"value":   ser.Serialize(eb.Value),
		}
		globals = append(globals, entry)
	}

	doc := map[string]interface{}{
		"version": 1,
		"globals": globals,
	}

	return json.MarshalIndent(doc, "", "  ")
}
