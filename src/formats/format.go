package formats

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"o3o.ooo/file-transform/src/transform"
)

// Format identifies a supported data format.
type Format int

const (
	// FormatUnknown is the zero value, used when no format has been detected
	// or the extension is not recognized.
	FormatUnknown Format = iota
	// FormatJSON represents JSON.
	FormatJSON
	// FormatYAML represents YAML (covers both .yaml and .yml).
	FormatYAML
)

// String returns a human-readable name for the format.
func (f Format) String() string {
	switch f {
	case FormatJSON:
		return "json"
	case FormatYAML:
		return "yaml"
	default:
		return "unknown"
	}
}

// ContentType returns the HTTP Content-Type to use when serving this format.
func (f Format) ContentType() string {
	switch f {
	case FormatJSON:
		return "application/json"
	case FormatYAML:
		return "application/x-yaml"
	default:
		return "application/octet-stream"
	}
}

// DefaultExtension returns the canonical file extension for the format
// (including the leading dot).
func (f Format) DefaultExtension() string {
	switch f {
	case FormatJSON:
		return ".json"
	case FormatYAML:
		return ".yaml"
	default:
		return ""
	}
}

// ErrFormatUnsupported is returned by Detect when the input filename's
// extension does not match any supported format.
var ErrFormatUnsupported = fmt.Errorf("formats: unsupported file extension")

// Detect infers the format of a file from its extension. The lookup is
// case-insensitive. A name with no extension or an extension other than
// .json, .yaml, or .yml returns ErrFormatUnsupported.
func Detect(name string) (Format, error) {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".json":
		return FormatJSON, nil
	case ".yaml", ".yml":
		return FormatYAML, nil
	default:
		return FormatUnknown, fmt.Errorf("%w: %q", ErrFormatUnsupported, name)
	}
}

// Parse decodes data in the given format into a generic in-memory
// document. Both formats yield the same shape: map[string]any for
// objects/mappings, []any for arrays/sequences, and Go primitives
// (string, float64, bool, nil) for leaves.
//
// JSON numbers always decode to float64; YAML preserves int vs. float
// based on the source syntax.
func Parse(f Format, data []byte) (transform.Document, error) {
	switch f {
	case FormatJSON:
		var v any
		if err := json.Unmarshal(data, &v); err != nil {
			return nil, fmt.Errorf("formats: parse json: %w", err)
		}
		return v, nil
	case FormatYAML:
		var v any
		if err := yaml.Unmarshal(data, &v); err != nil {
			return nil, fmt.Errorf("formats: parse yaml: %w", err)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("%w: cannot parse %q", transform.ErrFormatUnsupported, f)
	}
}

// Marshal encodes doc in the given format. Maps with string keys are
// emitted as JSON objects / YAML mappings; other map key types are
// rejected because they have no portable representation in either
// target format.
func Marshal(f Format, doc transform.Document) ([]byte, error) {
	switch f {
	case FormatJSON:
		out, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("formats: marshal json: %w", err)
		}
		return append(out, '\n'), nil
	case FormatYAML:
		out, err := yaml.Marshal(doc)
		if err != nil {
			return nil, fmt.Errorf("formats: marshal yaml: %w", err)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%w: cannot marshal %q", transform.ErrFormatUnsupported, f)
	}
}
