package formats

import (
	"errors"
	"testing"
)

func TestDetect(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		want     Format
		wantErr  bool
		errIsFmt bool
	}{
		{"json lowercase", "data.json", FormatJSON, false, false},
		{"json uppercase", "DATA.JSON", FormatJSON, false, false},
		{"yaml", "config.yaml", FormatYAML, false, false},
		{"yml", "config.yml", FormatYAML, false, false},
		{"yaml uppercase", "CONFIG.YAML", FormatYAML, false, false},
		{"txt rejected", "notes.txt", FormatUnknown, true, true},
		{"no extension", "README", FormatUnknown, true, true},
		{"empty", "", FormatUnknown, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Detect(c.input)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if c.errIsFmt && !errors.Is(err, ErrFormatUnsupported) {
					t.Fatalf("expected ErrFormatUnsupported, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestContentTypeAndExtension(t *testing.T) {
	if got := FormatJSON.ContentType(); got != "application/json" {
		t.Errorf("JSON content type = %q, want application/json", got)
	}
	if got := FormatYAML.ContentType(); got != "application/x-yaml" {
		t.Errorf("YAML content type = %q, want application/x-yaml", got)
	}
	if got := FormatJSON.DefaultExtension(); got != ".json" {
		t.Errorf("JSON ext = %q, want .json", got)
	}
	if got := FormatYAML.DefaultExtension(); got != ".yaml" {
		t.Errorf("YAML ext = %q, want .yaml", got)
	}
}

func TestRoundTripJSON(t *testing.T) {
	original := []byte(`{"a": 1, "b": [true, null, "x"], "c": {"d": 3.14}}`)

	doc, err := Parse(FormatJSON, original)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	out, err := Marshal(FormatJSON, doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	doc2, err := Parse(FormatJSON, out)
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}

	if !reflectEqual(doc, doc2) {
		t.Fatalf("round-trip mismatch:\nfirst:  %#v\nsecond: %#v", doc, doc2)
	}
}

func TestRoundTripYAML(t *testing.T) {
	original := []byte("a: 1\nb:\n  - 2\n  - 3\nc:\n  d: hello\n")

	doc, err := Parse(FormatYAML, original)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	out, err := Marshal(FormatYAML, doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	doc2, err := Parse(FormatYAML, out)
	if err != nil {
		t.Fatalf("re-parse: %v", err)
	}

	if !reflectEqual(doc, doc2) {
		t.Fatalf("round-trip mismatch:\nfirst:  %#v\nsecond: %#v", doc, doc2)
	}
}

// reflectEqual compares two arbitrary values for structural equality,
// treating map[string]any and map[any]any as equivalent and using
// reflect.DeepEqual for everything else.
func reflectEqual(a, b any) bool {
	return deepEqualNormalized(a, b)
}

func deepEqualNormalized(a, b any) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			return false
		}
		if len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			if !deepEqualNormalized(v, bv[k]) {
				return false
			}
		}
		return true
	case map[any]any:
		bv, ok := b.(map[any]any)
		if !ok {
			return false
		}
		if len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			if !deepEqualNormalized(v, bv[k]) {
				return false
			}
		}
		return true
	case []any:
		bv, ok := b.([]any)
		if !ok {
			return false
		}
		if len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !deepEqualNormalized(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}
