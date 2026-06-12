package jq

import (
	"errors"
	"testing"
)

func TestRun_Identity(t *testing.T) {
	input := map[string]any{"a": float64(1), "b": "x"}
	got, err := Run(".", input)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	// . on a map preserves the map; compare by re-running identity.
	got2, _ := Run(".", got)
	if !equalAny(got, got2) {
		t.Fatalf("identity round-trip mismatch: %#v vs %#v", got, got2)
	}
}

func TestRun_FieldProjection(t *testing.T) {
	input := map[string]any{
		"user": map[string]any{
			"name":  "alice",
			"email": "a@x",
		},
	}
	got, err := Run(".user.name", input)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got != "alice" {
		t.Fatalf("got %v, want alice", got)
	}
}

func TestRun_ParseError(t *testing.T) {
	_, err := Run(". [", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrJq) {
		t.Fatalf("expected ErrJq, got %v", err)
	}
}

func TestRun_RuntimeError(t *testing.T) {
	// 1/0 is a classic jq runtime error: division by zero.
	_, err := Run("1/0", map[string]any{"foo": "bar"})
	if err == nil {
		t.Fatal("expected runtime error")
	}
	if !errors.Is(err, ErrJq) {
		t.Fatalf("expected ErrJq, got %v", err)
	}
}

func TestRun_SingleValue(t *testing.T) {
	got, err := Run(".version", map[string]any{"version": float64(42)})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got != float64(42) {
		t.Fatalf("got %v (%T), want 42 (float64)", got, got)
	}
}

func TestRun_MultipleValuesWrapped(t *testing.T) {
	got, err := Run(".items[]", map[string]any{
		"items": []any{"a", "b", "c"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	arr, ok := got.([]any)
	if !ok {
		t.Fatalf("expected []any, got %T (%#v)", got, got)
	}
	if len(arr) != 3 || arr[0] != "a" || arr[1] != "b" || arr[2] != "c" {
		t.Fatalf("got %#v, want [a b c]", arr)
	}
}

func TestRun_EmptyOutputIsError(t *testing.T) {
	_, err := Run("empty", map[string]any{"a": 1})
	if err == nil {
		t.Fatal("expected error for empty output")
	}
	if !errors.Is(err, ErrJq) {
		t.Fatalf("expected ErrJq, got %v", err)
	}
}

func TestRun_Construction(t *testing.T) {
	got, err := Run(`{name: .user.name, contact: .user.email}`, map[string]any{
		"user": map[string]any{"name": "alice", "email": "a@x"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := map[string]any{"name": "alice", "contact": "a@x"}
	if !equalAny(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

// equalAny is a structural equality check sufficient for the values
// jq returns (primitives, maps with string keys, slices of any).
func equalAny(a, b any) bool {
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok || len(av) != len(bv) {
			return false
		}
		for k, v := range av {
			if !equalAny(v, bv[k]) {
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
			if !equalAny(av[i], bv[i]) {
				return false
			}
		}
		return true
	default:
		return a == b
	}
}
