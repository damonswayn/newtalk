package runtime

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type imageValue interface {
	isImageValue()
}

type imageRef struct {
	Ref int `json:"ref"`
}

func (imageRef) isImageValue() {}

type imageInteger struct {
	Type  string `json:"type"`
	Value int64  `json:"value"`
}

func (imageInteger) isImageValue() {}

type imageFloat struct {
	Type  string  `json:"type"`
	Value float64 `json:"value"`
}

func (imageFloat) isImageValue() {}

type imageString struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

func (imageString) isImageValue() {}

type imageBool struct {
	Type  string `json:"type"`
	Value bool   `json:"value"`
}

func (imageBool) isImageValue() {}

type imageNil struct {
	Type string `json:"type"`
}

func (imageNil) isImageValue() {}

type imageSymbol struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (imageSymbol) isImageValue() {}

type imageRange struct {
	Type  string `json:"type"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`
}

func (imageRange) isImageValue() {}

type imageBuiltin struct {
	Type string `json:"type"`
	Name string `json:"name"`
}

func (imageBuiltin) isImageValue() {}

type imageUnknown struct {
	Type   string `json:"type"`
	String string `json:"string"`
}

func (imageUnknown) isImageValue() {}

type imageArray struct {
	Type     string       `json:"type"`
	ID       int          `json:"id"`
	Elements []imageValue `json:"elements"`
}

func (imageArray) isImageValue() {}

type imageDictEntry struct {
	Key   imageValue `json:"key"`
	Value imageValue `json:"value"`
}

type imageDict struct {
	Type    string           `json:"type"`
	ID      int              `json:"id"`
	Entries []imageDictEntry `json:"entries"`
}

func (imageDict) isImageValue() {}

type imageMethod struct {
	Source string `json:"source"`
}

type imageClass struct {
	Type         string                 `json:"type"`
	ID           int                    `json:"id"`
	Name         string                 `json:"name"`
	Superclass   *string                `json:"superclass"`
	Traits       []string               `json:"traits"`
	Methods      map[string]imageMethod `json:"methods"`
	ClassMethods map[string]imageMethod `json:"classMethods"`
}

func (imageClass) isImageValue() {}

type imageTrait struct {
	Type            string                 `json:"type"`
	ID              int                    `json:"id"`
	Name            string                 `json:"name"`
	RequiredMethods []string               `json:"requiredMethods"`
	ProvidedMethods map[string]imageMethod `json:"providedMethods"`
}

func (imageTrait) isImageValue() {}

type imageModule struct {
	Type    string                `json:"type"`
	ID      int                   `json:"id"`
	Name    string                `json:"name"`
	Members map[string]imageValue `json:"members"`
}

func (imageModule) isImageValue() {}

type imageInstance struct {
	Type   string                `json:"type"`
	ID     int                   `json:"id"`
	Class  string                `json:"class"`
	Fields map[string]imageValue `json:"fields"`
}

func (imageInstance) isImageValue() {}

type imageBlock struct {
	Type     string                `json:"type"`
	ID       int                   `json:"id"`
	Source   string                `json:"source"`
	Captures map[string]imageValue `json:"captures"`
}

func (imageBlock) isImageValue() {}

type imageFuture struct {
	Type     string     `json:"type"`
	ID       int        `json:"id"`
	Resolved bool       `json:"resolved"`
	Value    imageValue `json:"value"`
	Error    *string    `json:"error"`
}

func (imageFuture) isImageValue() {}

type imageActor struct {
	Type  string                `json:"type"`
	ID    int                   `json:"id"`
	Name  string                `json:"name"`
	State map[string]imageValue `json:"state"`
}

func (imageActor) isImageValue() {}

type imageFileStream struct {
	Type   string `json:"type"`
	Path   string `json:"path"`
	Mode   string `json:"mode"`
	Offset int64  `json:"offset"`
}

func (imageFileStream) isImageValue() {}

type imageBinding struct {
	Name    string     `json:"name"`
	Mutable bool       `json:"mutable"`
	Value   imageValue `json:"value"`
}

type imageDocument struct {
	Version int            `json:"version"`
	Globals []imageBinding `json:"globals"`
}

type rawImageHeader struct {
	Ref  *int   `json:"ref"`
	Type string `json:"type"`
}

type rawImageArray struct {
	Type     string            `json:"type"`
	ID       int               `json:"id"`
	Elements []json.RawMessage `json:"elements"`
}

type rawImageDictEntry struct {
	Key   json.RawMessage `json:"key"`
	Value json.RawMessage `json:"value"`
}

type rawImageDict struct {
	Type    string              `json:"type"`
	ID      int                 `json:"id"`
	Entries []rawImageDictEntry `json:"entries"`
}

type rawImageModule struct {
	Type    string                     `json:"type"`
	ID      int                        `json:"id"`
	Name    string                     `json:"name"`
	Members map[string]json.RawMessage `json:"members"`
}

type rawImageInstance struct {
	Type   string                     `json:"type"`
	ID     int                        `json:"id"`
	Class  string                     `json:"class"`
	Fields map[string]json.RawMessage `json:"fields"`
}

type rawImageBlock struct {
	Type     string                     `json:"type"`
	ID       int                        `json:"id"`
	Source   string                     `json:"source"`
	Captures map[string]json.RawMessage `json:"captures"`
}

