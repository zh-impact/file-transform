package transform

import (
	"errors"
	"testing"

	"o3o.ooo/file-transform/src/rules"
)

func TestApply_SetOverwrite(t *testing.T) {
	doc := map[string]any{"user": map[string]any{"name": "bob"}}
	got, err := Apply(doc, []rules.Rule{
		{Path: "user.name", Op: rules.OpSet, Value: "alice"},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"user": map[string]any{"name": "alice"}}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_SetCreateIntermediates(t *testing.T) {
	doc := map[string]any{}
	got, err := Apply(doc, []rules.Rule{
		{Path: "metadata.env", Op: rules.OpSet, Value: "prod"},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"metadata": map[string]any{"env": "prod"}}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_SetArrayElement(t *testing.T) {
	doc := map[string]any{"items": []any{"a", "b", "c"}}
	got, err := Apply(doc, []rules.Rule{
		{Path: "items.1", Op: rules.OpSet, Value: "x"},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"items": []any{"a", "x", "c"}}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_Rename(t *testing.T) {
	doc := map[string]any{"user": map[string]any{"email": "a@x"}}
	got, err := Apply(doc, []rules.Rule{
		{Path: "user.email", Op: rules.OpRename, To: "user.contact"},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"user": map[string]any{"contact": "a@x"}}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_RenameMissingSource(t *testing.T) {
	doc := map[string]any{"a": 1}
	_, err := Apply(doc, []rules.Rule{
		{Path: "missing", Op: rules.OpRename, To: "dest"},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("expected ErrPathNotFound, got %v", err)
	}
}

func TestApply_Delete(t *testing.T) {
	doc := map[string]any{"legacy": 1, "keep": 2}
	got, err := Apply(doc, []rules.Rule{
		{Path: "legacy", Op: rules.OpDelete},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"keep": 2}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_DeleteMissing(t *testing.T) {
	doc := map[string]any{"a": 1}
	_, err := Apply(doc, []rules.Rule{
		{Path: "missing", Op: rules.OpDelete},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrPathNotFound) {
		t.Fatalf("expected ErrPathNotFound, got %v", err)
	}
}

func TestApply_OrderingRenameThenSet(t *testing.T) {
	doc := map[string]any{"a": "old"}
	got, err := Apply(doc, []rules.Rule{
		{Path: "a", Op: rules.OpRename, To: "b"},
		{Path: "b", Op: rules.OpSet, Value: "v"},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"b": "v"}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_NilDocumentWithSet(t *testing.T) {
	got, err := Apply(nil, []rules.Rule{
		{Path: "x", Op: rules.OpSet, Value: 1},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{"x": 1}
	if !equalDocs(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestApply_DoesNotMutateInput(t *testing.T) {
	doc := map[string]any{
		"user":   map[string]any{"name": "bob", "email": "a@x"},
		"legacy": 1,
		"items":  []any{"a", "b"},
	}
	_, err := Apply(doc, []rules.Rule{
		{Path: "user.name", Op: rules.OpSet, Value: "alice"},
		{Path: "user.email", Op: rules.OpRename, To: "user.contact"},
		{Path: "legacy", Op: rules.OpDelete},
		{Path: "items.0", Op: rules.OpSet, Value: "z"},
	})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	want := map[string]any{
		"user":   map[string]any{"name": "bob", "email": "a@x"},
		"legacy": 1,
		"items":  []any{"a", "b"},
	}
	if !equalDocs(doc, want) {
		t.Fatalf("input was mutated: got %#v, want %#v", doc, want)
	}
}

func TestApply_PartialFailureDoesNotMutateInput(t *testing.T) {
	doc := map[string]any{"a": "1", "keep": 2}
	_, err := Apply(doc, []rules.Rule{
		{Path: "a", Op: rules.OpSet, Value: "changed"},
		{Path: "missing", Op: rules.OpDelete}, // fails, short-circuits
	})
	if err == nil {
		t.Fatal("expected error from deleting missing path")
	}
	want := map[string]any{"a": "1", "keep": 2}
	if !equalDocs(doc, want) {
		t.Fatalf("input was mutated after partial failure: got %#v, want %#v", doc, want)
	}
}

// equalDocs compares two documents structurally. JSON unmarshalling
// produces map[string]any / []any; this mirrors the formats test helper.
func equalDocs(a, b any) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			if !equalDocs(v, bv[k]) {
				return false
			}
		}
		return true
	case []any:
		bv, ok := b.([]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if !equalDocs(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}