type rawImageFuture struct {
	Type     string          `json:"type"`
	ID       int             `json:"id"`
	Resolved bool            `json:"resolved"`
	Value    json.RawMessage `json:"value"`
	Error    *string         `json:"error"`
}

type rawImageActor struct {
	Type  string                     `json:"type"`
	ID    int                        `json:"id"`
	Name  string                     `json:"name"`
	State map[string]json.RawMessage `json:"state"`
}

type rawImageBinding struct {
	Name    string          `json:"name"`
	Mutable bool            `json:"mutable"`
	Value   json.RawMessage `json:"value"`
}

type rawImageDocument struct {
	Version int               `json:"version"`
	Globals []rawImageBinding `json:"globals"`
}

func decodeImageValueJSON(data []byte) (imageValue, error) {
	if len(bytes.TrimSpace(data)) == 0 || bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil, nil
	}

	var header rawImageHeader
	if err := json.Unmarshal(data, &header); err != nil {
		return nil, fmt.Errorf("decode image value header: %w", err)
	}
	if header.Ref != nil {
		return imageRef{Ref: *header.Ref}, nil
	}
	if header.Type == "" {
		return nil, fmt.Errorf("missing or non-string 'type' field")
	}

	switch header.Type {
	case "integer":
		var value imageInteger
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "float":
		var value imageFloat
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "string":
		var value imageString
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "bool":
		var value imageBool
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "nil":
		return imageNil{Type: "nil"}, nil
	case "symbol":
		var value imageSymbol
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "range":
		var value imageRange
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "builtin":
		var value imageBuiltin
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "unknown":
		var value imageUnknown
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "array":
		var raw rawImageArray
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		elements := make([]imageValue, len(raw.Elements))
		for i, element := range raw.Elements {
			value, err := decodeImageValueJSON(element)
			if err != nil {
				return nil, fmt.Errorf("decode array element %d: %w", i, err)
			}
			elements[i] = value
		}
		return imageArray{Type: raw.Type, ID: raw.ID, Elements: elements}, nil
	case "dict":
		var raw rawImageDict
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		entries := make([]imageDictEntry, len(raw.Entries))
		for i, entry := range raw.Entries {
			key, err := decodeImageValueJSON(entry.Key)
			if err != nil {
				return nil, fmt.Errorf("decode dict entry %d key: %w", i, err)
			}
			value, err := decodeImageValueJSON(entry.Value)
			if err != nil {
				return nil, fmt.Errorf("decode dict entry %d value: %w", i, err)
			}
			entries[i] = imageDictEntry{Key: key, Value: value}
		}
		return imageDict{Type: raw.Type, ID: raw.ID, Entries: entries}, nil
	case "class":
		var value imageClass
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "trait":
		var value imageTrait
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	case "module":
		var raw rawImageModule
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		members := make(map[string]imageValue, len(raw.Members))
		for name, rawMember := range raw.Members {
			value, err := decodeImageValueJSON(rawMember)
			if err != nil {
				return nil, fmt.Errorf("decode module member %q: %w", name, err)
			}
			members[name] = value
		}
		return imageModule{Type: raw.Type, ID: raw.ID, Name: raw.Name, Members: members}, nil
	case "instance":
		var raw rawImageInstance
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		fields := make(map[string]imageValue, len(raw.Fields))
		for name, rawField := range raw.Fields {
			value, err := decodeImageValueJSON(rawField)
			if err != nil {
				return nil, fmt.Errorf("decode instance field %q: %w", name, err)
			}
			fields[name] = value
		}
		return imageInstance{Type: raw.Type, ID: raw.ID, Class: raw.Class, Fields: fields}, nil
	case "block":
		var raw rawImageBlock
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		captures := make(map[string]imageValue, len(raw.Captures))
		for name, rawCapture := range raw.Captures {
			value, err := decodeImageValueJSON(rawCapture)
			if err != nil {
				return nil, fmt.Errorf("decode block capture %q: %w", name, err)
			}
			captures[name] = value
		}
		return imageBlock{Type: raw.Type, ID: raw.ID, Source: raw.Source, Captures: captures}, nil
	case "future":
		var raw rawImageFuture
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		var value imageValue
		if len(bytes.TrimSpace(raw.Value)) > 0 && !bytes.Equal(bytes.TrimSpace(raw.Value), []byte("null")) {
			decoded, err := decodeImageValueJSON(raw.Value)
			if err != nil {
				return nil, fmt.Errorf("decode future value: %w", err)
			}
			value = decoded
		}
		return imageFuture{Type: raw.Type, ID: raw.ID, Resolved: raw.Resolved, Value: value, Error: raw.Error}, nil
	case "actorInstance":
		var raw rawImageActor
		if err := json.Unmarshal(data, &raw); err != nil {
			return nil, err
		}
		state := make(map[string]imageValue, len(raw.State))
		for name, rawState := range raw.State {
			value, err := decodeImageValueJSON(rawState)
			if err != nil {
				return nil, fmt.Errorf("decode actor state %q: %w", name, err)
			}
			state[name] = value
		}
		return imageActor{Type: raw.Type, ID: raw.ID, Name: raw.Name, State: state}, nil
	case "filestream":
		var value imageFileStream
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		return value, nil
	default:
		return nil, fmt.Errorf("unknown type %q", header.Type)
	}
}
